package main

import (
	"os"
	"strings"

	"github.com/rodkisten/rodlog/internal/controlplane"
)

func runControl(args []string) int {
	if len(args) == 1 &&
		args[0] == "--check-datagram-v1" {
		return 0
	}

	if len(args) != 3 || args[0] != "emit" {
		return 2
	}

	if os.Getenv("RODLOG_CONTROL_ENABLED") != "1" ||
		os.Getenv("RODLOG_MACHINE_OUTPUT") == "1" ||
		os.Getenv("RODLOG_TERMINAL_ACTIVE") != "1" {
		return 0
	}

	path := os.Getenv(controlplane.SocketEnv)
	marker := os.Getenv("RODLOG_TERMINAL_MARKER")

	if path == "" || marker == "" {
		return 0
	}

	frame := strings.Join(
		[]string{"RLC1", marker, args[1], args[2]},
		";",
	)

	_ = controlplane.SendDatagram(
		path,
		marker,
		frame,
		controlplane.DefaultSendTimeout,
	)

	return 0
}
