package packs_test

import (
	"testing"
	"testing/fstest"

	"birthseed/packs"
)

func FuzzLoadPackYAML(f *testing.F) {
	f.Add(
		[]byte("id: fuzz-pack\nversion: \"0.1.0\"\nkind: mod\nmanifest_version: 2\nengine_min: \"2.0.0\"\n"),
		[]byte("items:\n  - id: fuzz:item:desk\n    category: furniture\n    base_price: 1000\n"),
	)
	f.Add([]byte("id: bad\nunknown_field: 123\n"), []byte("items: []\n"))
	f.Add([]byte("{{{not yaml"), []byte(":::"))

	f.Fuzz(func(t *testing.T, packYAML, itemsYAML []byte) {
		if len(packYAML) > 32768 || len(itemsYAML) > 32768 {
			return
		}
		fsys := fstest.MapFS{
			"fuzz-pack/pack.yaml":  &fstest.MapFile{Data: packYAML},
			"fuzz-pack/items.yaml": &fstest.MapFile{Data: itemsYAML},
		}
		_, _ = packs.LoadFromFS(fsys, []string{"fuzz-pack"})
	})
}
