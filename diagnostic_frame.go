package rodlog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	styleGutter       = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))  // Cinza para números/pipes
	styleActiveMarker = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true) // Vermelho para '>'
	stylePointer      = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true) // Vermelho para '^'
	styleActiveLine   = lipgloss.NewStyle().Bold(true)
)

func diagnosticFrame(d *Diagnostic) string {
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

	first := max(1, d.Line-2)
	last := min(len(lines), d.Line+2)

	var b strings.Builder
	for i := first; i <= last; i++ {
		isTarget := i == d.Line

		marker := " "
		lineText := lines[i-1]
		if isTarget {
			marker = styleActiveMarker.Render(">")
			lineText = styleActiveLine.Render(lineText)
		}

		gutter := styleGutter.Render(fmt.Sprintf("%4d |", i))
		fmt.Fprintf(&b, "  %s %s %s\n", marker, gutter, lineText)

		if isTarget && d.Column > 0 && d.Column < 512 {
			padding := strings.Repeat(" ", visualColumn(lines[i-1], d.Column))
			emptyGutter := styleGutter.Render("       |")
			pointer := stylePointer.Render("^")
			fmt.Fprintf(&b, "%s %s%s\n", emptyGutter, padding, pointer)
		}
	}
	return b.String()
}

// visualColumn converts a one-based byte column to terminal display width.
func visualColumn(line string, column int) int {
 end := min(len(line), max(0, column-1))
 width := 0
 for _, r := range line[:end] {
  if r == '\t' { width += 8 - width%8 } else { width += lipgloss.Width(string(r)) }
 }
 return width
}
