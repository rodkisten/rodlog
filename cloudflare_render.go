package rodlog

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/rodkisten/rodlog/ui"
)

// renderCloudflareTail adapts Cloudflare metadata to Prism log entries.
func renderCloudflareTail(event *BuildEvent, opts Options) (string, bool) {
	if event == nil || !strings.HasPrefix(event.Kind, "cloudflare.") {
		return "", false
	}

	if event.Kind == "cloudflare.connected" {
		return renderPrismLogConnection(
			"Cloudflare", event.Namespace, event.Label, opts,
		), true
	}

	method, path, found := strings.Cut(event.Label, " ")
	if !found {
		method, path = "", event.Label
	}

	var outcome string
	_ = json.Unmarshal(event.Metadata["outcome"], &outcome)

	status := cloudflareHTTPStatus(event.Metadata)
	level := event.Level
	statusLabel := ""

	if status != 0 {
		statusLabel = fmt.Sprint(status)

		switch {
		case status >= 500:
			level = Error
		case status >= 400 && level != Error:
			level = Warning
		}
	}

	if outcome != "" && !strings.EqualFold(outcome, "ok") {
		statusLabel = strings.TrimSpace(
			statusLabel + " " + strings.ToLower(outcome),
		)
	}

	entry := prismLogEntry{
		Time:      cloudflareTimestamp(event.Metadata),
		Origin:    "cloudflare",
		Namespace: event.Namespace,
		Method:    method,
		Message:   path,
		Status:    statusLabel,
		Timing:    cloudflareTiming(event.Metadata),
		Level:     level,
	}

	var out strings.Builder
	out.WriteString(renderPrismLogEntry(entry, opts))

	var exceptions []struct {
		Name    string `json:"name"`
		Message string `json:"message"`
		Stack   string `json:"stack"`
	}

	raw := event.Metadata["exceptions"]

	if json.Unmarshal(raw, &exceptions) == nil {
		for _, exception := range exceptions {
			if exception.Message == "" {
				continue
			}

			out.WriteString("  ")
			out.WriteString(prismLogText(opts,
				"└ "+exception.Name, ui.Error))
			out.WriteByte('\n')

			out.WriteString("    ")
			out.WriteString(prismLogText(opts,
				exception.Message, ui.Muted))
			out.WriteByte('\n')

			if exception.Stack != "" {
				for _, line := range strings.Split(exception.Stack, "\n") {
					out.WriteString("    ")
					out.WriteString(prismLogText(opts,
						strings.TrimSpace(line), ui.Muted))
					out.WriteByte('\n')
				}
			}
		}
	} else if rendered, ok := renderJSONObject(string(raw), opts); ok {
		out.WriteString(rendered)
	}

	var logs []json.RawMessage
	if json.Unmarshal(event.Metadata["logs"], &logs) == nil {
		for _, entry := range logs {
			if rendered, ok := renderCloudflareConsoleEntry(
				entry, opts,
			); ok {
				out.WriteString(rendered)
				continue
			}

			if rendered, ok := renderJSONObject(string(entry), opts); ok {
				out.WriteString(rendered)
			} else {
				out.Write(entry)
				out.WriteByte('\n')
			}
		}
	}

	return out.String(), true
}
