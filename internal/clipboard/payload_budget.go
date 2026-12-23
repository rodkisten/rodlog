package clipboard

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

const DefaultPayloadMaxChars = 50000

var ErrPayloadBudget = errors.New(
	"clipboard budget cannot fit truncation footer",
)

type PayloadPolicy struct {
	MaxChars int
	MaxBytes int
	Entire   bool
	Footer   bool
}

type PreparedPayload struct {
	Data      []byte
	Total     int
	Retained  int
	Remaining int
	Truncated bool
}

func payloadEnvBool(
	name string,
	fallback bool,
) bool {
	value := os.Getenv(name)

	if value == "" {
		return fallback
	}

	switch strings.ToLower(value) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func DefaultPayloadPolicy() PayloadPolicy {
	maxChars := DefaultPayloadMaxChars

	if value, err := strconv.Atoi(
		os.Getenv("RODLOG_CLIPBOARD_MAX_CHARS"),
	); err == nil && value > 0 {
		maxChars = value
	}

	return PayloadPolicy{
		MaxChars: maxChars,
		MaxBytes: DefaultOSCMaxBytes,
		Entire: payloadEnvBool(
			"RODLOG_CLIPBOARD_ENTIRE",
			false,
		),
		Footer: payloadEnvBool(
			"RODLOG_CLIPBOARD_TRUNCATION_FOOTER",
			true,
		),
	}
}

func truncationFooter(remaining int) string {
	return fmt.Sprintf(
		"\n\n(mais %d caracteres restantes)\n",
		remaining,
	)
}

// PreparePayload never modifies the original capture.
// Character limits count Unicode code points.
// Byte limits apply to the complete decoded OSC52 payload.
func PreparePayload(
	data []byte,
	policy PayloadPolicy,
) (PreparedPayload, error) {
	total := utf8.RuneCount(data)

	result := PreparedPayload{
		Total: total,
	}

	if policy.MaxBytes <= 0 {
		return result, ErrPayloadBudget
	}

	if policy.Entire {
		if len(data) > policy.MaxBytes {
			return result, fmt.Errorf(
				"%w: OSC52 payload %d > %d bytes",
				ErrLimit,
				len(data),
				policy.MaxBytes,
			)
		}

		result.Data = data
		result.Retained = total

		return result, nil
	}

	if policy.MaxChars <= 0 {
		return result, ErrPayloadBudget
	}

	if total <= policy.MaxChars &&
		len(data) <= policy.MaxBytes {
		result.Data = data
		result.Retained = total

		return result, nil
	}

	// Truncating invalid UTF-8 or binary input could
	// silently corrupt it. Require explicit entire mode.
	if !utf8.Valid(data) {
		return result, errors.New(
			"cannot truncate invalid UTF-8; use --entire",
		)
	}

	// Find the largest prefix fitting both budgets.
	// Footer size is recalculated for each candidate.
	offset := 0
	retained := 0
	bestOffset := -1
	bestCount := 0
	bestFooter := ""

	for {
		remaining := total - retained
		footer := ""

		if policy.Footer && remaining > 0 {
			footer = truncationFooter(remaining)
		}

		if retained+utf8.RuneCountInString(footer) <=
			policy.MaxChars &&
			offset+len(footer) <= policy.MaxBytes {
			bestOffset = offset
			bestCount = retained
			bestFooter = footer
		}

		if offset == len(data) ||
			retained >= policy.MaxChars ||
			offset >= policy.MaxBytes {
			break
		}

		_, size := utf8.DecodeRune(data[offset:])

		offset += size
		retained++
	}

	if bestOffset < 0 {
		return result, ErrPayloadBudget
	}

	result.Data = make(
		[]byte,
		0,
		bestOffset+len(bestFooter),
	)

	result.Data = append(
		result.Data,
		data[:bestOffset]...,
	)

	result.Data = append(
		result.Data,
		bestFooter...,
	)

	result.Retained = bestCount
	result.Remaining = total - bestCount
	result.Truncated = result.Remaining > 0

	return result, nil
}
