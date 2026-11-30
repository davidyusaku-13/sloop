// Package review groups a camera's tracked objects into review items, alerts
// and detections, like Frigate's review segments (frigate/review).
//
// An item starts when an object that counts as an alert or a detection is
// seen, and lasts while such objects keep being seen, until a cutoff time
// passes without one. A person entering a required zone, for example, makes
// the item an alert. Detection-level activity after an alert's last alert
// activity doesn't keep the alert open: it's held, and becomes its own
// detection items when the alert ends.
package review

import (
	"crypto/rand"
	"encoding/hex"
	"slices"
	"sync"
	"time"
)

// Severity is how important an item is.
type Severity string

const (
	Alert     Severity = "alert"
	Detection Severity = "detection"
)

// Level is the rule for one severity, like Frigate's review.alerts and
// review.detections.
type Level struct {
	Enabled bool
	// Labels are the labels that count. Nil means all of them.
	Labels []string
	// RequiredZones, when set, means an object counts only while it's in
	// one of them.
	RequiredZones []string
	// Cutoff ends an item this long after its last activity.
	Cutoff time.Duration
}

// Rules are a camera's review settings.
type Rules struct {
	Alerts, Detections Level
}

// DefaultRules are Frigate's defaults: people and cars are alerts, other
// objects detections; alerts end 40 s and detections 30 s after their last
// activity.
func DefaultRules() Rules {
	return Rules{
		Alerts:     Level{Enabled: true, Labels: []string{"person", "car"}, Cutoff: 40 * time.Second},
		Detections: Level{Enabled: true, Cutoff: 30 * time.Second},
	}
}

// Object is one tracked object on a checked frame.
type Object struct {
	ID    string
	Label string
	Start time.Time
	// Zones are the zones it's in now.
	Zones []string
	// Detected is true when it was found on this frame, not only still
	// tracked.
	Detected bool
}

// severity is the severity an object counts for on this frame, ported from
// get_review_severity in frigate/review/severity.py. Frigate also skips
// stationary objects and ones that never moved; Sloop doesn't track either
// yet, and only passes confirmed objects, which stands in for Frigate's
// false-positive check.
func (r Rules) severity(o Object) Severity {
	if !o.Detected {
		return ""
	}
	if r.Alerts.Enabled && slices.Contains(r.Alerts.Labels, o.Label) && inZones(r.Alerts.RequiredZones, o.Zones) {
		return Alert
	}
	if r.Detections.Enabled && (r.Detections.Labels == nil || slices.Contains(r.Detections.Labels, o.Label)) &&
		inZones(r.Detections.RequiredZones, o.Zones) {
		return Detection
	}
	return ""
}

func inZones(required, current []string) bool {
	if len(required) == 0 {
		return true
	}
	for _, z := range current {
		if slices.Contains(required, z) {
			return true
		}
	}
	return false
}

// Item is one review item.
type Item struct {
	ID       string    `json:"id"`
	Camera   string    `json:"camera"`
	Start    time.Time `json:"start"`
	Severity Severity  `json:"severity"`
	// End is nil while the item is in progress.
	End *time.Time `json:"end"`
	// Objects are the labels seen, sorted.
	Objects []string `json:"objects"`
	// Detections are the IDs of the tracked objects in the item.
	Detections []string `json:"detections"`
	// Zones are the zones its objects were in, in order.
	Zones []string `json:"zones"`
	// Thumb is the preview frame (JPEG) to show for the item. Callbacks get
	// it only when it changed since the last call; it's never published.
	Thumb []byte `json:"-"`
}

// segment is an item being built, ported from PendingReviewSegment.
type segment struct {
	id            string
	start         time.Time
	severity      Severity
	detections    []string          // object IDs, in order
	labels        map[string]string // object ID to label
	zones         []string
	lastAlert     time.Time // zero until there's alert activity
	lastDetection time.Time
	frameActive   int    // objects in thumb
	thumb         []byte // new since the last callback
	hasThumb      bool
	// pending is detection-level activity after the last alert activity,
	// split by the detection cutoff. It's published when the alert ends.
	pending []*segment
}

func newSegment(id string, at time.Time, sev Severity) *segment {
	s := &segment{id: id, start: at, severity: sev, labels: map[string]string{}, lastDetection: at}
	if sev == Alert {
		s.lastAlert = at
	}
	return s
}

