package main

import (
 "io"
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

// recoveryBufferChoices is shared by the interactive selector and dry-run tests.
func recoveryBufferChoices(source string) []string {
 if recoveryCheck(source)!=0 {return nil}
 if choices:=executableRecoveryChoices(source);len(choices)>0 {return choices}
 tool,typo,start,end,ok:=recoveryBufferSpan(source)
 if !ok {return nil}
 original:=tool
 tool=resolveRecoveryTool(tool)
 if tool=="" {return nil}
 var out []string
 for _,choice:=range subcommandChoices([]string{"-c",tool+" "+typo},"") {
  if len(choice.Argv)!=2 || choice.Argv[0]!=tool || !recoveryWord.MatchString(choice.Argv[1]) {continue}
  corrected:=source[:start]+choice.Argv[1]+source[end:]
  if original!=tool {
   offset:=len(source)-len(strings.TrimLeft(source," \t"))
   if !strings.HasPrefix(source[offset:],original) {continue}
   corrected=corrected[:offset]+tool+corrected[offset+len(original):]
  }
  out=append(out,corrected)
 }
 return out
}

func runRecoveryBuffer(source string,stdout,stderr io.Writer) int {
 choices:=recoveryBufferChoices(source)
 if len(choices)==0 {return 3}
 labels:=make([]string,len(choices))
 for i,choice:=range choices {labels[i]=strings.TrimSpace(choice)}
 index,code:=selectRecoveryLabel(labels,stderr)
 if code!=0 {return code}
 if _,err:=io.WriteString(stdout,choices[index]);err!=nil {return 1}
 return 0
}
