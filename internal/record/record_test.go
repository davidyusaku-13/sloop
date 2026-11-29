package record

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func touch(t *testing.T, path string, mod time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, mod, mod); err != nil {
		t.Fatal(err)
	}
}

func TestPruneDeletesOnlyOldSegments(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	old := filepath.Join(root, "phone", "20260101-000000.mp4")
	fresh := filepath.Join(root, "phone", "20260102-000000.mp4")
	other := filepath.Join(root, "phone", "notes.txt")
	touch(t, old, now.Add(-72*time.Hour))
	touch(t, fresh, now.Add(-time.Hour))
	touch(t, other, now.Add(-72*time.Hour))

	n, err := Prune(root, 48*time.Hour, now)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("deleted %d, want 1", n)
	}
	for path, want := range map[string]bool{old: false, fresh: true, other: true} {
		if _, err := os.Stat(path); (err == nil) != want {
			t.Errorf("%s exists = %v, want %v", filepath.Base(path), err == nil, want)
		}
	}
}

func TestListNewestFirst(t *testing.T) {
	dir := t.TempDir()
	touch(t, filepath.Join(dir, "20260101-000000.mp4"), time.Now())
	touch(t, filepath.Join(dir, "20260101-000100.mp4"), time.Now())
	touch(t, filepath.Join(dir, "ignored.mp4"), time.Now())

	segs, err := List(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(segs) != 2 || segs[0].File != "20260101-000100.mp4" {
		t.Fatalf("got %+v", segs)
	}
}

func TestIsSegmentNameRejectsTraversal(t *testing.T) {
	for _, name := range []string{"../20260101-000000.mp4", "20260101-000000.mp4/..", "x.mp4"} {
		if IsSegmentName(name) {
			t.Errorf("%q accepted", name)
		}
	}
}
