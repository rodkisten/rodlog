package main

import (
 "bytes"
 "encoding/json"
 "testing"

 "github.com/rodkisten/rodlog"
)

func TestOverviewContract(t *testing.T) {
 var out bytes.Buffer
 events:=normalizeOverviewEvents([]rodlog.Event{{Sequence:1,Tool:rodlog.NPM,Level:rodlog.Info,Text:"ok"}})
 if err:=writeOverview(&out,"test","passed",[]map[string]any{{"type":"log-viewer","events":events}},nil);err!=nil {t.Fatal(err)}
 var payload struct { Components []struct {Events []map[string]any} }
 if err:=json.Unmarshal(out.Bytes(),&payload);err!=nil {t.Fatal(err)}
 e:=payload.Components[0].Events[0]
 if e["sequence"]!=float64(1) || e["tool"]!="npm" || e["Text"]!=nil {t.Fatalf("unexpected event: %#v",e)}
 out.Reset()
 if err:=writeRecoveryOverview(&out,1,0,2,2,2,2,nil,[]recoveryResult{});err!=nil {t.Fatal(err)}
 var recovery map[string]json.RawMessage
 if err:=json.Unmarshal(out.Bytes(),&recovery);err!=nil {t.Fatal(err)}
 for _,key:=range []string{"components","summary","latency","metrics","results"} {if recovery[key]==nil {t.Fatalf("missing %s",key)}}
}
