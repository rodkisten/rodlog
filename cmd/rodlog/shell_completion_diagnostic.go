package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

var invalidOption = regexp.MustCompile("(?im)(?:unknown|unrecognized|invalid|illegal) (?:option|flag)[^\\n]*")

// completionCorrection only inspects simple inline commands after a reported option error.
// It never evaluates shell expansions or executes completion definitions.
func completionCorrection(args []string, stderr string) string {
	if !invalidOption.MatchString(stderr) {
		return ""
	}
	var source string
	for i, arg := range args {
		if arg == "-c" && i+1 < len(args) {
			source = args[i+1]
			break
		}
	}
	if source == "" || len(source) > 16384 {
		return ""
	}
	file, err := syntax.NewParser().Parse(strings.NewReader(source), "")
	if err != nil || len(file.Stmts) != 1 {
		return ""
	}
	call, ok := file.Stmts[0].Cmd.(*syntax.CallExpr)
	if !ok || len(call.Args) < 2 {
		return ""
	}
	command := call.Args[0].Lit()
	if command == "" {
		return ""
	}
	cache := os.Getenv("RODLOG_COMPLETION_CACHE")
	if cache == "" {
		dir, err := os.UserCacheDir()
		if err != nil {
			return ""
		}
		cache = filepath.Join(dir, "rodlog", "completions.json")
	}
	candidates, err := loadCompletionCandidates(cache, filepath.Base(command))
	if err != nil {
		return ""
	}
	for _, word := range call.Args[1:] {
		flag := word.Lit()
		if !strings.HasPrefix(flag, "--") || !strings.Contains(stderr, strings.TrimPrefix(flag, "--")) {
			continue
		}
		if corrected := nearestCommand(flag, candidates); corrected != "" {
			return "Did you mean " + corrected + "? (Zsh completion registry; verify subcommand support)"
		}
	}
	return ""
}
