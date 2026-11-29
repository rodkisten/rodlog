package main

import (
	"os"
	"strconv"
	"strings"
)

// shellCardWidth honors an explicitly exported terminal width.
func shellCardWidth() int {
	width, err := strconv.Atoi(os.Getenv("COLUMNS"))
	if err != nil || width <= 0 {
		width = 48
	}
	return max(16, min(100, width-4))
}

// inlineShellSource is opt-in because commands can contain credentials.
func inlineShellSource(args []string) string {
	if os.Getenv("RODLOG_SHOW_SOURCE") != "1" {
		return ""
	}
	source := shellCommandArgument(args)
	if len(source) > 4096 || strings.ContainsRune(source, '\r') {
		return ""
	}
	return source
}

// shellCommandArgument recognizes short option clusters such as -uc.
func shellCommandArgument(args []string) string {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" || !strings.HasPrefix(arg, "-") || arg == "-" {
			break
		}
		if arg == "-o" || arg == "-O" || arg == "--rcfile" || arg == "--init-file" {
			i++
			continue
		}
		if !strings.HasPrefix(arg, "--") && strings.ContainsRune(arg[1:], 'c') && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

// shellSourceFrame displays only nearby lines, with a bounded line length.
func shellSourceFrame(source string, line int) []string {
	if source == "" {
		return nil
	}
	lines := strings.Split(strings.TrimSuffix(source, "\n"), "\n")
	if line <= 0 {
		line = 1
	}
	if line > len(lines)+1 {
		return nil
	}
	out := []string{}
	for i := max(1, line-2); i <= min(len(lines), line+1); i++ {
		marker := " "
		if i == line {
			marker = ">"
		}
		runes := []rune(lines[i-1])
		if len(runes) > 160 {
			runes = append(runes[:160], '…')
		}
		out = append(out, marker+" "+strconv.Itoa(i)+" │ "+string(runes))
	}
	return out
}
