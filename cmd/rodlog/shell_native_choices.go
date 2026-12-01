package main

import (
	"strings"

	"github.com/rodkisten/rodlog/matching"
)

// Git's completion cache can contain ref-format fields rather than commands.
// Use a conservative known inventory until typed completion metadata exists.
func filterGitChoices(choices []CommandChoice) []CommandChoice {
	allowed := strings.Fields("add am archive bisect blame branch bundle checkout cherry cherry-pick clean clone commit config describe diff fetch format-patch gc grep init log merge mv notes pull push range-diff rebase reflog remote reset restore revert rm shortlog show stash status submodule switch tag worktree")
	set := make(map[string]bool, len(allowed))
	for _, name := range allowed { set[name] = true }
	result := make([]CommandChoice, 0, len(choices))
	for _, choice := range choices {
		if set[choice.Name] { result = append(result, choice) }
	}
	return result
}

// Accept only a literal, known Git command from its native diagnostic.
func nativeSubcommandChoices(tool, message string) []CommandChoice {
	if tool != "git" { return nil }
	_, tail, ok := strings.Cut(message, "The most similar command is")
	if !ok { return nil }
	name := strings.TrimSpace(tail)
	if !helpCommandName.MatchString(name) { return nil }
	choices := filterGitChoices([]CommandChoice{{Name:name, Argv:[]string{tool,name}, Source:"native diagnostic"}})
	return choices
}

func nativeSubcommandCorrection(tool, typo, message string) string {
	choices := nativeSubcommandChoices(tool,message)
	if len(choices)!=1 { return "" }
	return matching.Suggest(typo, []string{choices[0].Name})
}
