package rodlog

import (
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
)

func TestGitTerminalCapturedPull(t *testing.T) {
	data, err := os.ReadFile("fixtures/git-pull.log")
	if err != nil {
		t.Fatal(err)
	}
	var g gitTerminalSummary
	for _, b := range data {
		g.observe([]byte{b})
	}
	if g.refs != 2 || g.newRefs != 1 || g.outcome != "Fast-forward" || len(g.stages) != 1 || g.stages[0].current != 5 {
		t.Fatalf("unexpected Git records: %+v", g)
	}
	for _, width := range []int{24, 32, 42, 80} {
		got := ansi.Strip(g.render(width, SemanticColors{}))
		if !strings.Contains(got, "Counting 5/5") || !strings.Contains(got, "100%") || !strings.Contains(got, "Fast-forward") {
			t.Fatalf("missing summary: %q", got)
		}
		for _, line := range strings.Split(got, "\r\n") {
			if runewidth.StringWidth(line) > width {
				t.Fatalf("width %d exceeded: %q", width, line)
			}
		}
	}
}

func TestGitTerminalSemanticRecords(t *testing.T) {
	for _, tc := range []struct {
		line, kind string
		role SemanticRole
	}{
		{"Receiving objects:  40% (2/5), 71.46 KiB", "progress", RoleInfo},
		{" * [new branch] feature -> origin/feature", "ref", RoleSuccess},
		{" ! [rejected] main -> main (non-fast-forward)", "ref", RoleError},
		{" + abc1234...def5678 main -> origin/main (forced update)", "ref", RoleWarning},
		{"CONFLICT (content): Merge conflict in README", "outcome", RoleError},
		{"Already up to date.", "outcome", RoleSuccess},
		{"Successfully rebased and updated refs/heads/main.", "outcome", RoleSuccess},
		{"✓ Created pull request #12", "github", RoleSuccess},
		{"gh: HTTP 403: forbidden", "github", RoleError},
	} {
		event, ok := parseGitTerminalEvent(tc.line)
		if !ok || event.kind != tc.kind || event.role != tc.role {
			t.Fatalf("parse %q: %+v", tc.line, event)
		}
		line := tc.line + "\r\n"
		got := highlightTerminalLine(line, SemanticColors{})
		if got == line || ansi.Strip(got) != line {
			t.Fatalf("not lossless: %q", got)
		}
	}
	for _, line := range []string{"ordinary output", "{\"status\":\"ok\"}", "remote: arbitrary text", "Receiving objects: 101% (2/5)"} {
		if event, ok := parseGitTerminalEvent(line); ok && event.kind == "progress" {
			t.Fatalf("invalid progress: %+v", event)
		}
	}
}

func TestGitTerminalSummaryAcrossChunks(t *testing.T) {
	s := TerminalStream{Marker: "git-test", Width: func() int { return 32 }}
	begin := "\x1b]777;rodlog;git-test;begin\x07"
	end := "\x1b]777;rodlog;git-test;end\x07"
	input := "Receiving objects:  40% (2/5)\rReceiving objects: 100% (5/5)\r\n * [new branch] test -> origin/test\r\nunknown bytes\r\n"
	var out strings.Builder
	for _, b := range []byte(begin + input) {
		out.Write(s.TransformChunk([]byte{b}))
	}
	if ansi.Strip(out.String()) != input {
		t.Fatalf("live output changed: %q", out.String())
	}
	summary := ansi.Strip(string(s.TransformChunk([]byte(end))))
	if !strings.Contains(summary, "Receiving 5/5") || !strings.Contains(summary, "Refs: 1 · new: 1") {
		t.Fatalf("missing summary: %q", summary)
	}
	if got := string(s.TransformChunk([]byte(begin + "unknown\r\n" + end))); got != "unknown\r\n" {
		t.Fatalf("summary leaked into next command: %q", got)
	}
}

func TestGitTerminalBranchTree(t *testing.T) {
	var g gitTerminalSummary
	g.observe([]byte("On branch main\r\nnothing to commit, working tree clean\r\n"))
	got := ansi.Strip(g.render(32, SemanticColors{}))
	for _, want := range []string{"⟮ Git ⟯", "└─ ⎇ main", "✓ OK", "Working tree clean"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q: %q", want, got)
		}
	}
}

func TestGitTerminalRawMode(t *testing.T) {
	s := TerminalStream{Marker: "git-test", NoColor: true}
	input := "Already up to date.\r\n"
	got := s.TransformChunk([]byte("\x1b]777;rodlog;git-test;begin\x07" + input + "\x1b]777;rodlog;git-test;end\x07"))
	if string(got) != input {
		t.Fatalf("raw output changed: %q", got)
	}
}
