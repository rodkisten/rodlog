package rodlog

import "strings"

type cloudflareConsoleOutcome uint8

const (
	cloudflareOutcomeUnknown cloudflareConsoleOutcome = iota
	cloudflareOutcomeSuccess
	cloudflareOutcomeWarning
	cloudflareOutcomeError
)

// classifyCloudflareConsole separates application outcomes from HTTP status.
func classifyCloudflareConsole(
	level string,
	properties []cloudflareProperty,
) cloudflareConsoleOutcome {
	switch strings.ToLower(level) {
	case "error", "fatal":
		return cloudflareOutcomeError
	case "warn", "warning":
		return cloudflareOutcomeWarning
	}

	for _, property := range properties {
		if property.Key != "reason" {
			continue
		}

		switch strings.ToLower(property.Value) {
		case "success", "ok", "completed":
			return cloudflareOutcomeSuccess

		case "missing_metadata", "skipped", "canceled", "cancelled":
			return cloudflareOutcomeWarning

		case "upstream_rejected", "failed", "error":
			return cloudflareOutcomeError
		}
	}

	return cloudflareOutcomeUnknown
}

// compactCloudflareProperties removes redundant success labels.
func compactCloudflareProperties(
	properties []cloudflareProperty,
	outcome cloudflareConsoleOutcome,
) []cloudflareProperty {
	result := make([]cloudflareProperty, 0, len(properties))

	for _, property := range properties {
		if property.Key == "reason" &&
			outcome == cloudflareOutcomeSuccess {
			switch strings.ToLower(property.Value) {
			case "success", "ok", "completed":
				continue
			}
		}

		result = append(result, property)
	}

	return result
}
