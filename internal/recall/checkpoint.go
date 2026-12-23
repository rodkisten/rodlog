package recall

import (
	"bytes"
	"errors"
)

// Checkpoint is an in-memory snapshot of a completed session.
// It must not be persisted or logged.
type Checkpoint struct {
	Latest *Entry
	Failed *Entry
}

var ErrSessionActive = errors.New(
	"cannot transfer recall during an active command",
)

func cloneEntry(entry *Entry) *Entry {
	if entry == nil {
		return nil
	}

	result := *entry
	result.Output = bytes.Clone(entry.Output)

	return &result
}

// Checkpoint captures completed output at a command boundary.
func (s *Session) Checkpoint() (Checkpoint, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.active {
		return Checkpoint{}, ErrSessionActive
	}

	return Checkpoint{
		Latest: cloneEntry(s.latest),
		Failed: cloneEntry(s.failed),
	}, nil
}

// Destroy releases the contents of a temporary checkpoint.
func (c *Checkpoint) Destroy() {
	if c.Latest != nil {
		clear(c.Latest.Output)
	}

	if c.Failed != nil {
		clear(c.Failed.Output)
	}

	*c = Checkpoint{}
}

// Restore replaces completed output in an idle session.
func (s *Session) Restore(c Checkpoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.active {
		return ErrSessionActive
	}

	for _, entry := range []*Entry{
		c.Latest,
		c.Failed,
	} {
		if entry == nil {
			continue
		}

		if len(entry.Output) > s.limit {
			return ErrOverflow
		}

		if entry.Overflow && len(entry.Output) != 0 {
			return errors.New("invalid overflow checkpoint")
		}

		if entry.ExitKnown &&
			(entry.ExitCode < 0 || entry.ExitCode > 255) {
			return errors.New("invalid checkpoint exit status")
		}
	}

	if c.Failed != nil &&
		(!c.Failed.ExitKnown || c.Failed.ExitCode == 0) {
		return errors.New("invalid failed checkpoint")
	}

	latest := cloneEntry(c.Latest)
	failed := cloneEntry(c.Failed)

	if s.latest != nil {
		clear(s.latest.Output)
	}

	if s.failed != nil {
		clear(s.failed.Output)
	}

	s.latest = latest
	s.failed = failed

	return nil
}
