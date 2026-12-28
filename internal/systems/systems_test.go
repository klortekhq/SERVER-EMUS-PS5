package systems

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRegistryCoverageAndAliases(t *testing.T) {
	all := All()
	if len(all) < 45 {
		t.Fatalf("expected at least 45 systems, got %d", len(all))
	}
	cases := map[string]string{
		"Nintendo NES":              "nes",
		"Nintendo SNES":             "snes",
		"Nintendo Game Boy":         "gb",
		"Sega Megadrive":            "megadrive",
		"Sony Playstation 1":        "ps1",
		"Sony Playstation 2":        "ps2",
		"Sony Playstation Portable": "psp",
		"Microsoft XBOX":            "xbox",
		"Microsoft XBOX 360":        "xbox360",
		"MAME":                      "mame",
		"Odyssey 2":                 "odyssey2",
		"Intellivision":             "intellivision",
	}
	for folder, want := range cases {
		p, ok := ResolveFolder(folder)
		if !ok || p.ID != want {
			t.Errorf("ResolveFolder(%q) = (%v, %v), want %q", folder, p.ID, ok, want)
		}
	}
	for _, skip := range []string{"BIOS", "saves", "StorePS5", "firmware", ".git"} {
		if _, ok := ResolveFolder(skip); ok {
			t.Errorf("expected %q to be excluded", skip)
		}
	}
}

func TestAutoDiscoverLibrariesSkipsExcludedAndEscapes(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	for _, d := range []string{"Nintendo NES", "Sony Playstation 1", "BIOS", "saves", "RandomDocs"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.Symlink(outside, filepath.Join(root, "Nintendo SNES"))

	libs, err := AutoDiscoverLibraries(root)
	if err != nil {
		t.Fatalf("AutoDiscoverLibraries failed: %v", err)
	}
	if len(libs) != 2 {
		t.Fatalf("got %d libraries (%+v), want 2", len(libs), libs)
	}
	if libs[0].System != "nes" || libs[1].System != "ps1" {
		t.Fatalf("unexpected discovered systems: %+v", libs)
	}
}
