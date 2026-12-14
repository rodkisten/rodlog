package rodlog

import (
	"strings"
	"testing"
)

func TestTerminalSectionSpacing(t *testing.T) {
	for _, ending := range []string{"\n", "\r\n"} {
		s := TerminalStream{Width: func() int { return 58 }}
		got := s.composeTerminalLine("=== FORMAT ===" + ending)
		if !strings.HasPrefix(got, ending) || strings.HasPrefix(got, ending+ending) {
			t.Fatalf("expected one leading blank row: %q", got)
		}
		s.NoPill = true
		if got := s.composeTerminalLine("=== FORMAT ===" + ending); strings.HasPrefix(got, ending) {
			t.Fatalf("spacing applied to disabled pills: %q", got)
		}
	}
}
