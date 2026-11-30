package review

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 30, 1, 0, 0, 0, time.Local)

type recorder struct {
	m                *Maintainer
	started, updated []Item
	ended            []Item
	thumbs           map[string][]byte // latest thumbnail per item
	step             time.Duration
	at               time.Time
	frameNo          int
	objectStart      map[string]time.Time
}

func newRecorder(rules Rules) *recorder {
	r := &recorder{m: NewMaintainer("phone", rules), thumbs: map[string][]byte{}, step: 200 * time.Millisecond, at: t0, objectStart: map[string]time.Time{}}
	n := 0
	r.m.newID = func(time.Time) string { n++; return fmt.Sprintf("item%d", n) }
	keep := func(list *[]Item) func(Item) {
		return func(it Item) {
			*list = append(*list, it)
			if it.Thumb != nil {
				r.thumbs[it.ID] = it.Thumb
			}
		}
	}
	r.m.OnStart, r.m.OnUpdate, r.m.OnEnd = keep(&r.started), keep(&r.updated), keep(&r.ended)
	return r
}

// obj is an object detected on the current frame; "dog@door" is a dog in
// the door zone.
func (r *recorder) obj(id, label string, zones ...string) Object {
	if _, ok := r.objectStart[id]; !ok {
		r.objectStart[id] = r.at
	}
	return Object{ID: id, Label: label, Start: r.objectStart[id], Zones: zones, Detected: true}
}

// frames checks n frames in a row with the objects make returns.
func (r *recorder) frames(n int, make func() []Object) {
	for range n {
		r.frameNo++
		r.m.Frame(r.at, fmt.Appendf(nil, "frame%d", r.frameNo), make())
		r.at = r.at.Add(r.step)
	}
}

func (r *recorder) quiet(d time.Duration) { r.frames(int(d/r.step), func() []Object { return nil }) }

func TestAlertForPersonEndsAfterCutoff(t *testing.T) {
	r := newRecorder(DefaultRules())
	r.frames(10, func() []Object { return []Object{r.obj("p1", "person")} })
	last := r.at.Add(-r.step)
	if len(r.started) != 1 || r.started[0].Severity != Alert || r.started[0].End != nil {
		t.Fatalf("started = %+v, want one alert in progress", r.started)
	}
	if a := r.m.Active(); a == nil || a.ID != "item1" {
		t.Fatalf("Active = %+v, want item1", a)
	}
	r.quiet(39 * time.Second)
	if len(r.ended) != 0 {
		t.Fatalf("ended after 39 s: %+v", r.ended)
	}
	r.quiet(2 * time.Second)
	if len(r.ended) != 1 {
		t.Fatalf("ended = %+v, want the alert ended after the 40 s cutoff", r.ended)
	}
	e := r.ended[0]
	if !e.End.Equal(last) || !slices.Equal(e.Objects, []string{"person"}) || !slices.Equal(e.Detections, []string{"p1"}) {
		t.Errorf("ended = %+v, want person p1 ending at its last activity %v", e, last)
	}
	if r.m.Active() != nil {
		t.Error("an item is still active")
	}
}

func TestDetectionUpgradesToAlert(t *testing.T) {
	r := newRecorder(DefaultRules())
	r.frames(5, func() []Object { return []Object{r.obj("d1", "dog")} })
	if len(r.started) != 1 || r.started[0].Severity != Detection {
		t.Fatalf("started = %+v, want a detection", r.started)
	}
	r.frames(5, func() []Object { return []Object{r.obj("d1", "dog"), r.obj("p1", "person")} })
	if n := len(r.updated); n == 0 || r.updated[n-1].Severity != Alert {
		t.Fatalf("updated = %+v, want it to become an alert", r.updated)
	}
	r.quiet(45 * time.Second)
	if len(r.ended) != 1 || r.ended[0].ID != "item1" || !slices.Equal(r.ended[0].Objects, []string{"dog", "person"}) {
		t.Fatalf("ended = %+v, want one alert with the dog and the person", r.ended)
	}
}

func TestDetectionEndsAfterItsCutoff(t *testing.T) {
	r := newRecorder(DefaultRules())
	r.frames(5, func() []Object { return []Object{r.obj("d1", "dog")} })
	r.quiet(29 * time.Second)
	if len(r.ended) != 0 {
		t.Fatal("detection ended before its 30 s cutoff")
	}
	r.quiet(2 * time.Second)
	if len(r.ended) != 1 || r.ended[0].Severity != Detection {
		t.Fatalf("ended = %+v, want the detection", r.ended)
	}
}

func TestRequiredZones(t *testing.T) {
	rules := DefaultRules()
	rules.Alerts.RequiredZones = []string{"door"}
	r := newRecorder(rules)
	r.frames(5, func() []Object { return []Object{r.obj("p1", "person")} })
	if len(r.started) != 1 || r.started[0].Severity != Detection {
		t.Fatalf("person outside the zone: started = %+v, want a detection", r.started)
	}
	r.frames(5, func() []Object { return []Object{r.obj("p1", "person", "door")} })
	if n := len(r.updated); n == 0 || r.updated[n-1].Severity != Alert || !slices.Equal(r.updated[n-1].Zones, []string{"door"}) {
		t.Fatalf("person in the zone: updated = %+v, want an alert in door", r.updated)
	}

	rules.Detections.RequiredZones = []string{"door"}
	r = newRecorder(rules)
	r.frames(5, func() []Object { return []Object{r.obj("p1", "person")} })
	if len(r.started) != 0 {
		t.Fatalf("both levels need the zone: started = %+v, want nothing", r.started)
	}
}

