package rodlog

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCloudflarePipelineOptionalTimestamp(t *testing.T) {
	input := `{"outcome":"ok","scriptName":"jardim","event":{"request":{"method":"GET","url":"https://jardim.migos.club/v2/notes"},"response":{"status":200}}}`

	event := ParseBuildEvent(input)
	if event == nil || event.Kind != "cloudflare.request" {
		t.Fatal("valid event rejected without timestamp")
	}

	var out bytes.Buffer

	engine := New(Options{
		Mode:          Transform,
		Color:         true,
		ViewportWidth: 48,
	})

	if err := engine.Process(
		context.Background(),
		strings.NewReader(input+"\n"),
		&out,
	); err != nil {
		t.Fatal(err)
	}

	visible := ansi.Strip(out.String())

	for _, expected := range []string{
		"GET", "/v2/notes", "200",
	} {
		if !strings.Contains(visible, expected) {
			t.Fatalf("missing %q: %q", expected, visible)
		}
	}

	if strings.Contains(visible, `"outcome"`) {
		t.Fatal("Cloudflare event fell back to generic JSON")
	}
}

func TestCloudflarePipelineConnectionGrouping(t *testing.T) {
	input := strings.Join([]string{
		"[API] Connected to jardim, waiting for logs...",
		"[WEB] Connected to jardim, waiting for logs...",
		"[WEB] Connected to jardim, waiting for logs...",
	}, "\n") + "\n"

	var out bytes.Buffer
	engine := New(Options{
		Mode:          Transform,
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

	visible := ansi.Strip(out.String())

	if strings.Count(visible, "Cloudflare") != 1 {
		t.Fatalf("duplicate header: %q", visible)
	}

	if !strings.Contains(visible, "api") ||
		!strings.Contains(visible, "web") {
		t.Fatalf("missing source: %q", visible)
	}
}
