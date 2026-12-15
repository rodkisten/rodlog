package rodlog

import (
	"strings"
	"testing"
)

func TestPromptOutsideCommandUnchanged(t *testing.T) {
	s := TerminalStream{Marker: "test", Width: func() int { return 58 }}
	line := "=== GITHUB REPOSITORIES ===\r\n"
	if got := string(s.transformOutput([]byte(line))); got != line {
		t.Fatalf("prompt modified: %q", got)
	}
}

func TestInteractiveOutputSuspendsActivity(t *testing.T) {
	s := TerminalStream{Marker: "test", active: true}
	s.transformOutput([]byte("[sudo] password: "))
	if !s.activityUnsafe {
		t.Fatal("activity must suspend during incomplete interactive output")
	}
}

func TestRenderedPTYLinesUseCRLF(t *testing.T) {
	s := TerminalStream{Marker: "test", active: true, Width: func() int { return 58 }}
	s.transformOutput([]byte("=== PNPM DEPENDENCIES ===\r\n"))
	got := string(s.transformOutput([]byte("Progress: resolved 617, reused 617, downloaded 0, added 615\r\n")))
	if strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") {
		t.Fatalf("bare LF in PTY output: %q", got)
	}
}
