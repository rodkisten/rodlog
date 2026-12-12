package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/rodkisten/rodlog/prism/dashboard"
	"github.com/rodkisten/rodlog/prism/telemetry"
)

func main() {
	source := dashboard.NewSource()

	input, err := os.Stdin.Stat()

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var keyboard *os.File

	if input.Mode()&os.ModeCharDevice == 0 {
		keyboard, err = os.OpenFile("/dev/tty", os.O_RDWR, 0)

		if err != nil {
			fmt.Fprintln(os.Stderr,
				"Prism requires an interactive terminal:", err)
			os.Exit(1)
		}

		defer keyboard.Close()

		go func() {
			source.Finish(
				telemetry.Read(os.Stdin, source.Observe),
			)
		}()
	} else {
		keyboard = os.Stdin
	}

	program := tea.NewProgram(
		dashboard.NewWithSource(source),
		tea.WithInput(keyboard),
		tea.WithOutput(os.Stdout),
	)

	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
