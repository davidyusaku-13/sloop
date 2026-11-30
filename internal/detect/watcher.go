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

// confirmFrames is how many frames in a row must show an object before it
// counts, as with motion: one frame is too easily a false detection.
const confirmFrames = 2

// Settings are one camera's detection settings. See config.Detect.
type Settings struct {
	FPS      int
	Objects  []string
	MinScore float64
	OffDelay time.Duration
	// Filters override MinScore and limit box sizes per label.
	Filters map[string]Filter
	// Zones are the camera's enabled zones.
	Zones []Zone
}

// Filter is Frigate's per-label object filter. Areas are shares of the
// frame (0 to 1); zero means no limit.
type Filter struct {
	MinScore float64
	MinArea  float64
	MaxArea  float64
}

// keep reports whether a detection passes the camera's label list and its
// label's filter.
func (s Settings) keep(o Object) bool {
	if !slices.Contains(s.Objects, o.Label) {
		return false
	}
	f := s.Filters[o.Label]
	minScore := s.MinScore
	if f.MinScore > 0 {
		minScore = f.MinScore
	}
	area := o.W * o.H
	return o.Score >= minScore && area >= f.MinArea && (f.MaxArea == 0 || area <= f.MaxArea)
}

// lowestScore is the lowest score any label accepts, which is what the
// model is asked for.
func (s Settings) lowestScore() float64 {
	low := s.MinScore
	for _, f := range s.Filters {
		if f.MinScore > 0 && f.MinScore < low {
			low = f.MinScore
		}
	}
	return low
}

// MotionSource tells the watcher when there's motion, which is when
// detection runs, and where: detection runs around the latest motion boxes.
type MotionSource interface {
	Active() (bool, time.Time)
	// Areas returns the motion boxes in the latest checked frame, and its
	// time.
	Areas() ([]Area, time.Time)
}

// Area is a box in shares of the frame (0 to 1).
type Area struct{ X, Y, W, H float64 }

// motionMaxAge is how far apart a frame and the motion boxes used for it
// may be. The motion watcher checks frames as often as this one, so its
// latest boxes are from this frame or the one before.
const motionMaxAge = time.Second

// StartData is the Data of an object.start event.
type StartData struct {
	ID     string `json:"id"`
	Object Object `json:"object"`
}

// EndData is the Data of an object.end event: one tracked object, from
// its first to its last detection, with its best detection.
type EndData struct {
	ID    string    `json:"id"`
	Label string    `json:"label"`
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
	Best  Object    `json:"best"`
	// Zones are the zones the object entered, in order.
	Zones []string `json:"zones"`
	// Snapshot is the preview frame (JPEG) Best was found in. It's only
	// passed to OnEnd, not published.
	Snapshot []byte `json:"-"`
}

// UpdateData is the Data of an object.update event, published when the
// zones an object is in change.
type UpdateData struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	// CurrentZones are the zones it's in now; EnteredZones all it has been in.
	CurrentZones []string `json:"current_zones"`
	EnteredZones []string `json:"entered_zones"`
}

// Seen is an object in view now.
type Seen struct {
	ID    string    `json:"id"`
	Label string    `json:"label"`
	Score float64   `json:"score"`
	Since time.Time `json:"since"`
	// Zones are the zones it's in now.
	Zones []string `json:"zones"`
}

// FrameObject is a confirmed tracked object on a checked frame, for OnFrame.
type FrameObject struct {
	ID    string
	Label string
	Start time.Time
	// Zones are the zones it's in now.
	Zones []string
	// Detected is true when it was found on this frame, not only still
	// tracked.
	Detected bool
}

// Watcher runs object detection on a camera's preview while there's
// motion, follows each object across frames, and publishes object.start
// and object.end per object.
type Watcher struct {
	camera string
	s      Settings
	frames *live.Broadcaster
	motion MotionSource
	model  *Model
	bus    *events.Bus
	log    *slog.Logger

	// OnEnd, when set before Run, is called with each object that's gone
	// before object.end is published, and for objects in view on shutdown.
	OnEnd func(EndData)
	// OnFrame, when set before Run, is called on Run's goroutine after each
	// tick with the confirmed objects: after a checked frame, with the frame
	// (JPEG), and after a tick with nothing new to check, with a nil frame
	// and nothing detected. Review items are built from it.
	OnFrame func(at time.Time, frame []byte, objs []FrameObject)

	tracker *tracker // only Run's goroutine touches it

	mu   sync.Mutex
	seen []Seen
}

func NewWatcher(camera string, s Settings, frames *live.Broadcaster, motion MotionSource, model *Model, bus *events.Bus, log *slog.Logger) *Watcher {
	return &Watcher{
		camera: camera, s: s, frames: frames, motion: motion, model: model, bus: bus,
		log: log.With("camera", camera), tracker: newTracker(s.OffDelay),
	}
}

// Seen returns the objects in view now, best score first.
func (w *Watcher) Seen() []Seen {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.seen)
}

