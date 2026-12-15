package rodlog

import (
	"testing"
	"encoding/json"
	"github.com/charmbracelet/x/ansi"
	"github.com/rodkisten/rodlog/ui"
)

func TestJSONSemanticFields(t *testing.T) {
	for _, item := range []struct{ key,value string; role ui.Role }{
		{"status","failed",ui.Error},
		{"duration_ms","42",ui.Duration},
		{"path","src/main.go",ui.File},
		{"version","1.2.3",ui.Version},
	} {
		if got:=jsonFieldRole(item.key,item.value,ui.Text);got!=item.role {t.Fatalf("%s: %v",item.key,got)}
	}
	line := "{\"status\":\"failed\",\"duration_ms\":42,\"path\":\"src/main.go\",\"created\":\"2026-12-15\"}\r\n"
	got,ok:=terminalJSON(line,Options{Color:true},"pretty")
	if !ok || !json.Valid([]byte(ansi.Strip(got))) {t.Fatalf("invalid JSON: %q",got)}
}
