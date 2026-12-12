package rodlog

import (
	"io"
	"strings"
)

type cloudflarePrettyBuffer struct {
	entry cloudflarePrettyConsole
	lines []string
	bytes int
}

// cloudflareObjectPending tracks nested delimiters outside quoted strings.
func cloudflareObjectPending(input string) bool {
	var stack []rune
	var quote rune
	escaped := false

	for _, char := range input {
		if quote != 0 {
			if escaped {
				escaped = false
				continue
			}
			if char == '\\' {
				escaped = true
				continue
			}
			if char == quote {
				quote = 0
			}
			continue
		}

		switch char {
		case '\'', '"', '`':
			quote = char
		case '{', '[':
			stack = append(stack, char)
		case '}', ']':
			if len(stack) == 0 {
				return false
			}

			last := stack[len(stack)-1]

			if (last == '{' && char != '}') ||
				(last == '[' && char != ']') {
				return false
			}

			stack = stack[:len(stack)-1]
		}
	}

	return len(stack) > 0 || quote != 0
}

// flushCloudflarePretty preserves incomplete records without interpretation.
func (sp *streamProcessor) flushCloudflarePretty() error {
	pending := sp.cloudflarePretty
	sp.cloudflarePretty = cloudflarePrettyBuffer{}

	if len(pending.lines) == 0 {
		return nil
	}

	if cloudflareObjectPending(pending.entry.Payload) {
		if err := sp.flushCloudflareAssets(); err != nil {
			return err
		}

		_, err := io.WriteString(
			sp.dst,
			strings.Join(pending.lines, ""),
		)
		return err
	}

	if handled, err := sp.bufferCloudflareAsset(
		pending.entry,
	); handled || err != nil {
		return err
	}

	return sp.emitPrism(wrapViewport(
		renderCloudflarePrettyConsole(pending.entry, sp.opts),
		sp.opts.ViewportWidth,
	))
}

// bufferCloudflarePretty owns complete Wrangler console records.
func (sp *streamProcessor) bufferCloudflarePretty(
	text string,
) (bool, error) {
	if !sp.isDefaultColoredTransform() ||
		sp.opts.Detail != DetailCompact ||
		(sp.opts.Tool != Wrangler && sp.currentTool != Wrangler) {
		return false, nil
	}

	entry, recognized := parseCloudflarePrettyConsole(text)
	pending := &sp.cloudflarePretty

	if len(pending.lines) > 0 {
		boundary := recognized ||
			parseCloudflareTail(text) != nil ||
			len(pending.lines) >= maxCardLines ||
			pending.bytes+len(text) > maxCardBytes

		clean := strings.TrimSpace(text)

		continuation := clean == "" ||
			strings.HasPrefix(text, " ") ||
			strings.HasPrefix(text, "\t") ||
			strings.HasPrefix(clean, "}") ||
			strings.HasPrefix(clean, "]")

		if boundary || !continuation {
			if err := sp.flushCloudflarePretty(); err != nil {
				return true, err
			}
		} else {
			pending.lines = append(pending.lines, text)
			pending.bytes += len(text)
			pending.entry.Payload += "\n" + stripANSITrimmed(text)

			if !cloudflareObjectPending(pending.entry.Payload) {
				return true, sp.flushCloudflarePretty()
			}

			return true, nil
		}
	}

	if !recognized {
		return false, nil
	}

	if err := sp.flushCloudflarePolling(); err != nil {
		return true, err
	}

	if len(text) > maxCardBytes {
		_, err := io.WriteString(sp.dst, text)
		return true, err
	}

	sp.cloudflarePretty = cloudflarePrettyBuffer{
		entry: entry,
		lines: []string{text},
		bytes: len(text),
	}

	if !cloudflareObjectPending(entry.Payload) {
		return true, sp.flushCloudflarePretty()
	}

	return true, nil
}
