package telemetry

import (
	"bufio"
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/rodkisten/rodlog"
	"github.com/rodkisten/rodlog/prism/metrics"
)

const maxRecordBytes = 1024 * 1024

// Read consumes complete JSON records or pretty request lines.
// Each recognized request is observed exactly once.
func Read(
	reader io.Reader,
	observe func(metrics.Event),
) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 32*1024), maxRecordBytes)

	var pending strings.Builder

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if pending.Len() == 0 && line == "{" {
			pending.WriteString(line)
			continue
		}

		if pending.Len() > 0 {
			if pending.Len()+len(line)+1 > maxRecordBytes {
				pending.Reset()
				continue
			}

			pending.WriteByte('\n')
			pending.WriteString(line)

			if !json.Valid([]byte(pending.String())) {
				continue
			}

			line = pending.String()
			pending.Reset()
		}

		if event, ok := rodlog.ParseTelemetry(
			line, time.Now(),
		); ok {
			observe(event)
		}
	}

	return scanner.Err()
}
