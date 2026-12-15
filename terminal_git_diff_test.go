package rodlog

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestGitDiffSourceHighlight(t *testing.T) {
	s := TerminalStream{}
	opts := Options{Color: true}
	s.terminalGitDiff("diff --git a/main.go b/main.go\n", opts)
	s.terminalGitDiff("+++ b/main.go\n", opts)
	line := "+const answer = 42\r\n"
	got, ok := s.terminalGitDiff(line, opts)
	if !ok || ansi.Strip(got) != line || got == line {
		t.Fatalf("invalid highlighted source: %q", got)
	}
}

func TestTerminalGitDiffPreservesPatch(t *testing.T) {
	s := TerminalStream{}
	opts := Options{Color: true}
	for _, line := range []string{"diff --git a/main.go b/main.go\r\n", "--- a/main.go\r\n", "+++ b/main.go\r\n", "@@ -1 +1 @@\r\n", "-old\r\n", "+new\r\n", " context\r\n"} {
		got, ok := s.terminalGitDiff(line, opts)
		if !ok || ansi.Strip(got) != line {
			t.Fatalf("patch changed: %q", got)
		}
	}
	s.terminalGitDiff("Done\n", opts)
	if _, ok := s.terminalGitDiff("+ package\n", opts); ok {
		t.Fatal("diff context leaked")
	}
}
