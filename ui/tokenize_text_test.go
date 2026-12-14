package ui

import "testing"

func TestSemanticTextTokens(t *testing.T) {
	input := "2026-12-14 18:34:52 171ms 842.41 KiB v19.3.0 https://migos.club."
	spans := TokenizeText(input)
	if Line(Result, Text, spans...).PlainText() != input {
		t.Fatal("literal text changed")
	}
	want := []Role{Date, Timestamp, Duration, Size, Version, URL}
	var got []Role
	for _, span := range spans {
		if span.Role != Text { got = append(got, span.Role) }
	}
	if len(got) != len(want) { t.Fatalf("roles: %v", got) }
	for i := range want {
		if got[i] != want[i] { t.Fatalf("role %d: %v", i, got) }
	}
}
