package rodlog

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/rodkisten/rodlog/ui"
)

// Restrict automatic detection to recognizable compiler output.
// Arbitrary JSON, shell prompts and unrelated logs remain untouched.
var terminalTSCLine = regexp.MustCompile(
	`^(?:.+\([0-9]+,[0-9]+\): |.+:[0-9]+:[0-9]+ - )?(?:error|warning) TS[0-9]+: .+$`,
)

var terminalTSCSummary = regexp.MustCompile(
	`^Found ([0-9]+) (error|errors)(?: in ([0-9]+) (file|files))?\.$`,
)

func terminalTypeScriptDiagnostic(
	line string,
	colors SemanticColors,
) (string, bool) {
	clean := strings.TrimRight(line, "\r\n")
	ending := line[len(clean):]

	if ending == "" || !plainTerminalText([]byte(clean)) {
		return line, false
	}

	if m := terminalTSCSummary.FindStringSubmatch(clean); m != nil {
		terminal := prismTerminal(colors, true)

		summary := m[1] + " " + m[2]

		if m[3] != "" {
			summary += " · " + m[3] + " " + m[4]
		}

		role := ui.Error
		label := "× TSC  "

		if m[1] == "0" {
			role = ui.Success
			label = "✓ TSC  "
		}

		rendered := terminal.Render(
			ui.Line(
				ui.Result,
				ui.Text,
				ui.Span{Text: label, Role: role},
				ui.Span{Text: summary, Role: role},
			),
		)

		return strings.TrimRight(rendered, "\r\n") + ending, true
	}

	if !terminalTSCLine.MatchString(clean) {
		return line, false
	}

	d := ParseDiagnostic(TypeScript, clean)

	if d == nil || d.Code == "" || d.Message == "" {
		return line, false
	}

	if !strings.HasPrefix(d.Code, "TS") {
		return line, false
	}

	// Use the shared Prism palette and diagnostic helpers,
	// without opening files from the interactive terminal filter.
	terminal := prismTerminal(colors, true)

	label, role := prismDiagnosticStatus(d.Level)

	var out strings.Builder

	header := terminal.Render(
		ui.Line(
			ui.Result,
			ui.Text,
			ui.Span{Text: "TSC  ", Role: ui.Accent},
			ui.Span{Text: label + "  ", Role: role},
			ui.Span{Text: d.Code, Role: ui.Info},
		),
	)

	out.WriteString(strings.TrimRight(header, "\r\n"))
	out.WriteString(ending)

	if d.File != "" || d.DisplayFile != "" {
		location := formatDiagnosticLocation(d)

		// Break paths at directory boundaries rather than
		// forcing the entire path into the diagnostic badge.
		slash := strings.LastIndexAny(location, "/\\")

		if slash >= 0 {
			out.WriteString("  ")
			out.WriteString(wrapANSI(
				ui.Style(colors.Style(RoleLocation), ui.Underline),
				location[slash+1:],
			))
			out.WriteString(ending)

			out.WriteString("  ")
			out.WriteString(wrapANSI(
				ui.Style(colors.Style(RoleLocation), ui.Underline),
				location[:slash+1],
			))
			out.WriteString(ending)
		} else {
			out.WriteString("  ")
			out.WriteString(wrapANSI(ui.Style(colors.Style(RoleLocation), ui.Underline), location))
			out.WriteString(ending)
		}
	}

	out.WriteString("  ")
	out.WriteString(
		highlightTypeScriptMessage(d.Message, colors),
	)
	out.WriteString(ending)

	if pair := tsTypePair.FindStringSubmatch(d.Message); pair != nil &&
		(d.Code == "TS2322" || d.Code == "TS2345") {

		expected, received := highlightTypeDifference(
			pair[2],
			pair[1],
			colors,
		)

		fmt.Fprintf(
			&out,
			"  Expected: %s%s  Received: %s%s",
			expected,
			ending,
			received,
			ending,
		)
	}

	return out.String(), true
}
