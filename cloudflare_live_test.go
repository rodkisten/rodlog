package rodlog

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

// channelLogWriter exposes live output without sharing mutable buffers.
type channelLogWriter struct {
	output chan string
}

func (w channelLogWriter) Write(p []byte) (int, error) {
	w.output <- string(p)
	return len(p), nil
}

func TestCloudflarePollingIdleFlush(t *testing.T) {
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	output := make(chan string, 128)
	done := make(chan error, 1)

	engine := New(Options{
		Mode:          Transform,
		Detail:        DetailCompact,
		Color:         true,
		ViewportWidth: 48,
	})

	go func() {
		done <- engine.Process(
			ctx, reader,
			channelLogWriter{output: output},
		)
	}()

	request := "[API] GET https://example.com/poll - Ok @ now\n"

	if _, err := io.WriteString(
		writer, strings.Repeat(request, 3),
	); err != nil {
		t.Fatal(err)
	}

	timeout := time.NewTimer(3*progressFlushInterval + time.Second)
	defer timeout.Stop()

	var visible strings.Builder

	for {
		select {
		case chunk := <-output:
			visible.WriteString(ansi.Strip(chunk))

			if strings.Contains(visible.String(), "3 requests") {
				writer.Close()

				select {
				case err := <-done:
					if err != nil {
						t.Fatal(err)
					}
				case <-timeout.C:
					t.Fatal("stream did not terminate")
				}

				return
			}

		case <-timeout.C:
			t.Fatalf("idle flush failed: %q", visible.String())

		case err := <-done:
			t.Fatalf("stream terminated prematurely: %v", err)
		}
	}
}

func TestCloudflareMultilineJSON(t *testing.T) {
	input := `{
  "outcome": "ok",
  "scriptName": "jardim",
  "wallTime": 42,
  "event": {
    "request": {
      "method": "GET",
      "url": "https://example.com/v2/notes"
    },
    "response": {
      "status": 200
    }
  }
}
`

	var out bytes.Buffer

	engine := New(Options{
		Mode:          Transform,
		Detail:        DetailCompact,
		Color:         true,
		ViewportWidth: 48,
	})

	if err := engine.Process(
		context.Background(),
		strings.NewReader(input),
		&out,
	); err != nil {
		t.Fatal(err)
	}

	got := ansi.Strip(out.String())

	for _, expected := range []string{
		"GET", "/v2/notes", "200", "42.0ms",
	} {
		if !strings.Contains(got, expected) {
			t.Fatalf("missing %q: %q", expected, got)
		}
	}

	if strings.Contains(got, `"outcome"`) {
		t.Fatal("multiline event fell back to generic JSON")
	}
}
