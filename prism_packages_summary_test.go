package rodlog

import (
 "strings"
 "testing"
 "github.com/rodkisten/rodlog/ui"
)

func TestPNPMSummarySemanticRoles(t *testing.T) {
 value:="Done in 5.8s using pnpm v12.23.0"
 var out strings.Builder
 roles:=map[ui.Role]bool{}
 for _,span:=range pnpmSummarySpans(value) {out.WriteString(span.Text);roles[span.Role]=true}
 if out.String()!=value {t.Fatal(out.String())}
 for _,role:=range []ui.Role{ui.Success,ui.Duration,ui.Version} {
 if !roles[role] {t.Fatalf("missing %v",role)}
 }
 raw,_:=renderPrismPackages(value+"\r\n",PNPM,Options{})
 if raw!=value+"\r\n" {t.Fatal(raw)}
}
