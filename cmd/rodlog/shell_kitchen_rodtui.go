package main

import (
 "encoding/json"
 "fmt"
 "io"
 "os"
 "os/exec"
 "sort"
)

func kitchenRodtuiArgs(total,failed int,ms,p50,p95,p99 float64,m map[string]uint64,rows []recoveryResult) []string {
 args:=[]string{"layout"}
 add:=func(size string,widget map[string]any){
  data,_:=json.Marshal(widget)
  args=append(args,"--widget",size+":"+string(data))
 }
 add("2",map[string]any{"type":"text","text":"RODLOG / WARP DRIVE"})
 items:=[]string{fmt.Sprintf("Tests: %d/%d passed | %d failed",total-failed,total,failed),fmt.Sprintf("Mean %.2f ms | Total %.2f ms",ms/float64(total),ms),fmt.Sprintf("p50 %.2f | p95 %.2f | p99 %.2f ms",p50,p95,p99)}
 for _,name:=range []string{"path","provider"}{
  l1,l2,miss:=m[name+"_memory_hits"],m[name+"_disk_hits"],m[name+"_misses"]
  items=append(items,fmt.Sprintf("%s: L1 %d | L2 %d | Miss %d | %.2f ms",name,l1,l2,miss,float64(m[name+"_ns"])/1e6))
 }
 add("7",map[string]any{"type":"list","items":items})
 ranked:=append([]recoveryResult(nil),rows...)
 sort.SliceStable(ranked,func(i,j int)bool{return ranked[i].MS>ranked[j].MS})
 details:=[]string{}
 for _,r:=range ranked{
  mark:="✓";if !r.Passed{mark="✗"}
  details=append(details,fmt.Sprintf("%s %.2f ms | %s",mark,r.MS,r.Source))
 }
 if len(details)==0{details=append(details,"No scenarios in current filter")}
 add("*",map[string]any{"type":"list","items":details})
 return args
}
func renderKitchenRodtui(stdout,stderr io.Writer,total,failed int,ms,p50,p95,p99 float64,m map[string]uint64,rows []recoveryResult) error {
 file,ok:=stdout.(*os.File)
 if !ok{return fmt.Errorf("interactive terminal required")}
 info,err:=file.Stat()
 if err!=nil||info.Mode()&os.ModeCharDevice==0{return fmt.Errorf("interactive terminal required")}
 binary,err:=exec.LookPath("rodtui")
 if err!=nil{return err}
 cmd:=exec.Command(binary,kitchenRodtuiArgs(total,failed,ms,p50,p95,p99,m,rows)...)
 cmd.Stdin=os.Stdin;cmd.Stdout=stdout;cmd.Stderr=stderr
 return cmd.Run()
}
