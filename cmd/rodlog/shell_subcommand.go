package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/rodkisten/rodlog/diagnostics"
	"mvdan.cc/sh/v3/syntax"
)

func subcommandCorrection(args []string, message string) string {
	missing := diagnostics.UnknownSubcommand(message)
	if missing == "" {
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
	if !ok || len(call.Args) < 2 || call.Args[1].Lit() != missing {
		return ""
	}
	tool := filepath.Base(call.Args[0].Lit())
	if corrected := nativeSubcommandCorrection(tool, missing, message); corrected != "" {
		return "Did you mean " + tool + " " + corrected + "? (native diagnostic; verify before running)"
	}
	var candidates []string
	for _, choice := range subcommandChoices(args, message) {
		candidates = append(candidates, choice.Name)
	}
	if corrected := nearestCommand(missing, candidates); corrected != "" {
		return "Did you mean " + tool + " " + corrected + "? (known subcommand; verify before running)"
	}
	candidates = nil
	cache := os.Getenv("RODLOG_COMPLETION_CACHE")
	if cache == "" {
		if dir, err := os.UserCacheDir(); err == nil {
			cache = filepath.Join(dir, "rodlog", "completions.json")
		}
	}
	if cache != "" && tool != "git" {
		candidates, _ = loadCompletionCandidates(cache, tool+"::subcommands")
	}
	if corrected := nearestCommand(missing, candidates); corrected != "" {
		return "Did you mean " + tool + " " + corrected + "? (completion cache; verify support)"
	}
	candidates = nil
	for _, choice := range documentedChoices(tool) {
		candidates = append(candidates, choice.Name)
	}
	if corrected := nearestCommand(missing, candidates); corrected != "" {
		return "Did you mean " + tool + " " + corrected + "? (known subcommand; verify before running)"
	}
	switch tool {
	case "pnpm", "npm":
		candidates = []string{"install", "uninstall", "update", "add", "remove", "run", "exec", "test", "publish", "list", "help", "init", "audit", "build"}
	case "git":
		candidates = []string{"status", "commit", "branch", "pull", "push", "fetch"}
	case "docker", "cargo", "go":
		candidates = []string{"build", "run", "test", "install", "check"}
	case "kubectl":
		candidates = []string{"apply", "get", "describe", "logs"}
	case "gh":
		candidates = []string{"pr", "issue", "repo", "workflow"}
	case "wrangler":
		candidates = []string{"deploy", "dev", "tail", "login"}
	default:
		return ""
	}
	if corrected := nearestCommand(missing, candidates); corrected != "" {
		return "Did you mean " + tool + " " + corrected + "? (known subcommand; verify before running)"
	}
	return ""
}
