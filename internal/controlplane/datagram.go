package controlplane

import (
	"bytes"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	SocketEnv = "RODLOG_CONTROL_SOCKET"

	DefaultSendTimeout = 20 * time.Millisecond
)

var ErrDatagram = errors.New(
	"invalid control datagram",
)

type DatagramReceiver struct {
	conn      *net.UnixConn
	directory string
	path      string
	marker    string
	closeOnce sync.Once
	closeErr  error
}

// ListenDatagrams creates a private, session-owned endpoint.
// Callers must close the receiver when the session ends.
func ListenDatagrams(
	marker string,
) (*DatagramReceiver, error) {
	if !validMarker(marker) {
		return nil, ErrMarker
	}

	directory, err := os.MkdirTemp(
		"/tmp",
		"rodlog-control-",
	)
	if err != nil {
		return nil, err
	}

	path := filepath.Join(directory, "s")

	conn, err := net.ListenUnixgram(
		"unixgram",
		&net.UnixAddr{
			Name: path,
			Net:  "unixgram",
		},
	)
	if err != nil {
		_ = os.Remove(directory)
		return nil, err
	}

	receiver := &DatagramReceiver{
		conn:      conn,
		directory: directory,
		path:      path,
		marker:    marker,
	}

	if err := os.Chmod(path, 0600); err != nil {
		_ = receiver.Close()
		return nil, err
	}

	return receiver, nil
}

func (r *DatagramReceiver) Path() string {
	return r.path
}

// Read accepts exactly one complete frame per datagram.
// Invalid packets never contaminate the next packet.
// A single consumer must own Read and its deadlines.
func (r *DatagramReceiver) Read(
	deadline time.Time,
) (Event, error) {
	if err := r.conn.SetReadDeadline(deadline); err != nil {
		return Event{}, err
	}

	var buffer [MaxFrameBytes + 2]byte

	n, _, err := r.conn.ReadFromUnix(buffer[:])
	if err != nil {
		return Event{}, err
	}

	return parseDatagram(
		r.marker,
		buffer[:n],
	)
}

func parseDatagram(
	marker string,
	data []byte,
) (Event, error) {
	if len(data) < 2 ||
		len(data) > MaxFrameBytes+1 ||
		data[len(data)-1] != '\n' {
		return Event{}, ErrDatagram
	}

	frame := data[:len(data)-1]

	if bytes.IndexByte(frame, '\n') >= 0 {
		return Event{}, ErrDatagram
	}

	return Parse(marker, string(frame))
}

func (r *DatagramReceiver) Close() error {
	r.closeOnce.Do(func() {
		r.closeErr = errors.Join(
			r.conn.Close(),
			removeEndpoint(r.path),
			removeEndpoint(r.directory),
		)
	})

	return r.closeErr
}

func removeEndpoint(path string) error {
	err := os.Remove(path)

	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	return err
}

// SendDatagram sends one validated frame with bounded
// connect and write deadlines. It never retries a packet.
func SendDatagram(
	path string,
	marker string,
	frame string,
	timeout time.Duration,
) error {
	if _, err := Parse(marker, frame); err != nil {
		return err
	}

	if timeout <= 0 ||
		timeout > DefaultSendTimeout {
		timeout = DefaultSendTimeout
	}

	deadline := time.Now().Add(timeout)

	dialer := net.Dialer{
		Deadline: deadline,
	}

	conn, err := dialer.Dial(
		"unixgram",
		path,
	)
	if err != nil {
		return err
	}
	defer conn.Close()

	if err := conn.SetWriteDeadline(deadline); err != nil {
		return err
	}

	data := []byte(frame + "\n")

	n, err := conn.Write(data)
	if err != nil {
		return err
	}

	if n != len(data) {
		return ErrDatagram
	}

	return nil
}
