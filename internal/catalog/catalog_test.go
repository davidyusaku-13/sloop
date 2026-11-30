package catalog

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/davidyusaku-13/sloop/internal/events"
	"github.com/davidyusaku-13/sloop/internal/record"
)

var (
	quiet = slog.New(slog.NewTextHandler(io.Discard, nil))
	ctx   = context.Background()
)

const segLen = time.Minute

func minute(time.Duration) SegmentLength { return func(string) time.Duration { return segLen } }

// segment writes a dummy segment that started at start and was last written
// at end, the way ffmpeg leaves a finished one.
func segment(t *testing.T, root, camera string, start, end time.Time, size int) string {
	t.Helper()
	path := filepath.Join(root, camera, start.Format("20060102-150405")+".mp4")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, end, end); err != nil {
		t.Fatal(err)
	}
	return path
}

func newCatalog(t *testing.T, bus *events.Bus) (*Catalog, string) {
	t.Helper()
	root := t.TempDir()
	c, err := Open(filepath.Join(root, "sloop.db"), quiet, bus)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c, root
}

// base is a fixed local time, so day grouping doesn't depend on when the
// test runs.
var base = time.Date(2026, 11, 28, 23, 58, 0, 0, time.Local)

func TestSyncAddsFinishedSegmentsOnly(t *testing.T) {
	bus := events.NewBus()
	sub := bus.Subscribe(16)
	defer sub.Close()
	c, root := newCatalog(t, bus)
	c.now = func() time.Time { return base.Add(5 * time.Minute) }

	segment(t, root, "phone", base, base.Add(segLen), 100)                               // finished
	segment(t, root, "phone", base.Add(segLen), base.Add(2*segLen), 200)                 // finished
	segment(t, root, "phone", base.Add(4*segLen), base.Add(4*segLen+40*time.Second), 50) // still being written

	n, err := c.Sync(ctx, root, minute(segLen))
	if err != nil || n != 2 {
		t.Fatalf("Sync: added %d, err %v; want 2", n, err)
	}
	segs, _ := c.List(ctx, "phone", time.Time{}, time.Time{}, 0)
	if len(segs) != 2 || segs[0].Bytes != 200 || !segs[0].Start.Equal(base.Add(segLen)) {
		t.Fatalf("List = %+v", segs)
	}
	if got := len(sub.C()); got != 2 {
		t.Errorf("got %d recording.added events, want 2", got)
	}
	if e := <-sub.C(); e.Type != events.RecordingAdded || e.Camera != "phone" {
		t.Errorf("event = %+v", e)
	}

	// Syncing again changes nothing and announces nothing.
	for len(sub.C()) > 0 {
		<-sub.C()
	}
	if n, _ := c.Sync(ctx, root, minute(segLen)); n != 0 || len(sub.C()) != 0 {
		t.Errorf("second Sync added %d and sent %d events", n, len(sub.C()))
	}
}

func TestSyncPicksUpTheLastSegmentOfAStoppedCamera(t *testing.T) {
	c, root := newCatalog(t, nil)
	segment(t, root, "phone", base, base.Add(segLen), 100)
	c.now = func() time.Time { return base.Add(segLen + 10*time.Second) }
	if n, _ := c.Sync(ctx, root, minute(segLen)); n != 0 {
		t.Fatal("a segment written 10 seconds ago may still be recording")
	}
	c.now = func() time.Time { return base.Add(3 * segLen) }
	if n, _ := c.Sync(ctx, root, minute(segLen)); n != 1 {
		t.Error("once nothing has written to it for a while, the last segment is finished")
	}
}

