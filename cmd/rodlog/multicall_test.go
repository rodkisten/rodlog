package main

import (
	"reflect"
	"testing"
)

func TestMulticallDispatch(t *testing.T) {
	cases := []struct {
		name       string
		executable string
		args       []string
		expected   []string
		matched    bool
	}{
		{
			name:       "clipboard write",
			executable: "/home/rod/.local/bin/cw",
			args:       []string{"--raw", "file.txt"},
			expected: []string{
				"clipboard", "write",
				"--raw", "file.txt",
			},
			matched: true,
		},
		{
			name:       "command boundary",
			executable: "cw",
			args:       []string{"--", "git", "status"},
			expected: []string{
				"clipboard", "write",
				"--", "git", "status",
			},
			matched: true,
		},
		{
			name:       "stdin",
			executable: "cw",
			expected: []string{
				"clipboard", "write",
			},
			matched: true,
		},
		{
			name:       "native sanitizer",
			executable: "/usr/local/bin/rodlog-clean",
			expected: []string{
				"clipboard", "clean",
			},
			matched: true,
		},
		{
			name:       "normal rodlog",
			executable: "rodlog",
			args:       []string{"context"},
			expected:   []string{"context"},
			matched:    false,
		},
		{
			name:       "unknown executable",
			executable: "another-tool",
			args:       []string{"--help"},
			expected:   []string{"--help"},
			matched:    false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			args, matched := multicallCommand(
				tc.executable,
				tc.args,
			)

			if matched != tc.matched {
				t.Fatalf(
					"matched=%v expected=%v",
					matched,
					tc.matched,
				)
			}

			if !reflect.DeepEqual(
				args,
				tc.expected,
			) {
				t.Fatalf(
					"args=%q expected=%q",
					args,
					tc.expected,
				)
			}
		})
	}
}
