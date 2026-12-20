package packs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/i18n/rumorph"
	"birthseed/internal/kernel"
)

const MaxPackYAMLBytes = 16 << 20

var ErrPackCycle = errors.New("packs: cyclic pack dependency detected")

// PackManifest describes one layered scenario pack (pack.yaml).
type PackManifest struct {
	ID        string              `yaml:"id" json:"id"`
	Version   int                 `yaml:"version" json:"version"`
	DependsOn []string            `yaml:"depends_on" json:"depends_on"`
	Calendar  *kernel.CalendarDef `yaml:"calendar,omitempty" json:"calendar,omitempty"`
}

// CountryDef defines a country baseline from geography.yaml.
type CountryDef struct {
	ID                  string            `yaml:"id" json:"id"`
	ISO3                string            `yaml:"iso3" json:"iso3"`
	NameKey             string            `yaml:"name_key" json:"name_key"`
	Currency            kernel.ResourceID `yaml:"currency" json:"currency"`
	PotentialGDP        float64           `yaml:"potential_gdp" json:"potential_gdp"`
	TargetInflation     float64           `yaml:"target_inflation" json:"target_inflation"`
	NaturalUnemp        float64           `yaml:"natural_unemp" json:"natural_unemp"`
	NeutralRate         float64           `yaml:"neutral_rate" json:"neutral_rate"`
	InitGDP             float64           `yaml:"init_gdp" json:"init_gdp"`
	InitInflation       float64           `yaml:"init_inflation" json:"init_inflation"`
	InitPolicyRate      float64           `yaml:"init_policy_rate" json:"init_policy_rate"`
	InitUnemployment    float64           `yaml:"init_unemployment" json:"init_unemployment"`
	InitStability       float64           `yaml:"init_stability" json:"init_stability"`
	IncomeTaxRate       float64           `yaml:"income_tax_rate" json:"income_tax_rate"`
	CapGainsTaxRate     float64           `yaml:"cap_gains_tax_rate" json:"cap_gains_tax_rate"`
	InheritanceTaxRate  float64           `yaml:"inheritance_tax_rate" json:"inheritance_tax_rate"`
	ExitTaxThreshold    kernel.Amount     `yaml:"exit_tax_threshold" json:"exit_tax_threshold"`
	LifeExpectancy      float64           `yaml:"life_expectancy" json:"life_expectancy"`
	IncomeGini          float64           `yaml:"income_gini" json:"income_gini"`
	WealthGini          float64           `yaml:"wealth_gini" json:"wealth_gini"`
	AnnualBirths        int64             `yaml:"annual_births" json:"annual_births"`
	TZOffset            int               `yaml:"tz_offset" json:"tz_offset"`
	PrimaryEnrollRate   float64           `yaml:"primary_enroll_rate,omitempty" json:"primary_enroll_rate,omitempty"`
	SecondaryEnrollRate float64           `yaml:"secondary_enroll_rate,omitempty" json:"secondary_enroll_rate,omitempty"`
	TertiaryEnrollRate  float64           `yaml:"tertiary_enroll_rate,omitempty" json:"tertiary_enroll_rate,omitempty"`
	ChildLabourRate     float64           `yaml:"child_labour_rate,omitempty" json:"child_labour_rate,omitempty"`
	GDPPerCapitaUSD     float64           `yaml:"gdp_per_capita_usd,omitempty" json:"gdp_per_capita_usd,omitempty"`
	WealthParetoAlpha   float64           `yaml:"wealth_pareto_alpha,omitempty" json:"wealth_pareto_alpha,omitempty"`
	Region              string            `yaml:"region,omitempty" json:"region,omitempty"`
	IllnessRiskMult     float64           `yaml:"illness_risk_mult,omitempty" json:"illness_risk_mult,omitempty"`
	HealthcareRegime    string            `yaml:"healthcare_regime,omitempty" json:"healthcare_regime,omitempty"`
	HealthcareOOPShare  float64           `yaml:"healthcare_oop_share,omitempty" json:"healthcare_oop_share,omitempty"`
	PaidSickTier        string            `yaml:"paid_sick_tier,omitempty" json:"paid_sick_tier,omitempty"`
	TobaccoPrev         float64           `yaml:"tobacco_prev,omitempty" json:"tobacco_prev,omitempty"`
	AUDPrev             float64           `yaml:"aud_prev,omitempty" json:"aud_prev,omitempty"`
}

