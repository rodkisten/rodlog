package main

import (
	"strings"
)

// gitProviderChoices queries Git's own command inventory, not shell completions.
// A bounded, read-only invocation is used; no discovered command is executed.
func gitProviderChoices(fallback []CommandChoice) []CommandChoice {
	output, err := discoverInventory(gitInventoryProvider{})
	if err != nil {
		return filterGitChoices(fallback)
	}
	choices := mergeGitInventory(string(output), fallback)
	aliases, err := discoverInventory(toolInventoryProvider{"git", []string{"--list-cmds=alias"}})
	if err == nil { classifyGitAliases(choices, string(aliases)) }
	return choices
}

func mergeGitInventory(output string, fallback []CommandChoice) []CommandChoice {
	metadata := make(map[string]CommandChoice, len(fallback))
	for _, choice := range fallback {
		metadata[choice.Name] = choice
	}
	seen := make(map[string]bool)
	var result []CommandChoice
	for _, name := range strings.Fields(output) {
		if !recoveryWord.MatchString(name) || strings.Contains(name, "--") || seen[name] {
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

func classifyGitAliases(choices []CommandChoice, output string) {
 aliases := make(map[string]bool)
 for _, name := range strings.Fields(output) { aliases[name] = true }
 for i := range choices {
  if aliases[choices[i].Name] { choices[i].Kind = CandidateAlias }
 }
}
