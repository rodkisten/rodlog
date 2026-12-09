package rodlog

import (
 "fmt"
 "strings"
)

type dockerDownloadBatch struct {
 operation string
 items []string
}

func (s *dockerBuildSteps) collectDownload(key, body string)(string,bool){
 if s.opts.Mode!=Transform || s.opts.Detail!=DetailCompact{return "",false}
 m:=progressPattern.FindStringSubmatch(body)
 if m==nil || (m[2]!="Downloading" && m[2]!="Downloaded") || classifyPlain(body)==Error || classifyPlain(body)==Warning{return "",false}
 if s.downloadBatches==nil{s.downloadBatches=make(map[string]*dockerDownloadBatch)}
 prefix:=""
 batch:=s.downloadBatches[key]
 if batch!=nil && batch.operation!=m[2]{prefix=s.flushDownloads(key);batch=nil}
 if batch==nil{batch=&dockerDownloadBatch{operation:m[2]};s.downloadBatches[key]=batch}
 batch.items=append(batch.items,m[3])
 if len(batch.items)>=20{return prefix+s.flushDownloads(key),true}
 return prefix,true
}

func (s *dockerBuildSteps) flushDownloads(key string)string{
 batch:=s.downloadBatches[key]
 if batch==nil{return ""}
 delete(s.downloadBatches,key)
 body:=batch.operation+" "+strings.Join(batch.items,", ")
 if len(batch.items)>1{body=fmt.Sprintf("%s: %d items · %s",batch.operation,len(batch.items),strings.Join(batch.items,", "))}
 s.children[key]++
 return s.labelSessionOutput(key,renderDockerNestedStep(s.numbers[key],s.children[key],"",Generic,Generic,body,s.opts))
}
