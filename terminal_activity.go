package rodlog

import (
	"fmt"
	"github.com/charmbracelet/x/ansi"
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
		err  error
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
	ticker := time.NewTicker(40 * time.Millisecond)
	defer ticker.Stop()
	var started time.Time
	visible := false
	previousWidth := 0
	var previousFrame progressFrame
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
		return write([]byte("\r\x1b[2K\x1b[1A\r"))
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
				nextFrame := progressFrame{}
				if wasActive && s.active && !s.activityUnsafe && !s.partial {
					nextFrame = identifyProgressFrame(string(p.data), string(data), s.commandWidth())
				}
				if nextFrame.replaces(previousFrame) {
					if err := write([]byte("\x1b[1A\r\x1b[2K")); err != nil {
						return err
					}
				}
				previousFrame = nextFrame
				if err := write(data); err != nil {
					return err
				}
			}
			if s.active && !wasActive {
				started = time.Now()
			}
			if !s.active {
				started = time.Time{}
				s.stepLabel = ""
				s.stepStarted = time.Time{}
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
			if previousFrame.kind != "" || !s.active || started.IsZero() || now.Sub(started) < 300*time.Millisecond || s.activityUnsafe || s.partial || s.alternate || s.state != 0 || s.styles != 0 || len(s.pending) != 0 {
				continue
			}
			label := "Executando"
			elapsed := now.Sub(started)

			if s.stepLabel != "" && !s.stepStarted.IsZero() {
				label = s.stepLabel
				elapsed = now.Sub(s.stepStarted)
			}

			row := ui.ActivityPill(s.commandWidth(), elapsed, label, color.RGBA{187, 154, 247, 255}, color.RGBA{36, 45, 67, 255})
			if row != "" {
				width := s.commandWidth()
				if visible && previousWidth == width {
					// Keep the static pill untouched. Update only the three dot cells.
					start := strings.Index(row, "\x1b[38;2;")
					// Locate the first explicit dot color sequence, not the cap.
					for start >= 0 {
						end := strings.Index(row[start:], "m")
						if end < 0 {
							start = -1
							break
						}
						if strings.HasPrefix(row[start+end+1:], "●") {
							break
						}
						next := strings.Index(row[start+end+1:], "\x1b[38;2;")
						if next < 0 {
							start = -1
							break
						}
						start += end + 1 + next
					}
					if start >= 0 {
						end := strings.LastIndex(row, "●") + len("●")
						offset := ansi.StringWidth(row[:start])
						if err := write([]byte(fmt.Sprintf("\r\x1b[%dC", offset) + row[start:end] + "\x1b[0m\r")); err != nil {
							return err
						}
					}
				} else {
					prefix := "\r"
					if !visible {
						prefix = "\r\n"
					}
					if err := write([]byte(prefix + row + "\x1b[K\r")); err != nil {
						return err
					}
				}
				previousWidth = width
				visible = true
			} else if err := clear(); err != nil {
				return err
			}
		}
	}
}
