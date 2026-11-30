package detect

import (
	"crypto/rand"
	"encoding/hex"
	"math"
	"sort"
	"time"
)

// maxMatchDistance is how far, in shares of the frame, an object's center
// may move between two detections and still count as the same object.
// Frigate's centroid tracker has no such limit; without it, a person who
// leaves on one side and another who enters on the other become one object.
const maxMatchDistance = 0.3

// tracked is one object followed across frames, ported from Frigate's
// CentroidTracker (frigate/track/centroid_tracker.py).
type tracked struct {
	id        string
	label     string
	box       Object // latest detection
	hits      int    // detections in a row, until confirmed
	confirmed bool
	start     time.Time // first detection
	last      time.Time // latest detection
	best      Object    // detection in bestFrame
	bestFrame []byte
	bestAt    time.Time
	zones     zoneState
}

func (t *tracked) center() (float64, float64) { return t.box.X + t.box.W/2, t.box.Y + t.box.H/2 }

// tracker follows a camera's objects. Only the watcher's goroutine uses it.
type tracker struct {
	objs    []*tracked
	maxGone time.Duration
	newID   func(time.Time) string
}

func newTracker(maxGone time.Duration) *tracker {
	return &tracker{maxGone: maxGone, newID: newEventID}
}

// update matches one frame's detections to the tracked objects. It returns
// the objects that became confirmed in this frame and the ones that are gone.
func (tr *tracker) update(at time.Time, frame []byte, dets []Object) (confirmed, gone []*tracked) {
	matched := map[*tracked]bool{}
	used := make([]bool, len(dets))

	// Match each label separately, closest pairs first, like Frigate. Unlike
	// Frigate, every detection that isn't matched starts a new object.
	type pair struct {
		t    *tracked
		d    int
		dist float64
	}
	var pairs []pair
	for _, t := range tr.objs {
		tx, ty := t.center()
		for i, d := range dets {
			if d.Label != t.label {
				continue
			}
			dist := math.Hypot(d.X+d.W/2-tx, d.Y+d.H/2-ty)
			if dist <= maxMatchDistance {
				pairs = append(pairs, pair{t, i, dist})
			}
		}
	}
	sort.SliceStable(pairs, func(a, b int) bool { return pairs[a].dist < pairs[b].dist })
	for _, p := range pairs {
		if matched[p.t] || used[p.d] {
			continue
		}
		matched[p.t], used[p.d] = true, true
		if tr.hit(p.t, at, frame, dets[p.d]) {
			confirmed = append(confirmed, p.t)
		}
	}

	kept := tr.objs[:0]
	for _, t := range tr.objs {
		switch {
		case matched[t]:
			kept = append(kept, t)
		case !t.confirmed:
			// A new object must be seen in frames in a row; one miss drops it.
		case at.Sub(t.last) >= tr.maxGone:
			gone = append(gone, t)
		default:
			kept = append(kept, t)
		}
	}
	tr.objs = kept
	for i, d := range dets {
		if !used[i] {
			t := &tracked{id: tr.newID(at), label: d.Label, start: at}
			tr.objs = append(tr.objs, t)
			if tr.hit(t, at, frame, d) {
				confirmed = append(confirmed, t)
			}
		}
	}
	return confirmed, gone
}

// expire drops the objects not seen for maxGone, for when no frame is
// checked, and returns the confirmed ones among them.
func (tr *tracker) expire(now time.Time) (gone []*tracked) {
	kept := tr.objs[:0]
	for _, t := range tr.objs {
		if now.Sub(t.last) < tr.maxGone {
			kept = append(kept, t)
		} else if t.confirmed {
			gone = append(gone, t)
		}
	}
	tr.objs = kept
	return gone
}

// takeAll removes every object and returns the confirmed ones.
func (tr *tracker) takeAll() (gone []*tracked) {
	for _, t := range tr.objs {
		if t.confirmed {
			gone = append(gone, t)
		}
	}
	tr.objs = nil
	return gone
}

func (tr *tracker) active() bool {
	for _, t := range tr.objs {
		if t.confirmed {
			return true
		}
	}
	return false
}

// hit records a detection of t and reports whether t just became confirmed.
func (tr *tracker) hit(t *tracked, at time.Time, frame []byte, d Object) bool {
	t.box, t.last = d, at
	if t.bestFrame == nil || isBetterSnapshot(t.best, d) {
		t.best, t.bestFrame, t.bestAt = d, frame, at
	}
	if t.confirmed {
		return false
	}
	t.hits++
	if t.hits >= confirmFrames {
		t.confirmed = true
		return true
	}
	return false
}

// isBetterSnapshot reports whether next shows the object better than cur,
// as Frigate's is_better_thumbnail (frigate/util/image.py) decides it: a
// box cut off at the frame's edge never replaces one that isn't, and
// otherwise a score 0.05 higher or a box 10% larger wins.
func isBetterSnapshot(cur, next Object) bool {
	if onEdge(next) && !onEdge(cur) {
		return false
	}
	if next.Score > cur.Score+0.05 {
		return true
	}
	return next.W*next.H > cur.W*cur.H*1.1
}

// onEdge reports whether a box touches the frame's edge, where the object
// is probably cut off. Boxes are clipped to the frame, so touching means
// reaching 0 or 1.
func onEdge(o Object) bool {
	const e = 0.002
	return o.X <= e || o.Y <= e || o.X+o.W >= 1-e || o.Y+o.H >= 1-e
}

// newEventID makes an ID that sorts by time and is safe in a file name:
// 20261130-091502-3f9a1c.
func newEventID(at time.Time) string {
	b := make([]byte, 3)
	rand.Read(b)
	return at.Format("20060102-150405") + "-" + hex.EncodeToString(b)
}
