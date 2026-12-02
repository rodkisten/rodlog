package main
import ("sync";"time")
var providerMemory struct {
 sync.Mutex
 entries map[string]inventoryCacheEntry
}
func readMemoryInventory(key string) []byte {
 path:=inventoryCachePath(key)
 if path=="" {return nil}
 providerMemory.Lock()
 defer providerMemory.Unlock()
 entry,ok:=providerMemory.entries[path]
 if !ok{return nil}
 age:=time.Since(entry.Created)
 if age<0||age>=inventoryCacheTTL {delete(providerMemory.entries,path);return nil}
 return append([]byte(nil),entry.Data...)
}
func rememberInventory(key string,data []byte,created time.Time) {
 path:=inventoryCachePath(key)
 if path==""||len(data)==0||len(data)>inventoryLimit{return}
 providerMemory.Lock()
 defer providerMemory.Unlock()
 if providerMemory.entries==nil||len(providerMemory.entries)>=64 {providerMemory.entries=make(map[string]inventoryCacheEntry)}
 providerMemory.entries[path]=inventoryCacheEntry{inventoryCacheVersion,created,append([]byte(nil),data...)}
}
