package rodlog

import (
	"bytes"
	"encoding/json"
	"strings"
)

// Only inspect complete documents already present in the current read.
func terminalJSONChunk(chunk []byte) int {
	if len(chunk) == 0 { return 0 }
	first := bytes.IndexByte(chunk, '\n')
	if first < 0 { return 0 }
	open := strings.TrimSpace(string(chunk[:first]))
	if open != "{" && open != "[" { return 0 }
	limit := len(chunk)
	if limit > 8192 { limit = 8192 }
	for i := first+1; i < limit; i++ {
		if chunk[i] != '\n' { continue }
		candidate := bytes.TrimSpace(chunk[:i+1])
		if len(candidate) == 0 { continue }
		last := candidate[len(candidate)-1]
		if last != '}' && last != ']' { continue }
		if !plainTerminalText(chunk[:i+1]) || !json.Valid(candidate) { continue }
		// Interior CR characters must be part of CRLF, not cursor movement.
		if bytes.Contains(bytes.ReplaceAll(chunk[:i+1], []byte("\r\n"), nil), []byte("\r")) { return 0 }
		return i+1
	}
	return 0
}
