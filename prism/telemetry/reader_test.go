package telemetry

import (
	"strings"
	"testing"

	"github.com/rodkisten/rodlog/prism/metrics"
)

func TestReadMixedStream(t *testing.T) {
	input := `Connected to jardim, waiting for logs...
GET https://example.com/health - Ok @ today
GET https://example.com/health - Ok @ today
{
  "outcome": "ok",
  "event": {
    "request": {
      "method": "POST",
      "url": "https://example.com/notes"
    },
    "response": {"status": 201}
  }
}
ordinary console output`

	var events []metrics.Event

	err := Read(
		strings.NewReader(input),
		func(event metrics.Event) {
			events = append(events, event)
		},
	)

	if err != nil || len(events) != 3 {
		t.Fatal(events, err)
	}

	if events[2].Status != 201 {
		t.Fatal(events[2])
	}
}
