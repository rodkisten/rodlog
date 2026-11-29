// Package completion indexes declarative Zsh completion hints without executing shell code.
package completion

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
)

type Config struct {
	Workers      int
	MaxFiles     int
	MaxFileBytes int64
}

func DefaultConfig() Config {
	return Config{Workers: min(runtime.GOMAXPROCS(0), 4), MaxFiles: 4096, MaxFileBytes: 1024 * 1024}
}

type Entry struct {
	Commands []string `json:"commands"`
	Flags    []string `json:"flags"`
	Subcommands []string `json:"subcommands,omitempty"`
	Descriptions map[string]string `json:"descriptions,omitempty"`
}

type Index map[string][]string

// scanFlags scans ASCII option tokens without allocating match slices.
func scanFlags(line []byte, flags map[string]bool) {
	for i := 0; i+2 < len(line); i++ {
		if line[i] != '-' || line[i+1] != '-' || !asciiLetter(line[i+2]) {
			continue
		}
		j := i + 3
		for j < len(line) && (asciiLetter(line[j]) || line[j] >= '0' && line[j] <= '9' || line[j] == '-') {
			j++
		}
		if !flags[string(line[i:j])] {
			flags[string(line[i:j])] = true
		}
		i = j - 1
	}
}

func asciiLetter(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// Parse extracts conservative hints, not the full semantics of executable Zsh code.
func Parse(r io.Reader) (Entry, error) {
	var e Entry
	flags := map[string]bool{}
	subcommands := map[string]string{}
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 4096), 256*1024)
	for s.Scan() {
		line := bytes.TrimSpace(s.Bytes())
		if bytes.HasPrefix(line, []byte("#compdef ")) {
			for _, name := range strings.Fields(string(line[len("#compdef "):])) {
				if strings.HasPrefix(name, "-") || strings.ContainsAny(name, "=$") {
					break
				}
				e.Commands = append(e.Commands, name)
			}
		}
		if bytes.HasPrefix(line, []byte("#")) {
			continue
		}
		scanFlags(s.Bytes(), flags)
		scanSubcommands(line, subcommands)
	}
	for flag := range flags {
		e.Flags = append(e.Flags, flag)
	}
	sort.Strings(e.Flags)
	for name := range subcommands {
		e.Subcommands = append(e.Subcommands, name)
	}
	sort.Strings(e.Subcommands)
	e.Descriptions = subcommands
	return e, s.Err()
}

// Build scans bounded regular files in fpath order, with a fixed worker pool.
// Earlier definitions win, matching Zsh's search precedence.
func Build(ctx context.Context, paths []string, cfg Config) (Index, error) {
	cfg.Workers = max(1, min(cfg.Workers, 32))
	cfg.MaxFiles = max(1, min(cfg.MaxFiles, 32768))
	cfg.MaxFileBytes = max(1, min(cfg.MaxFileBytes, 1024*1024))
	var files []string
	seen := map[string]bool{}
	for _, dir := range paths {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if dir == "" || len(files) >= cfg.MaxFiles {
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			if len(files) >= cfg.MaxFiles {
				break
			}
			if !strings.HasPrefix(name, "_") || seen[name] {
				continue
			}
			path := filepath.Join(dir, name)
			info, err := os.Stat(path)
			if err != nil || !info.Mode().IsRegular() || info.Size() > cfg.MaxFileBytes {
				continue
			}
			seen[name] = true
			files = append(files, path)
		}
	}
	results := make([]Entry, len(files))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range cfg.Workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if ctx.Err() != nil {
					continue
				}
				f, err := os.Open(files[i])
				if err != nil {
					continue
				}
				entry, err := Parse(io.LimitReader(f, cfg.MaxFileBytes))
				f.Close()
				if err == nil {
					if len(entry.Commands) == 0 {
						entry.Commands = []string{strings.TrimPrefix(filepath.Base(files[i]), "_")}
					}
					results[i] = entry
				}
			}
		}()
	}
	for i := range files {
		select {
		case jobs <- i:
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return nil, ctx.Err()
		}
	}
	close(jobs)
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	index := Index{}
	for _, entry := range results {
		for _, command := range entry.Commands {
			if _, exists := index[command]; !exists {
				flags := entry.Flags
				if flags == nil {
					flags = []string{}
				}
				index[command] = flags
				if len(entry.Subcommands) > 0 {
					index[command+"::subcommands"] = entry.Subcommands
					for name, description := range entry.Descriptions {
						index[command+"::description::"+name] = []string{description}
					}
				}
			}
		}
	}
	return index, nil
}
