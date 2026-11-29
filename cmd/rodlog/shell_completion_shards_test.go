package main

import (
	"path/filepath"
	"testing"

	"github.com/rodkisten/rodlog/completion"
)

func TestCompletionShardLookup(t *testing.T) {
	dir := t.TempDir()
	if err := saveCompletionShards(dir, completion.Index{"git": {"--verbose"}, "../other": {"--help"}}); err != nil {
		t.Fatal(err)
	}
	got, err := loadCompletionCandidates(dir, "git")
	if err != nil || len(got) != 1 || got[0] != "--verbose" {
		t.Fatalf("got=%v err=%v", got, err)
	}
	if filepath.Dir(shardPath(dir, "../other")) != dir {
		t.Fatal("unsafe shard path")
	}
}
