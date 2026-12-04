package main

import (
 "bufio"
 "encoding/base64"
 "encoding/json"
 "flag"
 "fmt"
 "io"
 "strings"

 "github.com/rodkisten/rodlog"
)

type orbEvent struct {
 Type string `json:"type"`
 JobID string `json:"jobId"`
 CommandID string `json:"commandId"`
 Stream string `json:"stream"`
 Data string `json:"data"`
 Argv []string `json:"argv"`
 Cwd string `json:"cwd"`
 Status string `json:"status"`
 ExitCode *int `json:"exitCode"`
 DurationMs int64 `json:"durationMs"`
}

func runOrb(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
 flags := flag.NewFlagSet("orb", flag.ContinueOnError)
 flags.SetOutput(stderr)
 output := flags.String("output", "terminal", "terminal|jsonl")
 if flags.Parse(args) != nil || (*output != "terminal" && *output != "jsonl") { return 2 }
 scanner := bufio.NewScanner(stdin)
 scanner.Buffer(make([]byte, 65536), 4*1024*1024)
 pending := map[string]string{}
 tools := map[string]rodlog.Tool{}
 encoder := json.NewEncoder(stdout)
 emit := func(e orbEvent, line string) {
  key := e.JobID+"/"+e.CommandID+"/"+e.Stream
  tool := rodlog.Detect(line)
  if tool == rodlog.Generic && tools[key] != "" { tool = tools[key] }
  tools[key] = tool
  diagnostic := rodlog.ParseDiagnostic(tool,line)
  level := rodlog.Classify(line)
  if diagnostic != nil { level = diagnostic.Level }
  if *output == "jsonl" {
   _ = encoder.Encode(map[string]interface{}{"type":"semantic.output","jobId":e.JobID,"commandId":e.CommandID,"stream":e.Stream,"tool":tool,"level":level,"text":line,"diagnostic":diagnostic,"semantic":rodlog.ParseBuildEvent(line)})
  } else {
   _, _ = stdout.Write(rodlog.Render(rodlog.Event{Tool:tool,Level:level,Text:line,Diagnostic:diagnostic},rodlog.Options{Mode:rodlog.Enhance,Color:true}))
  }
 }
 for scanner.Scan() {
  var e orbEvent
  if json.Unmarshal(scanner.Bytes(),&e)!=nil { fmt.Fprintln(stderr,"invalid Orb event"); return 1 }
  if e.Type=="command.started" || e.Type=="command.finished" || e.Data=="" {
   if e.Type=="command.finished" {
    prefix:=e.JobID+"/"+e.CommandID+"/"
    for key,line:=range pending { if strings.HasPrefix(key,prefix) { child:=e; child.Stream=strings.TrimPrefix(key,prefix); emit(child,line); delete(pending,key); delete(tools,key) } }
   }
   if *output=="jsonl" { fmt.Fprintln(stdout,scanner.Text()) } else if e.Type=="command.started" { fmt.Fprintf(stdout,"\n━━━ %s · %s ━━━\n",strings.Join(e.Argv," "),e.Cwd) } else if e.Type=="command.finished" { fmt.Fprintf(stdout,"\n━━━ %s · %dms ━━━\n",e.Status,e.DurationMs) }
   continue
  }
  data,err:=base64.StdEncoding.DecodeString(e.Data)
  if err!=nil { fmt.Fprintln(stderr,err); return 1 }
  key:=e.JobID+"/"+e.CommandID+"/"+e.Stream
  lines:=strings.Split(pending[key]+string(data),"\n")
  for _,line:=range lines[:len(lines)-1] { emit(e,line+"\n") }
  pending[key]=lines[len(lines)-1]
  if len(pending[key])>1024*1024 { emit(e,pending[key]); delete(pending,key) }
 }
 for key,line:=range pending { if line!="" { parts:=strings.SplitN(key,"/",3); emit(orbEvent{JobID:parts[0],CommandID:parts[1],Stream:parts[2]},line) } }
 if err:=scanner.Err(); err!=nil { fmt.Fprintln(stderr,err); return 1 }
 return 0
}
