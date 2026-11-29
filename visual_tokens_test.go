package rodlog

import (
	"strings"
	"testing"
)

func TestRenderCommandSurfacePreservesSemanticANSI(t *testing.T) {
	opts := Options{Color: true}
	command := "pnpm " + wrapANSI("1;36", "build") + " --prod"
	got := renderCommandSurface(command, opts)

	if !strings.Contains(got, "\x1b[2;"+commandSurfaceBackground+"m") {
		t.Fatalf("missing graphite command surface: %q", got)
	}
	if !strings.Contains(got, "\x1b[1;36mbuild\x1b[0m") {
		t.Fatalf("semantic command color was lost: %q", got)
	}
	if !strings.Contains(got, "\x1b[0m\x1b[2;"+commandSurfaceBackground+"m") {
		t.Fatalf("surface was not restored after semantic reset: %q", got)
	}
}

func TestDecorateRenderedDurationsUsesClockAndPreservesUnits(t *testing.T) {
	got := decorateRenderedDurations("tests passed in 3.1ms; build 14.7s", Options{})
	plain := ansiPattern.ReplaceAllString(got, "")
	if plain != "tests passed in ◷ 3.1ms; build ◷ 14.7s" {
		t.Fatalf("unexpected duration decoration: %q", plain)
	}
	if strings.Count(got, "\x1b[2m◷ ") != 2 {
		t.Fatalf("durations are not consistently faint: %q", got)
	}
}

func TestRenderDisplayedCommandGetsASTHighlightAndSurface(t *testing.T) {
	got := string(Render(Event{
		Tool: Generic,
		Level: Info,
		Text: "> pnpm --filter app build\n",
	}, Options{Mode: Transform, Color: true}))
	plain := ansiPattern.ReplaceAllString(got, "")

	if !strings.Contains(plain, "> pnpm --filter app build") {
		t.Fatalf("displayed command changed unexpectedly: %q", plain)
	}
	if !strings.Contains(got, commandSurfaceBackground) {
		t.Fatalf("displayed command did not receive graphite surface: %q", got)
	}
}


func TestDecorateRenderedDurationsNeverTouchesANSIParameters(t *testing.T) {
	input := "\x1b[38;2;86;95;137m0.2s\x1b[0m"
	got := decorateRenderedDurations(input, Options{})

	if !strings.Contains(got, "\x1b[38;2;86;95;137m") ||
		!strings.Contains(got, "\x1b[0m") {
		t.Fatalf("ANSI sequence was mutated: %q", got)
	}
	if strings.Contains(got, "◷ 137m") || strings.Contains(got, "◷ 0m") {
		t.Fatalf("ANSI parameters were mistaken for durations: %q", got)
	}
	plain := ansiPattern.ReplaceAllString(got, "")
	if plain != "◷ 0.2s" {
		t.Fatalf("visible duration was not decorated: %q", plain)
	}
}


func TestVisibleANSITextOffsetsIgnoresControlSequences(t *testing.T) {
	input := "\x1b[36m0.2s\x1b[0m \x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\"
	plain, offsets := visibleANSITextOffsets(input)
	if plain != "0.2s link" {
		t.Fatalf("visible text mismatch: %q", plain)
	}
	if len(offsets) != len(plain)+1 {
		t.Fatalf("offset map length=%d want %d", len(offsets), len(plain)+1)
	}
}


func TestDecorateRenderedDurationsIgnoresLiteralEscapedANSIFromDebugOutput(t *testing.T) {
	input := `dump="\\x1b[1;35mhello\\x1b[0m" finished in 2.3s`
	got := decorateRenderedDurations(input, Options{})
	plain := ansiPattern.ReplaceAllString(got, "")
	if strings.Contains(plain, "◷ 35m") || strings.Contains(plain, "◷ 0m") {
		t.Fatalf("literal escaped ANSI was mistaken for elapsed time: %q", plain)
	}
	if !strings.Contains(plain, "◷ 2.3s") {
		t.Fatalf("real duration was not decorated: %q", plain)
	}
}
