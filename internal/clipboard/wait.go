package clipboard

import (
	"fmt"
	"io"
	"os"

	"golang.org/x/term"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type WaitDecision uint8

const (
	WaitCancelled WaitDecision = iota
	WaitConfirmed
	WaitConfirmedEntire
)

type waitModel struct {
	canCopyAll      bool
	previewMetadata []string
	width           int
	spinner         spinner.Model
	theme           Theme
	bytes           int
	previewData     []byte
	previewLimit    int
	previewLines    int
	previewCache    string
	previewCached   bool
	decision        WaitDecision
	done            bool
}

func newWaitModel(size int) waitModel {
	theme := ResolveTheme()

	animation := spinner.New()

	animation.Spinner = spinner.Points

	animation.Style = lipgloss.NewStyle().
		Foreground(theme.Accent())

	return waitModel{
		spinner:  animation,
		theme:    theme,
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
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.refreshPreview()
		return m, nil

	case tea.KeyPressMsg:
		m.done = true

		switch msg.String() {
		case "enter":
			m.decision = WaitConfirmed

		case "a", "A", "shift+a":
			if !m.canCopyAll {
				m.done = false
				return m, nil
			}

			m.decision = WaitConfirmedEntire

		default:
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

func (m waitModel) View() tea.View {
	if m.done {
		return tea.NewView("")
	}

	prefix := m.previewCache

	if !m.previewCached {
		prefix = RenderPreviewWithMetadata(
			m.previewData,
			m.width,
			m.previewLimit,
			m.previewLines,
			m.previewMetadata,
		)
	}

	if prefix == "" {
		prefix = "\n"
	}

	return tea.NewView(prefix + StatusPill{
		Theme:      m.theme,
		State:      PillWaiting,
		Width:      m.width,
		Spinner:    m.spinner.View(),
		CanCopyAll: m.canCopyAll,
		Size:       m.bytes,
	}.Render())
}

func Wait(
	input io.Reader,
	output io.Writer,
	size int,
) (WaitDecision, error) {
	return waitWithPreview(
		input,
		output,
		size,
		nil,
		0,
		0,
	)
}

func WaitWithPreview(
	input io.Reader,
	output io.Writer,
	data []byte,
	limit int,
	lines int,
) (WaitDecision, error) {
	return waitWithPreview(
		input,
		output,
		len(data),
		data,
		limit,
		lines,
	)
}

func WaitWithPayload(
	input io.Reader,
	output io.Writer,
	payload PreparedPayload,
	limit int,
	lines int,
) (WaitDecision, error) {
	return waitWithMetadata(
		input,
		output,
		len(payload.Data),
		payload.Data,
		limit,
		lines,
		payload.PreviewMetadata(),
	)
}

func waitWithPreview(
	input io.Reader,
	output io.Writer,
	size int,
	data []byte,
	limit int,
	lines int,
) (WaitDecision, error) {
	return waitWithMetadata(
		input,
		output,
		size,
		data,
		limit,
		lines,
		nil,
	)
}

// WaitWithCopyChoice preserves the prepared preview
// while allowing selection of the original capture.
func WaitWithCopyChoice(
	input io.Reader,
	output io.Writer,
	payload PreparedPayload,
	limit int,
	lines int,
	canCopyAll bool,
) (WaitDecision, error) {
	return waitWithMetadata(
		input,
		output,
		len(payload.Data),
		payload.Data,
		limit,
		lines,
		payload.PreviewMetadata(),
		canCopyAll,
	)
}

func waitWithMetadata(
	input io.Reader,
	output io.Writer,
	size int,
	data []byte,
	limit int,
	lines int,
	metadata []string,
	copyAll ...bool,
) (WaitDecision, error) {
	model := newWaitModel(size)
	model.canCopyAll = len(copyAll) > 0 && copyAll[0]
	model.width = terminalWidth(output)
	model.previewData = data
	model.previewLimit = limit
	model.previewLines = lines
	model.previewMetadata = metadata
	model.refreshPreview()

	program := tea.NewProgram(
		model,
		tea.WithInput(input),
		tea.WithOutput(output),
	)

	if err := discardPendingInput(input); err != nil {
		return WaitCancelled, fmt.Errorf(
			"unable to clear pending terminal input: %w",
			err,
		)
	}

	result, err := program.Run()

	if err != nil {
		return WaitCancelled, err
	}

	final, ok := result.(waitModel)

	if !ok || !final.done {
		return WaitCancelled, nil
	}

	return final.decision, nil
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

func terminalWidth(output io.Writer) int {
	if file, ok := output.(*os.File); ok {
		width, _, err := term.GetSize(
			int(file.Fd()),
		)

		if err == nil && width > 0 {
			return width
		}
	}

	return 58
}

func WriteStatus(
	output io.Writer,
	state PillState,
	size int,
) {
	fmt.Fprintln(output, "\n"+StatusPill{
		Theme:   ResolveTheme(),
		State:   state,
		Width:   terminalWidth(output),
		Size:    size,
		Preview: "Payload sent successfully",
	}.Render())
}

func WriteFeedback(
	output io.Writer,
	copied bool,
	size int,
) {
	state := PillCancelled

	if copied {
		state = PillSuccess
	}

	WriteStatus(output, state, size)
}

func WriteCopied(
	output io.Writer,
	data []byte,
	limit int,
) {
	width := terminalWidth(output)

	if limit > width {
		limit = width
	}

	fmt.Fprintln(output, "\n"+StatusPill{
		Theme:   ResolveTheme(),
		State:   PillSuccess,
		Width:   width,
		Size:    len(data),
		Preview: Preview(data, limit),
	}.Render())
}

// WritePreviewResult redraws the final preview and status
// after Bubble Tea has removed its interactive view.
func WritePayloadResult(
	output io.Writer,
	state PillState,
	payload PreparedPayload,
	limit int,
	lines int,
) {
	writePreviewResult(
		output,
		state,
		payload.Data,
		limit,
		lines,
		payload.PreviewMetadata(),
	)
}

func WritePreviewResult(
	output io.Writer,
	state PillState,
	data []byte,
	limit int,
	lines int,
) {
	writePreviewResult(
		output,
		state,
		data,
		limit,
		lines,
		nil,
	)
}

func writePreviewResult(
	output io.Writer,
	state PillState,
	data []byte,
	limit int,
	lines int,
	metadata []string,
) {
	width := terminalWidth(output)

	prefix := RenderPreviewWithMetadata(
		data,
		width,
		limit,
		lines,
		metadata,
	)

	if prefix == "" {
		prefix = "\n"
	}

	fmt.Fprintln(output, prefix+StatusPill{
		Theme: ResolveTheme(),
		State: state,
		Width: width,
		Size:  len(data),
	}.Render())
}

// refreshPreview runs only on initialization and resize.
func (m *waitModel) refreshPreview() {
	m.previewCache = RenderPreviewWithMetadata(
		m.previewData,
		m.width,
		m.previewLimit,
		m.previewLines,
		m.previewMetadata,
	)

	m.previewCached = true
}
