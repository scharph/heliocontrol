package device

import (
	"bytes"
	"context"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"heliocontrol/internal/protocol"
)

// fakeModem accepts one client, records everything it receives and optionally
// answers every write with reply (raw bytes, no framing).
func fakeModem(t *testing.T, reply []byte) (*Client, func() []byte) {
	t.Helper()
	srv, cli := net.Pipe()
	var mu sync.Mutex
	var got bytes.Buffer
	go func() {
		buf := make([]byte, 1024)
		for {
			n, err := srv.Read(buf)
			if n > 0 {
				mu.Lock()
				got.Write(buf[:n])
				mu.Unlock()
				if reply != nil {
					srv.Write(reply)
				}
			}
			if err != nil {
				return
			}
		}
	}()
	c := newClient(cli, nil)
	t.Cleanup(func() { c.fail(ErrClosed); srv.Close() })
	return c, func() []byte {
		mu.Lock()
		defer mu.Unlock()
		return bytes.Clone(got.Bytes())
	}
}

func TestSilentLoginSendsModemConnectEvenReadOnly(t *testing.T) {
	c, received := fakeModem(t, nil)
	c.SetReadOnly(true)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := c.Login(ctx)
	if err == nil {
		t.Fatal("expected login to fail against a silent device")
	}
	if !strings.Contains(err.Error(), "no bytes received") {
		t.Fatalf("missing silent-device hint: %v", err)
	}
	if !bytes.Contains(received(), []byte(protocol.ModemConnect)) {
		t.Fatal("modem CONNECT was not sent in read-only mode")
	}
}

func TestLoginGarbageIsReported(t *testing.T) {
	c, _ := fakeModem(t, []byte("NO CARRIER\r\n"))
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := c.Login(ctx)
	if err == nil || !strings.Contains(err.Error(), "none a valid frame") {
		t.Fatalf("expected garbage hint, got %v", err)
	}
}

func TestReadOnlyStillRefusesOtherRawData(t *testing.T) {
	c, _ := fakeModem(t, nil)
	c.SetReadOnly(true)
	c.txMu.Lock()
	err := c.send("\r\nATZ\r\n", true)
	c.txMu.Unlock()
	if err == nil || !strings.Contains(err.Error(), "read-only") {
		t.Fatalf("raw data other than CONNECT must be refused, got %v", err)
	}
}

var _ io.ReadWriteCloser = (net.Conn)(nil)
