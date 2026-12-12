package rodlog

import (
	"strings"
	"testing"
)

func TestPrismLogEntryMobile(t *testing.T) {
	entry := prismLogEntry{
		Time:      "09:07:01",
		Namespace: "API",
		Method:    "GET",
		Message:   "/v2/notes",
		Status:    "200",
		Level:     Success,
	}

	got := renderPrismLogEntry(entry, Options{
		ViewportWidth: 32,
	})

	if !strings.Contains(got, "\n  GET /v2/notes") {
		t.Fatalf("expected mobile layout: %q", got)
	}
}

func TestPrismLogEntryDesktop(t *testing.T) {
	got := renderPrismLogEntry(prismLogEntry{
		Method:  "GET",
		Message: "/health",
		Level:   Success,
	}, Options{ViewportWidth: 120})

	if strings.Count(got, "\n") != 1 {
		t.Fatalf("expected single-line layout: %q", got)
	}
}
