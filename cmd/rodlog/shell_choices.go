package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"mvdan.cc/sh/v3/syntax"
)

type CommandChoice struct {
	Name string `json:"name"`
	Description string `json:"description,omitempty"`
	Argv []string `json:"argv"`
	Source string `json:"source"`
}

func subcommandChoices(args []string, message string) []CommandChoice {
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
	if choices := cachedHelpChoices(tool); len(choices) > 0 {
		return rankedChoices(mergeCommandChoices(choices, documentedChoices(tool)), call.Args[1].Lit())
	}
	if choices := documentedChoices(tool); len(choices) > 0 {
		return rankedChoices(choices, call.Args[1].Lit())
	}
	cache := os.Getenv("RODLOG_COMPLETION_CACHE")
	if cache == "" {
		if dir, err := os.UserCacheDir(); err == nil {
			cache = filepath.Join(dir, "rodlog", "completions.json")
		}
	}
	if cache == "" {
		return nil
	}
	names, _ := loadCompletionCandidates(cache, tool+"::subcommands")
	var choices []CommandChoice
	for _, name := range names {
		if len(choices) >= 6 {
			break
		}
		if name == "" || name != strings.ToLower(name) || strings.ContainsAny(name, " \t\r\n") {
			continue
		}
		descriptions, _ := loadCompletionCandidates(cache, tool+"::description::"+name)
		choice := CommandChoice{Name: name, Argv: []string{tool, name}, Source: "completion cache"}
		if len(descriptions) > 0 {
			choice.Description = descriptions[0]
		}
		choices = append(choices, choice)
	}
	return choices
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

func rankedChoices(choices []CommandChoice, typo string) []CommandChoice {
	result := append([]CommandChoice(nil), choices...)
	sort.SliceStable(result, func(i, j int) bool {
		return choiceRank(result[i].Name, typo) < choiceRank(result[j].Name, typo)
	})
	return result[:min(6, len(result))]
}

func choiceRank(name, typo string) int {
	if name == typo {
		return 0
	}
	if oneEdit(name, typo) {
		return 1
	}
	return 2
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
