package rodlog

import (
	"strconv"
	"strings"
)

type progressFrame struct {
	kind, identity string
	step, width int
}

func identifyProgressFrame(raw, rendered string, width int) progressFrame {
	if width < 12 || !strings.HasSuffix(raw, "\r\n") ||
		strings.Count(raw, "\n") != 1 || strings.Count(rendered, "\n") != 1 ||
		!terminalFitsViewport(rendered, width-1) {
		return progressFrame{}
	}
	clean := strings.TrimSuffix(raw, "\r\n")
	if m := terminalDownloadProgress.FindStringSubmatch(clean); m != nil {
		n, err := strconv.Atoi(m[1])
		if err == nil && n <= 100 {
			return progressFrame{"download", m[2], n, width}
		}
	}
	if m := supervisorPoll.FindStringSubmatch(clean); m != nil {
		n, err := strconv.Atoi(m[1])
		total, e := strconv.Atoi(m[2])
		if err == nil && e == nil && total > 0 && n <= total {
			return progressFrame{"supervisor", m[2]+":"+m[3]+":"+m[4]+":"+m[5], n, width}
		}
	}
	return progressFrame{}
}

func (p progressFrame) replaces(previous progressFrame) bool {
	return p.kind != "" && p.kind == previous.kind &&
		p.identity == previous.identity && p.width == previous.width &&
		p.step > previous.step
}
