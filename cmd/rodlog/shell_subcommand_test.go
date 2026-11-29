package main

import (
	"strings"
	"testing"

	"github.com/rodkisten/rodlog/diagnostics"
)

func TestPnpmSubcommandTypo(t *testing.T) {
	message := "× Command \"jnstall\" not found"
	d := diagnostics.Analyze("zsh", message, 1)
	if d.Code != "SH_UNKNOWN_SUBCOMMAND" {
		t.Fatalf("unexpected code: %s", d.Code)
	}
	if got := subcommandCorrection([]string{"-c", "pnpm jnstall"}, message); !strings.Contains(got, "pnpm install") {
		t.Fatalf("unexpected correction: %q", got)
	}
}
