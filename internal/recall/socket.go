package recall

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const SocketEnv = "RODLOG_RECALL_SOCKET"

const socketTimeout = 3 * time.Second

const maxResponseBytes = 16 * 1024 * 1024

type request struct {
	Operation string `json:"operation"`
}

type response struct {
	Entry *Entry `json:"entry,omitempty"`
	Error string `json:"error,omitempty"`
}

type Server struct {
	listener *net.UnixListener
	session  *Session
	workers  sync.WaitGroup
	closed   chan struct{}
	once     sync.Once
}

func validateSocketPath(path string) error {
	if !filepath.IsAbs(path) ||
		filepath.Clean(path) != path ||
		len(path) > 100 {
		return errors.New(
			"invalid recall socket path",
		)
	}

	info, err := os.Lstat(
		filepath.Dir(path),
	)

	if err != nil {
		return err
	}

	if !info.IsDir() ||
		info.Mode().Perm() != 0700 {
		return errors.New(
			"recall socket requires a private directory",
		)
	}

	return nil
}

func Listen(
	path string,
	session *Session,
) (*Server, error) {
	if session == nil {
		return nil, errors.New(
			"missing recall session",
		)
	}

	if err := validateSocketPath(path); err != nil {
		return nil, err
	}

	listener, err := net.ListenUnix(
		"unix",
		&net.UnixAddr{
			Name: path,
			Net:  "unix",
		},
	)

	if err != nil {
		return nil, err
	}

	listener.SetUnlinkOnClose(true)

	if err := os.Chmod(path, 0600); err != nil {
		listener.Close()
		return nil, err
	}

	server := &Server{
		listener: listener,
		session:  session,
		closed:   make(chan struct{}),
	}

	server.workers.Add(1)

	go server.serve()

	return server, nil
}

func (s *Server) serve() {
	defer s.workers.Done()

	// Bounded concurrency and bounded request lifetime.
	slots := make(chan struct{}, 4)

	for {
		conn, err := s.listener.AcceptUnix()

		if err != nil {
			return
		}

		select {
		case slots <- struct{}{}:
			s.workers.Add(1)

			go func(conn *net.UnixConn) {
				defer s.workers.Done()
				defer func() { <-slots }()
				defer conn.Close()

				s.handle(conn)
			}(conn)

		default:
			conn.Close()
		}
	}
}

func (s *Server) handle(conn net.Conn) {
	_ = conn.SetDeadline(
		time.Now().Add(socketTimeout),
	)

	var req request

	decoder := json.NewDecoder(
		io.LimitReader(conn, 1024),
	)

	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		return
	}

	var result response

	switch req.Operation {
	case "last", "last-failed":
		entry, err := s.session.Last(
			req.Operation == "last-failed",
		)

		if err != nil {
			result.Error = err.Error()
		} else {
			result.Entry = &entry
		}

	default:
		result.Error = "unknown recall operation"
	}

	_ = json.NewEncoder(conn).Encode(result)
}

// Detach releases the transport without destroying session memory.
// The session owner must eventually clear retained output.
func (s *Server) Detach() {
	s.once.Do(func() {
		_ = s.listener.Close()
		s.workers.Wait()
		close(s.closed)
	})
}

// Close terminates the transport and clears retained session output.
// Use Detach instead when transferring transport ownership.
func (s *Server) Close() {
	s.Detach()
	s.session.Clear()
}

func Fetch(
	path string,
	failed bool,
) (Entry, error) {
	if path == "" {
		return Entry{}, errors.New(
			"recall unavailable; start a new Rodlog SSH session",
		)
	}

	if err := validateSocketPath(path); err != nil {
		return Entry{}, err
	}

	info, err := os.Lstat(path)

	if err != nil {
		return Entry{}, err
	}

	if info.Mode()&os.ModeSocket == 0 ||
		info.Mode().Perm() != 0600 {
		return Entry{}, errors.New(
			"invalid recall socket permissions",
		)
	}

	conn, err := net.DialTimeout(
		"unix",
		path,
		socketTimeout,
	)

	if err != nil {
		return Entry{}, err
	}

	defer conn.Close()

	_ = conn.SetDeadline(
		time.Now().Add(socketTimeout),
	)

	operation := "last"

	if failed {
		operation = "last-failed"
	}

	if err := json.NewEncoder(conn).Encode(
		request{Operation: operation},
	); err != nil {
		return Entry{}, err
	}

	var result response

	decoder := json.NewDecoder(
		io.LimitReader(
			conn,
			maxResponseBytes,
		),
	)

	if err := decoder.Decode(&result); err != nil {
		return Entry{}, err
	}

	if result.Error != "" {
		return Entry{}, fmt.Errorf(
			"recall: %s",
			result.Error,
		)
	}

	if result.Entry == nil ||
		len(result.Entry.Output) > DefaultMaxBytes {
		return Entry{}, errors.New(
			"invalid recall response",
		)
	}

	return *result.Entry, nil
}
