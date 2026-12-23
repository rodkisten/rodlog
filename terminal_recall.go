package rodlog

import (
	"strconv"
	"strings"
)

const recallEventPrefix = "recall:"

func (s *TerminalStream) applyRecallEvent(
	payload string,
) bool {
	if !strings.HasPrefix(
		payload,
		recallEventPrefix,
	) {
		return false
	}

	if s.Recall == nil || !s.active {
		return true
	}

	event := strings.TrimPrefix(
		payload,
		recallEventPrefix,
	)

	if event == "exclude" {
		s.Recall.Exclude()
		return true
	}

	if strings.HasPrefix(event, "exit:") {
		raw := strings.TrimPrefix(
			event,
			"exit:",
		)

		code, err := strconv.Atoi(raw)

		if err == nil &&
			code >= 0 &&
			code <= 255 &&
			strconv.Itoa(code) == raw {
			s.recallExitCode = code
			s.recallExitKnown = true
		}
	}

	return true
}

func (s *TerminalStream) recallBoundary(
	begin bool,
) {
	if s.Recall == nil {
		return
	}

	if begin {
		s.recallExitCode = 0
		s.recallExitKnown = false
		s.Recall.Begin(s.alternate)
		return
	}

	if s.active {
		s.Recall.End(
			s.recallExitCode,
			s.recallExitKnown,
		)
	}

	s.recallExitCode = 0
	s.recallExitKnown = false
}
