package main

import (
 "strings"
 "mvdan.cc/sh/v3/syntax"
)

// Only a standalone literal executable is accepted here. Multi-token
// recovery remains delegated to the contextual subcommand path.
func executableRecovery(source string) (string,bool) {
 if len(source)>16384 || strings.ContainsAny(source,"\r\n") {return "",false}
 file,err:=syntax.NewParser().Parse(strings.NewReader(source),"")
 if err!=nil || len(file.Stmts)!=1 {return "",false}
 stmt:=file.Stmts[0]
 if stmt.Background || len(stmt.Redirs)!=0 {return "",false}
 call,ok:=stmt.Cmd.(*syntax.CallExpr)
 if !ok || len(call.Assigns)!=0 || len(call.Args)!=1 {return "",false}
 word:=call.Args[0]
 name:=word.Lit()
 a,b:=int(word.Pos().Offset()),int(word.End().Offset())
 if !recoveryWord.MatchString(name) || a<0 || b>len(source) || a>=b || source[a:b]!=name || strings.TrimSpace(source[b:])!="" {return "",false}
 candidate:=resolveRecoveryTool(name)
 if candidate=="" || candidate==name {return "",false}
 return source[:a]+candidate+source[b:],true
}
