package rodlog

import (
	"testing"
	"strings"
	"github.com/charmbracelet/x/ansi"
)

func TestTerminalJSONChunk(t *testing.T) {
	doc := "{\r\n  \"status\": \"online\",\r\n  \"nested\": {\"value\": 42}\r\n}\r\n"
	if n:=terminalJSONChunk([]byte(doc+"prompt: "));n!=len(doc){t.Fatalf("length %d",n)}
	if terminalJSONChunk([]byte("{\n  \"status\":"))!=0 {t.Fatal("incomplete document")}
	t.Setenv("RODLOG_JSON_MODE","pretty")
	s:=TerminalStream{}
	got:=string(s.transformOutput([]byte(doc+"prompt: ")))
	if !strings.HasSuffix(ansi.Strip(got),"prompt: ") {t.Fatalf("prompt lost: %q",got)}
	t.Setenv("RODLOG_JSON_MODE","raw")
	s=TerminalStream{NoColor:true}
	if got:=string(s.transformOutput([]byte(doc)));got!=doc {t.Fatal("raw changed")}
}
