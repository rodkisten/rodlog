package main

import (
 "context"
 "encoding/json"
 "fmt"
 "io"
 "os/exec"
 "time"

 "github.com/charmbracelet/x/ansi"
 "github.com/rodkisten/rodlog"
)

type overviewCollector struct {
 counts map[rodlog.Level]int
 tools map[rodlog.Tool]int
 events []rodlog.Event
 diagnostics []rodlog.Event
 steps []rodlog.BuildEvent
 total int
 specialized overviewSpecialized
}

func (c *overviewCollector) Render(e rodlog.Event) ([]byte,error) {
 c.total++
 c.counts[e.Level]++
 c.tools[e.Tool]++
 e.Text = ansi.Strip(e.Text)
 c.specialized.observe(e)
 if len(e.Text)>4096 { e.Text=e.Text[:4096] }
 if len(c.events)<256 { c.events=append(c.events,e) }
 if e.Diagnostic!=nil && len(c.diagnostics)<128 { c.diagnostics=append(c.diagnostics,e) }
 if e.Semantic!=nil && len(c.steps)<128 { c.steps=append(c.steps,*e.Semantic) }
 return nil,nil
}

func runOverview(ctx context.Context, engine *rodlog.Engine, command bool, argv []string, stdin io.Reader, stdout, stderr io.Writer) int {
 start:=time.Now()
 c:=&overviewCollector{counts:map[rodlog.Level]int{},tools:map[rodlog.Tool]int{},events:[]rodlog.Event{},diagnostics:[]rodlog.Event{},steps:[]rodlog.BuildEvent{}}
 engine.Options.Mode=rodlog.Enhance
 engine.Options.Color=false
 engine.Options.Links=false
 engine.Renderer=c
 code:=0
 var failure error
 if command {
  if engine.Options.Tool==rodlog.Auto { if detected:=rodlog.DetectCommand(argv); detected!=rodlog.Generic {engine.Options.Tool=detected} }
  cmd:=exec.CommandContext(ctx,argv[0],argv[1:]...)
  cmd.Stdin=stdin
  reader,writer:=io.Pipe()
  cmd.Stdout=writer
  cmd.Stderr=writer
  if err:=cmd.Start();err!=nil {code=127;failure=err;reader.Close();writer.Close()} else {
   done:=make(chan error,1)
   go func(){err:=cmd.Wait();writer.Close();done<-err}()
   if err:=engine.Process(ctx,reader,io.Discard);err!=nil {failure=err;code=1;reader.Close();_ = cmd.Process.Kill()}
   reader.Close()
   if err:=<-done;err!=nil && failure==nil {failure=err;code=1;if exit,ok:=err.(*exec.ExitError);ok && exit.ExitCode()>=0 {code=exit.ExitCode()}}
  }
 } else if err:=engine.Process(ctx,stdin,io.Discard);err!=nil {code=1;failure=err}
 status:="passed"
 if code!=0 {status="failed"} else if !command {status="unknown"}
 elapsed:=float64(time.Since(start))/float64(time.Millisecond)
 components:=[]map[string]any{
  {"type":"command-result","status":status,"duration_ms":elapsed,"exit_code":nil},
  {"type":"metric-grid","counts":c.counts,"tools":c.tools,"total_events":c.total},
  {"type":"log-viewer","events":c.events,"truncated":c.total>len(c.events)},
 }
 if command {components[0]["exit_code"]=code}
 if failure!=nil {components[0]["error"]=failure.Error()}
 if len(c.diagnostics)>0 {components=append(components,map[string]any{"type":"diagnostics","events":c.diagnostics})}
 if len(c.steps)>0 {components=append(components,map[string]any{"type":"build-steps","events":c.steps})}
 components=append(components,c.specialized.components()...)
 if err:=json.NewEncoder(stdout).Encode(map[string]any{"type":"overview","schema_version":1,"title":"Rodlog / Command Overview","status":status,"components":components});err!=nil {fmt.Fprintln(stderr,err);return 1}
 return code
}
