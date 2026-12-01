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

var quotedCommand = regexp.MustCompile(`(?i)(?:unknown )?command ["'\x60]([^"'\x60]+)["'\x60](?: not found)?`)

var bashLocation = regexp.MustCompile(`^(.+): line ([0-9]+): (.*)$`)
var shellLocation = regexp.MustCompile(`^(.+):([0-9]+):[ ]*(.*)$`)
var posixLocation = regexp.MustCompile(`^(.+): ([0-9]+):[ ]*(.*)$`)

type errorRule struct {
	code       string
	suggestion string
	match      func(rawMsg, lowerMsg string, exitCode int) bool
}

func containsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

var diagnosticRules = []errorRule{
	// 1. Funções, Subcomandos e Comandos
	{
		code:       "SH_MISSING_FUNCTION",
		suggestion: "Inspect registered hooks and autoload paths; remove stale hooks or restore the function.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "function definition file not found", "no such function", "unknown function")
		},
	},
	{
		code:       "SH_UNKNOWN_SUBCOMMAND",
		suggestion: "Check the subcommand spelling or run the tool with --help.",
		match: func(raw, _ string, _ int) bool {
			return UnknownSubcommand(raw) != ""
		},
	},
	{
		code:       "SH_COMMAND_NOT_FOUND",
		suggestion: "Check the command spelling, PATH, and whether the dependency is installed.",
		match: func(raw, lower string, _ int) bool {
			return containsAny(lower, "command not found", ": not found", "unknown command") ||
				quotedCommand.MatchString(raw)
		},
	},

	// 2. Opções e Argumentos
	{
		code:       "SH_UNKNOWN_OPTION",
		suggestion: "Check the options supported by this command.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower,
				"unknown option", "unrecognized option", "invalid option",
				"illegal option", "unknown flag", "bad option", "option requires an argument",
			)
		},
	},
	{
		code:       "SH_ARGUMENT_LIST_TOO_LONG",
		suggestion: "Reduce the number of expanded arguments using find, xargs, or a loop.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "argument list too long")
		},
	},
	{
		code:       "SH_TEST_EXPRESSION",
		suggestion: "Quote variables inside [ ] or [[ ]] and check test operators and closing brackets.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower,
				"too many arguments", "binary operator expected", "unary operator expected",
				"missing `]'", "missing ']'", "integer expression expected", "bad number",
				"conditional binary operator expected",
			)
		},
	},

	// 3. Sintaxe, Variáveis e Expansões
	{
		code:       "SH_UNEXPECTED_EOF",
		suggestion: "Check for unclosed quotes, subshells, loops (do/done), or conditionals (if/fi, case/esac).",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower,
				"unexpected end of file", "unexpected eof", "unmatched",
				"closing quote", "no closing",
			)
		},
	},
	{
		code:       "SH_SYNTAX",
		suggestion: "Run the selected shell with -n and inspect nearby quotes, delimiters and keywords.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "syntax error", "parse error", "unexpected token")
		},
	},
	{
		code:       "SH_UNBOUND_VARIABLE",
		suggestion: "Check the variable spelling and initialization before expansion.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "unbound variable", "parameter not set", "parameter null or not set")
		},
	},
	{
		code:       "SH_READONLY_VARIABLE",
		suggestion: "Avoid reassigning or unsetting variables marked as readonly or constants.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "readonly variable", "read-only variable", "is read only", "cannot unset")
		},
	},
	{
		code:       "SH_BAD_SUBSTITUTION",
		suggestion: "Check whether this expansion is supported by the selected shell.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "bad substitution", "invalid variable name", "not a valid identifier")
		},
	},
	{
		code:       "SH_ARRAY_BOUNDS",
		suggestion: "Verify array indexing (0-based in Bash/POSIX, 1-based in Zsh/Fish) and bounds.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "bad array subscript", "index out of bounds", "subscript out of range")
		},
	},
	{
		code:       "SH_DIVISION_BY_ZERO",
		suggestion: "Check that the divisor is nonzero before arithmetic expansion.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "division by 0", "division by zero", "divide by zero")
		},
	},
	{
		code:       "SH_HISTORY_EXPANSION",
		suggestion: "Escape '!' with single quotes or disable history expansion (set +H).",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "event not found")
		},
	},

	// 4. Arquivos, Diretórios, Permissões e Execução
	{
		code:       "SH_FILE_NOT_FOUND",
		suggestion: "Check the path, current working directory, and whether the file or its parent directory exists.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "no such file or directory", "cannot open", "cannot stat", "cannot access")
		},
	},
	{
		code:       "SH_IS_A_DIRECTORY",
		suggestion: "Provide a file path instead of a directory, or use a directory-capable command.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "is a directory")
		},
	},
	{
		code:       "SH_NOT_A_DIRECTORY",
		suggestion: "Ensure all intermediate path components are directories rather than regular files.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "not a directory")
		},
	},
	{
		code:       "SH_PERMISSION_DENIED",
		suggestion: "Inspect file permissions, ownership and the intended execution method.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "permission denied", "operation not permitted")
		},
	},
	{
		code:       "SH_EXEC_FORMAT_ERROR",
		suggestion: "Verify binary architecture compatibility and ensure scripts start with a valid #! shebang.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "exec format error", "cannot execute binary file")
		},
	},
	{
		code:       "SH_TEXT_FILE_BUSY",
		suggestion: "Wait for the running executable to finish or stop processes using the file before modifying it.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "text file busy")
		},
	},
	{
		code:       "SH_SYMLINK_LOOP",
		suggestion: "Inspect symbolic links along the path for circular references.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "too many levels of symbolic links")
		},
	},
	{
		code:       "SH_READONLY_FILESYSTEM",
		suggestion: "Check mount options or write to a writable directory such as /tmp.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "read-only file system")
		},
	},
	{
		code:       "SH_NO_SPACE_LEFT",
		suggestion: "Free up disk space or inodes on the target filesystem.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "no space left on device", "disk quota exceeded")
		},
	},

	// 5. Descritores, Pipes, Redirecionamento e Limites de Recursos
	{
		code:       "SH_BAD_FILE_DESCRIPTOR",
		suggestion: "Check that the descriptor is open and the redirection is valid.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "bad file descriptor", "file descriptor out of range")
		},
	},
	{
		code:       "SH_AMBIGUOUS_REDIRECT",
		suggestion: "Quote the redirection target or ensure it expands to a single filename.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "ambiguous redirect")
		},
	},
	{
		code:       "SH_NOCLOBBER",
		suggestion: "Use '>|' to force overwriting or remove the destination file first.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "cannot overwrite existing file", "file exists")
		},
	},
	{
		code:       "SH_BROKEN_PIPE",
		suggestion: "Verify whether downstream pipeline commands exited early or closed stdin.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "broken pipe")
		},
	},
	{
		code:       "SH_TOO_MANY_OPEN_FILES",
		suggestion: "Close unused file descriptors or raise the open file limit with ulimit -n.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "too many open files")
		},
	},
	{
		code:       "SH_RESOURCE_UNAVAILABLE",
		suggestion: "Check process limits (ulimit -u) or system memory availability.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "resource temporarily unavailable", "cannot fork")
		},
	},

	// 6. Builtins de Navegação e Job Control
	{
		code:       "SH_NO_JOB_CONTROL",
		suggestion: "Enable monitor mode (set -m) or avoid fg/bg/jobs in non-interactive shells.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "no job control", "no such job")
		},
	},
	{
		code:       "SH_MISSING_HOME",
		suggestion: "Set the HOME environment variable or specify an explicit target directory for cd.",
		match: func(_, lower string, _ int) bool {
			return containsAny(lower, "home not set")
		},
	},

	// 7. Fallbacks baseados em Exit Code padrão (POSIX / Bash)
	{
		code:       "SH_CANNOT_EXECUTE",
		suggestion: "Check executable permissions (+x) and file format for the target command.",
		match: func(_, _ string, exitCode int) bool {
			return exitCode == 126
		},
	},
	{
		code:       "SH_COMMAND_NOT_FOUND",
		suggestion: "Check the command spelling, PATH, and whether the dependency is installed.",
		match: func(_, _ string, exitCode int) bool {
			return exitCode == 127
		},
	},
	{
		code:       "SH_SIGINT",
		suggestion: "Process was interrupted (SIGINT / Ctrl+C).",
		match: func(_, _ string, exitCode int) bool {
			return exitCode == 130
		},
	},
	{
		code:       "SH_SIGABRT",
		suggestion: "Process aborted itself (SIGABRT), often due to an assertion failure or memory corruption.",
		match: func(_, _ string, exitCode int) bool {
			return exitCode == 134
		},
	},
	{
		code:       "SH_SIGKILL_POSSIBLE",
		suggestion: "Check for SIGKILL, memory limits, OOM events or an explicit termination.",
		match: func(_, lower string, exitCode int) bool {
			return exitCode == 137 || lower == "killed"
		},
	},
	{
		code:       "SH_SIGSEGV",
		suggestion: "Process crashed with a segmentation fault (SIGSEGV).",
		match: func(_, lower string, exitCode int) bool {
			return exitCode == 139 || containsAny(lower, "segmentation fault")
		},
	},
	{
		code:       "SH_SIGTERM",
		suggestion: "Process was terminated by SIGTERM.",
		match: func(_, lower string, exitCode int) bool {
			return exitCode == 143 || lower == "terminated"
		},
	},
	{
		code:       "SH_SIGNAL_EXIT",
		suggestion: "Process was terminated by an external OS signal (128 + signal number).",
		match: func(_, _ string, exitCode int) bool {
			return exitCode > 128 && exitCode < 165
		},
	},
}

// Analyze parses a single stderr line without executing commands or reading files.
// Unknown locations remain unset rather than being guessed.
func Analyze(shell, stderr string, exitCode int) Diagnostic {
	d := Diagnostic{
		Shell:    shell,
		Code:     "SH_UNKNOWN",
		Message:  strings.TrimSpace(stderr),
		ExitCode: exitCode,
	}

	for _, pattern := range []*regexp.Regexp{bashLocation, shellLocation, posixLocation} {
		if m := pattern.FindStringSubmatch(d.Message); m != nil {
			d.File = m[1]
			d.Line, _ = strconv.Atoi(m[2])
			d.Message = strings.TrimSpace(m[3])
			break
		}
	}

	msg := strings.ToLower(d.Message)

	for _, rule := range diagnosticRules {
		if rule.match(d.Message, msg, exitCode) {
			d.Code = rule.code
			d.Suggestion = rule.suggestion
			return d
		}
	}

	if msg == "" && exitCode != 0 {
		d.Code = "SH_SILENT_FAILURE"
		d.Message = "Command returned a nonzero status without stderr."
		d.Suggestion = "Inspect the exit status and pipeline stages."
	}

	return d
}
