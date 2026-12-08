package rodlog

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestGenericLevelPrefixes(t *testing.T) {
	for _, input := range []string{"INFO Starting", "NOTICE Ready", "DEBUG Resolving", "TRACE Reading"} {
		got := highlightLineWithColors(input, SemanticColors{Info: "34"})
		if got == input || ansi.Strip(got) != input {
			t.Errorf("unexpected highlighting for %q: %q", input, got)
		}
	}
	if got := highlightLineWithColors("INFO Ready", SemanticColors{Info: "34"}); !strings.Contains(got, "\x1b[34m") {
		t.Errorf("info palette ignored: %q", got)
	}
}

func TestGenericJSONStream(t *testing.T) {
	input := "{\n  \"ok\": true\n}\nINFO Ready\n"
	var out bytes.Buffer
	err := New(Options{Mode: Transform, Tool: Auto, Color: true}).Process(context.Background(), strings.NewReader(input), &out)
	if err != nil { t.Fatal(err) }
	if !strings.Contains(ansi.Strip(out.String()), "\"ok\": true") || !strings.Contains(ansi.Strip(out.String()), "INFO Ready") {
		t.Fatalf("lost stream content: %q", out.String())
	}
}

func TestIncompleteGenericJSONStream(t *testing.T) {
	input := "{\n  \"ok\": true\n"
	var out bytes.Buffer
	err := New(Options{Mode: Transform, Tool: Auto, Color: true}).Process(context.Background(), strings.NewReader(input), &out)
	if err != nil { t.Fatal(err) }
	if out.String() != input { t.Fatalf("incomplete JSON changed: %q", out.String()) }
}
