package components

import (
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type Segment struct {
	Label string
	Count uint64
	Style lipgloss.Style
}

// Distribution renders proportional counts without inventing samples.
func Distribution(segments []Segment, width int) string {
	if width <= 0 {
		return ""
	}

	var total float64

	for _, segment := range segments {
		total += float64(segment.Count)
	}

	if total == 0 {
		return ""
	}

	var out strings.Builder
	var cumulative float64
	used := 0

	for _, segment := range segments {
		cumulative += float64(segment.Count)
		end := int(math.Round(cumulative / total * float64(width)))

		if end > width {
			end = width
		}

		cells := end - used

		if cells > 0 {
			out.WriteString(segment.Style.Render(
				strings.Repeat("━", cells),
			))
		}

		used = end
	}

	return out.String()
}
