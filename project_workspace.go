package rodlog

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

type WorkspaceContext struct {
	Project ProjectContext
	Name    string
	Root    string
	Kind    string
}

func workspaceManifest(dir string) string {
	manifests := []struct {
		file string
		kind string
	}{
		{"package.json", "node"},
		{"go.mod", "go"},
		{"Cargo.toml", "rust"},
		{"pyproject.toml", "python"},
		{"project.json", "nx"},
		{"composer.json", "php"},
		{"Gemfile", "ruby"},
		{"mix.exs", "elixir"},
		{"build.gradle.kts", "gradle"},
		{"build.gradle", "gradle"},
		{"pom.xml", "maven"},
		{"deno.json", "deno"},
		{"deno.jsonc", "deno"},
	}

	for _, manifest := range manifests {
		info, err := os.Stat(
			filepath.Join(dir, manifest.file),
		)

		if err == nil && info.Mode().IsRegular() {
			return manifest.kind
		}
	}

	return ""
}

func safePromptName(value string) string {
	value = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) ||
			unicode.IsDigit(r) ||
			r == '-' ||
			r == '_' ||
			r == '.' {
			return r
		}

		return -1
	}, value)

	runes := []rune(value)

	if len(runes) > 40 {
		value = string(runes[:40])
	}

	return strings.ToUpper(value)
}

func ResolveWorkspaceContext(
	cwd string,
	config ProjectConfig,
	overrides map[string]ProjectOverride,
) WorkspaceContext {
	project := ResolveProjectContext(
		cwd,
		config,
		overrides,
	)

	result := WorkspaceContext{
		Project: project,
	}

	if project.Root == "" {
		return result
	}

	cwd = expandProjectRoot(cwd)

	if resolved, err := filepath.EvalSymlinks(cwd); err == nil {
		cwd = resolved
	}

	root := filepath.Clean(project.Root)

	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}

	relative, err := filepath.Rel(root, cwd)

	if err != nil ||
		relative == ".." ||
		strings.HasPrefix(
			relative,
			".."+string(filepath.Separator),
		) {
		return result
	}

	// Never expose dependency or build-cache packages.
	for _, part := range strings.Split(
		relative,
		string(filepath.Separator),
	) {
		switch part {
		case "node_modules", ".git", ".pnpm",
			".next", ".turbo", ".venv", "target":
			return result
		}
	}

	for current := cwd; current != root; {
		if kind := workspaceManifest(current); kind != "" {
			result.Name = filepath.Base(current)
			result.Root = current
			result.Kind = kind

			return result
		}

		parent := filepath.Dir(current)

		if parent == current {
			break
		}

		current = parent
	}

	return result
}

func (w WorkspaceContext) PromptLabel() string {
	project := safePromptName(w.Project.Name)
	workspace := safePromptName(w.Name)

	if project == "" {
		return ""
	}

	if workspace == "" || workspace == project {
		return project
	}

	return project + " / " + workspace
}
