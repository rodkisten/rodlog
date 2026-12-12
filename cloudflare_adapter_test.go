package rodlog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCloudflareTailAdapter(t *testing.T) {
	cases := []struct {
		input     string
		namespace string
		label     string
		level     Level
	}{
		{
			"[API] GET https://jardim.migos.club/v2/sync/pull?cursor=341 - Ok @ 12/12/2026, 9:07:01 AM",
			"API", "GET /v2/sync/pull?…", Success,
		},
		{
			"[WEB] Connected to jardim, waiting for logs...",
			"WEB", "jardim", Success,
		},
		{
			`{"outcome":"exception","scriptName":"jardim","eventTimestamp":1797080000000,"event":{"request":{"method":"POST","url":"https://jardim.migos.club/v2/notes"}}}`,
			"jardim", "POST /v2/notes", Error,
		},
	}

	for _, tc := range cases {
		event := ParseBuildEvent(tc.input)
		if event == nil {
			t.Fatalf("unrecognized: %s", tc.input)
		}
		if event.Namespace != tc.namespace ||
			event.Label != tc.label ||
			event.Level != tc.level {
			t.Fatalf("unexpected event: %+v", event)
		}
		if Detect(tc.input) != Wrangler {
			t.Fatal("expected Wrangler detection")
		}
		rendered, ok := renderCloudflareTail(event, Options{Color: true})
		if !ok {
			t.Fatalf("unhandled event: %+v", event)
		}

		// Validate visible content independently of ANSI and wrapping.
		visible := strings.Join(
			strings.Fields(ansi.Strip(rendered)), " ",
		)
		if !strings.Contains(visible, tc.label) {
			t.Fatalf("unexpected rendering: %q", visible)
		}
		if !strings.Contains(
			strings.ToLower(visible),
			strings.ToLower(tc.namespace),
		) {
			t.Fatalf("missing namespace: %q", visible)
		}
	}
}

func TestCloudflareTailFallback(t *testing.T) {
	for _, input := range []string{
		`{"message":"hello"}`,
		`{"outcome":"ok"}`,
		"npm warn deprecated",
		"ordinary GET request",
	} {
		if parseCloudflareTail(input) != nil {
			t.Fatalf("false positive: %s", input)
		}
	}
}
