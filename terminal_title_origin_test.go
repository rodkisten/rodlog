package rodlog

import (
 "testing"
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

func TestTerminalTitleOriginRegistry(t *testing.T) {
 for label,want:=range map[string]ui.Origin{"RUST TESTS":ui.Rust,"GO TESTS":ui.Go,"INSTALL DEPENDENCIES":ui.PNPM,"CLOUDFLARE DEPLOY":ui.Origin("CF")} {
  if got:=terminalTitleOrigin(label);got!=want {t.Fatalf("%s: %s",label,got)}
 }
 got,ok:=terminalSectionWithPalette("=== PNPM INSTALL ===\n",58,ui.OriginPalette{ui.PNPM:"38;2;1;2;3"})
 if !ok || !strings.Contains(got,"48;2;1;2;3") {t.Fatal(got)}
}
