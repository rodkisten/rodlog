package rodlog

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func TestStructuredStepResult(t *testing.T) {
	const marker = "step-result-test"

	begin := "\x1b]777;rodlog;" +
		marker + ";begin\x07"

	end := "\x1b]777;rodlog;" +
		marker + ";end\x07"

	event := "\x1b]777;rodlog;" +
		marker + ";cwd;result:30:7\x07"

	for split := 0; split <= len(event); split++ {
		s := TerminalStream{
			Marker: marker,
			Width:  func() int { return 100 },
		}

		s.TransformChunk([]byte(
			begin + "=== BUILD ===\n",
		))

		first := s.TransformChunk(
			[]byte(event[:split]),
		)

		second := s.TransformChunk(
			[]byte(event[split:]),
		)

		if len(first)+len(second) != 0 {
			t.Fatalf("metadata leaked at %d", split)
		}

		if !s.stepSourceDurationKnown ||
			s.stepSourceDuration != 30*time.Nanosecond {
			t.Fatalf("duration lost at %d", split)
		}

		if !s.stepExitKnown || s.stepExitCode != 7 {
			t.Fatalf("status lost at %d", split)
		}

		result := ansi.Strip(
			string(s.TransformChunk([]byte(end))),
		)

		if !strings.Contains(result, "0.00003ms") {
			t.Fatalf("precision lost: %q", result)
		}

		if !strings.Contains(result, "\u2715 7") {
			t.Fatalf("status missing: %q", result)
		}
	}
}

func TestInvalidStepResult(t *testing.T) {
	for _, value := range []string{
		"result:-1:0",
		"result:1:-1",
		"result:1:256",
		"result:1",
		"result:1:0:0",
		"result:abc:0",
		"result:9223372036854775808:0",
		"unrelated",
	} {
		if _, _, ok := decodeStepResultEvent(value); ok {
			t.Fatalf("accepted invalid payload: %q", value)
		}
	}
}

func TestStepResultOutsideActiveStep(t *testing.T) {
	s := TerminalStream{}

	s.applyStepResultEvent("result:30:0")

	if s.stepSourceDurationKnown || s.stepExitKnown {
		t.Fatal("unexpected result outside active step")
	}
}

func TestDimmedShellCommand(t *testing.T) {
	line := "$ go test ./...\r\n"

	got, ok := terminalShellCommand(
		line,
		Options{Color: true},
	)

	if !ok || ansi.Strip(got) != line {
		t.Fatalf("command changed: %q", got)
	}

	if !strings.HasPrefix(got, "\x1b[2m") {
		t.Fatalf("dim style missing: %q", got)
	}

	if !strings.HasSuffix(got, "\x1b[0m\r\n") {
		t.Fatalf("style reset missing: %q", got)
	}
}
