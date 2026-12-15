package rodlog

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/rodkisten/rodlog/ui"
)

var terminalDownloadProgress = regexp.MustCompile(`^\|[■█▓░ ]*\|\s*([0-9]{1,3})% of ([0-9.]+ [KMGT]?i?B)\s*$`)

func terminalDownloadLine(line string, opts Options) (string, bool) {
	clean := strings.TrimRight(line, "\r\n")
	m := terminalDownloadProgress.FindStringSubmatch(clean)
	if m == nil { return line, false }
	pct, err := strconv.Atoi(m[1])
	if err != nil || pct > 100 { return line, false }
	if !opts.Color { return line, true }
	width := opts.ViewportWidth
	if width <= 0 { width = 48 }
	meta := fmt.Sprintf("%3d%% · %s", pct, m[2])
	barWidth := width - len([]rune(meta)) - 4
	if barWidth < 4 { return line, false }
	if barWidth > 60 { barWidth = 60 }
	filled := barWidth * pct / 100
	t := prismTerminal(opts.SemanticColors, opts.Color)
	rendered := t.Render(ui.Line(ui.Progress, ui.Text,
		ui.Span{Text: strings.Repeat("━", filled), Role: ui.Success},
		ui.Span{Text: strings.Repeat("─", barWidth-filled), Role: ui.Muted},
		ui.Span{Text: fmt.Sprintf("  %3d%% · ", pct), Role: ui.Number},
		ui.Span{Text: m[2], Role: ui.Size},
	))
	return rendered + line[len(clean):], true
}
