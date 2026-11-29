package main

import (
	"path/filepath"
	"regexp"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

var missingSubcommand = regexp.MustCompile("(?i)command [\"']([^\"']+)[\"'] not found")

func subcommandCorrection(args []string, message string) string {
	match := missingSubcommand.FindStringSubmatch(message)
	if len(match) != 2 {
		return ""
	}
	source := shellCommandArgument(args)
	if len(source) > 16384 {
		return ""
	}
	file, err := syntax.NewParser().Parse(strings.NewReader(source), "")
	if err != nil || len(file.Stmts) != 1 {
		return ""
	}
	call, ok := file.Stmts[0].Cmd.(*syntax.CallExpr)
	if !ok || len(call.Args) < 2 || call.Args[1].Lit() != match[1] {
		return ""
	}
	tool := filepath.Base(call.Args[0].Lit())
	var candidates []string
	switch tool {
	case "pnpm", "npm":
		candidates = []string{"install", "uninstall", "update", "add", "remove", "run", "exec", "test", "publish", "list", "help", "init", "audit", "build"}
	default:
		return ""
	}
	if corrected := nearestCommand(match[1], candidates); corrected != "" {
		return "Did you mean " + tool + " " + corrected + "? (known subcommand; verify before running)"
	}
	return ""
}
