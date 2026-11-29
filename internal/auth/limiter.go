package auth

import (
	"sync"
	"time"
)

const (
	maxFailures   = 5
	failureWindow = 15 * time.Minute
	blockFor      = 15 * time.Minute
)

// limiter blocks an IP address after too many failed logins.
type limiter struct {
	mu      sync.Mutex
	entries map[string]*attempts
}

type attempts struct {
	failures     int
	first        time.Time
	blockedUntil time.Time
}

func newLimiter() *limiter { return &limiter{entries: map[string]*attempts{}} }

// blocked reports whether ip may not try again yet, and for how long.
func (l *limiter) blocked(ip string, now time.Time) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.entries[ip]
	if !ok || !now.Before(a.blockedUntil) {
		return 0, false
	}
	return a.blockedUntil.Sub(now), true
}

func (l *limiter) fail(ip string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.prune(now)
	a, ok := l.entries[ip]
	if !ok || now.Sub(a.first) > failureWindow {
		a = &attempts{first: now}
		l.entries[ip] = a
	}
	a.failures++
	if a.failures >= maxFailures {
		a.blockedUntil = now.Add(blockFor)
	}
}

func (l *limiter) succeed(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, ip)
}

// prune drops entries that no longer matter, so the map can't grow forever.
func (l *limiter) prune(now time.Time) {
	for ip, a := range l.entries {
		if now.Sub(a.first) > failureWindow && !now.Before(a.blockedUntil) {
			delete(l.entries, ip)
		}
	}
}
