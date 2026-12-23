package recall

import (
	"bytes"
	"errors"
	"sync"
	"time"
)

const DefaultMaxBytes = 10 * 1024 * 1024

var (
	ErrUnavailable = errors.New(
		"no completed command output available",
	)

	ErrOverflow = errors.New(
		"last command exceeded capture limit",
	)
)

type Entry struct {
	Output     []byte
	StartedAt  time.Time
	FinishedAt time.Time
	ExitCode   int
	ExitKnown  bool
	Overflow   bool
}

type Session struct {
	mu       sync.RWMutex
	limit    int
	active   bool
	excluded bool
	current  Entry
	latest   *Entry
	failed   *Entry
}

func New(limit int) *Session {
	if limit <= 0 || limit > DefaultMaxBytes {
		limit = DefaultMaxBytes
	}

	return &Session{
		limit: limit,
	}
}

func (s *Session) Begin(excluded bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	clear(s.current.Output)

	s.active = true
	s.excluded = excluded

	s.current = Entry{
		StartedAt: time.Now(),
	}
}

func (s *Session) Exclude() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.active {
		return
	}

	clear(s.current.Output)

	s.current.Output = nil
	s.excluded = true
}

func (s *Session) Observe(data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.active ||
		s.excluded ||
		s.current.Overflow {
		return
	}

	remaining := s.limit -
		len(s.current.Output)

	if len(data) > remaining {
		clear(s.current.Output)

		s.current.Output = nil
		s.current.Overflow = true

		return
	}

	s.current.Output = append(
		s.current.Output,
		data...,
	)
}

func (s *Session) End(
	code int,
	known bool,
) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.active {
		return
	}

	s.active = false

	if s.excluded {
		clear(s.current.Output)
		s.current = Entry{}
		return
	}

	s.current.FinishedAt = time.Now()
	s.current.ExitCode = code
	s.current.ExitKnown = known

	entry := s.current
	s.latest = &entry

	if known && code != 0 {
		s.failed = &entry
	}

	s.current = Entry{}
}

func (s *Session) Last(
	failed bool,
) (Entry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry := s.latest

	if failed {
		entry = s.failed
	}

	if entry == nil {
		return Entry{}, ErrUnavailable
	}

	if entry.Overflow {
		return Entry{}, ErrOverflow
	}

	result := *entry

	result.Output = bytes.Clone(
		entry.Output,
	)

	return result, nil
}

func (s *Session) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	clear(s.current.Output)

	if s.latest != nil {
		clear(s.latest.Output)
	}

	if s.failed != nil {
		clear(s.failed.Output)
	}

	s.active = false
	s.excluded = false
	s.current = Entry{}
	s.latest = nil
	s.failed = nil
}
