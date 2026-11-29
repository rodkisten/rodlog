package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"

	"github.com/rodkisten/rodlog/completion"
)

// shardPath uses a fixed safe filename even for unusual command names.
func shardPath(dir, command string) string {
	sum := sha256.Sum256([]byte(command))
	return filepath.Join(dir, hex.EncodeToString(sum[:])+".json")
}

// saveCompletionShards is an optional direct-lookup cache. Each shard is atomic;
// the directory is not a transactional snapshot and should be rebuilt in a fresh path.
func saveCompletionShards(dir string, index completion.Index) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	for command, flags := range index {
		if err := saveCompletionIndex(shardPath(dir, command), completion.Index{command: flags}); err != nil {
			return err
		}
	}
	return nil
}

func loadCompletionCandidates(path, command string) ([]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		path = shardPath(path, command)
	}
	index, err := loadCompletionIndex(path)
	if err != nil {
		return nil, err
	}
	return index[command], nil
}
