package rodlog

import (
 "bytes"
 "encoding/json"
 "strings"
 "testing"
)

func TestDiagnosticOccurrencesJSONL(t *testing.T) {
 engine:=New(Options{Mode:Enhance})
 engine.Renderer=JSONLRenderer{}
 var out bytes.Buffer
 stream:=engine.NewStream(&out)
 for i:=0;i<3;i++ {if err:=stream.WriteLine("src/app.ts(1,2): error TS2322: bad\n");err!=nil{t.Fatal(err)}}
 if err:=stream.Close();err!=nil{t.Fatal(err)}
 lines:=strings.Split(strings.TrimSpace(out.String()),"\n")
 if len(lines)!=3 {t.Fatalf("expected all occurrences: %s",out.String())}
 for i,line:=range lines {var event Event;if err:=json.Unmarshal([]byte(line),&event);err!=nil{t.Fatal(err)};if event.DiagnosticOccurrence!=i+1{t.Fatalf("%#v",event)}}
}
