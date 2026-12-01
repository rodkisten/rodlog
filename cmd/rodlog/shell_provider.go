package main

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"time"
)

// inventoryProvider defines a read-only native discovery operation.
type inventoryProvider interface {
	command() (string, []string)
}

type gitInventoryProvider struct{}
func (gitInventoryProvider) command() (string, []string) {
	return "git", []string{"--list-cmds=main,others,alias"}
}

const inventoryLimit = 256 * 1024
const inventoryTimeout = 350 * time.Millisecond

type boundedInventory struct { bytes.Buffer }
func (b *boundedInventory) Write(p []byte) (int,error) {
	if len(p) > inventoryLimit-b.Len() { return 0, errors.New("inventory exceeds limit") }
	return b.Buffer.Write(p)
}

func discoverInventory(provider inventoryProvider) ([]byte,error) {
	key := inventoryCacheKey(provider)
	if data := readInventoryCache(key); len(data)>0 { return data,nil }
	ctx,cancel := context.WithTimeout(context.Background(),inventoryTimeout)
	defer cancel()
	name,args := provider.command()
	cmd := exec.CommandContext(ctx,name,args...)
	cmd.WaitDelay = inventoryTimeout
	var output boundedInventory
	cmd.Stdout = &output
	if err := cmd.Run(); err != nil { return nil,err }
	writeInventoryCache(key,output.Bytes())
	return output.Bytes(),nil
}
