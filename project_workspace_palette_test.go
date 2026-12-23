package rodlog

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
)

func TestWorkspacePalette(t *testing.T) {
	cases := map[string]string{
		"#000000": "#0E0D14",
		"#FFFFFF": "#818087",
		"#805AD5": "#473674",
		"invalid": "#303442",
	}

	for input, expected := range cases {
		if actual := WorkspaceColor(input); actual != expected {
			t.Errorf("%s: got %s, want %s", input, actual, expected)
		}
	}
}

func TestWorkspacePromptParts(t *testing.T) {
	context := WorkspaceContext{
		Project: ProjectContext{
			Name:  "orb",
			Color: "#805AD5",
		},
		Name: "vinyl",
	}

	project, workspace, color, muted :=
		context.PromptParts()

	if project != "ORB" ||
		workspace != "VINYL" ||
		color != "#805AD5" ||
		muted != WorkspaceColor(color) {
		t.Fatal(project, workspace, color, muted)
	}

	context.Name = ""

	_, workspace, _, _ = context.PromptParts()

	if workspace != "" {
		t.Fatal("unexpected root workspace")
	}
}

func TestWorkspaceDualHeading(t *testing.T) {
	for _, width := range []int{40, 58, 80, 120} {
		output := renderWorkspaceHeading(
			"ORB", "VINYL", "BUILD",
			"128;90;213", "71;54;116", width,
		)

		plain := ansi.Strip(output)

		if !strings.Contains(plain, "ORB") ||
			!strings.Contains(plain, "VINYL") {
			t.Fatal(plain)
		}

		if runewidth.StringWidth(plain) > width {
			t.Fatal("overflow", width, plain)
		}
	}
}

func TestWorkspaceDualCompletion(t *testing.T) {
	project := ProjectContext{
		Name:  "orb",
		Color: "#805AD5",
	}

	stream := TerminalStream{
		Width:       func() int { return 100 },
		stepProject: project,
		stepWorkspace: WorkspaceContext{
			Project: project,
			Name:    "vinyl",
		},
		stepLabel:               "BUILD",
		stepStarted:             time.Now(),
		stepExitCode:            7,
		stepExitKnown:           true,
		stepSourceDuration:      30 * time.Nanosecond,
		stepSourceDurationKnown: true,
	}

	result := ansi.Strip(
		stream.finishSemanticStep(),
	)

	for _, expected := range []string{
		"ORB", "VINYL", "BUILD", "0.00003ms", "7",
	} {
		if !strings.Contains(result, expected) {
			t.Fatal(expected, result)
		}
	}

	if stream.stepWorkspace.Name != "" {
		t.Fatal("workspace not reset")
	}
}
