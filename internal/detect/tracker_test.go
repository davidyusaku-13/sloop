package detect

import (
	"fmt"
	"testing"
	"time"
)

func testTracker() *tracker {
	tr := newTracker(10 * time.Second)
	n := 0
	tr.newID = func(time.Time) string { n++; return fmt.Sprintf("obj%d", n) }
	return tr
}

func box(label string, score, x, y, w, h float64) Object {
	return Object{Label: label, Score: score, X: x, Y: y, W: w, H: h}
}

func TestTrackerFollowsTwoPeopleSeparately(t *testing.T) {
	tr := testTracker()
	t0 := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	at := func(i int) time.Time { return t0.Add(time.Duration(i) * 200 * time.Millisecond) }

	// Two people walking towards each other, a little each frame. The
	// order of detections changes, as the model's does.
	var started []string
	for i := range 10 {
		left := box("person", 0.8, 0.1+float64(i)*0.02, 0.3, 0.1, 0.4)
		right := box("person", 0.7, 0.7-float64(i)*0.02, 0.3, 0.1, 0.4)
		dets := []Object{left, right}
		if i%2 == 1 {
			dets = []Object{right, left}
		}
		confirmed, gone := tr.update(at(i), []byte{byte(i)}, dets)
		for _, c := range confirmed {
			started = append(started, c.id)
		}
		if len(gone) != 0 {
			t.Fatalf("frame %d: objects gone: %v", i, gone)
		}
	}
	if len(started) != 2 || len(tr.objs) != 2 {
		t.Fatalf("started %v, tracking %d objects; want 2 and 2", started, len(tr.objs))
	}
	for _, o := range tr.objs {
		cx, _ := o.center()
		if o.id == "obj1" && cx > 0.5 || o.id == "obj2" && cx < 0.5 {
			t.Errorf("%s swapped sides: center x %.2f", o.id, cx)
		}
		if !o.start.Equal(at(0)) {
			t.Errorf("%s starts at %v, want the first frame", o.id, o.start)
		}
	}
}

func TestTrackerNeedsFramesInARow(t *testing.T) {
	tr := testTracker()
	t0 := time.Now()
	p := box("person", 0.8, 0.4, 0.3, 0.1, 0.4)
	if c, _ := tr.update(t0, nil, []Object{p}); len(c) != 0 {
		t.Fatal("confirmed after one frame")
	}
	tr.update(t0.Add(200*time.Millisecond), nil, nil) // missed: dropped
	if len(tr.objs) != 0 {
		t.Fatalf("an unconfirmed object survived a miss: %d", len(tr.objs))
	}
	tr.update(t0.Add(400*time.Millisecond), nil, []Object{p})
	if c, _ := tr.update(t0.Add(600*time.Millisecond), nil, []Object{p}); len(c) != 1 {
		t.Fatal("not confirmed after two frames in a row")
	}
}

func TestTrackerEndsAfterOffDelay(t *testing.T) {
	tr := testTracker()
	t0 := time.Now()
	p := box("person", 0.8, 0.4, 0.3, 0.1, 0.4)
	tr.update(t0, nil, []Object{p})
	tr.update(t0.Add(time.Second), nil, []Object{p})
	// Missed frames don't end a confirmed object before the off delay.
	if _, gone := tr.update(t0.Add(10*time.Second), nil, nil); len(gone) != 0 {
		t.Fatal("ended before the off delay")
	}
	if gone := tr.expire(t0.Add(11 * time.Second)); len(gone) != 1 {
		t.Fatalf("ended %d objects at the off delay, want 1", len(gone))
	}
}

func TestTrackerStartsNewObjectFarAway(t *testing.T) {
	tr := testTracker()
	t0 := time.Now()
	tr.update(t0, nil, []Object{box("person", 0.8, 0.05, 0.3, 0.1, 0.4)})
	tr.update(t0.Add(time.Second), nil, []Object{box("person", 0.8, 0.05, 0.3, 0.1, 0.4)})
	// Someone appears at the other side while the first is out of view.
	tr.update(t0.Add(2*time.Second), nil, []Object{box("person", 0.8, 0.85, 0.3, 0.1, 0.4)})
	if len(tr.objs) != 2 {
		t.Fatalf("tracking %d objects, want the first one plus a new one", len(tr.objs))
	}
}

func TestTrackerKeepsBestSnapshot(t *testing.T) {
	tr := testTracker()
	t0 := time.Now()
	frames := []struct {
		o    Object
		best bool
	}{
		{box("person", 0.70, 0.40, 0.30, 0.10, 0.40), true},
		{box("person", 0.73, 0.40, 0.30, 0.10, 0.40), false}, // not 0.05 better
		{box("person", 0.72, 0.40, 0.30, 0.12, 0.40), true},  // 20% larger
		{box("person", 0.95, 0.00, 0.30, 0.12, 0.40), false}, // cut off at the edge
		{box("person", 0.85, 0.42, 0.30, 0.12, 0.40), true},  // higher score
	}
	want := 0
	for i, f := range frames {
		tr.update(t0.Add(time.Duration(i)*time.Second), []byte{byte(i)}, []Object{f.o})
		if f.best {
			want = i
		}
		if got := tr.objs[0].bestFrame[0]; int(got) != want {
			t.Fatalf("after frame %d the snapshot is frame %d, want %d", i, got, want)
		}
	}
}
