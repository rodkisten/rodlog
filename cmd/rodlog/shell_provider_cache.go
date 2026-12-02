package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const inventoryCacheVersion = 1
const inventoryCacheTTL = 30 * time.Second

// Git aliases depend on local configuration, so isolate by working directory.
// A short TTL bounds staleness after changes to config or installed extensions.
func inventoryCacheKey(provider inventoryProvider) string {
	name,args := provider.command()
	path,err := exec.LookPath(name)
	if err!=nil { return "" }
	info,err := os.Stat(path)
	if err!=nil { return "" }
	cwd,err := os.Getwd()
	if err!=nil { return "" }
	fields := []string{name,path,info.ModTime().String(),cwd}
	fields = append(fields,args...)
	for _, key := range []string{"PATH","HOME","XDG_CONFIG_HOME","GIT_DIR","GIT_WORK_TREE","GIT_CONFIG","GIT_CONFIG_GLOBAL","GIT_CONFIG_SYSTEM","GIT_CONFIG_COUNT","GIT_CONFIG_PARAMETERS","GIT_EXEC_PATH","LANG","LC_ALL"} {
		fields=append(fields,key,os.Getenv(key))
	}
	// Inline Git config may contain arbitrary aliases; bypass cache in this case.
	if os.Getenv("GIT_CONFIG_COUNT")!="" || os.Getenv("GIT_CONFIG_PARAMETERS")!="" { return "" }
	data,_ := json.Marshal(fields)
	hash:=sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

func inventoryCachePath(key string) string {
	if key=="" || os.Getenv("RODLOG_INVENTORY_CACHE")=="off" { return "" }
	dir,err:=os.UserCacheDir()
	if err!=nil { return "" }
	return filepath.Join(dir,"rodlog","inventory-v1",key+".json")
}

type inventoryCacheEntry struct {
	Version int
	Created time.Time
	Data []byte
}

func readInventoryCache(key string) []byte {
	path:=inventoryCachePath(key)
	if path=="" { return nil }
	info,err:=os.Stat(path)
	if err!=nil || info.Size()>2*inventoryLimit { return nil }
	raw,err:=os.ReadFile(path)
	if err!=nil { return nil }
	var entry inventoryCacheEntry
	if json.Unmarshal(raw,&entry)!=nil || entry.Version!=inventoryCacheVersion || len(entry.Data)>inventoryLimit { return nil }
	age:=time.Since(entry.Created)
	if age<0 || age>inventoryCacheTTL { return nil }
	rememberInventory(key,entry.Data,entry.Created)
 return entry.Data
}

func writeInventoryCache(key string,data []byte) {
	path:=inventoryCachePath(key)
	if path=="" || len(data)==0 || len(data)>inventoryLimit { return }
	dir:=filepath.Dir(path)
	if os.MkdirAll(dir,0700)!=nil { return }
	raw,err:=json.Marshal(inventoryCacheEntry{inventoryCacheVersion,time.Now(),data})
	if err!=nil { return }
	f,err:=os.CreateTemp(dir,".inventory-*")
	if err!=nil { return }
	defer os.Remove(f.Name())
	_,err=f.Write(raw)
	closeErr:=f.Close()
	if err==nil && closeErr==nil { _=os.Rename(f.Name(),path) }
	pruneInventoryCache(dir,time.Now())
}

// Limit work per write and remove only old regular files owned by this cache format.
func pruneInventoryCache(dir string, now time.Time) {
 f,err:=os.Open(dir)
 if err!=nil { return }
 defer f.Close()
 entries,_:=f.ReadDir(128)
 for _, entry:=range entries {
  name:=entry.Name()
  if len(name)!=69 || filepath.Ext(name)!=".json" { continue }
  if _,err:=hex.DecodeString(name[:64]);err!=nil { continue }
  info,err:=entry.Info()
  if err!=nil || !info.Mode().IsRegular() || now.Sub(info.ModTime())<24*time.Hour { continue }
  _=os.Remove(filepath.Join(dir,name))
 }
}
