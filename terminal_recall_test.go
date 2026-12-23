package rodlog

import (
	"bytes"
	"testing"

	"github.com/rodkisten/rodlog/internal/recall"
)

func TestTerminalRecallFragmentation(t *testing.T) {
	begin := "\x1b]777;rodlog;test;begin\x07"
	end := "\x1b]777;rodlog;test;end\x07"

	context := "\x1b]777;rodlog;test;cwd;" +
		"L3RtcA==\x07"

	payload := "\x1b[32mhello\x1b[0m\r\nworld\r\n"

	input := []byte(
		"prompt> " +
			begin +
			context +
			payload +
			end +
			"next> ",
	)

	for size := 1; size <= len(input); size++ {
		session := recall.New(1024)

		stream := TerminalStream{
			Marker:  "test",
			NoColor: true,
			Recall:  session,
		}

		var output bytes.Buffer

		for offset := 0; offset < len(input); {
			stop := min(offset+size, len(input))

			output.Write(
				stream.TransformChunk(
					input[offset:stop],
				),
			)

			offset = stop
		}

		entry, err := session.Last(false)

		if err != nil ||
			string(entry.Output) != payload {
			t.Fatalf(
				"chunk=%d entry=%q err=%v",
				size,
				entry.Output,
				err,
			)
		}

		expected := "prompt> " + payload + "next> "

		if output.String() != expected {
			t.Fatalf(
				"chunk=%d transport changed: %q",
				size,
				output.String(),
			)
		}

		if entry.ExitKnown {
			t.Fatal("invented exit status")
		}
	}
}

func TestTerminalRecallOptional(t *testing.T) {
	stream := TerminalStream{
		Marker:  "test",
		NoColor: true,
	}

	input := "\x1b]777;rodlog;test;begin\x07" +
		"output\n" +
		"\x1b]777;rodlog;test;end\x07"

	got := stream.TransformChunk([]byte(input))

	if string(got) != "output\n" {
		t.Fatalf("unexpected output: %q", got)
	}
}
