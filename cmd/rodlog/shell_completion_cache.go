package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/rodkisten/rodlog/completion"
)

func saveCompletionIndex(path string, index completion.Index) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".completion-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if err := json.NewEncoder(f).Encode(index); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func loadCompletionIndex(path string) (completion.Index, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	const limit = 32 * 1024 * 1024
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, fmt.Errorf("completion index exceeds 32 MiB")
	}
	var index completion.Index
	err = json.Unmarshal(data, &index)
	return index, err
}

func runCompletionSuggest(args []string, stdout, stderr io.Writer) int {
	if len(args) != 3 {
		fmt.Fprintln(stderr, "usage: rodlog shell completion-suggest INDEX COMMAND FLAG")
		return 2
	}
	candidates, err := loadCompletionCandidates(args[0], args[1])
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if suggestion := nearestCommand(args[2], candidates); suggestion != "" {
		fmt.Fprintln(stdout, suggestion)
	}
	return 0
}
