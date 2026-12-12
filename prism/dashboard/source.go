package dashboard

import (
	"sync"
	"time"

	"github.com/rodkisten/rodlog/prism/metrics"
)

// Source decouples telemetry ingestion from terminal rendering.
type Source struct {
	mu         sync.RWMutex
	engine     *metrics.Engine
	recent     []metrics.Event
	total      uint64
	finished   bool
	finishedAt time.Time
	err        error
}

type SourceSnapshot struct {
	Metrics  metrics.Snapshot
	Recent   []metrics.Event
	Total    uint64
	Finished bool
	Err      error
}

func NewSource() *Source {
	return &Source{
		engine: metrics.New(8192, time.Minute),
		recent: make([]metrics.Event, 0, 200),
	}
}

func (s *Source) Observe(event metrics.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.engine.Observe(event)
	s.total++

	if len(s.recent) == cap(s.recent) {
		copy(s.recent, s.recent[1:])
		s.recent = s.recent[:len(s.recent)-1]
	}

	s.recent = append(s.recent, event)
}

func (s *Source) Finish(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.finished = true
	s.finishedAt = time.Now()
	s.err = err
}

func (s *Source) Snapshot(now time.Time) SourceSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.finished && now.After(s.finishedAt) {
		now = s.finishedAt
	}

	return SourceSnapshot{
		Metrics:  s.engine.Snapshot(now),
		Recent:   append([]metrics.Event(nil), s.recent...),
		Total:    s.total,
		Finished: s.finished,
		Err:      s.err,
	}
}
