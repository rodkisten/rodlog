package rodlog

import (
	"fmt"
	"strings"
	"time"

	"github.com/mattn/go-runewidth"
)

func renderContextualResult(
	project string,
	workspace string,
	label string,
	color string,
	muted string,
	elapsed time.Duration,
	code int,
	known bool,
	width int,
) string {
	const (
		reset    = "\x1b[0m"
		graphite = "53;56;62"
		metadata = "73;77;87"
		neutral  = "98;102;110"
		success  = "166;218;149"
		failure  = "237;135;150"
	)

	duration := fmt.Sprintf(
		" \U000f0954 %s ",
		formatTerminalDuration(elapsed),
	)

	status := " \u2014 "
	statusColor := neutral

	if known {
		if code == 0 {
			status = " \u2713 0 "
			statusColor = success
		} else {
			status = fmt.Sprintf(" \u2715 %d ", code)
			statusColor = failure
		}
	}

	metadataWidth :=
		runewidth.StringWidth(duration) +
			runewidth.StringWidth(status) + 2

	bodyWidth := width - metadataWidth

	if bodyWidth < 12 {
		return ""
	}

	body := renderContextualBadge(
		project,
		workspace,
		label,
		color,
		muted,
		bodyWidth,
	)

	if body == "" {
		return ""
	}

	closing := reset +
		"\x1b[38;2;" + graphite + "m\uE0B4" +
		reset

	if !strings.HasSuffix(body, closing) {
		return ""
	}

	body = strings.TrimSuffix(body, closing)

	return body +
		"\x1b[38;2;" + graphite +
		";48;2;" + metadata + "m\uE0B0" +
		"\x1b[38;2;202;211;245m" +
		duration +
		"\x1b[38;2;" + metadata +
		";48;2;" + statusColor + "m\uE0B0" +
		"\x1b[38;2;25;24;36m" +
		status +
		reset +
		"\x1b[38;2;" + statusColor + "m\uE0B4" +
		reset + "\r\n"
}

func (s *TerminalStream) contextualStepResult() (
	string,
	bool,
) {
	if s.ProjectConfig.PrefixSteps != nil &&
		!*s.ProjectConfig.PrefixSteps {
		return "", false
	}

	project, workspace, color, muted :=
		s.stepWorkspace.PromptParts()

	if project == "" {
		project = safePromptName(s.stepProject.Name)
		color = s.stepProject.Color
		muted = WorkspaceColor(color)
	}

	if project == "" {
		return "", false
	}

	result := renderContextualResult(
		project,
		workspace,
		s.stepLabel,
		projectPowerlineRGB(color, "98;102;110"),
		projectPowerlineRGB(muted, "48;52;66"),
		s.semanticStepDuration(),
		s.stepExitCode,
		s.stepExitKnown,
		s.commandWidth(),
	)

	return result, result != ""
}
