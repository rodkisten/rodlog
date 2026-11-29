package main

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/rodkisten/rodlog/completion"
)

func TestCompletionSnapshotSuggestion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache", "index.json")
	index := completion.Index{"git": {"--verbose"}, "other": {"--verbsoe"}}
	if err := saveCompletionIndex(path, index); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if code := runCompletionSuggest([]string{path, "git", "--verbsoe"}, &out, &stderr); code != 0 || out.String() != "--verbose\n" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out.String(), stderr.String())
	}
}
