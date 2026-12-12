package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// KeyValue aligns secondary metadata within the available width.
type KeyValue struct {
	Key   string
	Value string
}

func (kv KeyValue) Render(theme Theme, width int) string {
	key := theme.Muted.Render(kv.Key)
	value := theme.Text.Render(kv.Value)

	gap := width - lipgloss.Width(key) - lipgloss.Width(value)

	if gap < 1 {
		return key + "\n" + value
	}

	return key + strings.Repeat(" ", gap) + value
}
