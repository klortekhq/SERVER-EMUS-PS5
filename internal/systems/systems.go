package systems

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/klortekhq/server-emus-ps5/internal/config"
)

// Profile describes one canonical console, handheld, microcomputer, or arcade
// system supported by SERVER-EMUS-PS5 and NATIVE-EMUS-PS5.
type Profile struct {
	ID         string
	Extensions []string
	Aliases    []string
}

var excludedFolders = map[string]struct{}{
	"bios": {}, "firmware": {}, "system": {}, "saves": {}, "savedata": {},
	"cache": {}, "updates": {}, "dlc": {}, "patches": {}, "ps3_game": {},
	"ps3_update": {}, "exefs": {}, "romfs": {}, "psp_game": {}, "video_ts": {},
	".trash": {}, ".git": {}, "storeps4": {}, "storeps5": {}, "pa ordenar": {},
	"teknoparrot collection": {},
}

var registry = []Profile{
	{ID: "nes", Extensions: []string{".nes", ".fds", ".unf", ".unif"}, Aliases: []string{"nes", "famicom", "nintendo nes", "nintendo entertainment system"}},
	{ID: "snes", Extensions: []string{".sfc", ".smc", ".fig", ".bs"}, Aliases: []string{"snes", "sfc", "super nintendo", "nintendo snes", "super famicom"}},
	{ID: "gb", Extensions: []string{".gb", ".gbc"}, Aliases: []string{"gb", "game boy", "nintendo game boy"}},
	{ID: "gbc", Extensions: []string{".gbc", ".gb"}, Aliases: []string{"gbc", "game boy color", "nintendo game boy color"}},
	{ID: "gba", Extensions: []string{".gba"}, Aliases: []string{"gba", "game boy advance", "nintendo game boy advance"}},
	{ID: "n64", Extensions: []string{".n64", ".v64", ".z64"}, Aliases: []string{"n64", "nintendo 64"}},
	{ID: "nds", Extensions: []string{".nds"}, Aliases: []string{"nds", "ds", "nintendo ds"}},
	{ID: "3ds", Extensions: []string{".3ds", ".cci", ".cxi"}, Aliases: []string{"3ds", "nintendo 3ds"}},
	{ID: "gamecube", Extensions: []string{".iso", ".gcm", ".rvz", ".ciso", ".gcz", ".wbfs", ".wia", ".wad"}, Aliases: []string{"gamecube", "gc", "ngc", "nintendo gamecube"}},
	{ID: "wii", Extensions: []string{".iso", ".gcm", ".rvz", ".ciso", ".gcz", ".wbfs", ".wia", ".wad"}, Aliases: []string{"wii", "nintendo wii"}},
	{ID: "wiiu", Extensions: []string{".wud", ".wux", ".wua", ".rpx"}, Aliases: []string{"wiiu", "wii u", "nintendo wii u"}},
	{ID: "sg1000", Extensions: []string{".sg", ".bin"}, Aliases: []string{"sg1000", "sg-1000", "sega sg-1000"}},
	{ID: "mastersystem", Extensions: []string{".sms", ".bin"}, Aliases: []string{"mastersystem", "sms", "master system", "sega master system"}},
	{ID: "gamegear", Extensions: []string{".gg", ".bin"}, Aliases: []string{"gamegear", "gg", "game gear", "sega game gear"}},
	{ID: "megadrive", Extensions: []string{".md", ".gen", ".smd", ".bin"}, Aliases: []string{"megadrive", "genesis", "md", "sega megadrive", "sega mega drive", "sega genesis"}},
	{ID: "sega32x", Extensions: []string{".32x", ".bin"}, Aliases: []string{"sega32x", "32x", "sega 32x"}},
	{ID: "segacd", Extensions: []string{".chd", ".cue", ".iso", ".m3u", ".ccd"}, Aliases: []string{"segacd", "sega cd", "mega cd", "megacd"}},
	{ID: "saturn", Extensions: []string{".chd", ".cue", ".iso", ".m3u", ".ccd"}, Aliases: []string{"saturn", "sega saturn"}},
	{ID: "dreamcast", Extensions: []string{".chd", ".gdi", ".cdi", ".cue", ".zip", ".7z"}, Aliases: []string{"dreamcast", "dc", "sega dreamcast"}},
	{ID: "ps1", Extensions: []string{".cue", ".chd", ".pbp", ".iso", ".img", ".ecm", ".ccd", ".toc", ".m3u", ".mds", ".exe"}, Aliases: []string{"ps1", "psx", "playstation", "playstation 1", "sony playstation", "sony playstation 1"}},
	{ID: "ps2", Extensions: []string{".iso", ".chd", ".cso", ".zso", ".cue"}, Aliases: []string{"ps2", "playstation 2", "sony playstation 2"}},
	{ID: "ps3", Extensions: []string{".iso", ".pkg"}, Aliases: []string{"ps3", "playstation 3", "sony playstation 3"}},
	{ID: "psp", Extensions: []string{".iso", ".cso", ".pbp", ".chd"}, Aliases: []string{"psp", "playstation portable", "sony playstation portable"}},
	{ID: "vita", Extensions: []string{".vpk", ".zip"}, Aliases: []string{"vita", "psvita", "ps vita", "sony playstation vita"}},
	{ID: "xbox", Extensions: []string{".iso", ".cci", ".chd", ".cso", ".xiso"}, Aliases: []string{"xbox", "microsoft xbox"}},
	{ID: "xbox360", Extensions: []string{".iso", ".god", ".stfs"}, Aliases: []string{"xbox360", "xbox 360", "microsoft xbox 360"}},
	{ID: "switch", Extensions: []string{".nsp", ".xci", ".nx", ".nup"}, Aliases: []string{"switch", "nintendo switch"}},
	{ID: "switch2", Extensions: []string{".nx", ".nup"}, Aliases: []string{"switch2", "switch 2", "nintendo switch 2"}},
	{ID: "mame", Extensions: []string{".zip", ".7z", ".chd"}, Aliases: []string{"mame", "arcade"}},
	{ID: "neogeo", Extensions: []string{".zip", ".7z", ".chd"}, Aliases: []string{"neogeo", "neo geo"}},
	{ID: "cps1", Extensions: []string{".zip", ".7z", ".chd"}, Aliases: []string{"cps1", "cps-1"}},
	{ID: "cps2", Extensions: []string{".zip", ".7z", ".chd"}, Aliases: []string{"cps2", "cps-2"}},
	{ID: "cps3", Extensions: []string{".zip", ".7z", ".chd"}, Aliases: []string{"cps3", "cps-3"}},
	{ID: "pcengine", Extensions: []string{".pce", ".sgx"}, Aliases: []string{"pcengine", "pc engine", "turbografx", "tg16"}},
	{ID: "pcenginecd", Extensions: []string{".chd", ".cue", ".iso"}, Aliases: []string{"pcenginecd", "pc engine cd", "turbografx cd"}},
	{ID: "supergrafx", Extensions: []string{".sgx", ".pce"}, Aliases: []string{"supergrafx", "super grafx"}},
	{ID: "virtualboy", Extensions: []string{".vb", ".vboy"}, Aliases: []string{"virtualboy", "virtual boy"}},
	{ID: "wonderswan", Extensions: []string{".ws", ".wsc"}, Aliases: []string{"wonderswan", "ws", "wsc", "wonderswan color"}},
	{ID: "ngp", Extensions: []string{".ngp", ".ngc"}, Aliases: []string{"ngp", "ngpc", "neo geo pocket", "neo geo pocket color"}},
	{ID: "atari2600", Extensions: []string{".a26", ".bin"}, Aliases: []string{"atari2600", "atari 2600"}},
	{ID: "atari5200", Extensions: []string{".a52"}, Aliases: []string{"atari5200", "atari 5200"}},
	{ID: "atari7800", Extensions: []string{".a78"}, Aliases: []string{"atari7800", "atari 7800"}},
	{ID: "atarilynx", Extensions: []string{".lnx"}, Aliases: []string{"atarilynx", "atari lynx", "lynx"}},
	{ID: "atarijaguar", Extensions: []string{".j64", ".jag"}, Aliases: []string{"atarijaguar", "atari jaguar", "jaguar"}},
	{ID: "c64", Extensions: []string{".d64", ".t64", ".prg", ".crt"}, Aliases: []string{"c64", "commodore 64"}},
	{ID: "msx", Extensions: []string{".rom", ".dsk", ".mx1", ".mx2"}, Aliases: []string{"msx", "msx2"}},
	{ID: "zxspectrum", Extensions: []string{".tap", ".tzx", ".z80", ".sna"}, Aliases: []string{"zxspectrum", "zx spectrum", "spectrum"}},
	{ID: "colecovision", Extensions: []string{".col"}, Aliases: []string{"colecovision", "coleco"}},
	{ID: "intellivision", Extensions: []string{".int", ".bin"}, Aliases: []string{"intellivision", "intv"}},
	{ID: "amiga", Extensions: []string{".adf", ".hdf"}, Aliases: []string{"amiga", "commodore amiga"}},
	{ID: "atarist", Extensions: []string{".st", ".stx"}, Aliases: []string{"atarist", "atari st"}},
	{ID: "odyssey2", Extensions: []string{".bin"}, Aliases: []string{"odyssey2", "odyssey 2", "videopac"}},
	{ID: "3do", Extensions: []string{".chd", ".cue", ".iso"}, Aliases: []string{"3do", "panasonic 3do"}},
	{ID: "cdi", Extensions: []string{".chd", ".cue", ".iso"}, Aliases: []string{"cdi", "cd-i", "philips cd-i"}},
	{ID: "pcfx", Extensions: []string{".chd", ".cue", ".iso"}, Aliases: []string{"pcfx", "pc-fx"}},
}

