package components

import "github.com/charmbracelet/lipgloss"

// Theme defines presentation independently of log adapters.
type Theme struct {
	Text    lipgloss.Style
	Muted   lipgloss.Style
	Accent  lipgloss.Style
	Success lipgloss.Style
	Warning lipgloss.Style
	Error   lipgloss.Style
	Border  lipgloss.Style
}
