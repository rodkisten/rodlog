package controlplane

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const datagramMarker = "datagram-test"

func newTestReceiver(
	t *testing.T,
) *DatagramReceiver {
	t.Helper()

	r, err := ListenDatagrams(datagramMarker)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	})

	return r
}

func sendRawDatagram(
	t *testing.T,
	path string,
	payload string,
) {
	t.Helper()

	conn, err := net.Dial("unixgram", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	if err := conn.SetWriteDeadline(
		time.Now().Add(time.Second),
	); err != nil {
		t.Fatal(err)
	}

	if _, err := conn.Write(
		[]byte(payload),
	); err != nil {
		t.Fatal(err)
	}
}

func TestDatagramPermissions(t *testing.T) {
	r := newTestReceiver(t)

	for path, mode := range map[string]os.FileMode{
		r.Path():               0600,
		filepath.Dir(r.Path()): 0700,
	} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}

		if info.Mode().Perm() != mode {
			t.Fatalf(
				"%s: got %o want %o",
				path,
				info.Mode().Perm(),
				mode,
			)
		}
	}
}

func TestDatagramRoundTrip(t *testing.T) {
	r := newTestReceiver(t)

	cases := []struct {
		frame string
		want  Event
	}{
		{
			"cwd;L3RtcC9yb2Rsb2c=",
			Event{
				Kind:      KindDirectory,
				Directory: "/tmp/rodlog",
			},
		},
		{
			"step;VALIDATE",
			Event{
				Kind: KindStep,
				Step: "VALIDATE",
			},
		},
		{
			"result;1500000:7",
			Event{
				Kind:     KindResult,
				Duration: 1500 * time.Microsecond,
				ExitCode: 7,
			},
		},
	}

	for _, tc := range cases {
		frame := "RLC1;" + datagramMarker +
			";" + tc.frame

		err := SendDatagram(
			r.Path(),
			datagramMarker,
			frame,
			DefaultSendTimeout,
		)
		if err != nil {
			t.Fatal(err)
		}

		got, err := r.Read(
			time.Now().Add(time.Second),
		)
		if err != nil {
			t.Fatal(err)
		}

		if got != tc.want {
			t.Fatalf(
				"got %+v want %+v",
				got,
				tc.want,
			)
		}
	}
}

func TestDatagramRejectAndRecover(t *testing.T) {
	r := newTestReceiver(t)

	valid := "RLC1;" + datagramMarker +
		";step;VALIDATE\n"

	for _, invalid := range []string{
		"",
		"invalid\n",
		"RLC1;other;step;VALIDATE\n",
		strings.TrimSuffix(valid, "\n"),
		valid + valid,
		valid + strings.Repeat("x", MaxFrameBytes),
		strings.Repeat("x", MaxFrameBytes+20) + "\n",
		"RLC1;" + datagramMarker + ";result;1:999\n",
	} {
		sendRawDatagram(t, r.Path(), invalid)

		if _, err := r.Read(
			time.Now().Add(time.Second),
		); err == nil {
			t.Fatal("invalid packet accepted")
		}

		sendRawDatagram(t, r.Path(), valid)

		event, err := r.Read(
			time.Now().Add(time.Second),
		)

		if err != nil ||
			event.Kind != KindStep ||
			event.Step != "VALIDATE" {
			t.Fatalf(
				"recovery failed: %+v %v",
				event,
				err,
			)
		}
	}
}

func TestDatagramConcurrentSenders(t *testing.T) {
	r := newTestReceiver(t)

	const count = 8

	var wg sync.WaitGroup

	failures := make(chan error, count)

	for range count {
		wg.Add(1)

		go func() {
			defer wg.Done()

			failures <- SendDatagram(
				r.Path(),
				datagramMarker,
				"RLC1;"+datagramMarker+";step;VALIDATE",
				DefaultSendTimeout,
			)
		}()
	}

	for range count {
		event, err := r.Read(
			time.Now().Add(time.Second),
		)

		if err != nil || event.Step != "VALIDATE" {
			t.Errorf("unexpected event: %+v %v", event, err)
			break
		}
	}

	wg.Wait()
	close(failures)

	for err := range failures {
		if err != nil {
			t.Error(err)
		}
	}
}

func TestDatagramTimeoutAndCleanup(t *testing.T) {
	r := newTestReceiver(t)

	_, err := r.Read(
		time.Now().Add(10 * time.Millisecond),
	)

	var netErr net.Error

	if !errors.As(err, &netErr) ||
		!netErr.Timeout() {
		t.Fatalf("expected timeout: %v", err)
	}

	path := r.Path()

	if err := r.Close(); err != nil {
		t.Fatal(err)
	}

	if err := r.Close(); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("socket not removed: %v", err)
	}

	if _, err := os.Stat(
		filepath.Dir(path),
	); !os.IsNotExist(err) {
		t.Fatalf("directory not removed: %v", err)
	}

	err = SendDatagram(
		path,
		datagramMarker,
		"RLC1;"+datagramMarker+";step;VALIDATE",
		DefaultSendTimeout,
	)

	if err == nil {
		t.Fatal("closed endpoint accepted packet")
	}
}

func TestDatagramSaturation(t *testing.T) {
	r := newTestReceiver(t)

	frame := "RLC1;" + datagramMarker +
		";step;VALIDATE"

	saturated := false

	for range 4096 {
		err := SendDatagram(
			r.Path(),
			datagramMarker,
			frame,
			5*time.Millisecond,
		)

		if err != nil {
			saturated = true
			break
		}
	}

	if !saturated {
		t.Fatal("expected bounded queue saturation")
	}

	event, err := r.Read(
		time.Now().Add(time.Second),
	)

	if err != nil || event.Step != "VALIDATE" {
		t.Fatalf("queue corrupted: %+v %v", event, err)
	}
}

func TestDatagramInvalidMarker(t *testing.T) {
	r, err := ListenDatagrams("invalid;marker")

	if r != nil || !errors.Is(err, ErrMarker) {
		t.Fatalf("invalid marker accepted: %v", err)
	}
}
