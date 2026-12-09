package rodlog

import "testing"

func TestResolvePalette(t *testing.T) {
	input := NamedPalette{"brand": "#00ADD8", "accent": "brand", "link": "accent"}
	got, err := ResolvePalette(input)
	if err != nil {
		t.Fatal(err)
	}
	want, err := ColorSGR("#00ADD8", false)
	if err != nil {
		t.Fatal(err)
	}
	if got["link"] != want || input["link"] != "accent" {
		t.Fatalf("unexpected palette: %v", got)
	}
	if value, err := got.ResolveColor("link"); err != nil || value != want {
		t.Fatalf("resolve: %q %v", value, err)
	}
}

func TestResolvePaletteInvalid(t *testing.T) {
	for _, input := range []NamedPalette{
		{"a": "b", "b": "a"},
		{"a": "a"},
		{"a": "not-a-real-color"},
		{"a": ""},
		{"": "#00ADD8"},
	} {
		if _, err := ResolvePalette(input); err == nil {
			t.Errorf("accepted invalid palette %v", input)
		}
	}
}
