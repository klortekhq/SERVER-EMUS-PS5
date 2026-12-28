package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

const RequestMagic = "EMUS-DISCOVER-V1"

type Beacon struct {
	Service      string          `json:"service"`
	API          string          `json:"api"`
	HTTPPort     int             `json:"http_port"`
	Systems      int             `json:"systems"`
	Games        int             `json:"games"`
	AuthRequired bool            `json:"auth_required"`
	Capabilities map[string]bool `json:"capabilities,omitempty"`
}

func ParseHTTPPort(listenAddr string) int {
	_, portStr, err := net.SplitHostPort(strings.TrimSpace(listenAddr))
	if err != nil {
		return 8787
	}
	p, err := strconv.Atoi(portStr)
	if err != nil || p < 1 || p > 65535 {
		return 8787
	}
	return p
}

func Serve(ctx context.Context, conn net.PacketConn, provider func() Beacon) error {
	if conn == nil || provider == nil {
		return errors.New("discovery conn and provider are required")
	}
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_ = conn.Close()
		case <-done:
		}
	}()
	defer close(done)

	buf := make([]byte, 512)
	for {
		n, addr, err := conn.ReadFrom(buf)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("discovery read: %w", err)
		}
		if strings.TrimSpace(string(buf[:n])) != RequestMagic {
			continue
		}
		payload, err := json.Marshal(provider())
		if err != nil {
			continue
		}
		_, _ = conn.WriteTo(payload, addr)
	}
}