// add adds an object's label and zones, and reports whether that changed
// the segment.
func (s *segment) add(o Object) bool {
	changed := false
	if _, ok := s.labels[o.ID]; !ok {
		s.labels[o.ID] = o.Label
		s.detections = append(s.detections, o.ID)
		changed = true
	}
	for _, z := range o.Zones {
		if !slices.Contains(s.zones, z) {
			s.zones = append(s.zones, z)
			changed = true
		}
	}
	return changed
}

// merge takes in a held detection's objects and zones.
func (s *segment) merge(p *segment) {
	for _, id := range p.detections {
		if _, ok := s.labels[id]; !ok {
			s.labels[id] = p.labels[id]
			s.detections = append(s.detections, id)
		}
	}
	for _, z := range p.zones {
		if !slices.Contains(s.zones, z) {
			s.zones = append(s.zones, z)
		}
	}
}

func (s *segment) setThumb(frame []byte, objects int) {
	if frame == nil {
		return
	}
	s.thumb, s.hasThumb, s.frameActive = frame, true, objects
}

// item returns the segment as an Item, with End set when ended, and hands
// over a new thumbnail.
func (s *segment) item(camera string, ended bool) Item {
	it := Item{
		ID: s.id, Camera: camera, Start: s.start, Severity: s.severity,
		Detections: slices.Clone(s.detections), Zones: append([]string{}, s.zones...), Thumb: s.thumb,
	}
	if it.Detections == nil {
		it.Detections = []string{}
	}
	for _, id := range s.detections {
		if l := s.labels[id]; !slices.Contains(it.Objects, l) {
			it.Objects = append(it.Objects, l)
		}
	}
	slices.Sort(it.Objects)
	if it.Objects == nil {
		it.Objects = []string{}
	}
	if ended {
		end := s.lastDetection
		if s.severity == Alert {
			end = s.lastAlert
		}
		it.End = &end
	}
	s.thumb = nil
	return it
}

// Maintainer builds one camera's review items from its tracked objects,
// like Frigate's ReviewSegmentMaintainer.
type Maintainer struct {
	camera string
	rules  Rules
	newID  func(time.Time) string

	// OnStart, OnUpdate and OnEnd, when set before the first Frame, are
	// called as items start, change and end. They're called while the
	// maintainer is locked, so they must not call it.
	OnStart, OnUpdate, OnEnd func(Item)

	mu     sync.Mutex
	active *segment
}

func NewMaintainer(camera string, rules Rules) *Maintainer {
	return &Maintainer{camera: camera, rules: rules, newID: newID}
}

// Active returns the item in progress, if any, without its thumbnail.
func (m *Maintainer) Active() *Item {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return nil
	}
	thumb := m.active.thumb
	it := m.active.item(m.camera, false)
	m.active.thumb = thumb // still owed to the next callback
	it.Thumb = nil
	return &it
}

// Frame updates the items with the tracked objects on one checked frame.
// frame is the preview frame (JPEG) they're on, for thumbnails.
func (m *Maintainer) Frame(at time.Time, frame []byte, objs []Object) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active != nil {
		m.update(m.active, at, frame, objs)
	} else {
		m.startIfActive(at, frame, objs)
	}
}

// Stop ends the item in progress and any held detections, for shutdown.
func (m *Maintainer) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s := m.active; s != nil {
		m.end(s)
		m.publishPending(s, time.Time{})
	}
}

func (m *Maintainer) categorize(objs []Object) (alerts, detections []Object) {
	for _, o := range objs {
		switch m.rules.severity(o) {
		case Alert:
			alerts = append(alerts, o)
		case Detection:
			detections = append(detections, o)
		}
	}
	return alerts, detections
}

// startIfActive starts an item when an object counts, ported from
// check_if_new_segment.
func (m *Maintainer) startIfActive(at time.Time, frame []byte, objs []Object) {
	alerts, detections := m.categorize(objs)
	if len(alerts)+len(detections) == 0 {
		return
	}
	sev := Detection
	if len(alerts) > 0 {
		sev = Alert
	}
	s := newSegment(m.newID(at), at, sev)
	for _, o := range append(alerts, detections...) {
		s.add(o)
	}
	s.setThumb(frame, len(alerts)+len(detections))
	m.active = s
	m.call(m.OnStart, s.item(m.camera, false))
}

