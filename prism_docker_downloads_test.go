package rodlog

import ("strings";"testing")

func TestDockerDownloadIsolation(t *testing.T){
 s:=newDockerBuildSteps()
 s.opts=Options{Mode:Transform,Detail:DetailCompact}
 s.numbers["21"]=1;s.numbers["22"]=2
 s.collectDownload("21","Downloading vite (4MiB)")
 s.collectDownload("22","Downloading uvloop (2MiB)")
 s.collectDownload("21","Downloading react (1MiB)")
 got:=s.flushDownloads("21")
 if !strings.Contains(got,"vite")||!strings.Contains(got,"react")||strings.Contains(got,"uvloop"){t.Fatal(got)}
 if got:=s.flushDownloads("22");!strings.Contains(got,"uvloop"){t.Fatal(got)}
}
