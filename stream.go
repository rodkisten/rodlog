package rodlog

import "io"

// Stream exposes the existing incremental processor to multiplexed transports.
// Callers supply complete lines and close each independent stream at EOF.
type Stream struct {
 processor *streamProcessor
}

func (e *Engine) NewStream(dst io.Writer) *Stream {
 return &Stream{processor:newStreamProcessor(e.Options,e.Renderer,dst)}
}

func (s *Stream) WriteLine(line string) error {
 if s.processor.opts.Mode==Raw { _,err:=io.WriteString(s.processor.dst,line);return err }
 return s.processor.processLine([]byte(line))
}

func (s *Stream) Close() error {
 if err:=s.processor.flushAll();err!=nil{return err}
 return s.processor.writeSummary()
}
