package main

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rodkisten/rodlog"
	"github.com/rodkisten/rodlog/diagnostics"
)

var shellQuotedToken = regexp.MustCompile("[`'\" ](--[a-zA-Z0-9_-]+)[`'\" ]|[`']([^'`]+)[`']")
var shellFlagToken = regexp.MustCompile("--[a-zA-Z0-9_-]+")

func renderShellSource(d diagnostics.Diagnostic, source string) string {
	source = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return ' '
		}
		return r
	}, source)
	lines := strings.Split(strings.TrimSuffix(source, "\n"), "\n")
	line := d.Line
	if line == 0 && len(lines) == 1 {
		line = 1
	}
	if line < 1 || line > len(lines) {
		return strings.Join(shellSourceFrame(source, d.Line), "\n")
	}
	frame := &rodlog.Diagnostic{File: "inline.sh", Line: line, SourceLines: lines}
	token := shellErrorToken(d, lines[line-1])
	if token != "" && strings.Count(lines[line-1], token) == 1 {
		index := strings.Index(lines[line-1], token)
		column := utf8.RuneCountInString(lines[line-1][:index]) + 1
		frame.Column = column
		frame.Spans = []rodlog.DiagnosticSpan{{Line: line, Column: column, EndColumn: column + utf8.RuneCountInString(token), Primary: true}}
	}
	return strings.TrimRight(rodlog.RenderDiagnosticSource(frame, rodlog.SyntaxTheme{Style: "material", Lexer: "bash", Profile: "auto"}), "\n")
}

func shellErrorToken(d diagnostics.Diagnostic, source string) string {
	switch d.Code {
	case "SH_COMMAND_NOT_FOUND":
		return missingCommand(d.Message)
	case "SH_UNBOUND_VARIABLE":
		name, _, _ := strings.Cut(d.Message, ":")
		return strings.TrimSpace(name)
	case "SH_UNKNOWN_OPTION":
		for _, flag := range shellFlagToken.FindAllString(source, -1) {
			if strings.Contains(d.Message, strings.TrimPrefix(flag, "--")) {
				return flag
			}
		}
	case "SH_SYNTAX":
		if match := shellQuotedToken.FindStringSubmatch(d.Message); len(match) > 2 {
			return match[2]
		}
	}
	return ""
}
