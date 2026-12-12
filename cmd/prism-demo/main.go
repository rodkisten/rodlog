package main

import (
	"flag"
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/rodkisten/rodlog/prism/components"
	"github.com/rodkisten/rodlog/prism/layout"
)

func main() {
	width := flag.Int("width", 0, "Maximum viewport width (0 = automatic)")
	color := flag.Bool("color", true, "Enable colors")
	flag.Parse()

	*width = layout.ResolveWidth(*width)

	if *color {
		lipgloss.SetColorProfile(termenv.TrueColor)
	} else {
		lipgloss.SetColorProfile(termenv.Ascii)
	}

	style := func(color string) lipgloss.Style {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color(color))
	}

	theme := components.Theme{
		Text:    style("#c0caf5"),
		Muted:   style("#9aa5ce"),
		Accent:  style("#bb9af7"),
		Success: style("#9ece6a"),
		Warning: style("#e0af68"),
		Error:   style("#f7768e"),
		Border:  style("#414868"),
	}

	w := *width
	inner := w - 4

	fmt.Println(components.Section(
		"◈ PRISM / KITCHEN SINK", w, theme,
	))

	fmt.Println(theme.Muted.Render(
		"Illustrative data · visual contracts",
	))

	fmt.Println()

	metrics := []components.Metric{
		{Label: "Requests/min", Value: "128"},
		{Label: "Latency p95", Value: "82", Unit: "ms"},
		{Label: "Success rate", Value: "98.4", Unit: "%"},
		{Label: "Errors", Value: "2"},
	}

	var overview []string

	overview = append(overview,
		components.Section("OVERVIEW", inner, theme),
		components.MetricGrid(metrics, theme, inner),
		"",
		theme.Muted.Render("HTTP distribution"),
		components.Distribution(
			[]components.Segment{
				{Count: 118, Style: theme.Success},
				{Count: 8, Style: theme.Warning},
				{Count: 2, Style: theme.Error},
			},
			inner,
		),
		theme.Muted.Render("118 success · 8 client · 2 server"),
		"",
		theme.Muted.Render("Latency trend"),
		components.Sparkline(
			[]float64{12, 20, 14, 25, 48, 18, 30, 82, 42, 24, 18, 12},
			theme,
		),
	)

	fmt.Println(components.Card(
		strings.Join(overview, "\n"),
		theme, w,
	))

	fmt.Println()

	fmt.Println(components.Section(
		"TRANSCRIPTION", w, theme,
	))

	fmt.Println(components.MetricGrid(
		[]components.Metric{
			{Label: "Duration", Value: "2.996", Unit: "s"},
			{Label: "Segments", Value: "3"},
		},
		theme, w,
	))

	fmt.Println()

	for _, item := range []components.KeyValue{
		{Key: "Engine", Value: "faster-whisper"},
		{Key: "Model", Value: "small"},
		{Key: "Language", Value: "PT"},
	} {
		fmt.Println(item.Render(theme, w))
	}

	fmt.Println()

	fmt.Println(components.Section(
		"LIVE EVENTS", w, theme,
	))

	for _, item := range []components.Status{
		{Kind: components.StatusSuccess, Label: "200 GET /v1/health"},
		{Kind: components.StatusSuccess, Label: "201 POST /v1/notes"},
		{Kind: components.StatusWarning, Label: "401 GET /v1/session"},
		{Kind: components.StatusError, Label: "500 POST /v1/import"},
	} {
		fmt.Println(item.Render(theme))
	}

	fmt.Println(theme.Error.Render(
		"  └ Database timeout",
	))
}
