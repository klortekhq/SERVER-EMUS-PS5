package catalog

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/klortekhq/server-emus-ps5/internal/config"
)

func TestExcludedSubdirsDiscDedupAndCoverDetection(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "BIOS"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "BIOS", "scph.bin"), []byte("bios"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Disc game with CUE + companion BIN; only CUE should appear as a game entry.
	if err := os.WriteFile(filepath.Join(root, "SampleDisc.cue"), []byte("FILE \"SampleDisc.bin\" BINARY\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "SampleDisc.bin"), []byte("0123456789abcdef"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "SampleDisc.png"), []byte("pngbytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Symlink cover escaping root must be ignored.
	escapeCover := filepath.Join(outside, "Other.png")
	if err := os.WriteFile(escapeCover, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "Other.chd"), []byte("chddata"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.Symlink(escapeCover, filepath.Join(root, "Other.png"))

	cat, err := New(config.Config{
		Libraries: []config.Library{{
			Name:       "PS1",
			System:     "ps1",
			Path:       root,
			Recursive:  true,
			Extensions: []string{".cue", ".bin", ".chd"},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	entries := cat.Entries("ps1")
	if len(entries) != 2 {
		t.Fatalf("got %d entries (%+v), want 2 (CUE + CHD only)", len(entries), entries)
	}
	var cueEntry, chdEntry Entry
	for _, e := range entries {
		if e.Name == "SampleDisc.cue" {
			cueEntry = e
		} else if e.Name == "Other.chd" {
			chdEntry = e
		}
	}
	if !cueEntry.HasCover || cueEntry.CoverExt != ".png" {
		t.Fatalf("expected SampleDisc.cue to have .png cover: %+v", cueEntry)
	}
	if chdEntry.HasCover {
		t.Fatalf("expected escaped symlink cover to be rejected: %+v", chdEntry)
	}
	// Companion BIN must still open cleanly via anchored virtual path.
	f, opened, err := cat.OpenVirtual(cueEntry.ID, "SampleDisc.bin")
	if err != nil {
		t.Fatalf("OpenVirtual companion bin failed: %v", err)
	}
	_ = f.Close()
	if opened.Name != "SampleDisc.bin" {
		t.Fatalf("unexpected sidecar name: %s", opened.Name)
	}
	// Self virtual path must resolve straight to anchor entry.
	f2, self, err := cat.OpenVirtual(cueEntry.ID, "SampleDisc.cue")
	if err != nil {
		t.Fatalf("OpenVirtual self failed: %v", err)
	}
	_ = f2.Close()
	if self.ID != cueEntry.ID {
		t.Fatalf("unexpected self ID: %s", self.ID)
	}
	cf, _, err := cat.OpenCover(cueEntry.ID)
	if err != nil {
		t.Fatalf("OpenCover failed: %v", err)
	}
	_ = cf.Close()
}
