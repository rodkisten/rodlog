package main

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// gitProviderChoices queries Git's own command inventory, not shell completions.
// A bounded, read-only invocation is used; no discovered command is executed.
func gitProviderChoices(fallback []CommandChoice) []CommandChoice {
	ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer cancel()
	output, err := exec.CommandContext(ctx, "git", "--list-cmds=main,others,alias").Output()
	if err != nil || len(output) > 256*1024 {
		return filterGitChoices(fallback)
	}
	return mergeGitInventory(string(output), fallback)
}

func mergeGitInventory(output string, fallback []CommandChoice) []CommandChoice {
	metadata := make(map[string]CommandChoice, len(fallback))
	for _, choice := range fallback {
		metadata[choice.Name] = choice
	}
	seen := make(map[string]bool)
	var result []CommandChoice
	for _, name := range strings.Fields(output) {
		if !recoveryWord.MatchString(name) || seen[name] {
			continue
		}
		seen[name] = true
		choice := CommandChoice{Name: name, Argv: []string{"git", name}, Source: "git inventory"}
		if known, ok := metadata[name]; ok {
			choice.Description = known.Description
		}
		result = append(result, choice)
		if len(result) >= 4096 {
			break
		}
	}
	if len(result) == 0 {
		return filterGitChoices(fallback)
	}
	return result
}
