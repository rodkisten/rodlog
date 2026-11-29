package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

const helpCacheLimit = 1024 * 1024

func helpCachePath(tool string) (string, error) {
	if !helpCommandName.MatchString(tool) {
		return "", fmt.Errorf("invalid tool name")
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "rodlog", "help", tool+".json"), nil
}

func cachedHelpChoices(tool string) []CommandChoice {
	path, err := helpCachePath(tool)
	if err != nil {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.Size() > helpCacheLimit || time.Since(info.ModTime()) > 7*24*time.Hour {
		return nil
	}
	var choices []CommandChoice
	if json.NewDecoder(io.LimitReader(f, helpCacheLimit)).Decode(&choices) != nil || len(choices) > 256 {
		return nil
	}
	for _, choice := range choices {
		if !helpCommandName.MatchString(choice.Name) || len(choice.Argv) != 2 || choice.Argv[0] != tool || choice.Argv[1] != choice.Name {
			return nil
		}
	}
	return choices
}

func runHelpCache(tool string, stdin io.Reader, stdout, stderr io.Writer) int {
	path, err := helpCachePath(tool)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	data, err := io.ReadAll(io.LimitReader(stdin, helpCacheLimit+1))
	if err != nil || len(data) > helpCacheLimit {
		fmt.Fprintln(stderr, "cannot read help input")
		return 1
	}
	choices := parseHelpChoices(tool, string(data))
	if len(choices) == 0 {
		fmt.Fprintln(stderr, "no documented commands found; cache unchanged")
		return 1
	}
	if err := saveHelpChoices(path, choices); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "Cached %d commands for %s\n", len(choices), tool)
	return 0
}

func saveHelpChoices(path string, choices []CommandChoice) error {
	data, err := json.Marshal(choices)
	if err != nil {
		return err
	}
	if len(data) > helpCacheLimit {
		return fmt.Errorf("catalog exceeds cache limit")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".help-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func runCachedChoices(tool string, stdout, stderr io.Writer) int {
	if !helpCommandName.MatchString(tool) {
		fmt.Fprintln(stderr, "invalid tool name")
		return 2
	}
	choices := cachedHelpChoices(tool)
	if len(choices) == 0 {
		choices = documentedChoices(tool)
	}
	if choices == nil {
		choices = []CommandChoice{}
	}
	if err := json.NewEncoder(stdout).Encode(choices); err != nil {
		return 1
	}
	return 0
}
