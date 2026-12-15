package rodlog

import "testing"

func TestVisualSectionOrigins(t *testing.T) {
 for label,want:=range map[string]string{"PLAYWRIGHT DOWNLOAD":"PLAYWRIGHT","JSON OUTPUT":"JSON","OXLINT CHECK":"OXLINT"} {
 if got:=string(terminalTitleOrigin(label));got!=want {t.Fatalf("%s: %s",label,got)}
 }
}
