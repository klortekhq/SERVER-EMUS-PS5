package httpapi

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const maxSaveBytes = 64 << 20 // 64 MiB

func safeSaveToken(value string) bool {
	if value == "" || len(value) > 96 || value == "." || value == ".." {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		ok := (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '-' || c == '.'
		if !ok {
			return false
		}
	}
	return true
}

func saveETag(size int64, sum [sha256.Size]byte) string {
	return `"` + hex.EncodeToString(sum[:16]) + fmt.Sprintf("-%d\"", size)
}

func computeFileSaveETag(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	var sum [sha256.Size]byte
	copy(sum[:], h.Sum(nil))
	return saveETag(n, sum), n, nil
}

func (s *Server) saveEndpoint(w http.ResponseWriter, r *http.Request) {
	if s.savesDir == "" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "save sync not configured"})
		return
	}
	rel := strings.TrimPrefix(r.URL.Path, "/api/v1/saves/")
	parts := strings.Split(rel, "/")
	if len(parts) != 2 || !safeSaveToken(parts[0]) || !safeSaveToken(parts[1]) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid save identifier"})
		return
	}
	system, id := parts[0], parts[1]
	targetDir := filepath.Join(s.savesDir, system)
	targetPath := filepath.Join(targetDir, id+".sav")

	switch r.Method {
	case http.MethodGet, http.MethodHead:
		info, err := os.Stat(targetPath)
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		etag, _, err := computeFileSaveETag(targetPath)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "read save failed"})
			return
		}
		f, err := os.Open(targetPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("ETag", etag)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Emu-System", system)
		http.ServeContent(w, r, id+".sav", info.ModTime(), f)

	case http.MethodPut:
		if s.token == "" {
			writeJSON(w, http.StatusForbidden, map[string]string{
				"error": "save uploads are disabled without a bearer token",
			})
			return
		}
		ifMatch := strings.TrimSpace(r.Header.Get("If-Match"))
		if ifMatch != "" {
			curETag, _, err := computeFileSaveETag(targetPath)
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					writeJSON(w, http.StatusPreconditionFailed, map[string]string{"error": "save precondition failed"})
					return
				}
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "stat save failed"})
				return
			}
			if !etagMatches(ifMatch, curETag) {
				writeJSON(w, http.StatusPreconditionFailed, map[string]string{"error": "save ETag mismatch"})
				return
			}
		}
		if err := os.MkdirAll(targetDir, 0o755); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "create save directory failed"})
			return
		}
		tmp, err := os.CreateTemp(targetDir, ".save-tmp-*")
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "create temp save failed"})
			return
		}
		tmpName := tmp.Name()
		ok := false
		defer func() {
			_ = tmp.Close()
			if !ok {
				_ = os.Remove(tmpName)
			}
		}()
		limited := io.LimitReader(r.Body, maxSaveBytes+1)
		h := sha256.New()
		written, err := io.Copy(io.MultiWriter(tmp, h), limited)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "write save failed"})
			return
		}
		if written > maxSaveBytes {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{
				"error":          "save exceeds size limit",
				"max_save_bytes": maxSaveBytes,
			})
			return
		}
		if err := tmp.Sync(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "sync save failed"})
			return
		}
		if err := tmp.Close(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "close save failed"})
			return
		}
		if err := os.Rename(tmpName, targetPath); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "commit save failed"})
			return
		}
		ok = true
		var sum [sha256.Size]byte
		copy(sum[:], h.Sum(nil))
		newETag := saveETag(written, sum)
		w.Header().Set("ETag", newETag)
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":     true,
			"system": system,
			"id":     id,
			"size":   written,
			"etag":   newETag,
		})

	default:
		methodNotAllowed(w, "GET, HEAD, PUT")
	}
}

func etagMatches(header, current string) bool {
	for _, candidate := range strings.Split(header, ",") {
		candidate = strings.TrimSpace(candidate)
		if candidate == "*" || candidate == current {
			return true
		}
		if strings.HasPrefix(candidate, "W/") && strings.TrimSpace(strings.TrimPrefix(candidate, "W/")) == current {
			return true
		}
	}
	return false
}
