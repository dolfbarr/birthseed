package packs

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// DiscoveredPack describes an embedded or disk pack manifest discovered for the Launch Screen Pack Manager.
type DiscoveredPack struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	Kind         string   `json:"kind"`
	Author       string   `json:"author,omitempty"`
	License      string   `json:"license,omitempty"`
	Origin       string   `json:"origin"` // "embedded" | "disk"
	DiskPath     string   `json:"disk_path,omitempty"`
	EngineCompat string   `json:"engine_compat,omitempty"`
	Languages    []string `json:"languages,omitempty"`
	DependsOn    []string `json:"depends_on,omitempty"`
	BuiltIn      bool     `json:"built_in"`
	Valid        bool     `json:"valid"`
	Error        string   `json:"error,omitempty"`
}

// DiscoverPacks enumerates embedded core/modern-2026 packs plus any disk pack manifests inside dirs.
// Malformed disk packs are reported with Valid=false and Error populated rather than aborting discovery.
func DiscoverPacks(dirs []string, engineVersion string) []DiscoveredPack {
	out := make([]DiscoveredPack, 0, 8)

	// 1. Embedded built-in packs.
	for _, spec := range []struct {
		id  string
		dir string
	}{
		{id: "core", dir: "core"},
		{id: "modern-2026", dir: "modern-2026"},
	} {
		var m PackManifest
		var bytesRead int64
		err := decodeStrictYAMLWithLimit(EmbeddedFS, joinPackPath(spec.dir, "pack.yaml"), &m, DefaultPackLoadLimits().MaxSingleFileBytes, &bytesRead)
		if err != nil {
			out = append(out, DiscoveredPack{ID: spec.id, Origin: "embedded", BuiltIn: true, Valid: false, Error: err.Error()})
			continue
		}
		deps := make([]string, 0, len(m.DependsOn))
		for _, d := range m.DependsOn {
			deps = append(deps, d.ID)
		}
		out = append(out, DiscoveredPack{
			ID:           m.ID,
			Name:         m.Name,
			Version:      m.EffectiveVersion(),
			Kind:         string(m.EffectiveKind()),
			Author:       m.Author,
			License:      m.License,
			Origin:       "embedded",
			EngineCompat: m.EngineCompat,
			Languages:    slices.Clone(m.Languages),
			DependsOn:    deps,
			BuiltIn:      true,
			Valid:        true,
		})
	}

	// 2. Disk pack directories (either direct pack directory containing pack.yaml or parent directory of packs).
	seenPaths := make(map[string]bool)
	var diskPacks []DiscoveredPack
	scanPackDir := func(dirPath string) {
		abs, err := filepath.Abs(dirPath)
		if err != nil || seenPaths[abs] {
			return
		}
		seenPaths[abs] = true
		root, err := os.OpenRoot(abs)
		if err != nil {
			diskPacks = append(diskPacks, DiscoveredPack{
				ID: filepath.Base(abs), Name: filepath.Base(abs), Origin: "disk", DiskPath: abs, Valid: false, Error: err.Error(),
			})
			return
		}
		defer func() { _ = root.Close() }()
		var m PackManifest
		var bytesRead int64
		if err := decodeStrictYAMLWithLimit(root.FS(), "pack.yaml", &m, DefaultPackLoadLimits().MaxSingleFileBytes, &bytesRead); err != nil {
			diskPacks = append(diskPacks, DiscoveredPack{
				ID: filepath.Base(abs), Name: filepath.Base(abs), Origin: "disk", DiskPath: abs, Valid: false, Error: err.Error(),
			})
			return
		}
		valid := true
		errMsg := ""
		if !packIDPattern.MatchString(m.ID) {
			valid = false
			errMsg = fmt.Sprintf("invalid pack id %q", m.ID)
		} else if engineVersion != "" && strings.TrimSpace(m.EngineCompat) != "" {
			if okCompat, cErr := kernel.MatchSemVerConstraint(engineVersion, m.EngineCompat); cErr != nil || !okCompat {
				valid = false
				errMsg = fmt.Sprintf("engine_compat %q incompatible with %s", m.EngineCompat, engineVersion)
			}
		}
		deps := make([]string, 0, len(m.DependsOn))
		for _, d := range m.DependsOn {
			deps = append(deps, d.ID)
		}
		diskPacks = append(diskPacks, DiscoveredPack{
			ID:           m.ID,
			Name:         m.Name,
			Version:      m.EffectiveVersion(),
			Kind:         string(m.EffectiveKind()),
			Author:       m.Author,
			License:      m.License,
			Origin:       "disk",
			DiskPath:     abs,
			EngineCompat: m.EngineCompat,
			Languages:    slices.Clone(m.Languages),
			DependsOn:    deps,
			BuiltIn:      false,
			Valid:        valid,
			Error:        errMsg,
		})
	}

	for _, rawDir := range dirs {
		d := strings.TrimSpace(rawDir)
		if d == "" {
			continue
		}
		info, err := os.Stat(d)
		if err != nil || !info.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(d, "pack.yaml")); err == nil {
			scanPackDir(d)
			continue
		}
		entries, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, ent := range entries {
			if !ent.IsDir() || strings.HasPrefix(ent.Name(), ".") {
				continue
			}
			sub := filepath.Join(d, ent.Name())
			if _, err := os.Stat(filepath.Join(sub, "pack.yaml")); err == nil {
				scanPackDir(sub)
			}
		}
	}

	slices.SortFunc(diskPacks, func(a, b DiscoveredPack) int {
		if n := cmp.Compare(a.ID, b.ID); n != 0 {
			return n
		}
		return cmp.Compare(a.DiskPath, b.DiskPath)
	})
	return append(out, diskPacks...)
}
