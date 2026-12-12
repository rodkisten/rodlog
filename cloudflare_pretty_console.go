package rodlog

import (
	"regexp"
	"strings"

	"github.com/rodkisten/rodlog/ui"
)

var cloudflarePrettyConsolePattern = regexp.MustCompile(
	`^\s*\((log|info|warn|warning|error|debug|trace|fatal)\)\s+(.*)$`,
)

type cloudflarePrettyConsole struct {
	Level   string
	Event   string
	Payload string
}

// parseCloudflarePrettyConsole recognizes Wrangler console records.
func parseCloudflarePrettyConsole(
	input string,
) (cloudflarePrettyConsole, bool) {
	line := stripANSITrimmed(input)
	match := cloudflarePrettyConsolePattern.FindStringSubmatch(line)

	if match == nil {
		return cloudflarePrettyConsole{}, false
	}

	event, payload, _ := strings.Cut(match[2], " ")

	return cloudflarePrettyConsole{
		Level:   match[1],
		Event:   event,
		Payload: strings.TrimSpace(payload),
	}, true
}

// renderCloudflarePrettyConsole preserves unknown payloads.
func renderCloudflarePrettyConsole(
	entry cloudflarePrettyConsole,
	opts Options,
) string {
	role := ui.Info
	symbol := "·"

	switch entry.Level {
	case "error", "fatal":
		role, symbol = ui.Error, "×"
	case "warn", "warning":
		role, symbol = ui.Warning, "!"
	case "debug", "trace":
		role = ui.Muted
	}

	properties, structured := parseCloudflareProperties(entry.Payload)
	outcome := classifyCloudflareConsole(entry.Level, properties)

	eventRole := role

	if structured && opts.Detail == DetailCompact {
		switch outcome {
		case cloudflareOutcomeSuccess:
			role, symbol = ui.Success, "✓"
		case cloudflareOutcomeWarning:
			role, symbol = ui.Warning, "!"
		case cloudflareOutcomeError:
			role, symbol = ui.Error, "×"
		}
	}

	if opts.ASCIISymbols {
		if symbol == "✓" {
			symbol = "+"
		} else if symbol == "×" {
			symbol = "x"
		} else if symbol == "·" {
			symbol = "-"
		}
	}

	var out strings.Builder

	out.WriteString("  ")
	out.WriteString(prismLogText(opts, symbol, role))
	out.WriteString(" ")
	out.WriteString(prismLogText(opts, entry.Event, eventRole))
	out.WriteByte('\n')

	if opts.Detail == DetailCompact && structured {
		out.WriteString(renderCloudflareProperties(
			compactCloudflareProperties(properties, outcome),
			opts,
		))
		return out.String()
	}

	if entry.Payload != "" {
		for _, line := range strings.Split(entry.Payload, "\n") {
			out.WriteString("    ")
			out.WriteString(prismLogText(
				opts, strings.TrimSpace(line), ui.Text,
			))
			out.WriteByte('\n')
		}
	}

	return out.String()
}
