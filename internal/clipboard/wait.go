package clipboard

import (
	"fmt"
	"io"
	"os"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type WaitDecision uint8

const (
	WaitCancelled WaitDecision = iota
	WaitConfirmed
)

type waitModel struct {
	spinner  spinner.Model
	bytes    int
	decision WaitDecision
	done     bool
}

func newWaitModel(size int) waitModel {
	animation := spinner.New()

	animation.Spinner = spinner.Points

	animation.Style = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#A78BFA"))

	return waitModel{
		spinner:  animation,
		bytes:    size,
		decision: WaitCancelled,
	}
}

func (m waitModel) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m waitModel) Update(
	msg tea.Msg,
) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		m.done = true

		if msg.Type == tea.KeyEnter {
			m.decision = WaitConfirmed
		} else {
			m.decision = WaitCancelled
		}

		return m, tea.Quit

	case spinner.TickMsg:
		var cmd tea.Cmd

		m.spinner, cmd = m.spinner.Update(msg)

		return m, cmd
	}

	return m, nil
}

func (m waitModel) View() string {
	if m.done {
		return ""
	}

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#E4E4E7"))

	muted := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#A1A1AA"))

	return fmt.Sprintf(
		"%s %s\n%s\n%s",
		m.spinner.View(),
		title.Render("Waiting for confirmation"),
		muted.Render(
			fmt.Sprintf("%d bytes ready", m.bytes),
		),
		muted.Render(
			"Enter to copy | Any other key cancels",
		),
	)
}

func Wait(
	input io.Reader,
	output io.Writer,
	size int,
) (WaitDecision, error) {
	program := tea.NewProgram(
		newWaitModel(size),
		tea.WithInput(input),
		tea.WithOutput(output),
	)

	result, err := program.Run()

	if err != nil {
		return WaitCancelled, err
	}

	model, ok := result.(waitModel)

	if !ok || !model.done {
		return WaitCancelled, nil
	}

	return model.decision, nil
}

func OpenInteractiveTTY() (*os.File, error) {
	tty, err := os.OpenFile(
		"/dev/tty",
		os.O_RDWR,
		0,
	)

	if err != nil {
		return nil, err
	}

	if !IsTTY(tty) {
		tty.Close()

		return nil, fmt.Errorf(
			"clipboard requires a controlling terminal",
		)
	}

	return tty, nil
}

func WriteFeedback(
	output io.Writer,
	copied bool,
	size int,
) {
	color := lipgloss.Color("#FCA5A5")
	message := "Copy cancelled. Clipboard unchanged."

	if copied {
		color = lipgloss.Color("#86EFAC")

		message = fmt.Sprintf(
			"Copied to clipboard (%d bytes sent)",
			size,
		)
	}

	style := lipgloss.NewStyle().
		Bold(true).
		Foreground(color)

	fmt.Fprintln(
		output,
		style.Render(message),
	)
}
