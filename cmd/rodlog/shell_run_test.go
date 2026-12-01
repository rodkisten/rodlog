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
	if tail.dropped != 34467 || len(tail.data) != 65536 || !bytes.HasSuffix(tail.orderedBytes(), []byte("end")) {
		t.Fatal("incorrect bounded tail")
	}
}

func TestShellRunPreservesLargeSuccessfulStderr(t *testing.T) {
	t.Setenv("RODLOG_SHELL_FULL_OUTPUT", "0")
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh unavailable")
	}
	payload := strings.Repeat("warning: sample output\n", 5000)
	var out, errOut bytes.Buffer
	code := runShellCommand("sh", []string{"-c", "cat >&2"}, strings.NewReader(payload), &out, &errOut)
	if code != 0 || out.Len() != 0 || errOut.String() != payload {
		t.Fatalf("code=%d stdout bytes=%d stderr bytes=%d want=%d", code, out.Len(), errOut.Len(), len(payload))
	}
}

func TestShellRunRecoversEarlyDiagnostic(t *testing.T) {
	t.Setenv("RODLOG_SHELL_FULL_OUTPUT", "0")
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh unavailable")
	}
	payload := "permission denied\n" + strings.Repeat("ordinary output\n", 5000)
	var out, errOut bytes.Buffer
	code := runShellCommand("sh", []string{"-c", "cat >&2; exit 7"}, strings.NewReader(payload), &out, &errOut)
	if code != 7 || !strings.Contains(errOut.String(), "SH_PERMISSION_DENIED") {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
}

func TestScanShellDiagnosticsSkipsOversizedLinesAndDuplicates(t *testing.T) {
	payload := strings.Repeat("x", 100000) + "\n" +
		"bash: line 1: missing_one: command not found\n" +
		"bash: line 1: missing_one: command not found\n" +
		"bash: line 2: missing_two: command not found"
	got := scanShellDiagnostics("bash", strings.NewReader(payload), 127)
	if len(got) != 2 || got[0].Line != 1 || got[1].Line != 2 {
		t.Fatalf("unexpected diagnostics: %+v", got)
	}
}

func TestShellRunReportsMissingCommandAndFile(t *testing.T) {
	t.Setenv("RODLOG_SHELL_FULL_OUTPUT", "0")
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh unavailable")
	}
	var out, errOut bytes.Buffer
	payload := "missing_tool: command not found\ncat: /missing: No such file or directory\n"
	code := runShellCommand("sh", []string{"-c", "cat >&2; exit 1"}, strings.NewReader(payload), &out, &errOut)
	if code != 1 || !strings.Contains(errOut.String(), "SH_COMMAND_NOT_FOUND") || !strings.Contains(errOut.String(), "SH_FILE_NOT_FOUND") {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
}

func TestStderrTailCompleteLines(t *testing.T) {
	const limit = 64 * 1024
	for _, tc := range []struct {
		name string
		prefix string
		want string
	}{
		{"boundary", "discard\n", strings.Repeat("x", limit-1)+"\n"},
		{"fragment", "discard", "complete\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var tail stderrTail
			if tc.name == "boundary" {
				_, _ = tail.Write([]byte(tc.prefix + tc.want))
			} else {
				_, _ = tail.Write([]byte(tc.prefix + strings.Repeat("x", limit-len(tc.want)-1)+"\n"+tc.want))
			}
			if got := string(tail.completeLines()); got != tc.want {
				t.Fatalf("complete lines mismatch: got %d bytes, want %d", len(got), len(tc.want))
			}
		})
	}
}

func TestStderrDiagnosticsChunkBoundaries(t *testing.T) {
	payload := []byte("permission denied\n" +
		strings.Repeat("x", maxStderrLineBytes+1) + " permission denied\n" +
		"permission denied\ncat: /missing: No such file or directory")
	for _, size := range []int{1, 7, 4096, len(payload)} {
		c := stderrDiagnostics{shell: "sh"}
		for offset := 0; offset < len(payload); offset += size {
			c.write(payload[offset:min(offset+size, len(payload))])
		}
		c.finishLine()
		got := c.set.withStatus(7)
		if len(got) != 2 || got[0].Code != "SH_PERMISSION_DENIED" ||
			got[1].Code != "SH_FILE_NOT_FOUND" || got[1].ExitCode != 7 {
			t.Fatalf("chunk size %d: unexpected diagnostics: %+v", size, got)
		}
	}
}

func BenchmarkStderrDiagnostics(b *testing.B) {
	payload := []byte(strings.Repeat("ordinary output\n", 1024) + "permission denied\n")
	b.SetBytes(int64(len(payload)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c := stderrDiagnostics{shell: "sh"}
		c.write(payload)
		c.finishLine()
	}
}

func TestStderrTailRingMatchesSuffix(t *testing.T) {
	payload := []byte(strings.Repeat("0123456789\n", 20000))
	for _, size := range []int{1, 17, 4096, stderrTailLimit, stderrTailLimit + 1} {
		var tail stderrTail
		for offset := 0; offset < len(payload); offset += size {
			end := min(offset+size, len(payload))
			n, err := tail.Write(payload[offset:end])
			if err != nil || n != end-offset {
				t.Fatalf("chunk %d: invalid writer result", size)
			}
		}
		cut := len(payload) - stderrTailLimit
		if !bytes.Equal(tail.orderedBytes(), payload[cut:]) ||
			tail.dropped != cut || tail.partial != (payload[cut-1] != '\n') {
			t.Fatalf("chunk %d: incorrect retained suffix", size)
		}
	}
}

func BenchmarkStderrTailWrite(b *testing.B) {
	payload := bytes.Repeat([]byte("x"), 1024)
	var tail stderrTail
	_, _ = tail.Write(make([]byte, stderrTailLimit))
	b.SetBytes(int64(len(payload)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = tail.Write(payload)
	}
}
