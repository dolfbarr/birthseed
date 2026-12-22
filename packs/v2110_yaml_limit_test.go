package packs_test

import (
	"fmt"
	"io/fs"
	"strings"
	"testing"
)

// fsWalkYAMLSize enforces the v2.11.0 N4 modular pack YAML size ceiling (<= 512 KiB) across all
// pack files, with exact grandfathered ratchet ceilings on the two legacy pre-v2.11.0 monoliths
// (world_earth.yaml and locale/ru.yaml) so no new or sharded pack file can ever exceed 512 KiB.
func fsWalkYAMLSize(t *testing.T, fsys fs.FS, maxBytes int64) error {
	t.Helper()
	grandfathered := map[string]int64{
		"modern-2026/world_earth.yaml": 1_536 * 1024,
		"modern-2026/locale/ru.yaml":   700 * 1024,
	}
	return fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !strings.HasSuffix(path, ".yaml") && !strings.HasSuffix(path, ".yml") {
			return nil
		}
		info, iErr := d.Info()
		if iErr != nil {
			return iErr
		}
		limit := maxBytes
		if gLimit, ok := grandfathered[path]; ok {
			limit = gLimit
		}
		if info.Size() > limit {
			return fmt.Errorf("pack YAML %q is %d bytes (limit %d bytes)", path, info.Size(), limit)
		}
		return nil
	})
}
