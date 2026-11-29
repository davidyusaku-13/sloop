// Package live shares a camera's preview frames with any number of viewers.
package live

import (
	"sync"
	"time"
)

// Broadcaster keeps the latest JPEG frame and fans new frames out to
// subscribers. Slow subscribers skip frames instead of blocking the camera.
type Broadcaster struct {
	mu     sync.Mutex
	latest []byte
	at     time.Time
	subs   map[chan []byte]struct{}
}

func NewBroadcaster() *Broadcaster {
	return &Broadcaster{subs: make(map[chan []byte]struct{})}
}

// Publish stores frame as the latest frame and sends it to every subscriber.
// The caller must not modify frame afterwards.
func (b *Broadcaster) Publish(frame []byte) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.latest, b.at = frame, time.Now()
	for ch := range b.subs {
		select {
		case ch <- frame:
		default: // viewer is behind; it gets the next frame instead
		}
	}
}

// Latest returns the most recent frame and when it arrived, or nil.
func (b *Broadcaster) Latest() ([]byte, time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.latest, b.at
}

// Subscribe returns a channel of frames and a function that ends the subscription.
func (b *Broadcaster) Subscribe() (<-chan []byte, func()) {
	ch := make(chan []byte, 1)
	b.mu.Lock()
	b.subs[ch] = struct{}{}
	b.mu.Unlock()
	return ch, func() {
		b.mu.Lock()
		delete(b.subs, ch)
		b.mu.Unlock()
	}
}
