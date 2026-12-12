package dashboard

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/rodkisten/rodlog/prism/metrics"
)

var (
	accentStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#bb9af7")).Bold(true)

	mutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9aa5ce"))

	goodStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9ece6a"))

	warnStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#e0af68"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#f7768e"))
)

func (m Model) content() string {
	switch m.tab {
	case 1:
		return m.eventContent(false)
	case 2:
		return m.eventContent(true)
	default:
		return m.overview()
	}
}

func (m Model) overview() string {
	s := m.snapshot.Metrics

	lines := []string{
		accentStyle.Render("SERVICE OVERVIEW"),
		mutedStyle.Render("Rolling window · 60s"),
		"",
	}

	latency := "—"

	if s.LatencyCount > 0 {
		latency = s.P95.Round(time.Microsecond).String()
	}

	lines = append(lines,
		metricLine("Requests/min",
			fmt.Sprintf("%.0f", s.RequestsPerMin)),
		metricLine("Latency p95", latency),
		metricLine("Total captured",
			fmt.Sprint(m.snapshot.Total)),
		metricLine("Failures",
			fmt.Sprint(s.Failed)),
		"",
		accentStyle.Render("HTTP DISTRIBUTION"),
	)

	if s.Requests == 0 {
		lines = append(lines,
			mutedStyle.Render("Waiting for requests..."))
	} else {
		lines = append(lines,
			distribution(s, max(1, m.width-2)),
			"",
			goodStyle.Render(fmt.Sprintf("2xx %d", s.Status[2]))+
				"  "+
				warnStyle.Render(fmt.Sprintf("4xx %d", s.Status[4]))+
				"  "+
				errorStyle.Render(fmt.Sprintf("5xx %d", s.Status[5])),
			mutedStyle.Render(fmt.Sprintf(
				"Other %d · Unknown %d",
				s.Status[1]+s.Status[3],
				s.UnknownStatus,
			)),
		)
	}

	lines = append(lines,
		"",
		accentStyle.Render("REQUEST ACTIVITY"),
		mutedStyle.Render("5-second buckets"),
		goodStyle.Render(activity(s.Series)),
		"",
		accentStyle.Render("TOP ENDPOINTS"),
	)

	for i, endpoint := range s.Endpoints {
		if i >= 5 {
			break
		}

		label := endpoint.Method + " " + endpoint.Path

		lines = append(lines,
			fmt.Sprintf("%3d  %s", endpoint.Count, label),
		)
	}

	if s.Truncated {
		lines = append(lines, "",
			warnStyle.Render("Window capacity exceeded"))
	}

	if m.snapshot.Err != nil {
		lines = append(lines, "",
			errorStyle.Render("Telemetry input failed"))
	}

	return strings.Join(lines, "\n")
}

func metricLine(label, value string) string {
	return fmt.Sprintf(
		"%-16s %s",
		label,
		lipgloss.NewStyle().Bold(true).Render(value),
	)
}

func distribution(s metrics.Snapshot, width int) string {
	if s.Requests == 0 {
		return ""
	}

	segments := []struct {
		count int
		style lipgloss.Style
	}{
		{s.Status[2], goodStyle},
		{s.Status[1] + s.Status[3], accentStyle},
		{s.Status[4], warnStyle},
		{s.Status[5], errorStyle},
		{s.UnknownStatus, mutedStyle},
	}

	var out strings.Builder
	used, cumulative := 0, 0

	for _, segment := range segments {
		cumulative += segment.count

		end := (cumulative*width + s.Requests/2) /
			s.Requests

		n := max(0, end-used)

		out.WriteString(segment.style.Render(
			strings.Repeat("━", n),
		))

		used = end
	}

	return out.String()
}

func activity(values []int) string {
	levels := []rune("▁▂▃▄▅▆▇█")

	peak := 0

	for _, value := range values {
		peak = max(peak, value)
	}

	var out strings.Builder

	for _, value := range values {
		if peak == 0 || value == 0 {
			out.WriteRune('·')
			continue
		}

		index := (value*7 + peak/2) / peak

		out.WriteRune(levels[index])
	}

	return out.String()
}

func (m Model) eventContent(errorsOnly bool) string {
	title := "RECENT REQUESTS"

	if errorsOnly {
		title = "ERROR EXPLORER"
	}

	lines := []string{
		accentStyle.Render(title),
		"",
	}

	count := 0

	for i := len(m.snapshot.Recent) - 1; i >= 0; i-- {
		event := m.snapshot.Recent[i]

		failed := event.Failed ||
			event.Status >= 500 && event.Status < 600

		if errorsOnly && !failed {
			continue
		}

		if !m.filter.Match(event) ||
			!matchesQuery(event, m.search.Value()) {
			continue
		}

		lines = append(lines, renderEvent(event))
		count++
	}

	if count == 0 {
		lines = append(lines,
			mutedStyle.Render("No matching requests"))
	}

	return strings.Join(lines, "\n")
}

func renderEvent(event metrics.Event) string {
	status := "???"
	style := mutedStyle

	switch {
	case event.Status >= 500 || event.Failed:
		style = errorStyle
	case event.Status >= 400:
		style = warnStyle
	case event.Status >= 200 && event.Status < 300:
		style = goodStyle
	}

	if event.Status > 0 {
		status = fmt.Sprint(event.Status)
	}

	return mutedStyle.Render(event.Time.Format("15:04:05")) +
		" " + style.Render(status) +
		" " + event.Method + " " + event.Path
}
