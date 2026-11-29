package main

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
)

var recoveryWord = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$`)

type recoveryChoices struct {
	Version int             `json:"version"`
	Tool    string          `json:"tool"`
	Typo    string          `json:"typo"`
	Choices []CommandChoice `json:"choices"`
}

// runRecoveryChoices returns data only; it never launches a selected command.
func runRecoveryChoices(tool, typo string, stdout, stderr io.Writer) int {
	if !recoveryWord.MatchString(tool) || !recoveryWord.MatchString(typo) {
		fmt.Fprintln(stderr, "expected a literal tool and subcommand")
		return 2
	}
	choices := subcommandChoices([]string{"-c", tool + " " + typo}, "")
	if choices == nil {
		choices = []CommandChoice{}
	}
	result := recoveryChoices{Version: 1, Tool: tool, Typo: typo, Choices: choices}
	if err := json.NewEncoder(stdout).Encode(result); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
