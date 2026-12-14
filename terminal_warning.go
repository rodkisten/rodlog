package rodlog

import (
	"strconv"
	"strings"

	"github.com/rodkisten/rodlog/ui"
)

const terminalNPMTokenWarning = `[WARN] Failed to replace env in config: ${NODE_AUTH_TOKEN} in .npmrc key "_authToken"`

// Count only the exact known warning within a contiguous plain-output run.
// Keep every occurrence visible and never buffer or suppress unknown warnings.
func (s *TerminalStream) terminalWarning(line string) (string, bool) {
	clean := strings.TrimRight(line, "\r\n")
	end := line[len(clean):]
	if clean != terminalNPMTokenWarning || end == "" {
		return line, false
	}
	s.tokenWarnings++
	t := prismTerminal(s.Colors, true)
	if s.tokenWarnings == 1 {
		return t.Render(ui.Line(ui.Result, ui.Text, ui.Span{Text: "! PNPM  ", Role: ui.Warning}, ui.Span{Text: "NODE_AUTH_TOKEN missing"+end+"  .npmrc (_authToken)", Role: ui.Text})) + end, true
	}
	return t.Render(ui.Line(ui.Result, ui.Text, ui.Span{Text: "! PNPM  ", Role: ui.Warning}, ui.Span{Text: "NODE_AUTH_TOKEN warning · #" + strconv.Itoa(s.tokenWarnings), Role: ui.Text})) + end, true
}
