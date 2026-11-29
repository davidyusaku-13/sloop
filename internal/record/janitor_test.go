package record

import (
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
