package rodlog

import (
	"fmt"
	"strings"

	"github.com/rodkisten/rodlog/ui"
)

// RenderGitProgress formats snapshots using the shared semantic palette.
func RenderGitProgress(text string, opts Options) (string, bool) {
	event, ok := ParseGitProgress(text)
	if !ok || !opts.Color {
		return text, ok
	}
	terminal := prismTerminal(opts.SemanticColors, opts.Color)
	phase := map[string]string{
		"Counting objects": "Counting", "Compressing objects": "Compressing",
		"Receiving objects": "Receiving", "Writing objects": "Uploading",
		"Resolving deltas": "Resolving", "Updating files": "Updating",
		"Checking out files": "Checkout",
	}[event.Phase]
	role := ui.Info
	mark := ">"
	if event.Done {
		role, mark = ui.Success, "+"
	}
	if !opts.ASCIISymbols {
		mark = "›"
		if event.Done {
			mark = "✓"
		}
	}
	width := opts.ViewportWidth
	if width <= 0 {
		width = 40
	}
	barWidth := 8
	if width >= 48 {
		barWidth = 12
	}
	filled := event.Percent * barWidth / 100
	full, empty := "━", "─"
	if opts.ASCIISymbols {
		full, empty = "#", "-"
	}
	spans := []ui.Span{
		{Text: mark + " ", Role: role},
		{Text: fmt.Sprintf("%-11s ", phase), Role: ui.Text},
		{Text: strings.Repeat(full, filled), Role: role},
		{Text: strings.Repeat(empty, barWidth-filled), Role: ui.Muted},
		{Text: fmt.Sprintf(" %3d%%", event.Percent), Role: role},
	}
	if width >= 48 {
		spans = append(spans, ui.Span{Text: fmt.Sprintf("  %d/%d", event.Current, event.Total), Role: ui.Muted})
	}
	detail := strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(event.Detail, "done."), ", "))
	if detail != "" {
		spans = append(spans, ui.Span{Text: "\n  " + detail, Role: ui.Muted})
	}
	clean := strings.TrimRight(text, "\r\n")
	return terminal.Render(ui.Line(ui.Progress, ui.Text, spans...)) + text[len(clean):], true
}
