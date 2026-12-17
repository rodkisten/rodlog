package rodlog

import (
 "bytes"
 "io"
 "strings"
 "testing"
 "time"
)

func TestActivityContinuousRedraw(t *testing.T) {
 r,w:=io.Pipe()
 var out bytes.Buffer
 s:=TerminalStream{Marker:"visual",Width:func()int{return 58}}
 done:=make(chan error,1)
 go func(){done<-s.CopyWithActivity(&out,r)}()
 _,_ = io.WriteString(w,"\x1b]777;rodlog;visual;begin\x07")
 time.Sleep(850*time.Millisecond)
 _,_ = io.WriteString(w,"finished\r\n\x1b]777;rodlog;visual;end\x07")
 _=w.Close()
 select {
 case err:=<-done: if err!=nil {t.Fatal(err)}
 case <-time.After(3*time.Second): t.Fatal("activity did not terminate")
 }
 got:=out.String()
 if strings.Count(got,"Executando")!=1 || strings.Count(got,"●")<9 {t.Fatal("expected static label and animated dots")}
 if strings.Count(got,"\x1b[2K")!=1 {t.Fatal("full-line erase during animation")}
 if !strings.Contains(got,"\r\x1b[2Kfinished\r\n") || strings.Contains(got,"\x1b[1A") {t.Fatal("activity must clear only its own row")}
 if strings.Contains(got[strings.Index(got,"finished"):],"Executando") {t.Fatal("activity leaked after command")}
}
