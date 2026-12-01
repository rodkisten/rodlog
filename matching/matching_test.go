package matching

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestDamerau(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want int
	}{
		{"statsu", "status", 1}, {"biuld", "build", 1}, {"checkout", "chekout", 1},
		{"kitten", "sitting", 3}, {"", "go", 2}, {"go", "go", 0}, {"CA", "ABC", 2},
		{"ação", "açã", 1}, {"éa", "aé", 1},
	} {
		if got := DamerauLevenshtein(tc.a, tc.b); got != tc.want {
			t.Errorf("%q → %q: %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestHybrid(t *testing.T) {
	exact := Score("status", Candidate{Name: "status"})
	typo := Score("statsu", Candidate{Name: "status", Context: 1})
	unrelated := Score("statsu", Candidate{Name: "deploy", Context: 1})
	if exact.Score != 1 || typo.Score <= unrelated.Score {
		t.Fatalf("unexpected scores: %+v %+v %+v", exact, typo, unrelated)
	}
	if Score("git", Candidate{Name: "git", Context: 99, Frequency: 99}).Score != 1 {
		t.Fatal("exact match should remain perfect")
	}
}

func TestScoreBoundedSignals(t *testing.T) {
	for _, signal := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), -1, 2} {
		r := Score("statsu", Candidate{Name: "status", Context: signal, Frequency: signal})
		if math.IsNaN(r.Score) || r.Score < 0 || r.Score > 1 {
			t.Fatalf("invalid score for signal %v: %+v", signal, r)
		}
	}
}

func TestSuggestConservative(t *testing.T) {
	for _, tc := range []struct {
		query string
		names []string
		want  string
	}{
		{"statsu", []string{"status", "deploy"}, "status"},
		{"statsu", []string{"status", "STATUS"}, "status"},
		{"status", []string{"statsu", "STATUS"}, ""},
		{"abc", []string{"abcd", "abce"}, ""},
		{"ab", []string{"abc"}, ""},
		{strings.Repeat("a", 129), []string{"abc"}, ""},
	} {
		if got := Suggest(tc.query, tc.names); got != tc.want {
			t.Errorf("Suggest(%q, %v) = %q, want %q", tc.query, tc.names, got, tc.want)
		}
	}
}

func BenchmarkDamerau(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		DamerauLevenshtein("subcomamnd", "subcommand")
	}
}

func BenchmarkSuggestCatalog(b *testing.B) {
	for _, size := range []int{32, 256, 1024} {
		names := make([]string, size)
		for i := range names {
			names[i] = fmt.Sprintf("command%04d", i)
		}
		names[size-1] = "subcommand"
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				Suggest("subcomamnd", names)
			}
		})
	}
}
