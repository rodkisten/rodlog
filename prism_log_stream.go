package rodlog

import (
	"github.com/charmbracelet/x/ansi"
	"strings"

	"github.com/rodkisten/rodlog/ui"
)

// prismLogEntry is a producer-independent streaming log presentation.
type prismLogEntry struct {
	Time      string
	Origin    string
	Namespace string
	Method    string
	Message   string
	Status    string
	Timing    string
	Level     Level
}

func prismLogText(opts Options, text string, role ui.Role) string {
	terminal := prismTerminal(opts.SemanticColors, opts.Color)
	return terminal.Render(ui.Line(
		ui.Result, ui.Text,
		ui.Span{Text: text, Role: role},
	))
}

func prismLogNamespace(opts Options, namespace string) string {
	role := ui.Accent

	switch strings.ToLower(namespace) {
	case "api":
		role = ui.Accent
	case "web":
		role = ui.Info
	}

	return prismLogText(opts, strings.ToLower(namespace), role)
}

func renderPrismLogEntry(entry prismLogEntry, opts Options) string {
	role := ui.Info
	symbol := "·"

	switch entry.Level {
	case Success:
		role, symbol = ui.Success, "✓"
	case Warning:
		role, symbol = ui.Warning, ui.Glyph(ui.Warning, false)
	case Error:
		role, symbol = ui.Error, ui.Glyph(ui.Error, false)
	}

	if opts.ASCIISymbols {
		switch entry.Level {
		case Success:
			symbol = "+"
		case Error:
			symbol = "x"
		default:
			symbol = "-"
		}
	}

	var meta []string

	if entry.Time != "" {
		meta = append(meta, prismLogText(opts, entry.Time, ui.Timestamp))
	}

	meta = append(meta, prismLogText(opts, symbol, role))

	if entry.Namespace != "" {
		meta = append(meta, prismLogNamespace(opts, entry.Namespace))
	}

	if entry.Status != "" {
		meta = append(meta, prismLogText(opts, entry.Status, role))
	}

	if entry.Timing != "" {
		meta = append(meta, prismLogText(opts, entry.Timing, ui.Duration))
	}

	var body []string

	if entry.Method != "" {
		methodRole := ui.Success
		switch entry.Method {
		case "POST", "PUT", "PATCH":
			methodRole = ui.Warning
		case "DELETE":
			methodRole = ui.Error
		}

		body = append(body, prismLogText(opts, entry.Method, methodRole))
	}

	body = append(body, prismTerminal(opts.SemanticColors, opts.Color).Render(ui.Line(ui.Result, ui.Text, ui.TokenizeText(entry.Message)...)))

	header := strings.Join(meta, "  ")
	message := strings.Join(body, " ")

	// Unknown terminal widths use the mobile-safe layout.
	width := opts.ViewportWidth
	if width <= 0 {
		width = 48
	}

	compact := header + "  " + message

	if ansi.StringWidth(compact) <= width {
		return compact + "\n"
	}

	return header + "\n  " +
		wrapViewport(message, AvailableColumns(opts.ViewportWidth, 2)) +
		"\n"
}

func renderPrismLogConnection(
	origin, namespace, name string,
	opts Options,
) string {
	symbol := "●"
	if opts.ASCIISymbols {
		symbol = "*"
	}

	return "\n" +
		prismLogText(opts, origin, ui.Accent) + "  " +
		prismLogText(opts, symbol+" LIVE", ui.Success) + "\n  " +
		prismLogNamespace(opts, namespace) + "  " +
		prismLogText(opts, name, ui.Muted) + "\n\n"
}
