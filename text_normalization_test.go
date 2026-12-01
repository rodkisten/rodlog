package rodlog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestANSITextNormalization(t *testing.T) {
	for _, input := range []string{
		"  ordinary output  ",
		"  ação 🌻  ",
		"\x1b[31merror\x1b[0m",
		"\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\",
		"\x9b31merror\x9b0m",
		"\x1b[2K\rprogress",
		"\tmessage\r\n",
		"\xff\x00",
	} {
		want := strings.TrimSpace(ansi.Strip(input))
		if got := stripANSITrimmed(input); got != want {
			t.Errorf("normalize(%q) = %q, want %q", input, got, want)
		}
	}
}

func BenchmarkANSITextNormalization(b *testing.B) {
	for _, tc := range []struct {
		name, input string
	}{
		{"plain", "Progress: resolved 42, reused 40, downloaded 2, added 2"},
		{"unicode", "  ação concluída 🌻  "},
		{"colored", "\x1b[31merror: permission denied\x1b[0m"},
		{"hyperlink", "\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(tc.input)))
			for i := 0; i < b.N; i++ {
				_ = stripANSITrimmed(tc.input)
			}
		})
	}
}
