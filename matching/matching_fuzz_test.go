package matching

import (
	"strings"
	"testing"
)

func FuzzDistanceScratch(f *testing.F) {
	f.Add("CA", "ABC", "ação")
	f.Add("statsu", "status", "")
	f.Add("éa", "aé", "界")
	f.Add("", "", "go")
	f.Fuzz(func(t *testing.T, a, b, c string) {
		if len(a) > 256 || len(b) > 256 || len(c) > 256 {
			t.Skip("bound quadratic distance computation")
		}
		x, y, z := []rune(strings.ToLower(a)), []rune(strings.ToLower(b)), []rune(strings.ToLower(c))
		var scratch distanceScratch
		for _, pair := range [][2][]rune{{x, y}, {z, x}, {y, z}, {x, x}, {y, x}, {x, y}} {
			u, v := pair[0], pair[1]
			got := scratch.distance(u, v)
			want := damerauLevenshteinRunes(u, v)
			if got != want {
				t.Fatalf("reused scratch: %d, fresh: %d", got, want)
			}
			if got < abs(len(u)-len(v)) || got > max(len(u), len(v)) {
				t.Fatalf("distance outside bounds: %d", got)
			}
			if got != damerauLevenshteinRunes(v, u) {
				t.Fatal("distance is not symmetric")
			}
			if slicesEqual(u, v) && got != 0 {
				t.Fatal("identical inputs must have zero distance")
			}
		}
		if scratch.distance(x, z) > scratch.distance(x, y)+scratch.distance(y, z) {
			t.Fatal("triangle inequality violated")
		}
	})
}
