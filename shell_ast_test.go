package rodlog

import (
	"strings"
	"testing"
)

func TestAnalyzeShell(t *testing.T) {
	result, err := AnalyzeShell("gcloud run services list\nnpx wrangler deploy\necho $HOME\n", "bash")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Commands) != 3 {
		t.Fatalf("expected 3 commands, got %+v", result.Commands)
	}
	if result.Commands[0].Tool != GCloud || result.Commands[0].Line != 1 || result.Commands[0].Args[0] != "run" {
		t.Fatalf("unexpected gcloud command: %+v", result.Commands[0])
	}
	if result.Commands[1].Name != "npx" || result.Commands[2].Tool != Generic {
		t.Fatalf("unexpected command inventory: %+v", result.Commands)
	}
}

func TestAnalyzeShellRejectsUnsupportedSyntax(t *testing.T) {
	if _, err := AnalyzeShell("echo hi", "zsh"); err == nil {
		t.Fatal("zsh must not silently be parsed as Bash")
	}
	if _, err := AnalyzeShell("if then", "bash"); err == nil {
		t.Fatal("invalid Bash must produce syntax error")
	}
}

func TestHighlightShellCommandASTPreservesQuotedOperators(t *testing.T) {
	opts := Options{
		Color: true,
		SemanticColors: SemanticColors{
			Info:    "36",
			Success: "32",
			Code:    "35",
		},
	}
	got := highlightShellCommandAST("pnpm run build && echo \"a && b\"", opts)
	plain := ansiPattern.ReplaceAllString(got, "")
	if plain != "pnpm run build && echo \"a && b\"" {
		t.Fatalf("shell highlighter changed command bytes: %q", plain)
	}
	if strings.Count(got, "\x1b[1;35m&&\x1b[0m") != 1 {
		t.Fatalf("quoted operator must not be highlighted as shell syntax: %q", got)
	}
}


func TestShellExecutionPlanPreservesBinaryConnectorSemantics(t *testing.T) {
	source := "echo a && echo b || printf c | cat; echo done"
	plan, err := shellExecutionPlan(source)
	if err != nil {
		t.Fatal(err)
	}
	wantConnectors := []string{"", "&&", "||", "|", ";"}
	wantSources := []string{"echo a", "echo b", "printf c", "cat", "echo done"}
	if len(plan) != len(wantSources) {
		t.Fatalf("plan=%+v want %d nodes", plan, len(wantSources))
	}
	for i := range wantSources {
		if plan[i].Connector != wantConnectors[i] || plan[i].Source != wantSources[i] {
			t.Fatalf("node %d=%+v want connector=%q source=%q", i, plan[i], wantConnectors[i], wantSources[i])
		}
	}
}