// CityDef defines a city baseline from geography.yaml.
type CityDef struct {
	ID               string             `yaml:"id" json:"id"`
	CountryID        string             `yaml:"country_id" json:"country_id"`
	NameKey          string             `yaml:"name_key" json:"name_key"`
	Population       int64              `yaml:"population" json:"population"`
	CostOfLivingMult float64            `yaml:"cost_of_living_mult" json:"cost_of_living_mult"`
	MedianFormalWage kernel.Amount      `yaml:"median_formal_wage" json:"median_formal_wage"`
	PropertyIndex    float64            `yaml:"property_index" json:"property_index"`
	RentIndex        float64            `yaml:"rent_index" json:"rent_index"`
	MonthlyDepthUSD  kernel.Amount      `yaml:"monthly_depth_usd" json:"monthly_depth_usd"`
	SectorBonuses    map[string]float64 `yaml:"sector_bonuses" json:"sector_bonuses"`
}

// BilateralDef declares an initial geopolitical relation between two countries.
type BilateralDef struct {
	From     string  `yaml:"from" json:"from"`
	To       string  `yaml:"to" json:"to"`
	Kind     string  `yaml:"kind" json:"kind"`
	Strength float64 `yaml:"strength" json:"strength"`
}

// SectorDef defines a tradable equity sector from sectors.yaml.
type SectorDef struct {
	ID                   string        `yaml:"id" json:"id"`
	NameKey              string        `yaml:"name_key" json:"name_key"`
	BasePriceUSD         kernel.Amount `yaml:"base_price_usd" json:"base_price_usd"`
	DividendYield        float64       `yaml:"dividend_yield" json:"dividend_yield"`
	RateSensitivity      float64       `yaml:"rate_sensitivity" json:"rate_sensitivity"`
	InflationPassthrough float64       `yaml:"inflation_passthrough" json:"inflation_passthrough"`
	Beta                 float64       `yaml:"beta" json:"beta"`
	Volatility           float64       `yaml:"volatility" json:"volatility"`
	MarketDepthUSD       kernel.Amount `yaml:"market_depth_usd" json:"market_depth_usd"`
}

