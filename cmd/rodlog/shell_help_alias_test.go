package main

import "testing"

func TestCargoHelpAliases(t *testing.T) {
	choices := parseHelpChoices("cargo", "Commands:\n  build, b    Compile the current package\n  clean       Remove artifacts\n")
	if len(choices) != 2 || choices[0].Name != "build" {
		t.Fatalf("unexpected choices: %#v", choices)
	}
}

func TestMergePartialCatalog(t *testing.T) {
	primary := []CommandChoice{{Name: "clean", Source: "help"}}
	fallback := []CommandChoice{{Name: "build"}, {Name: "clean"}}
	got := rankedChoices(mergeCommandChoices(primary, fallback), "biuld")
	if len(got) != 2 || got[0].Name != "build" || got[1].Source != "help" {
		t.Fatalf("unexpected choices: %#v", got)
	}
}
