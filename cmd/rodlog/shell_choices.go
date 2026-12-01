package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"mvdan.cc/sh/v3/syntax"
)

type CommandChoice struct {
	Kind CandidateKind `json:"kind,omitempty"`
	Name string `json:"name"`
	Description string `json:"description,omitempty"`
	Argv []string `json:"argv"`
	Source string `json:"source"`
}

func subcommandChoices(args []string, message string) (result []CommandChoice) {
	defer func() { for i := range result { if result[i].Kind == "" { result[i].Kind = CandidateSubcommand } } }()
	source := shellCommandArgument(args)
	if source == "" || len(source) > 16384 {
		return nil
	}
	file, err := syntax.NewParser().Parse(strings.NewReader(source), "")
	if err != nil || len(file.Stmts) != 1 {
		return nil
	}
	call, ok := file.Stmts[0].Cmd.(*syntax.CallExpr)
	if !ok || len(call.Args) < 2 || call.Args[0].Lit() == "" {
		return nil
	}
	tool := filepath.Base(call.Args[0].Lit())
	choices := mergeCommandChoices(cachedHelpChoices(tool), documentedChoices(tool))
	choices = mergeCommandChoices(nativeSubcommandChoices(tool, message), choices)
	if tool == "git" {
		return rankedChoices(gitProviderChoices(choices), call.Args[1].Lit())
	}
	if discovered := discoverToolChoices(tool); len(discovered) > 0 {
		return rankedChoices(mergeCommandChoices(discovered, documentedChoices(tool)), call.Args[1].Lit())
	}
	cache := os.Getenv("RODLOG_COMPLETION_CACHE")
	if cache == "" {
		if dir, err := os.UserCacheDir(); err == nil {
			cache = filepath.Join(dir, "rodlog", "completions.json")
		}
	}
	if cache == "" {
		return rankedChoices(choices, call.Args[1].Lit())
	}
	names, _ := loadCompletionCandidates(cache, tool+"::subcommands")
	var discovered []CommandChoice
	for _, name := range names {
		if name == "" || name != strings.ToLower(name) || strings.ContainsAny(name, " \t\r\n") {
			continue
		}
		descriptions, _ := loadCompletionCandidates(cache, tool+"::description::"+name)
		choice := CommandChoice{Name: name, Argv: []string{tool, name}, Source: "completion cache"}
		if len(descriptions) > 0 {
			choice.Description = descriptions[0]
		}
		discovered = append(discovered, choice)
	}
	return rankedChoices(mergeCommandChoices(choices, discovered), call.Args[1].Lit())
}

func mergeCommandChoices(primary, fallback []CommandChoice) []CommandChoice {
	result := append([]CommandChoice(nil), primary...)
	seen := make(map[string]bool, len(primary))
	for _, choice := range primary {
		seen[choice.Name] = true
	}
	for _, choice := range fallback {
		if !seen[choice.Name] {
			result = append(result, choice)
			seen[choice.Name] = true
		}
	}
	return result
}

func renderSubcommandChoices(w io.Writer, args []string, message string) {
	choices := subcommandChoices(args, message)
	if len(choices) == 0 {
		return
	}
	fmt.Fprintln(w, "Available subcommands · selected commands")
	for _, choice := range choices {
		clean := func(s string) string {
			return strings.Map(func(r rune) rune {
				if unicode.IsControl(r) {
					return ' '
				}
				return r
			}, s)
		}
		fmt.Fprintf(w, "  %s\n", clean(choice.Name))
		if choice.Description != "" {
			fmt.Fprintf(w, "    %s\n", clean(choice.Description))
		}
	}
}
