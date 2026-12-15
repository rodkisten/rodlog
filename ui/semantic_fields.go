package ui

import "strings"

// TokenizeField uses field context before conservative free-text recognition.
func TokenizeField(key, value string) []Span {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "status", "state", "level", "extension connected":
		var role Role
		switch strings.ToLower(value) {
		case "online", "connected", "true", "success", "succeeded", "passed", "ok", "healthy":
			role = Success
		case "offline", "disconnected", "false", "warning", "warn", "pending":
			role = Warning
		case "error", "failed", "failure", "fatal", "unhealthy":
			role = Error
		default:
			return TokenizeText(value)
		}
		return []Span{{Text: value, Role: role}}
	case "file", "path", "caller", "filename":
		return []Span{{Text: value, Role: File}}
	case "url", "uri":
		return []Span{{Text: value, Role: URL}}
	case "version", "daemon version":
		return []Span{{Text: value, Role: Version}}
	case "duration_ms", "elapsed_ms", "duration", "elapsed":
		return []Span{{Text: value, Role: Duration}}
	}
	return TokenizeText(value)
}
