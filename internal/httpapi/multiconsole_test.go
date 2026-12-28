package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/klortekhq/server-emus-ps5/internal/catalog"
	"github.com/klortekhq/server-emus-ps5/internal/config"
)

func TestShelfTSVCoversAndSaveSync(t *testing.T) {
	romDir := t.TempDir()
	savesDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(romDir, "Demo Game.nes"), []byte("NES\x1a0123456789ab"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(romDir, "Demo Game.ppm"), []byte("P6\n1 1\n255\n\x01\x02\x03"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Listen:        "127.0.0.1:0",
		Token:         "secret-token",
		SavesDir:      savesDir,
		DiscoveryPort: 8788,
		Libraries: []config.Library{{
			Name:       "NES",
			System:     "nes",
			Path:       romDir,
			Recursive:  true,
			Extensions: []string{".nes"},
		}},
	}
	cat, err := catalog.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(NewManaged(cat, cfg, "").Handler())
	defer srv.Close()

	// 1. Shelf TSV export with bearer token
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/shelf/library.tsv?authority=test.local:8788&system=nes", nil)
	req.Header.Set("Authorization", "Bearer secret-token")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("shelf TSV status=%d body=%s", resp.StatusCode, body)
	}
	var dataLine string
	for _, line := range strings.Split(string(body), "\n") {
		if line != "" && !strings.HasPrefix(line, "#") {
			dataLine = line
		}
	}
	cols := strings.Split(dataLine, "\t")
	if len(cols) != 5 || cols[0] != "nes" || cols[2] != "Demo Game" || !strings.HasPrefix(cols[3], "emus://test.local:8788/") || !strings.Contains(cols[4], "/api/v1/covers/") {
		t.Fatalf("unexpected TSV row: %q", dataLine)
	}
	id := cols[1]

	// 2. Cover fetch
	req, _ = http.NewRequest(http.MethodGet, srv.URL+"/api/v1/covers/"+id, nil)
	req.Header.Set("Authorization", "Bearer secret-token")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/x-portable-pixmap" {
		t.Fatalf("cover status=%d type=%s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}

	// 3. Save sync PUT -> GET -> stale If-Match 412 -> valid If-Match 200
	req, _ = http.NewRequest(http.MethodPut, srv.URL+"/api/v1/saves/nes/"+id, bytes.NewReader([]byte("save-v1")))
	req.Header.Set("Authorization", "Bearer secret-token")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var put1 map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&put1)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("save PUT v1 status=%d", resp.StatusCode)
	}
	etag1 := put1["etag"].(string)

	req, _ = http.NewRequest(http.MethodPut, srv.URL+"/api/v1/saves/nes/"+id, bytes.NewReader([]byte("save-stale")))
	req.Header.Set("Authorization", "Bearer secret-token")
	req.Header.Set("If-Match", "\"stale\"")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusPreconditionFailed {
		t.Fatalf("expected 412 on stale save If-Match, got %d", resp.StatusCode)
	}

	req, _ = http.NewRequest(http.MethodPut, srv.URL+"/api/v1/saves/nes/"+id, bytes.NewReader([]byte("save-v2")))
	req.Header.Set("Authorization", "Bearer secret-token")
	req.Header.Set("If-Match", etag1)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("save PUT v2 status=%d", resp.StatusCode)
	}

	// 4. Unauthenticated mode blocks save writes (403)
	cfgNoTok := cfg
	cfgNoTok.Token = ""
	srvNoTok := httptest.NewServer(NewManaged(cat, cfgNoTok, "").Handler())
	defer srvNoTok.Close()
	req, _ = http.NewRequest(http.MethodPut, srvNoTok.URL+"/api/v1/saves/nes/"+id, bytes.NewReader([]byte("nope")))
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 save PUT without token, got %d", resp.StatusCode)
	}
}
