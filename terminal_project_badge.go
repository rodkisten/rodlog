package rodlog

import (
	"strings"

	"github.com/mattn/go-runewidth"
)

func renderContextualBadge(
	project string,
	workspace string,
	label string,
	color string,
	muted string,
	width int,
) string {
	if width < 12 || width > 1000 {
		return ""
	}

	const (
		reset    = "\x1b[0m"
		graphite = "53;56;62"
		white    = "226;229;238"
	)

	if project == "" {
		project = "STEP"
		color = "98;102;110"
	}

	project = strings.TrimSpace(project)
	workspace = strings.TrimSpace(workspace)
	label = strings.TrimSpace(label)

	if workspace != "" &&
		runewidth.StringWidth(project)+
			runewidth.StringWidth(workspace)+14 > width {
		workspace = ""
	}

	project = runewidth.Truncate(
		project,
		max(1, width-12),
		"\u2026",
	)

	result := "\x1b[0;38;2;" + color + "m\uE0B6" +
		"\x1b[38;2;255;255;255;48;2;" + color + "m" +
		" " + project + " "

	used := runewidth.StringWidth(project) + 3
	previous := color

	if workspace != "" {
		result += "\x1b[38;2;" + color +
			";48;2;" + muted + "m\uE0B0" +
			"\x1b[38;2;255;255;255m" +
			" " + workspace + " "

		used += runewidth.StringWidth(workspace) + 3
		previous = muted
	}

	result += "\x1b[38;2;" + previous +
		";48;2;" + graphite + "m\uE0B0" +
		"\x1b[38;2;" + white + "m"

	used++

	available := max(0, width-used-1)

	body := runewidth.Truncate(
		" "+label+" ",
		available,
		"\u2026",
	)

	result += body +
		strings.Repeat(
			" ",
			max(0, available-runewidth.StringWidth(body)),
		)

	result += reset +
		"\x1b[38;2;" + graphite + "m\uE0B4" +
		reset

	return result
}

func (s *TerminalStream) contextualStepHeading(
	line string,
) string {
	label := terminalStepLabel(line)

	if label == "" {
		return ""
	}

	if s.ProjectConfig.PrefixSteps != nil &&
		!*s.ProjectConfig.PrefixSteps {
		return ""
	}

	project, workspace, color, muted :=
		s.stepWorkspace.PromptParts()

	if project == "" {
		project = safePromptName(s.stepProject.Name)
		color = s.stepProject.Color
		muted = WorkspaceColor(color)
	}

	if project == "" {
		return ""
	}

	ending := ""

	if strings.HasSuffix(line, "\r\n") {
		ending = "\r\n"
	} else if strings.HasSuffix(line, "\n") {
		ending = "\n"
	}

	rendered := renderContextualBadge(
		project,
		workspace,
		label,
		projectPowerlineRGB(color, "98;102;110"),
		projectPowerlineRGB(muted, "48;52;66"),
		s.commandWidth(),
	)

	if rendered == "" {
		return ""
	}

	return rendered + ending
}
