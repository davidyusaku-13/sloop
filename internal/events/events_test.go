package events

import (
	"sync"
	"testing"
)

func TestPublishReachesEverySubscriber(t *testing.T) {
	b := NewBus()
	a, c := b.Subscribe(4), b.Subscribe(4)
	defer a.Close()
	defer c.Close()

	b.Publish(Event{Type: CameraOnline, Camera: "phone"})
	for _, s := range []*Subscription{a, c} {
		e := <-s.C()
		if e.Type != CameraOnline || e.Camera != "phone" || e.Time.IsZero() {
			t.Errorf("got %+v", e)
		}
	}
}

func TestSlowSubscriberIsDroppedNotBlocking(t *testing.T) {
	b := NewBus()
	slow := b.Subscribe(2)
	fast := b.Subscribe(10)
	defer fast.Close()

	for range 5 { // must not block although slow reads nothing
		b.Publish(Event{Type: StorageStatus})
	}
	n := 0
	for range slow.C() {
		n++
	}
	if n != 2 || !slow.Lagged() {
		t.Errorf("slow subscriber: got %d events, lagged=%v; want 2 and true", n, slow.Lagged())
	}
	if len(fast.C()) != 5 {
		t.Errorf("fast subscriber got %d events, want 5", len(fast.C()))
	}
}

func TestCloseIsIdempotentAndStopsDelivery(t *testing.T) {
	b := NewBus()
	s := b.Subscribe(1)
	s.Close()
	s.Close()
	b.Publish(Event{Type: CameraOffline}) // must not panic on a closed channel
	if _, open := <-s.C(); open {
		t.Error("channel should be closed")
	}
	if s.Lagged() {
		t.Error("a closed subscription didn't lag")
	}
}

func TestNilBusIgnoresEvents(t *testing.T) {
	var b *Bus
	b.Publish(Event{Type: CameraOnline})
}

func TestConcurrentPublishAndSubscribe(t *testing.T) {
	b := NewBus()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				b.Publish(Event{Type: StorageStatus})
			}
		})
		wg.Go(func() {
			for range 20 {
				s := b.Subscribe(1)
				s.Close()
			}
		})
	}
	wg.Wait()
}
