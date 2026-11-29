package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestSubcommandChoicesIndependentOfMessage(t *testing.T) {
	for _, tc := range []struct {
		command string
		want string
	}{
		{"git statsu", "status"},
		{"docker biuld", "build"},
		{"cargo biuld", "build"},
		{"pnpm jnstall", "install"},
	} {
		t.Run(tc.command, func(t *testing.T) {
			var out bytes.Buffer
			renderSubcommandChoices(&out, []string{"-c", tc.command}, "unrecognized diagnostic format")
			if !strings.Contains(out.String(), "Available subcommands") || !strings.Contains(out.String(), tc.want) {
				t.Fatalf("missing choices: %q", out.String())
			}
		})
	}
}
