package ui

import "time"

// DateLayout accepts Go layouts or common date format aliases.
// Empty and raw preserve the source representation.
func formatSemanticDate(value string, role Role, layout string) string {
	if layout == "" || layout == "raw" {
		return value
	}
	switch layout {
	case "dd/mm/yy":
		layout = "02/01/06"
	case "dd/mm/yyyy":
		layout = "02/01/2006"
	case "yyyy-mm-dd":
		layout = "2006-01-02"
	}
	if role == Date {
		if parsed, err := time.Parse("2006-01-02", value); err == nil {
			return parsed.Format(layout)
		}
	}
	if role == Timestamp {
		if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
			return parsed.Format(layout) + " " + parsed.Format("15:04:05.999999999Z07:00")
		}
	}
	return value
}
