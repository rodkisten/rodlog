package rodlog

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/mattn/go-runewidth"
)

// Git records are deliberately anchored to Git/GitHub CLI's human output.
// Machine output, arbitrary remote messages and terminal controls stay raw.
var gitProgressPattern = regexp.MustCompile(`^(?:remote: )?(Counting objects|Compressing objects|Receiving objects|Resolving deltas|Writing objects|Unpacking objects|Updating files|Checking out files):\s*([0-9]{1,3})%\s*\(([0-9]+)/([0-9]+)\)`)
var gitRefPattern = regexp.MustCompile(`^\s*([*+! =-]?)\s*(\[(?:new branch|new tag|deleted|up to date|rejected|remote rejected)\]|[[:xdigit:]]{4,}\.{2,3}[[:xdigit:]]{4,})\s+\S+\s+->\s+\S+`)
var gitInfoPattern = regexp.MustCompile(`^(?:From |To )(?:https?://|ssh://|git@|/|\./|<fixture>)\S+\s*$|^(?:remote: )?(?:Enumerating objects|Total [0-9]+ \(delta|Counting objects|Compressing objects|Receiving objects|Resolving deltas|Writing objects|Unpacking objects):?\s*[0-9]`)
var gitUpdatePattern = regexp.MustCompile(`^Updating [[:xdigit:]]{4,}\.\.[[:xdigit:]]{4,}$`)
var gitChangePattern = regexp.MustCompile(`^\s*[0-9]+ files? changed(?:, .*)?$`)
var githubSuccessPattern = regexp.MustCompile(`^(?:✓|✔) (?:Created pull request|Merged pull request|Closed pull request|Reopened pull request|Created issue|Closed issue|Created release|Logged in as|Switched active account|Triggered workflow|Created repository)\b`)
var githubErrorPattern = regexp.MustCompile(`^(?:gh: |GraphQL: |HTTP [45][0-9]{2}\b|failed to (?:create|merge|close|fetch|run|watch) (?:pull request|issue|workflow|release))`)

type gitTerminalEvent struct {
	label, kind             string
	role                    SemanticRole
	current, total, percent int
}

func parseGitTerminalEvent(line string) (gitTerminalEvent, bool) {
	line = strings.TrimRight(line, " \t\r\n")
	if m := gitProgressPattern.FindStringSubmatch(line); m != nil {
		p, errP := strconv.Atoi(m[2])
		n, errN := strconv.Atoi(m[3])
		total, errT := strconv.Atoi(m[4])
		if errP == nil && errN == nil && errT == nil && p <= 100 && total > 0 && n <= total {
			return gitTerminalEvent{label: strings.TrimSuffix(strings.TrimSuffix(m[1], " objects"), " deltas"), kind: "progress", role: RoleInfo, current: n, total: total, percent: p}, true
		}
	}
	if m := gitRefPattern.FindStringSubmatch(line); m != nil {
		role := RoleInfo
		if m[1] == "!" || strings.Contains(m[2], "rejected") {
			role = RoleError
		} else if m[1] == "*" {
			role = RoleSuccess
		} else if m[1] == "+" || m[1] == "-" {
			role = RoleWarning
		}
		return gitTerminalEvent{label: m[2], kind: "ref", role: role}, true
	}
	switch {
	case githubSuccessPattern.MatchString(line):
		return gitTerminalEvent{kind: "github", role: RoleSuccess, label: "Completed"}, true
	case githubErrorPattern.MatchString(line):
		return gitTerminalEvent{kind: "github", role: RoleError, label: "Error"}, true
	case line == "Already up to date." || line == "Already up-to-date.":
		return gitTerminalEvent{kind: "outcome", role: RoleSuccess, label: "Up to date"}, true
	case line == "Fast-forward":
		return gitTerminalEvent{kind: "outcome", role: RoleSuccess, label: "Fast-forward"}, true
	case strings.HasPrefix(line, "Merge made by the "):
		return gitTerminalEvent{kind: "outcome", role: RoleSuccess, label: "Merged"}, true
	case strings.HasPrefix(line, "Successfully rebased and updated "):
		return gitTerminalEvent{kind: "outcome", role: RoleSuccess, label: "Rebased"}, true
	case strings.HasPrefix(line, "CONFLICT (") || strings.HasPrefix(line, "Automatic merge failed;"):
		return gitTerminalEvent{kind: "outcome", role: RoleError, label: "Conflict"}, true
	case strings.HasPrefix(line, "fatal: ") || strings.HasPrefix(line, "error: failed to push some refs"):
		return gitTerminalEvent{kind: "error", role: RoleError, label: "Error"}, true
	case gitInfoPattern.MatchString(line) || gitUpdatePattern.MatchString(line) || gitChangePattern.MatchString(line):
		return gitTerminalEvent{kind: "info", role: RoleInfo}, true
	case strings.HasPrefix(line, "On branch ") || line == "nothing to commit, working tree clean":
		return gitTerminalEvent{kind: "status", role: RoleInfo, label: strings.TrimPrefix(line, "On branch ")}, true
	}
	return gitTerminalEvent{}, false
}

