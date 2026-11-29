package detect

import (
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/davidyusaku-13/sloop/internal/events"
)

func TestWatcherTracksLabels(t *testing.T) {
	bus := events.NewBus()
	sub := bus.Subscribe(16)
	defer sub.Close()
	w := NewWatcher("phone", Settings{FPS: 5, Objects: []string{"person", "car"}, MinScore: 0.6, OffDelay: 10 * time.Second},
		nil, nil, nil, bus, slog.New(slog.NewTextHandler(io.Discard, nil)))
	var ended []EndData
	w.OnEnd = func(d EndData) { ended = append(ended, d) }
	t0 := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	at := func(s float64) time.Time { return t0.Add(time.Duration(s * float64(time.Second))) }
	person := func(score float64) Object { return Object{Label: "person", Score: score, W: 0.2, H: 0.5} }

	// One frame alone doesn't count; cups aren't in Objects at all.
	w.observe(at(0), []Object{person(0.7), {Label: "cup", Score: 0.9}})
	w.observe(at(0.2), nil)
	if len(w.Seen()) != 0 {
		t.Fatalf("seen after one frame: %v", w.Seen())
	}

	// Two in a row: a person, from the first of them.
	w.observe(at(1), []Object{person(0.7)})
	w.observe(at(1.2), []Object{person(0.65), person(0.9)}) // the best of a frame counts
	seen := w.Seen()
	if len(seen) != 1 || seen[0].Label != "person" || !seen[0].Since.Equal(at(1)) {
		t.Fatalf("seen = %+v", seen)
	}
	start := <-sub.C()
	if start.Type != events.ObjectStart || start.Data.(StartData).Object.Label != "person" {
		t.Fatalf("first event %+v", start)
	}

	w.observe(at(2), []Object{person(0.95)})
	// Gone: ends OffDelay after the last sighting, with the best score.
	w.expire(at(11.9))
	if len(ended) != 0 {
		t.Fatal("ended before the off delay")
	}
	w.expire(at(12))
	if len(ended) != 1 || !ended[0].Start.Equal(at(1)) || !ended[0].End.Equal(at(2)) || ended[0].Best.Score != 0.95 {
		t.Fatalf("ended = %+v", ended)
	}
	if len(w.Seen()) != 0 {
		t.Fatal("still seen after ending")
	}
}

func TestWatcherEndsOpenPeriodsOnShutdown(t *testing.T) {
	w := NewWatcher("phone", Settings{FPS: 5, Objects: []string{"person"}, MinScore: 0.6, OffDelay: 10 * time.Second},
		nil, nil, nil, events.NewBus(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	var ended int
	w.OnEnd = func(EndData) { ended++ }
	now := time.Now()
	w.observe(now, []Object{{Label: "person", Score: 0.8}})
	w.observe(now.Add(200*time.Millisecond), []Object{{Label: "person", Score: 0.8}})
	w.endAll(now.Add(time.Second))
	if ended != 1 {
		t.Fatalf("ended %d periods on shutdown, want 1", ended)
	}
}
