package components

type StatusKind uint8

const (
	StatusNeutral StatusKind = iota
	StatusSuccess
	StatusWarning
	StatusError
)

type Status struct {
	Kind  StatusKind
	Label string
}

func (s Status) Render(theme Theme) string {
	style := theme.Muted
	symbol := "·"

	switch s.Kind {
	case StatusSuccess:
		style, symbol = theme.Success, "✓"
	case StatusWarning:
		style, symbol = theme.Warning, "!"
	case StatusError:
		style, symbol = theme.Error, "×"
	}

	return style.Render(symbol+" ") +
		theme.Text.Render(s.Label)
}
