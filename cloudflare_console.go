package rodlog

import (
	"encoding/json"
	"strings"

	"github.com/rodkisten/rodlog/ui"
)

// renderCloudflareConsole normalizes structured application logs.
func renderCloudflareConsole(
	level, message string,
	opts Options,
) (string, bool) {
	level = strings.ToLower(strings.TrimSpace(level))

	role := ui.Info
	switch level {
	case "error", "fatal":
		role = ui.Error
	case "warn", "warning":
		role = ui.Warning
	case "debug", "trace":
		role = ui.Muted
	}

	var fields map[string]json.RawMessage

	if json.Unmarshal([]byte(message), &fields) != nil {
		return "", false
	}

	read := func(key string) string {
		var value string
		_ = json.Unmarshal(fields[key], &value)
		return value
	}

	event := read("event")
	description := read("error")

	if description == "" {
		description = read("message")
	}

	if event == "" && description == "" {
		return "", false
	}

	if opts.Detail != DetailCompact {
		return "", false
	}

	branch := "└"
	if opts.ASCIISymbols {
		branch = "-"
	}

	var out strings.Builder

	title := level
	if event != "" {
		title += " · " + semanticJSONText(event)
	}

	out.WriteString("  ")
	out.WriteString(prismLogText(opts, branch+" "+title, role))
	out.WriteByte('\n')

	if description != "" {
		out.WriteString("    ")
		out.WriteString(prismLogText(opts, semanticJSONText(description), ui.Text))
		out.WriteByte('\n')
	}

	excluded := []string{"event"}

	if description != "" {
		if read("error") != "" {
			excluded = append(excluded, "error")
		} else {
			excluded = append(excluded, "message")
		}
	}

	properties := parseSemanticJSONProperties(
		fields, excluded...,
	)

	out.WriteString(renderCloudflareProperties(
		properties, opts,
	))

	return out.String(), true
}

// renderCloudflareConsoleEntry handles Wrangler's console envelope.
func renderCloudflareConsoleEntry(
	raw json.RawMessage,
	opts Options,
) (string, bool) {
	if opts.Detail != DetailCompact {
		return "", false
	}

	var entry struct {
		Level   string            `json:"level"`
		Message []json.RawMessage `json:"message"`
	}

	if json.Unmarshal(raw, &entry) != nil ||
		len(entry.Message) == 0 {
		return "", false
	}

	level := strings.ToLower(entry.Level)
	if level == "" {
		level = "log"
	}

	var out strings.Builder

	for _, part := range entry.Message {
		var message string

		if json.Unmarshal(part, &message) != nil {
			message = string(part)
		}

		if rendered, ok := renderCloudflareConsole(
			level, message, opts,
		); ok {
			out.WriteString(rendered)
			continue
		}

		role := ui.Info

		switch level {
		case "error", "fatal":
			role = ui.Error
		case "warn", "warning":
			role = ui.Warning
		case "debug", "trace":
			role = ui.Muted
		}

		branch := "└"
		if opts.ASCIISymbols {
			branch = "-"
		}

		message = strings.TrimSpace(message)

		out.WriteString("  ")
		out.WriteString(prismLogText(
			opts, branch+" "+level, role,
		))
		out.WriteByte('\n')

		for _, line := range strings.Split(message, "\n") {
			out.WriteString("    ")
			out.WriteString(prismLogText(
				opts, line, ui.Text,
			))
			out.WriteByte('\n')
		}
	}

	return out.String(), true
}
