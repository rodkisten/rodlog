package rodlog

import (
 "bytes"
 "context"
 "strings"
 "testing"
)

func TestCompactProgressSizes(t *testing.T) {
 input := "#12 0.455 Downloading a (4.2MiB)\n#12 0.459 Downloading b (5.4MiB)\n#13 0.500 Downloading c (1MiB)\nERROR failed\n"
 var out bytes.Buffer
 err := New(Options{Mode: Transform, Detail: DetailCompact}).Process(context.Background(), strings.NewReader(input), &out)
 if err != nil { t.Fatal(err) }
 for _, want := range []string{"#12 Downloading: 2 items", "9.6 MiB", "#13 Downloading c (1MiB)", "ERROR failed"} {
  if !strings.Contains(out.String(), want) { t.Errorf("missing %q in %q", want, out.String()) }
 }
}

func TestVerboseProgressPreserved(t *testing.T) {
 input := "Downloading a (1MiB)\nDownloading b (2MiB)\n"
 var out bytes.Buffer
 err := New(Options{Mode: Transform, Detail: DetailVerbose}).Process(context.Background(), strings.NewReader(input), &out)
 if err != nil { t.Fatal(err) }
 if out.String() != input { t.Fatalf("unexpected output: %q", out.String()) }
}
