package detect

import (
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/davidyusaku-13/sloop/internal/events"
)

func testWatcher(s Settings, bus *events.Bus) *Watcher {
	return NewWatcher("phone", s, nil, nil, nil, bus, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestWatcherPublishesTrackedObjects(t *testing.T) {
	bus := events.NewBus()
	sub := bus.Subscribe(16)
	defer sub.Close()
	w := testWatcher(Settings{FPS: 5, Objects: []string{"person", "car"}, MinScore: 0.6, OffDelay: 10 * time.Second}, bus)
	var ended []EndData
	w.OnEnd = func(d EndData) { ended = append(ended, d) }
	t0 := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	at := func(s float64) time.Time { return t0.Add(time.Duration(s * float64(time.Second))) }
	person := func(score, x float64) Object { return box("person", score, x, 0.3, 0.2, 0.5) }

	// One frame alone doesn't count; cups aren't in Objects at all.
	w.observe(at(0), []byte{0}, []Object{person(0.7, 0.2), box("cup", 0.9, 0.5, 0.5, 0.1, 0.1)})
	w.observe(at(0.2), []byte{1}, nil)
	if len(w.Seen()) != 0 {
		t.Fatalf("seen after one frame: %v", w.Seen())
	}

	// Two people, two frames in a row: two objects.
	w.observe(at(1), []byte{2}, []Object{person(0.7, 0.2), person(0.8, 0.6)})
	w.observe(at(1.2), []byte{3}, []Object{person(0.9, 0.21), person(0.8, 0.6)})
	seen := w.Seen()
	if len(seen) != 2 || seen[0].ID == seen[1].ID || !seen[0].Since.Equal(at(1)) {
		t.Fatalf("seen = %+v", seen)
	}
	for range 2 {
		if e := <-sub.C(); e.Type != events.ObjectStart || e.Data.(StartData).ID == "" {
			t.Fatalf("event %+v", e)
		}
	}

	// The left one stays, the right one leaves.
	w.observe(at(2), []byte{4}, []Object{person(0.97, 0.22)})
	w.observe(at(11.5), []byte{5}, []Object{person(0.7, 0.22)})
	if len(ended) != 1 || !ended[0].End.Equal(at(1.2)) {
		t.Fatalf("ended = %+v, want the right one, last seen at 1.2 s", ended)
	}
	if e := <-sub.C(); e.Type != events.ObjectEnd || e.Data.(EndData).Snapshot != nil {
		t.Fatalf("object.end = %+v, want it without the snapshot", e)
	}
	w.expire(at(21.5))
	if len(ended) != 2 {
		t.Fatalf("ended %d objects, want 2", len(ended))
	}
	left := ended[1]
	if !left.Start.Equal(at(1)) || left.Best.Score != 0.97 || left.Snapshot[0] != 4 {
		t.Fatalf("left = %+v, want start 1 s, best 0.97 from frame 4", left)
	}
	if len(w.Seen()) != 0 {
		t.Fatal("still seen after ending")
	}
}

func TestWatcherFilters(t *testing.T) {
	s := Settings{Objects: []string{"person", "car"}, MinScore: 0.6, Filters: map[string]Filter{
		"person": {MinArea: 0.01, MaxArea: 0.5},
		"car":    {MinScore: 0.4},
	}}
	cases := []struct {
		o    Object
		keep bool
	}{
		{box("person", 0.7, 0, 0, 0.2, 0.5), true},
		{box("person", 0.5, 0, 0, 0.2, 0.5), false},  // below min_score
		{box("person", 0.7, 0, 0, 0.05, 0.1), false}, // too small
		{box("person", 0.7, 0, 0, 0.9, 0.9), false},  // too large
		{box("car", 0.45, 0, 0, 0.9, 0.9), true},     // car's own min_score
		{box("dog", 0.9, 0, 0, 0.2, 0.2), false},     // not looked for
	}
	for _, c := range cases {
		if got := s.keep(c.o); got != c.keep {
			t.Errorf("keep(%+v) = %v, want %v", c.o, got, c.keep)
		}
	}
	if low := s.lowestScore(); low != 0.4 {
		t.Errorf("lowestScore = %v, want 0.4", low)
	}
}

func TestWatcherEndsOpenObjectsOnShutdown(t *testing.T) {
	w := testWatcher(Settings{FPS: 5, Objects: []string{"person"}, MinScore: 0.6, OffDelay: 10 * time.Second}, events.NewBus())
	var ended int
	w.OnEnd = func(EndData) { ended++ }
	now := time.Now()
	p := box("person", 0.8, 0.4, 0.3, 0.1, 0.4)
	w.observe(now, nil, []Object{p})
	w.observe(now.Add(200*time.Millisecond), nil, []Object{p})
	w.endAll(now.Add(time.Second))
	if ended != 1 {
		t.Fatalf("ended %d objects on shutdown, want 1", ended)
	}
}
