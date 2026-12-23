package clipboard

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestClipboardSanitization(t *testing.T) {
	raw := "before\n" +
		"\x1b]777;rodlog;test;begin\x07" +
		"\x1b[31mhello\x1b[0m\n" +
		"after\n"

	got, err := Read(
		strings.NewReader(raw),
		DefaultOptions(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if string(got) != "before\nhello\nafter\n" {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestClipboardRaw(t *testing.T) {
	raw := "\x1b[31mhello\x1b[0m\n"

	got, err := Read(
		strings.NewReader(raw),
		Options{MaxBytes: 1024},
	)

	if err != nil {
		t.Fatal(err)
	}

	if string(got) != raw {
		t.Fatalf("raw output changed: %q", got)
	}
}

func TestClipboardLimit(t *testing.T) {
	_, err := Read(
		strings.NewReader("12345"),
		Options{MaxBytes: 4},
	)

	if !errors.Is(err, ErrLimit) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOSC52Encoding(t *testing.T) {
	var output bytes.Buffer

	backend := OSC52{
		Output: &output,
	}

	data := []byte("hello\n\u00e7\u00e3")

	if err := backend.Write(data); err != nil {
		t.Fatal(err)
	}

	expected := "\x1b]52;c;" +
		base64.StdEncoding.EncodeToString(data) +
		"\x07"

	if output.String() != expected {
		t.Fatalf("invalid OSC52: %q", output.String())
	}
}

func TestOSC52Limit(t *testing.T) {
	var output bytes.Buffer

	backend := OSC52{
		Output:   &output,
		MaxBytes: 3,
	}

	err := backend.Write([]byte("1234"))

	if !errors.Is(err, ErrLimit) {
		t.Fatalf("unexpected error: %v", err)
	}

	if output.Len() != 0 {
		t.Fatal("partial clipboard frame emitted")
	}
}

func TestCommandRunner(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	result, err := Run(
		context.Background(),
		[]string{
			"sh",
			"-c",
			"printf stdout; printf stderr >&2; exit 7",
		},
		RunOptions{
			Stdout:        &stdout,
			Stderr:        &stderr,
			IncludeStderr: true,
			IncludeStatus: true,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.ExitCode != 7 {
		t.Fatalf("exit code: %d", result.ExitCode)
	}

	if stdout.String() != "stdout" {
		t.Fatal("stdout not forwarded")
	}

	if stderr.String() != "stderr" {
		t.Fatal("stderr not forwarded")
	}

	for _, expected := range []string{
		"stdout",
		"stderr",
		"EXIT STATUS: 7",
	} {
		if !bytes.Contains(
			result.Output,
			[]byte(expected),
		) {
			t.Fatalf("missing %q", expected)
		}
	}
}

func TestCommandRunnerOverflow(t *testing.T) {
	var stdout bytes.Buffer

	result, err := Run(
		context.Background(),
		[]string{"printf", "123456789"},
		RunOptions{
			Stdout:   &stdout,
			Stderr:   io.Discard,
			MaxBytes: 4,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if !result.Overflow {
		t.Fatal("overflow not detected")
	}

	if string(result.Output) != "1234" {
		t.Fatal("capture limit not respected")
	}

	if stdout.String() != "123456789" {
		t.Fatal("live output was truncated")
	}

	if result.ExitCode != 0 {
		t.Fatal("command status changed")
	}
}

func TestCommandRunnerSeparateStderr(t *testing.T) {
	result, err := Run(
		context.Background(),
		[]string{
			"sh",
			"-c",
			"printf out; printf err >&2",
		},
		RunOptions{
			Stdout: io.Discard,
			Stderr: io.Discard,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if string(result.Output) != "out" {
		t.Fatalf("unexpected capture: %q", result.Output)
	}
}
