package rodlog

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

func cloudflareTimestamp(metadata map[string]json.RawMessage) string {
	var timestamp int64
	if json.Unmarshal(metadata["eventTimestamp"], &timestamp) == nil && timestamp > 0 {
		return time.UnixMilli(timestamp).Local().Format("15:04:05")
	}

	var raw string
	_ = json.Unmarshal(metadata["timestamp"], &raw)

	for _, layout := range []string{
		"1/2/2006, 3:04:05 PM",
		"1/2/2006, 15:04:05",
		time.RFC3339Nano,
	} {
		if parsed, err := time.Parse(layout, raw); err == nil {
			return parsed.Format("15:04:05")
		}
	}

	return ""
}

func cloudflareHTTPStatus(metadata map[string]json.RawMessage) int {
	var event struct {
		Response struct {
			Status int `json:"status"`
		} `json:"response"`
	}

	_ = json.Unmarshal(metadata["event"], &event)

	if event.Response.Status >= 100 && event.Response.Status <= 599 {
		return event.Response.Status
	}

	return 0
}

func cloudflareTiming(metadata map[string]json.RawMessage) string {
	var parts []string

	for _, field := range []struct {
		key   string
		label string
	}{
		{"wallTime", "wall"},
		{"cpuTime", "cpu"},
	} {
		var value float64
		if raw, ok := metadata[field.key]; ok &&
			string(raw) != "null" &&
			json.Unmarshal(raw, &value) == nil &&
			value >= 0 {
			parts = append(parts, fmt.Sprintf("%s %.1fms", field.label, value))
		}
	}

	return strings.Join(parts, " · ")
}
