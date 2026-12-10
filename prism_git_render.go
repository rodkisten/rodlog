package rodlog

import (
	"fmt"
	"strings"

	"github.com/rodkisten/rodlog/ui"
)

// RenderGitProgress formats a recognized snapshot using the shared Prism theme.
// Unknown records and color-disabled output are preserved verbatim.
func RenderGitProgress(text string, opts Options) (string, bool) {
	event, ok := ParseGitProgress(text)
	if !ok || !opts.Color {
		return text, ok
	}
	terminal := prismTerminal(opts.SemanticColors, opts.Color)
	role, label := ui.Info, "GIT"
	if event.Done {
		role, label = ui.Success, "DONE"
	}
	phase := event.Phase
	if event.Remote {
		phase = "remote: " + phase
	}
	spans := []ui.Span{
		{Text: phase + " ", Role: ui.Text},
		{Text: fmt.Sprintf("%d%%", event.Percent), Role: role},
		{Text: fmt.Sprintf(" (%d/%d)", event.Current, event.Total), Role: ui.Muted},
	}
	if event.Detail != "" {
		spans = append(spans, ui.Span{Text: " · " + event.Detail, Role: ui.Text})
	}
	clean := strings.TrimRight(text, "\r\n")
	return terminal.StatusBadge(label, role) + " " +
		terminal.Render(ui.Line(ui.Progress, ui.Text, spans...)) + text[len(clean):], true
}
