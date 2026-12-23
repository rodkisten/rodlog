package rodlog

import (
	"strconv"
	"strings"
	"time"
)

const sourceDurationPrefix = "RODLOG DURATION NS: "

func parseSourceDuration(line string) (time.Duration, bool) {
	line = strings.TrimSpace(line)

	if !strings.HasPrefix(line, sourceDurationPrefix) {
		return 0, false
	}

	raw := strings.TrimPrefix(line, sourceDurationPrefix)

	value, err := strconv.ParseInt(raw, 10, 64)

	if err != nil || value < 0 {
		return 0, false
	}

	return time.Duration(value), true
}

func (s *TerminalStream) semanticStepDuration() time.Duration {
	if s.stepSourceDurationKnown {
		return s.stepSourceDuration
	}

	return time.Since(s.stepStarted)
}
