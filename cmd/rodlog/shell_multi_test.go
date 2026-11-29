package main

import "testing"

func TestCollectShellDiagnostics(t *testing.T) {
	lines := []string{
		"bash: line 1: missing_one: command not found",
		"bash: line 2: missing_two: command not found",
		"bash: line 2: missing_two: command not found",
		"unrelated output",
	}
	got := collectShellDiagnostics("bash", lines, 127)
	if len(got) != 2 || got[0].Line != 1 || got[1].Line != 2 {
		t.Fatalf("unexpected diagnostics: %+v", got)
	}
}
