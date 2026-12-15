package rodlog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestRenderDataTableViewport(t *testing.T) {
	input := `[{"name":"long-service-name","status":"online","version":"1.2.3"}]`
	got, ok := renderDataTable(input, Options{ViewportWidth: 24})
	if !ok || lipgloss.Width(got) >= 24 || !strings.Contains(got, "online") {
		t.Fatalf("stream table exceeds viewport: %q", got)
	}
}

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
