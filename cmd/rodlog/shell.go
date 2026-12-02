package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"

	"github.com/rodkisten/rodlog/diagnostics"
)

// runShell exposes opt-in diagnostics without changing the default log pipeline.
func runShell(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "kitchen-sink" {
		return runKitchenSink(args[1:], stdout, stderr)
	}
	if len(args) == 2 && args[0] == "recover-preview" {
		choices := recoveryBufferChoices(args[1])
		if choices == nil { choices = []string{} }
		if err := json.NewEncoder(stdout).Encode(choices); err != nil { return 1 }
		return 0
	}
	if len(args) == 2 && args[0] == "recover-explain" {
		return runRecoveryExplain(args[1], stdout)
	}
	if len(args) == 2 && args[0] == "recover-check" {
		return recoveryCheck(args[1])
	}
	if len(args) == 2 && args[0] == "recover-buffer" {
		return runRecoveryBuffer(args[1], stdout, stderr)
	}
	if len(args) == 3 && args[0] == "recover-select" {
		return runRecoverySelect(args[1], args[2], stdout, stderr)
	}
	if len(args) == 3 && args[0] == "recover-choices" {
		return runRecoveryChoices(args[1], args[2], stdout, stderr)
	}
	if len(args) == 2 && args[0] == "choices" {
		return runCachedChoices(args[1], stdout, stderr)
	}
	if len(args) == 2 && args[0] == "help-cache" {
		return runHelpCache(args[1], stdin, stdout, stderr)
	}
	if len(args) == 2 && args[0] == "help-choices" {
		return runHelpChoices(args[1], stdin, stdout, stderr)
	}
	if len(args) > 0 && args[0] == "completion-suggest" {
		return runCompletionSuggest(args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "completion-index" {
		return runCompletionIndex(args[1:], stdout, stderr)
	}
	if len(args) >= 3 && args[0] == "run" {
		return runShellCommand(args[1], args[2:], stdin, stdout, stderr)
	}
	if len(args) == 2 && args[0] == "init" {
		switch args[1] {
		case "bash":
			if _, err := io.WriteString(stdout, bashHook); err != nil {
				return 1
			}
			return 0
		case "zsh":
			if _, err := io.WriteString(stdout, zshHook); err != nil {
				return 1
			}
			return 0
		}
	}
	if len(args) == 3 && args[0] == "analyze" {
		status, err := strconv.Atoi(args[2])
		if err != nil || status < 0 || status > 255 {
			fmt.Fprintln(stderr, "invalid shell exit status")
			return 2
		}
		switch args[1] {
		case "bash", "zsh", "sh":
		default:
			fmt.Fprintln(stderr, "unsupported shell")
			return 2
		}
		data, err := io.ReadAll(io.LimitReader(stdin, 65537))
		if err != nil || len(data) > 65536 {
			fmt.Fprintln(stderr, "cannot read diagnostic: input exceeds limit or read failed")
			return 1
		}
		if err := json.NewEncoder(stdout).Encode(diagnostics.Analyze(args[1], string(data), status)); err != nil {
			return 1
		}
		return 0
	}
	fmt.Fprintln(stderr, "usage: rodlog shell init bash|zsh; rodlog shell analyze bash|zsh|sh STATUS; rodlog shell run bash|zsh|sh SCRIPT [ARGS...]")
	return 2
}

// Prompt hooks report status only; they never intercept or persist command text.
const bashHook = `_rodlog_prompt() {
    local status=$?
    if (( status != 0 )); then
        printf '[rodlog] bash exit %s\n' "$status" >&2
    fi
    return "$status"
}
if [[ ${PROMPT_COMMAND[0]-} != _rodlog_prompt ]]; then
    PROMPT_COMMAND=(_rodlog_prompt "${PROMPT_COMMAND[@]}")
fi
rodlog_shell_disable() {
    local item
    local -a remaining=()
    for item in "${PROMPT_COMMAND[@]}"; do
        [[ $item == _rodlog_prompt ]] || remaining+=("$item")
    done
    PROMPT_COMMAND=("${remaining[@]}")
    unset -f _rodlog_prompt rodlog_shell_disable
}
`

const zshHook = `autoload -Uz add-zsh-hook
_rodlog_precmd() {
    local exit_code=$?
    if (( exit_code != 0 )); then
        printf '[rodlog] zsh exit %s\n' "$exit_code" >&2
    fi
    return 0
}
add-zsh-hook precmd _rodlog_precmd
rodlog_shell_disable() {
    add-zsh-hook -d precmd _rodlog_precmd
    unfunction _rodlog_precmd rodlog_shell_disable
}
`
