package rodlog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestCompactDiagnosticCardWidth(t *testing.T) {
	p := DefaultSemanticPreset()
	d := DiagnosticCard{Tool: GCloud, Title: "GCLOUD ERROR", Message: "Permission denied on resource project demo-project. Verify the active account and permissions.", API: "run.deploy"}
	got := RenderDiagnosticCard(d, Options{Preset: &p, Color: true})
	for _, line := range strings.Split(strings.TrimSpace(got), "\n") {
		if n := lipgloss.Width(line); n > 58 {
			t.Fatalf("card line too wide (%d): %q", n, line)
		}
	}
}

func TestDockerChildUsesSeparateLines(t *testing.T) {
	s := newDockerBuildSteps()
	if _, ok := s.format("#7 [4/4] RUN npm ci\n"); !ok {
		t.Fatal("missing header")
	}
	got, ok := s.format("#7 0.3 npm ERR! code ERESOLVE\n")
	plain := ansiPattern.ReplaceAllString(got, "")
	if !ok || !strings.Contains(plain, "ERESOLVE") || !strings.Contains(plain, "├─ 1.1") {
		t.Fatalf("child layout: %q", got)
	}
}

func TestResponsiveDividerUsesEightyPercentOfViewport(t *testing.T) {
	opts := Options{
		ViewportWidth:  50,
		SemanticColors: SemanticColors{Muted: "38;2;86;95;137"},
	}
	raw := renderResponsiveDivider(opts, "")
	plain := ansiPattern.ReplaceAllString(raw, "")
	if got, want := len([]rune(plain)), 40; got != want {
		t.Fatalf("divider width=%d want %d: %q", got, want, plain)
	}
	if plain != strings.Repeat("┄", 40) {
		t.Fatalf("unexpected responsive divider glyphs: %q", plain)
	}
	if !strings.Contains(raw, "\x1b[2;90m") {
		t.Fatalf("responsive divider is not neutral gray + faint: %q", raw)
	}
}

func TestResponsiveDividerFallsBackAndCapsWidth(t *testing.T) {
	if got := responsiveDividerWidth(Options{}); got != 28 {
		t.Fatalf("fallback divider width=%d want 28", got)
	}
	if got := responsiveDividerWidth(Options{ViewportWidth: 200}); got != 72 {
		t.Fatalf("capped divider width=%d want 72", got)
	}
	if got := responsiveDividerWidth(Options{ViewportWidth: 20}); got != 16 {
		t.Fatalf("narrow divider width=%d want 16", got)
	}
}

func TestResponsiveDividerASCIIUsesDots(t *testing.T) {
	plain := ansiPattern.ReplaceAllString(renderResponsiveDivider(
		Options{ViewportWidth: 50, ASCIISymbols: true},
		"",
	), "")
	if plain != strings.Repeat(".", 40) {
		t.Fatalf("ASCII divider=%q want 40 dots", plain)
	}
}

func TestResponsiveDividerIgnoresLegacyDockerPaletteColor(t *testing.T) {
	opts := Options{
		ViewportWidth:  50,
		SemanticColors: SemanticColors{Muted: "38;2;86;95;137"},
		DockerColors:   DockerColors{Separator: "38;2;122;162;247"},
	}
	raw := renderResponsiveDivider(opts, opts.DockerColors.Separator)
	if strings.Contains(raw, "38;2;122;162;247") {
		t.Fatalf("legacy Docker separator color leaked into responsive divider: %q", raw)
	}
	if !strings.Contains(raw, "\x1b[2;90m") {
		t.Fatalf("neutral gray divider missing: %q", raw)
	}
}

func TestResponsiveDividerDefaultIsThemeNeutralGray(t *testing.T) {
	opts := Options{
		ViewportWidth: 50,
		SemanticColors: SemanticColors{
			Muted: "38;2;86;95;137",
			Info:  "38;2;122;162;247",
			Error: "38;2;247;118;142",
		},
	}
	raw := renderResponsiveDivider(opts, "")
	if !strings.Contains(raw, "\x1b[2;90m") {
		t.Fatalf("divider did not use neutral gray SGR 90: %q", raw)
	}
	for _, forbidden := range []string{"86;95;137", "122;162;247", "247;118;142"} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("semantic theme color %s leaked into neutral divider: %q", forbidden, raw)
		}
	}
}
