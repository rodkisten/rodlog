package rodlog

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/rodkisten/rodlog/internal/pattern"
)

var compactLabSink int
var compactBuildSink *pattern.Engine
var denseBuildSink labAC

func BenchmarkRegexLabCompact(b *testing.B) {
	for _, size := range []int{8, 32, 128, 512, 1024} {
		patterns := labCatalog(size)
		compact, err := pattern.Compile(patterns)
		if err != nil {
			b.Fatal(err)
		}
		dense := newLabAC(patterns)
		for _, tc := range []struct {
			name, line string
		}{
			{"first", "ERROR: " + patterns[0]},
			{"last", "ERROR: " + patterns[size-1]},
			{"miss", "Progress: resolved 42, reused 40, downloaded 2, added 2"},
		} {
			b.Run(fmt.Sprintf("%d/%s/compact-priority", size, tc.name), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(tc.line)))
				for i := 0; i < b.N; i++ {
					compactLabSink = compact.Best(tc.line)
				}
			})
			b.Run(fmt.Sprintf("%d/%s/dense-exists", size, tc.name), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(tc.line)))
				for i := 0; i < b.N; i++ {
					regexLabSink = dense.match(tc.line)
				}
			})
		}
	}
}

func BenchmarkRegexLabBuild(b *testing.B) {
	for _, size := range []int{8, 32, 128, 512, 1024} {
		patterns := labCatalog(size)
		b.Run(fmt.Sprintf("%d/compact", size), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				e, err := pattern.Compile(patterns)
				if err != nil {
					b.Fatal(err)
				}
				compactBuildSink = e
			}
			b.ReportMetric(float64(compactBuildSink.TableBytes()), "transition-B")
			b.ReportMetric(float64(compactBuildSink.States()), "states")
		})
		b.Run(fmt.Sprintf("%d/dense", size), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				denseBuildSink = newLabAC(patterns)
			}
			b.ReportMetric(float64(len(denseBuildSink))*float64(unsafe.Sizeof(labACNode{}.next)), "transition-B")
			b.ReportMetric(float64(len(denseBuildSink)), "states")
		})
	}
}

func TestRegexLabCompactParity(t *testing.T) {
	for _, size := range []int{8, 32, 128, 512, 1024} {
		patterns := labCatalog(size)
		e, err := pattern.Compile(patterns)
		if err != nil {
			t.Fatal(err)
		}
		dense := newLabAC(patterns)
		for _, line := range regexLabCorpus {
			if (e.Best(line) >= 0) != dense.match(line) {
				t.Fatalf("catalog %d: mismatch for %q", size, line)
			}
		}
		t.Logf("catalog=%d states=%d compact transitions=%d B dense transitions=%d B", size, e.States(), e.TableBytes(), len(dense)*int(unsafe.Sizeof(labACNode{}.next)))
	}
}
