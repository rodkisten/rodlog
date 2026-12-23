package rodlog

import (
	"testing"
	"time"
)

func TestSourceDurationParsing(t *testing.T) {
	cases := []struct {
		line string
		want time.Duration
		ok   bool
	}{
		{"RODLOG DURATION NS: 8000000\n", 8 * time.Millisecond, true},
		{"RODLOG DURATION NS: 148000000\r\n", 148 * time.Millisecond, true},
		{"RODLOG DURATION NS: 1240000000", 1240 * time.Millisecond, true},
		{"RODLOG DURATION NS: 0", 0, true},
		{"RODLOG DURATION NS: -1", 0, false},
		{"RODLOG DURATION NS: invalid", 0, false},
		{"RODLOG DURATION NS: 999999999999999999999", 0, false},
		{"ordinary output", 0, false},
	}

	for _, tc := range cases {
		got, ok := parseSourceDuration(tc.line)

		if got != tc.want || ok != tc.ok {
			t.Fatalf(
				"%q: got %v/%v; want %v/%v",
				tc.line, got, ok, tc.want, tc.ok,
			)
		}
	}
}

func TestSourceDurationPreferred(t *testing.T) {
	stream := TerminalStream{
		stepStarted:             time.Now().Add(-10 * time.Second),
		stepSourceDuration:      8 * time.Millisecond,
		stepSourceDurationKnown: true,
	}

	if got := stream.semanticStepDuration(); got != 8*time.Millisecond {
		t.Fatalf("unexpected duration: %v", got)
	}
}

func TestSourceDurationZero(t *testing.T) {
	stream := TerminalStream{
		stepStarted:             time.Now().Add(-time.Second),
		stepSourceDurationKnown: true,
	}

	if got := stream.semanticStepDuration(); got != 0 {
		t.Fatalf("unexpected duration: %v", got)
	}
}
