// Package events is Sloop's in-process event bus. Producers (cameras, storage,
// login) publish events; consumers (the WebSocket, and later MQTT and
// notifications) subscribe to them.
package events

import (
	"sync"
	"time"
)

// Event types.
const (
	CameraOnline     = "camera.online"
	CameraOffline    = "camera.offline"
	CameraRestarting = "camera.restarting"

	StorageStatus  = "storage.status"
	StorageLow     = "storage.low"
	StorageOK      = "storage.ok"
	StorageDeleted = "storage.deleted"

	// RecordingAdded means a segment finished and is in the catalog.
	RecordingAdded = "recording.added"

	// MotionStart and MotionEnd bracket a motion period. MotionEnd comes
	// motion.off_delay seconds after the last motion and carries the period.
	MotionStart = "motion.start"
	MotionEnd   = "motion.end"

	// ObjectStart and ObjectEnd bracket the time a tracked object (a person,
	// a car, ...) was in view. ObjectEnd carries its best detection.
	// ObjectUpdate comes between them when the zones it's in change.
	ObjectStart  = "object.start"
	ObjectUpdate = "object.update"
	ObjectEnd    = "object.end"

	// ReviewStart, ReviewUpdate and ReviewEnd follow a review item (an
	// alert or a detection) as it starts, changes and ends. They carry the
	// item.
	ReviewStart  = "review.start"
	ReviewUpdate = "review.update"
	ReviewEnd    = "review.end"

	Login       = "auth.login"
	LoginFailed = "auth.login_failed"
	// UserChanged means a user's role or password changed, or the user was
	// removed. Open connections of that user should start over.
	UserChanged = "auth.user_changed"
)

type Event struct {
	Type   string    `json:"type"`
	Time   time.Time `json:"time"`
	Camera string    `json:"camera,omitempty"`
	// Data holds type-specific details. It must be safe to encode as JSON and
	// must not be changed after publishing, because subscribers share it.
	Data any `json:"data,omitempty"`
}

// Bus delivers each published event to every subscriber.
//
// Publishing never blocks. A subscriber that falls more than its buffer
// behind is dropped: its channel is closed, so it knows it missed events
// and can start over from a fresh snapshot, instead of silently missing,
// say, a camera going offline.
type Bus struct {
	mu   sync.Mutex
	subs map[*Subscription]struct{}
	now  func() time.Time
}

func NewBus() *Bus {
	return &Bus{subs: map[*Subscription]struct{}{}, now: time.Now}
}

type Subscription struct {
	bus *Bus
	ch  chan Event
	// lagged is set when the subscription was dropped for falling behind.
	lagged bool
}

// C returns the channel events arrive on. It's closed when the subscription
// ends, either through Close or because it fell behind (see Lagged).
func (s *Subscription) C() <-chan Event { return s.ch }

// Lagged reports whether the subscription was dropped for falling behind.
// Only meaningful after C is closed.
func (s *Subscription) Lagged() bool {
	s.bus.mu.Lock()
	defer s.bus.mu.Unlock()
	return s.lagged
}

// Close ends the subscription. It's safe to call more than once.
func (s *Subscription) Close() {
	s.bus.mu.Lock()
	defer s.bus.mu.Unlock()
	if _, ok := s.bus.subs[s]; ok {
		delete(s.bus.subs, s)
		close(s.ch)
	}
}

// Subscribe returns a subscription that can hold buffer undelivered events.
func (b *Bus) Subscribe(buffer int) *Subscription {
	s := &Subscription{bus: b, ch: make(chan Event, max(buffer, 1))}
	b.mu.Lock()
	b.subs[s] = struct{}{}
	b.mu.Unlock()
	return s
}

// Publish sends an event to all subscribers. It sets Time if it's zero.
// A nil Bus ignores events, so producers work without one.
func (b *Bus) Publish(e Event) {
	if b == nil {
		return
	}
	if e.Time.IsZero() {
		e.Time = b.now()
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for s := range b.subs {
		select {
		case s.ch <- e:
		default:
			s.lagged = true
			delete(b.subs, s)
			close(s.ch)
		}
	}
}
