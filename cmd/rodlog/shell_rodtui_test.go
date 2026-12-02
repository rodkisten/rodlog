package main

import "testing"

func TestDecodeRodtuiSelection(t *testing.T) {
 labels:=[]string{"git checkout","git status"}
 for _,tc:=range []struct{raw string;valid bool}{
  {`{"selected":[{"index":1,"value":"git status"}]}`,true},
  {`{"selected":[{"index":0,"value":"git status"}]}`,false},
  {`{"selected":[{"index":9,"value":"git status"}]}`,false},
  {`{"selected":[{"value":"git checkout"}]}`,false},
  {`{"selected":[]}`,false},
 } {
  i,err:=decodeRodtuiSelection([]byte(tc.raw),labels)
  if (err==nil)!=tc.valid || (tc.valid && i!=1) {t.Fatalf("%s: %d %v",tc.raw,i,err)}
 }
}
