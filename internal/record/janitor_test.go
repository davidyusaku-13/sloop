package record

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/davidyusaku-13/sloop/internal/events"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

// segment writes a size-byte segment for camera that started at start and
// was last written at mod, and returns its path.
func segment(t *testing.T, root, camera string, start, mod time.Time, size int) string {
	t.Helper()
	path := filepath.Join(root, camera, start.Format(segmentLayout)+".mp4")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, mod, mod); err != nil {
		t.Fatal(err)
	}
	return path
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// fakeDisk reports free space that grows as recordings under root are deleted.
func fakeDisk(t *testing.T, root string, free uint64) func(string) (uint64, uint64, error) {
	t.Helper()
	start := dirSize(t, root)
	return func(string) (uint64, uint64, error) {
		return free + (start - dirSize(t, root)), 1 << 40, nil
	}
}

func dirSize(t *testing.T, root string) uint64 {
	var n uint64
	filepath.Walk(root, func(_ string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			n += uint64(info.Size())
		}
		return nil
	})
	return n
}

func newTestJanitor(t *testing.T, p Policy, free uint64) *Janitor {
	j := NewJanitor(p, quiet, nil)
	j.diskSpace = fakeDisk(t, p.Root, free)
	return j
}

func TestJanitorRetentionPerCamera(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	old := now.Add(-5 * day)
	phoneOld := segment(t, root, "phone", old, old, 10)
	phoneNew := segment(t, root, "phone", now.Add(-time.Hour), now.Add(-time.Hour), 10)
	doorOld := segment(t, root, "door", old, old, 10)
	doorNew := segment(t, root, "door", now.Add(-time.Hour), now.Add(-time.Hour), 10)

	j := newTestJanitor(t, Policy{
		Root:             root,
		RetainDays:       2,
		CameraRetainDays: map[string]int{"door": 7},
	}, 1<<40)
	if err := j.RunOnce(now); err != nil {
		t.Fatal(err)
	}
	if exists(phoneOld) {
		t.Error("phone's 5-day-old segment should be deleted (retain 2 days)")
	}
	if !exists(doorOld) {
		t.Error("door's 5-day-old segment should stay (retain 7 days)")
	}
	if !exists(phoneNew) || !exists(doorNew) {
		t.Error("recent segments should stay")
	}
}

func TestJanitorNeverDeletesNewestSegment(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	old := now.Add(-10 * day)
	only := segment(t, root, "phone", old, old, 10)

	j := newTestJanitor(t, Policy{Root: root, RetainDays: 1, MinFree: 1 << 40}, 0)
	if err := j.RunOnce(now); err != nil {
		t.Fatal(err)
	}
	if !exists(only) {
		t.Error("the newest segment may still be recording and must not be deleted")
	}
	if !j.Status().LowSpace {
		t.Error("status should report low space when nothing more can be deleted")
	}
}

func TestJanitorMaxSizeDeletesOldestAcrossCameras(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	at := func(m int) time.Time { return now.Add(time.Duration(m) * time.Minute) }
	a1 := segment(t, root, "a", at(-30), at(-29), 100) // oldest overall
	b1 := segment(t, root, "b", at(-20), at(-19), 100)
	a2 := segment(t, root, "a", at(-10), at(-9), 100)
	b2 := segment(t, root, "b", at(-5), at(-4), 100)
	a3 := segment(t, root, "a", at(-1), at(0), 100)

	j := newTestJanitor(t, Policy{Root: root, MaxSize: 300}, 1<<40)
	if err := j.RunOnce(now); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]bool{a1: false, b1: false, a2: true, b2: true, a3: true} {
		if exists(path) != want {
			t.Errorf("%s exists = %v, want %v", filepath.Base(filepath.Dir(path))+"/"+filepath.Base(path), !want, want)
		}
	}
	if st := j.Status(); st.Used != 300 || st.Cameras["a"].Segments != 2 || st.Cameras["b"].Segments != 1 {
		t.Errorf("status = %+v", st)
	}
}

