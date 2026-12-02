package main

import (
 "fmt"
 "io"
 "os/exec"
 "strings"

 "mvdan.cc/sh/v3/syntax"
)

// recoveryBufferSpan accepts a single simple command and identifies the literal
// subcommand byte span. Everything outside that span is preserved verbatim.
func recoveryBufferSpan(source string) (tool, typo string, start, end int, ok bool) {
 if len(source)>16384 || strings.ContainsAny(source,"\r\n") {return}
 file,err:=syntax.NewParser().Parse(strings.NewReader(source),"")
 if err!=nil || len(file.Stmts)!=1 {return}
 stmt:=file.Stmts[0]
 if stmt.Background || len(stmt.Redirs)!=0 {return}
 call,valid:=stmt.Cmd.(*syntax.CallExpr)
 if !valid || len(call.Assigns)!=0 || len(call.Args)<2 {return}
 tool,typo=call.Args[0].Lit(),call.Args[1].Lit()
 a,b:=int(call.Args[0].Pos().Offset()),int(call.Args[0].End().Offset())
 if a<0 || b>len(source) || a>=b || source[a:b]!=tool {return}
 if !recoveryWord.MatchString(tool)||!recoveryWord.MatchString(typo) {return}
 start,end=int(call.Args[1].Pos().Offset()),int(call.Args[1].End().Offset())
 ok=start>=0 && end<=len(source) && start<end && source[start:end]==typo
 return
}

func runRecoveryBuffer(source string, stdout, stderr io.Writer) int {
 tool,typo,start,end,ok:=recoveryBufferSpan(source)
 if !ok {fmt.Fprintln(stderr,"expected a simple literal command");return 2}
 original:=tool
 tool=resolveRecoveryTool(tool)
 if tool=="" {return 3}
 choice,code:=selectRecoveryChoice(tool,typo,stderr)
 if code!=0 {return code}
 corrected:=source[:start]+choice.Argv[1]+source[end:]
 if original!=tool {
  offset:=len(source)-len(strings.TrimLeft(source," \t"))
  if !strings.HasPrefix(source[offset:],original) {return 2}
  corrected=corrected[:offset]+tool+corrected[offset+len(original):]
 }
 if _,err:=io.WriteString(stdout,corrected);err!=nil {return 1}
 return 0
}

// resolveRecoveryTool never replaces an existing executable. The initial
// executable typo registry is intentionally limited to Git.
func resolveRecoveryTool(tool string) string {
 if _,err:=exec.LookPath(tool);err==nil {return tool}
 if tool!="got" && tool!="gti" && tool!="igt" {return ""}
 if _,err:=exec.LookPath("git");err!=nil {return ""}
 return "git"
}
