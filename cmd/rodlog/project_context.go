package main

import (
	"fmt"
	"io"
	"os"

	"github.com/rodkisten/rodlog"
)

func runProjectContext(
	args []string,
	stdout io.Writer,
	stderr io.Writer,
) int {
	cwd, err := os.Getwd()

	if err != nil {
		return 1
	}

	mode := "--prompt"

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--prompt", "--color", "--segments":
			mode = args[i]

		case "--cwd":
			i++

			if i >= len(args) {
				return 2
			}

			cwd = args[i]

		default:
			fmt.Fprintln(stderr, "unknown context option")
			return 2
		}
	}

	path, _ := findConfigPath(nil)
	config, _ := loadConfig(path)

	context := rodlog.ResolveWorkspaceContext(
		cwd,
		config.Project,
		config.Projects,
	)

	if mode == "--segments" {
		project, workspace, color, muted := context.PromptParts()

		fmt.Fprintf(
			stdout,
			"%s|%s|%s|%s\\n",
			project,
			workspace,
			color,
			muted,
		)
	} else if mode == "--color" {
		fmt.Fprintln(stdout, context.Project.Color)
	} else {
		fmt.Fprintln(stdout, context.PromptLabel())
	}

	return 0
}
