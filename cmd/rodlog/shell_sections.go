package main

import (
	"io"
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
)

func shellDiagnosticSections(w io.Writer, choices []CommandChoice, output string) string {
	r := lipgloss.NewRenderer(w)
	width := max(8, shellCardWidth()-4)
	muted := r.NewStyle().Foreground(lipgloss.Color("#858B98"))
	name := r.NewStyle().Foreground(lipgloss.Color("#82AAFF"))
	divider := muted.Render(strings.Repeat("─", width))
	clean := func(s string) string {
		return strings.Map(func(c rune) rune {
			if unicode.IsControl(c) {
				return ' '
			}
			return c
		}, s)
	}
	var lines []string
	if len(choices) > 0 {
		lines = append(lines, divider, muted.Render("Available subcommands"))
		for _, choice := range choices {
			label := clean(choice.Name)
			description := clean(choice.Description)
			if description == "" {
				lines = append(lines, name.Render(label))
				continue
			}
			column := min(14, width/3)
			if lipgloss.Width(label) >= column || width < 24 {
				lines = append(lines, name.Render(label), muted.Width(width-2).PaddingLeft(2).Render(description))
				continue
			}
			lines = append(lines, lipgloss.JoinHorizontal(lipgloss.Top,
				name.Width(column).Render(label),
				muted.Width(width-column).Render(description),
			))
		}
	}
	if output != "" {
		lines = append(lines, divider)
		for _, line := range strings.Split(output, "\n") {
			lines = append(lines, muted.Width(width).Render(line))
		}
	}
	if len(lines) > 0 {
		lines = append(lines, divider)
	}
	return strings.Join(lines, "\n")
}
