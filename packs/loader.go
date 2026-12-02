package packs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"

	"gopkg.in/yaml.v3"

	"worldline/internal/i18n"
	"worldline/internal/kernel"
)

var ErrPackCycle = errors.New("packs: cyclic pack dependency detected")

// PackManifest describes one layered scenario pack (pack.yaml).
type PackManifest struct {
	ID        string              `yaml:"id" json:"id"`
	Version   int                 `yaml:"version" json:"version"`
	DependsOn []string            `yaml:"depends_on" json:"depends_on"`
	Calendar  *kernel.CalendarDef `yaml:"calendar,omitempty" json:"calendar,omitempty"`
}

type statsFile struct {
	Stats []kernel.StatDef `yaml:"stats"`
}

type resourcesFile struct {
	Resources []kernel.ResourceDef `yaml:"resources"`
}

type itemsFile struct {
	Items []kernel.ItemDef `yaml:"items"`
}

type localeEntryYAML struct {
	Text  string            `yaml:"text"`
	Forms map[string]string `yaml:"forms"`
}

type localeFile struct {
	Strings map[string]localeEntryYAML `yaml:"strings"`
}

// LoadedBundle is the merged, validated, read-only output of loading one or more layered packs.
// Implements kernel.WorldCatalog.
type LoadedBundle struct {
	Order      []string
	Manifests  map[string]PackManifest
	Calendar   kernel.CalendarDef
	Stats      map[kernel.StatID]kernel.StatDef
	Resources  map[kernel.ResourceID]kernel.ResourceDef
	Items      map[string]kernel.ItemDef
	Catalog    *i18n.Catalog
	simHash    string
	localeHash string
}

func (b *LoadedBundle) StatDef(id kernel.StatID) (kernel.StatDef, bool) {
	d, ok := b.Stats[id]
	return d, ok
}

func (b *LoadedBundle) ItemDef(id string) (kernel.ItemDef, bool) {
	d, ok := b.Items[id]
	return d, ok
}

func (b *LoadedBundle) ResourceDef(id kernel.ResourceID) (kernel.ResourceDef, bool) {
	d, ok := b.Resources[id]
	return d, ok
}

// SimPackHash returns the deterministic SHA-256 hash of gameplay definitions ONLY (excluding locales).
func (b *LoadedBundle) SimPackHash() string {
	return b.simHash
}

// LocaleHash returns the separate SHA-256 hash of presentation localization strings.
func (b *LoadedBundle) LocaleHash() string {
	return b.localeHash
}

// ResourceList returns all registered resources sorted canonically by ResourceID.
func (b *LoadedBundle) ResourceList() []kernel.ResourceDef {
	ids := make([]kernel.ResourceID, 0, len(b.Resources))
	for id := range b.Resources {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	out := make([]kernel.ResourceDef, 0, len(ids))
	for _, id := range ids {
		out = append(out, b.Resources[id])
	}
	return out
}

// LoadFromFS loads and merges the named pack directories from fsys in topological dependency order,
// decoding all YAML files with KnownFields(true) and computing separated SimPackHash and LocaleHash.
func LoadFromFS(fsys fs.FS, packDirs []string) (*LoadedBundle, error) {
	manifests := make(map[string]PackManifest, len(packDirs))
	dirByID := make(map[string]string, len(packDirs))

	for _, dir := range packDirs {
		var m PackManifest
		if err := decodeStrictYAML(fsys, path.Join(dir, "pack.yaml"), &m); err != nil {
			return nil, fmt.Errorf("load pack manifest %s: %w", dir, err)
		}
		if m.ID == "" {
			return nil, fmt.Errorf("pack manifest %s missing id", dir)
		}
		if _, dup := manifests[m.ID]; dup {
			return nil, fmt.Errorf("duplicate pack id %q", m.ID)
		}
		manifests[m.ID] = m
		dirByID[m.ID] = dir
	}

	order, err := topoSortPacks(manifests)
	if err != nil {
		return nil, err
	}

	bundle := &LoadedBundle{
		Order:     order,
		Manifests: manifests,
		Calendar:  kernel.DefaultMonthlyCalendar(),
		Stats:     make(map[kernel.StatID]kernel.StatDef),
		Resources: make(map[kernel.ResourceID]kernel.ResourceDef),
		Items:     make(map[string]kernel.ItemDef),
		Catalog:   i18n.NewCatalog(),
	}

	for _, id := range order {
		m := manifests[id]
		dir := dirByID[id]
		if m.Calendar != nil {
			bundle.Calendar = *m.Calendar
		}
		if err := mergeOptionalYAML(fsys, path.Join(dir, "stats.yaml"), func(sf *statsFile) {
			for _, s := range sf.Stats {
				bundle.Stats[s.ID] = s
			}
		}); err != nil {
			return nil, fmt.Errorf("pack %s stats: %w", id, err)
		}
		if err := mergeOptionalYAML(fsys, path.Join(dir, "resources.yaml"), func(rf *resourcesFile) {
			for _, r := range rf.Resources {
				bundle.Resources[r.ID] = r
			}
		}); err != nil {
			return nil, fmt.Errorf("pack %s resources: %w", id, err)
		}
		if err := mergeOptionalYAML(fsys, path.Join(dir, "items.yaml"), func(itf *itemsFile) {
			for _, it := range itf.Items {
				bundle.Items[it.ID] = it
			}
		}); err != nil {
			return nil, fmt.Errorf("pack %s items: %w", id, err)
		}
		for _, lang := range []string{"en", "ru"} {
			if err := mergeOptionalYAML(fsys, path.Join(dir, "locale", lang+".yaml"), func(lf *localeFile) {
				entries := make(map[string]i18n.Entry, len(lf.Strings))
				for k, v := range lf.Strings {
					e := i18n.Entry{Text: v.Text}
					if len(v.Forms) > 0 {
						e.Forms = make(map[i18n.PluralCategory]string, len(v.Forms))
						for fk, fv := range v.Forms {
							e.Forms[i18n.PluralCategory(fk)] = fv
						}
					}
					entries[k] = e
				}
				bundle.Catalog.Merge(lang, entries)
			}); err != nil {
				return nil, fmt.Errorf("pack %s locale %s: %w", id, lang, err)
			}
		}
	}

	simHash, err := computeSimPackHash(bundle)
	if err != nil {
		return nil, err
	}
	locHash, err := computeLocaleHash(bundle.Catalog)
	if err != nil {
		return nil, err
	}
	bundle.simHash = simHash
	bundle.localeHash = locHash
	return bundle, nil
}

// LoadEmbeddedCore loads and validates the embedded core pack.
func LoadEmbeddedCore() (*LoadedBundle, error) {
	b, err := LoadFromFS(EmbeddedFS, []string{"core"})
	if err != nil {
		return nil, err
	}
	if err := Check(b); err != nil {
		return nil, err
	}
	return b, nil
}

// LoadFromDir loads named pack directories from an OS filesystem override path (--pack-dir).
func LoadFromDir(rootDir string, packDirs []string) (*LoadedBundle, error) {
	return LoadFromFS(os.DirFS(rootDir), packDirs)
}

func decodeStrictYAML(fsys fs.FS, filePath string, dst any) error {
	raw, err := fs.ReadFile(fsys, filePath)
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("decode strict yaml %s: %w", filePath, err)
	}
	return nil
}

