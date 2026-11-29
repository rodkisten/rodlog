package diagnostics

import "regexp"

var cliPatterns = []*regexp.Regexp{
	quotedCommand,
	regexp.MustCompile("(?i)'([a-z0-9_-]+)' is not a git command"),
	regexp.MustCompile("(?i)unknown command:? [\"']([a-z0-9_-]+)[\"']"),
	regexp.MustCompile("(?i)unknown command: docker ([a-z0-9_-]+)"),
	regexp.MustCompile("(?i)no such command: [`'\"]?([a-z0-9_-]+)"),
	regexp.MustCompile("(?i)^go ([a-z0-9_-]+): unknown command"),
	regexp.MustCompile("(?i)unknown arguments?: ([a-z0-9_-]+)$"),
}

func UnknownSubcommand(message string) string {
	for _, pattern := range cliPatterns {
		if match := pattern.FindStringSubmatch(message); len(match) == 2 {
			return match[1]
		}
	}
	return ""
}
