package rodlog

import (
	"encoding/json"
	"sort"
	"strings"
)

// parseSemanticJSONProperties normalizes JSON without losing numeric precision.
func parseSemanticJSONProperties(
	fields map[string]json.RawMessage,
	excluded ...string,
) []cloudflareProperty {
	skip := make(map[string]bool)

	for _, key := range excluded {
		skip[key] = true
	}

	keys := make([]string, 0, len(fields))

	for key := range fields {
		if !skip[key] {
			keys = append(keys, key)
		}
	}

	sort.Strings(keys)

	properties := make([]cloudflareProperty, 0, len(keys))

	for _, key := range keys {
		raw := fields[key]
		var value string

		if len(raw) > 0 && raw[0] == '"' {
			if err := json.Unmarshal(raw, &value); err != nil {
				value = string(raw)
			}
		} else {
			value = string(raw)
		}

		properties = append(properties, cloudflareProperty{
			Key:   key,
			Value: value,
		})
	}

	return properties
}

// semanticJSONText safely displays decoded JSON strings.
func semanticJSONText(value string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 || (r >= 127 && r <= 159) {
			return ' '
		}
		return r
	}, value)
}
