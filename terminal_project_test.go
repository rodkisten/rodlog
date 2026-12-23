package rodlog

import (
	"github.com/charmbracelet/x/ansi"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProjectPowerlineRGB(t *testing.T) {
	tests := map[string]string{
		"#805AD5": "128;90;213",
		"#D97736": "217;119;54",
		"#0891B2": "8;145;178",
		"#000000": "0;0;0",
		"#FFFFFF": "255;255;255",
		"":        "fallback",
		"invalid": "fallback",
		"#12345":  "fallback",
	}

	for input, expected := range tests {
		got := projectPowerlineRGB(
			input,
			"fallback",
		)

		if got != expected {
			t.Errorf(
				"%q: got %q, want %q",
				input, got, expected,
			)
		}
	}
}

func TestProjectPowerlineSuccess(t *testing.T) {
	got := semanticStepResultWithColor(
		"ORB · TYPECHECK",
		time.Second,
		0,
		true,
		80,
		"#805AD5",
	)

	for _, expected := range []string{
		"ORB · TYPECHECK",
		"128;90;213",
		"166;218;149",
		"✓ 0",
	} {
		if !strings.Contains(got, expected) {
			t.Errorf("missing %q in %q", expected, got)
		}
	}
}

func TestProjectPowerlineFailure(t *testing.T) {
	got := semanticStepResultWithColor(
		"JARDIM · BUILD",
		time.Second,
		7,
		true,
		80,
		"#D97736",
	)

	for _, expected := range []string{
		"JARDIM · BUILD",
		"217;119;54",
		"237;135;150",
		"✕ 7",
	} {
		if !strings.Contains(got, expected) {
			t.Errorf("missing %q in %q", expected, got)
		}
	}
}

func TestProjectPowerlineUnknownStatus(t *testing.T) {
	got := semanticStepResultWithColor(
		"ORB · BUILD",
		time.Second,
		0,
		false,
		80,
		"#805AD5",
	)

	if strings.Contains(got, "✓ 0") {
		t.Fatal("unknown status rendered as success")
	}
}

func TestProjectStepDirectorySwitch(t *testing.T) {
	root := t.TempDir()

	orb := filepath.Join(root, "orb")
	jardim := filepath.Join(root, "jardim")

	for _, dir := range []string{orb, jardim} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	stream := TerminalStream{
		ProjectConfig: ProjectConfig{
			Roots: []string{root},
		},
	}

	stream.SetProjectDirectory(orb)

	if got := stream.resolveStepProject(); got.Name != "orb" {
		t.Fatalf("unexpected project: %+v", got)
	}

	stream.SetProjectDirectory(jardim)

	if got := stream.resolveStepProject(); got.Name != "jardim" {
		t.Fatalf("unexpected project: %+v", got)
	}

	stream.SetProjectDirectory(orb)

	if got := stream.resolveStepProject(); got.Name != "orb" {
		t.Fatalf("unexpected restored project: %+v", got)
	}
}

func TestProjectStepCompletion(t *testing.T) {
	stream := TerminalStream{
		Width: func() int { return 80 },
	}

	stream.stepLabel = "BUILD"
	stream.stepStarted = time.Now()
	stream.stepExitKnown = true
	stream.stepExitCode = 0

	stream.stepProject = ProjectContext{
		Name:  "orb",
		Color: "#805AD5",
	}

	got := stream.finishSemanticStep()

	plain := ansi.Strip(got)

	for _, expected := range []string{
		" ORB ",
		" BUILD ",
		"\uE0B0",
	} {
		if !strings.Contains(plain, expected) {
			t.Fatalf(
				"missing contextual segment %q: %q",
				expected,
				plain,
			)
		}
	}

	if strings.Count(plain, "\uE0B6") != 1 ||
		strings.Count(plain, "\uE0B4") != 1 {
		t.Fatalf(
			"expected continuous powerline: %q",
			plain,
		)
	}

	if !strings.Contains(got, "48;2;128;90;213") {
		t.Fatal("missing project badge color")
	}

	if !strings.Contains(got, "48;2;53;56;62") {
		t.Fatal("missing graphite step body")
	}

	if stream.stepProject.Name != "" {
		t.Fatal("project context leaked into next step")
	}

	if stream.finishSemanticStep() != "" {
		t.Fatal("duplicate step completion")
	}
}

func TestProjectStepPrefixDisabled(t *testing.T) {
	disabled := false

	stream := TerminalStream{
		Width: func() int { return 80 },
		ProjectConfig: ProjectConfig{
			PrefixSteps: &disabled,
		},
	}

	stream.stepLabel = "BUILD"
	stream.stepStarted = time.Now()

	stream.stepProject = ProjectContext{
		Name:  "orb",
		Color: "#805AD5",
	}

	got := stream.finishSemanticStep()

	if strings.Contains(got, "ORB ·") {
		t.Fatal("disabled prefix rendered")
	}

	if !strings.Contains(got, "128;90;213") {
		t.Fatal("project color unexpectedly disabled")
	}
}
