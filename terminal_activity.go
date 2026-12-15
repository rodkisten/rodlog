package rodlog

import (
	"image/color"
	"io"
	"strings"
	"time"

	"github.com/rodkisten/rodlog/ui"
)

// CopyWithActivity serializes output and transient frames in one writer loop.
// Enable only on an interactive terminal with command boundary markers.
func (s *TerminalStream) CopyWithActivity(dst io.Writer, src io.Reader) error {
	if s.Marker == "" || s.NoColor || s.NoPill {
		return s.Copy(dst, src)
	}
	type packet struct {
		data []byte
		err error
	}
	packets := make(chan packet)
	done := make(chan struct{})
	defer close(done)
	go func() {
		buf := make([]byte, 32768)
		for {
			n, err := src.Read(buf)
			p := packet{append([]byte(nil), buf[:n]...), err}
			select {
			case packets <- p:
			case <-done:
				return
			}
			if err != nil {
				return
			}
		}
	}()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	var started time.Time
	visible := false
	var downloadFrame bool
	write := func(data []byte) error {
		n, err := dst.Write(data)
		if err == nil && n != len(data) {
			return io.ErrShortWrite
		}
		return err
	}
	clear := func() error {
		if !visible {
			return nil
		}
		visible = false
		return write([]byte("\r\x1b[2K"))
	}
	for {
		select {
		case p := <-packets:
			if err := clear(); err != nil {
				return err
			}
			wasActive := s.active
			if len(p.data) > 0 {
				// Only coalesce complete, isolated download records. Mixed chunks
				// and interactive controls retain their original streaming behavior.
				data := s.TransformChunk(p.data)
				nextDownload := s.active && !s.activityUnsafe && !s.partial &&
					terminalDownloadProgress.MatchString(strings.TrimRight(string(p.data), "\r\n")) &&
					strings.Count(string(p.data), "\n") == 1 &&
					terminalFitsViewport(string(data), s.commandWidth()-1)
				if nextDownload && downloadFrame {
					if err := write([]byte("\x1b[1A\r\x1b[2K")); err != nil { return err }
				}
				downloadFrame = nextDownload
				if err := write(data); err != nil {
					return err
				}
			}
			if s.active && !wasActive {
				started = time.Now()
			}
			if !s.active {
				started = time.Time{}
			}
			if p.err != nil {
				if len(s.pending) > 0 {
					if err := write(s.pending); err != nil {
						return err
					}
					s.pending = nil
				}
				if p.err == io.EOF {
					return nil
				}
				return p.err
			}
		case now := <-ticker.C:
			if downloadFrame || !s.active || started.IsZero() || now.Sub(started) < 300*time.Millisecond || s.activityUnsafe || s.partial || s.alternate || s.state != 0 || s.styles != 0 || len(s.pending) != 0 {
				continue
			}
			if err := clear(); err != nil {
				return err
			}
			row := ui.ActivityPill(s.commandWidth(), now.Sub(started), "Executando", color.RGBA{187,154,247,255}, color.RGBA{36,45,67,255})
			if row != "" {
				if err := write([]byte(row+"\r")); err != nil {
					return err
				}
				visible = true
			}
		}
	}
}
