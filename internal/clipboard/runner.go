package clipboard

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sync"
)

type captureBuffer struct {
	mu       sync.Mutex
	data     bytes.Buffer
	limit    int
	overflow bool
}

func (b *captureBuffer) Write(
	data []byte,
) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	remaining := b.limit - b.data.Len()

	if remaining < len(data) {
		b.overflow = true
	}

	if remaining > 0 {
		size := min(remaining, len(data))
		_, _ = b.data.Write(data[:size])
	}

	// Never terminate a command merely because
	// its clipboard capture exceeded the limit.
	return len(data), nil
}

type RunOptions struct {
	Input         io.Reader
	Stdout        io.Writer
	Stderr        io.Writer
	MaxBytes      int
	IncludeStderr bool
	IncludeStatus bool
}

type Result struct {
	Output   []byte
	ExitCode int
	Overflow bool
}

type synchronizedWriter struct {
	mu      *sync.Mutex
	dst     io.Writer
	capture *captureBuffer
}

func (w synchronizedWriter) Write(
	data []byte,
) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.dst != nil {
		n, err := w.dst.Write(data)

		if err != nil {
			return n, err
		}

		if n != len(data) {
			return n, io.ErrShortWrite
		}
	}

	if w.capture != nil {
		return w.capture.Write(data)
	}

	return len(data), nil
}

func Run(
	ctx context.Context,
	args []string,
	opts RunOptions,
) (Result, error) {
	if len(args) == 0 {
		return Result{}, errors.New(
			"missing command",
		)
	}

	limit := opts.MaxBytes

	if limit <= 0 {
		limit = DefaultMaxBytes
	}

	capture := &captureBuffer{
		limit: limit,
	}

	var outputMu sync.Mutex

	command := exec.CommandContext(
		ctx,
		args[0],
		args[1:]...,
	)

	command.Stdin = opts.Input

	command.Stdout = synchronizedWriter{
		mu:      &outputMu,
		dst:     opts.Stdout,
		capture: capture,
	}

	stderr := synchronizedWriter{
		mu:  &outputMu,
		dst: opts.Stderr,
	}

	if opts.IncludeStderr {
		stderr.capture = capture
	}

	command.Stderr = stderr

	err := command.Run()
	code := 0

	if err != nil {
		var exit *exec.ExitError

		if !errors.As(err, &exit) {
			return Result{}, err
		}

		code = exit.ExitCode()

		if code < 0 {
			code = 1
		}
	}

	if opts.IncludeStatus {
		_, _ = fmt.Fprintf(
			capture,
			"\nEXIT STATUS: %d\n",
			code,
		)
	}

	return Result{
		Output:   capture.data.Bytes(),
		ExitCode: code,
		Overflow: capture.overflow,
	}, nil
}
