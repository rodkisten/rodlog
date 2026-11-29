package main

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
)

var helpCommandName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
var helpColumns = regexp.MustCompile(`[ \t]{2,}|\t`)

func parseHelpChoices(tool, help string) []CommandChoice {
	choices := make([]CommandChoice, 0)
	seen := make(map[string]bool)
	inCommands := false
	for _, raw := range strings.Split(help, "\n") {
		line := strings.TrimSpace(raw)
		heading := strings.ToLower(strings.TrimSuffix(line, ":"))
		if raw == strings.TrimLeft(raw, " \t") && strings.HasSuffix(heading, " commands") {
			inCommands = true
			continue
		}
		switch heading {
		case "commands", "available commands", "subcommands", "core commands", "management commands", "additional commands":
			inCommands = true
			continue
		}
		if line == "" {
			continue
		}
		if raw == strings.TrimLeft(raw, " \t") {
			inCommands = false
			continue
		}
		if !inCommands {
			continue
		}
		parts := helpColumns.Split(line, 2)
		if len(parts) != 2 {
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(parts[0], tool+" "), ":")
		// Cargo displays aliases as part of the command column (build, b).
		if tool == "cargo" {
			name = strings.TrimSpace(strings.SplitN(name, ",", 2)[0])
		}
		description := strings.TrimSpace(parts[1])
		if !helpCommandName.MatchString(name) || description == "" || seen[name] {
			continue
		}
		seen[name] = true
		choices = append(choices, CommandChoice{
			Name: name, Description: description,
			Argv: []string{tool, name}, Source: "help",
		})
		if len(choices) == 256 {
			break
		}
	}
	return choices
}

func runHelpChoices(tool string, stdin io.Reader, stdout, stderr io.Writer) int {
	if !helpCommandName.MatchString(tool) {
		fmt.Fprintln(stderr, "invalid tool name")
		return 2
	}
	const limit = 1024 * 1024
	data, err := io.ReadAll(io.LimitReader(stdin, limit+1))
	if err != nil || len(data) > limit {
		fmt.Fprintln(stderr, "cannot read help: input exceeds limit or read failed")
		return 1
	}
	if err := json.NewEncoder(stdout).Encode(parseHelpChoices(tool, string(data))); err != nil {
		return 1
	}
	return 0
}