// Observe records independently of PTY read sizes. CR progress updates are
// sampled without buffering or delaying the real terminal output.
type gitTerminalSummary struct {
	line                 []byte
	opaque               bool
	seen, github, failed bool
	refs, newRefs        int
	stages               []gitTerminalEvent
	outcome              string
	branch               string
}

func (g *gitTerminalSummary) observe(data []byte) {
	for _, b := range data {
		if b == '\r' || b == '\n' {
			if !g.opaque && len(g.line) > 0 && plainTerminalText(g.line) {
				if event, ok := parseGitTerminalEvent(string(g.line)); ok {
					g.record(event)
				}
			}
			g.line = g.line[:0]
			g.opaque = false
			continue
		}
		if b < 32 && b != '\t' || b == 127 || len(g.line) >= 8192 {
			g.opaque = true
		}
		if !g.opaque {
			g.line = append(g.line, b)
		}
	}
}

func (g *gitTerminalSummary) record(event gitTerminalEvent) {
	switch event.kind {
	case "progress":
		g.seen = true
		for i := range g.stages {
			if g.stages[i].label == event.label {
				g.stages[i] = event
				return
			}
		}
		g.stages = append(g.stages, event)
	case "ref":
		g.seen = true
		g.refs++
		if event.label == "[new branch]" || event.label == "[new tag]" {
			g.newRefs++
		}
	case "outcome":
		g.seen = true
		g.outcome = event.label
	case "github":
		g.seen, g.github = true, true
		g.outcome = event.label
	case "error":
		// A generic fatal line alone is insufficient evidence of Git.
	case "info":
		g.seen = true
	case "status":
		g.seen = true
		if event.label == "nothing to commit, working tree clean" {
			g.outcome = "Working tree clean"
		} else {
			g.branch = event.label
		}
	}
	if event.role == RoleError {
		g.failed = true
	}
}

// A compact, bounded summary supplements live native output. It never
// rewrites terminal history or invents transfer completion.
func (g *gitTerminalSummary) render(width int, colors SemanticColors) string {
	if !g.seen || width < 24 {
		return ""
	}
	var out strings.Builder
	write := func(text string, role SemanticRole) {
		// Counts may be large: wrap rather than hide their values.
		for runewidth.StringWidth(text) > width {
			part := runewidth.Truncate(text, width, "")
			out.WriteString("\x1b[" + colors.Style(role) + "m" + part + "\x1b[0m\r\n")
			text = text[len(part):]
		}
		out.WriteString("\x1b[" + colors.Style(role) + "m" + text + "\x1b[0m\r\n")
	}
	title := "Git"
	if g.github {
		title = "GitHub CLI"
	}
	write("⟮ "+title+" ⟯ ┈┈┈", RoleInfo)
	if g.branch != "" {
		write("└─ ⎇ "+g.branch, RoleInfo)
	}
	for _, stage := range g.stages {
		write(fmt.Sprintf("%s %d/%d", stage.label, stage.current, stage.total), RoleInfo)
		barWidth := min(20, width-7)
		filled := barWidth * stage.percent / 100
		write(fmt.Sprintf("%s%s %3d%%", strings.Repeat("█", filled), strings.Repeat("░", barWidth-filled), stage.percent), RoleInfo)
	}
	if g.refs > 0 {
		write(fmt.Sprintf("Refs: %d · new: %d", g.refs, g.newRefs), RoleInfo)
	}
	if g.failed {
		write("⟮ × FAIL ⟯ Errors reported", RoleError)
	} else if g.outcome != "" {
		write("⟮ ✓ OK ⟯ "+g.outcome, RoleSuccess)
	}
	return out.String()
}
