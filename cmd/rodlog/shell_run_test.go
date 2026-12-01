package main

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

func TestShellRunPreservesStreamsAndStatus(t *testing.T) {
	t.Setenv("RODLOG_SHELL_FULL_OUTPUT", "0")
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh unavailable")
	}
	var out, errOut bytes.Buffer
	code := runShellCommand("sh", []string{"-c", "printf hello; printf 'permission denied\\n' >&2; exit 7"}, strings.NewReader(""), &out, &errOut)
	if code != 7 || out.String() != "hello" || !strings.Contains(errOut.String(), "permission denied") || !strings.Contains(errOut.String(), "OUTPUT · stderr") || !strings.Contains(errOut.String(), "SH_PERMISSION_DENIED") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
	}
}

func TestShellRunSuccess(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh unavailable")
	}
	var out, errOut bytes.Buffer
	if code := runShellCommand("sh", []string{"-c", "exit 0"}, strings.NewReader(""), &out, &errOut); code != 0 || errOut.Len() != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
}

func TestStderrTailBounded(t *testing.T) {
	var tail stderrTail
	tail.Write(bytes.Repeat([]byte("a"), 100000))
	tail.Write([]byte("end"))
	if tail.dropped != 34467 || len(tail.data) != 65536 || !bytes.HasSuffix(tail.data, []byte("end")) {
		t.Fatal("incorrect bounded tail")
	}
}
