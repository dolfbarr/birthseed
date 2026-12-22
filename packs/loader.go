package packs

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
)

const MaxPackYAMLBytes = 16 << 20

var ErrPackCycle = errors.New("packs: cyclic pack dependency detected")

// PackManifest describes one layered scenario, mod, or locale pack (pack.yaml).
type PackManifest struct {
	ID                string                   `yaml:"id" json:"id"`
	ManifestVersion   int                      `yaml:"manifest_version,omitempty" json:"manifest_version,omitempty"`
	Version           PackVersion              `yaml:"version" json:"version"`
	Kind              PackKind                 `yaml:"kind,omitempty" json:"kind,omitempty"`
	Name              string                   `yaml:"name,omitempty" json:"name,omitempty"`
	Author            string                   `yaml:"author,omitempty" json:"author,omitempty"`
	License           string                   `yaml:"license,omitempty" json:"license,omitempty"`
	EngineCompat      string                   `yaml:"engine_compat,omitempty" json:"engine_compat,omitempty"`
	DependsOn         []PackDependency         `yaml:"depends_on,omitempty" json:"depends_on,omitempty"`
	Calendar          *kernel.CalendarDef      `yaml:"calendar,omitempty" json:"calendar,omitempty"`
	ReserveCurrency   kernel.ResourceID        `yaml:"reserve_currency,omitempty" json:"reserve_currency,omitempty"`
	ReserveAnchorISO3 string                   `yaml:"reserve_anchor_iso3,omitempty" json:"reserve_anchor_iso3,omitempty"`
	Languages         []string                 `yaml:"languages,omitempty" json:"languages,omitempty"`
	WorldData         *WorldDataManifestConfig `yaml:"worlddata,omitempty" json:"worlddata,omitempty"`
	Ruleset           string                   `yaml:"ruleset,omitempty" json:"ruleset,omitempty"`
	MergePolicy       *PackMergePolicy         `yaml:"merge_policy,omitempty" json:"merge_policy,omitempty"`
	Tombstones        *PackTombstones          `yaml:"tombstones,omitempty" json:"tombstones,omitempty"`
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
	ID                   string             `yaml:"id" json:"id"`
	NameKey              string             `yaml:"name_key" json:"name_key"`
	BasePriceUSD         kernel.Amount      `yaml:"base_price_usd" json:"base_price_usd"`
	DividendYield        float64            `yaml:"dividend_yield" json:"dividend_yield"`
	RateSensitivity      float64            `yaml:"rate_sensitivity" json:"rate_sensitivity"`
	InflationPassthrough float64            `yaml:"inflation_passthrough" json:"inflation_passthrough"`
	Beta                 float64            `yaml:"beta" json:"beta"`
	Volatility           float64            `yaml:"volatility" json:"volatility"`
	MarketDepthUSD       kernel.Amount      `yaml:"market_depth_usd" json:"market_depth_usd"`
	IOInputs             map[string]float64 `yaml:"io_inputs,omitempty" json:"io_inputs,omitempty"`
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

type ritualsFile struct {
	Rituals []modern.RitualDef `yaml:"rituals"`
}

type collectionsFile struct {
	Collections []modern.CollectionDef `yaml:"collections"`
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
// Implements kernel.WorldCatalog and kernel.RulesetProvider.
type LoadedBundle struct {
	Order                 []string
	Manifests             map[string]PackManifest
	Calendar              kernel.CalendarDef
	ReserveCurrency       kernel.ResourceID
	ReserveAnchorISO3     string
	DisableDefaultEarth   bool
	WorldDataSQLitePath   string
	WorldDataSQLiteSHA256 string
	RulesetDef            *modern.WorldRuleset
	Stats                 map[kernel.StatID]kernel.StatDef
	Resources             map[kernel.ResourceID]kernel.ResourceDef
	Items                 map[string]kernel.ItemDef
	Countries             map[string]CountryDef
	Cities                map[string]CityDef
	Bilateral             []BilateralDef
	Sectors               map[string]SectorDef
	Faculties             map[string]modern.FacultyDef
	Careers               map[string]modern.CareerDef
	Storylets             map[string]modern.StoryletDef
	MNCs                  map[string]MNCDef
	Scenarios             map[string]modern.ScenarioDef
	Rituals               map[string]modern.RitualDef
	Collections           map[string]modern.CollectionDef
	WorldEarth            *WorldEarthPackData
	Religions             *modern.ReligionTableData
	TuitionTiers          *modern.TuitionTableData
	Heritage              *HeritagePackData
	Names                 *NamesPackData
	Catalog               *i18n.Catalog
	simHash               string
	localeHash            string

	cachedResources   []kernel.ResourceDef
	cachedCountries   []CountryDef
	cachedCities      []CityDef
	cachedSectors     []SectorDef
	cachedFaculties   []modern.FacultyDef
	cachedCareers     []modern.CareerDef
	cachedStorylets   []modern.StoryletDef
	cachedMNCs        []MNCDef
	cachedScenarios   []modern.ScenarioDef
	cachedRituals     []modern.RitualDef
	cachedCollections []modern.CollectionDef
	legacyMNCAliases  map[string]string
	legacyMNCNameKeys map[string]string
}

// EffectiveReserveCurrency returns the bundle's reserve currency, defaulting to "usd".
func (b *LoadedBundle) EffectiveReserveCurrency() kernel.ResourceID {
	if b != nil {
		if b.ReserveCurrency != "" {
			return b.ReserveCurrency
		}
		if b.RulesetDef != nil && b.RulesetDef.ReserveCurrency != "" {
			return b.RulesetDef.ReserveCurrency
		}
	}
	return "usd"
}

// EffectiveReserveAnchorISO3 returns the bundle's reserve anchor ISO3, defaulting to "USA".
func (b *LoadedBundle) EffectiveReserveAnchorISO3() string {
	if b != nil {
		if b.ReserveAnchorISO3 != "" {
			return b.ReserveAnchorISO3
		}
		if b.RulesetDef != nil && b.RulesetDef.ReserveAnchorISO3 != "" {
			return b.RulesetDef.ReserveAnchorISO3
		}
	}
	return "USA"
}

// Ruleset implements kernel.RulesetProvider.
func (b *LoadedBundle) Ruleset() any {
	if b == nil || b.RulesetDef == nil {
		return nil
	}
	return b.RulesetDef
}

// HasPack reports whether the named pack ID is included in the loaded bundle.
func (b *LoadedBundle) HasPack(id string) bool {
	if b == nil {
		return false
	}
	_, ok := b.Manifests[id]
	return ok
}

// Languages returns the sorted list of language codes present in the bundle's i18n catalog.
func (b *LoadedBundle) Languages() []string {
	if b == nil || b.Catalog == nil {
		return nil
	}
	langs := make([]string, 0, len(b.Catalog.Bundles))
	for l := range b.Catalog.Bundles {
		if len(b.Catalog.Bundles[l]) > 0 {
			langs = append(langs, l)
		}
	}
	slices.Sort(langs)
	return langs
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
	b.cachedRituals = sortedMapValues(b.Rituals)
	b.cachedCollections = sortedMapValues(b.Collections)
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

// RitualList returns all signature personal rituals sorted canonically by ID (v2.23.0).
func (b *LoadedBundle) RitualList() []modern.RitualDef {
	return cachedOrSortedMapValues(b.Rituals, b.cachedRituals)
}

// CollectionList returns all themed collections sorted canonically by ID (v2.23.0).
func (b *LoadedBundle) CollectionList() []modern.CollectionDef {
	return cachedOrSortedMapValues(b.Collections, b.cachedCollections)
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
	limits := DefaultPackLoadLimits()
	sources := make(map[string]PackSource, len(packDirs))

	for _, dir := range packDirs {
		var m PackManifest
		if err := decodeStrictYAMLWithLimit(fsys, joinPackPath(dir, "pack.yaml"), &m, limits.MaxSingleFileBytes, nil); err != nil {
			return nil, fmt.Errorf("load pack manifest %s: %w", dir, err)
		}
		if m.ID == "" {
			return nil, fmt.Errorf("pack manifest %s missing id", dir)
		}
		if _, dup := sources[m.ID]; dup {
			return nil, fmt.Errorf("duplicate pack id %q", m.ID)
		}
		sources[m.ID] = PackSource{
			ID:       m.ID,
			FS:       fsys,
			SubDir:   dir,
			Origin:   "fs",
			Manifest: m,
		}
	}

	return loadFromSources(sources, "", limits)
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
	var rsCopy *modern.WorldRuleset
	if b.RulesetDef != nil {
		c := *b.RulesetDef
		c.ValidRegions = slices.Clone(b.RulesetDef.ValidRegions)
		c.BenchmarkMarkets = slices.Clone(b.RulesetDef.BenchmarkMarkets)
		c.TechWaves = slices.Clone(b.RulesetDef.TechWaves)
		c.DisplayCurrencies = slices.Clone(b.RulesetDef.DisplayCurrencies)
		c.OffshoreJurisdictions = slices.Clone(b.RulesetDef.OffshoreJurisdictions)
		c.EnergyExporters = maps.Clone(b.RulesetDef.EnergyExporters)
		c.TradeWarPoles = slices.Clone(b.RulesetDef.TradeWarPoles)
		c.SanctionedHardBan = maps.Clone(b.RulesetDef.SanctionedHardBan)
		c.CitizenshipTaxStates = maps.Clone(b.RulesetDef.CitizenshipTaxStates)
		rsCopy = &c
	}
	return &LoadedBundle{
		Order:                 slices.Clone(b.Order),
		Manifests:             maps.Clone(b.Manifests),
		Calendar:              b.Calendar,
		ReserveCurrency:       b.ReserveCurrency,
		ReserveAnchorISO3:     b.ReserveAnchorISO3,
		DisableDefaultEarth:   b.DisableDefaultEarth,
		WorldDataSQLitePath:   b.WorldDataSQLitePath,
		WorldDataSQLiteSHA256: b.WorldDataSQLiteSHA256,
		RulesetDef:            rsCopy,
		Stats:                 maps.Clone(b.Stats),
		Resources:             maps.Clone(b.Resources),
		Items:                 maps.Clone(b.Items),
		Countries:             maps.Clone(b.Countries),
		Cities:                maps.Clone(b.Cities),
		Bilateral:             slices.Clone(b.Bilateral),
		Sectors:               maps.Clone(b.Sectors),
		Faculties:             maps.Clone(b.Faculties),
		Careers:               maps.Clone(b.Careers),
		Storylets:             maps.Clone(b.Storylets),
		MNCs:                  maps.Clone(b.MNCs),
		Scenarios:             maps.Clone(b.Scenarios),
		Rituals:               maps.Clone(b.Rituals),
		Collections:           maps.Clone(b.Collections),
		WorldEarth:            b.WorldEarth.Clone(),
		Religions:             cloneReligionTableData(b.Religions),
		TuitionTiers:          cloneTuitionTableData(b.TuitionTiers),
		Heritage:              b.Heritage.Clone(),
		Names:                 b.Names.Clone(),
		Catalog:               b.Catalog.Clone(),
		simHash:               b.simHash,
		localeHash:            b.localeHash,
		cachedResources:       slices.Clone(b.cachedResources),
		cachedCountries:       slices.Clone(b.cachedCountries),
		cachedCities:          slices.Clone(b.cachedCities),
		cachedSectors:         slices.Clone(b.cachedSectors),
		cachedFaculties:       slices.Clone(b.cachedFaculties),
		cachedCareers:         slices.Clone(b.cachedCareers),
		cachedStorylets:       slices.Clone(b.cachedStorylets),
		cachedMNCs:            slices.Clone(b.cachedMNCs),
		cachedScenarios:       slices.Clone(b.cachedScenarios),
		cachedRituals:         slices.Clone(b.cachedRituals),
		cachedCollections:     slices.Clone(b.cachedCollections),
		legacyMNCAliases:      maps.Clone(b.legacyMNCAliases),
		legacyMNCNameKeys:     maps.Clone(b.legacyMNCNameKeys),
	}
}

// ShallowClone returns a fast isolated copy of b's top-level maps while sharing the large
// immutable read-only tables (WorldEarth, Religions, TuitionTiers, Heritage, Names, Catalog,
// and pre-sorted caches). Callers that mutate deep nested tables must call Clone().
func (b *LoadedBundle) ShallowClone() *LoadedBundle {
	if b == nil {
		return nil
	}
	return &LoadedBundle{
		Order:                 slices.Clone(b.Order),
		Manifests:             maps.Clone(b.Manifests),
		Calendar:              b.Calendar,
		ReserveCurrency:       b.ReserveCurrency,
		ReserveAnchorISO3:     b.ReserveAnchorISO3,
		DisableDefaultEarth:   b.DisableDefaultEarth,
		WorldDataSQLitePath:   b.WorldDataSQLitePath,
		WorldDataSQLiteSHA256: b.WorldDataSQLiteSHA256,
		RulesetDef:            b.RulesetDef,
		Stats:                 maps.Clone(b.Stats),
		Resources:             maps.Clone(b.Resources),
		Items:                 maps.Clone(b.Items),
		Countries:             maps.Clone(b.Countries),
		Cities:                maps.Clone(b.Cities),
		Bilateral:             slices.Clone(b.Bilateral),
		Sectors:               maps.Clone(b.Sectors),
		Faculties:             maps.Clone(b.Faculties),
		Careers:               maps.Clone(b.Careers),
		Storylets:             maps.Clone(b.Storylets),
		MNCs:                  maps.Clone(b.MNCs),
		Scenarios:             maps.Clone(b.Scenarios),
		Rituals:               maps.Clone(b.Rituals),
		Collections:           maps.Clone(b.Collections),
		WorldEarth:            b.WorldEarth,
		Religions:             b.Religions,
		TuitionTiers:          b.TuitionTiers,
		Heritage:              b.Heritage,
		Names:                 b.Names,
		Catalog:               b.Catalog,
		simHash:               b.simHash,
		localeHash:            b.localeHash,
		cachedResources:       b.cachedResources,
		cachedCountries:       b.cachedCountries,
		cachedCities:          b.cachedCities,
		cachedSectors:         b.cachedSectors,
		cachedFaculties:       b.cachedFaculties,
		cachedCareers:         b.cachedCareers,
		cachedStorylets:       b.cachedStorylets,
		cachedMNCs:            b.cachedMNCs,
		cachedScenarios:       b.cachedScenarios,
		cachedRituals:         b.cachedRituals,
		cachedCollections:     b.cachedCollections,
		legacyMNCAliases:      b.legacyMNCAliases,
		legacyMNCNameKeys:     b.legacyMNCNameKeys,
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
	return embeddedCoreCache.ShallowClone(), nil
}

// LoadEmbeddedModern loads and validates the layered core + modern-2026 packs (cached via sync.Once).
// Top-level bundle maps are shallow-cloned per call; deep immutable tables are shared read-only.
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
	return embeddedModernCache.ShallowClone(), nil
}

// LoadFromDir loads named pack directories from an OS filesystem override path (--pack-dir).
func LoadFromDir(rootDir string, packDirs []string) (*LoadedBundle, error) {
	return LoadFromFS(os.DirFS(rootDir), packDirs)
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
		depIDs := make([]string, 0, len(manifests[id].DependsOn))
		for _, dep := range manifests[id].DependsOn {
			depIDs = append(depIDs, dep.ID)
		}
		slices.Sort(depIDs)
		for _, dep := range depIDs {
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

	simOrder := make([]string, 0, len(b.Order))
	for _, id := range b.Order {
		if m, ok := b.Manifests[id]; ok && m.EffectiveKind() == PackKindLocale {
			continue
		}
		simOrder = append(simOrder, id)
	}

	payload := struct {
		Order                 []string                `json:"order"`
		Calendar              kernel.CalendarDef      `json:"calendar"`
		ReserveCurrency       kernel.ResourceID       `json:"reserve_currency,omitempty"`
		ReserveAnchorISO3     string                  `json:"reserve_anchor_iso3,omitempty"`
		DisableDefaultEarth   bool                    `json:"disable_default_earth,omitempty"`
		WorldDataSQLiteSHA256 string                  `json:"worlddata_sqlite_sha256,omitempty"`
		Ruleset               *modern.WorldRuleset    `json:"ruleset,omitempty"`
		Stats                 []kernel.StatDef        `json:"stats"`
		Resources             []kernel.ResourceDef    `json:"resources"`
		Items                 []kernel.ItemDef        `json:"items"`
		Countries             []CountryDef            `json:"countries"`
		Cities                []CityDef               `json:"cities"`
		Bilateral             []BilateralDef          `json:"bilateral"`
		Sectors               []SectorDef             `json:"sectors"`
		Faculties             []modern.FacultyDef     `json:"faculties"`
		Careers               []modern.CareerDef      `json:"careers"`
		Storylets             []modern.StoryletDef    `json:"storylets"`
		MNCs                  []MNCDef                `json:"mncs"`
		Scenarios             []modern.ScenarioDef    `json:"scenarios,omitempty"`
		Rituals               []modern.RitualDef      `json:"rituals,omitempty"`
		Collections           []modern.CollectionDef  `json:"collections,omitempty"`
		WorldTables           *worldTablesHashPayload `json:"world_tables,omitempty"`
	}{
		Order:                 simOrder,
		Calendar:              b.Calendar,
		ReserveCurrency:       b.ReserveCurrency,
		ReserveAnchorISO3:     b.ReserveAnchorISO3,
		DisableDefaultEarth:   b.DisableDefaultEarth,
		WorldDataSQLiteSHA256: b.WorldDataSQLiteSHA256,
		Ruleset:               b.RulesetDef,
		Stats:                 stats,
		Resources:             b.ResourceList(),
		Items:                 items,
		Countries:             b.CountryList(),
		Cities:                b.CityList(),
		Bilateral:             sortedBilateralForHash(b.Bilateral),
		Sectors:               b.SectorList(),
		Faculties:             b.FacultyList(),
		Careers:               b.CareerList(),
		Storylets:             b.StoryletList(),
		MNCs:                  b.MNCList(),
		Scenarios:             b.ScenarioList(),
		Rituals:               b.RitualList(),
		Collections:           b.CollectionList(),
		WorldTables:           buildWorldTablesHashPayload(b),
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