var (
	byID    map[string]Profile
	byAlias map[string]Profile
)

func init() {
	byID = make(map[string]Profile, len(registry))
	byAlias = make(map[string]Profile, len(registry)*3)
	for _, p := range registry {
		byID[p.ID] = p
		byAlias[normalizeName(p.ID)] = p
		for _, a := range p.Aliases {
			byAlias[normalizeName(a)] = p
		}
	}
}

func normalizeName(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "_", " ")
	s = strings.ReplaceAll(s, "-", " ")
	return strings.Join(strings.Fields(s), " ")
}

func All() []Profile {
	out := make([]Profile, len(registry))
	for i, p := range registry {
		out[i] = Profile{
			ID:         p.ID,
			Extensions: append([]string(nil), p.Extensions...),
			Aliases:    append([]string(nil), p.Aliases...),
		}
	}
	return out
}

func Lookup(id string) (Profile, bool) {
	p, ok := byID[strings.ToLower(strings.TrimSpace(id))]
	if !ok {
		return Profile{}, false
	}
	p.Extensions = append([]string(nil), p.Extensions...)
	p.Aliases = append([]string(nil), p.Aliases...)
	return p, true
}

func DefaultExtensions(id string) []string {
	p, ok := Lookup(id)
	if !ok {
		return nil
	}
	return p.Extensions
}

