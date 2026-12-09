package rodlog

import (
 "fmt"
 "io"
 "os"
 "strings"

 "github.com/charmbracelet/x/ansi"
 "github.com/mattn/go-isatty"
)

type progressSurface struct { rows, frame int }

func (sp *streamProcessor) interactiveProgress() bool {
 f, ok := sp.dst.(*os.File)
 return ok && sp.opts.Color && sp.opts.ViewportWidth > 0 && os.Getenv("GITHUB_ACTIONS") != "true" && os.Getenv("TERM") != "dumb" && isatty.IsTerminal(f.Fd())
}

func (sp *streamProcessor) clearProgressSurface() error {
 for sp.surface.rows > 0 {
  if _, err := io.WriteString(sp.dst, "\x1b[1A\r\x1b[2K"); err != nil { return err }
  sp.surface.rows--
 }
 return nil
}

func (sp *streamProcessor) drawProgressSurface() error {
 if err := sp.clearProgressSurface(); err != nil { return err }
 frames := []string{"⠋","⠙","⠹","⠸","⠼","⠴","⠦","⠧","⠇","⠏"}
 if sp.opts.ASCIISymbols { frames = []string{"-","\\","|","/"} }
 sp.surface.frame = (sp.surface.frame+1)%len(frames)
 for _, key := range sp.progressOrder[:min(6,len(sp.progressOrder))] {
  p := sp.progress[key]
  line := fmt.Sprintf("%s %s %s: %d items",frames[sp.surface.frame],p.step,p.operation,p.count)
  line = ansi.Truncate(strings.TrimSpace(line),max(1,sp.opts.ViewportWidth-1),"…")
  if _,err := fmt.Fprintln(sp.dst,line); err != nil { return err }
  sp.surface.rows++
 }
 return nil
}
