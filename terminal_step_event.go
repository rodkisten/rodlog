package rodlog

import (
	"strconv"
	"strings"
	"time"
)

const stepResultEventPrefix = "result:"

func decodeStepResultEvent(
	payload string,
) (time.Duration, int, bool) {
	if !strings.HasPrefix(
		payload,
		stepResultEventPrefix,
	) {
		return 0, 0, false
	}

	parts := strings.Split(
		strings.TrimPrefix(
			payload,
			stepResultEventPrefix,
		),
		":",
	)

	if len(parts) != 2 {
		return 0, 0, false
	}

	ns, err := strconv.ParseInt(
		parts[0], 10, 64,
	)

	if err != nil || ns < 0 {
		return 0, 0, false
	}

	code, err := strconv.Atoi(parts[1])

	if err != nil || code < 0 || code > 255 {
		return 0, 0, false
	}

	return time.Duration(ns), code, true
}

func (s *TerminalStream) applyStepResultEvent(
	payload string,
) {
	if !s.active || s.stepLabel == "" {
		return
	}

	duration, code, ok :=
		decodeStepResultEvent(payload)

	if !ok {
		return
	}

	s.stepSourceDuration = duration
	s.stepSourceDurationKnown = true
	s.stepExitCode = code
	s.stepExitKnown = true
}