func ResolveFolder(name string) (Profile, bool) {
	norm := normalizeName(name)
	if _, excluded := excludedFolders[norm]; excluded {
		return Profile{}, false
	}
	p, ok := byAlias[norm]
	if !ok {
		return Profile{}, false
	}
	p.Extensions = append([]string(nil), p.Extensions...)
	p.Aliases = append([]string(nil), p.Aliases...)
	return p, true
}

func AutoDiscoverLibraries(root string) ([]config.Library, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve auto-root: %w", err)
	}
	resolvedRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return nil, fmt.Errorf("eval auto-root: %w", err)
	}
	info, err := os.Stat(resolvedRoot)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("auto-root %q is not a directory", root)
	}

	dirEntries, err := os.ReadDir(resolvedRoot)
	if err != nil {
		return nil, fmt.Errorf("read auto-root: %w", err)
	}

	var libs []config.Library
	usedNames := make(map[string]struct{}, len(dirEntries))
	for _, entry := range dirEntries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		profile, ok := ResolveFolder(name)
		if !ok {
			continue
		}
		candidate := filepath.Join(resolvedRoot, name)
		resolvedCandidate, err := filepath.EvalSymlinks(candidate)
		if err != nil {
			continue
		}
		rel, err := filepath.Rel(resolvedRoot, resolvedCandidate)
		if err != nil || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		subInfo, err := os.Stat(resolvedCandidate)
		if err != nil || !subInfo.IsDir() {
			continue
		}
		libName := name
		if _, dup := usedNames[libName]; dup {
			libName = profile.ID + "-" + name
		}
		usedNames[libName] = struct{}{}
		libs = append(libs, config.Library{
			Name:       libName,
			System:     profile.ID,
			Path:       resolvedCandidate,
			Recursive:  true,
			Extensions: profile.Extensions,
		})
	}
	sort.Slice(libs, func(i, j int) bool {
		if libs[i].System != libs[j].System {
			return libs[i].System < libs[j].System
		}
		return strings.ToLower(libs[i].Name) < strings.ToLower(libs[j].Name)
	})
	if len(libs) == 0 {
		return nil, fmt.Errorf("no recognized system folders found in %q", root)
	}
	return libs, nil
}
