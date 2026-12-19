package hfproxy

import (
	"sync"
	"time"
)

// breaker is a consecutive-failure circuit breaker. After threshold upstream
// outages in a row it opens for cooldown and rejects calls immediately; then
// it lets one trial call through (half-open) and closes again on success.
type breaker struct {
	mu        sync.Mutex
	threshold int
	cooldown  time.Duration
	now       func() time.Time

	failures  int
	openUntil time.Time
	trial     bool // a half-open trial call is in flight
}

func newBreaker(threshold int, cooldown time.Duration, now func() time.Time) *breaker {
	return &breaker{threshold: threshold, cooldown: cooldown, now: now}
}

// allow reports whether a call may proceed and, if not, how long to wait.
func (b *breaker) allow() (bool, time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.failures < b.threshold {
		return true, 0
	}
	now := b.now()
	if now.Before(b.openUntil) {
		return false, b.openUntil.Sub(now)
	}
	if b.trial {
		return false, b.cooldown
	}
	b.trial = true
	return true, 0
}

// record reports the outcome of an allowed call. Only outages count as
// failures; client errors such as 404 mean Hugging Face is healthy.
func (b *breaker) record(outage bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.trial = false
	if !outage {
		b.failures = 0
		return
	}
	b.failures++
	if b.failures >= b.threshold {
		b.openUntil = b.now().Add(b.cooldown)
	}
}
