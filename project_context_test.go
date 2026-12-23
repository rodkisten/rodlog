package rodlog

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func projectTestGit(
	t *testing.T,
	dir string,
	args ...string,
) {
	t.Helper()

	command := append([]string{"-C", dir}, args...)

	out, err := exec.Command("git", command...).CombinedOutput()

	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestProjectColorStable(t *testing.T) {
	first := ProjectColor("jardim")

	if first == "" || first != ProjectColor("jardim") {
		t.Fatal("unstable project color")
	}
}

func TestProjectConfiguredRoot(t *testing.T) {
	root := t.TempDir()

	dir := filepath.Join(
		root,
		"mosaico",
		"apps",
		"studio",
	)

	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}

	context := ResolveProjectContext(
		dir,
		ProjectConfig{Roots: []string{root}},
		nil,
	)

	if context.Name != "mosaico" {
		t.Fatalf("unexpected context: %+v", context)
	}

	if context.StepLabel("BUILD") != "MOSAICO · BUILD" {
		t.Fatal("incorrect step prefix")
	}
}

func TestProjectOutsideRoot(t *testing.T) {
	context := ResolveProjectContext(
		t.TempDir(),
		ProjectConfig{
			Roots: []string{t.TempDir()},
		},
		nil,
	)

	if context.Name != "" {
		t.Fatalf("unexpected project: %+v", context)
	}
}

func TestProjectGitWorktree(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "orb")
	worktree := filepath.Join(root, "feature-worktree")

	if err := os.MkdirAll(repo, 0755); err != nil {
		t.Fatal(err)
	}

	projectTestGit(t, repo, "init")

	projectTestGit(
		t, repo,
		"-c", "user.name=Rod Costa",
		"-c", "user.email=test@example.invalid",
		"commit", "--allow-empty", "-m", "initial",
	)

	projectTestGit(
		t, repo,
		"worktree", "add", "--detach", worktree,
	)

	context := ResolveProjectContext(
		worktree,
		ProjectConfig{},
		nil,
	)

	if context.Name != "orb" {
		t.Fatalf("unexpected worktree: %+v", context)
	}
}

func TestProjectOverride(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "userscripts-cf")

	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}

	context := ResolveProjectContext(
		dir,
		ProjectConfig{Roots: []string{root}},
		map[string]ProjectOverride{
			"userscripts-cf": {
				Label: "X3",
				Color: "#DB2777",
			},
		},
	)

	if context.Name != "X3" ||
		context.Color != "#DB2777" {
		t.Fatalf("unexpected override: %+v", context)
	}
}

func TestProjectPrefixIdempotent(t *testing.T) {
	context := ProjectContext{Name: "orb"}

	label := context.StepLabel("BUILD")

	if context.StepLabel(label) != label {
		t.Fatal("duplicated project prefix")
	}
}
