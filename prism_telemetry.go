package rodlog

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/rodkisten/rodlog/prism/metrics"
)

// ParseTelemetry converts supported semantic requests into observations.
// Arrival time is used for live-window accounting.
func ParseTelemetry(
	input string,
	receivedAt time.Time,
) (metrics.Event, bool) {
	event := parseCloudflareTail(input)

	if event == nil || event.Kind != "cloudflare.request" {
		return metrics.Event{}, false
	}

	method, path, ok := strings.Cut(event.Label, " ")

	if !ok {
		return metrics.Event{}, false
	}

	var origin string

	_ = json.Unmarshal(
		event.Metadata["rodlogOrigin"],
		&origin,
	)

	if event.Namespace != "" {
		origin = event.Namespace
	}

	result := metrics.Event{
		Time:   receivedAt,
		Origin: semanticJSONText(origin),
		Method: semanticJSONText(method),
		Path:   semanticJSONText(path),
		Status: cloudflareHTTPStatus(event.Metadata),
		Failed: event.Level == Error,
	}

	// Only explicit request-level duration is accepted.
	// Console operation durations are not HTTP latency.
	if raw, exists := event.Metadata["durationMs"]; exists {
		var ms float64

		if json.Unmarshal(raw, &ms) == nil &&
			ms >= 0 && ms < 86400000 &&
			string(raw) != "null" {
			result.Duration = time.Duration(
				ms * float64(time.Millisecond),
			)
			result.HasDuration = true
		}
	}

	return result, true
}
