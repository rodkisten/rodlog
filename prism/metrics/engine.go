package metrics

import (
	"sync"
	"time"
)

// Engine retains a bounded ring of observations.
type Engine struct {
	mu      sync.RWMutex
	events  []Event
	next    int
	count   int
	window  time.Duration
	evicted time.Time
}

func New(capacity int, window time.Duration) *Engine {
	if capacity < 1 {
		capacity = 4096
	}

	if window <= 0 {
		window = time.Minute
	}

	return &Engine{
		events: make([]Event, capacity),
		window: window,
	}
}

func (e *Engine) Observe(event Event) {
	if event.Time.IsZero() {
		event.Time = time.Now()
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if e.count == len(e.events) {
		old := e.events[e.next].Time

		if old.After(e.evicted) {
			e.evicted = old
		}
	}

	e.events[e.next] = event
	e.next = (e.next + 1) % len(e.events)

	if e.count < len(e.events) {
		e.count++
	}
}

func (e *Engine) Snapshot(now time.Time) Snapshot {
	e.mu.RLock()

	events := append([]Event(nil), e.events[:e.count]...)
	window := e.window
	evicted := e.evicted

	e.mu.RUnlock()

	result := summarize(events, now, window)
	result.Truncated = !evicted.IsZero() &&
		!evicted.Before(now.Add(-window))

	return result
}
