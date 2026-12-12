package rodlog

import (
	"bytes"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestTerminalStreamPreservesUnknownAndControls(t *testing.T) {
	for _, input := range []string{
		"hello world\r\n",
		"\x1b[32mERROR existing color\x1b[0m\r\n",
		"progress 1%\rERROR progress 2%\r\n",
		"\x1b]52;c;payload\x07\r\n",
		"\x00ERROR\r\n",
		"\xffERROR\r\n",
	} {
		s := TerminalStream{}
		if got := string(s.TransformChunk([]byte(input))); got != input {
			t.Fatalf("changed opaque line %q: %q", input, got)
		}
	}
}

func TestTerminalStreamColorOnly(t *testing.T) {
	s := TerminalStream{}
	input := "src/app.ts:2:5 error TS2322: invalid\r\n"
	got := string(s.TransformChunk([]byte(input)))
	if got == input || !strings.Contains(got, "\x1b[") || ansi.Strip(got) != input {
		t.Fatalf("expected only added colors: %q", got)
	}
}

func TestTerminalStreamAcrossChunks(t *testing.T) {
	s := TerminalStream{}
	raw := []string{
		"partial ERROR",
		" remainder\r\n",
		"\x1b[?10",
		"49h\r\n",
		"ERROR in alternate screen\r\n",
		"\x1b[?1049l\r\n",
		"\x1b]52;c;ERROR\n",
		"ERROR within OSC\x1b",
		"\\\r\n",
		"\x1b[31mstyled\n",
		"ERROR inherits style\n",
		"\x1b[0m\n",
		"\x1b[27m\x1b[24m prompt\r\n",
	}
	for _, chunk := range raw {
		if got := string(s.TransformChunk([]byte(chunk))); got != chunk {
			t.Fatalf("changed raw chunk %q: %q", chunk, got)
		}
	}
	input := "ERROR visible\r\n"
	if got := string(s.TransformChunk([]byte(input))); got == input || ansi.Strip(got) != input {
		t.Fatalf("did not resume highlighting: %q", got)
	}
}

func TestTerminalStreamCopy(t *testing.T) {
	var output bytes.Buffer
	s := TerminalStream{}
	input := "hello\r\nERROR example\r\nunfinished"
	if err := s.Copy(&output, strings.NewReader(input)); err != nil {
		t.Fatal(err)
	}
	if ansi.Strip(output.String()) != input {
		t.Fatalf("changed output: %q", output.String())
	}
}

func TestTerminalStreamMixedToolsAndPromptReset(t *testing.T) {
	s := TerminalStream{Marker: "42"}
	prompt := "\x1b[38;2;0;120;255m\x1b[1mstyled prompt\x1b[39m\x1b[22m"
	if got := string(s.TransformChunk([]byte(prompt))); got != prompt {
		t.Fatalf("prompt changed: %q", got)
	}
	s.TransformChunk([]byte("\x1b]777;rodlog;42;begin\x07"))
	for _, line := range []string{
		"On branch main\r\n",
		"\tmodified:   README.md\r\n",
		"ok  \tgithub.com/rodkisten/rodlog\t(cached)\r\n",
		"?   \tgithub.com/rodkisten/rodlog/ui\t[no test files]\r\n",
		"FAIL\r\n",
		"ERROR one\r\n",
	} {
		got := string(s.TransformChunk([]byte(line)))
		if got == line || ansi.Strip(got) != line {
			t.Fatalf("not colored losslessly: %q", got)
		}
	}
	if got := string(s.TransformChunk([]byte("\x1b[38;2;0;0;0m\r\nERROR inherited\r\n"))); got != "\x1b[38;2;0;0;0m\r\nERROR inherited\r\n" {
		t.Fatalf("inherited style altered: %q", got)
	}
}

func BenchmarkTerminalLatency(b *testing.B) {
	for _, tc := range []struct{name, input string}{
		{"mixed", "On branch main\r\nok  \tgithub.com/rodkisten/rodlog\t(cached)\r\nERROR nested\r\n"},
		{"unknown", "ordinary output\r\n"},
		{"control", "\x1b[32mERROR native\x1b[0m\r\n"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			s := TerminalStream{Marker:"42"}
			data := []byte("\x1b]777;rodlog;42;begin\x07" + tc.input + "\x1b]777;rodlog;42;end\x07")
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				s.TransformChunk(data)
			}
		})
	}
}
