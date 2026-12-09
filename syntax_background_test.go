package rodlog

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestStripSyntaxBackground(t *testing.T) {
	input := "\x1b[38;2;40;47;100;48;2;1;2;3mhello\x1b[0m"
	want := "\x1b[38;2;40;47;100mhello\x1b[0m"
	if got := stripSyntaxBackground(input); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSyntaxPreservesCommandText(t *testing.T) {
	for _, input := range []string{"vite build", "npm ci", "tsc --noEmit --pretty false", "pnpm  --filter @orb/api build"} {
		got, err := SyntaxHighlight(input, "bash")
		if err != nil || ansi.Strip(got) != input {
			t.Fatalf("input %q: got %q, err %v", input, got, err)
		}
	}
}
