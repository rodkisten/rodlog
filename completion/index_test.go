package completion

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixture = "#compdef git\n_arguments '--help[help]' '--verbose[verbose]'\n"

func TestParse(t *testing.T) {
	entry, err := Parse(strings.NewReader(fixture))
	if err != nil || len(entry.Commands) != 1 || len(entry.Flags) != 2 || entry.Flags[0] != "--help" {
		t.Fatalf("entry=%+v err=%v", entry, err)
	}
}

func TestBuildPrecedence(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	for _, item := range []struct{ dir, content string }{{a, fixture}, {b, "#compdef git\n--other\n"}} {
		if err := os.WriteFile(filepath.Join(item.dir, "_git"), []byte(item.content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	index, err := Build(context.Background(), []string{a, b}, DefaultConfig())
	if err != nil || len(index["git"]) != 2 {
		t.Fatalf("index=%v err=%v", index, err)
	}
}

func TestBuildAutoloadFallback(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "_git"), []byte("_arguments '--help[help]'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	index, err := Build(context.Background(), []string{dir}, DefaultConfig())
	if err != nil || len(index["git"]) != 1 || index["git"][0] != "--help" {
		t.Fatalf("index=%v err=%v", index, err)
	}
}

func TestBuildCommandWithoutFlags(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "_git"), []byte("#compdef git\n_git_dispatch\n"), 0600); err != nil {
		t.Fatal(err)
	}
	index, err := Build(context.Background(), []string{dir}, DefaultConfig())
	if err != nil || index["git"] == nil {
		t.Fatalf("missing command: index=%v err=%v", index, err)
	}
}

func BenchmarkParse(b *testing.B) {
	source := fixture + strings.Repeat("_arguments '--verbose[verbose]'\n", 200)
	b.ReportAllocs()
	b.SetBytes(int64(len(source)))
	for i := 0; i < b.N; i++ {
		if _, err := Parse(strings.NewReader(source)); err != nil {
			b.Fatal(err)
		}
	}
}
