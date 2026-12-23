package rodlog

import (
	"strings"
	"testing"
)

func TestProjectHeadingColor(t *testing.T) {
	stream := TerminalStream{
		Width: func() int { return 80 },
	}

	stream.stepProject = ProjectContext{
		Name:  "jardim",
		Color: "#D97736",
	}

	got := stream.projectStepHeading(
		"=== BUILD ===\n",
	)

	for _, expected := range []string{
		"JARDIM \u00B7 BUILD",
		"217;119;54",
		"\uE0B6",
		"\uE0B4",
	} {
		if !strings.Contains(got, expected) {
			t.Fatalf("missing %q: %q", expected, got)
		}
	}
}

func TestProjectHeadingPrefixDisabled(t *testing.T) {
	disabled := false

	stream := TerminalStream{
		ProjectConfig: ProjectConfig{
			PrefixSteps: &disabled,
		},
	}

	stream.stepProject = ProjectContext{
		Name:  "orb",
		Color: "#805AD5",
	}

	got := stream.projectStepHeading(
		"=== BUILD ===\n",
	)

	if strings.Contains(got, "ORB \u00B7") {
		t.Fatal("disabled prefix rendered")
	}

	if !strings.Contains(got, "128;90;213") {
		t.Fatal("project color missing")
	}
}

func TestProjectHeadingCRLF(t *testing.T) {
	stream := TerminalStream{}

	stream.stepProject = ProjectContext{
		Name: "orb",
	}

	got := stream.projectStepHeading(
		"=== BUILD ===\r\n",
	)

	if !strings.HasSuffix(got, "\r\n") {
		t.Fatal("CRLF not preserved")
	}
}

func TestProjectHeadingCompact(t *testing.T) {
	got := renderProjectHeading(
		"JARDIM \u00B7 BUILD",
		"82;107;194",
		80,
	)

	if strings.Contains(got, strings.Repeat(" ", 10)) {
		t.Fatal("unexpected excessive padding")
	}
}