func TestJanitorFreesDiskSpace(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	var paths []string
	for i := 5; i >= 1; i-- {
		start := now.Add(-time.Duration(i) * time.Minute)
		paths = append(paths, segment(t, root, "phone", start, start.Add(time.Minute), 1000))
	}

	// 500 bytes free, 2500 wanted: deleting the two oldest segments is enough.
	j := newTestJanitor(t, Policy{Root: root, MinFree: 2500}, 500)
	if err := j.RunOnce(now); err != nil {
		t.Fatal(err)
	}
	for i, path := range paths {
		if want := i >= 2; exists(path) != want {
			t.Errorf("segment %d exists = %v, want %v", i, !want, want)
		}
	}
	if st := j.Status(); st.LowSpace || st.Free != 2500 {
		t.Errorf("status = %+v", st)
	}
}

func TestJanitorCleansRemovedCameras(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	old := now.Add(-10 * day)
	gone := segment(t, root, "removed", old, old, 10)
	segment(t, root, "removed", now, now, 10)

	j := newTestJanitor(t, Policy{Root: root, RetainDays: 3}, 1<<40)
	if err := j.RunOnce(now); err != nil {
		t.Fatal(err)
	}
	if exists(gone) {
		t.Error("old recordings of a camera removed from the config should follow the global retention")
	}
}

func TestJanitorPublishesLowAndOK(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	segment(t, root, "phone", now, now, 10)
	bus := events.NewBus()
	sub := bus.Subscribe(16)
	defer sub.Close()

	free := uint64(0)
	j := NewJanitor(Policy{Root: root, MinFree: 100}, quiet, bus)
	j.diskSpace = func(string) (uint64, uint64, error) { return free, 1 << 30, nil }

	types := func() []string {
		var out []string
		for len(sub.C()) > 0 {
			out = append(out, (<-sub.C()).Type)
		}
		return out
	}
	j.RunOnce(now) // low from the start
	if got := types(); !slices.Equal(got, []string{events.StorageStatus, events.StorageLow}) {
		t.Errorf("first pass: %v", got)
	}
	j.RunOnce(now) // still low: no repeat
	if got := types(); !slices.Equal(got, []string{events.StorageStatus}) {
		t.Errorf("still low: %v", got)
	}
	free = 1000
	j.RunOnce(now) // recovered
	if got := types(); !slices.Equal(got, []string{events.StorageStatus, events.StorageOK}) {
		t.Errorf("recovered: %v", got)
	}
}

