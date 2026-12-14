package rodlog

import (
	"strings"
	"testing"
)

func TestTerminalComposer(t *testing.T) {
	s := TerminalStream{Width: func() int { return 58 }}
	s.composeTerminalLine("=== INSTALL DEPENDENCIES ===\n")
	if s.sectionTool != PNPM {
		t.Fatal("missing section context")
	}
	s.composeTerminalLine("⛅️ wrangler 4.161.0\n")
	if s.sectionTool != Tool("wrangler") {
		t.Fatal("missing automatic context")
	}
	got := s.composeTerminalLine("Uploaded jardim-api (4.82 sec)\n")
	if !strings.Contains(got, "4.82s") {
		t.Fatalf("deploy adapter not selected: %q", got)
	}
	got = s.composeTerminalLine("src/index.ts(2,4): error TS2322: Type 'number' is not assignable to type 'string'.\n")
	if !strings.Contains(got, "TS2322") || !strings.Contains(got, "Expected:") {
		t.Fatalf("diagnostic priority lost: %q", got)
	}
	line := "ordinary output\n"
	if got := s.composeTerminalLine(line); got != highlightTerminalLine(line, s.Colors) {
		t.Fatal("fallback changed")
	}
}
