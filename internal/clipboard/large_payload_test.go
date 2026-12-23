package clipboard

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestOSC52DefaultLargePayload(t *testing.T) {
	if DefaultOSCMaxBytes != 1024*1024 {
		t.Fatalf(
			"unexpected default: %d",
			DefaultOSCMaxBytes,
		)
	}

	payload := bytes.Repeat(
		[]byte("x"),
		DefaultOSCMaxBytes,
	)

	encoded := base64.StdEncoding.EncodeToString(
		payload,
	)

	decoded, err := base64.StdEncoding.DecodeString(
		encoded,
	)

	if err != nil ||
		!bytes.Equal(payload, decoded) {
		t.Fatal("large payload encoding failed")
	}

	t.Logf(
		"Raw: %d bytes; base64: %d bytes",
		len(payload),
		len(encoded),
	)
}
