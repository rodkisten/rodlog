package clipboard

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"

	"github.com/charmbracelet/x/ansi"
	"github.com/rodkisten/rodlog/internal/streamclean"
)

const DefaultMaxBytes = 10 * 1024 * 1024

// Conservative initial OSC payload limit.
// Local capture and remote transport have separate limits.
const DefaultOSCMaxBytes = 1024 * 1024

var ErrLimit = errors.New(
	"clipboard capture exceeds configured limit",
)

type Options struct {
	MaxBytes      int
	StripANSI     bool
	StripMetadata bool
}

func DefaultOptions() Options {
	return Options{
		MaxBytes:      DefaultMaxBytes,
		StripANSI:     true,
		StripMetadata: true,
	}
}

func Read(
	src io.Reader,
	opts Options,
) ([]byte, error) {
	limit := opts.MaxBytes

	if limit <= 0 {
		limit = DefaultMaxBytes
	}

	data, err := io.ReadAll(
		io.LimitReader(src, int64(limit)+1),
	)

	if err != nil {
		return nil, err
	}

	if len(data) > limit {
		return nil, ErrLimit
	}

	if opts.StripMetadata {
		var clean bytes.Buffer

		if err := streamclean.Copy(
			&clean,
			bytes.NewReader(data),
		); err != nil {
			return nil, err
		}

		data = clean.Bytes()
	}

	if opts.StripANSI {
		data = []byte(
			ansi.Strip(string(data)),
		)
	}

	return data, nil
}

type Backend interface {
	Name() string
	Write([]byte) error
}

type OSC52 struct {
	Output   io.Writer
	MaxBytes int
}

func (OSC52) Name() string {
	return "osc52"
}

func (b OSC52) Write(data []byte) error {
	limit := b.MaxBytes

	if limit <= 0 {
		limit = DefaultOSCMaxBytes
	}

	if len(data) > limit {
		return fmt.Errorf(
			"%w: OSC52 payload %d > %d bytes",
			ErrLimit,
			len(data),
			limit,
		)
	}

	if b.Output == nil {
		return errors.New(
			"OSC52 requires a terminal output",
		)
	}

	encoded := base64.StdEncoding.EncodeToString(
		data,
	)

	frame := "\x1b]52;c;" + encoded + "\x07"

	n, err := io.WriteString(b.Output, frame)

	if err == nil && n != len(frame) {
		return io.ErrShortWrite
	}

	return err
}

func Copy(
	backend Backend,
	src io.Reader,
	opts Options,
) (int, error) {
	data, err := Read(src, opts)

	if err != nil {
		return 0, err
	}

	if err := backend.Write(data); err != nil {
		return 0, err
	}

	return len(data), nil
}