func TestOnlyDetectedObjectsCount(t *testing.T) {
	r := newRecorder(DefaultRules())
	r.frames(5, func() []Object {
		o := r.obj("p1", "person")
		o.Detected = false // still tracked, not seen on this frame
		return []Object{o}
	})
	if len(r.started) != 0 {
		t.Fatalf("started = %+v, want nothing for an object not seen", r.started)
	}
}

func TestDisabledLevels(t *testing.T) {
	rules := DefaultRules()
	rules.Detections.Enabled = false
	r := newRecorder(rules)
	r.frames(5, func() []Object { return []Object{r.obj("d1", "dog")} })
	if len(r.started) != 0 {
		t.Fatalf("detections off: started = %+v", r.started)
	}
	r.frames(5, func() []Object { return []Object{r.obj("p1", "person")} })
	if len(r.started) != 1 || r.started[0].Severity != Alert {
		t.Fatalf("started = %+v, want an alert", r.started)
	}
}

// A dog that stays after the person leaves doesn't keep the alert open: the
// alert ends at the cutoff, and the dog carries on in a detection of its own.
func TestActivityAfterAlertBecomesDetection(t *testing.T) {
	r := newRecorder(DefaultRules())
	r.frames(10, func() []Object { return []Object{r.obj("p1", "person")} })
	personLeft := r.at.Add(-r.step)
	r.frames(5*10, func() []Object { return []Object{r.obj("d1", "dog")} }) // 10 s
	if len(r.ended) != 0 || len(r.started) != 1 {
		t.Fatalf("too early: started %d, ended %d", len(r.started), len(r.ended))
	}
	r.frames(5*35, func() []Object { return []Object{r.obj("d1", "dog")} }) // 35 s more
	if len(r.ended) != 1 || r.ended[0].ID != "item1" || !r.ended[0].End.Equal(personLeft) {
		t.Fatalf("ended = %+v, want the alert ended when the person left", r.ended)
	}
	if !slices.Equal(r.ended[0].Objects, []string{"person"}) {
		t.Errorf("alert objects = %v, want only the person; the dog arrived after", r.ended[0].Objects)
	}
	if len(r.started) != 2 || r.started[1].Severity != Detection || !slices.Equal(r.started[1].Objects, []string{"dog"}) {
		t.Fatalf("started = %+v, want a detection for the dog", r.started)
	}
	if a := r.m.Active(); a == nil || a.ID != r.started[1].ID {
		t.Fatalf("Active = %+v, want the dog's detection still in progress", a)
	}
	if r.thumbs[r.started[1].ID] == nil {
		t.Error("the dog's detection has no thumbnail")
	}
	r.quiet(31 * time.Second)
	if len(r.ended) != 2 || r.ended[1].Severity != Detection {
		t.Fatalf("ended = %+v, want the dog's detection to end too", r.ended)
	}
}

// When the alert activity comes back, the held detection folds into the alert.
func TestHeldDetectionJoinsResumedAlert(t *testing.T) {
	r := newRecorder(DefaultRules())
	r.frames(5, func() []Object { return []Object{r.obj("p1", "person")} })
	r.frames(25, func() []Object { return []Object{r.obj("d1", "dog")} })                       // 5 s
	r.frames(5, func() []Object { return []Object{r.obj("p1", "person"), r.obj("d1", "dog")} }) // back
	r.quiet(45 * time.Second)
	if len(r.ended) != 1 || len(r.started) != 1 || !slices.Equal(r.ended[0].Objects, []string{"dog", "person"}) {
		t.Fatalf("started %+v ended %+v, want one alert with the dog in it", r.started, r.ended)
	}
}

func TestThumbnailFollowsMostObjects(t *testing.T) {
	r := newRecorder(DefaultRules())
	r.frames(3, func() []Object { return []Object{r.obj("p1", "person")} })
	if string(r.thumbs["item1"]) != "frame1" {
		t.Fatalf("thumb = %q, want the first frame", r.thumbs["item1"])
	}
	r.frames(3, func() []Object { return []Object{r.obj("p1", "person"), r.obj("p2", "person")} })
	if string(r.thumbs["item1"]) != "frame4" {
		t.Fatalf("thumb = %q, want frame4, the first with two people", r.thumbs["item1"])
	}
	r.frames(3, func() []Object { return []Object{r.obj("p1", "person")} })
	if string(r.thumbs["item1"]) != "frame4" {
		t.Fatalf("thumb = %q, want it to stay on frame4", r.thumbs["item1"])
	}
	for _, it := range r.updated {
		if it.Thumb != nil && string(it.Thumb) != "frame4" {
			t.Errorf("update carried an unchanged thumbnail %q", it.Thumb)
		}
	}
	if a := r.m.Active(); a == nil || a.Thumb != nil || len(a.Detections) != 2 {
		t.Errorf("Active = %+v, want both people and no thumbnail", a)
	}
}

func TestStopEndsEverything(t *testing.T) {
	r := newRecorder(DefaultRules())
	r.frames(5, func() []Object { return []Object{r.obj("p1", "person")} })
	r.frames(10, func() []Object { return []Object{r.obj("d1", "dog")} })
	r.m.Stop()
	if len(r.ended) != 2 || r.m.Active() != nil {
		t.Fatalf("ended = %+v, want the alert and the held detection both ended", r.ended)
	}
	for _, e := range r.ended {
		if e.End == nil {
			t.Errorf("%s has no end", e.ID)
		}
	}
}
