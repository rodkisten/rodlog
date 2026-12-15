package rodlog

import (
	"strings"
	"github.com/rodkisten/rodlog/ui"
	"github.com/mattn/go-runewidth"
)

func renderPNPMProgressGrid(m []string, ending string, opts Options) string {
	t := prismTerminal(opts.SemanticColors,opts.Color)
	width := opts.ViewportWidth
	if width <= 0 { width = 48 }
	sep := ending
	if sep == "" { sep = "\n" }
	labels := []string{"resolved","reused","downloaded","added"}
	roles := []ui.Role{ui.Info,ui.Accent,ui.Size,ui.PackageAdded}
	cells := make([]string,4)
	lengths := make([]int,4)
	maxWidth := 0
	for i,label := range labels {
		role := roles[i]
		if m[i+1] == "0" { role = ui.Muted }
		cells[i] = t.Render(ui.Line(ui.Progress,ui.Text,ui.Span{Text:label+" ",Role:ui.Muted},ui.Span{Text:m[i+1],Role:role}))
		lengths[i] = runewidth.StringWidth(label+" "+m[i+1])
		if lengths[i] > maxWidth { maxWidth = lengths[i] }
	}
	cols := 1
	if 2*maxWidth+2 < width { cols = 2 }
	if 4*maxWidth+6 < width { cols = 4 }
	header := t.OriginBadge(ui.PNPM,prismOriginPalette(opts))
	if m[5] != "" { header += " "+t.Render(ui.Line(ui.Result,ui.Text,ui.Span{Text:"done",Role:ui.Success})) }
	rows := []string{header}
	for i:=0;i<4;i+=cols {
		var row strings.Builder
		for j:=i;j<i+cols;j++ {
			if j>i { row.WriteString("  ") }
			row.WriteString(cells[j])
			if j<i+cols-1 { row.WriteString(strings.Repeat(" ",maxWidth-lengths[j])) }
		}
		rows=append(rows,row.String())
	}
	return strings.Join(rows,sep)+ending
}
