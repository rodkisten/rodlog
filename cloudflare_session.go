package rodlog

import (
	"strings"

	"github.com/rodkisten/rodlog/ui"
)

// renderCloudflareConnection groups sources by Worker within a stream.
func (sp *streamProcessor) renderCloudflareConnection(event *BuildEvent) error {
	if sp.cloudflareConnections == nil {
		sp.cloudflareConnections = make(map[string]map[string]bool)
	}

	sources, exists := sp.cloudflareConnections[event.Label]

	if !exists {
		if len(sp.cloudflareConnections) >= 256 {
			clear(sp.cloudflareConnections)
		}
		sources = make(map[string]bool)
		sp.cloudflareConnections[event.Label] = sources
	}

	namespace := strings.ToLower(event.Namespace)
	if sources[namespace] {
		return nil
	}
	sources[namespace] = true

	if !exists {
		return sp.emitPrism(renderPrismLogConnection(
			"Cloudflare", event.Namespace, event.Label, sp.opts,
		))
	}

	return sp.emitPrism(
		"  " + prismLogNamespace(sp.opts, namespace) +
			"  " + prismLogText(sp.opts, "connected", ui.Muted) + "\n",
	)
}
