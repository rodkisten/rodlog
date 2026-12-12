package rodlog

import (
	"bytes"
	"strings"
	"testing"
)

func TestTerminalPillOncePerHighlightedCommand(t *testing.T) {
	s := TerminalStream{Marker: "42", Width: func() int { return 42 }}
	begin, end := "\x1b]777;rodlog;42;begin\x07", "\x1b]777;rodlog;42;end\x07"
	unknown := begin + "plain text\r\n" + end
	if got := string(s.TransformChunk([]byte(unknown))); got != "plain text\r\n" {
		t.Fatalf("unknown output is not unchanged: %q", got)
	}
	// Split the invisible marker across arbitrary read boundaries.
	if got := s.TransformChunk([]byte(begin[:8])); len(got) != 0 {
		t.Fatalf("marker leaked: %q", got)
	}
	got := string(s.TransformChunk([]byte(begin[8:] + "ERROR one\r\nWARNING two\r\n" + end)))
	pill := s.commandPill()
	if strings.Count(got, pill) != 1 || !strings.HasSuffix(got, pill) {
		t.Fatalf("expected a single centered pill: %q", got)
	}
	if strings.Contains(got, ";rodlog;") {
		t.Fatalf("marker leaked: %q", got)
	}
	if got := string(s.TransformChunk([]byte("ERROR outside command\r\n"))); strings.Contains(got, pill) {
		t.Fatalf("unexpected out-of-command pill: %q", got)
	}
	if got := string(s.TransformChunk([]byte(begin + "ERROR next\r\n" + end))); strings.Count(got, pill) != 1 {
		t.Fatalf("next command missing pill: %q", got)
	}
}

func TestTerminalPillRawAndUnknownOSC(t *testing.T) {
	s := TerminalStream{Marker: "42", NoColor: true}
	begin, end := "\x1b]777;rodlog;42;begin\x07", "\x1b]777;rodlog;42;end\x07"
	unknown := "\x1b]777;rodlog;other;begin\x07"
	data := unknown + "ERROR raw\r\n"
	var out bytes.Buffer
	if err := s.Copy(&out, strings.NewReader(begin + data + end)); err != nil {
		t.Fatal(err)
	}
	if out.String() != data {
		t.Fatalf("raw data changed: %q", out.String())
	}
}

func TestTerminalPillIncompleteMarkerAtEOF(t *testing.T) {
	s := TerminalStream{Marker: "42"}
	input := "\x1b]777;rodlog;42;beg"
	var out bytes.Buffer
	if err := s.Copy(&out, strings.NewReader(input)); err != nil {
		t.Fatal(err)
	}
	if out.String() != input {
		t.Fatalf("partial marker lost: %q", out.String())
	}
}

func TestTerminalPillAfterPartialPrompt(t *testing.T) {
	s := TerminalStream{Marker: "42"}
	prompt := "prompt> "
	if got := string(s.TransformChunk([]byte(prompt))); got != prompt {
		t.Fatalf("prompt changed: %q", got)
	}
	begin := "\x1b]777;rodlog;42;begin\x07"
	got := string(s.TransformChunk([]byte(begin + "ERROR nested\r\n")))
	if !strings.Contains(got, "ERROR\x1b[0m nested") || strings.Contains(got, s.commandPill()) {
		t.Fatalf("first command line was not highlighted: %q", got)
	}
	if got := string(s.TransformChunk([]byte("\x1b]777;rodlog;42;end\x07"))); got != s.commandPill() {
		t.Fatalf("missing end pill: %q", got)
	}
}

func TestTerminalPillStreamingAndSuppression(t *testing.T) {
	begin, end := "\x1b]777;rodlog;42;begin\x07", "\x1b]777;rodlog;42;end\x07"
	for _, tc := range []struct {
		name string
		stream TerminalStream
		tail string
		want bool
	}{
		{"normal", TerminalStream{Marker:"42"}, "", true},
		{"disabled", TerminalStream{Marker:"42", NoPill:true}, "", false},
		{"raw", TerminalStream{Marker:"42", NoColor:true}, "", false},
		{"partial", TerminalStream{Marker:"42"}, "partial", false},
		{"alternate", TerminalStream{Marker:"42"}, "\x1b[?1049h", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := tc.stream
			out := string(s.TransformChunk([]byte(begin + "ERROR one\r\n")))
			if strings.Contains(out, s.commandPill()) || !strings.Contains(out, "one") {
				t.Fatalf("premature pill or lost output: %q", out)
			}
			s.TransformChunk([]byte(tc.tail))
			endOut := string(s.TransformChunk([]byte(end)))
			if (endOut == s.commandPill()) != tc.want {
				t.Fatalf("unexpected end: %q", endOut)
			}
			if got := s.TransformChunk([]byte(end)); len(got) != 0 {
				t.Fatalf("duplicate pill: %q", got)
			}
		})
	}
}

func TestTerminalPillAfterZshPromptSP(t *testing.T) {
	s := TerminalStream{Marker: "42"}
	begin, end := "\x1b]777;rodlog;42;begin\x07", "\x1b]777;rodlog;42;end\x07"
	s.TransformChunk([]byte(begin + "ERROR one\r\n"))
	// Zsh emits its partial-line guard before precmd, even after a newline.
	for _, part := range []string{"\x1b[1m\x1b[7m%\x1b[27m\x1b[0m     \r ", "\r\r"} {
		if got := string(s.TransformChunk([]byte(part))); got != part {
			t.Fatalf("prompt guard changed: %q", got)
		}
	}
	if got := string(s.TransformChunk([]byte(end))); got != s.commandPill() {
		t.Fatalf("missing post-command pill: %q", got)
	}
}
