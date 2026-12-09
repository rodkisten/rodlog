package rodlog

import (
 "github.com/rodkisten/rodlog/ui"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
)

var (
	sqlStatementPattern = regexp.MustCompile(`(?i)^(?:SELECT|INSERT\s+INTO|UPDATE|DELETE\s+FROM|CREATE\s+(?:TABLE|INDEX|VIEW)|ALTER\s+TABLE|DROP\s+TABLE|EXPLAIN)\b`)
	diffHeaderPattern   = regexp.MustCompile(`^(?:diff --git |@@ -\d+|--- a/|\+\+\+ b/)`)
	tomlSectionPattern  = regexp.MustCompile(`^\[[a-zA-Z0-9_.-]+\]$`)
	pythonTracePattern  = regexp.MustCompile(`^(?:Traceback \(most recent call last\):|  File "[^"]+", line \d+)`)
)

func SyntaxHighlight(text, language string) (string, error) {
	return SyntaxHighlightWithTheme(text, language, SyntaxTheme{})
}

func SyntaxHighlightWithTheme(text, language string, theme SyntaxTheme) (string, error) {
	var out strings.Builder
	out.Grow(len(text) * 2)

	style := theme.Style
	if style == "" {
		style = "monokai"
	}

	formatter := resolveChromaFormatter(theme.Profile)
	if err := highlightSyntaxTokens(&out, text, language, formatter, style, theme); err != nil {
		return text, err
	}
	colored := stripSyntaxBackground(out.String())
 // Some lexers normalize whitespace or append a newline. Never let
 // highlighting change the visible source.
 if ansi.Strip(colored) != text {
  if ansi.Strip(strings.TrimSuffix(colored, "\n")) == text {
   colored = strings.TrimSuffix(colored, "\n")
  } else {
   return text, nil
  }
 }
 return colored, nil
}

func resolveChromaFormatter(profile string) string {
	switch strings.ToLower(strings.TrimSpace(profile)) {
	case "ansi16":
		return "terminal"
	case "ansi256":
		return "terminal256"
	case "truecolor", "":
		return "terminal16m"
	case "auto":
		switch lipgloss.ColorProfile() {
		case 1:
			return "terminal16m"
		case 2:
			return "terminal256"
		default:
			return "terminal"
		}
	default:
		return "terminal16m"
	}
}

func StyleSeverity(text string, level Level) string {
	var color string
	switch level {
	case Error:
		color = defaultSeverityError
	case Warning:
		color = defaultSeverityWarning
	case Success:
		color = defaultSeveritySuccess
	default:
		return text
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(text)
}

func syntaxLanguage(text string) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return ""
	}
	if (strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[")) && json.Valid([]byte(trimmed)) {
		return "json"
	}
	if strings.HasPrefix(trimmed, "$ ") || strings.HasPrefix(trimmed, "#!/bin/bash") || strings.HasPrefix(trimmed, "#!/bin/sh") || strings.HasPrefix(trimmed, "#!/usr/bin/env ") {
		return "bash"
	}
	if dockerfileInstruction.MatchString(trimmed) {
		return "dockerfile"
	}
	if diffHeaderPattern.MatchString(trimmed) {
		return "diff"
	}
	if pythonTracePattern.MatchString(text) {
		return "python"
	}
	if sqlStatementPattern.MatchString(trimmed) {
		return "sql"
	}
	if tomlSectionPattern.MatchString(trimmed) {
		return "toml"
	}
	if strings.HasPrefix(trimmed, "const ") || strings.HasPrefix(trimmed, "interface ") || strings.HasPrefix(trimmed, "type ") || strings.HasPrefix(trimmed, "export ") || strings.HasPrefix(trimmed, "import ") {
		return "typescript"
	}
	if strings.HasPrefix(trimmed, "---\n") && strings.Contains(trimmed, "\n") {
		return "yaml"
	}
	return ""
}

// highlightSourceLine expands tabs before coloring so source and carets share cell offsets.
func highlightSourceLine(source, file string, theme SyntaxTheme) string {
	source = strings.TrimSuffix(source, "\r")
	var expanded strings.Builder
	width := 0
	for _, r := range source {
		if r == '\t' {
			n := 8 - width%8
			expanded.WriteString(strings.Repeat(" ", n))
			width += n
		} else {
			expanded.WriteRune(r)
			width += runewidth.RuneWidth(r)
		}
	}
	source = expanded.String()
	trimmed := strings.TrimSpace(source)
	if len(theme.Tokens)==0 && (strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") || strings.HasPrefix(trimmed, "*/")) {
		return wrapANSI(ui.Style(ui.Dim, (SemanticColors{}).Style(RoleSubtle)), source)
	}
	lang := theme.Lexer
	if lang == "" {
		if lexer := lexers.Match(file); lexer != nil {
			lang = lexer.Config().Name
		}
	}
	if lang == "" {
		return source
	}
	colored, err := SyntaxHighlightWithTheme(source, lang, theme)
	if err != nil {
		return source
	}
	return strings.TrimRight(colored, "\r\n")
}
