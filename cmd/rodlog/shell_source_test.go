package main

import "testing"

func TestShellCardWidth(t *testing.T) {
	t.Setenv("COLUMNS", "40")
	if got := shellCardWidth(); got != 36 {
		t.Fatalf("width=%d", got)
	}
}

func TestInlineShellSource(t *testing.T) {
	args := []string{"-c", "git status --verbsoe"}
	t.Setenv("RODLOG_SHOW_SOURCE", "0")
	if inlineShellSource(args) != "" {
		t.Fatal("source must be opt-in")
	}
	t.Setenv("RODLOG_SHOW_SOURCE", "1")
	if inlineShellSource(args) != args[1] {
		t.Fatal("missing inline source")
	}
}
