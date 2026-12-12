package rodlog

import (
	"strings"
	"testing"
	"time"
)

func TestTelemetryPretty(t *testing.T) {
	now := time.Now()

	event, ok := ParseTelemetry(
		"GET https://jardim.migos.club/v1/notes?token=secret - Ok @ 12/12/2026",
		now,
	)

	if !ok {
		t.Fatal("request not recognized")
	}

	if event.Method != "GET" ||
		event.Path != "/v1/notes?…" ||
		event.Status != 0 ||
		event.HasDuration ||
		event.Failed ||
		!event.Time.Equal(now) {
		t.Fatal(event)
	}

	if strings.Contains(event.Path, "secret") {
		t.Fatal("query value leaked")
	}
}

func TestTelemetryJSON(t *testing.T) {
	event, ok := ParseTelemetry(`{
		"scriptName":"jardim-api",
		"outcome":"ok",
		"durationMs":82.5,
		"event":{
			"request":{
				"method":"GET",
				"url":"https://api.example.com/health"
			},
			"response":{"status":200}
		}
	}`, time.Now())

	if !ok ||
		event.Status != 200 ||
		event.Origin != "jardim-api" ||
		!event.HasDuration ||
		event.Duration != 82500*time.Microsecond {
		t.Fatal(event, ok)
	}
}

func TestTelemetryNonRequest(t *testing.T) {
	for _, input := range []string{
		"Connected to jardim, waiting for logs...",
		"ordinary console output",
		`{"durationMs":42}`,
	} {
		if _, ok := ParseTelemetry(input, time.Now()); ok {
			t.Fatal(input)
		}
	}
}

func TestTelemetryMissingDuration(t *testing.T) {
	event, ok := ParseTelemetry(`{
		"outcome":"ok",
		"durationMs":null,
		"event":{
			"request":{
				"method":"GET",
				"url":"https://example.com/"
			}
		}
	}`, time.Now())

	if !ok || event.HasDuration {
		t.Fatal(event, ok)
	}
}