// update continues or ends the item in progress, ported from
// update_existing_segment.
func (m *Maintainer) update(s *segment, at time.Time, frame []byte, objs []Object) {
	alerts, detections := m.categorize(objs)
	active := len(alerts) + len(detections)
	if active > 0 {
		changed, newThumb := false, false
		if len(alerts) > 0 {
			if at.After(s.lastAlert) {
				s.lastAlert = at
			}
			if s.severity != Alert {
				s.severity = Alert
				changed, newThumb = true, true
			}
			// Alert activity resumed, so the held detection activity falls
			// within this alert.
			for _, p := range s.pending {
				s.merge(p)
				changed = true
			}
			s.pending = nil
		}
		if len(detections) > 0 && at.After(s.lastDetection) {
			s.lastDetection = at
		}
		for _, o := range alerts {
			changed = s.add(o) || changed
		}
		var held []Object
		for _, o := range detections {
			if s.severity == Alert {
				// Detection-level objects seen after the alert's last alert
				// activity are held for a detection of their own; they join
				// the alert only if they started while it was active.
				if !s.lastAlert.IsZero() && at.After(s.lastAlert) {
					held = append(held, o)
				}
				if o.Start.After(s.lastAlert) {
					continue
				}
			}
			changed = s.add(o) || changed
		}
		if len(held) > 0 {
			m.hold(s, at, frame, held)
		}
		if active > s.frameActive {
			changed, newThumb = true, true
		}
		if newThumb {
			s.setThumb(frame, active)
		}
		if changed {
			m.call(m.OnUpdate, s.item(m.camera, false))
		}
	} else if !s.hasThumb && frame != nil {
		s.setThumb(frame, 0)
		m.call(m.OnUpdate, s.item(m.camera, false))
	}

	switch {
	case s.severity == Alert && !s.lastAlert.IsZero() && at.After(s.lastAlert.Add(m.rules.Alerts.Cutoff)):
		// Detection-level activity doesn't keep an alert open; it carries on
		// in a detection of its own.
		m.end(s)
		m.publishPending(s, at.Add(-m.rules.Detections.Cutoff))
	case active == 0 && s.severity == Detection && at.After(s.lastDetection.Add(m.rules.Detections.Cutoff)):
		m.end(s)
	}
}

// hold keeps detection-level activity seen after an alert's last alert
// activity, starting a new held detection when it's been longer than the
// detection cutoff since the previous one. Ported from
// _track_pending_detection.
func (m *Maintainer) hold(s *segment, at time.Time, frame []byte, objs []Object) {
	var p *segment
	if n := len(s.pending); n > 0 {
		p = s.pending[n-1]
	}
	if p == nil || at.After(p.lastDetection.Add(m.rules.Detections.Cutoff)) {
		p = newSegment(m.newID(at), at, Detection)
		s.pending = append(s.pending, p)
	}
	p.lastDetection = at
	for _, o := range objs {
		p.add(o)
	}
	if len(objs) > p.frameActive {
		p.setThumb(frame, len(objs))
	}
}

// publishPending starts the detections held during an ended alert. One with
// activity after ongoingSince stays in progress; a zero ongoingSince ends
// them all. Ported from _publish_pending_detections.
func (m *Maintainer) publishPending(s *segment, ongoingSince time.Time) {
	for _, p := range s.pending {
		m.active = p
		m.call(m.OnStart, p.item(m.camera, false))
		if ongoingSince.IsZero() || p.lastDetection.Before(ongoingSince) {
			m.end(p)
		}
	}
	s.pending = nil
}

func (m *Maintainer) end(s *segment) {
	m.call(m.OnEnd, s.item(m.camera, true))
	if m.active == s {
		m.active = nil
	}
}

func (m *Maintainer) call(fn func(Item), it Item) {
	if fn != nil {
		fn(it)
	}
}

// newID makes an ID like tracked objects': the start time and 6 random hex
// digits, safe to use in a file name.
func newID(at time.Time) string {
	b := make([]byte, 3)
	rand.Read(b)
	return at.Format("20060102-150405") + "-" + hex.EncodeToString(b)
}
