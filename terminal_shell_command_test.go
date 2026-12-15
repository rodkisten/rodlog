package rodlog

import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
 "github.com/rodkisten/rodlog/ui"
)

func TestLoggedShellCommand(t *testing.T) {
 line:="$ prisma generate --schema packages/database/schema.prisma && pnpm test\r\n"
 got,ok:=terminalShellCommand(line,Options{Color:true})
 if !ok || ansi.Strip(got)!=line {t.Fatal(got)}
 roles:=map[ui.Role]bool{}
 for _,span:=range shellCommandSpans(strings.TrimRight(line,"\r\n")) {roles[span.Role]=true}
 for _,role:=range []ui.Role{ui.Primary,ui.Info,ui.File,ui.Accent} {if !roles[role] {t.Fatal(role)}}
 raw,_:=terminalShellCommand(line,Options{})
 if raw!=line {t.Fatal(raw)}
 if _,ok:=terminalShellCommand("rod@host % pnpm test",Options{Color:true});ok {t.Fatal("prompt recognized")}
}