func mergeOptionalYAML[T any](fsys fs.FS, filePath string, apply func(*T)) error {
	var target T
	err := decodeStrictYAML(fsys, filePath, &target)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	apply(&target)
	return nil
}

func topoSortPacks(manifests map[string]PackManifest) ([]string, error) {
	ids := make([]string, 0, len(manifests))
	for id := range manifests {
		ids = append(ids, id)
	}
	slices.Sort(ids)

	const (
		unvisited = 0
		visiting  = 1
		visited   = 2
	)
	state := make(map[string]int, len(ids))
	order := make([]string, 0, len(ids))

	var dfs func(id string) error
	dfs = func(id string) error {
		switch state[id] {
		case visiting:
			return fmt.Errorf("%w: involving pack %q", ErrPackCycle, id)
		case visited:
			return nil
		}
		state[id] = visiting
		deps := slices.Clone(manifests[id].DependsOn)
		slices.Sort(deps)
		for _, dep := range deps {
			if _, ok := manifests[dep]; !ok {
				return fmt.Errorf("pack %q depends on missing pack %q", id, dep)
			}
			if err := dfs(dep); err != nil {
				return err
			}
		}
		state[id] = visited
		order = append(order, id)
		return nil
	}

	for _, id := range ids {
		if err := dfs(id); err != nil {
			return nil, err
		}
	}
	return order, nil
}

func computeSimPackHash(b *LoadedBundle) (string, error) {
	statIDs := make([]kernel.StatID, 0, len(b.Stats))
	for id := range b.Stats {
		statIDs = append(statIDs, id)
	}
	slices.Sort(statIDs)
	stats := make([]kernel.StatDef, 0, len(statIDs))
	for _, id := range statIDs {
		stats = append(stats, b.Stats[id])
	}

	itemIDs := make([]string, 0, len(b.Items))
	for id := range b.Items {
		itemIDs = append(itemIDs, id)
	}
	slices.Sort(itemIDs)
	items := make([]kernel.ItemDef, 0, len(itemIDs))
	for _, id := range itemIDs {
		items = append(items, b.Items[id])
	}

	payload := struct {
		Order     []string             `json:"order"`
		Calendar  kernel.CalendarDef   `json:"calendar"`
		Stats     []kernel.StatDef     `json:"stats"`
		Resources []kernel.ResourceDef `json:"resources"`
		Items     []kernel.ItemDef     `json:"items"`
	}{
		Order:     b.Order,
		Calendar:  b.Calendar,
		Stats:     stats,
		Resources: b.ResourceList(),
		Items:     items,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("hash sim pack: %w", err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func computeLocaleHash(c *i18n.Catalog) (string, error) {
	langs := make([]string, 0, len(c.Bundles))
	for lang := range c.Bundles {
		langs = append(langs, lang)
	}
	slices.Sort(langs)

	h := sha256.New()
	for _, lang := range langs {
		keys := c.Keys(lang)
		for _, k := range keys {
			entry := c.Bundles[lang][k]
			raw, err := json.Marshal(entry)
			if err != nil {
				return "", fmt.Errorf("hash locale %s.%s: %w", lang, k, err)
			}
			_, _ = fmt.Fprintf(h, "%s:%s=", lang, k)
			_, _ = h.Write(raw)
			_, _ = h.Write([]byte("\n"))
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
