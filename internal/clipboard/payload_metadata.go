package clipboard

import (
	"fmt"
	"unicode/utf8"
)

func (p PreparedPayload) PreviewMetadata() []string {
	rows := []string{
		fmt.Sprintf(
			"Copy: %d characters",
			utf8.RuneCount(p.Data),
		),
	}

	if p.Truncated {
		rows = append(
			rows,
			fmt.Sprintf(
				"Omitted: %d characters",
				p.Remaining,
			),
			"Use --entire for full output",
		)
	} else {
		rows = append(rows, "Entire output")
	}

	return rows
}
