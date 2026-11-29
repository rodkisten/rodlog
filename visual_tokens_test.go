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

	if !strings.Contains(plain, ">  pnpm --filter app build") {
		t.Fatalf("displayed command changed unexpectedly: %q", plain)
	}
	if !strings.Contains(got, commandSurfaceBackground) {
		t.Fatalf("displayed command did not receive graphite surface: %q", got)
	}
}
