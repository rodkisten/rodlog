package main

import (
	"strings"
	"testing"
)

func TestCompactShellOutput(t *testing.T) {
	got := compactShellOutput("one\ntwo\nthree\nfour\nfive\nsix\nseven\neight")
	for _, want := range []string{"one", "eight", "3 lines omitted", "RODLOG_SHELL_FULL_OUTPUT=1"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
}
