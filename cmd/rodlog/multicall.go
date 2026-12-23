package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/rodkisten/rodlog/internal/streamclean"
)

func multicallCommand(
	executable string,
	args []string,
) ([]string, bool) {
	switch filepath.Base(executable) {
	case "cw":
		return append(
			[]string{"clipboard", "write"},
			args...,
		), true

	case "rodlog-clean":
		return append(
			[]string{"clipboard", "clean"},
			args...,
		), true

	default:
		return args, false
	}
}

func dispatchMulticall() {
	args, matched := multicallCommand(
		os.Args[0],
		os.Args[1:],
	)

	if matched {
		os.Args = append(
			[]string{"rodlog"},
			args...,
		)
	}
}

func clipboardClean(args []string) int {
	if len(args) != 0 {
		if len(args) == 1 &&
			(args[0] == "--help" ||
				args[0] == "-h") {
			fmt.Println(
				"Usage: rodlog clipboard clean < input",
			)
			return 0
		}

		fmt.Fprintln(
			os.Stderr,
			"clipboard clean: unexpected arguments",
		)

		return 2
	}

	if err := streamclean.Copy(
		os.Stdout,
		os.Stdin,
	); err != nil {
		fmt.Fprintln(
			os.Stderr,
			"clipboard clean:", err,
		)

		return 1
	}

	return 0
}
