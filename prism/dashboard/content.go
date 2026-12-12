package dashboard

import "strings"

func (m Model) content() string {
	switch m.tab {
	case 1:
		return strings.Join([]string{
			"EVENT STREAM",
			"",
			"Waiting for semantic events.",
			"",
			"No events received.",
		}, "\n")

	case 2:
		return strings.Join([]string{
			"ERROR EXPLORER",
			"",
			"No error samples received.",
		}, "\n")

	default:
		return strings.Join([]string{
			"SERVICE OVERVIEW",
			"",
			"Requests       —",
			"Latency p95    —",
			"HTTP 2xx       —",
			"HTTP 5xx       —",
			"",
			"Awaiting telemetry...",
			"",
			"No synthetic metrics.",
		}, "\n")
	}
}
