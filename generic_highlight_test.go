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
	if got := highlightLineWithColors("INFO Ready", SemanticColors{Info: "34"}); !strings.Contains(got, "\x1b[34;1;7mINFO\x1b[0m") {
		t.Errorf("info badge palette or attributes ignored: %q", got)
	}
}

func TestGenericJSONStream(t *testing.T) {
	input := "{\n  \"ok\": true\n}\nINFO Ready\n"
	var out bytes.Buffer
	err := New(Options{Mode: Transform, Tool: Auto, Color: true}).Process(context.Background(), strings.NewReader(input), &out)
	if err != nil { t.Fatal(err) }
	if !strings.Contains(ansi.Strip(out.String()), "\"ok\": true") || !strings.Contains(strings.Join(strings.Fields(ansi.Strip(out.String())), " "), "INFO Ready") {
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

func TestSeverityBadgePreservesMessage(t *testing.T) {
 for _, tc := range []struct{ label, style string }{
  {"INFO","34"},{"WARN","33"},{"ERROR","31"},{"SUCCESS","32"},{"DEBUG","37"},
 } {
  input := tc.label+" Ready"
  got := highlightLineWithColors(input,SemanticColors{Info:"34"})
  if !strings.Contains(got,"\x1b["+tc.style+";1;7m"+tc.label+"\x1b[0m") || ansi.Strip(got)!=input {
   t.Errorf("unexpected badge for %s: %q",tc.label,got)
  }
 }
}
