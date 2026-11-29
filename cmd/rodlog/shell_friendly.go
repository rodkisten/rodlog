package main

import (
	"strings"

	"github.com/rodkisten/rodlog/diagnostics"
)

func friendlyShellError(d diagnostics.Diagnostic) (title, explanation, advice string) {
	msg := strings.ToLower(d.Message)
	switch {
	case strings.Contains(msg, "readonly variable"), strings.Contains(msg, "read-only variable"):
		if d.Shell == "zsh" && strings.HasSuffix(msg, ": status") {
			return "READ-ONLY VARIABLE", "Zsh reserves status for the last exit code.", "Use a different name, such as exit_code."
		}
		return "READ-ONLY VARIABLE", "This variable cannot be reassigned.", "Change its initial value or use a new variable."
	case strings.Contains(msg, "unexpected eof"), strings.Contains(msg, "unexpected end of file"):
		return "SYNTAX ERROR", "The script ended before a construct was closed.", "Look for a missing quote, fi, done, closing brace or parenthesis."
	case strings.Contains(msg, "not a valid identifier"):
		return "INVALID VARIABLE NAME", "This name is not valid in the shell.", "Start the name with a letter or underscore; use letters, digits and underscores."
	case strings.Contains(msg, "integer expression expected"):
		return "EXPECTED A NUMBER", "A numeric comparison received a non-integer value.", "Validate the input or use a string comparison instead."
	case strings.Contains(msg, "bad array subscript"):
		return "INVALID ARRAY INDEX", "The array index is not valid.", "Check the array bounds and the shell's indexing rules."
	case strings.Contains(msg, "no such file or directory"):
		return "PATH NOT FOUND", "The requested file or directory could not be found.", "Check the spelling and current directory with pwd and ls."
	case strings.Contains(msg, "not a directory"):
		return "INVALID DIRECTORY", "Part of the path is not a directory.", "Choose a destination whose parent is an existing directory."
	}
	switch d.Code {
	case "SH_SYNTAX":
		return "SYNTAX ERROR", "The shell could not understand this part of the script.", ""
	case "SH_UNKNOWN_SUBCOMMAND":
		return "UNKNOWN SUBCOMMAND", "The tool could not find that subcommand. Check for a typo.", ""
	case "SH_UNKNOWN_OPTION":
		return "UNKNOWN OPTION", "This command does not recognize the option.", ""
	case "SH_COMMAND_NOT_FOUND":
		return "COMMAND NOT FOUND", "The shell could not find this command.", ""
	case "SH_UNBOUND_VARIABLE":
		return "MISSING VARIABLE", "A variable was used before it was initialized.", "Set the variable first, or provide a default with ${NAME:-default}."
	case "SH_DIVISION_BY_ZERO":
		return "DIVISION BY ZERO", "The divisor evaluated to zero.", "Check the divisor before performing the calculation."
	case "SH_BAD_FILE_DESCRIPTOR":
		return "INVALID REDIRECTION", "The requested file descriptor is not open.", "Open the descriptor first or use stdout (1) or stderr (2), as appropriate."
	case "SH_BAD_SUBSTITUTION":
		return "INVALID EXPANSION", "This variable expansion is not supported by the selected shell.", "Use compatible parameter expansion or select the intended shell."
	case "SH_PERMISSION_DENIED":
		return "PERMISSION DENIED", "The shell could not access or execute the target.", "Check its permissions and whether it is an executable file."
	case "SH_SILENT_FAILURE":
		return "COMMAND FAILED", "The command returned a failure status without explaining why.", ""
	default:
		return "SHELL ERROR", "", ""
	}
}
