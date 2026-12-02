package main
import ("testing";"time")
func TestProviderMemory(t *testing.T) {
 t.Setenv("XDG_CACHE_HOME",t.TempDir())
 t.Setenv("RODLOG_INVENTORY_CACHE","on")
 rememberInventory("test",[]byte("git"),time.Now())
 got:=readMemoryInventory("test")
 if string(got)!="git"{t.Fatal("missing entry")}
 got[0]='x'
 if string(readMemoryInventory("test"))!="git"{t.Fatal("mutable cache")}
 rememberInventory("old",[]byte("git"),time.Now().Add(-inventoryCacheTTL))
 if readMemoryInventory("old")!=nil{t.Fatal("expired entry")}
 t.Setenv("RODLOG_INVENTORY_CACHE","off")
 if readMemoryInventory("test")!=nil{t.Fatal("disabled cache")}
}
