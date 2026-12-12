package rodlog

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCloudflarePollingCountAndOrder(t *testing.T) {
	request := "[API] GET https://jardim.migos.club/v2/sync/pull - Ok @ 12/12/2026, 9:18:01 AM\n"
	failure := "[API] GET https://jardim.migos.club/v2/sync/pull - Exception @ 12/12/2026, 9:18:02 AM\n"

	input := strings.Repeat(request, 12) +
		failure +
		strings.Repeat(request, 3)

	var out bytes.Buffer

	engine := New(Options{
		Mode:          Transform,
		Detail:        DetailCompact,
		Color:         true,
		ViewportWidth: 48,
	})

	if err := engine.Process(
		context.Background(),
		strings.NewReader(input),
		&out,
	); err != nil {
		t.Fatal(err)
	}

	got := ansi.Strip(out.String())

	first := strings.Index(got, "12 requests")
	failed := strings.Index(strings.ToLower(got), "exception")
	last := strings.Index(got, "3 requests")

	if first < 0 || failed <= first || last <= failed {
		t.Fatalf("incorrect grouping or ordering: %q", got)
	}
}

func TestCloudflarePollingEligibility(t *testing.T) {
	cases := []struct {
		input    string
		eligible bool
	}{
		{
			"[API] GET https://example.com/poll - Ok @ now",
			true,
		},
		{
			"[API] POST https://example.com/poll - Ok @ now",
			false,
		},
		{
			"[API] GET https://example.com/poll - Exception @ now",
			false,
		},
		{
			`{"outcome":"ok","scriptName":"api","event":{"request":{"method":"GET","url":"https://example.com/poll"},"response":{"status":503}}}`,
			false,
		},
		{
			`{"outcome":"ok","scriptName":"api","event":{"request":{"method":"GET","url":"https://example.com/poll"}},"logs":[{"message":["hello"]}]}`,
			false,
		},
	}

	for _, tc := range cases {
		got := cloudflarePollingKey(
			parseCloudflareTail(tc.input),
		) != ""

		if got != tc.eligible {
			t.Fatalf("unexpected eligibility: %s", tc.input)
		}
	}
}

func TestCloudflarePollingRawPreservation(t *testing.T) {
	input := strings.Repeat(
		"[API] GET https://example.com/poll - Ok @ now\n",
		12,
	)

	var out bytes.Buffer

	engine := New(Options{
		Mode:   Raw,
		Detail: DetailCompact,
		Color:  true,
	})

	if err := engine.Process(
		context.Background(),
		strings.NewReader(input),
		&out,
	); err != nil {
		t.Fatal(err)
	}

	if out.String() != input {
		t.Fatal("raw stream was modified")
	}
}
