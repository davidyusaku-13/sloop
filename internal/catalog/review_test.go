package catalog

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/davidyusaku-13/sloop/internal/record"
	"github.com/davidyusaku-13/sloop/internal/review"
)

func reviewItem(id, camera string, sev review.Severity, start time.Time, end *time.Time) review.Item {
	return review.Item{ID: id, Camera: camera, Severity: sev, Start: start, End: end,
		Objects: []string{"person"}, Detections: []string{"20261128-235812-aaaaaa"}, Zones: []string{"door"}}
}

func TestReviewsSaveUpdateAndList(t *testing.T) {
	c, root := newCatalog(t, nil)
	c.now = func() time.Time { return base.Add(time.Hour) }
	segment(t, root, "phone", base, base.Add(segLen), 10)
	c.Sync(ctx, root, minute(segLen))

	start := base.Add(12 * time.Second)
	it := reviewItem("20261128-235812-000001", "phone", review.Detection, start, nil)
	if err := c.SaveReview(ctx, it, true); err != nil {
		t.Fatal(err)
	}
	// It becomes an alert, ends, and a later update doesn't lose the thumbnail.
	end := start.Add(20 * time.Second)
	it.Severity, it.End, it.Objects = review.Alert, &end, []string{"dog", "person"}
	if err := c.SaveReview(ctx, it, false); err != nil {
		t.Fatal(err)
	}
	c.SaveReview(ctx, reviewItem("20261129-000500-000002", "yard", review.Detection, base.Add(7*time.Minute), nil), false)

	all, err := c.Reviews(ctx, ReviewQuery{User: "ann"})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 || all[0].Camera != "yard" || all[0].End != nil || all[0].Recording != nil {
		t.Fatalf("all = %+v, want the yard item first, in progress", all)
	}
	got := all[1]
	if got.Severity != review.Alert || !got.Thumbnail || got.End == nil || !got.End.Equal(end) ||
		!slices.Equal(got.Objects, []string{"dog", "person"}) || !slices.Equal(got.Zones, []string{"door"}) {
		t.Errorf("phone item = %+v", got)
	}
	if got.Recording == nil || got.Recording.Offset != 12 {
		t.Errorf("recording = %+v, want 12 s into the first segment", got.Recording)
	}

	for name, q := range map[string]ReviewQuery{
		"alerts":       {Severity: review.Alert},
		"phone only":   {Cameras: []string{"phone"}},
		"before 23:59": {To: base.Add(time.Minute)},
		"after 00:03":  {From: base.Add(5 * time.Minute), Cameras: []string{"phone"}},
	} {
		got, err := c.Reviews(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		want := 1
		if name == "after 00:03" {
			want = 0
		}
		if len(got) != want {
			t.Errorf("%s: got %d items, want %d", name, len(got), want)
		}
	}
	// An item in progress overlaps any time after its start.
	if got, _ := c.Reviews(ctx, ReviewQuery{From: base.Add(10 * time.Hour)}); len(got) != 1 || got[0].Camera != "yard" {
		t.Errorf("from much later: %+v, want the yard item in progress", got)
	}
}

func TestReviewedIsPerUser(t *testing.T) {
	c, _ := newCatalog(t, nil)
	a := reviewItem("20261128-235812-000001", "phone", review.Alert, base, nil)
	b := reviewItem("20261128-235912-000002", "phone", review.Alert, base.Add(time.Minute), nil)
	c.SaveReview(ctx, a, false)
	c.SaveReview(ctx, b, false)
	refs := []ReviewRef{{Camera: "phone", ID: a.ID}}
	if err := c.SetReviewed(ctx, "ann", refs, true); err != nil {
		t.Fatal(err)
	}
	c.SetReviewed(ctx, "ann", refs, true) // twice is fine
	yes, no := true, false
	if got, _ := c.Reviews(ctx, ReviewQuery{User: "ann", Reviewed: &no}); len(got) != 1 || got[0].ID != b.ID {
		t.Errorf("ann's unreviewed = %+v, want only b", got)
	}
	if got, _ := c.Reviews(ctx, ReviewQuery{User: "ann", Reviewed: &yes}); len(got) != 1 || got[0].ID != a.ID || !got[0].Reviewed {
		t.Errorf("ann's reviewed = %+v, want a", got)
	}
	if got, _ := c.Reviews(ctx, ReviewQuery{User: "bob", Reviewed: &no}); len(got) != 2 {
		t.Errorf("bob's unreviewed = %d items, want both", len(got))
	}
	c.SetReviewed(ctx, "ann", refs, false)
	if got, _ := c.Reviews(ctx, ReviewQuery{User: "ann", Reviewed: &no}); len(got) != 2 {
		t.Errorf("after unmarking, ann has %d unreviewed, want 2", len(got))
	}
}

func TestOpenEndsReviewsLeftInProgress(t *testing.T) {
	c, root := newCatalog(t, nil)
	objID := "20261128-235812-aaaaaa"
	c.AddObject(ctx, "phone", ObjectPeriod{ID: objID, Label: "person", Start: base, End: base.Add(30 * time.Second), Score: 0.9})
	c.SaveReview(ctx, reviewItem("20261128-235800-000001", "phone", review.Alert, base, nil), false)
	lone := reviewItem("20261128-235900-000002", "phone", review.Detection, base.Add(time.Minute), nil)
	lone.Detections = []string{"20261128-235900-bbbbbb"} // never saved
	c.SaveReview(ctx, lone, false)
	c.Close()

	c, err := Open(filepath.Join(root, "sloop.db"), quiet, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	got, _ := c.Reviews(ctx, ReviewQuery{})
	if len(got) != 2 || got[0].End == nil || !got[0].End.Equal(lone.Start) || got[1].End == nil || !got[1].End.Equal(base.Add(30*time.Second)) {
		t.Fatalf("got %+v, want ends at the object's end and at the lone item's start", got)
	}
}

func TestSyncPrunesOldReviews(t *testing.T) {
	c, root := newCatalog(t, nil)
	c.now = func() time.Time { return base.Add(time.Hour) }
	segment(t, root, "phone", base, base.Add(segLen), 10)
	camDir := filepath.Join(root, "phone")
	old, kept := "20261128-220000-000001", "20261128-235810-000002"
	oldEnd, keptEnd := base.Add(-time.Hour), base.Add(20*time.Second)
	c.SaveReview(ctx, reviewItem(old, "phone", review.Alert, base.Add(-2*time.Hour), &oldEnd), true)
	c.SaveReview(ctx, reviewItem(kept, "phone", review.Alert, base.Add(10*time.Second), &keptEnd), true)
	c.SetReviewed(ctx, "ann", []ReviewRef{{Camera: "phone", ID: old}, {Camera: "phone", ID: kept}}, true)
	for _, id := range []string{old, kept} {
		if err := record.SaveReviewThumb(camDir, id, []byte{0xFF, 0xD8}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.Sync(ctx, root, minute(segLen)); err != nil {
		t.Fatal(err)
	}
	if got, _ := c.Reviews(ctx, ReviewQuery{}); len(got) != 1 || got[0].ID != kept {
		t.Errorf("reviews = %+v, want only the kept one", got)
	}
	if _, err := os.Stat(record.ReviewThumbPath(camDir, old)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the pruned item's thumbnail is still there: %v", err)
	}
	if _, err := os.Stat(record.ReviewThumbPath(camDir, kept)); err != nil {
		t.Errorf("the kept item's thumbnail is gone: %v", err)
	}
	var marks int
	c.db.QueryRow("SELECT COUNT(*) FROM reviewed").Scan(&marks)
	if marks != 1 {
		t.Errorf("%d reviewed marks left, want 1", marks)
	}
}

func TestEventSegments(t *testing.T) {
	c, root := newCatalog(t, nil)
	now := base.Add(10 * 24 * time.Hour)
	c.now = func() time.Time { return now }
	// Ten one-minute segments from base.
	var files []string
	for i := range 10 {
		start := base.Add(time.Duration(i) * segLen)
		files = append(files, filepath.Base(segment(t, root, "phone", start, start.Add(segLen), 10)))
	}
	c.Sync(ctx, root, minute(segLen))
	at := func(min, sec int) time.Time {
		return base.Add(time.Duration(min)*segLen + time.Duration(sec)*time.Second)
	}
	ptr := func(t time.Time) *time.Time { return &t }
	// An alert inside segment 1 that ends 2 s before segment 2: post-capture
	// reaches into 2. An alert 3 s into segment 4: pre-capture reaches into 3.
	c.SaveReview(ctx, reviewItem("20261128-235910-000001", "phone", review.Alert, at(1, 10), ptr(at(1, 58))), false)
	c.SaveReview(ctx, reviewItem("20261129-000203-000002", "phone", review.Alert, at(4, 3), ptr(at(4, 30))), false)
	// A detection in segment 6, without motion or objects there.
	c.SaveReview(ctx, reviewItem("20261129-000410-000003", "phone", review.Detection, at(6, 10), ptr(at(6, 20))), false)
	// A detection in progress from segment 8.
	c.SaveReview(ctx, reviewItem("20261129-000610-000004", "phone", review.Detection, at(8, 10), nil), false)
	c.AddMotion(ctx, "phone", Period{Start: at(1, 0), End: at(4, 59)})

	keep := EventKeep{PreCapture: 5 * time.Second, PostCapture: 5 * time.Second, Days: 30, Mode: "motion"}
	c.SetEventRetention(map[string]EventRetention{"phone": {Alerts: keep, Detections: keep}})
	got, err := c.EventSegments(ctx, "phone", now)
	if err != nil {
		t.Fatal(err)
	}
	names := func(idx ...int) map[string]bool {
		m := map[string]bool{}
		for _, i := range idx {
			m[files[i]] = true
		}
		return m
	}
	same := func(a, b map[string]bool) bool {
		if len(a) != len(b) {
			return false
		}
		for k := range a {
			if !b[k] {
				return false
			}
		}
		return true
	}
	// Mode motion: 1 to 4 have motion; 6 has none, so its detection keeps
	// nothing; 8 onwards is in progress but without motion.
	if want := names(1, 2, 3, 4); !same(got, want) {
		t.Errorf("mode motion: %v, want %v", got, want)
	}

	all := keep
	all.Mode = "all"
	c.SetEventRetention(map[string]EventRetention{"phone": {Alerts: keep, Detections: all}})
	if got, _ := c.EventSegments(ctx, "phone", now); !same(got, names(1, 2, 3, 4, 6, 8, 9)) {
		t.Errorf("detections mode all: %v", got)
	}
	if got, _ := c.EventSegments(ctx, "phone", at(5, 0)); !same(got, names(1, 2, 3, 4)) {
		t.Errorf("only segments before 00:03: %v", got)
	}

	// No pre- or post-capture: segments 2 and 3 aren't reached.
	tight := EventKeep{Days: 30, Mode: "all"}
	c.SetEventRetention(map[string]EventRetention{"phone": {Alerts: tight, Detections: tight}})
	if got, _ := c.EventSegments(ctx, "phone", now); !same(got, names(1, 4, 6, 8, 9)) {
		t.Errorf("no pre- or post-capture: %v", got)
	}

	// Alerts kept 5 days have expired 10 days on; the one in progress hasn't.
	short := EventKeep{Days: 5, Mode: "all"}
	c.SetEventRetention(map[string]EventRetention{"phone": {Alerts: short, Detections: short}})
	if got, _ := c.EventSegments(ctx, "phone", now); !same(got, names(8, 9)) {
		t.Errorf("expired: %v, want only the item in progress", got)
	}
	if got, _ := c.EventSegments(ctx, "yard", now); got != nil {
		t.Errorf("a camera without event retention: %v, want nil", got)
	}
}

func TestSyncExpiresReviewsAfterTheirDays(t *testing.T) {
	c, root := newCatalog(t, nil)
	now := base.Add(10 * 24 * time.Hour)
	c.now = func() time.Time { return now }
	segment(t, root, "phone", base.Add(-30*24*time.Hour), base.Add(-30*24*time.Hour+segLen), 10) // an old segment, so pruning by it keeps everything
	camDir := filepath.Join(root, "phone")
	ptr := func(t time.Time) *time.Time { return &t }
	oldAlert, newAlert, oldDet := "20261128-235800-000001", "20261206-235800-000002", "20261202-235800-000003"
	c.SaveReview(ctx, reviewItem(oldAlert, "phone", review.Alert, base, ptr(base.Add(time.Minute))), true)                           // 10 days old
	c.SaveReview(ctx, reviewItem(newAlert, "phone", review.Alert, now.Add(-time.Hour), ptr(now)), true)                              // fresh
	c.SaveReview(ctx, reviewItem(oldDet, "phone", review.Detection, now.Add(-4*24*time.Hour), ptr(now.Add(-4*24*time.Hour))), false) // 4 days old
	record.SaveReviewThumb(camDir, oldAlert, []byte{0xFF})
	c.SetEventRetention(map[string]EventRetention{"phone": {Alerts: EventKeep{Days: 7}, Detections: EventKeep{Days: 3}}})
	if _, err := c.Sync(ctx, root, minute(segLen)); err != nil {
		t.Fatal(err)
	}
	got, _ := c.Reviews(ctx, ReviewQuery{})
	if len(got) != 1 || got[0].ID != newAlert {
		t.Errorf("reviews = %+v, want only the fresh alert", got)
	}
	if _, err := os.Stat(record.ReviewThumbPath(camDir, oldAlert)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the expired alert's thumbnail is still there: %v", err)
	}
}
