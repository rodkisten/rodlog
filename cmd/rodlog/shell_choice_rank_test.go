package main

import "testing"

func TestCategorizedHelpRanking(t *testing.T) {
	help := "CORE COMMANDS\n  clean:   Clean files\n  build:   Build project\nADDITIONAL COMMANDS\n  test:    Run tests\n"
	choices := parseHelpChoices("cargo", help)
	if len(choices) != 3 {
		t.Fatalf("unexpected choices: %#v", choices)
	}
	ranked := rankedChoices(choices, "biuld")
	if ranked[0].Name != "build" {
		t.Fatalf("unexpected ranking: %#v", ranked)
	}
}
