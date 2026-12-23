package clipboard

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestPayloadBudgetDefaults(t *testing.T) {
	t.Setenv("RODLOG_CLIPBOARD_MAX_CHARS", "")
	t.Setenv("RODLOG_CLIPBOARD_ENTIRE", "")
	t.Setenv("RODLOG_CLIPBOARD_TRUNCATION_FOOTER", "")

	policy := DefaultPayloadPolicy()

	if policy.MaxChars != 50000 ||
		policy.Entire ||
		!policy.Footer {
		t.Fatalf("unexpected defaults: %+v", policy)
	}
}

func TestPayloadBudgetRecovery(t *testing.T) {
	for _, input := range []string{
		strings.Repeat("abcdef\n", 1000),
		strings.Repeat("\u00E1\u4F60\U0001F680", 1000),
	} {
		data := []byte(input)
		original := bytes.Clone(data)

		got, err := PreparePayload(
			data,
			PayloadPolicy{
				MaxChars: 100,
				MaxBytes: 150,
				Footer:   true,
			},
		)

		if err != nil {
			t.Fatal(err)
		}

		if !got.Truncated {
			t.Fatal("expected truncation")
		}

		if !utf8.Valid(got.Data) {
			t.Fatal("invalid UTF-8")
		}

		if len(got.Data) > 150 ||
			utf8.RuneCount(got.Data) > 100 {
			t.Fatal("budget exceeded")
		}

		if got.Retained+got.Remaining !=
			utf8.RuneCount(data) {
			t.Fatal("invalid accounting")
		}

		footer := fmt.Sprintf(
			"(mais %d caracteres restantes)",
			got.Remaining,
		)

		if !bytes.Contains(
			got.Data,
			[]byte(footer),
		) {
			t.Fatal("missing exact footer")
		}

		if !bytes.Equal(data, original) {
			t.Fatal("original payload modified")
		}
	}
}

func TestPayloadBudgetEntireRecovery(t *testing.T) {
	data := bytes.Repeat([]byte("x"), 1000)

	got, err := PreparePayload(
		data,
		PayloadPolicy{
			MaxChars: 50,
			MaxBytes: 2000,
			Entire:   true,
		},
	)

	if err != nil ||
		got.Truncated ||
		!bytes.Equal(data, got.Data) {
		t.Fatal("entire mode failed")
	}

	_, err = PreparePayload(
		data,
		PayloadPolicy{
			MaxBytes: 100,
			Entire:   true,
		},
	)

	if !errors.Is(err, ErrLimit) {
		t.Fatal("transport limit ignored")
	}
}

func TestPayloadBudgetNoFooterRecovery(t *testing.T) {
	got, err := PreparePayload(
		[]byte("abcdefghij"),
		PayloadPolicy{
			MaxChars: 5,
			MaxBytes: 100,
		},
	)

	if err != nil ||
		string(got.Data) != "abcde" ||
		got.Remaining != 5 {
		t.Fatalf("unexpected payload: %+v %v", got, err)
	}
}

func TestPayloadBudgetSmallRecovery(t *testing.T) {
	_, err := PreparePayload(
		[]byte(strings.Repeat("x", 100)),
		PayloadPolicy{
			MaxChars: 5,
			MaxBytes: 100,
			Footer:   true,
		},
	)

	if !errors.Is(err, ErrPayloadBudget) {
		t.Fatal("expected footer budget error")
	}
}
