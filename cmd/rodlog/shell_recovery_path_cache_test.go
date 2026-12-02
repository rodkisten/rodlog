package main
import ("testing";"time";"os";"path/filepath";"slices")
func TestPathCacheRecord(t *testing.T) {
 now:=time.Now()
 r:=pathCacheRecord{"key",now,[]string{"git"}}
 if !validPathRecord(r,"key",now){t.Fatal("valid record rejected")}
 if validPathRecord(r,"other",now)||validPathRecord(r,"key",now.Add(pathCacheTTL)){t.Fatal("stale record accepted")}
 r.Names=[]string{"bad name"}
 if validPathRecord(r,"key",now){t.Fatal("invalid name accepted")}
}
func TestPathCacheDiscovery(t *testing.T) {
 t.Setenv("XDG_CACHE_HOME",t.TempDir())
 t.Setenv("RODLOG_PATH_CACHE","1")
 dir:=t.TempDir()
 if err:=os.WriteFile(filepath.Join(dir,"first"),[]byte(""),0700);err!=nil{t.Fatal(err)}
 if !slices.Contains(pathExecutableNames(dir),"first"){t.Fatal("missing first")}
 if err:=os.WriteFile(filepath.Join(dir,"second"),[]byte(""),0700);err!=nil{t.Fatal(err)}
 stamp:=time.Now().Add(time.Second)
 if err:=os.Chtimes(dir,stamp,stamp);err!=nil{t.Fatal(err)}
 if !slices.Contains(pathExecutableNames(dir),"second"){t.Fatal("directory change not detected")}
}
