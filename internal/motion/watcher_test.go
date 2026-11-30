package motion

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/davidyusaku-13/sloop/internal/config"
	"github.com/davidyusaku-13/sloop/internal/events"
	"github.com/davidyusaku-13/sloop/internal/live"
)

func jpegOf(t *testing.T, gray []uint8) []byte {
	t.Helper()
	img := &image.Gray{Pix: gray, Stride: testW, Rect: image.Rect(0, 0, testW, testH)}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// The watcher must report motion once the scene is learned, and end the
// period after the off delay, with the period's times.
func TestWatcherReportsAMotionPeriod(t *testing.T) {
	still := jpegOf(t, scene(0, 0, 0, 0))
	moving := make([][]byte, 6)
	for i := range moving {
		moving[i] = jpegOf(t, scene(100+i*40, 150, 60, 0))
	}

	frames := live.NewBroadcaster()
	bus := events.NewBus()
	sub := bus.Subscribe(16)
	defer sub.Close()
	cfg := config.Motion{
		FPS: 200, Threshold: 30, ContourArea: 10, FrameHeight: 100,
		FrameAlpha: 0.01, LightningThreshold: 0.8, OffDelay: 1,
	}
	w := NewWatcher("phone", cfg, frames, bus, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() { w.Run(ctx); close(done) }()

	// Feed frames a little slower than the watcher checks, so it sees each.
	feed := func(frame []byte, n int) {
		for range n {
			frames.Publish(frame)
			time.Sleep(8 * time.Millisecond)
		}
	}
	feed(still, 150) // learn the scene
	select {
	case e := <-sub.C():
		t.Fatalf("event %s before anything moved", e.Type)
	default:
	}

	before := time.Now()
	for _, f := range moving {
		feed(f, 2)
	}
	start := waitFor(t, sub, events.MotionStart)
	if areas := start.Data.(StartData).Areas; len(areas) == 0 || areas[0].W <= 0 || areas[0].W > 0.5 {
		t.Fatalf("motion.start areas = %+v, want a small area", areas)
	}
	if active, since := w.Active(); !active || since.Before(before) {
		t.Fatalf("Active() = %v, %v", active, since)
	}

	// Still again: the period ends a second after the last motion.
	go feed(still, 200)
	end := waitFor(t, sub, events.MotionEnd).Data.(EndData)
	if end.Start.Before(before) || !end.End.After(end.Start) || end.End.Sub(end.Start) > 2*time.Second {
		t.Fatalf("motion.end period %v to %v", end.Start, end.End)
	}
	if active, _ := w.Active(); active {
		t.Fatal("still active after motion.end")
	}
	cancel()
	<-done
}

func waitFor(t *testing.T, sub *events.Subscription, typ string) events.Event {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case e := <-sub.C():
			if e.Type == typ {
				return e
			}
		case <-timeout:
			t.Fatalf("no %s event", typ)
		}
	}
}

// Lone frames with motion (noise) must neither start a period nor keep one
// going; two in a row do.
func TestWatcherIgnoresLoneMotionFrames(t *testing.T) {
	bus := events.NewBus()
	sub := bus.Subscribe(16)
	defer sub.Close()
	w := NewWatcher("phone", config.Motion{OffDelay: 30}, nil, bus, slog.New(slog.NewTextHandler(io.Discard, nil)))
	box := []Box{{10, 10, 20, 20}}
	t0 := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	at := func(s float64) time.Time { return t0.Add(time.Duration(s * float64(time.Second))) }

	// Lone blips every few seconds.
	for _, s := range []float64{0, 4, 14} {
		w.observe(at(s), box, 640, 360)
		w.observe(at(s+0.2), nil, 640, 360)
	}
	if active, _ := w.Active(); active {
		t.Fatal("lone frames started a motion period")
	}

	// Two in a row start one, dated from the first of them.
	w.observe(at(20), box, 640, 360)
	w.observe(at(20.2), box, 640, 360)
	if active, since := w.Active(); !active || !since.Equal(at(20)) {
		t.Fatalf("Active() = %v, %v; want true since %v", active, since, at(20))
	}

	// Still frames, then a blip 20 s later: it doesn't extend the period,
	// which still ends 30 s after 20.2.
	w.observe(at(20.4), nil, 640, 360)
	w.observe(at(40), box, 640, 360)
	w.observe(at(40.2), nil, 640, 360)
	w.observe(at(50.3), nil, 640, 360)
	if active, _ := w.Active(); active {
		t.Fatal("a lone frame kept the period going")
	}
	end := waitFor(t, sub, events.MotionEnd).Data.(EndData)
	if !end.Start.Equal(at(20)) || !end.End.Equal(at(20.2)) {
		t.Fatalf("period %v to %v, want 20 s to 20.2 s", end.Start.Sub(t0), end.End.Sub(t0))
	}
}

func TestAreasAreTheLatestFramesBoxes(t *testing.T) {
	w := NewWatcher("phone", config.Motion{OffDelay: 30}, nil, events.NewBus(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	t0 := time.Now()
	// Even a lone frame's boxes are given: object detection looks there.
	w.observe(t0, []Box{{X0: 64, Y0: 36, X1: 128, Y1: 108}}, 640, 360)
	areas, at := w.Areas()
	if !at.Equal(t0) || len(areas) != 1 || areas[0] != (Area{X: 0.1, Y: 0.1, W: 0.1, H: 0.2}) {
		t.Fatalf("Areas = %v at %v", areas, at)
	}
	w.observe(t0.Add(time.Second), nil, 640, 360)
	if areas, at := w.Areas(); len(areas) != 0 || !at.Equal(t0.Add(time.Second)) {
		t.Errorf("after a still frame: %v at %v, want none", areas, at)
	}
}
