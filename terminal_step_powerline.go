package rodlog

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/mattn/go-runewidth"
)

var semanticStepExitPattern = regexp.MustCompile(
	`(?i)^EXIT(?:[ _-]+CODE)?\s*[:=]\s*([0-9]{1,3})$`,
)

func semanticStepExit(line string) (int, bool) {
	match := semanticStepExitPattern.FindStringSubmatch(
		strings.TrimSpace(line),
	)

	if match == nil {
		return 0, false
	}

	code, err := strconv.Atoi(match[1])

	return code, err == nil && code <= 255
}

func explicitStepTool(label, tool string) bool {
	if tool == "STEP" {
		return true
	}

	words := strings.FieldsFunc(
		strings.ToUpper(label),
		func(r rune) bool {
			return !(r >= 'A' && r <= 'Z') &&
				!(r >= '0' && r <= '9')
		},
	)

	for _, word := range words {
		if word == strings.ToUpper(tool) {
			return true
		}
	}

	return false
}

func semanticStepResult(
	label string,
	elapsed time.Duration,
	code int,
	known bool,
	width int,
) string {
	return semanticStepResultWithColor(
		label, elapsed, code, known, width, "",
	)
}

func semanticStepResultWithColor(
	label string,
	elapsed time.Duration,
	code int,
	known bool,
	width int,
	projectColor string,
) string {
	if width < 24 {
		return ""
	}

	const (
		reset    = "\x1b[0m"
		metadata = "73;77;87"
		neutral  = "98;102;110"
		success  = "166;218;149"
		failure  = "237;135;150"
	)

	graphite := projectPowerlineRGB(
		projectColor,
		"53;56;62",
	)

	duration := fmt.Sprintf(" \U000f0954 %s ", formatTerminalDuration(elapsed))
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

	available := width -
		runewidth.StringWidth(duration) -
		runewidth.StringWidth(status) - 6

	if available < 4 {
		return ""
	}

	title := runewidth.Truncate(
		" "+label+" ",
		available,
		"\u2026",
	)

	padding := available - runewidth.StringWidth(title)

	return "\x1b[38;2;" + graphite + "m\ue0b6" +
		"\x1b[38;2;255;255;255;48;2;" + graphite + "m" +
		title + strings.Repeat(" ", padding) +
		"\x1b[38;2;" + graphite + ";48;2;" + metadata + "m\ue0b0" +
		"\x1b[38;2;202;211;245m" + duration +
		"\x1b[38;2;" + metadata + ";48;2;" + statusColor + "m\ue0b0" +
		"\x1b[38;2;25;24;36m" + status +
		reset + "\x1b[38;2;" + statusColor + "m\ue0b4" +
		reset + "\r\n"
}

func (s *TerminalStream) finishSemanticStep() string {
	if s.stepLabel == "" || s.stepStarted.IsZero() {
		return ""
	}

	label := s.stepLabel

	if s.ProjectConfig.PrefixSteps == nil ||
		*s.ProjectConfig.PrefixSteps {
		label = s.stepProject.StepLabel(label)
	}

	result := semanticStepResultWithColor(
		label,
		s.semanticStepDuration(),
		s.stepExitCode,
		s.stepExitKnown,
		s.commandWidth(),
		s.stepProject.Color,
	)

	if rendered, ok := s.workspaceStepResult(label); ok {
		result = rendered
	}

	s.stepWorkspace = WorkspaceContext{}

	s.stepLabel = ""
	s.stepStarted = time.Time{}
	s.stepExitKnown = false
	s.stepProject = ProjectContext{}

	return result
}
