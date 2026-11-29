package main

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/mattn/go-runewidth"
)

func compactShellOutput(raw string) string {
	raw = strings.TrimRight(raw, "\r\n")
	var lines []string
	for _, line := range strings.Split(raw, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	var b strings.Builder
	b.WriteString("OUTPUT · stderr\n")
	for i, line := range lines {
		if len(lines) > 6 && i >= 3 && i < len(lines)-2 {
			if i == 3 {
				fmt.Fprintf(&b, "  … %d lines omitted\n", len(lines)-5)
			}
			continue
		}
		line = strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return ' '
			}
			return r
		}, line)
		fmt.Fprintf(&b, "  %s\n", runewidth.Truncate(line, max(6, shellCardWidth()-6), "…"))
	}
	b.WriteString("Full stderr:\nRODLOG_SHELL_FULL_OUTPUT=1")
	return b.String()
}
