package main

import (
	"path/filepath"
	"testing"

	"github.com/rodkisten/rodlog/completion"
)

func TestCompletionCorrection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "index.json")
	t.Setenv("RODLOG_COMPLETION_CACHE", path)
	if err := saveCompletionIndex(path, completion.Index{"git": {"--verbose"}}); err != nil {
		t.Fatal(err)
	}
	args := []string{"-c", "git status --verbsoe"}
	if got := completionCorrection(args, "error: unknown option `verbsoe'"); got == "" {
		t.Fatal("missing correction")
	}
	if got := completionCorrection(args, "network failed"); got != "" {
		t.Fatalf("unexpected correction: %s", got)
	}
}
