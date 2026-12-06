package main

import (
 "bytes"
 "encoding/json"
 "strings"
 "testing"
)

func TestGlobalOverview(t *testing.T) {
 for _,tc:=range []struct{args []string;code int;status string}{
  {[]string{"--overview","--","sh","-c","printf 'PASS build (12ms)\\n'; exit 0"},0,"passed"},
  {[]string{"exec","--overview","--","sh","-c","echo error; exit 7"},7,"failed"},
  {[]string{"--overview"},0,"unknown"},
 } {
  var out,err bytes.Buffer
  if got:=run(tc.args,strings.NewReader("npm warn deprecated\n"),&out,&err);got!=tc.code {t.Fatalf("exit %d: %s",got,err.String())}
  var result struct {Type string;Status string;Components []map[string]any}
  if e:=json.Unmarshal(out.Bytes(),&result);e!=nil {t.Fatal(e)}
  if result.Type!="overview" || result.Status!=tc.status || len(result.Components)<3 {t.Fatalf("unexpected overview: %s",out.String())}
 }
}
