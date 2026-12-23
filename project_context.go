package rodlog

import (
	"hash/fnv"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type ProjectContext struct {
	Name  string
	Root  string
	Color string
}

type ProjectOverride struct {
	Label string `toml:"label"`
	Color string `toml:"color"`
}

type ProjectConfig struct {
	Enabled     *bool    `toml:"enabled"`
	Roots       []string `toml:"roots"`
	PrefixSteps *bool    `toml:"prefix_steps"`
	AutoTheme   *bool    `toml:"auto_theme"`
}

var projectColors = []string{
	"#805AD5",
	"#D97736",
	"#0891B2",
	"#64748B",
	"#DB2777",
	"#397D64",
	"#526BC2",
	"#B45359",
	"#7C6D36",
	"#387D91",
}

func ProjectColor(name string) string {
	switch strings.ToLower(name) {
	case "orb":
		return "#805AD5"
	case "jardim":
		return "#D97736"
	case "mosaico":
		return "#0891B2"
	case "userscripts-cf", "x3":
		return "#DB2777"
	case "rodlog":
		return "#64748B"
	case "rodtui":
		return "#059669"
	}

	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(name)))

	return projectColors[int(h.Sum32()%uint32(len(projectColors)))]
}

func expandProjectRoot(path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			path = filepath.Join(
				home,
				strings.TrimPrefix(path, "~"),
			)
		}
	}

	path, err := filepath.Abs(path)
	if err != nil {
		return ""
	}

	return filepath.Clean(path)
}

func projectGitValue(
	cwd string,
	args ...string,
) string {
	command := append([]string{"-C", cwd}, args...)

	out, err := exec.Command("git", command...).Output()
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(out))
}

func projectGitName(cwd, root string) string {
	remote := projectGitValue(
		cwd,
		"config",
		"--get",
		"remote.origin.url",
	)

	if remote != "" {
		remote = strings.TrimRight(remote, "/")
		remote = strings.ReplaceAll(remote, "\\", "/")

		name := filepath.Base(remote)

		if i := strings.LastIndex(name, ":"); i >= 0 {
			name = name[i+1:]
		}

		name = strings.TrimSuffix(name, ".git")

		if name != "" {
			return name
		}
	}

	common := projectGitValue(
		cwd,
		"rev-parse",
		"--path-format=absolute",
		"--git-common-dir",
	)

	if filepath.Base(common) == ".git" {
		return filepath.Base(filepath.Dir(common))
	}

	return filepath.Base(root)
}

func ResolveProjectContext(
	cwd string,
	config ProjectConfig,
	overrides map[string]ProjectOverride,
) ProjectContext {
	if config.Enabled != nil && !*config.Enabled {
		return ProjectContext{}
	}

	cwd = expandProjectRoot(cwd)

	if cwd == "" {
		return ProjectContext{}
	}

	if resolved, err := filepath.EvalSymlinks(cwd); err == nil {
		cwd = resolved
	}

	root := projectGitValue(
		cwd,
		"rev-parse",
		"--show-toplevel",
	)

	name := ""

	if root != "" {
		name = projectGitName(cwd, root)
	} else {
		roots := config.Roots

		if len(roots) == 0 {
			roots = []string{"~/code"}
		}

		for _, candidate := range roots {
			base := expandProjectRoot(candidate)

			if base == "" {
				continue
			}

			if resolved, err := filepath.EvalSymlinks(base); err == nil {
				base = resolved
			}

			relative, err := filepath.Rel(base, cwd)

			if err != nil ||
				relative == "." ||
				relative == ".." ||
				strings.HasPrefix(
					relative,
					".."+string(filepath.Separator),
				) {
				continue
			}

			name = strings.Split(
				relative,
				string(filepath.Separator),
			)[0]

			root = filepath.Join(base, name)
			break
		}
	}

	if name == "" {
		return ProjectContext{}
	}

	context := ProjectContext{
		Name: name,
		Root: root,
	}

	if config.AutoTheme == nil || *config.AutoTheme {
		context.Color = ProjectColor(name)
	}

	if override, ok := overrides[name]; ok {
		if override.Label != "" {
			context.Name = override.Label
		}

		if override.Color != "" {
			context.Color = override.Color
		}
	}

	return context
}

func (p ProjectContext) StepLabel(label string) string {
	if p.Name == "" {
		return label
	}

	prefix := strings.ToUpper(p.Name) + " · "

	if strings.HasPrefix(label, prefix) {
		return label
	}

	return prefix + label
}
