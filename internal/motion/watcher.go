package motion

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"log/slog"
	"sync"
	"time"

	"github.com/davidyusaku-13/sloop/internal/config"
	"github.com/davidyusaku-13/sloop/internal/events"
	"github.com/davidyusaku-13/sloop/internal/live"
)

// gapReset starts the background over when frames stop for this long, for
// example while the camera reconnects: the scene may have changed meanwhile.
const gapReset = 10 * time.Second

// Area is a box with motion, as a share of the frame's width and height
// (0 to 1), so it fits the picture at any size.
type Area struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// StartData is the Data of a motion.start event.
type StartData struct {
	Areas []Area `json:"areas"`
}

// EndData is the Data of a motion.end event: one motion period.
type EndData struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// Watcher runs motion detection on one camera's preview frames and
// publishes motion.start and motion.end. Motion ends after OffDelay seconds
// without any, as Frigate's motion OFF does.
type Watcher struct {
	camera string
	cfg    config.Motion
	frames *live.Broadcaster
	bus    *events.Bus
	log    *slog.Logger

	// OnEnd, when set before Run, is called with each finished period before
	// motion.end is published. Run calls it for an open period on shutdown
	// too, when event subscribers may already have stopped.
	OnEnd func(EndData)

	// Only Run's goroutine touches these.
	streak      int       // frames with motion in a row
	streakStart time.Time // the first of them

	mu      sync.Mutex
	active  bool
	start   time.Time // first motion of the current period
	last    time.Time // latest frame with motion
	areas   []Area    // motion boxes in the latest checked frame
	areasAt time.Time
}

// Areas returns the motion boxes found in the latest checked frame, and
// that frame's time. Object detection runs around them.
func (w *Watcher) Areas() ([]Area, time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.areas, w.areasAt
}

// confirmFrames is how many frames in a row must show motion before it
// counts. Frigate counts every frame; see observe.
const confirmFrames = 2

func NewWatcher(camera string, cfg config.Motion, frames *live.Broadcaster, bus *events.Bus, log *slog.Logger) *Watcher {
	return &Watcher{camera: camera, cfg: cfg, frames: frames, bus: bus, log: log.With("camera", camera)}
}

// Active reports whether there's motion now, and since when.
func (w *Watcher) Active() (bool, time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.active, w.start
}

// Run checks the newest preview frame cfg.FPS times a second until ctx
// ends. A period still open then is ended, so it's saved.
func (w *Watcher) Run(ctx context.Context) {
	tick := time.NewTicker(time.Second / time.Duration(w.cfg.FPS))
	defer tick.Stop()
	settings := Settings{
		Threshold:          w.cfg.Threshold,
		ContourArea:        w.cfg.ContourArea,
		FrameHeight:        w.cfg.FrameHeight,
		FrameAlpha:         w.cfg.FrameAlpha,
		LightningThreshold: w.cfg.LightningThreshold,
		ImproveContrast:    w.cfg.ImprovesContrast(),
		Masks:              w.cfg.ActiveMasks(),
	}
	var (
		det     *Detector
		frameAt time.Time
	)
	for {
		select {
		case <-ctx.Done():
			w.finish(time.Now())
			return
		case now := <-tick.C:
			frame, at := w.frames.Latest()
			if frame == nil || !at.After(frameAt) {
				w.expire(now)
				continue
			}
			if at.Sub(frameAt) > gapReset {
				det = nil
			}
			frameAt = at
			gray, stride, width, height, ok := luma(frame)
			if !ok {
				continue
			}
			if det == nil || det.srcW != width || det.srcH != height {
				det = NewDetector(settings, width, height)
			}
			boxes := det.Detect(gray, stride)
			if det.Calibrating() {
				// While the detector learns the scene (at start, or after the
				// light changed), what it finds is the change, not motion.
				boxes = nil
			}
			w.observe(at, boxes, width, height)
		}
	}
}

// luma decodes a JPEG and returns its brightness plane, which is all motion
// detection needs: JPEG stores it separately, so there's no color conversion.
func luma(frame []byte) (gray []uint8, stride, w, h int, ok bool) {
	img, err := jpeg.Decode(bytes.NewReader(frame))
	if err != nil {
		return nil, 0, 0, 0, false
	}
	b := img.Bounds()
	switch m := img.(type) {
	case *image.YCbCr:
		return m.Y, m.YStride, b.Dx(), b.Dy(), true
	case *image.Gray:
		return m.Pix, m.Stride, b.Dx(), b.Dy(), true
	}
	return nil, 0, 0, 0, false
}

func (w *Watcher) observe(at time.Time, boxes []Box, width, height int) {
	areas := make([]Area, len(boxes))
	for i, b := range boxes {
		areas[i] = Area{
			X: float64(b.X0) / float64(width),
			Y: float64(b.Y0) / float64(height),
			W: float64(b.X1-b.X0) / float64(width),
			H: float64(b.Y1-b.Y0) / float64(height),
		}
	}
	w.mu.Lock()
	w.areas, w.areasAt = areas, at
	w.mu.Unlock()
	if len(boxes) == 0 {
		w.streak = 0
		w.expire(at)
		return
	}
	// A single frame with motion is usually noise: sensor grain or exposure
	// flicker in a dim scene. Anything real stays in view for several frames,
	// so motion counts from the second frame in a row. A lone frame neither
	// starts a period nor keeps one going.
	w.streak++
	if w.streak == 1 {
		w.streakStart = at
	}
	if w.streak < confirmFrames {
		w.expire(at)
		return
	}
	w.mu.Lock()
	started := !w.active
	if started {
		w.active, w.start = true, w.streakStart
	}
	w.last = at
	w.mu.Unlock()
	if started {
		w.log.Info("motion started", "areas", len(areas))
		w.bus.Publish(events.Event{Type: events.MotionStart, Camera: w.camera, Time: at, Data: StartData{Areas: areas}})
	}
}

// expire ends the motion period once OffDelay has passed without motion.
func (w *Watcher) expire(now time.Time) {
	w.mu.Lock()
	due := w.active && now.Sub(w.last) >= time.Duration(w.cfg.OffDelay)*time.Second
	w.mu.Unlock()
	if due {
		w.finish(now)
	}
}

func (w *Watcher) finish(now time.Time) {
	w.mu.Lock()
	if !w.active {
		w.mu.Unlock()
		return
	}
	// The period ends at the last frame with motion; the off delay was only
	// waiting to be sure.
	data := EndData{Start: w.start, End: w.last}
	w.active = false
	w.mu.Unlock()
	w.log.Info("motion ended", "lasted", data.End.Sub(data.Start).Round(time.Second))
	if w.OnEnd != nil {
		w.OnEnd(data)
	}
	w.bus.Publish(events.Event{Type: events.MotionEnd, Camera: w.camera, Time: now, Data: data})
}
