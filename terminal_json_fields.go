package rodlog

import "github.com/rodkisten/rodlog/ui"

// Style the original JSON lexeme rather than re-encoding or formatting it.
func jsonFieldRole(key, value string, fallback ui.Role) ui.Role {
	spans := ui.TokenizeField(key, value)
	if len(spans) == 1 && spans[0].Text == value && spans[0].Role != ui.Text {
		// Date rendering can rewrite text; JSON must remain valid and lossless.
		if spans[0].Role == ui.Date || spans[0].Role == ui.Timestamp {
			return ui.Version
		}
		return spans[0].Role
	}
	return fallback
}
