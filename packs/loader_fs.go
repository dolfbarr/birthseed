package packs

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/i18n/rumorph"
	"birthseed/internal/kernel"
)

var namesYAMLShards = []string{
	"names_meta.yaml",
	"names_anglo_west_eu.yaml",
	"names_slavic_baltic.yaml",
	"names_east_asia.yaml",
	"names_south_se_asia.yaml",
	"names_mena_central_asia.yaml",
	"names_latam_africa.yaml",
	"names.yaml",
}

var gameplayYAMLFiles = []string{
	"stats.yaml", "resources.yaml", "items.yaml", "geography.yaml",
	"sectors.yaml", "faculties.yaml", "careers.yaml", "storylets.yaml",
	"storylets_v2160.yaml", "storylets_v2170.yaml", "storylets_v2180.yaml", "storylets_v2190.yaml", "storylets_v2200.yaml", "storylets_v2210.yaml", "storylets_v2220.yaml", "storylets_v2230.yaml",
	"mncs.yaml", "scenarios.yaml", "rituals.yaml", "collections.yaml", "ruleset.yaml",
	"world_earth.yaml", "religions.yaml", "tuition_tiers.yaml",
	"heritage.yaml", "names.yaml",
	"names_meta.yaml", "names_anglo_west_eu.yaml", "names_slavic_baltic.yaml",
	"names_east_asia.yaml", "names_south_se_asia.yaml", "names_mena_central_asia.yaml",
	"names_latam_africa.yaml",
}

