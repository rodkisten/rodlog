package rodlog

import (
	"strings"
	"testing"

	"github.com/rodkisten/rodlog/ui"
)

func TestRustSectionContext(t *testing.T) {
	s := TerminalStream{Width: func() int { return 58 }}
	s.composeTerminalLine("=== RUST FORMAT ===\n")
	for _, title := range []string{"TYPECHECK", "TESTS"} {
		got := s.composeTerminalLine("=== "+title+" ===\n")
		if !strings.Contains(got, " "+string(ui.Rust)+" ") || s.sectionTests {
			t.Fatalf("wrong Rust context: %q", got)
		}
	}
	got := s.composeTerminalLine("=== VITEST TESTS ===\n")
	if !strings.Contains(got, " "+string(ui.Vitest)+" ") || !s.sectionTests {
		t.Fatalf("explicit origin must win: %q", got)
	}
}
