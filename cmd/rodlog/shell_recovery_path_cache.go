package main

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "sync"
 "time"
)

const pathCacheTTL = 15*time.Second
const pathCacheLimit = 1024*1024
type pathCacheRecord struct {
 Key string `json:"key"`
 Created time.Time `json:"created"`
 Names []string `json:"names"`
}
var pathCacheMemory struct {
 sync.Mutex
 record pathCacheRecord
}

// Directory metadata detects additions and removals; TTL bounds chmod and
// symlink-target staleness. Selected executables still require LookPath.
func pathFingerprint(path string) string {
 h:=sha256.New()
 fmt.Fprintln(h,path)
 for _,dir:=range filepath.SplitList(path) {
  if dir=="" {dir="."}
  abs,err:=filepath.Abs(dir)
  if err!=nil {return ""}
  fmt.Fprintln(h,abs)
  info,err:=os.Stat(abs)
  if err!=nil {fmt.Fprintln(h,"missing");continue}
  fmt.Fprintln(h,info.ModTime().UnixNano(),info.Size(),info.Mode())
 }
 return hex.EncodeToString(h.Sum(nil))
}
func validPathRecord(r pathCacheRecord,key string,now time.Time) bool {
 age:=now.Sub(r.Created)
 if key=="" || r.Key!=key || age<0 || age>=pathCacheTTL || len(r.Names)==0 || len(r.Names)>16384 {return false}
 for _,name:=range r.Names {if !recoveryWord.MatchString(name){return false}}
 return true
}
func pathExecutableNames(path string) []string {
 started:=time.Now()
 defer func(){recoveryMetrics.pathNS.Add(uint64(time.Since(started)))}()
 if os.Getenv("RODLOG_PATH_CACHE")=="0" {recoveryMetrics.pathMiss.Add(1);return scanPathExecutableNames(path)}
 key:=pathFingerprint(path)
 if key=="" {return scanPathExecutableNames(path)}
 pathCacheMemory.Lock()
 defer pathCacheMemory.Unlock()
 now:=time.Now()
 if validPathRecord(pathCacheMemory.record,key,now) {recoveryMetrics.pathMemory.Add(1);return append([]string(nil),pathCacheMemory.record.Names...)}
 root,err:=os.UserCacheDir()
 filename:=""
 if err==nil {
  dir:=filepath.Join(root,"rodlog","path")
  if os.MkdirAll(dir,0700)==nil {
   if info,e:=os.Lstat(dir);e==nil && info.IsDir() && info.Mode().Perm()&0077==0 {filename=filepath.Join(dir,"inventory.json")}
  }
 }
 if filename!="" {
  if info,e:=os.Lstat(filename);e==nil && info.Mode().IsRegular() && info.Mode().Perm()&0077==0 && info.Size()<=pathCacheLimit {
   if f,e:=os.Open(filename);e==nil {
    var record pathCacheRecord
    e=json.NewDecoder(io.LimitReader(f,pathCacheLimit)).Decode(&record)
    f.Close()
    if e==nil && validPathRecord(record,key,now) {recoveryMetrics.pathDisk.Add(1);pathCacheMemory.record=record;return append([]string(nil),record.Names...)}
   }
  }
 }
 recoveryMetrics.pathMiss.Add(1)
 names:=scanPathExecutableNames(path)
 if len(names)==0 || pathFingerprint(path)!=key {return names}
 record:=pathCacheRecord{key,time.Now(),append([]string(nil),names...)}
 pathCacheMemory.record=record
 if filename!="" {
  if data,e:=json.Marshal(record);e==nil && len(data)<=pathCacheLimit {
   if f,e:=os.CreateTemp(filepath.Dir(filename),".inventory-*");e==nil {
    tmp:=f.Name()
    defer os.Remove(tmp)
    _,writeErr:=f.Write(data)
    closeErr:=f.Close()
    if writeErr==nil && closeErr==nil {_=os.Rename(tmp,filename)}
   }
  }
 }
 return names
}
