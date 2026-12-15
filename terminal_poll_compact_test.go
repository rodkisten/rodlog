package rodlog

import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestSupervisorCompactRuntime(t *testing.T) {
 line:="[003/180] supervisor=active result=success runtime=2a4ea6112e9c30584bc22d732800a7733cae5e0f\r\n"
 got,ok:=terminalPollLine(line,Options{Color:true,ViewportWidth:58})
 if !ok || !strings.Contains(ansi.Strip(got),"2a4ea6112e9c…") {t.Fatal(got)}
 raw,_:=terminalPollLine(line,Options{})
 if raw!=line {t.Fatal("raw hash changed")}
}
