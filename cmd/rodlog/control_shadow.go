package main

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/rodkisten/rodlog/internal/controlplane"
)

type controlShadow struct {
	conn   *net.UnixConn
	done   chan struct{}
	once   sync.Once
	marker string
	path   string
}

func startControlShadow(
	marker string,
) *controlShadow {
	if os.Getenv("RODLOG_CONTROL_ENABLED") != "1" ||
		marker == "" {
		return nil
	}

	path := os.Getenv(controlplane.SocketEnv)

	if !privateControlEndpoint(path) {
		return nil
	}

	conn, err := net.ListenUnixgram(
		"unixgram",
		&net.UnixAddr{
			Name: path,
			Net:  "unixgram",
		},
	)
	if err != nil {
		return nil
	}

	if err := os.Chmod(path, 0600); err != nil {
		_ = conn.Close()
		_ = os.Remove(path)
		return nil
	}

	shadow := &controlShadow{
		conn:   conn,
		done:   make(chan struct{}),
		marker: marker,
		path:   path,
	}

	go shadow.consume()

	return shadow
}

func privateControlEndpoint(path string) bool {
	if !filepath.IsAbs(path) ||
		filepath.Base(path) != "s" {
		return false
	}

	info, err := os.Lstat(filepath.Dir(path))

	if err != nil ||
		!info.IsDir() ||
		info.Mode().Perm() != 0700 {
		return false
	}

	_, err = os.Lstat(path)

	return errors.Is(err, os.ErrNotExist)
}

func (s *controlShadow) consume() {
	defer close(s.done)

	var buffer [controlplane.MaxFrameBytes + 2]byte

	for {
		n, _, err := s.conn.ReadFromUnix(buffer[:])
		if err != nil {
			return
		}

		if n < 2 ||
			n > controlplane.MaxFrameBytes+1 ||
			buffer[n-1] != '\n' {
			continue
		}

		// Shadow mode validates packets without mutating
		// TerminalStream or producing terminal output.
		_, _ = controlplane.Parse(
			s.marker,
			string(buffer[:n-1]),
		)
	}
}

func (s *controlShadow) Close() {
	if s == nil {
		return
	}

	s.once.Do(func() {
		_ = s.conn.SetReadDeadline(time.Now())
		_ = s.conn.Close()
		<-s.done
		_ = os.Remove(s.path)
	})
}
