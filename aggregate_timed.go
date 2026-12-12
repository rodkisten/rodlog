package rodlog

import (
	"bufio"
	"context"
	"io"
	"time"
)

const progressFlushInterval = 2 * time.Second

type timedRead struct {
	line []byte
	err  error
}

// processTimed keeps rendering on one goroutine; only reading runs separately.
// Callers retain ownership of src and must close blocking readers on cancellation.
func (sp *streamProcessor) processTimed(ctx context.Context, src io.Reader) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	reads := make(chan timedRead)
	go func() {
		defer close(reads)
		reader := bufio.NewReaderSize(src, defaultReadBufferBytes)
		for {
			line, err := reader.ReadSlice('\n')
			if err == bufio.ErrBufferFull {
				err = nil
			}
			item := timedRead{append([]byte(nil), line...), err}
			select {
			case reads <- item:
			case <-ctx.Done():
				return
			}
			if err != nil {
				return
			}
		}
	}()
	ticker := time.NewTicker(progressFlushInterval)
	defer ticker.Stop()
	var animation <-chan time.Time
	if sp.interactiveProgress() {
		spinner := time.NewTicker(120 * time.Millisecond)
		defer spinner.Stop()
		animation = spinner.C
		defer sp.clearProgressSurface()
	}
	for {
		select {
		case <-ctx.Done():
			_ = sp.clearProgressSurface()
			_ = sp.flushAll()
			return ctx.Err()
		case <-animation:
			if err := sp.drawProgressSurface(); err != nil {
				return err
			}
		case <-ticker.C:
			if err := sp.clearProgressSurface(); err != nil {
				return err
			}

			if err := sp.flushCloudflarePretty(); err != nil {
				return err
			}

			if err := sp.flushCloudflareAssets(); err != nil {
				return err
			}

			if err := sp.flushCloudflarePolling(); err != nil {
				return err
			}
			if err := sp.flushProgress(); err != nil {
				return err
			}
		case item, ok := <-reads:
			if err := sp.clearProgressSurface(); err != nil {
				return err
			}
			if !ok {
				return sp.flushAll()
			}
			if len(item.line) > 0 {
				if err := sp.processLine(item.line); err != nil {
					return err
				}
			}
			if item.err != nil {
				if err := sp.flushAll(); err != nil {
					return err
				}
				if item.err == io.EOF {
					return sp.writeSummary()
				}
				return item.err
			}
		}
	}
}
