package main

import (
 "bufio"
 "encoding/base64"
 "encoding/json"
 "flag"
 "fmt"
 "io"
 "strings"
 "regexp"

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

// Recognize pnpm recursive and task-runner package prefixes, not arbitrary colons.
var packagePrefix = regexp.MustCompile(`^(?:\x1b?\[[0-9;]*m)*((?:@[a-zA-Z0-9_.-]+/)?[a-zA-Z0-9_.-]+:[a-zA-Z0-9_.-]+)(?:\x1b?\[[0-9;]*m)*:(?:\x1b?\[[0-9;]*m)*[ \t]?`)

var summaryRow = regexp.MustCompile(`^(Test Files|Tests|Duration|Start at|Tasks:|Cached:|Time:)\s+(.+)package main

import (
 "bufio"
 "encoding/base64"
 "encoding/json"
 "flag"
 "fmt"
 "io"
 "strings"
 "regexp"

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

// Recognize pnpm recursive and task-runner package prefixes, not arbitrary colons.
var packagePrefix = regexp.MustCompile(`^(?:\x1b?\[[0-9;]*m)*((?:@[a-zA-Z0-9_.-]+/)?[a-zA-Z0-9_.-]+:[a-zA-Z0-9_.-]+)(?:\x1b?\[[0-9;]*m)*:(?:\x1b?\[[0-9;]*m)*[ \t]?`)

)

func runOrb(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
 flags := flag.NewFlagSet("orb", flag.ContinueOnError)
 flags.SetOutput(stderr)
 output := flags.String("output", "terminal", "terminal|jsonl")
 if flags.Parse(args) != nil || (*output != "terminal" && *output != "jsonl") { return 2 }
 scanner := bufio.NewScanner(stdin)
 scanner.Buffer(make([]byte, 65536), 4*1024*1024)
 pending := map[string]string{}
 streams := map[string]*rodlog.Stream{}
 lastPackage := map[string]string{}
 var renderErr error
 emit := func(e orbEvent, line string) {
  // Runner lifecycle records are not compiler output. Preserve their structured fields.
  if _, payload, ok := strings.Cut(strings.TrimSpace(line), "[orb-runner] "); ok {
   var fields map[string]any
   if json.Unmarshal([]byte(payload), &fields) == nil && fields["stage"] != nil {
    if *output == "jsonl" {
     err := json.NewEncoder(stdout).Encode(map[string]any{"type":"runner.stage","jobId":e.JobID,"commandId":e.CommandID,"stream":e.Stream,"fields":fields})
     if err != nil && renderErr == nil { renderErr = err }
    } else {
     stage := strings.ReplaceAll(fmt.Sprint(fields["stage"]), "_", " ")
     _, err := fmt.Fprintf(stdout, "◆ %s\n", stage)
     if err != nil && renderErr == nil { renderErr = err }
    }
    return
   }
  }
  key := e.JobID+"/"+e.CommandID+"/"+e.Stream
  if match := packagePrefix.FindStringSubmatch(line); match != nil {
   if lastPackage[key] != match[1] {
    if *output == "jsonl" {
     if err := json.NewEncoder(stdout).Encode(map[string]any{"type":"semantic.output","jobId":e.JobID,"commandId":e.CommandID,"stream":e.Stream,"text":"▸ "+match[1]}); err != nil && renderErr == nil { renderErr = err }
    } else { fmt.Fprintf(stdout,"▸ %s\n",match[1]) }
    lastPackage[key] = match[1]
   }
   line = line[len(match[0]):]
  } else { delete(lastPackage,key) }
  // Recognize summary rows without consuming the surrounding tool output.
  if *output == "jsonl" {
   clean := strings.TrimSpace(regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(line, ""))
   if match := summaryRow.FindStringSubmatch(clean); match != nil {
    tool := "vitest"
    if strings.HasSuffix(match[1], ":") { tool = "turbo" }
    err := json.NewEncoder(stdout).Encode(map[string]any{"type":"semantic.output","jobId":e.JobID,"commandId":e.CommandID,"stream":e.Stream,"text":clean,"tool":tool,"semantic":map[string]any{"kind":"summary.row","label":strings.TrimSuffix(match[1],":"),"value":match[2]}})
    if err != nil && renderErr == nil { renderErr = err }
    return
   }
  }
  stream:=streams[key]
  if stream==nil {
   engine:=rodlog.New(rodlog.Options{Mode:rodlog.Transform,Color:*output=="terminal"})
   if *output=="jsonl" {
    engine.Renderer=orbRenderer{event:e}
   }
   stream=engine.NewStream(stdout)
   streams[key]=stream
  }
  if err:=stream.WriteLine(line);err!=nil && renderErr==nil {renderErr=err}
 }
 for scanner.Scan() {
  var e orbEvent
  if json.Unmarshal(scanner.Bytes(),&e)!=nil { fmt.Fprintln(stderr,"invalid Orb event"); return 1 }
  if e.Type=="command.started" || e.Type=="command.finished" || e.Data=="" {
   if e.Type=="command.finished" {
    prefix:=e.JobID+"/"+e.CommandID+"/"
    for key,line:=range pending { if strings.HasPrefix(key,prefix) { child:=e; child.Stream=strings.TrimPrefix(key,prefix); if line!="" { emit(child,line) }; delete(pending,key); if stream:=streams[key];stream!=nil {if err:=stream.Close();err!=nil {fmt.Fprintln(stderr,err);return 1};delete(streams,key);delete(lastPackage,key)} } }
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
 for _,stream:=range streams {if err:=stream.Close();err!=nil {fmt.Fprintln(stderr,err);return 1}}
 if renderErr!=nil {fmt.Fprintln(stderr,renderErr);return 1}
 if err:=scanner.Err(); err!=nil { fmt.Fprintln(stderr,err); return 1 }
 return 0
}