// LoadLayered resolves embedded base packs plus optional jailed disk pack directories (--pack-dir),
// validates SemVer constraints and safety limits, and returns a merged LoadedBundle.
func LoadLayered(opts LoadOptions) (*LoadedBundle, error) {
	limits := opts.Limits.normalized()
	sources := make(map[string]PackSource)
	var rootsToClose []*os.Root
	defer func() {
		for _, r := range rootsToClose {
			_ = r.Close()
		}
	}()

	// 1. Register embedded base packs ("core", "modern-2026").
	for _, embDir := range []string{"core", "modern-2026"} {
		var m PackManifest
		if err := decodeStrictYAMLWithLimit(EmbeddedFS, path.Join(embDir, "pack.yaml"), &m, limits.MaxSingleFileBytes, nil); err != nil {
			return nil, fmt.Errorf("load embedded manifest %s: %w", embDir, err)
		}
		sources[m.ID] = PackSource{
			ID:       m.ID,
			FS:       EmbeddedFS,
			SubDir:   embDir,
			Origin:   "embedded",
			Manifest: m,
		}
	}

	// 2. Discover disk packs inside each --pack-dir jailed via os.OpenRoot (Go 1.24+ symlink jail).
	var diskIDs []string
	var manifestBytes int64
	for _, rawDir := range opts.PackDirs {
		dir := strings.TrimSpace(rawDir)
		if dir == "" {
			continue
		}
		absDir, err := filepath.Abs(dir)
		if err != nil {
			return nil, fmt.Errorf("resolve pack-dir %q: %w", dir, err)
		}
		root, err := os.OpenRoot(absDir)
		if err != nil {
			return nil, fmt.Errorf("open pack-dir %q: %w", dir, err)
		}
		rootsToClose = append(rootsToClose, root)
		rootFS := root.FS()

		// Check if root itself is a single pack (contains pack.yaml).
		if st, statErr := fs.Stat(rootFS, "pack.yaml"); statErr == nil && st.Mode().IsRegular() {
			var m PackManifest
			if err := decodeStrictYAMLWithLimit(rootFS, "pack.yaml", &m, limits.MaxSingleFileBytes, &manifestBytes); err != nil {
				return nil, fmt.Errorf("load disk pack manifest %s: %w", dir, err)
			}
			if manifestBytes > limits.MaxTotalBundleBytes {
				return nil, fmt.Errorf("pack manifests exceed maximum byte budget (%d > %d)", manifestBytes, limits.MaxTotalBundleBytes)
			}
			if err := registerDiskPack(sources, &diskIDs, PackSource{
				ID: m.ID, FS: rootFS, SubDir: ".", Origin: "disk", DiskPath: absDir, Manifest: m,
			}, opts.AllowBuiltinOverride); err != nil {
				return nil, err
			}
			continue
		}

		// Otherwise scan immediate subdirectories containing pack.yaml.
		entries, err := fs.ReadDir(rootFS, ".")
		if err != nil {
			return nil, fmt.Errorf("read pack-dir %q: %w", dir, err)
		}
		for _, ent := range entries {
			if !ent.IsDir() {
				continue
			}
			sub := ent.Name()
			manifestPath := path.Join(sub, "pack.yaml")
			st, statErr := fs.Stat(rootFS, manifestPath)
			if statErr != nil {
				continue
			}
			if !st.Mode().IsRegular() {
				return nil, fmt.Errorf("%w: %s is not a regular file", ErrPathEscape, manifestPath)
			}
			var m PackManifest
			if err := decodeStrictYAMLWithLimit(rootFS, manifestPath, &m, limits.MaxSingleFileBytes, &manifestBytes); err != nil {
				return nil, fmt.Errorf("load disk pack manifest %s/%s: %w", dir, sub, err)
			}
			if manifestBytes > limits.MaxTotalBundleBytes {
				return nil, fmt.Errorf("pack manifests exceed maximum byte budget (%d > %d)", manifestBytes, limits.MaxTotalBundleBytes)
			}
			if err := registerDiskPack(sources, &diskIDs, PackSource{
				ID: m.ID, FS: rootFS, SubDir: sub, Origin: "disk", DiskPath: filepath.Join(absDir, sub), Manifest: m,
			}, opts.AllowBuiltinOverride); err != nil {
				return nil, err
			}
		}
	}

	// 3. Determine active target pack set & compute transitive dependency closure.
	var requested []string
	if len(opts.PackIDs) > 0 {
		for _, id := range opts.PackIDs {
			trimmed := strings.TrimSpace(id)
			if trimmed != "" {
				requested = append(requested, trimmed)
			}
		}
	} else {
		base := opts.BaseEmbedded
		if len(base) == 0 && len(diskIDs) == 0 {
			base = []string{"core", "modern-2026"}
		} else if len(base) == 0 {
			// If any disk pack is a standalone scenario, let its own depends_on drive closure;
			// otherwise layer mods/locales on top of core + modern-2026.
			hasScenario := false
			for _, id := range diskIDs {
				if sources[id].Manifest.EffectiveKind() == PackKindScenario {
					hasScenario = true
					break
				}
			}
			if !hasScenario {
				base = []string{"core", "modern-2026"}
			}
		}
		requested = append(requested, base...)
		requested = append(requested, diskIDs...)
	}

	selected := make(map[string]PackSource, len(requested))
	var closeDeps func(id string, depth int) error
	closeDeps = func(id string, depth int) error {
		if depth > limits.MaxDependencyDepth {
			return fmt.Errorf("pack dependency depth exceeds limit %d at %q", limits.MaxDependencyDepth, id)
		}
		if _, ok := selected[id]; ok {
			return nil
		}
		src, ok := sources[id]
		if !ok {
			return fmt.Errorf("missing pack %q", id)
		}
		selected[id] = src
		for _, dep := range src.Manifest.DependsOn {
			if err := closeDeps(dep.ID, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	for _, id := range requested {
		if err := closeDeps(id, 0); err != nil {
			return nil, err
		}
	}
	if len(selected) > limits.MaxPacks {
		return nil, fmt.Errorf("pack count %d exceeds limit %d", len(selected), limits.MaxPacks)
	}

	return loadFromSources(selected, opts.EngineVersion, limits)
}

func registerDiskPack(sources map[string]PackSource, diskIDs *[]string, src PackSource, allowBuiltin bool) error {
	if src.ID == "" {
		return fmt.Errorf("disk pack manifest at %s missing id", src.DiskPath)
	}
	if !packIDPattern.MatchString(src.ID) {
		return fmt.Errorf("invalid pack id %q (must match ^[a-z0-9][a-z0-9_-]{0,63}$)", src.ID)
	}
	if embeddedPackID[src.ID] && !allowBuiltin {
		return fmt.Errorf("%w: %q", ErrBuiltinOverrideForbidden, src.ID)
	}
	if prev, dup := sources[src.ID]; dup && prev.Origin == "disk" {
		return fmt.Errorf("duplicate disk pack id %q", src.ID)
	}
	sources[src.ID] = src
	*diskIDs = append(*diskIDs, src.ID)
	return nil
}

func loadFromSources(sources map[string]PackSource, engineVersion string, limits PackLoadLimits) (*LoadedBundle, error) {
	limits = limits.normalized()
	manifests := make(map[string]PackManifest, len(sources))
	for id, src := range sources {
		if id == "" {
			return nil, fmt.Errorf("pack manifest missing id")
		}
		if !packIDPattern.MatchString(id) {
			return nil, fmt.Errorf("invalid pack id %q", id)
		}
		if engineVersion != "" && src.Manifest.EngineCompat != "" {
			ok, err := kernel.MatchSemVerConstraint(engineVersion, src.Manifest.EngineCompat)
			if err != nil {
				return nil, fmt.Errorf("pack %s engine_compat: %w", id, err)
			}
			if !ok {
				return nil, fmt.Errorf("pack %s requires engine %q (running %s)", id, src.Manifest.EngineCompat, engineVersion)
			}
		}
		manifests[id] = src.Manifest
	}

	order, err := topoSortPacks(manifests)
	if err != nil {
		return nil, err
	}

	// Validate dependency SemVer constraints.
	for _, id := range order {
		m := manifests[id]
		for _, dep := range m.DependsOn {
			if dep.Version == "" {
				continue
			}
			depVer := manifests[dep.ID].EffectiveVersion()
			ok, err := kernel.MatchSemVerConstraint(depVer, dep.Version)
			if err != nil {
				return nil, fmt.Errorf("pack %s depends_on %s version %q: %w", id, dep.ID, dep.Version, err)
			}
			if !ok {
				return nil, fmt.Errorf("pack %s requires %s %q, found %s", id, dep.ID, dep.Version, depVer)
			}
		}
	}

	bundle := &LoadedBundle{
		Order:       order,
		Manifests:   manifests,
		Calendar:    kernel.DefaultMonthlyCalendar(),
		Stats:       make(map[kernel.StatID]kernel.StatDef),
		Resources:   make(map[kernel.ResourceID]kernel.ResourceDef),
		Items:       make(map[string]kernel.ItemDef),
		Countries:   make(map[string]CountryDef),
		Cities:      make(map[string]CityDef),
		Sectors:     make(map[string]SectorDef),
		Faculties:   make(map[string]modern.FacultyDef),
		Careers:     make(map[string]modern.CareerDef),
		Storylets:   make(map[string]modern.StoryletDef),
		MNCs:        make(map[string]MNCDef),
		Scenarios:   make(map[string]modern.ScenarioDef),
		Rituals:     make(map[string]modern.RitualDef),
		Collections: make(map[string]modern.CollectionDef),
		Catalog:     func() *i18n.Catalog { c := i18n.NewCatalog(); c.Morph = rumorph.New(); return c }(),
	}

	var totalBytes int64
	bilateralMap := make(map[string]BilateralDef)
	bilateralOrder := make([]string, 0)

	for _, id := range order {
		src := sources[id]
		m := src.Manifest
		fsys := src.FS
		dir := src.SubDir

		if m.EffectiveKind() == PackKindLocale {
			for _, gp := range gameplayYAMLFiles {
				p := joinPackPath(dir, gp)
				if _, statErr := fs.Stat(fsys, p); statErr == nil {
					return nil, fmt.Errorf("%w: pack %s ships %s", ErrLocalePackGameplayFile, id, gp)
				}
			}
			if m.Calendar != nil || m.ReserveCurrency != "" || m.ReserveAnchorISO3 != "" || m.WorldData != nil || m.Ruleset != "" || m.Tombstones != nil {
				return nil, fmt.Errorf("%w: pack %s cannot declare gameplay manifest overrides", ErrLocalePackGameplayFile, id)
			}
		} else {
			if m.Calendar != nil {
				bundle.Calendar = *m.Calendar
			}
			if m.ReserveCurrency != "" {
				bundle.ReserveCurrency = m.ReserveCurrency
			}
			if m.ReserveAnchorISO3 != "" {
				bundle.ReserveAnchorISO3 = strings.ToUpper(strings.TrimSpace(m.ReserveAnchorISO3))
			}
			if m.WorldData != nil {
				if m.WorldData.DisableDefaultEarth {
					bundle.DisableDefaultEarth = true
				}
				if m.WorldData.SQLitePath != "" && m.WorldData.SQLitePath != "none" {
					if src.Origin == "disk" {
						cleanRel := filepath.Clean(m.WorldData.SQLitePath)
						if filepath.IsAbs(cleanRel) || strings.HasPrefix(cleanRel, "..") {
							return nil, fmt.Errorf("%w: worlddata sqlite_path %q", ErrPathEscape, m.WorldData.SQLitePath)
						}
						st, sErr := fs.Stat(fsys, joinPackPath(dir, filepath.ToSlash(cleanRel)))
						if sErr != nil || !st.Mode().IsRegular() {
							return nil, fmt.Errorf("pack %s worlddata sqlite_path %q unreadable", id, m.WorldData.SQLitePath)
						}
						if st.Size() > limits.MaxWorldDataBytes {
							return nil, fmt.Errorf("pack %s worlddata %q exceeds %d bytes", id, m.WorldData.SQLitePath, limits.MaxWorldDataBytes)
						}
						wdFile, oErr := fsys.Open(joinPackPath(dir, filepath.ToSlash(cleanRel)))
						if oErr != nil {
							return nil, fmt.Errorf("pack %s open worlddata %q: %w", id, m.WorldData.SQLitePath, oErr)
						}
						h := sha256.New()
						_, cErr := io.Copy(h, io.LimitReader(wdFile, limits.MaxWorldDataBytes+1))
						_ = wdFile.Close()
						if cErr != nil {
							return nil, fmt.Errorf("pack %s hash worlddata %q: %w", id, m.WorldData.SQLitePath, cErr)
						}
						bundle.WorldDataSQLitePath = filepath.Join(src.DiskPath, cleanRel)
						bundle.WorldDataSQLiteSHA256 = hex.EncodeToString(h.Sum(nil))
					}
				}
			}
			if m.Tombstones != nil {
				applyTombstones(bundle, m.Tombstones)
			}
			if m.Ruleset != "" {
				cleanRuleset, rErr := sanitizePackRelativePath(m.Ruleset)
				if rErr != nil {
					return nil, fmt.Errorf("pack %s ruleset %q: %w", id, m.Ruleset, rErr)
				}
				var rs modern.WorldRuleset
				if err := decodeStrictYAMLWithLimit(fsys, joinPackPath(dir, cleanRuleset), &rs, limits.MaxSingleFileBytes, &totalBytes); err != nil {
					return nil, fmt.Errorf("pack %s ruleset %s: %w", id, m.Ruleset, err)
				}
				bundle.RulesetDef = &rs
				if rs.BaseEpochYear > 0 && bundle.Calendar.StartYear == 0 {
					bundle.Calendar.StartYear = rs.BaseEpochYear
				}
			}
			if err := mergePackGameplayYAMLs(bundle, id, m, fsys, dir, limits, &totalBytes, bilateralMap, &bilateralOrder); err != nil {
				return nil, err
			}
		}

		if err := mergePackLocales(bundle, id, m, fsys, dir, limits, &totalBytes); err != nil {
			return nil, err
		}
		if totalBytes > limits.MaxTotalBundleBytes {
			return nil, fmt.Errorf("pack bundle exceeds maximum byte budget (%d > %d)", totalBytes, limits.MaxTotalBundleBytes)
		}
	}

	// Materialize deduplicated bilateral list (preserving insertion order for modern-2026 compatibility).
	bundle.Bilateral = make([]BilateralDef, 0, len(bilateralOrder))
	for _, k := range bilateralOrder {
		bundle.Bilateral = append(bundle.Bilateral, bilateralMap[k])
	}

	bundle.populateListCaches()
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

func joinPackPath(dir, rel string) string {
	if dir == "" || dir == "." {
		return path.Clean(rel)
	}
	return path.Join(dir, rel)
}

func applyTombstones(b *LoadedBundle, t *PackTombstones) {
	for _, id := range t.Stats {
		delete(b.Stats, kernel.StatID(id))
	}
	for _, id := range t.Resources {
		delete(b.Resources, kernel.ResourceID(id))
	}
	for _, id := range t.Items {
		delete(b.Items, id)
	}
	for _, id := range t.Countries {
		delete(b.Countries, id)
	}
	for _, id := range t.Cities {
		delete(b.Cities, id)
	}
	for _, id := range t.Sectors {
		delete(b.Sectors, id)
	}
	for _, id := range t.Faculties {
		delete(b.Faculties, id)
	}
	for _, id := range t.Careers {
		delete(b.Careers, id)
	}
	for _, id := range t.Storylets {
		delete(b.Storylets, id)
	}
	for _, id := range t.MNCs {
		delete(b.MNCs, id)
	}
	for _, id := range t.Scenarios {
		delete(b.Scenarios, id)
	}
}

func bilateralCanonicalKey(bi BilateralDef) string {
	a, b := bi.From, bi.To
	if bi.Kind == kernel.RelTradePact && a > b {
		a, b = b, a
	}
	return a + "|" + b + "|" + bi.Kind
}

func mergePackGameplayYAMLs(
	bundle *LoadedBundle,
	id string,
	m PackManifest,
	fsys fs.FS,
	dir string,
	limits PackLoadLimits,
	totalBytes *int64,
	bilateralMap map[string]BilateralDef,
	bilateralOrder *[]string,
) error {
	if err := mergeOptionalYAMLLimited(fsys, joinPackPath(dir, "stats.yaml"), limits.MaxSingleFileBytes, totalBytes, func(sf *statsFile) error {
		seen := make(map[kernel.StatID]bool, len(sf.Stats))
		for _, s := range sf.Stats {
			if seen[s.ID] {
				return fmt.Errorf("duplicate stat id %q in same file", s.ID)
			}
			seen[s.ID] = true
			if _, exists := bundle.Stats[s.ID]; exists && !m.AllowsOverride("stats") {
				return fmt.Errorf("override of stat %q not permitted by merge_policy", s.ID)
			}
			bundle.Stats[s.ID] = s
		}
		return checkCollectionCap("stats", len(bundle.Stats), limits.MaxEntriesPerCollection)
	}); err != nil {
		return fmt.Errorf("pack %s stats: %w", id, err)
	}
	if err := mergeOptionalYAMLLimited(fsys, joinPackPath(dir, "resources.yaml"), limits.MaxSingleFileBytes, totalBytes, func(rf *resourcesFile) error {
		seen := make(map[kernel.ResourceID]bool, len(rf.Resources))
		for _, r := range rf.Resources {
			if seen[r.ID] {
				return fmt.Errorf("duplicate resource id %q in same file", r.ID)
			}
			seen[r.ID] = true
			if _, exists := bundle.Resources[r.ID]; exists && !m.AllowsOverride("resources") {
				return fmt.Errorf("override of resource %q not permitted by merge_policy", r.ID)
			}
			bundle.Resources[r.ID] = r
		}
		return checkCollectionCap("resources", len(bundle.Resources), limits.MaxEntriesPerCollection)
	}); err != nil {
		return fmt.Errorf("pack %s resources: %w", id, err)
	}
	if err := mergeOptionalYAMLLimited(fsys, joinPackPath(dir, "items.yaml"), limits.MaxSingleFileBytes, totalBytes, func(itf *itemsFile) error {
		seen := make(map[string]bool, len(itf.Items))
		for _, it := range itf.Items {
			if seen[it.ID] {
				return fmt.Errorf("duplicate item id %q in same file", it.ID)
			}
			seen[it.ID] = true
			if _, exists := bundle.Items[it.ID]; exists && !m.AllowsOverride("items") {
				return fmt.Errorf("override of item %q not permitted by merge_policy", it.ID)
			}
			bundle.Items[it.ID] = it
		}
		return checkCollectionCap("items", len(bundle.Items), limits.MaxEntriesPerCollection)
	}); err != nil {
		return fmt.Errorf("pack %s items: %w", id, err)
	}
	if err := mergeOptionalYAMLLimited(fsys, joinPackPath(dir, "geography.yaml"), limits.MaxSingleFileBytes, totalBytes, func(gf *geographyFile) error {
		seenC := make(map[string]bool, len(gf.Countries))
		for _, c := range gf.Countries {
			if seenC[c.ID] {
				return fmt.Errorf("duplicate country id %q in same file", c.ID)
			}
			seenC[c.ID] = true
			if _, exists := bundle.Countries[c.ID]; exists && !m.AllowsOverride("countries") {
				return fmt.Errorf("override of country %q not permitted by merge_policy", c.ID)
			}
			bundle.Countries[c.ID] = c
		}
		seenCi := make(map[string]bool, len(gf.Cities))
		for _, ci := range gf.Cities {
			if seenCi[ci.ID] {
				return fmt.Errorf("duplicate city id %q in same file", ci.ID)
			}
			seenCi[ci.ID] = true
			if _, exists := bundle.Cities[ci.ID]; exists && !m.AllowsOverride("cities") {
				return fmt.Errorf("override of city %q not permitted by merge_policy", ci.ID)
			}
			bundle.Cities[ci.ID] = ci
		}
		for _, bi := range gf.Bilateral {
			k := bilateralCanonicalKey(bi)
			if _, existed := bilateralMap[k]; !existed {
				*bilateralOrder = append(*bilateralOrder, k)
			}
			bilateralMap[k] = bi
		}
		if err := checkCollectionCap("countries", len(bundle.Countries), limits.MaxEntriesPerCollection); err != nil {
			return err
		}
		return checkCollectionCap("cities", len(bundle.Cities), limits.MaxEntriesPerCollection)
	}); err != nil {
		return fmt.Errorf("pack %s geography: %w", id, err)
	}
	if err := mergeOptionalYAMLLimited(fsys, joinPackPath(dir, "sectors.yaml"), limits.MaxSingleFileBytes, totalBytes, func(sf *sectorsFile) error {
		seen := make(map[string]bool, len(sf.Sectors))
		for _, sec := range sf.Sectors {
			if seen[sec.ID] {
				return fmt.Errorf("duplicate sector id %q in same file", sec.ID)
			}
			seen[sec.ID] = true
			if _, exists := bundle.Sectors[sec.ID]; exists && !m.AllowsOverride("sectors") {
				return fmt.Errorf("override of sector %q not permitted by merge_policy", sec.ID)
			}
			bundle.Sectors[sec.ID] = sec
		}
		return checkCollectionCap("sectors", len(bundle.Sectors), limits.MaxEntriesPerCollection)
	}); err != nil {
		return fmt.Errorf("pack %s sectors: %w", id, err)
	}
	if err := mergeOptionalYAMLLimited(fsys, joinPackPath(dir, "faculties.yaml"), limits.MaxSingleFileBytes, totalBytes, func(ff *facultiesFile) error {
		seen := make(map[string]bool, len(ff.Faculties))
		for _, f := range ff.Faculties {
			if seen[f.ID] {
				return fmt.Errorf("duplicate faculty id %q in same file", f.ID)
			}
			seen[f.ID] = true
			if _, exists := bundle.Faculties[f.ID]; exists && !m.AllowsOverride("faculties") {
				return fmt.Errorf("override of faculty %q not permitted by merge_policy", f.ID)
			}
			bundle.Faculties[f.ID] = f
		}
		return checkCollectionCap("faculties", len(bundle.Faculties), limits.MaxEntriesPerCollection)
	}); err != nil {
		return fmt.Errorf("pack %s faculties: %w", id, err)
	}
	if err := mergeOptionalYAMLLimited(fsys, joinPackPath(dir, "careers.yaml"), limits.MaxSingleFileBytes, totalBytes, func(cf *careersFile) error {
		seen := make(map[string]bool, len(cf.Careers))
		for _, c := range cf.Careers {
			if seen[c.ID] {
				return fmt.Errorf("duplicate career id %q in same file", c.ID)
			}
			seen[c.ID] = true
			if _, exists := bundle.Careers[c.ID]; exists && !m.AllowsOverride("careers") {
				return fmt.Errorf("override of career %q not permitted by merge_policy", c.ID)
			}
			bundle.Careers[c.ID] = c
		}
		return checkCollectionCap("careers", len(bundle.Careers), limits.MaxEntriesPerCollection)
	}); err != nil {
		return fmt.Errorf("pack %s careers: %w", id, err)
	}
	for _, stFile := range []string{"storylets.yaml", "storylets_v240.yaml", "storylets_v290.yaml", "storylets_v2100.yaml", "storylets_v2120.yaml", "storylets_v2130.yaml", "storylets_v2150.yaml", "storylets_v2160.yaml", "storylets_v2170.yaml", "storylets_v2180.yaml", "storylets_v2190.yaml", "storylets_v2200.yaml", "storylets_v2210.yaml", "storylets_v2220.yaml", "storylets_v2230.yaml"} {
		if err := mergeOptionalYAMLLimited(fsys, joinPackPath(dir, stFile), limits.MaxSingleFileBytes, totalBytes, func(stf *storyletsFile) error {
			seen := make(map[string]bool, len(stf.Storylets))
			for _, st := range stf.Storylets {
				if seen[st.ID] {
					return fmt.Errorf("duplicate storylet id %q", st.ID)
				}
				seen[st.ID] = true
				if _, exists := bundle.Storylets[st.ID]; exists && !m.AllowsOverride("storylets") {
					return fmt.Errorf("override of storylet %q not permitted by merge_policy", st.ID)
				}
				bundle.Storylets[st.ID] = st
			}
			return checkCollectionCap("storylets", len(bundle.Storylets), limits.MaxEntriesPerCollection)
		}); err != nil {
			return fmt.Errorf("pack %s %s: %w", id, stFile, err)
		}
	}
	if err := mergeOptionalYAMLLimited(fsys, joinPackPath(dir, "mncs.yaml"), limits.MaxSingleFileBytes, totalBytes, func(mf *mncsFile) error {
		seen := make(map[string]bool, len(mf.MNCs))
		for _, mnc := range mf.MNCs {
			if seen[mnc.ID] {
				return fmt.Errorf("duplicate mnc id %q", mnc.ID)
			}
			seen[mnc.ID] = true
			if _, exists := bundle.MNCs[mnc.ID]; exists && !m.AllowsOverride("mncs") {
				return fmt.Errorf("override of mnc %q not permitted by merge_policy", mnc.ID)
			}
			bundle.MNCs[mnc.ID] = mnc
		}
		return checkCollectionCap("mncs", len(bundle.MNCs), limits.MaxEntriesPerCollection)
	}); err != nil {
		return fmt.Errorf("pack %s mncs: %w", id, err)
	}
	if err := mergeOptionalYAMLLimited(fsys, joinPackPath(dir, "scenarios.yaml"), limits.MaxSingleFileBytes, totalBytes, func(sf *scenariosFile) error {
		seen := make(map[string]bool, len(sf.Scenarios))
		for _, sc := range sf.Scenarios {
			if seen[sc.ID] {
				return fmt.Errorf("duplicate scenario id %q", sc.ID)
			}
			seen[sc.ID] = true
			if _, exists := bundle.Scenarios[sc.ID]; exists && !m.AllowsOverride("scenarios") {
				return fmt.Errorf("override of scenario %q not permitted by merge_policy", sc.ID)
			}
			bundle.Scenarios[sc.ID] = sc
		}
		return checkCollectionCap("scenarios", len(bundle.Scenarios), limits.MaxEntriesPerCollection)
	}); err != nil {
		return fmt.Errorf("pack %s scenarios: %w", id, err)
	}
	if err := mergeOptionalYAMLLimited(fsys, joinPackPath(dir, "rituals.yaml"), limits.MaxSingleFileBytes, totalBytes, func(rf *ritualsFile) error {
		seen := make(map[string]bool, len(rf.Rituals))
		for _, r := range rf.Rituals {
			if seen[r.ID] {
				return fmt.Errorf("duplicate ritual id %q", r.ID)
			}
			seen[r.ID] = true
			if _, exists := bundle.Rituals[r.ID]; exists && !m.AllowsOverride("rituals") {
				return fmt.Errorf("override of ritual %q not permitted by merge_policy", r.ID)
			}
			bundle.Rituals[r.ID] = r
		}
		return checkCollectionCap("rituals", len(bundle.Rituals), limits.MaxEntriesPerCollection)
	}); err != nil {
		return fmt.Errorf("pack %s rituals: %w", id, err)
	}
	if err := mergeOptionalYAMLLimited(fsys, joinPackPath(dir, "collections.yaml"), limits.MaxSingleFileBytes, totalBytes, func(cf *collectionsFile) error {
		seen := make(map[string]bool, len(cf.Collections))
		for _, c := range cf.Collections {
			if seen[c.ID] {
				return fmt.Errorf("duplicate collection id %q", c.ID)
			}
			seen[c.ID] = true
			if _, exists := bundle.Collections[c.ID]; exists && !m.AllowsOverride("collections") {
				return fmt.Errorf("override of collection %q not permitted by merge_policy", c.ID)
			}
			bundle.Collections[c.ID] = c
		}
		return checkCollectionCap("collections", len(bundle.Collections), limits.MaxEntriesPerCollection)
	}); err != nil {
		return fmt.Errorf("pack %s collections: %w", id, err)
	}
	if err := mergeOptionalYAMLLimited(fsys, joinPackPath(dir, "world_earth.yaml"), limits.MaxSingleFileBytes, totalBytes, func(we *WorldEarthPackData) error {
		mergeWorldEarthPackData(&bundle.WorldEarth, we)
		return nil
	}); err != nil {
		return fmt.Errorf("pack %s world_earth: %w", id, err)
	}
	if err := mergeOptionalYAMLLimited(fsys, joinPackPath(dir, "religions.yaml"), limits.MaxSingleFileBytes, totalBytes, func(rd *modern.ReligionTableData) error {
		mergeReligionTableData(&bundle.Religions, rd)
		return nil
	}); err != nil {
		return fmt.Errorf("pack %s religions: %w", id, err)
	}
	if err := mergeOptionalYAMLLimited(fsys, joinPackPath(dir, "tuition_tiers.yaml"), limits.MaxSingleFileBytes, totalBytes, func(td *modern.TuitionTableData) error {
		mergeTuitionTableData(&bundle.TuitionTiers, td)
		return nil
	}); err != nil {
		return fmt.Errorf("pack %s tuition_tiers: %w", id, err)
	}
	if err := mergeOptionalYAMLLimited(fsys, joinPackPath(dir, "heritage.yaml"), limits.MaxSingleFileBytes, totalBytes, func(hd *HeritagePackData) error {
		mergeHeritagePackData(&bundle.Heritage, hd)
		return nil
	}); err != nil {
		return fmt.Errorf("pack %s heritage: %w", id, err)
	}
	for _, nameFile := range namesYAMLShards {
		if err := mergeOptionalYAMLLimited(fsys, joinPackPath(dir, nameFile), limits.MaxSingleFileBytes, totalBytes, func(nd *NamesPackData) error {
			mergeNamesPackData(&bundle.Names, nd)
			return nil
		}); err != nil {
			return fmt.Errorf("pack %s %s: %w", id, nameFile, err)
		}
	}
	return nil
}

func mergePackLocales(
	bundle *LoadedBundle,
	id string,
	m PackManifest,
	fsys fs.FS,
	dir string,
	limits PackLoadLimits,
	totalBytes *int64,
) error {
	langSet := map[string]bool{"en": true, "ru": true}
	for _, l := range m.Languages {
		ll := strings.ToLower(strings.TrimSpace(l))
		if ll != "" && bcp47Pattern.MatchString(ll) {
			langSet[ll] = true
		}
	}
	locDir := joinPackPath(dir, "locale")
	if entries, err := fs.ReadDir(fsys, locDir); err == nil {
		for _, ent := range entries {
			if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".yaml") {
				continue
			}
			base := strings.TrimSuffix(ent.Name(), ".yaml")
			base = strings.TrimPrefix(base, "chronicle_")
			base = strings.TrimPrefix(base, "narrative_")
			base = strings.TrimPrefix(base, "v2150_")
			base = strings.TrimPrefix(base, "v2160_")
			base = strings.TrimPrefix(base, "v2170_")
			base = strings.TrimPrefix(base, "v2180_")
			base = strings.TrimPrefix(base, "v2190_")
			base = strings.TrimPrefix(base, "v2200_")
			base = strings.TrimPrefix(base, "v2210_")
			base = strings.TrimPrefix(base, "v2220_")
			base = strings.TrimPrefix(base, "v2230_")
			base = strings.TrimPrefix(base, "v2231_ui_")
			base = strings.TrimPrefix(base, "v320_errors_")
			base = strings.TrimPrefix(base, "v322_sim_")
			base = strings.TrimPrefix(base, "v322_server_errors_")
			base = strings.TrimPrefix(base, "v400_security_")
			base = strings.TrimPrefix(base, "v400_tier01_")
			base = strings.ToLower(base)
			if bcp47Pattern.MatchString(base) {
				langSet[base] = true
			}
		}
	}
	langs := make([]string, 0, len(langSet))
	for l := range langSet {
		langs = append(langs, l)
	}
	slices.Sort(langs)

	for _, lang := range langs {
		for _, fname := range []string{lang + ".yaml", "chronicle_" + lang + ".yaml", "narrative_" + lang + ".yaml", "v2150_" + lang + ".yaml", "v2160_" + lang + ".yaml", "v2170_" + lang + ".yaml", "v2180_" + lang + ".yaml", "v2190_" + lang + ".yaml", "v2200_" + lang + ".yaml", "v2210_" + lang + ".yaml", "v2220_" + lang + ".yaml", "v2230_" + lang + ".yaml", "v2231_ui_" + lang + ".yaml", "v320_errors_" + lang + ".yaml", "v322_sim_" + lang + ".yaml", "v322_server_errors_" + lang + ".yaml", "v400_security_" + lang + ".yaml", "v400_tier01_" + lang + ".yaml"} {
			if err := mergeOptionalYAMLLimited(fsys, joinPackPath(locDir, fname), limits.MaxSingleFileBytes, totalBytes, func(lf *localeFile) error {
				entries := make(map[string]i18n.Entry, len(lf.Strings))
				for k, v := range lf.Strings {
					e := i18n.Entry{
						Text:   v.Text,
						Gender: v.Gender,
						Prep:   v.Prep,
						Cases:  v.Cases,
					}
					if len(v.Forms) > 0 {
						e.Forms = make(map[i18n.PluralCategory]string, len(v.Forms))
						for fk, fv := range v.Forms {
							e.Forms[i18n.PluralCategory(fk)] = fv
						}
					}
					entries[k] = e
				}
				bundle.Catalog.Merge(lang, entries)
				return nil
			}); err != nil {
				return fmt.Errorf("pack %s locale %s (%s): %w", id, lang, fname, err)
			}
		}
	}
	return nil
}

func checkCollectionCap(name string, count, capLimit int) error {
	if capLimit > 0 && count > capLimit {
		return fmt.Errorf("%s entries %d exceed cap %d", name, count, capLimit)
	}
	return nil
}

const (
	maxYAMLNodes   = 250_000
	maxYAMLAliases = 256
	maxYAMLDepth   = 64
)

func sanitizePackRelativePath(rel string) (string, error) {
	trimmed := strings.TrimSpace(rel)
	if trimmed == "" || strings.Contains(trimmed, "\\") {
		return "", fmt.Errorf("%w: invalid relative path %q", ErrPathEscape, rel)
	}
	cleaned := path.Clean(trimmed)
	if path.IsAbs(cleaned) || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", fmt.Errorf("%w: path traversal %q", ErrPathEscape, rel)
	}
	return cleaned, nil
}

func validateYAMLAliasBudget(root *yaml.Node) error {
	if root == nil {
		return nil
	}
	nodes := 0
	aliases := 0
	var walk func(n *yaml.Node, depth int) error
	walk = func(n *yaml.Node, depth int) error {
		if n == nil {
			return nil
		}
		if depth > maxYAMLDepth {
			return fmt.Errorf("yaml nesting depth exceeds %d", maxYAMLDepth)
		}
		nodes++
		if nodes > maxYAMLNodes {
			return fmt.Errorf("yaml node count exceeds %d", maxYAMLNodes)
		}
		if n.Kind == yaml.AliasNode {
			aliases++
			if aliases > maxYAMLAliases {
				return fmt.Errorf("yaml alias count exceeds %d (possible alias bomb)", maxYAMLAliases)
			}
			// Do not recurse into n.Alias target to avoid exponential traversal while still bounding alias expansion.
			return nil
		}
		for _, child := range n.Content {
			if err := walk(child, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(root, 0)
}

func decodeStrictYAMLWithLimit(fsys fs.FS, filePath string, out any, maxBytes int64, totalBytes *int64) error {
	st, err := fs.Stat(fsys, filePath)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("%w: %s is not a regular file", ErrPathEscape, filePath)
	}
	f, err := fsys.Open(filePath)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	raw, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return err
	}
	if int64(len(raw)) > maxBytes {
		return fmt.Errorf("pack yaml %s exceeds max size %d bytes", filePath, maxBytes)
	}
	if totalBytes != nil {
		*totalBytes += int64(len(raw))
	}
	var root yaml.Node
	if err := yaml.Unmarshal(raw, &root); err != nil {
		return fmt.Errorf("decode %s: %w", filePath, err)
	}
	if err := validateYAMLAliasBudget(&root); err != nil {
		return fmt.Errorf("decode %s: %w", filePath, err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil {
		return fmt.Errorf("decode %s: %w", filePath, err)
	}
	return nil
}

func mergeOptionalYAMLLimited[T any](fsys fs.FS, filePath string, maxBytes int64, totalBytes *int64, apply func(*T) error) error {
	var parsed T
	err := decodeStrictYAMLWithLimit(fsys, filePath, &parsed, maxBytes, totalBytes)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	return apply(&parsed)
}

func sortedBilateralForHash(in []BilateralDef) []BilateralDef {
	out := slices.Clone(in)
	slices.SortFunc(out, func(a, b BilateralDef) int {
		return cmp.Or(
			strings.Compare(a.From, b.From),
			strings.Compare(a.To, b.To),
			strings.Compare(a.Kind, b.Kind),
		)
	})
	return out
}
