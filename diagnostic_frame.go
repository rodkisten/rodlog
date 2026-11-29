package rodlog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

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

func renderSourceContext(d *Diagnostic, lines []string, theme SyntaxTheme) string {
 if d.Line < 1 || d.Line > len(lines) { return "" }
 before, after := 2, 2
 if d.ContextBefore != nil { before = min(20,max(0,*d.ContextBefore)) }
 if d.ContextAfter != nil { after = min(20,max(0,*d.ContextAfter)) }
 first := max(1,d.Line-before)
 last := min(len(lines),d.Line+after)

	var b strings.Builder
	for i := first; i <= last; i++ {
		isTarget := i == d.Line

		marker := " "
		lineText := highlightSourceLine(lines[i-1], d.File, theme)
		if isTarget {
			marker = styleActiveMarker.Render(">")
		} else {
			lineText = dimPreservingANSI(lineText)
		}

		gutter := styleGutter.Render(fmt.Sprintf("%4d |", i))
		fmt.Fprintf(&b, "  %s %s %s\n", marker, gutter, lineText)

		if isTarget && d.Column > 0 && d.Column < 512 {
			padding := strings.Repeat(" ", visualColumn(lines[i-1], d.Column))
			emptyGutter := styleGutter.Render("         |")
			end := d.Column+1
 for _, span := range d.Spans { if span.Line==i && span.Column==d.Column && span.EndColumn>end { end=min(span.EndColumn,513) } }
 pointer := stylePointer.Render(strings.Repeat("^",max(1,visualColumn(lines[i-1],end)-visualColumn(lines[i-1],d.Column))))
			fmt.Fprintf(&b, "%s %s%s\n", emptyGutter, padding, pointer)
		}
	}
	return b.String()
}

func renderDiagnosticSourceLines(d *Diagnostic, sourceLines []string, theme SyntaxTheme) string {
	if len(sourceLines) == 0 || d.Line < 1 {
		return ""
	}

	// Structured diagnostics may carry either the whole file or only the
	// requested context window. If the diagnostic line exists directly in the
	// slice, render it as a full file. Otherwise infer the slice's first source
	// line from ContextBefore.
	if d.Line <= len(sourceLines) {
		return renderSourceContext(d, sourceLines, theme)
	}

	before := 2
	if d.ContextBefore != nil {
		before = min(20, max(0, *d.ContextBefore))
	}
	startLine := max(1, d.Line-before)
	targetIndex := d.Line - startLine
	if targetIndex < 0 || targetIndex >= len(sourceLines) {
		return ""
	}

	clone := *d
	clone.Line = targetIndex + 1
	rendered := renderSourceContext(&clone, sourceLines, theme)
	return rewriteSourceLineNumbers(rendered, startLine-1)
}

func rewriteSourceLineNumbers(rendered string, offset int) string {
	if offset == 0 || rendered == "" {
		return rendered
	}
	lines := strings.Split(rendered, "\n")
	for i, line := range lines {
		if line == "" {
			continue
		}
		plain := ansiPattern.ReplaceAllString(line, "")
		var lineNo int
		if _, err := fmt.Sscanf(plain, " %*s %d |", &lineNo); err != nil {
			continue
		}
		old := fmt.Sprintf("%4d |", lineNo)
		newValue := fmt.Sprintf("%4d |", lineNo+offset)
		lines[i] = strings.Replace(line, old, newValue, 1)
	}
	return strings.Join(lines, "\n")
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
