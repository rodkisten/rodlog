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

func TestTerminalRecallExitStatus(t *testing.T) {
	session := recall.New(1024)

	stream := TerminalStream{
		Marker:  "test",
		NoColor: true,
		Recall:  session,
	}

	begin := "\x1b]777;rodlog;test;begin\x07"
	end := "\x1b]777;rodlog;test;end\x07"
	event := "\x1b]777;rodlog;test;cwd;recall:"

	input := begin +
		"build failed\n" +
		event + "exit:7\x07" +
		end

	for _, b := range []byte(input) {
		stream.TransformChunk([]byte{b})
	}

	entry, err := session.Last(true)

	if err != nil ||
		!entry.ExitKnown ||
		entry.ExitCode != 7 ||
		string(entry.Output) != "build failed\n" {
		t.Fatalf("entry=%+v err=%v", entry, err)
	}

	stream.TransformChunk([]byte(
		begin + "success\n" +
			event + "exit:0\x07" + end,
	))

	entry, err = session.Last(false)

	if err != nil ||
		!entry.ExitKnown ||
		entry.ExitCode != 0 {
		t.Fatal("exit status was not reset")
	}

	entry, err = session.Last(true)

	if err != nil || entry.ExitCode != 7 {
		t.Fatal("last failure lost")
	}
}

func TestTerminalRecallExcludedCommand(t *testing.T) {
	session := recall.New(1024)

	stream := TerminalStream{
		Marker:  "test",
		NoColor: true,
		Recall:  session,
	}

	begin := "\x1b]777;rodlog;test;begin\x07"
	end := "\x1b]777;rodlog;test;end\x07"
	event := "\x1b]777;rodlog;test;cwd;recall:"

	stream.TransformChunk([]byte(
		begin + "original\n" + end,
	))

	input := begin +
		event + "exclude\x07" +
		"clipboard feedback\n" +
		event + "exit:0\x07" +
		end

	var output bytes.Buffer

	for _, b := range []byte(input) {
		output.Write(
			stream.TransformChunk([]byte{b}),
		)
	}

	if output.String() != "clipboard feedback\n" {
		t.Fatal("excluded output was not forwarded")
	}

	entry, err := session.Last(false)

	if err != nil ||
		string(entry.Output) != "original\n" {
		t.Fatal("clipboard replaced last capture")
	}
}

func TestTerminalRecallAlternateScreen(t *testing.T) {
	session := recall.New(1024)

	stream := TerminalStream{
		Marker:  "test",
		NoColor: true,
		Recall:  session,
	}

	begin := "\x1b]777;rodlog;test;begin\x07"
	end := "\x1b]777;rodlog;test;end\x07"

	stream.TransformChunk([]byte(
		begin + "original\n" + end,
	))

	input := begin +
		"\x1b[?1049h" +
		"interactive content" +
		"\x1b[?1049l" +
		end

	stream.TransformChunk([]byte(input))

	entry, err := session.Last(false)

	if err != nil ||
		string(entry.Output) != "original\n" {
		t.Fatal("alternate screen replaced capture")
	}
}

func TestTerminalRecallInvalidStatus(t *testing.T) {
	for _, value := range []string{
		"-1",
		"256",
		"abc",
		"01",
		"",
	} {
		session := recall.New(1024)

		stream := TerminalStream{
			Marker:  "test",
			NoColor: true,
			Recall:  session,
		}

		input := "\x1b]777;rodlog;test;begin\x07" +
			"output\n" +
			"\x1b]777;rodlog;test;cwd;recall:exit:" +
			value + "\x07" +
			"\x1b]777;rodlog;test;end\x07"

		stream.TransformChunk([]byte(input))

		entry, err := session.Last(false)

		if err != nil || entry.ExitKnown {
			t.Fatalf("accepted invalid status %q", value)
		}
	}
}
