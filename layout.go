package rodlog

import "strings"

const (
	defaultResponsiveDividerWidth = 28
	maxResponsiveDividerWidth     = 72
)

// responsiveDividerWidth returns a terminal-friendly divider width.
//
// The divider intentionally occupies 80% of the detected terminal columns so
// narrow mobile terminals retain breathing room around diagnostic blocks. A
// conservative fallback keeps redirected/non-TTY output stable.
func responsiveDividerWidth(opts Options) int {
	if opts.ViewportWidth <= 0 {
		return defaultResponsiveDividerWidth
	}
	width := opts.ViewportWidth * 4 / 5
	if width < 1 {
		return 1
	}
	if width > maxResponsiveDividerWidth {
		return maxResponsiveDividerWidth
	}
	return width
}

func responsiveDividerColor(opts Options) string {
	if color := strings.TrimSpace(opts.DockerDividerColor); color != "" {
		return color
	}
	return semanticColor(opts.SemanticColors.Muted, "90")
}

func renderResponsiveDivider(opts Options, _ string) string {
	glyph := "┄"
	if opts.ASCIISymbols {
		glyph = "."
	}
	// The default separator is intentionally neutral. Diagnostic severity and
	// Docker state already carry semantic color, so the divider should recede.
	return wrapANSI("2;"+responsiveDividerColor(opts), strings.Repeat(glyph, responsiveDividerWidth(opts)))
}
