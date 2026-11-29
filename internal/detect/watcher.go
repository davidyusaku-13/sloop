package detect

import (
	"bytes"
	"context"
	"image/jpeg"
	"log/slog"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/davidyusaku-13/sloop/internal/events"
	"github.com/davidyusaku-13/sloop/internal/live"
)

// confirmFrames is how many frames in a row must show a label before it
// counts, as with motion: one frame is too easily a false detection.
const confirmFrames = 2

// Settings are one camera's detection settings. See config.Detect.
type Settings struct {
	FPS      int
	Objects  []string
	MinScore float64
	OffDelay time.Duration
}

// MotionSource tells the watcher when there's motion, which is when
// detection runs.
type MotionSource interface {
	Active() (bool, time.Time)
}

// StartData is the Data of an object.start event.
type StartData struct {
	Object Object `json:"object"`
}

// EndData is the Data of an object.end event: one period a label was seen,
// with its best detection.
type EndData struct {
	Label string    `json:"label"`
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
	Best  Object    `json:"best"`
}

// Seen is a label in view now.
type Seen struct {
	Label string    `json:"label"`
	Score float64   `json:"score"`
	Since time.Time `json:"since"`
}

type track struct {
	streak int
	first  time.Time // first frame of the current streak
	active bool
	start  time.Time
	last   time.Time
	best   Object
}

// Watcher runs object detection on a camera's preview while there's
// motion, and publishes object.start and object.end per label.
type Watcher struct {
	camera string
	s      Settings
	frames *live.Broadcaster
	motion MotionSource
	model  *Model
	bus    *events.Bus
	log    *slog.Logger

	// OnEnd, when set before Run, is called with each finished period
	// before object.end is published, and for open periods on shutdown.
	OnEnd func(EndData)

	tracks map[string]*track // only Run's goroutine touches it

	mu   sync.Mutex
	seen []Seen
}

func NewWatcher(camera string, s Settings, frames *live.Broadcaster, motion MotionSource, model *Model, bus *events.Bus, log *slog.Logger) *Watcher {
	return &Watcher{
		camera: camera, s: s, frames: frames, motion: motion, model: model, bus: bus,
		log: log.With("camera", camera), tracks: map[string]*track{},
	}
}

// Seen returns the labels in view now, best score first.
func (w *Watcher) Seen() []Seen {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.seen)
}

// Run checks frames until ctx ends, then ends the open periods.
func (w *Watcher) Run(ctx context.Context) {
	tick := time.NewTicker(time.Second / time.Duration(w.s.FPS))
	defer tick.Stop()
	var frameAt time.Time
	for {
		select {
		case <-ctx.Done():
			w.endAll(time.Now())
			return
		case now := <-tick.C:
			moving, _ := w.motion.Active()
			frame, at := w.frames.Latest()
			if (!moving && !w.anyActive()) || frame == nil || !at.After(frameAt) {
				w.expire(now)
				continue
			}
			frameAt = at
			img, err := jpeg.Decode(bytes.NewReader(frame))
			if err != nil {
				continue
			}
			objs, err := w.model.Detect(img, w.s.MinScore)
			if err != nil {
				w.log.Error("object detection failed", "err", err)
				continue
			}
			w.observe(at, objs)
		}
	}
}

func (w *Watcher) anyActive() bool {
	for _, t := range w.tracks {
		if t.active {
			return true
		}
	}
	return false
}

// observe updates each label's track with one frame's detections.
func (w *Watcher) observe(at time.Time, objs []Object) {
	best := map[string]Object{}
	for _, o := range objs {
		if !slices.Contains(w.s.Objects, o.Label) {
			continue
		}
		if b, ok := best[o.Label]; !ok || o.Score > b.Score {
			best[o.Label] = o
		}
	}
	for label, t := range w.tracks {
		if _, ok := best[label]; !ok {
			t.streak = 0
		}
	}
	for label, o := range best {
		t := w.tracks[label]
		if t == nil {
			t = &track{}
			w.tracks[label] = t
		}
		t.streak++
		if t.streak == 1 {
			t.first = at
		}
		if t.streak < confirmFrames {
			continue
		}
		t.last = at
		if !t.active {
			t.active, t.start, t.best = true, t.first, o
			w.log.Info("object seen", "label", label, "score", round2(o.Score))
			w.bus.Publish(events.Event{Type: events.ObjectStart, Camera: w.camera, Time: t.start, Data: StartData{Object: o}})
		} else if o.Score > t.best.Score {
			t.best = o
		}
	}
	w.expire(at)
}

// expire ends the labels not seen for OffDelay.
func (w *Watcher) expire(now time.Time) {
	for label, t := range w.tracks {
		if t.active && now.Sub(t.last) >= w.s.OffDelay {
			w.end(label, t, now)
		}
	}
	w.publishSeen()
}

func (w *Watcher) endAll(now time.Time) {
	for label, t := range w.tracks {
		if t.active {
			w.end(label, t, now)
		}
	}
	w.publishSeen()
}

func (w *Watcher) end(label string, t *track, now time.Time) {
	t.active, t.streak = false, 0
	data := EndData{Label: label, Start: t.start, End: t.last, Best: t.best}
	w.log.Info("object gone", "label", label, "lasted", data.End.Sub(data.Start).Round(time.Second), "best_score", round2(t.best.Score))
	if w.OnEnd != nil {
		w.OnEnd(data)
	}
	w.bus.Publish(events.Event{Type: events.ObjectEnd, Camera: w.camera, Time: now, Data: data})
}

func (w *Watcher) publishSeen() {
	var seen []Seen
	for label, t := range w.tracks {
		if t.active {
			seen = append(seen, Seen{Label: label, Score: t.best.Score, Since: t.start})
		}
	}
	sort.Slice(seen, func(a, b int) bool { return seen[a].Score > seen[b].Score })
	w.mu.Lock()
	w.seen = seen
	w.mu.Unlock()
}

func round2(f float64) float64 { return float64(int(f*100+0.5)) / 100 }
