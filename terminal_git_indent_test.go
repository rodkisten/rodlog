package rodlog

import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestWrapDiffCode(t *testing.T) {
 body:=strings.Repeat("abcdef",12)
 got:=ansi.Strip(wrapDiffCode("+","│ │ ",body,32,"\r\n"))
 rows:=strings.Split(got,"\r\n")
 if len(rows)<2 {t.Fatal(got)}
 var joined strings.Builder
 for i,row:=range rows {
  if ansi.StringWidth(row)>=32 {t.Fatal(row)}
  prefix:=" │ │ "
  if i==0 {prefix="+│ │ "}
  if !strings.HasPrefix(row,prefix) {t.Fatal(row)}
  joined.WriteString(strings.TrimPrefix(row,prefix))
 }
 if joined.String()!=body {t.Fatal(joined.String())}
}
