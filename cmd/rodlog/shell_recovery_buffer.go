package main

import (
 "io"
 "strings"
 "github.com/rodkisten/rodlog/matching"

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
 if nested:=nestedBufferRecovery(source);nested!="" {return []string{nested}}
 if choices:=executableRecoveryChoices(source);len(choices)>0 {return choices}
 tool,typo,start,end,ok:=recoveryBufferSpan(source)
 if !ok {return nil}
 original:=tool
 tool=resolveRecoveryTool(tool)
 if tool!="git" {return nil}
 output,err:=discoverInventory(gitInventoryProvider{})
 if err!=nil || !shouldRecover(typo,strings.Fields(string(output))) {return nil}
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

func nestedBufferRecovery(source string) string {
 tool,first,a,b,ok:=recoveryBufferSpan(source)
 if !ok {return ""}
 file,err:=syntax.NewParser().Parse(strings.NewReader(source),"")
 if err!=nil {return ""}
 call:=file.Stmts[0].Cmd.(*syntax.CallExpr)
 if len(call.Args)<3 {return ""}
 word:=call.Args[2]
 second:=word.Lit()
 c,d:=int(word.Pos().Offset()),int(word.End().Offset())
 if !recoveryWord.MatchString(second)||c<b||d>len(source)||c>=d||source[c:d]!=second {return ""}
 // Only correct two erroneous tokens together; never reinterpret a valid parent argument.
 var best string
 for _,path:=range nestedRecoveryPaths()[tool] {
  parts:=strings.Fields(path)
  if len(parts)!=2 || first==parts[0] || second==parts[1] {continue}
  if matching.DamerauLevenshtein(first,parts[0])!=1 || matching.DamerauLevenshtein(second,parts[1])!=1 {continue}
  candidate:=source[:a]+parts[0]+source[b:c]+parts[1]+source[d:]
  if best!="" && best!=candidate {return ""}
  best=candidate
 }
 return best
}
