package rodlog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"github.com/rodkisten/rodlog/ui"
	"strconv"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

var (
	styleGutter       = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	styleActiveMarker = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true)
	stylePointer      = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true)
	styleActiveLine   = lipgloss.NewStyle().Bold(true)
)

// diagnosticFrame reads only local relative source paths, never absolute paths
// or parent traversal. It is terminal-only and never changes structured events.
func diagnosticFrame(d *Diagnostic, themes ...SyntaxTheme) string {
	theme := SyntaxTheme{}
	if len(themes) > 0 {
		theme = themes[0]
	}

	if len(d.SourceLines) > 0 {
		return renderDiagnosticSourceLines(d, d.SourceLines, theme)
	}

	if filepath.IsAbs(d.File) || filepath.Clean(d.File) != d.File || d.File == ".." || strings.HasPrefix(d.File, ".."+string(filepath.Separator)) {
		return ""
	}
	info, err := os.Stat(d.File)
	if err != nil || info.IsDir() || info.Size() > 1024*1024 {
		return ""
	}
	content, err := os.ReadFile(d.File)
	if err != nil {
		return ""
	}
	lines := strings.Split(string(content), "\n")
	if d.Line < 1 || d.Line > len(lines) {
		return ""
	}

	return renderSourceContext(d, lines, theme)
}

// RenderDiagnosticSource renders embedded source without reading files.
func RenderDiagnosticSource(d *Diagnostic, theme SyntaxTheme) string {
	return renderSourceContext(d, d.SourceLines, theme)
}

func renderSourceContext(d *Diagnostic, lines []string, theme SyntaxTheme, palettes ...SemanticColors) string {
	if d.Line < 1 || d.Line > len(lines) {
		return ""
	}
	before, after := 2, 2
	if d.ContextBefore != nil {
		before = min(20, max(0, *d.ContextBefore))
	}
	if d.ContextAfter != nil {
		after = min(20, max(0, *d.ContextAfter))
	}
	first := max(1, d.Line-before)
	last := min(len(lines), d.Line+after)
	return renderSourceWindow(d, lines[first-1:last], theme, first, palettes...)
}

func renderSourceWindow(d *Diagnostic, lines []string, theme SyntaxTheme, startLine int, palettes ...SemanticColors) string {
	if len(lines) == 0 || startLine < 1 {
		return ""
	}

	colors := SemanticColors{}
	if len(palettes) > 0 { colors = palettes[0] }
	terminal := prismTerminal(colors, true)
	role := ui.Error
	if d.Level == Warning { role = ui.Warning }
	terminal.Palette[role] += ";1"
	paint := func(value string, role ui.Role) string { return terminal.Render(ui.Line(ui.Diagnostic, role, ui.Span{Text:value, Role:role})) }
	var b strings.Builder
	gutterWidth := max(4, len(strconv.Itoa(startLine+len(lines)-1)))
	for index, source := range lines {
		lineNumber := startLine + index
		isTarget := lineNumber == d.Line

		marker := " "
		lineText := highlightSourceLine(source, d.File, theme)
		if isTarget {
			marker = paint(">", role)
			lineText = boldPreservingANSI(lineText)
		} else {
			lineText = dimPreservingANSI(lineText)
		}

		gutter := paint(fmt.Sprintf("%*d |", gutterWidth, lineNumber), ui.Muted)
		fmt.Fprintf(&b, "  %s %s %s\n", marker, gutter, lineText)

		if isTarget && d.Column > 0 && d.Column < 512 {
			padding := strings.Repeat(" ", visualColumn(source, d.Column))
			emptyGutter := paint(strings.Repeat(" ", gutterWidth+5)+"|", ui.Muted)
			end := d.Column + 1
			for _, span := range d.Spans {
				if span.Line == lineNumber && span.Column == d.Column && span.EndColumn > end {
					end = min(span.EndColumn, 513)
				}
			}
			pointer := paint(strings.Repeat("^", max(1, visualColumn(source, end)-visualColumn(source, d.Column))), role)
			fmt.Fprintf(&b, "%s %s%s\n", emptyGutter, padding, pointer)
		}
	}
	return b.String()
}

func renderDiagnosticSourceLines(d *Diagnostic, sourceLines []string, theme SyntaxTheme, palettes ...SemanticColors) string {
	if len(sourceLines) == 0 || d.Line < 1 {
		return ""
	}

	// Structured diagnostics can carry either a full file or only the
	// requested source window. Keep diagnostic coordinates in their original
	// file space instead of rewriting ANSI-decorated gutters after rendering.
	if d.Line <= len(sourceLines) {
		return renderSourceContext(d, sourceLines, theme, palettes...)
	}

	before := 2
	if d.ContextBefore != nil {
		before = min(20, max(0, *d.ContextBefore))
	}
	startLine := max(1, d.Line-before)
	endLine := startLine + len(sourceLines) - 1
	if d.Line < startLine || d.Line > endLine {
		return ""
	}

	return renderSourceWindow(d, sourceLines, theme, startLine, palettes...)
}

func boldPreservingANSI(text string) string {
	if text == "" {
		return ""
	}
	const reset = "\x1b[0m"
	const bold = "\x1b[1m"
	if !strings.Contains(text, "\x1b[") {
		return bold + text + reset
	}
	return bold + strings.ReplaceAll(text, reset, reset+bold) + reset
}

func dimPreservingANSI(text string) string {
	if text == "" {
		return ""
	}

	// Chroma emits resets between highlighted spans. A simple outer [2m
	// would lose faint after the first reset, so re-apply faint after each
	// reset while leaving the original color/style sequences untouched.
	const reset = "\x1b[0m"
	const dim = "\x1b[2m"
	if !strings.Contains(text, "\x1b[") {
		return dim + text + reset
	}
	return dim + strings.ReplaceAll(text, reset, reset+dim) + reset
}

// visualColumn converts a one-based rune column to terminal cells.
// Tabs use 8-column stops; combining marks occupy no extra cells.
func visualColumn(line string, column int) int {
	width := 0
	position := 1
	for _, r := range line {
		if position >= column {
			break
		}
		if r == '\t' {
			width += 8 - width%8
		} else if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) {
			// Combining mark.
		} else {
			width += runewidth.RuneWidth(r)
		}
		position++
	}
	return width
}
