package main

import "testing"

func TestRecoveryBufferSpan(t *testing.T) {
 source:="  git  chekotu 'feature branch' --force"
 tool,typo,start,end,ok:=recoveryBufferSpan(source)
 if !ok || tool!="git" || typo!="chekotu" || source[:start]+"checkout"+source[end:]!="  git  checkout 'feature branch' --force" {t.Fatal("unexpected span")}
 for _,source:=range []string{"git chekotu | cat","git chekotu; echo hi","git chekotu > out","git $cmd","git chekotu &"} {
  if _,_,_,_,ok:=recoveryBufferSpan(source);ok {t.Fatalf("accepted %q",source)}
 }
}
