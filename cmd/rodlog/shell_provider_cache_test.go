package main

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestInventoryCacheLifecycle(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME",t.TempDir())
	t.Setenv("RODLOG_INVENTORY_CACHE","")
	key:="fixture"
	writeInventoryCache(key,[]byte("checkout"))
	if got:=string(readInventoryCache(key));got!="checkout" { t.Fatalf("cache miss: %q",got) }
	raw,_:=json.Marshal(inventoryCacheEntry{inventoryCacheVersion,time.Now().Add(-time.Minute),[]byte("stale")})
	if err:=os.WriteFile(inventoryCachePath(key),raw,0600);err!=nil {t.Fatal(err)}
	if readInventoryCache(key)!=nil {t.Fatal("expired cache accepted")}
	t.Setenv("RODLOG_INVENTORY_CACHE","off")
	if inventoryCachePath(key)!="" {t.Fatal("disabled cache")}
}
