package completion

import (
	"strings"
	"testing"
)

func TestParseSubcommands(t *testing.T) {
	entry, err := Parse(strings.NewReader("#compdef example\ncommands=(\n  'install:Install packages'\n  'update:Update packages'\n  '--force:Force'\n  'install:Duplicate'\n)\n"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(entry.Subcommands, ",") != "install,update" {
		t.Fatalf("unexpected subcommands: %v", entry.Subcommands)
	}
}
