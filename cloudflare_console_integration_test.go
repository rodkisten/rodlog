package rodlog

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCloudflareConsoleIntegration(t *testing.T) {
	input := `{
		"outcome":"ok",
		"scriptName":"jardim",
		"event":{
			"request":{
				"method":"GET",
				"url":"https://example.com/spotify"
			},
			"response":{"status":200}
		},
		"logs":[
			{
				"level":"error",
				"message":[
					{
						"event":"request_failed",
						"error":"External service returned 429",
						"requestId":"private-id"
					}
				]
			},
			{
				"level":"warn",
				"message":["Delivery failed"]
			}
		]
	}`

	event := parseCloudflareTail(input)
	if event == nil {
		t.Fatal("invalid fixture")
	}

	rendered, ok := renderCloudflareTail(
		event,
		Options{
			Color:         true,
			Detail:        DetailCompact,
			ViewportWidth: 48,
		},
	)

	if !ok {
		t.Fatal("event not rendered")
	}

	got := ansi.Strip(rendered)

	for _, expected := range []string{
		"200",
		"error",
		"request_failed",
		"External service returned 429",
		"warn",
		"Delivery failed",
	} {
		if !strings.Contains(got, expected) {
			t.Fatalf("missing %q: %s", expected, got)
		}
	}

	if strings.Contains(got, "private-id") {
		t.Fatal("compact mode exposed request identifier")
	}
}

func TestCloudflareConsoleEncodedJSON(t *testing.T) {
	raw, err := json.Marshal(map[string]any{
		"level": "error",
		"message": []string{
			`{"event":"delivery_failed","error":"timeout"}`,
		},
	})

	if err != nil {
		t.Fatal(err)
	}

	got, ok := renderCloudflareConsoleEntry(
		raw,
		Options{Detail: DetailCompact},
	)

	if !ok ||
		!strings.Contains(got, "delivery_failed") ||
		!strings.Contains(got, "timeout") {
		t.Fatalf("encoded JSON not rendered: %q", got)
	}
}

func TestCloudflareConsoleVerbosePreservation(t *testing.T) {
	raw := json.RawMessage(
		`{"level":"error","message":["original"]}`,
	)

	_, ok := renderCloudflareConsoleEntry(
		raw,
		Options{Detail: DetailVerbose},
	)

	if ok {
		t.Fatal("verbose must preserve original envelope")
	}
}

func TestCloudflareConsoleMultipleArguments(t *testing.T) {
	raw := json.RawMessage(
		`{"level":"warn","message":["first",42,"last"]}`,
	)

	got, ok := renderCloudflareConsoleEntry(
		raw,
		Options{Detail: DetailCompact},
	)

	if !ok {
		t.Fatal("console envelope rejected")
	}

	for _, expected := range []string{
		"first", "42", "last",
	} {
		if !strings.Contains(got, expected) {
			t.Fatalf("console argument lost: %q", expected)
		}
	}
}
