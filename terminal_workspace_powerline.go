package rodlog

import (
	"strings"

	"github.com/mattn/go-runewidth"
)

func workspacePowerlinePrefix(
	project string,
	workspace string,
	color string,
	muted string,
) string {
	return "\x1b[0;38;2;" + color + "m\uE0B6" +
		"\x1b[38;2;255;255;255;48;2;" + color + "m" +
		" " + project + " " +
		"\x1b[38;2;" + color + ";48;2;" + muted + "m\uE0B0" +
		"\x1b[38;2;255;255;255m" +
		" " + workspace + " " +
		"\x1b[0;38;2;" + muted + "m\uE0B4" +
		"\x1b[0m"
}

func renderWorkspaceHeading(
	project string,
	workspace string,
	label string,
	color string,
	muted string,
	width int,
) string {
	prefixWidth := runewidth.StringWidth(project) +
		runewidth.StringWidth(workspace) + 7

	available := width - prefixWidth - 1

	if available < 8 || width > 1000 {
		return renderProjectHeading(
			project+" / "+workspace+" | "+label,
			color,
			width,
		)
	}

	return workspacePowerlinePrefix(
		project, workspace, color, muted,
	) + " " + renderProjectHeading(
		label,
		"48;52;66",
		available,
	)
}

func (s *TerminalStream) workspaceStepResult(
	label string,
) (string, bool) {
	project, workspace, color, muted :=
		s.stepWorkspace.PromptParts()

	if project == "" || workspace == "" {
		return "", false
	}

	if s.ProjectConfig.PrefixSteps != nil &&
		!*s.ProjectConfig.PrefixSteps {
		return "", false
	}

	prefixWidth := runewidth.StringWidth(project) +
		runewidth.StringWidth(workspace) + 7

	available := s.commandWidth() - prefixWidth - 1

	if available < 32 {
		return "", false
	}

	label = strings.TrimPrefix(
		label,
		s.stepProject.StepLabel(""),
	)

	result := semanticStepResultWithColor(
		label,
		s.semanticStepDuration(),
		s.stepExitCode,
		s.stepExitKnown,
		available,
		"#303442",
	)

	if result == "" {
		return "", false
	}

	return workspacePowerlinePrefix(
		project,
		workspace,
		projectPowerlineRGB(color, "53;56;62"),
		projectPowerlineRGB(muted, "48;52;66"),
	) + " " + result, true
}
