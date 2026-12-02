package main

import (
 "strings"
 "os"
 "os/exec"
 "github.com/rodkisten/rodlog/matching"
 "mvdan.cc/sh/v3/syntax"
)

// Only a standalone literal executable is accepted here. Multi-token
// recovery remains delegated to the contextual subcommand path.
func executableRecovery(source string) (string,bool) {
 choices:=executableRecoveryChoices(source)
 if len(choices)!=1 {return "",false}
 return choices[0],true
}

func executableRecoveryChoices(source string) []string {
 if len(source)>16384 || strings.ContainsAny(source,"\r\n") {return nil}
 file,err:=syntax.NewParser().Parse(strings.NewReader(source),"")
 if err!=nil || len(file.Stmts)!=1 {return nil}
 stmt:=file.Stmts[0]
 if stmt.Background || len(stmt.Redirs)!=0 {return nil}
 call,ok:=stmt.Cmd.(*syntax.CallExpr)
 if !ok || len(call.Assigns)!=0 || len(call.Args)==0 {return nil}
 word:=call.Args[0]
 name:=word.Lit()
 a,b:=int(word.Pos().Offset()),int(word.End().Offset())
 if !recoveryWord.MatchString(name) || a<0 || b>len(source) || a>=b || source[a:b]!=name {return nil}
 if _,err:=exec.LookPath(name);err==nil {return nil}
 if len(call.Args)>1 {
  var joined []string
  for _,corrected:=range joinedToolRecovery(name) {joined=append(joined,source[:a]+corrected+source[b:])}
  return joined
 }
 if strings.TrimSpace(source[b:])!="" {return nil}
 names:=pathExecutableNames(os.Getenv("PATH"))
 rows:=matching.Explain(name,names)
 var choices []string
 best:=-1.0
 for _,row:=range rows {
  if row.Reason=="exact_match" {return nil}
  if row.Reason!="eligible" {continue}
  if _,err:=exec.LookPath(row.Name);err!=nil {continue}
  if best<0 {best=row.Score}
  if best-row.Score>=0.12 || len(choices)>=6 {continue}
  choices=append(choices,source[:a]+row.Name+source[b:])
 }
 var joined []string
 for _,corrected:=range joinedToolRecovery(name) {joined=append(joined,source[:a]+corrected+source[b:])}
 choices=append(joined,choices...)
 if len(choices)>0 {return choices}
 return nil
}

// joinedGitRecovery uses the authoritative Git inventory and only considers
// a three-letter Git prefix. No guessed executable is launched.
func joinedGitRecovery(name string) []string {
 if len(name)<6 || len(name)>128 {return nil}
 if _,err:=exec.LookPath("git");err!=nil {return nil}
 prefix,suffix:=name[:3],name[3:]
 if matching.DamerauLevenshtein(prefix,"git")>1 {return nil}
 output,err:=discoverInventory(gitInventoryProvider{})
 if err!=nil {return nil}
 return joinedGitCandidates(suffix,strings.Fields(string(output)))
}

func joinedGitCandidate(suffix string,names []string) string {
 var safe []string
 for _,name:=range names {
  if !recoveryWord.MatchString(name)||strings.Contains(name,"--") {continue}
  if name==suffix {return "git "+name}
  safe=append(safe,name)
 }
 if candidate:=matching.Suggest(suffix,safe);candidate!="" {return "git "+candidate}
 // A recognized Git prefix supplies context for a unique two-edit suffix.
 if len(suffix)<5 {return ""}
 best:=""
 for _,name:=range safe {
  if matching.DamerauLevenshtein(suffix,name)!=2 {continue}
  if best!="" && best!=name {return ""}
  best=name
 }
 if best!="" {return "git "+best}
 return ""
}

// Preserve the conservative single-choice helper; interactive recovery can
// expose bounded ambiguity when an exact tool prefix supplies context.
func joinedGitCandidates(suffix string,names []string) []string {
 if candidate:=joinedGitCandidate(suffix,names);candidate!="" {return []string{candidate}}
 if len(suffix)<5 {return nil}
 var safe []string
 for _,name:=range names {
  if recoveryWord.MatchString(name)&&!strings.Contains(name,"--") {safe=append(safe,name)}
 }
 var out []string
 for _,row:=range matching.Explain(suffix,safe) {
  if row.Distance!=2 || !strings.HasPrefix(row.Name,suffix[:2]) {continue}
  out=append(out,"git "+row.Name)
  if len(out)==6 {break}
 }
 return out
}
