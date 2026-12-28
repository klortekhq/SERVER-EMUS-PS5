package discovery

import (
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"
)

func TestUDPDiscoveryRoundtrip(t *testing.T) {
	srvConn, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- Serve(ctx, srvConn, func() Beacon {
			return Beacon{
				Service:  "SERVER-EMUS-PS5",
				API:      "v1",
				HTTPPort: 8788,
				Systems:  12,
				Games:    42,
			}
		})
	}()

	cliConn, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer cliConn.Close()
	_ = cliConn.SetDeadline(time.Now().Add(2 * time.Second))

	if _, err := cliConn.WriteTo([]byte("NOISE"), srvConn.LocalAddr()); err != nil {
		t.Fatal(err)
	}
	if _, err := cliConn.WriteTo([]byte(RequestMagic), srvConn.LocalAddr()); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 1024)
	n, _, err := cliConn.ReadFrom(buf)
	if err != nil {
		t.Fatalf("expected discovery reply: %v", err)
	}
	var got Beacon
	if err := json.Unmarshal(buf[:n], &got); err != nil {
		t.Fatalf("decode beacon: %v", err)
	}
	if got.Service != "SERVER-EMUS-PS5" || got.HTTPPort != 8788 || got.Systems != 12 || got.Games != 42 {
		t.Fatalf("unexpected beacon: %+v", got)
	}
	cancel()
	if err := <-errCh; err != nil {
		t.Fatalf("Serve returned error: %v", err)
	}
}
