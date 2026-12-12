package rodlog

import (
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"regexp"
	"strconv"
	"strings"

	"github.com/rodkisten/rodlog/ui"
)

type cloudflareProperty struct {
	Key   string
	Value string
}

var cloudflarePropertyPattern = regexp.MustCompile(
	`^\s*([A-Za-z_$][A-Za-z0-9_$]*)\s*:\s*('(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*"|-?[0-9]+(?:\.[0-9]+)?|true|false|null|undefined)\s*`,
)

// parseCloudflareProperties accepts flat inspect objects without evaluation.
func parseCloudflareProperties(
	input string,
) ([]cloudflareProperty, bool) {
	input = strings.TrimSpace(input)

	if !strings.HasPrefix(input, "{") ||
		!strings.HasSuffix(input, "}") {
		return nil, false
	}

	input = strings.TrimSpace(input[1 : len(input)-1])
	var properties []cloudflareProperty

	for input != "" {
		match := cloudflarePropertyPattern.FindStringSubmatch(input)

		if match == nil {
			return nil, false
		}

		value := match[2]

		if strings.HasPrefix(value, "'") {
			value = value[1 : len(value)-1]
		} else if strings.HasPrefix(value, `"`) {
			decoded, err := strconv.Unquote(value)
			if err != nil {
				return nil, false
			}
			value = decoded
		}

		properties = append(properties, cloudflareProperty{
			Key:   match[1],
			Value: value,
		})

		input = strings.TrimSpace(input[len(match[0]):])

		if input == "" {
			break
		}

		if !strings.HasPrefix(input, ",") {
			return nil, false
		}

		input = strings.TrimSpace(input[1:])
	}

	return properties, len(properties) > 0
}

// cloudflareHumanBytes formats nonnegative byte counts.
func cloudflareHumanBytes(raw string) string {
	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return raw
	}

	if value < 1024 {
		return fmt.Sprintf("%d B", value)
	}

	size := float64(value)
	units := []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
	unit := 0

	for size >= 1024 && unit < len(units)-1 {
		size /= 1024
		unit++
	}

	return fmt.Sprintf("%.2f %s", size, units[unit])
}

func cloudflarePropertyText(
	property cloudflareProperty,
	opts Options,
) string {
	value := semanticJSONText(property.Value)
	role := ui.Text

	switch property.Key {
	case "reason":
		switch strings.ToLower(value) {
		case "success", "ok", "completed":
			role = ui.Success
		case "missing_metadata", "skipped", "canceled":
			role = ui.Warning
		case "upstream_rejected", "failed", "error":
			role = ui.Error
		}

		value = strings.ReplaceAll(value, "_", " ")

	case "host", "imageHost":
		role = ui.Info

	case "bytes":
		value = cloudflareHumanBytes(value)
		role = ui.Muted

	case "type":
		value = strings.ToUpper(
			strings.TrimPrefix(value, "image/"),
		)
		role = ui.Info

	case "durationMs", "elapsedMs", "latencyMs":
		value = semanticMilliseconds(value)
		role = ui.Muted

	case "engine", "model":
		role = ui.Info

	case "language":
		value = strings.ToUpper(value)
		role = ui.Info

	case "processed", "count", "total", "pages", "segments", "items":
		role = ui.Accent

	case "status":
		status, _ := strconv.Atoi(value)

		switch {
		case status >= 500:
			role = ui.Error
		case status >= 400:
			role = ui.Warning
		case status >= 200 && status < 300:
			role = ui.Success
		}

		value = "HTTP " + value

	case "error":
		role = ui.Error

	case "requestId", "traceId":
		if len([]rune(value)) > 8 {
			value = string([]rune(value)[:8]) + "…"
		}
		role = ui.Muted
	}

	return prismLogText(opts, value, role)
}

// renderCloudflareProperties preserves every recognized property.

func renderCloudflareProperties(
	properties []cloudflareProperty,
	opts Options,
) string {
	width := opts.ViewportWidth
	if width <= 0 {
		width = 48
	}

	indent := "    "
	separator := prismLogText(opts, " · ", ui.Muted)

	if opts.ASCIISymbols {
		separator = prismLogText(opts, " | ", ui.Muted)
	}

	var out strings.Builder
	line := indent

	for _, property := range properties {
		value := cloudflarePropertyText(property, opts)
		var token string

		switch property.Key {
		case "processed", "pages", "segments":
			token = value + prismLogText(
				opts, " "+property.Key, ui.Muted,
			)

		case "reason", "host", "imageHost",
			"bytes", "type", "status",
			"engine", "model", "language",
			"durationMs", "elapsedMs", "latencyMs":
			token = value

		default:
			token = prismLogText(
				opts,
				semanticJSONText(property.Key)+": ",
				ui.Muted,
			) + value
		}

		candidate := line + token

		if line != indent {
			candidate = line + separator + token
		}

		if ansi.StringWidth(candidate) > width &&
			line != indent {
			out.WriteString(line)
			out.WriteByte('\n')
			line = indent + token
		} else {
			line = candidate
		}
	}

	if line != indent {
		out.WriteString(line)
		out.WriteByte('\n')
	}

	return out.String()
}
