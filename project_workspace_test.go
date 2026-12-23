package rodlog

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorkspaceContext(t *testing.T) {
	base := t.TempDir()

	root := filepath.Join(base, "orb")

	config := ProjectConfig{
		Roots: []string{base},
	}

	cases := []struct {
		path     string
		manifest string
		expected string
	}{
		{
			"apps/media/vinyl",
			"go.mod",
			"ORB / VINYL",
		},
		{
			"packages/host-agent",
			"package.json",
			"ORB / HOST-AGENT",
		},
		{
			"crates/engine",
			"Cargo.toml",
			"ORB / ENGINE",
		},
		{
			"apps/worker",
			"pyproject.toml",
			"ORB / WORKER",
		},
	}

	for _, tc := range cases {
		t.Run(tc.expected, func(t *testing.T) {
			dir := filepath.Join(root, tc.path)

			nested := filepath.Join(dir, "src", "internal")

			if err := os.MkdirAll(nested, 0755); err != nil {
				t.Fatal(err)
			}

			if err := os.WriteFile(
				filepath.Join(dir, tc.manifest),
				[]byte("{}"),
				0644,
			); err != nil {
				t.Fatal(err)
			}

			result := ResolveWorkspaceContext(
				nested,
				config,
				nil,
			)

			if result.PromptLabel() != tc.expected {
				t.Fatalf(
					"got %q, want %q",
					result.PromptLabel(),
					tc.expected,
				)
			}
		})
	}

	result := ResolveWorkspaceContext(
		root,
		config,
		nil,
	)

	if result.PromptLabel() != "ORB" {
		t.Fatalf("unexpected root: %q", result.PromptLabel())
	}
}

func TestWorkspaceDependencyIgnored(t *testing.T) {
	base := t.TempDir()

	dir := filepath.Join(
		base,
		"orb",
		"node_modules",
		"react",
	)

	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		filepath.Join(dir, "package.json"),
		[]byte("{}"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	result := ResolveWorkspaceContext(
		dir,
		ProjectConfig{Roots: []string{base}},
		nil,
	)

	if result.PromptLabel() != "ORB" {
		t.Fatalf(
			"dependency exposed: %q",
			result.PromptLabel(),
		)
	}
}
