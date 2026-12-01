// Package diagnostics provides standalone, opt-in shell error analysis.
package diagnostics

import (
	"regexp"
	"strconv"
	"strings"
)

type Diagnostic struct {
	Shell      string `json:"shell"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	File       string `json:"file,omitempty"`
	Line       int    `json:"line,omitempty"`
	ExitCode   int    `json:"exitCode"`
	Suggestion string `json:"suggestion,omitempty"`
}

var quotedCommand = regexp.MustCompile(`(?i)command ["\x27]([^"\x27]+)["\x27] not found`)

var bashLocation = regexp.MustCompile(`^(.+): line ([0-9]+): (.*)$`)
var shellLocation = regexp.MustCompile(`^(.+):([0-9]+):[ ]*(.*)$`)
var posixLocation = regexp.MustCompile(`^(.+): ([0-9]+):[ ]*(.*)$`)

// Analyze parses a single stderr line without executing commands or reading files.
// Unknown locations remain unset rather than being guessed.
func Analyze(shell, stderr string, exitCode int) Diagnostic {
	d := Diagnostic{Shell: shell, Code: "SH_UNKNOWN", Message: strings.TrimSpace(stderr), ExitCode: exitCode}
	for _, pattern := range []*regexp.Regexp{bashLocation, shellLocation, posixLocation} {
		if m := pattern.FindStringSubmatch(d.Message); m != nil {
			d.File = m[1]
			d.Line, _ = strconv.Atoi(m[2])
			d.Message = m[3]
			break
		}
	}
	msg := strings.ToLower(d.Message)
	switch {
	case strings.Contains(msg, "function definition file not found"):
		d.Code = "SH_MISSING_FUNCTION"
		d.Suggestion = "Inspect registered hooks and autoload paths; remove stale hooks or restore the function."
	case UnknownSubcommand(d.Message) != "":
		d.Code = "SH_UNKNOWN_SUBCOMMAND"
		d.Suggestion = "Check the subcommand spelling or run the tool with --help."
	case strings.Contains(msg, "command not found"), strings.Contains(msg, ": not found"):
		d.Code = "SH_COMMAND_NOT_FOUND"
		d.Suggestion = "Check the command spelling, PATH, and whether the dependency is installed."
	case strings.Contains(msg, "unknown option"), strings.Contains(msg, "unrecognized option"), strings.Contains(msg, "invalid option"), strings.Contains(msg, "illegal option"), strings.Contains(msg, "unknown flag"), strings.Contains(msg, "bad option"):
		d.Code = "SH_UNKNOWN_OPTION"
		d.Suggestion = "Check the options supported by this command."
	case strings.Contains(msg, "no such file or directory"):
		d.Code = "SH_FILE_NOT_FOUND"
		d.Suggestion = "Check the path, current working directory, and whether the file or its parent directory exists."
	case strings.Contains(msg, "permission denied"):
		d.Code = "SH_PERMISSION_DENIED"
		d.Suggestion = "Inspect file permissions, ownership and the intended execution method."
	case strings.Contains(msg, "unbound variable"), strings.Contains(msg, "parameter not set"):
		d.Code = "SH_UNBOUND_VARIABLE"
		d.Suggestion = "Check the variable spelling and initialization before expansion."
	case strings.Contains(msg, "bad substitution"):
		d.Code = "SH_BAD_SUBSTITUTION"
		d.Suggestion = "Check whether this expansion is supported by the selected shell."
	case strings.Contains(msg, "syntax error"), strings.Contains(msg, "parse error"):
		d.Code = "SH_SYNTAX"
		d.Suggestion = "Run the selected shell with -n and inspect nearby quotes, delimiters and keywords."
	case strings.Contains(msg, "division by 0"), strings.Contains(msg, "division by zero"):
		d.Code = "SH_DIVISION_BY_ZERO"
		d.Suggestion = "Check that the divisor is nonzero before arithmetic expansion."
	case strings.Contains(msg, "bad file descriptor"):
		d.Code = "SH_BAD_FILE_DESCRIPTOR"
		d.Suggestion = "Check that the descriptor is open and the redirection is valid."
	case exitCode == 137:
		d.Code = "SH_SIGKILL_POSSIBLE"
		d.Suggestion = "Check for SIGKILL, memory limits, OOM events or an explicit termination."
	case msg == "" && exitCode != 0:
		d.Code = "SH_SILENT_FAILURE"
		d.Message = "Command returned a nonzero status without stderr."
		d.Suggestion = "Inspect the exit status and pipeline stages."
	}
	return d
}
