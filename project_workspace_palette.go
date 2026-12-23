package rodlog

import (
	"fmt"
	"strconv"
	"strings"
)

const workspaceTerminalBackground = "#191824"

func parseWorkspaceColor(value string) (uint64, bool) {
	if len(value) != 7 || value[0] != '#' {
		return 0, false
	}

	color, err := strconv.ParseUint(value[1:], 16, 24)

	return color, err == nil
}

func WorkspaceColor(color string) string {
	foreground, ok := parseWorkspaceColor(color)
	if !ok {
		return "#303442"
	}

	background, _ := parseWorkspaceColor(
		workspaceTerminalBackground,
	)

	var result uint64

	for _, shift := range []uint{16, 8, 0} {
		fg := (foreground >> shift) & 255
		bg := (background >> shift) & 255

		mixed := (fg*45 + bg*55 + 50) / 100

		result |= mixed << shift
	}

	return fmt.Sprintf("#%06X", result)
}

func (w WorkspaceContext) PromptParts() (
	string,
	string,
	string,
	string,
) {
	project := safePromptName(w.Project.Name)
	workspace := safePromptName(w.Name)

	if project == "" || workspace == project {
		workspace = ""
	}

	color := strings.ToUpper(w.Project.Color)

	if _, ok := parseWorkspaceColor(color); !ok {
		color = "#303442"
	}

	return project, workspace, color, WorkspaceColor(color)
}
