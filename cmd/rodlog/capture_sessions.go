package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type captureSession struct {
	ID          string    `json:"id"`
	State       string    `json:"state"`
	Bytes       int64     `json:"bytes"`
	Modified    time.Time `json:"modified"`
	CommandExit *int      `json:"command_exit"`
	CaptureExit *int      `json:"capture_exit"`
	StartedAt   *int      `json:"started_at"`
	FinishedAt  *int      `json:"finished_at"`
}

func captureRoot() (string, error) {
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(base, "rodlog", "captures"), nil
}

func captureNumber(path string) *int {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 64 {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	value, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return nil
	}
	return &value
}

func captureInventory(root string) ([]captureSession, error) {
	sessions := []captureSession{}
	entries, err := os.ReadDir(root)
	if os.IsNotExist(err) {
		return sessions, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "session.") {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		info, err := os.Lstat(filepath.Join(dir, "output.log"))
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		state := "unfinished"
		if marker, err := os.Lstat(filepath.Join(dir, "capture.exit")); err == nil && marker.Mode().IsRegular() {
			state = "closed"
		}
		sessions = append(sessions, captureSession{
			ID: entry.Name(), State: state, Bytes: info.Size(), Modified: info.ModTime(),
			CommandExit: captureNumber(filepath.Join(dir, "command.exit")),
			CaptureExit: captureNumber(filepath.Join(dir, "capture.exit")),
			StartedAt: captureNumber(filepath.Join(dir, "started.at")),
			FinishedAt: captureNumber(filepath.Join(dir, "finished.at")),
		})
	}
	sort.Slice(sessions, func(i, j int) bool {
		if sessions[i].Modified.Equal(sessions[j].Modified) {
			return sessions[i].ID < sessions[j].ID
		}
		return sessions[i].Modified.After(sessions[j].Modified)
	})
	return sessions, nil
}

func runCaptureCLI(command string, args []string, stdout, stderr io.Writer) int {
	root, err := captureRoot()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	sessions, err := captureInventory(root)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if command == "sessions" {
		if len(args) == 1 && args[0] == "--json" {
			err = json.NewEncoder(stdout).Encode(sessions)
		} else if len(args) == 0 {
			for _, session := range sessions {
				if _, err = fmt.Fprintf(stdout, "%s\t%s\t%d\n", session.ID, session.State, session.Bytes); err != nil {
					break
				}
			}
		} else {
			fmt.Fprintln(stderr, "Usage: rodlog sessions [--json]")
			return 2
		}
	} else {
		if len(args) > 1 {
			fmt.Fprintln(stderr, "Usage: rodlog recover [--latest|SESSION_ID]")
			return 2
		}
		id := "--latest"
		if len(args) == 1 {
			id = args[0]
		}
		for _, session := range sessions {
			if id != "--latest" && id != session.ID {
				continue
			}
			file, openErr := os.Open(filepath.Join(root, session.ID, "output.log"))
			if openErr != nil {
				fmt.Fprintln(stderr, openErr)
				return 1
			}
			defer file.Close()
			_, err = io.Copy(stdout, file)
			if err == nil {
				return 0
			}
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintln(stderr, "No matching capture")
		return 1
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
