package rodlog

import (
	"testing"
	"strings"
	"github.com/rodkisten/rodlog/ui"
)

func TestVitestSemanticMetadata(t *testing.T) {
	value:="(12 tests | 2 failed | 1 skipped) 128ms"
	spans:=vitestMetadata(value)
	var out strings.Builder
	roles:=map[ui.Role]bool{}
	for _,s:=range spans {out.WriteString(s.Text);roles[s.Role]=true}
	if out.String()!=value {t.Fatal(out.String())}
	for _,role:=range []ui.Role{ui.Number,ui.Error,ui.Warning,ui.Duration} {
		if !roles[role] {t.Fatalf("missing %v",role)}
	}
}
