package rodlog

import (
 "bytes"
 "strings"
 "testing"
)

func TestIndependentStreams(t *testing.T) {
 engine:=New(Options{Mode:Enhance})
 engine.Renderer=JSONLRenderer{}
 var a,b bytes.Buffer
 first,second:=engine.NewStream(&a),engine.NewStream(&b)
 for _,item:=range []struct{s *Stream;line string}{{first,"src/app.ts(1,2): error TS2322: bad\n"},{second,"[worker] PASS compilation (17ms)\n"},{first,"continuation\n"}} {
 if err:=item.s.WriteLine(item.line);err!=nil{t.Fatal(err)}
 }
 if err:=first.Close();err!=nil{t.Fatal(err)}
 if err:=second.Close();err!=nil{t.Fatal(err)}
 if !strings.Contains(a.String(),"TS2322") || strings.Contains(b.String(),"TS2322") || !strings.Contains(b.String(),"worker"){t.Fatalf("%s / %s",a.String(),b.String())}
}
