package main

import (
 "os"
 "path/filepath"
 "reflect"
 "testing"
)

func TestContextualRecoveryBuffer(t *testing.T) {
 dir:=t.TempDir()
 t.Setenv("PATH",dir)
 t.Setenv("RODLOG_INVENTORY_CACHE","off")
 fixtures:=map[string]string{
  "git":"#!/bin/sh\nprintf '%s\\n' commit count config commit-tree contrib commit-graph status checkout remote\n",
  "pnpm":"#!/bin/sh\nprintf 'Commands:\\n  install  Install dependencies\\n  add  Add dependencies\\n'\n",
 }
 for name,body:=range fixtures {
  if err:=os.WriteFile(filepath.Join(dir,name),[]byte(body),0700);err!=nil {t.Fatal(err)}
 }
 for _,tc:=range []struct{input string;want []string}{
  {"got comit",[]string{"git commit"}},
  {"  got  comit  -m 'mensagem' ",[]string{"  git  commit  -m 'mensagem' "}},
  {"got status",[]string{"git status"}},
  {"git comit",[]string{"git commit"}},
  {"gutcommit",[]string{"git commit"}},
  {"pnpninstal",[]string{"pnpm install"}},
  {"pmominsatl",[]string{"pnpm install"}},
  {"git status",nil},
  {"pnpm install",nil},
  {"onominatall",nil},
  {"got xyzzy",nil},
  {"got comit | cat",nil},
  {"got comit > out",nil},
  {"FOO=bar got comit",nil},
  {"'got' comit",nil},
 } {
  got:=recoveryBufferChoices(tc.input)
  if !reflect.DeepEqual(got,tc.want) {t.Errorf("%q: got %q want %q",tc.input,got,tc.want)}
  wantCode:=3
  if len(tc.want)>0 {wantCode=0}
  if code:=recoveryCheck(tc.input);code!=wantCode {t.Errorf("%q: check=%d want %d",tc.input,code,wantCode)}
 }
 if err:=os.WriteFile(filepath.Join(dir,"got"),[]byte("#!/bin/sh\n"),0700);err!=nil {t.Fatal(err)}
 if got:=recoveryBufferChoices("got comit");len(got)>0 {t.Fatalf("existing tool replaced: %q",got)}
}

func TestContextualJoinedSuffix(t *testing.T) {
 for _,tc:=range []struct{input string;names []string;want string}{
  {"insatl",[]string{"install","add"},"install"},
  {"insatl",[]string{"install","install"},"install"},
  {"insatl",[]string{"install","insati"},"insati"},
  {"insatl",[]string{"insati","insato"},""},
  {"xyzxyz",[]string{"install"},""},
  {"ps",[]string{"ps"},""},
 } {
  if got:=contextualJoinedSuffix(tc.input,tc.names);got!=tc.want {t.Errorf("%q: got %q want %q",tc.input,got,tc.want)}
 }
}
