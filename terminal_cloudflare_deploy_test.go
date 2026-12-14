package rodlog

import (
 "strings"
 "testing"
)

func TestTerminalCloudflareDeploy(t *testing.T) {
 for _, line := range []string{"Total Upload: 842.41 KiB / gzip: 184.22 KiB\n","Uploaded jardim-api (4.82 sec)\n","Deployed jardim-api triggers (1.24 sec)\r\n"} {
  got,ok := terminalCloudflareDeploy(line,Options{Color:true,ViewportWidth:40})
  if !ok || got==line { t.Fatalf("not rendered: %q",line) }
  if strings.HasSuffix(line,"\r\n") && !strings.HasSuffix(got,"\r\n") { t.Fatal("lost CRLF") }
 }
 line := "Deployment failed\n"
 if got,ok := terminalCloudflareDeploy(line,Options{Color:true}); ok || got!=line { t.Fatal("unknown output changed") }
}
