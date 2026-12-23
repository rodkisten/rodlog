package rodlog

import (
	"encoding/base64"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const maxContextPayload = 8192

func decodeContextDirectory(payload string) (string, bool) {
	if len(payload) == 0 ||
		len(payload) > maxContextPayload {
		return "", false
	}

	data, err := base64.StdEncoding.DecodeString(payload)

	if err != nil || !utf8.Valid(data) {
		return "", false
	}

	directory := string(data)

	if !filepath.IsAbs(directory) {
		return "", false
	}

	for _, char := range directory {
		if char < 32 || char == 127 {
			return "", false
		}
	}

	return filepath.Clean(directory), true
}

func (s *TerminalStream) applyContextEvent(payload string) {

	if s.applyRecallEvent(payload) {
		return
	}

	if strings.HasPrefix(
		payload,
		stepResultEventPrefix,
	) {
		s.applyStepResultEvent(payload)
		return
	}

	directory, ok := decodeContextDirectory(
		strings.TrimSpace(payload),
	)

	if ok {
		s.SetProjectDirectory(directory)
	}
}
