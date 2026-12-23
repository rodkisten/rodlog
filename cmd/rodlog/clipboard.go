package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/rodkisten/rodlog/internal/clipboard"
	"github.com/rodkisten/rodlog/internal/recall"
)

func clipboardMain(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(
			os.Stderr,
			"Usage: rodlog clipboard <write|clean|doctor>",
		)

		return 2
	}

	switch args[0] {
	case "write":
		return clipboardWrite(args[1:])
	case "clean":
		return clipboardClean(args[1:])
	case "doctor":
		return clipboardDoctor()
	default:
		fmt.Fprintln(
			os.Stderr,
			"unknown clipboard command:",
			args[0],
		)

		return 2
	}
}

func clipboardDoctor() int {
	fmt.Printf(
		"STDIN_TTY: %t\n",
		clipboard.IsTTY(os.Stdin),
	)

	fmt.Printf(
		"STDOUT_TTY: %t\n",
		clipboard.IsTTY(os.Stdout),
	)

	fmt.Printf(
		"STDERR_TTY: %t\n",
		clipboard.IsTTY(os.Stderr),
	)

	tty, err := clipboard.OpenTTY()

	if err != nil {
		fmt.Println("CONTROLLING_TTY: unavailable")
		return 1
	}

	defer tty.Close()

	fmt.Println("CONTROLLING_TTY: available")
	fmt.Println("BACKEND: osc52")
	fmt.Println("REMOTE_SUPPORT: unverified")
	fmt.Println("LOCAL_LIMIT: 10485760")
	fmt.Println("OSC52_LIMIT:", clipboard.DefaultOSCMaxBytes)

	return 0
}

