package rodlog

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/rodkisten/rodlog/ui"
)

func renderResponsiveRecords(keys []string, rows [][]string, width int, color bool) string {
	var out strings.Builder
	term := prismTerminal(SemanticColors{}, color)
	for i, row := range rows {
		if i > 0 {
			out.WriteString("\n"+strings.Repeat("┈", width-1)+"\n")
		}
		for j, value := range row {
			if j > 0 {
				out.WriteByte('\n')
			}
			label := term.Render(ui.Line(ui.Result, ui.Text, ui.Span{Text: keys[j]+": ", Role: ui.Muted}))
			body := term.Render(ui.Line(ui.Result, ui.Text, ui.TokenizeField(keys[j], value)...))
			out.WriteString(ansi.Hardwrap(terminalMetadataPair(label, body, width, "\n"), width-1, true))
		}
	}
	return out.String()
}
