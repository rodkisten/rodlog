package rodlog

import "testing"

func TestProjectIdentityColors(t *testing.T) {
	expected := map[string]string{
		"orb":            "#805AD5",
		"jardim":         "#D97736",
		"mosaico":        "#0891B2",
		"userscripts-cf": "#DB2777",
		"rodlog":         "#64748B",
		"rodtui":         "#059669",
	}

	seen := map[string]string{}

	for project, color := range expected {
		actual := ProjectColor(project)

		if actual != color {
			t.Fatalf(
				"%s: got %s, want %s",
				project, actual, color,
			)
		}

		if previous, ok := seen[actual]; ok {
			t.Fatalf(
				"color collision: %s and %s",
				previous, project,
			)
		}

		seen[actual] = project
	}
}

func TestProjectIdentityFallback(t *testing.T) {
	name := "another-repository"

	first := ProjectColor(name)
	second := ProjectColor(name)

	if first == "" || first != second {
		t.Fatal("unstable fallback palette")
	}
}
