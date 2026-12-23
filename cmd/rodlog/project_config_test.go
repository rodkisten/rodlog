package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProjectConfigTOML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")

	content := `
[project]
enabled = true
roots = ["~/code", "~/work"]
prefix_steps = true
auto_theme = true

[projects.orb]
color = "#805AD5"

[projects.userscripts-cf]
label = "X3"
color = "#DB2777"
`

	if err := os.WriteFile(
		path,
		[]byte(content),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	config, err := loadConfig(path)

	if err != nil {
		t.Fatal(err)
	}

	if config.Project.Enabled == nil ||
		!*config.Project.Enabled {
		t.Fatal("project context not enabled")
	}

	if len(config.Project.Roots) != 2 {
		t.Fatal("invalid project roots")
	}

	if config.Project.PrefixSteps == nil ||
		!*config.Project.PrefixSteps {
		t.Fatal("prefix_steps not enabled")
	}

	if config.Project.AutoTheme == nil ||
		!*config.Project.AutoTheme {
		t.Fatal("auto_theme not enabled")
	}

	orb := config.Projects["orb"]

	if orb.Color != "#805AD5" {
		t.Fatalf("invalid orb override: %+v", orb)
	}

	x3 := config.Projects["userscripts-cf"]

	if x3.Label != "X3" ||
		x3.Color != "#DB2777" {
		t.Fatalf("invalid X3 override: %+v", x3)
	}
}

func TestProjectConfigDisabled(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")

	content := `
[project]
enabled = false
prefix_steps = false
auto_theme = false
`

	if err := os.WriteFile(
		path,
		[]byte(content),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	config, err := loadConfig(path)

	if err != nil {
		t.Fatal(err)
	}

	if config.Project.Enabled == nil ||
		*config.Project.Enabled {
		t.Fatal("expected disabled project context")
	}

	if config.Project.PrefixSteps == nil ||
		*config.Project.PrefixSteps {
		t.Fatal("expected disabled step prefix")
	}

	if config.Project.AutoTheme == nil ||
		*config.Project.AutoTheme {
		t.Fatal("expected disabled auto theme")
	}
}

func TestProjectConfigBackwardCompatibility(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")

	if err := os.WriteFile(
		path,
		[]byte(""),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	config, err := loadConfig(path)

	if err != nil {
		t.Fatal(err)
	}

	if config.Project.Enabled != nil {
		t.Fatal("unexpected explicit project setting")
	}

	if len(config.Projects) != 0 {
		t.Fatal("unexpected project overrides")
	}
}
