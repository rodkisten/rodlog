package rodlog

import "testing"

func TestParseGitProgress(t *testing.T) {
	tests := []struct {
		record string
		want GitProgress
	}{
		{"remote: Counting objects: 100% (42/42), done.\r", GitProgress{Phase: "Counting objects", Remote: true, Percent: 100, Current: 42, Total: 42, Detail: "done.", Done: true}},
		{"Receiving objects: 78% (78/100), 4.20 MiB | 2.10 MiB/s\r", GitProgress{Phase: "Receiving objects", Percent: 78, Current: 78, Total: 100, Detail: "4.20 MiB | 2.10 MiB/s"}},
		{"Writing objects: 100% (3/3), 512 bytes | 512 KiB/s, done.", GitProgress{Phase: "Writing objects", Percent: 100, Current: 3, Total: 3, Detail: "512 bytes | 512 KiB/s, done.", Done: true}},
		{"Resolving deltas: 100% (2/2), done.", GitProgress{Phase: "Resolving deltas", Percent: 100, Current: 2, Total: 2, Detail: "done.", Done: true}},
		{"remote: Compressing objects: 50% (1/2)", GitProgress{Phase: "Compressing objects", Remote: true, Percent: 50, Current: 1, Total: 2}},
		{"Updating files: 100% (1/1), done.", GitProgress{Phase: "Updating files", Percent: 100, Current: 1, Total: 1, Detail: "done.", Done: true}},
		{"Checking out files: 50% (1/2)", GitProgress{Phase: "Checking out files", Percent: 50, Current: 1, Total: 2}},
	}
	for _, tt := range tests {
		t.Run(tt.record, func(t *testing.T) {
			got, ok := ParseGitProgress(tt.record)
			if !ok || got != tt.want {
				t.Fatalf("got %#v, %v; want %#v", got, ok, tt.want)
			}
		})
	}
}

func TestParseGitProgressRejectsUnknown(t *testing.T) {
	for _, record := range []string{
		"fatal: authentication failed",
		"Receiving objects: 101% (1/1)",
		"Receiving objects: 50% (3/2)",
		"Receiving objects: 50% (999999999999999999999/2)",
		"Receiving objects: 50%",
		"remote: arbitrary hook output",
		"",
	} {
		if _, ok := ParseGitProgress(record); ok {
			t.Errorf("unexpected progress: %q", record)
		}
	}
}