func TestDiskSpaceReal(t *testing.T) {
	free, total, err := DiskSpace(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if total == 0 || free > total {
		t.Errorf("free=%d total=%d", free, total)
	}
}

func TestJanitorDeletesOldRecordingsWithoutMotion(t *testing.T) {
	root := t.TempDir()
	now := time.Now().Truncate(time.Second)
	base := now.Add(-3 * day)
	seg := func(camera string, start time.Time) string {
		return segment(t, root, camera, start, start.Add(time.Minute), 10)
	}
	still1 := seg("phone", base)
	moving := seg("phone", base.Add(time.Minute))
	still2 := seg("phone", base.Add(2*time.Minute))
	recent := seg("phone", now.Add(-2*time.Hour)) // younger than continuous_days
	newest := seg("phone", now.Add(-time.Minute))
	doorOld := seg("door", base) // door has no continuous_days

	var asked []string
	j := newTestJanitor(t, Policy{
		Root:           root,
		RetainDays:     7,
		ContinuousDays: map[string]float64{"phone": 1},
		MotionPeriods: func(camera string, from, to time.Time) ([]Period, error) {
			asked = append(asked, camera)
			// Motion from 70 s to 80 s into the second segment's minute.
			return []Period{{Start: base.Add(70 * time.Second), End: base.Add(80 * time.Second)}}, nil
		},
	}, 1<<40)
	if err := j.RunOnce(now); err != nil {
		t.Fatal(err)
	}
	if exists(still1) || exists(still2) {
		t.Error("3-day-old segments without motion should be deleted (continuous_days 1)")
	}
	if !exists(moving) {
		t.Error("the segment with motion should stay until retain_days")
	}
	if !exists(recent) || !exists(newest) {
		t.Error("segments younger than continuous_days should stay")
	}
	if !exists(doorOld) {
		t.Error("a camera without continuous_days keeps everything until retain_days")
	}
	if len(asked) != 1 || asked[0] != "phone" {
		t.Errorf("motion periods asked for %v, want only phone", asked)
	}
}

func TestJanitorKeepsEverythingWhenMotionIsUnknown(t *testing.T) {
	root := t.TempDir()
	now := time.Now().Truncate(time.Second)
	old := segment(t, root, "phone", now.Add(-3*day), now.Add(-3*day+time.Minute), 10)
	segment(t, root, "phone", now.Add(-time.Minute), now, 10)
	j := newTestJanitor(t, Policy{
		Root:           root,
		ContinuousDays: map[string]float64{"phone": 1},
		MotionPeriods: func(string, time.Time, time.Time) ([]Period, error) {
			return nil, errors.New("database is locked")
		},
	}, 1<<40)
	if err := j.RunOnce(now); err != nil {
		t.Fatal(err)
	}
	if !exists(old) {
		t.Error("without motion data, nothing may be deleted for lack of motion")
	}
}

func TestJanitorKeepsRecordingsOfEvents(t *testing.T) {
	root := t.TempDir()
	now := time.Now().Truncate(time.Second)
	seg := func(start time.Time) string { return segment(t, root, "phone", start, start.Add(time.Minute), 10) }
	old := now.Add(-5 * day)
	event := seg(old)                  // past retain_days, but an alert keeps it
	plain := seg(old.Add(time.Minute)) // past retain_days
	still := seg(now.Add(-2 * day))    // past continuous_days, no motion, an alert keeps it
	stillPlain := seg(now.Add(-2*day + time.Minute))
	seg(now.Add(-time.Minute))

	var before time.Time
	j := newTestJanitor(t, Policy{
		Root:           root,
		RetainDays:     3,
		ContinuousDays: map[string]float64{"phone": 1},
		MotionPeriods:  func(string, time.Time, time.Time) ([]Period, error) { return nil, nil },
		EventSegments: func(camera string, b time.Time) (map[string]bool, error) {
			before = b
			return map[string]bool{filepath.Base(event): true, filepath.Base(still): true}, nil
		},
	}, 1<<40)
	if err := j.RunOnce(now); err != nil {
		t.Fatal(err)
	}
	if !exists(event) || !exists(still) {
		t.Error("segments that alerts or detections keep were deleted")
	}
	if exists(plain) || exists(stillPlain) {
		t.Error("segments no event keeps should be deleted as before")
	}
	if want := now.Add(-day); !before.Equal(want) {
		t.Errorf("asked for segments before %v, want the continuous_days cutoff %v", before, want)
	}
}

func TestJanitorKeepsOldRecordingsWhenEventsAreUnknown(t *testing.T) {
	root := t.TempDir()
	now := time.Now().Truncate(time.Second)
	old := segment(t, root, "phone", now.Add(-5*day), now.Add(-5*day+time.Minute), 10)
	segment(t, root, "phone", now.Add(-time.Minute), now, 10)
	j := newTestJanitor(t, Policy{
		Root: root, RetainDays: 3,
		EventSegments: func(string, time.Time) (map[string]bool, error) { return nil, errors.New("database is locked") },
	}, 1<<40)
	if err := j.RunOnce(now); err != nil {
		t.Fatal(err)
	}
	if !exists(old) {
		t.Error("without event data, nothing may be deleted by age")
	}
}

func TestJanitorFreesSpaceEvenFromEvents(t *testing.T) {
	root := t.TempDir()
	now := time.Now().Truncate(time.Second)
	event := segment(t, root, "phone", now.Add(-time.Hour), now.Add(-time.Hour+time.Minute), 100)
	segment(t, root, "phone", now.Add(-time.Minute), now, 100)
	j := newTestJanitor(t, Policy{
		Root: root, MaxSize: 150,
		EventSegments: func(string, time.Time) (map[string]bool, error) {
			return map[string]bool{filepath.Base(event): true}, nil
		},
	}, 1<<40)
	if err := j.RunOnce(now); err != nil {
		t.Fatal(err)
	}
	if exists(event) {
		t.Error("over max_size_gb, the oldest segment goes even if an event keeps it, as in Frigate")
	}
}
