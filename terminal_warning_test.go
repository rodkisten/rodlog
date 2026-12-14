package rodlog

import (
	"strings"
	"testing"
)

func TestTerminalTokenWarning(t *testing.T) {
	s := TerminalStream{}
	line := terminalNPMTokenWarning + "\r\n"
	first := string(s.transformOutput([]byte(line)))
	second := string(s.transformOutput([]byte(line)))
	if !strings.Contains(first, "_authToken") || !strings.Contains(second, "#2") || !strings.HasSuffix(second, "\r\n") {
		t.Fatalf("unexpected warning output: %q %q", first, second)
	}
	raw := TerminalStream{NoColor: true}
	if got := string(raw.transformOutput([]byte(line))); got != line {
		t.Fatalf("raw output changed: %q", got)
	}
	unknown := "[WARN] authentication failed\n"
	if got, ok := s.terminalWarning(unknown); ok || got != unknown {
		t.Fatal("unknown warning consumed")
	}
}
