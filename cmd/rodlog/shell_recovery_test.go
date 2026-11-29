package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestRecoveryChoices(t *testing.T) {
	var out, stderr bytes.Buffer
	if code := runRecoveryChoices("git", "statsu", &out, &stderr); code != 0 {
		t.Fatal(stderr.String())
	}
	var result recoveryChoices
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Version != 1 || result.Tool != "git" || len(result.Choices) == 0 {
		t.Fatalf("unexpected result: %+v", result)
	}
	for _, choice := range result.Choices {
		if len(choice.Argv) != 2 || choice.Argv[0] != "git" {
			t.Fatalf("unexpected argv: %v", choice.Argv)
		}
	}
}

func TestRecoveryChoicesRejectsShellSyntax(t *testing.T) {
	var out, stderr bytes.Buffer
	if code := runRecoveryChoices("git;echo", "status", &out, &stderr); code != 2 || out.Len() != 0 {
		t.Fatalf("unexpected result: %d %s", code, out.String())
	}
}
