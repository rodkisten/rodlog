package rodlog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestJSONTableWidth(t *testing.T) {
	input := `[{"name":"a-long-service-name","status":"online","version":"1.2.3"},{"name":"second","status":"offline","version":"2.0.0"}]`
	for _, width := range []int{12, 40, 58, 80, 120} {
		got, ok := JSONTableWidth(input, false, width)
		if !ok || lipgloss.Width(got) >= width {
			t.Fatalf("invalid layout at %d: %q", width, got)
		}
		if !strings.Contains(got, "online") || !strings.Contains(got, "offline") {
			t.Fatalf("missing values at %d", width)
		}
	}
}
