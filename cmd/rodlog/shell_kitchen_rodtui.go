package main

import (
 "encoding/json"
 "fmt"
 "io"
 "os"
 "os/exec"
 "sort"
 "strings"
)

func kitchenRodtuiArgs(total,failed int,ms,p50,p95,p99 float64,m map[string]uint64,rows []recoveryResult) []string {
 args:=[]string{"layout"}
 add:=func(size string,widget map[string]any){
  data,_:=json.Marshal(widget)
  args=append(args,"--widget",size+":"+string(data))
 }
 type node = map[string]any
 text:=func(value,color string)node{return node{"type":"text","text":value,"style":node{"fg":color}}}
 child:=func(size int,n node)node{return node{"size":node{"fixed":size},"node":n}}
 panel:=func(title string,children ...node)node{return node{"type":"panel","title":title,"border":"rounded","child":node{"type":"column","children":children}}}
 state:="success";if failed>0{state="error"}
 add("5",panel(" WARP DRIVE ",
 child(1,node{"type":"status","label":fmt.Sprintf("%d/%d passed | %d failed",total-failed,total,failed),"state":state}),
 child(1,text(fmt.Sprintf("Mean %.2f ms | Total %.2f ms",ms/float64(total),ms),"#89B4FA")),
 child(1,text(fmt.Sprintf("p50 %.2f | p95 %.2f | p99 %.2f",p50,p95,p99),"#F9E2AF"))))
 caches:=[]node{}
 for _,name:=range []string{"path","provider"}{
  l1,l2,miss:=m[name+"_memory_hits"],m[name+"_disk_hits"],m[name+"_misses"]
  percent:=uint64(0);if n:=l1+l2+miss;n>0{percent=100*(l1+l2)/n}
  caches=append(caches,child(1,text(fmt.Sprintf("%s %d%% | L1 %d L2 %d Miss %d",name,percent,l1,l2,miss),"#89B4FA")),child(1,node{"type":"progress","percent":percent,"hide_label":true,"style":node{"fg":"#89B4FA"}}),child(1,text(fmt.Sprintf("Discovery %.2f ms",float64(m[name+"_ns"])/1e6),"#89B4FA")))
 }
 add("8",panel(" CACHE / EFFICIENCY ",caches...))
 ranked:=append([]recoveryResult(nil),rows...)
 sort.SliceStable(ranked,func(i,j int)bool{return ranked[i].MS>ranked[j].MS})
 details:=[][]string{}
 inspector:=[]string{}
 styles:=[][]node{}
 for _,r:=range ranked{
  mark:="OK";if !r.Passed{mark="FAIL"}
  details=append(details,[]string{mark,fmt.Sprintf("%.2f",r.MS),r.Source})
  statusColor:="#A6E3A1";if !r.Passed{statusColor="#F38BA8"}
  latencyColor:="#A6ADC8";if r.MS>=10{latencyColor="#F9E2AF"};if r.MS>=30{latencyColor="#F38BA8"}
  styles=append(styles,[]node{{"fg":statusColor},{"fg":latencyColor},{"fg":"#CDD6F4"}})
  expected:=r.Expected;if expected==""{expected="No correction expected"}
  choices:=strings.Join(r.Choices,"\n");if choices==""{choices="(none)"}
  inspector=append(inspector,fmt.Sprintf("Status: %s | %.2f ms\nGroup: %s\n\nInput:\n%s\n\nExpected:\n%s\n\nCandidates:\n%s\n\nCheck: expected %d, got %d",mark,r.MS,r.Group,r.Source,expected,choices,r.Want,r.Got))
 }
 if len(details)==0{details=append(details,[]string{"-","-","No scenarios in filter"});inspector=append(inspector,"No scenarios in current filter");styles=append(styles,[]node{{},{},{}})}
 add("*",node{"type":"panel","title":" SCENARIOS / LATENCY ","border":"rounded","child":node{"type":"table","headers":[]string{"Status","ms","Command"},"widths":[]node{{"fixed":6},{"fixed":7},{"fill":1}},"rows":details,"details":inspector,"cell_styles":styles,"header_style":node{"fg":"#A6ADC8","bold":true},"selection_style":node{"bg":"#313244"}}})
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
