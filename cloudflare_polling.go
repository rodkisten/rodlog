package rodlog

import (
	"encoding/json"
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"strings"

	"github.com/rodkisten/rodlog/ui"
)

// cloudflarePolling retains only one consecutive request group.
type cloudflarePolling struct {
	last  *BuildEvent
	key   string
	count int
}

func cloudflarePollingKey(event *BuildEvent) string {
	if event == nil ||
		event.Kind != "cloudflare.request" ||
		event.Level != Success {
		return ""
	}

	if !strings.HasPrefix(event.Label, "GET ") {
		return ""
	}

	status := cloudflareHTTPStatus(event.Metadata)
	if status >= 400 {
		return ""
	}

	for _, field := range []string{"logs", "exceptions"} {
		raw := strings.TrimSpace(string(event.Metadata[field]))
		if raw != "" && raw != "null" && raw != "[]" {
			return ""
		}
	}

	var outcome string
	_ = json.Unmarshal(event.Metadata["outcome"], &outcome)

	if !strings.EqualFold(outcome, "ok") {
		return ""
	}

	return fmt.Sprintf("%s\x00%s\x00%s\x00%d",
		event.Namespace,
		string(event.Metadata["rodlogOrigin"]),
		event.Label,
		status,
	)
}

func (sp *streamProcessor) flushCloudflarePolling() error {
	group := sp.cloudflarePolling
	sp.cloudflarePolling = cloudflarePolling{}

	if group.last == nil {
		return nil
	}

	rendered, ok := renderCloudflareTail(group.last, sp.opts)
	if !ok {
		return nil
	}

	if group.count > 1 {
		symbol := "×"
		if sp.opts.ASCIISymbols {
			symbol = "x"
		}

		count := prismLogText(
			sp.opts,
			fmt.Sprintf("%s%d requests", symbol, group.count),
			ui.Muted,
		)

		base := strings.TrimRight(rendered, "\n")

		width := sp.opts.ViewportWidth
		if width <= 0 {
			width = 48
		}

		lastLine := base
		if i := strings.LastIndex(base, "\n"); i >= 0 {
			lastLine = base[i+1:]
		}

		if ansi.StringWidth(lastLine+"  "+count) <= width {
			rendered = base + "  " + count + "\n"
		} else {
			rendered = base + "\n  " + count + "\n"
		}
	}

	return sp.emitPrism(
		wrapViewport(rendered, sp.opts.ViewportWidth),
	)
}

func (sp *streamProcessor) bufferCloudflarePolling(
	text string,
) (bool, error) {
	if !sp.isDefaultColoredTransform() ||
		sp.opts.Detail != DetailCompact {
		return false, nil
	}

	return sp.bufferCloudflareEvent(parseCloudflareTail(text))
}

// bufferCloudflareEvent aggregates complete semantic events.
func (sp *streamProcessor) bufferCloudflareEvent(
	event *BuildEvent,
) (bool, error) {
	if !sp.isDefaultColoredTransform() ||
		sp.opts.Detail != DetailCompact {
		return false, nil
	}

	key := cloudflarePollingKey(event)

	if key == "" {
		return false, sp.flushCloudflarePolling()
	}

	group := &sp.cloudflarePolling

	if group.key != key || group.count >= 1000 {
		if err := sp.flushCloudflarePolling(); err != nil {
			return true, err
		}
	}

	group.last = event
	group.key = key
	group.count++

	return true, nil
}
