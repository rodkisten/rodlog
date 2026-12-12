package launcher

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/rodkisten/rodlog/prism/dashboard"
	"github.com/rodkisten/rodlog/prism/telemetry"
)

// Run starts the interactive dashboard with independent telemetry input.
func Run(stdin, stdout *os.File) error {
	source := dashboard.NewSource()

	input, err := stdin.Stat()
	if err != nil {
		return err
	}

	keyboard := stdin

	if input.Mode()&os.ModeCharDevice == 0 {
		keyboard, err = os.OpenFile("/dev/tty", os.O_RDWR, 0)

		if err != nil {
			return fmt.Errorf("prism requires an interactive terminal: %w", err)
		}

		defer keyboard.Close()

		go func() {
			source.Finish(
				telemetry.Read(stdin, source.Observe),
			)
		}()
	}

	program := tea.NewProgram(
		dashboard.NewWithSource(source),
		tea.WithInput(keyboard),
		tea.WithOutput(stdout),
	)

	_, err = program.Run()
	return err
}
