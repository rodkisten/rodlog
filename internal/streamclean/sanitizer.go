package streamclean

import (
	"bytes"
	"io"
)

var prefix = []byte("\x1b]777;rodlog;")

const maxFrameSize = 64 * 1024

// Writer removes complete Rodlog OSC frames.
// All other bytes are preserved.
type Writer struct {
	dst     io.Writer
	pending []byte
	frame   bool
	closed  bool
	err     error
}

func New(dst io.Writer) *Writer {
	return &Writer{
		dst:     dst,
		pending: make([]byte, 0, 256),
	}
}

func (w *Writer) emit(data []byte) error {
	if len(data) == 0 {
		return nil
	}

	n, err := w.dst.Write(data)

	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}

	return err
}

func (w *Writer) consume(b byte) error {
	w.pending = append(w.pending, b)

	if w.frame {
		size := len(w.pending)

		terminated := b == 7 ||
			(size >= 2 &&
				w.pending[size-2] == 27 &&
				b == '\\')

		if terminated {
			w.pending = w.pending[:0]
			w.frame = false
			return nil
		}

		if size > maxFrameSize {
			err := w.emit(w.pending)
			w.pending = w.pending[:0]
			w.frame = false
			return err
		}

		return nil
	}

	for len(w.pending) > 0 {
		if bytes.HasPrefix(prefix, w.pending) {
			if len(w.pending) == len(prefix) {
				w.frame = true
			}

			return nil
		}

		if err := w.emit(w.pending[:1]); err != nil {
			return err
		}

		w.pending = w.pending[1:]
	}

	return nil
}

func (w *Writer) Write(data []byte) (int, error) {
	if w.closed {
		return 0, io.ErrClosedPipe
	}

	if w.err != nil {
		return 0, w.err
	}

	for i := 0; i < len(data); {
		if len(w.pending) == 0 && !w.frame {
			offset := bytes.IndexByte(data[i:], 27)

			if offset < 0 {
				if err := w.emit(data[i:]); err != nil {
					w.err = err
					return i, err
				}

				return len(data), nil
			}

			if offset > 0 {
				if err := w.emit(
					data[i : i+offset],
				); err != nil {
					w.err = err
					return i, err
				}

				i += offset
			}
		}

		if err := w.consume(data[i]); err != nil {
			w.err = err
			return i, err
		}

		i++
	}

	return len(data), nil
}

// Close flushes incomplete frames unchanged.
// It does not close the underlying writer.
func (w *Writer) Close() error {
	if w.closed {
		return w.err
	}

	w.closed = true

	if w.err != nil {
		return w.err
	}

	w.err = w.emit(w.pending)
	w.pending = nil

	return w.err
}

func Copy(dst io.Writer, src io.Reader) error {
	writer := New(dst)

	if _, err := io.Copy(writer, src); err != nil {
		return err
	}

	return writer.Close()
}
