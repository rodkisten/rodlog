package rodlog

import (
	"fmt"
	"strconv"
	"strings"
)

func projectPowerlineRGB(
	value string,
	fallback string,
) string {
	value = strings.TrimPrefix(value, "#")

	if len(value) != 6 {
		return fallback
	}

	number, err := strconv.ParseUint(value, 16, 24)

	if err != nil {
		return fallback
	}

	return fmt.Sprintf(
		"%d;%d;%d",
		(number>>16)&255,
		(number>>8)&255,
		number&255,
	)
}

func (s *TerminalStream) resolveStepProject() ProjectContext {
	if s.ProjectDirectory == "" {
		return ProjectContext{}
	}

	return ResolveProjectContext(
		s.ProjectDirectory,
		s.ProjectConfig,
		s.Projects,
	)
}

func (s *TerminalStream) SetProjectDirectory(
	directory string,
) {
	s.ProjectDirectory = directory
}

func (s *TerminalStream) projectStepHeading(line string) string {
	label := terminalStepLabel(line)

	if label == "" {
		return ""
	}

	if s.ProjectConfig.PrefixSteps == nil ||
		*s.ProjectConfig.PrefixSteps {
		label = s.stepProject.StepLabel(label)
	}

	color := projectPowerlineRGB(
		s.stepProject.Color,
		"53;56;62",
	)

	ending := "\n"

	if strings.HasSuffix(line, "\r\n") {
		ending = "\r\n"
	}

	project, workspace, _, muted :=
		s.stepWorkspace.PromptParts()

	if workspace != "" &&
		(s.ProjectConfig.PrefixSteps == nil ||
			*s.ProjectConfig.PrefixSteps) {

		return renderWorkspaceHeading(
			project,
			workspace,
			terminalStepLabel(line),
			color,
			projectPowerlineRGB(muted, "48;52;66"),
			s.commandWidth(),
		) + ending
	}

	return renderProjectHeading(
		label,
		color,
		s.commandWidth(),
	) + ending
}

func (s *TerminalStream) resolveStepWorkspace() WorkspaceContext {
	if s.ProjectDirectory == "" {
		return WorkspaceContext{}
	}

	return ResolveWorkspaceContext(
		s.ProjectDirectory,
		s.ProjectConfig,
		s.Projects,
	)
}
