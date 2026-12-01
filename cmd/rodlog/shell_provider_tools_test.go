package main

import "testing"

func TestToolInventoryParsers(t *testing.T) {
	for _, tc := range []struct{tool, output, want string}{
		{"go","The commands are:\n\tbuild       compile packages\n\ttest        test packages\nAdditional help topics:\n\tmodules     modules\n","build"},
		{"cargo","Installed Commands:\n    build       Compile\n    clippy\n","build"},
		{"docker","Management Commands:\n  container   Manage containers\nOptions:\n  color       Color output\n","container"},
		{"pnpm","Commands:\n  install     Install packages\nOptions:\n  color       Color output\n","install"},
	} {
		got:=parseToolInventory(tc.tool,tc.output)
		if len(got)==0 || got[0].Name!=tc.want { t.Fatalf("%s: %+v",tc.tool,got) }
		for _, c:=range got { if c.Name=="color" || c.Name=="modules" {t.Fatalf("contaminated %s: %+v",tc.tool,c)} }
	}
}
