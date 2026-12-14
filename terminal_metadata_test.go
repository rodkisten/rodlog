package rodlog

import (
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestTerminalMetadataLine(t *testing.T) {
 for _,line:=range []string{"daemon version: 0.4.1\r\n","extension connected: false\n","status: online\n"} {
  got,ok:=terminalMetadataLine(line,Options{Color:true})
  if !ok || ansi.Strip(got)!=line {t.Fatalf("%q: %q",line,got)}
 }
 if _,ok:=terminalMetadataLine("status: arbitrary\n",Options{});ok {t.Fatal("unknown status")}
}
