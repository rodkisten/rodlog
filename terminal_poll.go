package rodlog

import (
	"regexp"
	"strings"
	"strconv"

	"github.com/rodkisten/rodlog/ui"
)

var supervisorPoll = regexp.MustCompile(`^\[([0-9]+)/([0-9]+)\] supervisor=([a-z-]+) result=([a-z-]+) runtime=([0-9a-f]{7,64})$`)

func terminalPollLine(line string, opts Options) (string, bool) {
	clean := strings.TrimRight(line, "\r\n")
	m := supervisorPoll.FindStringSubmatch(clean)
	if m == nil { return line, false }
	current, e1 := strconv.Atoi(m[1])
	total, e2 := strconv.Atoi(m[2])
	if e1 != nil || e2 != nil || total <= 0 || current > total { return line, false }
	if !opts.Color { return line, true }
	t := prismTerminal(opts.SemanticColors, opts.Color)
	stateRole := ui.Warning
	if m[3] == "active" { stateRole = ui.Success }
	if m[3] == "failed" { stateRole = ui.Error }
	resultRole := ui.Warning
	if m[4] == "success" { resultRole = ui.Success }
	if m[4] == "failed" || m[4] == "failure" { resultRole = ui.Error }
	row := t.Render(ui.Line(ui.Progress, ui.Text,
		ui.Span{Text: m[1]+"/"+m[2]+" ", Role: ui.Number},
		ui.Span{Text: "supervisor ", Role: ui.Text},
		ui.Span{Text: m[3], Role: stateRole},
		ui.Span{Text: " · result ", Role: ui.Muted},
		ui.Span{Text: m[4], Role: resultRole},
	))
	ending := line[len(clean):]
	if ending == "" { ending = "\n" }
	hash := m[5]
	if len(hash)>12 { hash=hash[:12]+"…" }
	runtime := t.Render(ui.Line(ui.Result, ui.Text, ui.Span{Text:"runtime ",Role:ui.Muted},ui.Span{Text:hash,Role:ui.Accent}))
	return wrapTerminalSemantic(terminalMetadataPair(row,runtime,opts.ViewportWidth,ending)+line[len(clean):],opts.ViewportWidth),true
}
