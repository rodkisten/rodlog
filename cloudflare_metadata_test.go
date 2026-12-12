package rodlog

import (
	"encoding/json"
	"testing"
)

func TestCloudflareMetadata(t *testing.T) {
	metadata := map[string]json.RawMessage{
		"timestamp": json.RawMessage(`"12/12/2026, 9:07:01 AM"`),
		"event":     json.RawMessage(`{"response":{"status":503}}`),
		"wallTime":  json.RawMessage(`42`),
		"cpuTime":   json.RawMessage(`3.5`),
	}

	if got := cloudflareTimestamp(metadata); got != "09:07:01" {
		t.Fatal(got)
	}
	if got := cloudflareHTTPStatus(metadata); got != 503 {
		t.Fatal(got)
	}
	if got := cloudflareTiming(metadata); got != "wall 42.0ms · cpu 3.5ms" {
		t.Fatal(got)
	}
}

func TestCloudflareMissingMetadata(t *testing.T) {
	if cloudflareTimestamp(nil) != "" ||
		cloudflareHTTPStatus(nil) != 0 ||
		cloudflareTiming(nil) != "" {
		t.Fatal("missing metadata must not produce invented values")
	}
}
