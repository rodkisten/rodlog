package streamclean

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestSanitizerFragmentation(t *testing.T) {
	frame := "\x1b]777;rodlog;test;cwd;YWJj\x07"

	input := "before\n" +
		frame +
		"middle\n" +
		frame +
		"after\n"

	expected := "before\nmiddle\nafter\n"

	for size := 1; size <= len(input); size++ {
		var output bytes.Buffer
		writer := New(&output)

		for offset := 0; offset < len(input); {
			end := min(offset+size, len(input))

			n, err := writer.Write(
				[]byte(input[offset:end]),
			)

			if err != nil || n != end-offset {
				t.Fatalf("size=%d n=%d err=%v", size, n, err)
			}

			offset = end
		}

		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}

		if output.String() != expected {
			t.Fatalf(
				"size=%d got=%q",
				size,
				output.String(),
			)
		}
	}
}

func TestSanitizerPreservesContent(t *testing.T) {
	cases := []string{
		"",
		"plain text\n",
		"line one\r\nline two\r\n",
		"{\"hello\":\"world\"}\n",
		"\x1b[31mcolored\x1b[0m",
		"\x1b]8;;https://example.com\x07link",
		"\x1b]8;;\x07",
		"\x1b]52;c;YWJj\x07",
		"\x1b]777;other;metadata\x07",
		"\u00e7\u00e3\u00e9\U0001f33b",
		"\x00\x01\x02",
		"\x1b",
		"\x1b]777;rod",
		"\x1b]777;rodlog;incomplete",
	}

	for _, input := range cases {
		var output bytes.Buffer

		err := Copy(
			&output,
			strings.NewReader(input),
		)

		if err != nil {
			t.Fatal(err)
		}

		if output.String() != input {
			t.Fatalf(
				"input=%q output=%q",
				input,
				output.String(),
			)
		}
	}
}

func TestSanitizerStringTerminator(t *testing.T) {
	input := "A\x1b]777;rodlog;session;end\x1b\\B"

	var output bytes.Buffer

	if err := Copy(
		&output,
		strings.NewReader(input),
	); err != nil {
		t.Fatal(err)
	}

	if output.String() != "AB" {
		t.Fatalf("got=%q", output.String())
	}
}

func TestSanitizerOversizedFrame(t *testing.T) {
	input := string(prefix) +
		strings.Repeat("x", maxFrameSize+100) +
		"\x07"

	var output bytes.Buffer

	if err := Copy(
		&output,
		strings.NewReader(input),
	); err != nil {
		t.Fatal(err)
	}

	if output.String() != input {
		t.Fatal("oversized frame lost")
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func TestSanitizerWriterFailure(t *testing.T) {
	writer := New(failingWriter{})

	_, err := writer.Write([]byte("hello"))

	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSanitizerClose(t *testing.T) {
	var output bytes.Buffer

	writer := New(&output)

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	if _, err := writer.Write(
		[]byte("late"),
	); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func BenchmarkSanitizerPlainText(b *testing.B) {
	data := bytes.Repeat(
		[]byte("PASS: build completed\n"),
		4096,
	)

	b.SetBytes(int64(len(data)))
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		writer := New(io.Discard)

		if _, err := writer.Write(data); err != nil {
			b.Fatal(err)
		}

		if err := writer.Close(); err != nil {
			b.Fatal(err)
		}
	}
}
