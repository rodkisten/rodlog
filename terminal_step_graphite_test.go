package rodlog

import (
 "strings"
 "testing"
)

func TestGraphiteStepSeparator(t *testing.T) {
 got,ok:=terminalSection("=== INITIALIZATION ===\r\n",58)
 if !ok || !strings.Contains(got,"") || !strings.Contains(got,"") || !strings.Contains(got,"48;2;98;102;110") || !strings.Contains(got,"48;2;53;56;62") || !strings.Contains(got,"38;2;255;255;255") || !strings.HasSuffix(got,"\r\n") {t.Fatal(got)}
 tool,ok:=terminalSection("=== PNPM DEPENDENCIES ===\n",58)
 if !ok || strings.Contains(tool,"48;2;53;56;62") {t.Fatal(tool)}
}
