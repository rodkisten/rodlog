package rodlog

import (
	"regexp"
	"strings"
)

// Terminal output must stay byte-for-byte equivalent after stripping added SGR.
// Match each line independently: descendants can interleave output from tools.
var terminalSemanticRules = append([]highlightRule{
	{expression: regexp.MustCompile("^ok[\\t ]+\\S+[\\t ]+([0-9]+(?:\\.[0-9]+)?s|\\(cached\\))[\\t \\r\\n]*$"), color: RoleSuccess, priority: 30},
	{expression: regexp.MustCompile("^FAIL(?:[\\t ]+\\S+.*)?[\\r\\n]*$"), color: RoleError, priority: 30},
	{expression: regexp.MustCompile("^PASS[\\r\\n]*$"), color: RoleSuccess, priority: 30},
	{expression: regexp.MustCompile("^\\?[\\t ]+\\S+[\\t ]+\\[no test files\\][\\r\\n]*$"), color: RoleMuted, priority: 30},
	{expression: regexp.MustCompile("^\\s*(?:modified|deleted|renamed|new file|unmerged):[^\\r\\n]+"), color: RoleWarning, priority: 30},
	{expression: regexp.MustCompile("^On branch [^\\r\\n]+"), color: RoleInfo, priority: 30},
	{expression: regexp.MustCompile("^nothing to commit, working tree clean"), color: RoleSuccess, priority: 30},
	{expression: regexp.MustCompile("^\\s*Changes (?:not staged for commit|to be committed):"), color: RoleInfo, priority: 30},
	{expression: regexp.MustCompile("^Untracked files:"), color: RoleWarning, priority: 30},
}, diagnosticRules...)

func highlightTerminalLine(line string, colors SemanticColors) string {
	body := strings.TrimRight(line, "\r\n")
	if event, ok := parseGitTerminalEvent(body); ok && event.kind != "status" && event.kind != "error" {
		return "\x1b[" + colors.Style(event.role) + "m" + body + "\x1b[0m" + line[len(body):]
	}
	return highlightWithRules(body, colors, terminalSemanticRules) + line[len(body):]
}