func TestSyncRemovesWhatIsGoneFromDisk(t *testing.T) {
	c, root := newCatalog(t, nil)
	c.now = func() time.Time { return base.Add(time.Hour) }
	gone := segment(t, root, "phone", base, base.Add(segLen), 100)
	segment(t, root, "phone", base.Add(segLen), base.Add(2*segLen), 100)
	segment(t, root, "door", base, base.Add(segLen), 100)
	c.Sync(ctx, root, minute(segLen))

	os.Remove(gone)
	os.RemoveAll(filepath.Join(root, "door"))
	c.Sync(ctx, root, minute(segLen))

	if segs, _ := c.List(ctx, "phone", time.Time{}, time.Time{}, 0); len(segs) != 1 {
		t.Errorf("phone: %d segments, want 1", len(segs))
	}
	if segs, _ := c.List(ctx, "door", time.Time{}, time.Time{}, 0); len(segs) != 0 {
		t.Errorf("door folder was deleted, but %d segments remain", len(segs))
	}
}

func TestRemoveOnJanitorEvent(t *testing.T) {
	bus := events.NewBus()
	c, root := newCatalog(t, bus)
	c.now = func() time.Time { return base.Add(time.Hour) }
	segment(t, root, "phone", base, base.Add(segLen), 100)
	segment(t, root, "phone", base.Add(segLen), base.Add(2*segLen), 100)
	c.Sync(ctx, root, minute(segLen))

	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { c.Run(runCtx, root, minute(segLen), time.Hour); close(done) }()
	defer func() { cancel(); <-done }()

	// The janitor deleted one file and says so; Run removes the row long
	// before the next hourly Sync.
	file := base.Format("20060102-150405") + ".mp4"
	time.Sleep(50 * time.Millisecond) // let Run subscribe
	bus.Publish(events.Event{Type: events.StorageDeleted, Data: record.DeletedData{
		Count: 1, Files: []record.SegmentRef{{Camera: "phone", File: file}},
	}})
	deadline := time.Now().Add(2 * time.Second)
	for {
		segs, _ := c.List(ctx, "phone", time.Time{}, time.Time{}, 0)
		if len(segs) == 1 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("still %d segments after the deletion event", len(segs))
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestListRangeAndLimit(t *testing.T) {
	c, root := newCatalog(t, nil)
	c.now = func() time.Time { return base.Add(time.Hour) }
	for i := range 5 {
		start := base.Add(time.Duration(i) * segLen)
		segment(t, root, "phone", start, start.Add(segLen), 10)
	}
	c.Sync(ctx, root, minute(segLen))

	// [base+90s, base+150s) overlaps the segments starting at +60s and +120s.
	segs, _ := c.List(ctx, "phone", base.Add(90*time.Second), base.Add(150*time.Second), 0)
	if len(segs) != 2 || !segs[0].Start.Equal(base.Add(2*segLen)) || !segs[1].Start.Equal(base.Add(segLen)) {
		t.Errorf("range: %+v", segs)
	}
	if segs, _ := c.List(ctx, "phone", time.Time{}, time.Time{}, 3); len(segs) != 3 {
		t.Errorf("limit: got %d, want 3", len(segs))
	}
}

func TestDaysGroupsByLocalDate(t *testing.T) {
	c, root := newCatalog(t, nil)
	c.now = func() time.Time { return base.Add(time.Hour) }
	// base is 23:58, so these segments cross midnight.
	for i := range 4 {
		start := base.Add(time.Duration(i) * segLen)
		segment(t, root, "phone", start, start.Add(segLen), 1000)
	}
	c.Sync(ctx, root, minute(segLen))

	days, err := c.Days(ctx, "phone")
	if err != nil {
		t.Fatal(err)
	}
	if len(days) != 2 || days[0].Date != "2026-11-29" || days[0].Segments != 2 ||
		days[1].Date != "2026-11-28" || days[1].Segments != 2 ||
		days[1].Seconds != 120 || days[1].Bytes != 2000 {
		t.Errorf("days = %+v", days)
	}
}

func TestRebuildAfterTheDatabaseIsLost(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(root, "sloop.db")
	segment(t, root, "phone", base, base.Add(segLen), 100)

	c, err := Open(dbPath, quiet, nil)
	if err != nil {
		t.Fatal(err)
	}
	c.now = func() time.Time { return base.Add(time.Hour) }
	c.Sync(ctx, root, minute(segLen))
	c.Close()

	// A damaged file is moved aside, and a sync rebuilds the index.
	for _, suffix := range []string{"-wal", "-shm"} {
		os.Remove(dbPath + suffix)
	}
	if err := os.WriteFile(dbPath, []byte("this is not a database"), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err = Open(dbPath, quiet, nil)
	if err != nil {
		t.Fatalf("a damaged database should be replaced, got %v", err)
	}
	defer c.Close()
	c.now = func() time.Time { return base.Add(time.Hour) }
	if n, _ := c.Sync(ctx, root, minute(segLen)); n != 1 {
		t.Errorf("rebuild added %d segments, want 1", n)
	}
	matches, _ := filepath.Glob(dbPath + ".broken-*")
	if len(matches) == 0 {
		t.Error("the damaged file should be kept aside, not deleted")
	}
}

func TestRefusesADatabaseFromANewerSloop(t *testing.T) {
	c, root := newCatalog(t, nil)
	c.db.Exec("PRAGMA user_version = 99")
	c.Close()
	// Not a damaged file: it must not be replaced, so the newer Sloop's
	// data survives a downgrade.
	_, err := Open(filepath.Join(root, "sloop.db"), quiet, nil)
	if !errors.Is(err, errNewerSchema) {
		t.Fatalf("got %v, want errNewerSchema", err)
	}
	if matches, _ := filepath.Glob(filepath.Join(root, "sloop.db.broken-*")); len(matches) != 0 {
		t.Error("a newer database was moved aside as if it were damaged")
	}
}

func TestMotionMarksSegmentsAndDays(t *testing.T) {
	c, root := newCatalog(t, nil)
	c.now = func() time.Time { return base.Add(time.Hour) }
	for i := range 4 {
		start := base.Add(time.Duration(i) * segLen)
		segment(t, root, "phone", start, start.Add(segLen), 10)
	}
	c.Sync(ctx, root, minute(segLen))
	// Motion from +70s to +130s touches the segments at +60s and +120s.
	if err := c.AddMotion(ctx, "phone", Period{Start: base.Add(70 * time.Second), End: base.Add(130 * time.Second)}); err != nil {
		t.Fatal(err)
	}
	c.AddMotion(ctx, "other", Period{Start: base, End: base.Add(time.Hour)})

	segs, _ := c.List(ctx, "phone", time.Time{}, time.Time{}, 0)
	var got []bool
	for i := len(segs) - 1; i >= 0; i-- { // oldest first
		got = append(got, segs[i].Motion)
	}
	if len(got) != 4 || got[0] || !got[1] || !got[2] || got[3] {
		t.Errorf("motion per segment, oldest first = %v, want [false true true false]", got)
	}
	days, _ := c.Days(ctx, "phone")
	total := 0
	for _, d := range days {
		total += d.MotionSegments
	}
	if total != 2 {
		t.Errorf("days count %d segments with motion, want 2: %+v", total, days)
	}
	periods, _ := c.Motion(ctx, "phone", base.Add(2*time.Minute), time.Time{}, 0)
	if len(periods) != 1 || !periods[0].End.Equal(base.Add(130*time.Second)) {
		t.Errorf("periods = %+v", periods)
	}
}

func TestSyncPrunesMotionOlderThanTheRecordings(t *testing.T) {
	c, root := newCatalog(t, nil)
	c.now = func() time.Time { return base.Add(time.Hour) }
	segment(t, root, "phone", base, base.Add(segLen), 10)
	c.AddMotion(ctx, "phone", Period{Start: base.Add(-2 * time.Hour), End: base.Add(-time.Hour)})
	c.AddMotion(ctx, "phone", Period{Start: base.Add(10 * time.Second), End: base.Add(20 * time.Second)})
	c.Sync(ctx, root, minute(segLen))
	if periods, _ := c.Motion(ctx, "phone", time.Time{}, time.Time{}, 0); len(periods) != 1 {
		t.Errorf("after sync, periods = %+v; the one before the oldest recording should be gone", periods)
	}
}

func TestOpenMigratesASchemaOneDatabase(t *testing.T) {
	c, root := newCatalog(t, nil)
	// Turn it back into the schema 1 database the previous Sloop made.
	if _, err := c.db.Exec("DROP TABLE motion; DROP TABLE objects; DROP TABLE reviews; DROP TABLE reviewed; PRAGMA user_version = 1"); err != nil {
		t.Fatal(err)
	}
	c.Close()
	c, err := Open(filepath.Join(root, "sloop.db"), quiet, nil)
	if broken, _ := filepath.Glob(filepath.Join(root, "sloop.db.broken-*")); len(broken) > 0 {
		t.Fatalf("the database was replaced instead of migrated: %v", broken)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.AddMotion(ctx, "phone", Period{Start: base, End: base.Add(time.Second)}); err != nil {
		t.Fatalf("no motion table after migrating: %v", err)
	}
}

func TestObjectsLabelSegmentsAndDays(t *testing.T) {
	c, root := newCatalog(t, nil)
	c.now = func() time.Time { return base.Add(time.Hour) }
	for i := range 3 {
		start := base.Add(time.Duration(i) * segLen)
		segment(t, root, "phone", start, start.Add(segLen), 10)
	}
	c.Sync(ctx, root, minute(segLen))
	// A person from +30 s to +70 s (segments 0 and 1), a dog in segment 1.
	c.AddObject(ctx, "phone", ObjectPeriod{ID: "20261128-235830-000001", Label: "person", Start: base.Add(30 * time.Second), End: base.Add(70 * time.Second), Score: 0.91})
	c.AddObject(ctx, "phone", ObjectPeriod{ID: "20261128-235920-000002", Label: "dog", Start: base.Add(80 * time.Second), End: base.Add(90 * time.Second), Score: 0.7})

	segs, _ := c.List(ctx, "phone", time.Time{}, time.Time{}, 0)
	first, second, third := segs[2].Objects, segs[1].Objects, segs[0].Objects
	if len(first) != 1 || first[0] != "person" || len(second) != 2 || second[0] != "dog" || second[1] != "person" || len(third) != 0 {
		t.Errorf("labels oldest first: %v %v %v", first, second, third)
	}
	days, _ := c.Days(ctx, "phone")
	total := map[string]int{}
	for _, d := range days {
		for l, n := range d.Objects {
			total[l] += n
		}
	}
	if total["person"] != 2 || total["dog"] != 1 {
		t.Errorf("day counts %v, want person 2 and dog 1", total)
	}
	periods, _ := c.Objects(ctx, "phone", time.Time{}, time.Time{}, 0)
	if len(periods) != 2 || periods[0].Label != "dog" || periods[1].Score != 0.91 {
		t.Errorf("periods = %+v", periods)
	}
}

func TestObjectsKeepBoxSnapshotAndRecording(t *testing.T) {
	c, root := newCatalog(t, nil)
	c.now = func() time.Time { return base.Add(time.Hour) }
	segment(t, root, "phone", base, base.Add(segLen), 10)
	segment(t, root, "phone", base.Add(segLen), base.Add(2*segLen), 10)
	c.Sync(ctx, root, minute(segLen))
	box := &Box{X: 0.1, Y: 0.2, W: 0.3, H: 0.4}
	start := base.Add(segLen + 12500*time.Millisecond)
	if err := c.AddObject(ctx, "phone", ObjectPeriod{ID: "20261128-235912-abcdef", Label: "person", Start: start, End: start.Add(5 * time.Second), Score: 0.8, Box: box, Snapshot: true, Zones: []string{"doorway", "path"}}); err != nil {
		t.Fatal(err)
	}
	// Not indexed yet: in the segment still being written.
	late := base.Add(3 * segLen)
	c.AddObject(ctx, "phone", ObjectPeriod{ID: "20261129-000100-abcdef", Label: "person", Start: late, End: late.Add(time.Second), Score: 0.7})
	if err := c.AddObject(ctx, "phone", ObjectPeriod{ID: "20261128-235912-abcdef", Label: "dog", Start: start, End: start, Score: 0.7}); err == nil {
		t.Error("a second object with the same ID was saved")
	}

	got, err := c.Objects(ctx, "phone", time.Time{}, time.Time{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d objects, want 2", len(got))
	}
	if got[0].Recording != nil || got[0].Box != nil || got[0].Snapshot {
		t.Errorf("late object = %+v, want no recording, box or snapshot", got[0])
	}
	p := got[1]
	if p.ID != "20261128-235912-abcdef" || p.Box == nil || *p.Box != *box || !p.Snapshot || strings.Join(p.Zones, ",") != "doorway,path" || len(got[0].Zones) != 0 || got[0].Zones == nil {
		t.Errorf("object = %+v", p)
	}
	if p.Recording == nil || p.Recording.File != base.Add(segLen).Format("20060102-150405")+".mp4" || p.Recording.Offset != 12.5 {
		t.Errorf("recording = %+v, want the second segment at 12.5 s", p.Recording)
	}
}

func TestOpenMigratesSchemaThreeObjects(t *testing.T) {
	c, root := newCatalog(t, nil)
	// Turn it back into the schema 3 database the previous Sloop made, with
	// one object period in it.
	if _, err := c.db.Exec(`DROP TABLE objects; DROP TABLE reviews; DROP TABLE reviewed;
		CREATE TABLE objects (camera TEXT NOT NULL, label TEXT NOT NULL, start_ms INTEGER NOT NULL, end_ms INTEGER NOT NULL, score REAL NOT NULL);
		PRAGMA user_version = 3`); err != nil {
		t.Fatal(err)
	}
	c.db.Exec("INSERT INTO objects VALUES ('phone', 'person', ?, ?, 0.9)", base.UnixMilli(), base.Add(time.Second).UnixMilli())
	c.Close()
	c, err := Open(filepath.Join(root, "sloop.db"), quiet, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	got, err := c.Objects(ctx, "phone", time.Time{}, time.Time{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !record.IsEventID(got[0].ID) || got[0].ID[:15] != base.Format("20060102-150405") || got[0].Box != nil {
		t.Fatalf("migrated = %+v, want an ID from its start time and no box", got)
	}
}

func TestSyncDeletesSnapshotsOfPrunedObjects(t *testing.T) {
	c, root := newCatalog(t, nil)
	c.now = func() time.Time { return base.Add(time.Hour) }
	segment(t, root, "phone", base, base.Add(segLen), 10)
	camDir := filepath.Join(root, "phone")
	old, kept := "20261128-220000-000001", "20261128-235810-000002"
	for _, id := range []string{old, kept} {
		if err := record.SaveSnapshot(camDir, id, []byte{0xFF, 0xD8}); err != nil {
			t.Fatal(err)
		}
	}
	c.AddObject(ctx, "phone", ObjectPeriod{ID: old, Label: "person", Start: base.Add(-2 * time.Hour), End: base.Add(-time.Hour), Score: 0.8, Snapshot: true})
	c.AddObject(ctx, "phone", ObjectPeriod{ID: kept, Label: "person", Start: base.Add(10 * time.Second), End: base.Add(20 * time.Second), Score: 0.8, Snapshot: true})
	if _, err := c.Sync(ctx, root, minute(segLen)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(record.SnapshotPath(camDir, old)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the pruned object's snapshot is still there: %v", err)
	}
	if _, err := os.Stat(record.SnapshotPath(camDir, kept)); err != nil {
		t.Errorf("the kept object's snapshot is gone: %v", err)
	}
	// The snapshots folder isn't a camera, and its files aren't segments.
	if segs, _ := c.List(ctx, "phone", time.Time{}, time.Time{}, 0); len(segs) != 1 {
		t.Errorf("segments = %+v", segs)
	}
}
