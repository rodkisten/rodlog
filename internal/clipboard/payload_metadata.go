package clipboard

import "unicode/utf8"

func (p PreparedPayload) PreviewMetadata() []string {
	rows := []string{
		"Copy: " +
			formatCharacterCount(
				utf8.RuneCount(p.Data),
			) +
			" characters",
	}

	if p.Truncated {
		rows = append(
			rows,
			"Truncated",
			"Omitted: "+
				formatCharacterCount(p.Remaining)+
				" characters",
			"Use --entire for full output",
		)
	} else {
		rows = append(rows, "Entire output")
	}

	return rows
}
