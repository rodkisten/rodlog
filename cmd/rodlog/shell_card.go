package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/rodkisten/rodlog/diagnostics"
)

// renderShellDiagnostic uses a writer-specific renderer to respect redirected output.
func renderShellDiagnostic(d diagnostics.Diagnostic, w io.Writer, source ...string) string {
	r := lipgloss.NewRenderer(w)
	accent := r.NewStyle().Foreground(lipgloss.Color("#F07178")).Bold(true)
	muted := r.NewStyle().Foreground(lipgloss.Color("#858B98"))
	help := r.NewStyle().Foreground(lipgloss.Color("#C3E88D"))
	clean := func(s string) string {
		return strings.Map(func(c rune) rune {
			if unicode.IsControl(c) {
				return ' '
			}
			return c
		}, s)
	}
	heading, explanation, advice := friendlyShellError(d)
	if advice != "" {
		d.Suggestion = advice
	}
	banner := accent.Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#B91C1C")).Padding(0, 1)
	lines := []string{banner.Render("✖ " + heading)}
	if explanation != "" {
		lines = append(lines, clean(explanation))
	}
	if d.Message != "" {
		lines = append(lines, clean(d.Message))
	}
	if d.File != "" {
		location := clean(d.File)
		if location == d.Shell || location == d.Shell+": -c" {
			location = "inline command"
		}
		lines = append(lines, muted.Render(fmt.Sprintf("↳ %s:%d", location, d.Line)))
	}
	if d.Code == "SH_COMMAND_NOT_FOUND" {
		name := missingCommand(d.Message)
		if candidate := nearestCommand(name, executableNames()); candidate != "" {
			d.Suggestion = "Did you mean "+candidate+"?"
		}
	}
	if len(source) > 0 && source[0] != "" {
		lines = append(lines, muted.Render("SOURCE"))
		lines = append(lines, renderShellSource(d, source[0]))
	}
	if d.Suggestion != "" {
		suggestion := clean(d.Suggestion)
		if strings.HasPrefix(suggestion, "Did you mean ") {
			candidate, note, _ := strings.Cut(strings.TrimPrefix(suggestion, "Did you mean "), "?")
			lines = append(lines, help.Render("✦ Did you mean?"))
			lines = append(lines, help.Background(lipgloss.Color("#203027")).Padding(0, 1).Render(candidate))
			if strings.TrimSpace(note) != "" {
				lines = append(lines, muted.Width(max(8, shellCardWidth()-4)).Render(strings.TrimSpace(note)))
			}
		} else {
			lines = append(lines, help.Width(max(8, shellCardWidth()-4)).Render("→ "+suggestion))
		}
	}
	if len(source) > 1 && source[1] != "" {
		lines = append(lines, source[1])
	}
	lines = append(lines, muted.Render(fmt.Sprintf("%s · exit %d · %s", d.Shell, d.ExitCode, d.Code)))
	return r.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#454A59")).Padding(0, 1).Width(shellCardWidth()).Render(strings.Join(lines, "\n"))
}

// missingCommand accepts the common Bash, Zsh and POSIX error layouts.
func missingCommand(message string) string {
	if _, after, ok := strings.Cut(message, "command not found:"); ok {
		return strings.TrimSpace(after)
	}
	if before, _, ok := strings.Cut(message, ": command not found"); ok {
		return strings.TrimSpace(before)
	}
	if before, _, ok := strings.Cut(message, ": not found"); ok {
		return strings.TrimSpace(before)
	}
	return ""
}

// executableNames reads PATH without executing completion scripts or candidates.
func executableNames() []string {
	seen := map[string]bool{}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if seen[entry.Name()] {
				continue
			}
			info, err := os.Stat(filepath.Join(dir, entry.Name()))
			if err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
				seen[entry.Name()] = true
			}
		}
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// nearestCommand ranks single edits and adjacent transpositions conservatively.
func nearestCommand(name string, candidates []string) string {
	if len(name) < 3 || len(name) > 128 {
		return ""
	}
	best := ""
	for _, candidate := range candidates {
		if candidate == name {
			return ""
		}
		if len(candidate) > 128 || !oneEdit(name, candidate) {
			continue
		}
		if best != "" && best != candidate {
			return ""
		}
		best = candidate
	}
	return best
}

func oneEdit(a, b string) bool {
	x, y := []rune(a), []rune(b)
	if len(x) > len(y) {
		x, y = y, x
	}
	if len(y)-len(x) > 1 {
		return false
	}
	i := 0
	for i < len(x) && x[i] == y[i] {
		i++
	}
	if len(x) != len(y) {
		return string(x[i:]) == string(y[i+1:])
	}
	if i == len(x) {
		return false
	}
	return string(x[i+1:]) == string(y[i+1:]) ||
		(i+1 < len(x) && x[i] == y[i+1] && x[i+1] == y[i] && string(x[i+2:]) == string(y[i+2:]))
}