// Run checks frames until ctx ends, then ends the objects still in view.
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
			if (!moving && !w.tracker.active()) || frame == nil || !at.After(frameAt) {
				w.expire(now)
				continue
			}
			img, err := jpeg.Decode(bytes.NewReader(frame))
			if err != nil {
				frameAt = at
				continue
			}
			regions := w.regions(img.Bounds().Dx(), img.Bounds().Dy(), at)
			frameAt = at
			if len(regions) == 0 {
				// Nothing to look around: like Frigate, the frame isn't
				// checked, and objects only age.
				w.expire(now)
				continue
			}
			objs, err := w.model.DetectRegions(img, regions, w.s.lowestScore())
			if err != nil {
				w.log.Error("object detection failed", "err", err)
				continue
			}
			w.observe(at, frame, objs)
		}
	}
}

// regions are the parts of a fw×fh frame taken at at to run detection on:
// around the tracked objects, and around motion that isn't near one.
func (w *Watcher) regions(fw, fh int, at time.Time) []rect {
	px := func(x, y, bw, bh float64) rect {
		return rect{int(x * float64(fw)), int(y * float64(fh)), int((x + bw) * float64(fw)), int((y + bh) * float64(fh))}
	}
	var objects, moving []rect
	for _, t := range w.tracker.objs {
		objects = append(objects, px(t.box.X, t.box.Y, t.box.W, t.box.H))
	}
	if areas, areasAt := w.motion.Areas(); areasAt.Sub(at).Abs() <= motionMaxAge {
		for _, a := range areas {
			moving = append(moving, px(a.X, a.Y, a.W, a.H))
		}
	}
	return regionsFor(fw, fh, minRegionSize(w.model.Size), objects, moving)
}

// observe updates the tracked objects with one frame's detections.
func (w *Watcher) observe(at time.Time, frame []byte, objs []Object) {
	var kept []Object
	for _, o := range objs {
		if w.s.keep(o) {
			kept = append(kept, o)
		}
	}
	confirmed, gone := w.tracker.update(at, frame, kept)
	for _, t := range confirmed {
		w.log.Info("object seen", "label", t.label, "id", t.id, "score", round2(t.best.Score))
		w.bus.Publish(events.Event{Type: events.ObjectStart, Camera: w.camera, Time: t.start, Data: StartData{ID: t.id, Object: t.best}})
	}
	for _, t := range gone {
		w.end(t, at)
	}
	w.checkZones(at)
	w.publishSeen()
	w.frameDone(at, frame)
}

// frameDone passes the confirmed objects to OnFrame. Objects whose latest
// detection is at count as detected.
func (w *Watcher) frameDone(at time.Time, frame []byte) {
	if w.OnFrame == nil {
		return
	}
	var objs []FrameObject
	for _, t := range w.tracker.objs {
		if t.confirmed {
			objs = append(objs, FrameObject{
				ID: t.id, Label: t.label, Start: t.start, Zones: slices.Clone(t.zones.current),
				Detected: frame != nil && t.last.Equal(at),
			})
		}
	}
	w.OnFrame(at, frame, objs)
}

// checkZones updates each confirmed object's zones for a checked frame, and
// publishes object.update when the zones it's in change.
func (w *Watcher) checkZones(at time.Time) {
	if len(w.s.Zones) == 0 {
		return
	}
	for _, t := range w.tracker.objs {
		if !t.confirmed {
			continue
		}
		before := t.zones.current
		entered := updateZones(t, w.s.Zones, t.last.Equal(at))
		if entered {
			w.log.Info("object entered a zone", "label", t.label, "id", t.id, "zone", t.zones.entered[len(t.zones.entered)-1])
		}
		if !slices.Equal(before, t.zones.current) {
			w.bus.Publish(events.Event{Type: events.ObjectUpdate, Camera: w.camera, Time: at, Data: UpdateData{
				ID: t.id, Label: t.label,
				CurrentZones: nonNil(slices.Clone(t.zones.current)), EnteredZones: nonNil(slices.Clone(t.zones.entered)),
			}})
		}
	}
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// expire ends the objects not seen for OffDelay.
func (w *Watcher) expire(now time.Time) {
	for _, t := range w.tracker.expire(now) {
		w.end(t, now)
	}
	w.publishSeen()
	w.frameDone(now, nil)
}

func (w *Watcher) endAll(now time.Time) {
	for _, t := range w.tracker.takeAll() {
		w.end(t, now)
	}
	w.publishSeen()
}

func (w *Watcher) end(t *tracked, now time.Time) {
	data := EndData{ID: t.id, Label: t.label, Start: t.start, End: t.last, Best: t.best, Zones: nonNil(slices.Clone(t.zones.entered)), Snapshot: t.bestFrame}
	w.log.Info("object gone", "label", t.label, "id", t.id, "lasted", data.End.Sub(data.Start).Round(time.Second), "best_score", round2(t.best.Score))
	if w.OnEnd != nil {
		w.OnEnd(data)
	}
	data.Snapshot = nil
	w.bus.Publish(events.Event{Type: events.ObjectEnd, Camera: w.camera, Time: now, Data: data})
}

func (w *Watcher) publishSeen() {
	var seen []Seen
	for _, t := range w.tracker.objs {
		if t.confirmed {
			seen = append(seen, Seen{ID: t.id, Label: t.label, Score: t.best.Score, Since: t.start, Zones: nonNil(slices.Clone(t.zones.current))})
		}
	}
	sort.Slice(seen, func(a, b int) bool { return seen[a].Score > seen[b].Score })
	w.mu.Lock()
	w.seen = seen
	w.mu.Unlock()
}

func round2(f float64) float64 { return float64(int(f*100+0.5)) / 100 }
