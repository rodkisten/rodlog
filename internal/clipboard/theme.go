package clipboard

import (
	"fmt"
	"image/color"
	"os"
	"regexp"
	"strings"

	"charm.land/lipgloss/v2"
)

type Theme struct {
	Project   string
	Workspace string
	Primary   string
	Muted     string
}

var hexColor = regexp.MustCompile(
	`^#[0-9a-fA-F]{6}$`,
)

var safeLabel = regexp.MustCompile(
	`^[A-Za-z0-9_.-]{1,32}$`,
)

func themeLabel(value string) string {
	value = strings.TrimSpace(value)

	if !safeLabel.MatchString(value) {
		return ""
	}

	return strings.ToUpper(value)
}

func themeColor(
	value string,
	fallback string,
) string {
	if hexColor.MatchString(value) {
		return strings.ToUpper(value)
	}

	return fallback
}

func ResolveTheme() Theme {
	project := themeLabel(
		os.Getenv("RODLOG_PROMPT_PROJECT"),
	)

	workspace := themeLabel(
		os.Getenv("RODLOG_PROMPT_WORKSPACE"),
	)

	if project == "" {
		project = "RODLOG"
		workspace = ""
	}

	if workspace == project {
		workspace = ""
	}

	return Theme{
		Project:   project,
		Workspace: workspace,
		Primary: themeColor(
			os.Getenv("RODLOG_PROMPT_COLOR"),
			"#64748B",
		),
		Muted: themeColor(
			os.Getenv("RODLOG_PROMPT_MUTED"),
			"#303442",
		),
	}
}

func (t Theme) Accent() color.Color {
	return lipgloss.Color(t.Primary)
}

func (t Theme) Heading() string {
	const graphite = "#35383E"

	segment := func(
		label string,
		background string,
	) string {
		return lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color(background)).
			Render(" " + label + " ")
	}

	transition := func(
		foreground string,
		background string,
	) string {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color(foreground)).
			Background(lipgloss.Color(background)).
			Render("\uE0B0")
	}

	result := lipgloss.NewStyle().
		Foreground(lipgloss.Color(t.Primary)).
		Render("\uE0B6")

	result += segment(
		t.Project,
		t.Primary,
	)

	previous := t.Primary

	if t.Workspace != "" {
		result += transition(
			previous,
			t.Muted,
		)

		result += segment(
			t.Workspace,
			t.Muted,
		)

		previous = t.Muted
	}

	result += transition(
		previous,
		graphite,
	)

	result += segment(
		"CLIPBOARD",
		graphite,
	)

	result += lipgloss.NewStyle().
		Foreground(lipgloss.Color(graphite)).
		Render("\uE0B4")

	return result
}

func formatSize(size int) string {
	switch {
	case size >= 1024*1024:
		return fmt.Sprintf(
			"%.1f MiB",
			float64(size)/(1024*1024),
		)

	case size >= 1024:
		return fmt.Sprintf(
			"%.1f KiB",
			float64(size)/1024,
		)

	default:
		return fmt.Sprintf("%d bytes", size)
	}
}
