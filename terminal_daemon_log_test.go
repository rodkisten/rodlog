package rodlog
import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
)
func TestTerminalDaemonLog(t *testing.T) {
 line:=`{"level":"warn","ts":"2026-12-13T18:11:53.967Z","caller":"audit/audit.go:93","msg":"security event","event":"handshake.ok","client":"scriptcat:abc","reason":""}`+"\r\n"
 got,ok:=terminalDaemonLog(line,Options{Color:true,ViewportWidth:58})
 if !ok {t.Fatal("not recognized")}
 plain:=ansi.Strip(got)
 for _,want:=range []string{"WARN","security event","audit/audit.go:93","handshake.ok","scriptcat:abc","reason: \"\""} {if !strings.Contains(plain,want){t.Fatal(plain)}}
 if strings.Contains(strings.ReplaceAll(got,"\r\n",""),"\n"){t.Fatal("lost CRLF")}
 if _,ok:=terminalDaemonLog(`{"level":"info","msg":"hello"}`+"\n",Options{});ok{t.Fatal("ambiguous log")}
}
