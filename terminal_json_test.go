package rodlog

import (
 "encoding/json"
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestTerminalJSONPolicy(t *testing.T) {
 line:="{\"name\":\"hello\",\"n\":12345678901234567890,\"nested\":[true,null]}\r\n"
 opts:=Options{Color:true}
 for _,mode:=range []string{"","render","pretty","raw"} {
  got,ok:=terminalJSON(line,opts,mode)
  if !ok || !json.Valid([]byte(ansi.Strip(got))) {t.Fatalf("%s: %q",mode,got)}
  if mode=="raw" && got!=line {t.Fatal("raw changed")}
  if !strings.Contains(got,"12345678901234567890"){t.Fatal("number changed")}
 }
 if _,ok:=terminalJSON("[INFO] hello\n",opts,"");ok{t.Fatal("not JSON")}
}
