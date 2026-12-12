package dashboard

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type tickMsg time.Time

type Model struct {
	search    textinput.Model
	searching bool
	filter    Filter
	source    *Source
	snapshot  SourceSnapshot
	width     int
	height    int
	tab       int
	paused    bool
	started   time.Time
	now       time.Time
	viewport  viewport.Model
}

var tabs = []string{
	"Overview",
	"Events",
	"Errors",
}

func New() Model {
	return NewWithSource(NewSource())
}

func NewWithSource(source *Source) Model {
	now := time.Now()

	search := textinput.New()
	search.Placeholder = "Endpoint, service, status..."
	search.CharLimit = 160

	model := Model{
		search:   search,
		source:   source,
		snapshot: source.Snapshot(now),
		width:    40,
		height:   24,
		started:  now,
		now:      now,
		viewport: viewport.New(
			viewport.WithWidth(40),
			viewport.WithHeight(18),
		),
	}

	model.viewport.SetContent(model.content())
	return model
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) Init() tea.Cmd {
	return tick()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	next.viewport.SetContent(next.content())
	return next, cmd
}

func (m Model) update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.viewport.SetWidth(max(1, m.width))
		m.viewport.SetHeight(max(1, m.height-6))

	case tickMsg:
		if !m.paused {
			if !m.snapshot.Finished {
				m.now = time.Time(msg)
				m.snapshot = m.source.Snapshot(m.now)
			}
		}
		return m, tick()

	case tea.KeyPressMsg:
		if m.searching {
			switch msg.String() {
			case "esc":
				m.search.SetValue("")
				m.search.Blur()
				m.searching = false
				return m, nil
			case "enter":
				m.search.Blur()
				m.searching = false
				return m, nil
			case "ctrl+c":
				return m, tea.Quit
			default:
				var cmd tea.Cmd
				m.search, cmd = m.search.Update(msg)
				m.viewport.GotoTop()
				return m, cmd
			}
		}
		switch msg.String() {
		case "/":
			if m.tab == 0 {
				m.tab = 1
			}
			m.searching = true
			m.viewport.GotoTop()
			return m, m.search.Focus()

		case "esc":
			m.search.SetValue("")
			m.filter = FilterAll
			m.viewport.GotoTop()

		case "a", "s", "w", "e", "u":
			if m.tab == 0 {
				m.tab = 1
			}
			switch msg.String() {
			case "a":
				m.filter = FilterAll
			case "s":
				m.filter = FilterSuccess
			case "w":
				m.filter = FilterClientError
			case "e":
				m.filter = FilterFailure
			case "u":
				m.filter = FilterUnknown
			}
			m.viewport.GotoTop()

		case "q", "ctrl+c":
			return m, tea.Quit

		case "tab", "right":
			m.tab = (m.tab + 1) % len(tabs)
			m.viewport.GotoTop()

		case "shift+tab", "left":
			m.tab = (m.tab + len(tabs) - 1) % len(tabs)
			m.viewport.GotoTop()

		case "1", "2", "3":
			m.tab = int(msg.String()[0] - '1')
			m.viewport.GotoTop()

		case "p":
			m.paused = !m.paused
			if !m.paused && !m.snapshot.Finished {
				m.now = time.Now()
				m.snapshot = m.source.Snapshot(m.now)
			}

		default:
			var cmd tea.Cmd
			m.viewport, cmd = m.viewport.Update(msg)
			return m, cmd
		}
	default:
		if m.searching {
			var cmd tea.Cmd
			m.search, cmd = m.search.Update(msg)
			return m, cmd
		}
	}

	return m, nil
}

func (m Model) View() tea.View {
	accent := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#bb9af7")).
		Bold(true)

	muted := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#9aa5ce"))

	success := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#9ece6a"))

	status := success.Render("● LIVE")

	if m.snapshot.Total == 0 {
		status = muted.Render("○ WAITING")
	}

	if m.snapshot.Finished {
		status = muted.Render("■ EOF")
	}

	if m.snapshot.Err != nil {
		status = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#f7768e")).
			Render("× ERROR")
	}

	if m.paused {
		status = muted.Render("Ⅱ PAUSED")
	}

	header := accent.Render("◈ PRISM") + "  " + status

	elapsed := m.now.Sub(m.started).
		Truncate(time.Second).String()

	if m.width >= 32 {
		header += "  " + muted.Render(elapsed)
	}

	var navigation []string

	for i, name := range tabs {
		label := fmt.Sprintf("%d %s", i+1, name)

		if i == m.tab {
			navigation = append(navigation,
				accent.Underline(true).Render(label))
		} else {
			navigation = append(navigation,
				muted.Render(label))
		}
	}

	filterBar := muted.Render(
		"Filter: " + m.filter.String(),
	)

	if m.searching {
		filterBar = m.search.View()
	} else if m.search.Value() != "" {
		filterBar += " · " + m.search.Value()
	}

	if m.tab == 0 {
		filterBar = muted.Render("Window: last 60s")
	}

	footer := muted.Render("⇥ tabs · / search · p pause · q quit")

	if m.width < 28 {
		footer = muted.Render("⇥ tabs · p · q")
	}

	body := strings.Join([]string{
		header,
		strings.Join(navigation, "  "),
		muted.Render(strings.Repeat("─", max(1, m.width))),
		filterBar,
		m.viewport.View(),
		footer,
	}, "\n")

	view := tea.NewView(body)
	view.AltScreen = true

	return view
}