func clipboardWrite(args []string) int {
	flags := flag.NewFlagSet(
		"clipboard write",
		flag.ContinueOnError,
	)

	flags.SetOutput(os.Stderr)

	payloadPolicy := clipboard.DefaultPayloadPolicy()

	maxChars := flags.Int(
		"max-chars",
		payloadPolicy.MaxChars,
		"maximum copied characters including footer",
	)

	entire := flags.Bool(
		"entire",
		payloadPolicy.Entire,
		"copy entire output",
	)

	noFooter := flags.Bool(
		"no-truncation-footer",
		!payloadPolicy.Footer,
		"omit truncation footer",
	)

	printPayload := flags.Bool(
		"print-payload",
		false,
		"print prepared clipboard payload",
	)

	raw := flags.Bool(
		"raw", false,
		"preserve all input bytes",
	)

	maxBytes := flags.Int(
		"max-bytes",
		clipboard.DefaultMaxBytes,
		"maximum local capture bytes",
	)

	oscMax := flags.Int(
		"osc-max-bytes",
		clipboard.DefaultOSCMaxBytes,
		"maximum remote clipboard bytes",
	)

	includeStderr := flags.Bool(
		"stderr", true,
		"include command stderr",
	)

	includeStatus := flags.Bool(
		"status", true,
		"include command exit status",
	)

	// Useful for testing or inspecting output
	// without touching the real clipboard.
	printOnly := flags.Bool(
		"print", false,
		"write sanitized content to stdout",
	)

	yes := flags.Bool(
		"yes", false,
		"copy without confirmation",
	)

	flags.BoolVar(
		yes, "y", false,
		"copy without confirmation",
	)

	wait := flags.Bool(
		"wait", false,
		"require interactive confirmation",
	)

	quiet := flags.Bool(
		"quiet", false,
		"disable clipboard feedback",
	)

	previewLimit := flags.Int(
		"preview-limit",
		clipboard.PreviewLimit(),
		"maximum total preview characters; zero disables",
	)

	previewLines := flags.Int(
		"preview-lines",
		clipboard.PreviewLines(),
		"maximum clipboard preview lines; zero disables",
	)

	last := flags.Bool(
		"last", false,
		"copy the last completed command output",
	)

	lastFailed := flags.Bool(
		"last-failed", false,
		"copy the last failed command output",
	)

	var command []string
	options := args

	for i, arg := range args {
		if arg == "--" {
			options = args[:i]
			command = args[i+1:]

			if len(command) == 0 {
				fmt.Fprintln(
					os.Stderr,
					"missing command after --",
				)

				return 2
			}

			break
		}
	}

	if err := flags.Parse(options); err != nil {
		if err == flag.ErrHelp {
			return 0
		}

		return 2
	}

	if *printPayload {
		*printOnly = true
	}

	if *maxChars <= 0 {
		fmt.Fprintln(
			os.Stderr,
			"clipboard: max-chars must be positive",
		)
		return 2
	}

	if *previewLimit < 0 ||
		*previewLimit > clipboard.MaxPreviewLimit {
		fmt.Fprintln(
			os.Stderr,
			"clipboard: invalid preview limit",
		)
		return 2
	}

	if *previewLines < 0 ||
		*previewLines > clipboard.MaxPreviewLines {
		fmt.Fprintln(
			os.Stderr,
			"clipboard: invalid preview line count",
		)
		return 2
	}

	if *maxBytes <= 0 || *oscMax <= 0 {
		fmt.Fprintln(
			os.Stderr,
			"clipboard limits must be positive",
		)

		return 2
	}

	if flags.NArg() > 1 ||
		(len(command) > 0 && flags.NArg() > 0) {
		fmt.Fprintln(
			os.Stderr,
			"choose one file or one command",
		)

		return 2
	}

	if *last && *lastFailed {
		fmt.Fprintln(
			os.Stderr,
			"clipboard: choose last or last-failed",
		)
		return 2
	}

	recallRequested := *last || *lastFailed

	if recallRequested &&
		(flags.NArg() != 0 || len(command) != 0) {
		fmt.Fprintln(
			os.Stderr,
			"clipboard: recall conflicts with file or command",
		)
		return 2
	}

	if flags.NArg() == 0 &&
		len(command) == 0 &&
		clipboard.IsTTY(os.Stdin) {
		recallRequested = true
	}

	if *yes && *wait {
		fmt.Fprintln(
			os.Stderr,
			"clipboard: --yes and --wait conflict",
		)
		return 2
	}

	if *quiet && !*yes && !*printOnly {
		fmt.Fprintln(
			os.Stderr,
			"clipboard: --quiet requires --yes",
		)
		return 2
	}

	opts := clipboard.DefaultOptions()
	opts.MaxBytes = *maxBytes

	if *raw {
		opts.StripANSI = false
		opts.StripMetadata = false
	}

	var recalled recall.Entry

	if recallRequested {
		entry, err := recall.Fetch(
			os.Getenv(recall.SocketEnv),
			*lastFailed,
		)

		if err != nil {
			if !*printOnly && !*quiet {
				if tty, openErr := clipboard.OpenInteractiveTTY(); openErr == nil {
					clipboard.WriteStatus(
						tty,
						clipboard.PillError,
						0,
					)
					tty.Close()
				}
			}

			fmt.Fprintln(os.Stderr, err)
			return 1
		}

		recalled = entry
	}

	var src io.Reader = os.Stdin
	code := 0

	var backend clipboard.Backend
	var terminal *os.File

	if !*printOnly {
		tty, err := clipboard.OpenInteractiveTTY()

		if err != nil {
			fmt.Fprintln(
				os.Stderr,
				"clipboard:", err,
			)

			return 1
		}

		defer tty.Close()
		terminal = tty

		backend = clipboard.OSC52{
			Output:   tty,
			MaxBytes: *oscMax,
		}
	}

	if recallRequested {
		data := recalled.Output

		if *includeStatus && recalled.ExitKnown {
			data = bytes.Clone(data)

			if len(data) > 0 &&
				data[len(data)-1] != '\n' {
				data = append(data, '\n')
			}

			data = fmt.Appendf(
				data,
				"EXIT STATUS: %d\n",
				recalled.ExitCode,
			)
		}

		src = bytes.NewReader(data)

	} else if len(command) > 0 {
		var liveOut io.Writer = os.Stdout

		if *printOnly {
			liveOut = os.Stderr
		}

		result, err := clipboard.Run(
			context.Background(),
			command,
			clipboard.RunOptions{
				Input:         os.Stdin,
				Stdout:        liveOut,
				Stderr:        os.Stderr,
				MaxBytes:      *maxBytes,
				IncludeStderr: *includeStderr,
				IncludeStatus: *includeStatus,
			},
		)

		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}

		code = result.ExitCode

		if result.Overflow {
			fmt.Fprintln(
				os.Stderr,
				"clipboard: capture limit exceeded",
			)

			if code != 0 {
				return code
			}

			return 1
		}

		src = bytes.NewReader(result.Output)
	} else if flags.NArg() == 1 {
		file, err := os.Open(flags.Arg(0))

		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}

		defer file.Close()
		src = file
	} else if clipboard.IsTTY(os.Stdin) {
		fmt.Fprintln(
			os.Stderr,
			"Paste text, then press Ctrl-D to copy.",
		)
	}

	data, err := clipboard.Read(src, opts)
	originalPayload := data

	var preparedPayload clipboard.PreparedPayload

	if err == nil && (!*printOnly || *printPayload) {
		payloadPolicy.MaxChars = *maxChars
		payloadPolicy.MaxBytes = *oscMax
		payloadPolicy.Entire = *entire || *raw
		payloadPolicy.Footer = !*noFooter

		preparedPayload, err = clipboard.PreparePayload(
			data,
			payloadPolicy,
		)

		if err == nil {
			data = preparedPayload.Data
		}
	}

	if err == nil {
		if *printOnly {
			_, err = os.Stdout.Write(data)
		} else {

			if !*yes {
				// Reject oversized payloads before
				// presenting a confirmation prompt.
				if len(data) > *oscMax {
					fmt.Fprintln(
						os.Stderr,
						"clipboard: OSC52 payload exceeds limit",
					)

					if code != 0 {
						return code
					}

					return 1
				}

				decision, waitErr := clipboard.WaitWithCopyChoice(
					terminal,
					terminal,
					preparedPayload,
					*previewLimit,
					*previewLines,
					len(originalPayload) <= *oscMax,
				)

				if waitErr != nil {
					clipboard.WriteStatus(
						terminal,
						clipboard.PillError,
						len(data),
					)

					fmt.Fprintln(
						os.Stderr,
						"clipboard wait:", waitErr,
					)

					if code != 0 {
						return code
					}

					return 1
				}

				if decision == clipboard.WaitConfirmedEntire {
					entirePolicy := payloadPolicy
					entirePolicy.Entire = true

					full, fullErr := clipboard.PreparePayload(
						originalPayload,
						entirePolicy,
					)

					if fullErr != nil {
						clipboard.WriteStatus(
							terminal,
							clipboard.PillError,
							len(originalPayload),
						)

						fmt.Fprintln(
							os.Stderr,
							"clipboard:", fullErr,
						)

						if code != 0 {
							return code
						}

						return 1
					}

					preparedPayload = full
					data = full.Data
					decision = clipboard.WaitConfirmed
				}

				if decision != clipboard.WaitConfirmed {
					clipboard.WritePayloadResult(
						terminal,
						clipboard.PillCancelled,
						preparedPayload,
						*previewLimit,
						*previewLines,
					)

					if code != 0 {
						return code
					}

					return 130
				}
			}

			err = backend.Write(data)

			if err != nil && !*quiet {
				clipboard.WriteStatus(
					terminal,
					clipboard.PillError,
					len(data),
				)
			}

		}
	}

	if err != nil {
		fmt.Fprintln(
			os.Stderr,
			"clipboard:", err,
		)

		if code != 0 {
			return code
		}

		return 1
	}

	if !*printOnly && !*quiet {
		clipboard.WritePayloadResult(
			terminal,
			clipboard.PillSuccess,
			preparedPayload,
			*previewLimit,
			*previewLines,
		)
	}

	return code
}
