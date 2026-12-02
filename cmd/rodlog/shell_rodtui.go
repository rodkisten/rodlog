package main

import (
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "os/exec"
 "strings"
)

func decodeRodtuiSelection(raw []byte, labels []string) (int,error) {
 var result struct {
  Selected []struct { Index *int `json:"index"`; Value string `json:"value"` } `json:"selected"`
 }
 if err:=json.Unmarshal(raw,&result);err!=nil {return -1,err}
 if len(result.Selected)!=1 {return -1,fmt.Errorf("expected one selection")}
 item:=result.Selected[0]
 if item.Index==nil || *item.Index<0 || *item.Index>=len(labels) || labels[*item.Index]!=item.Value {return -1,fmt.Errorf("invalid selection")}
 return *item.Index,nil
}

// runRecoverySelect returns the original candidate as JSON, never executes it.
func runRecoverySelect(tool,typo string,stdout,stderr io.Writer) int {
 if !recoveryWord.MatchString(tool)||!recoveryWord.MatchString(typo) {return 2}
 choice, code := selectRecoveryChoice(tool, typo, stderr)
 if code != 0 { return code }
 if err := json.NewEncoder(stdout).Encode(choice); err != nil { return 1 }
 return 0
}

func selectRecoveryChoice(tool, typo string, stderr io.Writer) (CommandChoice, int) {
 choices:=subcommandChoices([]string{"-c",tool+" "+typo},"")
 var safe []CommandChoice
 var labels []string
 for _,choice:=range choices {
  if len(choice.Argv)!=2 || choice.Argv[0]!=tool || !recoveryWord.MatchString(choice.Argv[1]) {continue}
  safe=append(safe,choice)
  labels=append(labels,strings.Join(choice.Argv," "))
 }
 if len(safe)==0 {return CommandChoice{},1}
 index,code:=selectRecoveryLabel(labels,stderr)
 if code!=0 {return CommandChoice{},code}
 return safe[index],0
}

func selectRecoveryLabel(labels []string,stderr io.Writer) (int,int) {
 path,err:=exec.LookPath("rodtui")
 if err!=nil {fmt.Fprintln(stderr,"rodtui unavailable; use recover-choices");return -1,1}
 cmd:=exec.Command(path,recoverySelectorArgs(len(labels))...)
 cmd.Stdin=strings.NewReader(strings.Join(labels,"\n")+"\n")
 cmd.Stderr=stderr
 var output bytes.Buffer
 cmd.Stdout=&output
 if err:=cmd.Run();err!=nil {return -1,1}
 index,err:=decodeRodtuiSelection(output.Bytes(),labels)
 if err!=nil {fmt.Fprintln(stderr,err);return -1,1}
 return index,0
}

// Single candidates need confirmation, not a search field.
func recoverySelectorArgs(count int) []string {
 args:=[]string{"choose","--title","Rodlog · Did you mean?","--theme","rod","--border","rounded","--output","json"}
 if count>1 {args=append(args,"--filter")}
 return args
}
