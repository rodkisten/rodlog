package main

import (
	"strings"
	"testing"
)

func TestParseHelpChoices(t *testing.T) {
	help := "Available Commands:\n  build     Build a project\n  status    Show status\n  build     Duplicate\nFlags:\n  verbose   Not a command\n"
	got := parseHelpChoices("cargo", help)
	if len(got) != 2 || got[0].Name != "build" || got[0].Description != "Build a project" || strings.Join(got[0].Argv, " ") != "cargo build" {
		t.Fatalf("unexpected choices: %#v", got)
	}
}

func TestParseHelpChoicesPrefixed(t *testing.T) {
	got := parseHelpChoices("wrangler", "Commands:\n  wrangler deploy    Deploy a Worker\n")
	if len(got) != 1 || got[0].Name != "deploy" {
		t.Fatalf("unexpected choices: %#v", got)
	}
}
