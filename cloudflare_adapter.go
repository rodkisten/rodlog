package rodlog

import (
	"encoding/json"
	"net/url"
	"regexp"
	"strings"
)

var cloudflareRequestPattern = regexp.MustCompile(
	`^(GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS|CONNECT|TRACE)\s+(https?://\S+)\s+-\s+(.+?)\s+@\s+(.+)$`,
)

var cloudflareConnectionPattern = regexp.MustCompile(
	`^Connected to (.+), waiting for logs\.\.\.$`,
)

// parseCloudflareTail normalizes Wrangler events into existing semantic events.
func parseCloudflareTail(input string) *BuildEvent {
	line := stripANSITrimmed(input)
	namespace := ""

	if m := namespacePattern.FindStringSubmatch(line); m != nil {
		namespace, line = m[1], m[2]
	}

	if m := cloudflareConnectionPattern.FindStringSubmatch(line); m != nil {
		return &BuildEvent{
			Namespace: namespace,
			Kind:      "cloudflare.connected",
			Label:     m[1],
			Level:     Success,
		}
	}

	if m := cloudflareRequestPattern.FindStringSubmatch(line); m != nil {
		return &BuildEvent{
			Namespace: namespace,
			Kind:      "cloudflare.request",
			Label:     m[1] + " " + cloudflarePath(m[2]),
			Level:     cloudflareOutcome(m[3]),
			Metadata: map[string]json.RawMessage{
				"outcome":      cloudflareJSONValue(m[3]),
				"rodlogOrigin": cloudflareJSONValue(cloudflareOrigin(m[2])),
				"timestamp":    cloudflareJSONValue(m[4]),
			},
		}
	}

	if !strings.HasPrefix(line, "{") {
		return nil
	}

	var metadata map[string]json.RawMessage
	if json.Unmarshal([]byte(line), &metadata) != nil {
		return nil
	}

	var outcome, script string
	_ = json.Unmarshal(metadata["outcome"], &outcome)
	_ = json.Unmarshal(metadata["scriptName"], &script)

	if outcome == "" {
		return nil
	}

	var event struct {
		Request struct {
			Method string `json:"method"`
			URL    string `json:"url"`
		} `json:"request"`
	}

	if json.Unmarshal(metadata["event"], &event) != nil {
		return nil
	}

	if event.Request.Method == "" || event.Request.URL == "" {
		return nil
	}

	if namespace == "" {
		namespace = script
	}

	metadata["rodlogOrigin"] = cloudflareJSONValue(
		cloudflareOrigin(event.Request.URL),
	)

	return &BuildEvent{
		Namespace: namespace,
		Kind:      "cloudflare.request",
		Label:     event.Request.Method + " " + cloudflarePath(event.Request.URL),
		Level:     cloudflareOutcome(outcome),
		Metadata:  metadata,
	}
}

func cloudflareOutcome(outcome string) Level {
	switch strings.ToLower(strings.TrimSpace(outcome)) {
	case "ok":
		return Success
	case "canceled", "cancelled", "unknown":
		return Warning
	default:
		return Error
	}
}

// cloudflarePath omits credentials, query values and fragments from display.
func cloudflarePath(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "[invalid URL]"
	}
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	if u.RawQuery != "" {
		path += "?…"
	}
	return path
}

func cloudflareJSONValue(value string) json.RawMessage {
	raw, _ := json.Marshal(value)
	return raw
}

// cloudflareOrigin identifies request hosts without exposing credentials.
func cloudflareOrigin(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Scheme + "://" + u.Host)
}