// MNCDef defines one fictional global multinational analogue from mncs.yaml (v0.14.2).
type MNCDef struct {
	ID              string   `yaml:"id" json:"id"`
	LegacyIDs       []string `yaml:"legacy_ids,omitempty" json:"legacy_ids,omitempty"`
	NameKey         string   `yaml:"name_key" json:"name_key"`
	HQISO3          string   `yaml:"hq_iso3" json:"hq_iso3"`
	SectorID        string   `yaml:"sector_id" json:"sector_id"`
	FootprintISO3s  []string `yaml:"footprint_iso3s" json:"footprint_iso3s"`
	FootprintCities []string `yaml:"footprint_cities" json:"footprint_cities"`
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

type geographyFile struct {
	Countries []CountryDef   `yaml:"countries"`
	Cities    []CityDef      `yaml:"cities"`
	Bilateral []BilateralDef `yaml:"bilateral"`
}

type sectorsFile struct {
	Sectors []SectorDef `yaml:"sectors"`
}

type careersFile struct {
	Careers []modern.CareerDef `yaml:"careers"`
}

type facultiesFile struct {
	Faculties []modern.FacultyDef `yaml:"faculties"`
}

type storyletsFile struct {
	Storylets []modern.StoryletDef `yaml:"storylets"`
}

type mncsFile struct {
	MNCs []MNCDef `yaml:"mncs"`
}

type scenariosFile struct {
	Scenarios []modern.ScenarioDef `yaml:"scenarios"`
}

type localeEntryYAML struct {
	Text   string            `yaml:"text"`
	Forms  map[string]string `yaml:"forms"`
	Gender string            `yaml:"gender,omitempty"`
	Prep   string            `yaml:"prep,omitempty"`
	Cases  map[string]string `yaml:"cases,omitempty"`
}

type localeFile struct {
	Strings map[string]localeEntryYAML `yaml:"strings"`
}

// LoadedBundle is the merged, validated, read-only output of loading one or more layered packs.
// Implements kernel.WorldCatalog.
type LoadedBundle struct {
	Order        []string
	Manifests    map[string]PackManifest
	Calendar     kernel.CalendarDef
	Stats        map[kernel.StatID]kernel.StatDef
	Resources    map[kernel.ResourceID]kernel.ResourceDef
	Items        map[string]kernel.ItemDef
	Countries    map[string]CountryDef
	Cities       map[string]CityDef
	Bilateral    []BilateralDef
	Sectors      map[string]SectorDef
	Faculties    map[string]modern.FacultyDef
	Careers      map[string]modern.CareerDef
	Storylets    map[string]modern.StoryletDef
	MNCs         map[string]MNCDef
	Scenarios    map[string]modern.ScenarioDef
	WorldEarth   *WorldEarthPackData
	Religions    *modern.ReligionTableData
	TuitionTiers *modern.TuitionTableData
	Heritage     *HeritagePackData
	Names        *NamesPackData
	Catalog      *i18n.Catalog
	simHash      string
	localeHash   string

	cachedResources   []kernel.ResourceDef
	cachedCountries   []CountryDef
	cachedCities      []CityDef
	cachedSectors     []SectorDef
	cachedFaculties   []modern.FacultyDef
	cachedCareers     []modern.CareerDef
	cachedStorylets   []modern.StoryletDef
	cachedMNCs        []MNCDef
	cachedScenarios   []modern.ScenarioDef
	legacyMNCAliases  map[string]string
	legacyMNCNameKeys map[string]string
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
func (b *LoadedBundle) SimPackHash() string { return b.simHash }

// LocaleHash returns the separate SHA-256 hash of presentation localization strings.
func (b *LoadedBundle) LocaleHash() string { return b.localeHash }

func sortedMapValues[K ~string, V any](m map[K]V) []V {
	if len(m) == 0 {
		return []V{}
	}
	ids := make([]K, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	out := make([]V, 0, len(ids))
	for _, id := range ids {
		out = append(out, m[id])
	}
	return out
}

func cachedOrSortedMapValues[K ~string, V any](m map[K]V, cached []V) []V {
	if len(m) == 0 {
		return []V{}
	}
	if cached != nil && len(cached) == len(m) {
		return slices.Clone(cached)
	}
	return sortedMapValues(m)
}

func (b *LoadedBundle) populateListCaches() {
	b.cachedResources = sortedMapValues(b.Resources)
	b.cachedCountries = sortedMapValues(b.Countries)
	b.cachedCities = sortedMapValues(b.Cities)
	b.cachedSectors = sortedMapValues(b.Sectors)
	b.cachedFaculties = sortedMapValues(b.Faculties)
	b.cachedCareers = sortedMapValues(b.Careers)
	b.cachedStorylets = sortedMapValues(b.Storylets)
	b.cachedMNCs = sortedMapValues(b.MNCs)
	b.cachedScenarios = sortedMapValues(b.Scenarios)
	b.legacyMNCAliases = make(map[string]string)
	b.legacyMNCNameKeys = make(map[string]string)
	for _, m := range b.cachedMNCs {
		for _, legacyID := range m.LegacyIDs {
			lid := strings.TrimSpace(legacyID)
			if lid == "" {
				continue
			}
			b.legacyMNCAliases[lid] = m.ID
			if slug, ok := strings.CutPrefix(lid, "mnc:"); ok && slug != "" && m.NameKey != "" {
				b.legacyMNCNameKeys["modern.mnc."+slug] = m.NameKey
			}
		}
	}
}

// CanonicalizeMNCID resolves legacy pre-v1.0.5 MNC identifiers to their canonical v1.0.5 ID.
func (b *LoadedBundle) CanonicalizeMNCID(id string) string {
	if b == nil {
		return id
	}
	if next, ok := b.legacyMNCAliases[id]; ok && next != "" {
		return next
	}
	return id
}

// CanonicalizeMNCNameKey resolves legacy pre-v1.0.5 modern.mnc.* locale keys to canonical keys.
func (b *LoadedBundle) CanonicalizeMNCNameKey(key string) string {
	if b == nil {
		return key
	}
	if next, ok := b.legacyMNCNameKeys[key]; ok && next != "" {
		return next
	}
	return key
}

// LookupMNC resolves an MNC definition by canonical or legacy pre-v1.0.5 ID.
func (b *LoadedBundle) LookupMNC(id string) (MNCDef, bool) {
	if b == nil {
		return MNCDef{}, false
	}
	def, ok := b.MNCs[b.CanonicalizeMNCID(id)]
	return def, ok
}

// ResourceList returns all registered resources sorted canonically by ResourceID.
func (b *LoadedBundle) ResourceList() []kernel.ResourceDef {
	return cachedOrSortedMapValues(b.Resources, b.cachedResources)
}

// CountryList returns all countries sorted by ID.
func (b *LoadedBundle) CountryList() []CountryDef {
	return cachedOrSortedMapValues(b.Countries, b.cachedCountries)
}

// CityList returns all cities sorted by ID.
func (b *LoadedBundle) CityList() []CityDef {
	return cachedOrSortedMapValues(b.Cities, b.cachedCities)
}

// SectorList returns all sectors sorted by ID.
func (b *LoadedBundle) SectorList() []SectorDef {
	return cachedOrSortedMapValues(b.Sectors, b.cachedSectors)
}

// FacultyList returns all academic faculty definitions sorted by ID.
func (b *LoadedBundle) FacultyList() []modern.FacultyDef {
	return cachedOrSortedMapValues(b.Faculties, b.cachedFaculties)
}

// CareerList returns all career definitions sorted by ID.
func (b *LoadedBundle) CareerList() []modern.CareerDef {
	return cachedOrSortedMapValues(b.Careers, b.cachedCareers)
}

// StoryletList returns all QBN storylets sorted by ID.
func (b *LoadedBundle) StoryletList() []modern.StoryletDef {
	return cachedOrSortedMapValues(b.Storylets, b.cachedStorylets)
}

// MNCList returns all multinational corporation analogues sorted canonically by ID.
func (b *LoadedBundle) MNCList() []MNCDef {
	return cachedOrSortedMapValues(b.MNCs, b.cachedMNCs)
}

// ScenarioList returns all curated playable scenarios sorted canonically by ID.
func (b *LoadedBundle) ScenarioList() []modern.ScenarioDef {
	return cachedOrSortedMapValues(b.Scenarios, b.cachedScenarios)
}

// MNCsForISO3 returns all MNCs operating within the given sovereign ISO3 code.
func (b *LoadedBundle) MNCsForISO3(iso3 string) []MNCDef {
	var out []MNCDef
	for _, m := range b.MNCList() {
		for _, f := range m.FootprintISO3s {
			if strings.EqualFold(f, iso3) {
				out = append(out, m)
				break
			}
		}
	}
	return out
}

// MNCsForCity returns all MNCs operating within the given active city DefID.
func (b *LoadedBundle) MNCsForCity(cityDefID string) []MNCDef {
	var out []MNCDef
	for _, m := range b.MNCList() {
		if slices.Contains(m.FootprintCities, cityDefID) {
			out = append(out, m)
		}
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
		Countries: make(map[string]CountryDef),
		Cities:    make(map[string]CityDef),
		Sectors:   make(map[string]SectorDef),
		Faculties: make(map[string]modern.FacultyDef),
		Careers:   make(map[string]modern.CareerDef),
		Storylets: make(map[string]modern.StoryletDef),
		MNCs:      make(map[string]MNCDef),
		Scenarios: make(map[string]modern.ScenarioDef),
		Catalog:   func() *i18n.Catalog { c := i18n.NewCatalog(); c.Morph = rumorph.New(); return c }(),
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
		if err := mergeOptionalYAML(fsys, path.Join(dir, "geography.yaml"), func(gf *geographyFile) {
			for _, c := range gf.Countries {
				bundle.Countries[c.ID] = c
			}
			for _, ci := range gf.Cities {
				bundle.Cities[ci.ID] = ci
			}
			bundle.Bilateral = append(bundle.Bilateral, gf.Bilateral...)
		}); err != nil {
			return nil, fmt.Errorf("pack %s geography: %w", id, err)
		}
		if err := mergeOptionalYAML(fsys, path.Join(dir, "sectors.yaml"), func(sf *sectorsFile) {
			for _, sec := range sf.Sectors {
				bundle.Sectors[sec.ID] = sec
			}
		}); err != nil {
			return nil, fmt.Errorf("pack %s sectors: %w", id, err)
		}
		if err := mergeOptionalYAML(fsys, path.Join(dir, "faculties.yaml"), func(ff *facultiesFile) {
			for _, f := range ff.Faculties {
				bundle.Faculties[f.ID] = f
			}
		}); err != nil {
			return nil, fmt.Errorf("pack %s faculties: %w", id, err)
		}
		if err := mergeOptionalYAML(fsys, path.Join(dir, "careers.yaml"), func(cf *careersFile) {
			for _, c := range cf.Careers {
				bundle.Careers[c.ID] = c
			}
		}); err != nil {
			return nil, fmt.Errorf("pack %s careers: %w", id, err)
		}
		var dupStorylet string
		if err := mergeOptionalYAML(fsys, path.Join(dir, "storylets.yaml"), func(stf *storyletsFile) {
			for _, st := range stf.Storylets {
				if _, exists := bundle.Storylets[st.ID]; exists && dupStorylet == "" {
					dupStorylet = st.ID
				}
				bundle.Storylets[st.ID] = st
			}
		}); err != nil {
			return nil, fmt.Errorf("pack %s storylets: %w", id, err)
		}
		if dupStorylet != "" {
			return nil, fmt.Errorf("pack %s storylets: duplicate storylet id %q", id, dupStorylet)
		}
		var dupMNC string
		if err := mergeOptionalYAML(fsys, path.Join(dir, "mncs.yaml"), func(mf *mncsFile) {
			for _, mnc := range mf.MNCs {
				if _, exists := bundle.MNCs[mnc.ID]; exists {
					dupMNC = mnc.ID
				}
				bundle.MNCs[mnc.ID] = mnc
			}
		}); err != nil {
			return nil, fmt.Errorf("pack %s mncs: %w", id, err)
		}
		if dupMNC != "" {
			return nil, fmt.Errorf("pack %s mncs: duplicate mnc id %q", id, dupMNC)
		}
		var dupScenario string
		if err := mergeOptionalYAML(fsys, path.Join(dir, "scenarios.yaml"), func(sf *scenariosFile) {
			for _, sc := range sf.Scenarios {
				if _, exists := bundle.Scenarios[sc.ID]; exists && dupScenario == "" {
					dupScenario = sc.ID
				}
				bundle.Scenarios[sc.ID] = sc
			}
		}); err != nil {
			return nil, fmt.Errorf("pack %s scenarios: %w", id, err)
		}
		if dupScenario != "" {
			return nil, fmt.Errorf("pack %s scenarios: duplicate scenario id %q", id, dupScenario)
		}
		if err := mergeOptionalYAML(fsys, path.Join(dir, "world_earth.yaml"), func(we *WorldEarthPackData) {
			mergeWorldEarthPackData(&bundle.WorldEarth, we)
		}); err != nil {
			return nil, fmt.Errorf("pack %s world_earth: %w", id, err)
		}
		if err := mergeOptionalYAML(fsys, path.Join(dir, "religions.yaml"), func(rd *modern.ReligionTableData) {
			mergeReligionTableData(&bundle.Religions, rd)
		}); err != nil {
			return nil, fmt.Errorf("pack %s religions: %w", id, err)
		}
		if err := mergeOptionalYAML(fsys, path.Join(dir, "tuition_tiers.yaml"), func(td *modern.TuitionTableData) {
			mergeTuitionTableData(&bundle.TuitionTiers, td)
		}); err != nil {
			return nil, fmt.Errorf("pack %s tuition_tiers: %w", id, err)
		}
		if err := mergeOptionalYAML(fsys, path.Join(dir, "heritage.yaml"), func(hd *HeritagePackData) {
			mergeHeritagePackData(&bundle.Heritage, hd)
		}); err != nil {
			return nil, fmt.Errorf("pack %s heritage: %w", id, err)
		}
		if err := mergeOptionalYAML(fsys, path.Join(dir, "names.yaml"), func(nd *NamesPackData) {
			mergeNamesPackData(&bundle.Names, nd)
		}); err != nil {
			return nil, fmt.Errorf("pack %s names: %w", id, err)
		}
		for _, lang := range []string{"en", "ru"} {
			for _, fname := range []string{lang + ".yaml", "chronicle_" + lang + ".yaml"} {
				if err := mergeOptionalYAML(fsys, path.Join(dir, "locale", fname), func(lf *localeFile) {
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
				}); err != nil {
					return nil, fmt.Errorf("pack %s locale %s (%s): %w", id, lang, fname, err)
				}
			}
		}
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

var (
	embeddedCoreOnce    sync.Once
	embeddedCoreCache   *LoadedBundle
	embeddedCoreErr     error
	embeddedModernOnce  sync.Once
	embeddedModernCache *LoadedBundle
	embeddedModernErr   error
)

// Clone returns an isolated copy of b so callers may mutate top-level bundle maps
// without racing against or corrupting cached embedded packs.
func (b *LoadedBundle) Clone() *LoadedBundle {
	if b == nil {
		return nil
	}
	return &LoadedBundle{
		Order:             slices.Clone(b.Order),
		Manifests:         maps.Clone(b.Manifests),
		Calendar:          b.Calendar,
		Stats:             maps.Clone(b.Stats),
		Resources:         maps.Clone(b.Resources),
		Items:             maps.Clone(b.Items),
		Countries:         maps.Clone(b.Countries),
		Cities:            maps.Clone(b.Cities),
		Bilateral:         slices.Clone(b.Bilateral),
		Sectors:           maps.Clone(b.Sectors),
		Faculties:         maps.Clone(b.Faculties),
		Careers:           maps.Clone(b.Careers),
		Storylets:         maps.Clone(b.Storylets),
		MNCs:              maps.Clone(b.MNCs),
		Scenarios:         maps.Clone(b.Scenarios),
		WorldEarth:        b.WorldEarth.Clone(),
		Religions:         cloneReligionTableData(b.Religions),
		TuitionTiers:      cloneTuitionTableData(b.TuitionTiers),
		Heritage:          b.Heritage.Clone(),
		Names:             b.Names.Clone(),
		Catalog:           b.Catalog.Clone(),
		simHash:           b.simHash,
		localeHash:        b.localeHash,
		cachedResources:   slices.Clone(b.cachedResources),
		cachedCountries:   slices.Clone(b.cachedCountries),
		cachedCities:      slices.Clone(b.cachedCities),
		cachedSectors:     slices.Clone(b.cachedSectors),
		cachedFaculties:   slices.Clone(b.cachedFaculties),
		cachedCareers:     slices.Clone(b.cachedCareers),
		cachedStorylets:   slices.Clone(b.cachedStorylets),
		cachedMNCs:        slices.Clone(b.cachedMNCs),
		cachedScenarios:   slices.Clone(b.cachedScenarios),
		legacyMNCAliases:  maps.Clone(b.legacyMNCAliases),
		legacyMNCNameKeys: maps.Clone(b.legacyMNCNameKeys),
	}
}

// LoadEmbeddedCore loads and validates the embedded core pack (cached via sync.Once).
func LoadEmbeddedCore() (*LoadedBundle, error) {
	embeddedCoreOnce.Do(func() {
		b, err := LoadFromFS(EmbeddedFS, []string{"core"})
		if err != nil {
			embeddedCoreErr = err
			return
		}
		if err := Check(b); err != nil {
			embeddedCoreErr = err
			return
		}
		embeddedCoreCache = b
	})
	if embeddedCoreErr != nil {
		return nil, embeddedCoreErr
	}
	return embeddedCoreCache.Clone(), nil
}

// LoadEmbeddedModern loads and validates the layered core + modern-2026 packs (cached via sync.Once).
func LoadEmbeddedModern() (*LoadedBundle, error) {
	embeddedModernOnce.Do(func() {
		b, err := LoadFromFS(EmbeddedFS, []string{"core", "modern-2026"})
		if err != nil {
			embeddedModernErr = err
			return
		}
		if err := Check(b); err != nil {
			embeddedModernErr = err
			return
		}
		embeddedModernCache = b
	})
	if embeddedModernErr != nil {
		return nil, embeddedModernErr
	}
	return embeddedModernCache.Clone(), nil
}

// LoadFromDir loads named pack directories from an OS filesystem override path (--pack-dir).
func LoadFromDir(rootDir string, packDirs []string) (*LoadedBundle, error) {
	return LoadFromFS(os.DirFS(rootDir), packDirs)
}

func decodeStrictYAML(fsys fs.FS, filePath string, dst any) error {
	f, err := fsys.Open(filePath)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(io.LimitReader(f, MaxPackYAMLBytes+1))
	if err != nil {
		return err
	}
	if len(raw) > MaxPackYAMLBytes {
		return fmt.Errorf("pack yaml %s exceeds max size %d bytes", filePath, MaxPackYAMLBytes)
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
		Order       []string                `json:"order"`
		Calendar    kernel.CalendarDef      `json:"calendar"`
		Stats       []kernel.StatDef        `json:"stats"`
		Resources   []kernel.ResourceDef    `json:"resources"`
		Items       []kernel.ItemDef        `json:"items"`
		Countries   []CountryDef            `json:"countries"`
		Cities      []CityDef               `json:"cities"`
		Bilateral   []BilateralDef          `json:"bilateral"`
		Sectors     []SectorDef             `json:"sectors"`
		Faculties   []modern.FacultyDef     `json:"faculties"`
		Careers     []modern.CareerDef      `json:"careers"`
		Storylets   []modern.StoryletDef    `json:"storylets"`
		MNCs        []MNCDef                `json:"mncs"`
		Scenarios   []modern.ScenarioDef    `json:"scenarios,omitempty"`
		WorldTables *worldTablesHashPayload `json:"world_tables,omitempty"`
	}{
		Order:       b.Order,
		Calendar:    b.Calendar,
		Stats:       stats,
		Resources:   b.ResourceList(),
		Items:       items,
		Countries:   b.CountryList(),
		Cities:      b.CityList(),
		Bilateral:   b.Bilateral,
		Sectors:     b.SectorList(),
		Faculties:   b.FacultyList(),
		Careers:     b.CareerList(),
		Storylets:   b.StoryletList(),
		MNCs:        b.MNCList(),
		Scenarios:   b.ScenarioList(),
		WorldTables: buildWorldTablesHashPayload(b),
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
