package main
import ("fmt";"io";"strings";"os";"unicode/utf8")
func renderKitchenDashboard(w io.Writer,total,failed int,ms,p50,p95,p99 float64,m map[string]uint64) {
 color:=false
 if file,ok:=w.(*os.File);ok {if info,e:=file.Stat();e==nil {color=info.Mode()&os.ModeCharDevice!=0}}
 if os.Getenv("NO_COLOR")!=""||os.Getenv("TERM")=="dumb"{color=false}
 paint:=func(s,c string)string{if !color{return s};return "\x1b["+c+"m"+s+"\x1b[0m"}
 const width=46
 line:=func(s string){n:=width-utf8.RuneCountInString(s);if n<0{n=0};fmt.Fprintf(w,"│ %s%s │\n",s,strings.Repeat(" ",n))}
 rule:=func(a,b,c string){fmt.Fprintln(w,a+strings.Repeat(b,width+2)+c)}
 rule("╭","─","╮")
 line("RODLOG / WARP DRIVE")
 rule("├","─","┤")
 line(fmt.Sprintf("Tests     %d/%d passed   %d failed",total-failed,total,failed))
 line(fmt.Sprintf("Mean      %.2f ms",ms/float64(total)))
 line(fmt.Sprintf("Total     %.2f ms",ms))
 line(fmt.Sprintf("p50 %.2f   p95 %.2f   p99 %.2f ms",p50,p95,p99))
 for _,name:=range []string{"path","provider"} {
 rule("├","─","┤")
 line(strings.ToUpper(name)+" CACHE")
 l1,l2,miss:=m[name+"_memory_hits"],m[name+"_disk_hits"],m[name+"_misses"]
 n:=l1+l2+miss
 hit:=0.0;if n>0{hit=100*float64(l1+l2)/float64(n)}
 filled:=int(hit/5)
 line(fmt.Sprintf("%s%s %5.1f%%",strings.Repeat("█",filled),strings.Repeat("░",20-filled),hit))
 line(fmt.Sprintf("L1 %d   L2 %d   Miss %d",l1,l2,miss))
 line(fmt.Sprintf("Discovery %.2f ms",float64(m[name+"_ns"])/1e6))
 }
 rule("╰","─","╯")
 if failed==0{fmt.Fprintln(w,paint("✓ All scenarios passed","32"))}else{fmt.Fprintln(w,paint("✗ Regression detected","31"))}
}
