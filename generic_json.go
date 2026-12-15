package rodlog

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
)

// renderJSONObject preserves JSON values and key order while formatting objects.
func renderJSONObject(text string, opts Options) (string, bool) {
	clean := strings.TrimSpace(text)
	if !(strings.HasPrefix(clean, "{") || strings.HasPrefix(clean, "[")) || !json.Valid([]byte(clean)) {
		return "", false
	}
	var pretty bytes.Buffer
	if json.Indent(&pretty, []byte(clean), "", "  ") != nil {
		return "", false
	}
	if !opts.Color {
		return pretty.String() + "\n", true
	}
	colored, err := SyntaxHighlightWithTheme(pretty.String(), "json", opts.SyntaxTheme)
	if err != nil {
		colored = pretty.String()
	}
	return strings.TrimRight(colored, "\r\n") + "\n", true
}

// renderDataTable only selects lossless, homogeneous scalar records.
func renderDataTable(text string, opts Options) (string, bool) {
	var rows []map[string]json.RawMessage
	if json.Unmarshal([]byte(text), &rows) != nil || len(rows) == 0 || len(rows) > maxTableRows {
		return "", false
	}
	first := rows[0]
	if len(first) == 0 || len(first) > maxTableColumns {
		return "", false
	}
	for _, row := range rows {
		if len(row) != len(first) {
			return "", false
		}
		for key, value := range row {
			if _, ok := first[key]; !ok {
				return "", false
			}
			if len(value) == 0 || value[0] == 123 || value[0] == 91 || len(value) > maxCellWidth {
				return "", false
			}
		}
	}
	return JSONTableWidth(text, opts.Color, opts.ViewportWidth)
}

// bufferJSON only starts on standalone opening delimiters to avoid stealing
// compiler transport records and ordinary single-line log messages.
func (sp *streamProcessor) bufferJSON(text string) (bool, error) {
	if sp.opts.Mode != Transform || sp.renderer != nil {
		return false, nil
	}
	clean := strings.TrimSpace(text)
	if len(sp.jsonLines) == 0 && clean != "{" && clean != "[" {
		return false, nil
	}
	if len(sp.jsonLines) >= maxCardLines || sp.jsonBytes+len(text) > maxCardBytes {
		return false, sp.flushJSON()
	}
	// A non-JSON-looking line terminates an incomplete candidate.
	if len(sp.jsonLines) > 0 && clean != "" && !strings.ContainsRune("{}[]\"-0123456789tfn,", rune(clean[0])) {
		return false, sp.flushJSON()
	}
	sp.jsonLines = append(sp.jsonLines, text)
	sp.jsonBytes += len(text)
	joined := strings.Join(sp.jsonLines, "")
	if !json.Valid([]byte(joined)) {
		return true, nil
	}
	sp.jsonLines = nil
	sp.jsonBytes = 0
	if sp.isDefaultColoredTransform() {
		event := parseCloudflareTail(joined)
		if handled, err := sp.bufferCloudflareEvent(event); handled || err != nil {
			return true, err
		}
		if rendered, ok := renderCloudflareTail(event, sp.opts); ok {
			return true, sp.emitPrism(wrapViewport(rendered, sp.opts.ViewportWidth))
		}
	}
	if table, ok := renderDataTable(joined, sp.opts); ok {
		_, err := io.WriteString(sp.dst, table)
		return true, err
	}
	if colored, ok := renderJSONObject(joined, sp.opts); ok {
		if sp.isDefaultColoredTransform() {
			colored = string(sp.spacing.apply([]byte(colored)))
		}
		_, err := io.WriteString(sp.dst, colored)
		return true, err
	}
	colored, err := SyntaxHighlightWithTheme(strings.TrimSpace(joined), "json", sp.opts.SyntaxTheme)
	if err != nil {
		colored = joined
	}
	_, err = io.WriteString(sp.dst, strings.TrimRight(colored, "\r\n")+"\n")
	return true, err
}

func (sp *streamProcessor) flushJSON() error {
	if len(sp.jsonLines) == 0 {
		return nil
	}
	if err := sp.flushCloudflarePolling(); err != nil {
		return err
	}
	text := strings.Join(sp.jsonLines, "")
	sp.jsonLines = nil
	sp.jsonBytes = 0
	_, err := io.WriteString(sp.dst, text)
	return err
}
