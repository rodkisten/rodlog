package main

import "testing"

func TestNearestCommand(t *testing.T) {
	if got := nearestCommand("pnmp", []string{"pnpm", "npm", "git"}); got != "pnpm" {
		t.Fatalf("got %q", got)
	}
	if got := nearestCommand("cat", []string{"bat", "rat"}); got != "" {
		t.Fatalf("ambiguous suggestion: %q", got)
	}
}

func TestMissingCommand(t *testing.T) {
	for _, message := range []string{"command not found: pnmp", "pnmp: command not found", "pnmp: not found"} {
		if got := missingCommand(message); got != "pnmp" {
			t.Fatalf("got %q for %q", got, message)
		}
	}
}
