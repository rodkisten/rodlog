package main

import (
	"bytes"
	"testing"
)

func TestBoundedInventory(t *testing.T) {
	var b boundedInventory
	if _,err:=b.Write(bytes.Repeat([]byte("a"),inventoryLimit));err!=nil {t.Fatal(err)}
	if _,err:=b.Write([]byte("b"));err==nil {t.Fatal("expected size limit")}
	if b.Len()!=inventoryLimit {t.Fatal("buffer exceeded limit")}
}
