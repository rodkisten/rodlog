package rodlog

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"time"
)

func TestActivityRawBypass(t *testing.T) {
	s := TerminalStream{NoColor: true}
	var out bytes.Buffer
	if err := s.CopyWithActivity(&out, strings.NewReader("hello\r\n")); err != nil {
		t.Fatal(err)
	}
	if out.String() != "hello\r\n" {
		t.Fatalf("raw output changed: %q", out.String())
	}
}

func TestActivityLifecycle(t *testing.T) {
	s := TerminalStream{Marker: "test", Width: func() int { return 58 }}
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()
	var out bytes.Buffer
	done := make(chan error, 1)
	go func() { done <- s.CopyWithActivity(&out, reader) }()
	if _, err := io.WriteString(writer, "\x1b]777;rodlog;test;begin\x07"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(650 * time.Millisecond)
	if _, err := io.WriteString(writer, "result\r\n\x1b]777;rodlog;test;end\x07"); err != nil {
		t.Fatal(err)
	}
	writer.Close()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("activity loop did not exit")
	}
	got := out.String()
	if !strings.Contains(got, "Executando") {
		t.Fatal("no activity frame")
	}
	if !strings.Contains(got, "\r\x1b[2Kresult\r\n") || strings.Contains(got, "\x1b[1A") {
		t.Fatalf("activity was not cleared before output: %q", got)
	}
	if strings.Contains(got[strings.Index(got, "result"):], "Executando") {
		t.Fatal("activity remained after command ended")
	}
}
