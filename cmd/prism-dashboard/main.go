package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/rodkisten/rodlog/prism/dashboard"
)

func main() {
	program := tea.NewProgram(dashboard.New())

	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
