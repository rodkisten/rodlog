package dashboard

import (
	"testing"

	"github.com/rodkisten/rodlog/prism/metrics"
)

func TestStatusFilters(t *testing.T) {
	cases := []struct {
		filter Filter
		status int
		failed bool
		want   bool
	}{
		{FilterAll, 0, false, true},
		{FilterSuccess, 200, false, true},
		{FilterSuccess, 500, false, false},
		{FilterClientError, 401, false, true},
		{FilterClientError, 500, false, false},
		{FilterFailure, 503, false, true},
		{FilterFailure, 0, true, true},
		{FilterFailure, 404, false, false},
		{FilterUnknown, 0, false, true},
		{FilterUnknown, 200, false, false},
	}

	for _, tc := range cases {
		event := metrics.Event{
			Status: tc.status,
			Failed: tc.failed,
		}

		if tc.filter.Match(event) != tc.want {
			t.Errorf("unexpected filter result: %+v", tc)
		}
	}
}

func TestQuery(t *testing.T) {
	event := metrics.Event{
		Origin: "jardim-api",
		Method: "GET",
		Path:   "/v1/spotify",
		Status: 200,
	}

	for _, query := range []string{
		"",
		"spotify",
		"GET spotify",
		"JARDIM 200",
		"200 /v1/",
	} {
		if !matchesQuery(event, query) {
			t.Fatal(query)
		}
	}

	if matchesQuery(event, "spotify 500") {
		t.Fatal("unexpected match")
	}
}
