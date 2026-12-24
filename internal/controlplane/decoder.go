package controlplane

import (
	"encoding/base64"
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	MaxMarkerBytes  = 128
	MaxPayloadBytes = 2048
	MaxFrameBytes   = 2304
)

type Kind string

const (
	KindDirectory Kind = "cwd"
	KindStep      Kind = "step"
	KindResult    Kind = "result"
)

var (
	ErrMarker = errors.New(
		"invalid control session marker",
	)
	ErrFrame = errors.New(
		"invalid control frame",
	)
	ErrSession = errors.New(
		"control session mismatch",
	)
	ErrPayload = errors.New(
		"invalid control payload",
	)
)

type Event struct {
	Kind      Kind
	Directory string
	Step      string
	Duration  time.Duration
	ExitCode  uint8
}

type Stats struct {
	Accepted   uint64
	Rejected   uint64
	Oversized  uint64
	Incomplete uint64
}

type Decoder struct {
	marker     string
	buffer     [MaxFrameBytes]byte
	length     int
	discarding bool
	stats      Stats
}

func NewDecoder(marker string) (*Decoder, error) {
	if !validMarker(marker) {
		return nil, ErrMarker
	}

	return &Decoder{
		marker: marker,
	}, nil
}

func validMarker(value string) bool {
	if len(value) == 0 ||
		len(value) > MaxMarkerBytes {
		return false
	}

	for i := 0; i < len(value); i++ {
		c := value[i]

		if !alphaNumeric(c) &&
			c != '_' &&
			c != '.' &&
			c != '-' {
			return false
		}
	}

	return true
}

func alphaNumeric(c byte) bool {
	return c >= 'a' && c <= 'z' ||
		c >= 'A' && c <= 'Z' ||
		c >= '0' && c <= '9'
}

func validPayload(value string) bool {
	if len(value) == 0 ||
		len(value) > MaxPayloadBytes {
		return false
	}

	for i := 0; i < len(value); i++ {
		c := value[i]

		if !alphaNumeric(c) &&
			!strings.ContainsRune(
				"_./+=:-",
				rune(c),
			) {
			return false
		}
	}

	return true
}

func decimal(value string) bool {
	if value == "" {
		return false
	}

	for i := 0; i < len(value); i++ {
		if value[i] < '0' ||
			value[i] > '9' {
			return false
		}
	}

	return true
}

// Parse validates one frame without its trailing LF.
func Parse(marker, frame string) (Event, error) {
	if !validMarker(marker) {
		return Event{}, ErrMarker
	}

	if len(frame) > MaxFrameBytes {
		return Event{}, ErrFrame
	}

	fields := strings.SplitN(frame, ";", 4)

	if len(fields) != 4 ||
		fields[0] != "RLC1" {
		return Event{}, ErrFrame
	}

	if fields[1] != marker {
		return Event{}, ErrSession
	}

	payload := fields[3]

	if !validPayload(payload) {
		return Event{}, ErrPayload
	}

	switch Kind(fields[2]) {
	case KindDirectory:
		return parseDirectory(payload)

	case KindStep:
		return Event{
			Kind: KindStep,
			Step: payload,
		}, nil

	case KindResult:
		return parseResult(payload)

	default:
		return Event{}, ErrFrame
	}
}

func parseDirectory(payload string) (Event, error) {
	raw, err := base64.StdEncoding.Strict().
		DecodeString(payload)

	if err != nil || len(raw) == 0 {
		return Event{}, ErrPayload
	}

	directory := string(raw)

	if !filepath.IsAbs(directory) {
		return Event{}, ErrPayload
	}

	for _, c := range raw {
		if c < 32 || c == 127 {
			return Event{}, ErrPayload
		}
	}

	return Event{
		Kind:      KindDirectory,
		Directory: directory,
	}, nil
}

func parseResult(payload string) (Event, error) {
	duration, exitCode, ok := strings.Cut(
		payload,
		":",
	)

	if !ok ||
		!decimal(duration) ||
		!decimal(exitCode) {
		return Event{}, ErrPayload
	}

	ns, err := strconv.ParseUint(
		duration,
		10,
		63,
	)

	if err != nil {
		return Event{}, ErrPayload
	}

	code, err := strconv.ParseUint(
		exitCode,
		10,
		8,
	)

	if err != nil {
		return Event{}, ErrPayload
	}

	return Event{
		Kind:     KindResult,
		Duration: time.Duration(ns),
		ExitCode: uint8(code),
	}, nil
}

// Feed consumes arbitrary stream fragments.
//
// Events are delivered synchronously to the caller.
// The decoder never retains an unbounded event queue.
//
// A Decoder must have a single owner.
func (d *Decoder) Feed(
	chunk []byte,
	emit func(Event),
) {
	for _, c := range chunk {
		if c == '\n' {
			d.finishFrame(emit)
			continue
		}

		if d.discarding {
			continue
		}

		if d.length == len(d.buffer) {
			d.length = 0
			d.discarding = true
			d.stats.Oversized++
			d.stats.Rejected++
			continue
		}

		d.buffer[d.length] = c
		d.length++
	}
}

func (d *Decoder) finishFrame(
	emit func(Event),
) {
	if d.discarding {
		d.discarding = false
		d.length = 0
		return
	}

	frame := string(d.buffer[:d.length])
	d.length = 0

	event, err := Parse(d.marker, frame)

	if err != nil {
		d.stats.Rejected++
		return
	}

	d.stats.Accepted++

	if emit != nil {
		emit(event)
	}
}

// Finish discards an incomplete frame at EOF.
func (d *Decoder) Finish() {
	if d.length != 0 || d.discarding {
		d.stats.Incomplete++

		if !d.discarding {
			d.stats.Rejected++
		}
	}

	d.length = 0
	d.discarding = false
}

func (d *Decoder) Stats() Stats {
	return d.stats
}

func (d *Decoder) BufferedBytes() int {
	return d.length
}
