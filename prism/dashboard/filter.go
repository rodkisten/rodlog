package dashboard

import (
	"strconv"
	"strings"

	"github.com/rodkisten/rodlog/prism/metrics"
)

type Filter uint8

const (
	FilterAll Filter = iota
	FilterSuccess
	FilterClientError
	FilterFailure
	FilterUnknown
)

func (f Filter) String() string {
	switch f {
	case FilterSuccess:
		return "2xx"
	case FilterClientError:
		return "4xx"
	case FilterFailure:
		return "Failures"
	case FilterUnknown:
		return "Unknown"
	default:
		return "All"
	}
}

func (f Filter) Match(event metrics.Event) bool {
	switch f {
	case FilterSuccess:
		return event.Status >= 200 && event.Status < 300
	case FilterClientError:
		return event.Status >= 400 && event.Status < 500
	case FilterFailure:
		return event.Failed ||
			event.Status >= 500 && event.Status < 600
	case FilterUnknown:
		return event.Status < 100 || event.Status >= 600
	default:
		return true
	}
}

func matchesQuery(event metrics.Event, query string) bool {
	query = strings.ToLower(strings.TrimSpace(query))

	haystack := strings.ToLower(strings.Join([]string{
		event.Origin,
		event.Method,
		event.Path,
		strconv.Itoa(event.Status),
	}, " "))

	for _, term := range strings.Fields(query) {
		if !strings.Contains(haystack, term) {
			return false
		}
	}

	return true
}
