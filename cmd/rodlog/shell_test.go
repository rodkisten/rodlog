package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/rodkisten/rodlog/diagnostics"
)

func TestShellAnalyze(t *testing.T) {
	var out, errOut bytes.Buffer
	code := runShell([]string{"analyze", "bash", "127"}, strings.NewReader("deploy.sh: line 8: foo: command not found"), &out, &errOut)
	var d diagnostics.Diagnostic
	if code != 0 || json.Unmarshal(out.Bytes(), &d) != nil || d.Line != 8 || d.Code != "SH_COMMAND_NOT_FOUND" {
		t.Fatalf("code=%d output=%s stderr=%s", code, out.String(), errOut.String())
	}
}

func TestShellInit(t *testing.T) {
	for _, shell := range []string{"bash", "zsh"} {
		t.Run(shell, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if runShell([]string{"init", shell}, strings.NewReader(""), &out, &errOut) != 0 || !strings.Contains(out.String(), "rodlog_shell_disable") {
				t.Fatalf("invalid hook: %s %s", out.String(), errOut.String())
			}
		})
	}
}

func TestZshHookAvoidsReadonlyStatus(t *testing.T) {
	if strings.Contains(zshHook, "local status=") {
		t.Fatal("Zsh status is a readonly special parameter")
	}
}

func TestShellRejectInvalidStatus(t *testing.T) {
	var out, errOut bytes.Buffer
	if runShell([]string{"analyze", "bash", "999"}, strings.NewReader(""), &out, &errOut) != 2 {
		t.Fatal("expected usage error")
	}
}
