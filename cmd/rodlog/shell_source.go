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
	for i, arg := range args {
		if arg == "-c" && i+1 < len(args) {
			source := args[i+1]
			if len(source) > 512 || strings.ContainsAny(source, "\r\n") {
				return ""
			}
			return source
		}
	}
	return ""
}
