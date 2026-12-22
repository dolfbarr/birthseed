package statsdb

import (
	"slices"
	"strings"
	"sync/atomic"
)

// BiName holds a canonical bilingual EN/RU proper name or demonym pair with optional
// 4-era cohort weights, Zipf surname weight, and Sinosphere phonetic/script tags.
type BiName struct {
	EN  string   `yaml:"en" json:"en"`
	RU  string   `yaml:"ru" json:"ru"`
	W   []uint64 `yaml:"w,omitempty" json:"w,omitempty"`
	Wt  uint64   `yaml:"wt,omitempty" json:"wt,omitempty"`
	Py  []string `yaml:"py,omitempty" json:"py,omitempty"`
	Hz  string   `yaml:"hz,omitempty" json:"hz,omitempty"`
	Syl []string `yaml:"syl,omitempty" json:"syl,omitempty"`
}

// CulturePool holds alternating male/female first names, Zipf-weighted surnames, and structural metadata.
type CulturePool struct {
	Order       string   `yaml:"order,omitempty" json:"order,omitempty"`
	Morph       string   `yaml:"morph,omitempty" json:"morph,omitempty"`
	DualSurname string   `yaml:"dual_surname,omitempty" json:"dual_surname,omitempty"`
	Patronymic  string   `yaml:"patronymic,omitempty" json:"patronymic,omitempty"`
	Honorific   string   `yaml:"honorific,omitempty" json:"honorific,omitempty"`
	WifeRetains bool     `yaml:"wife_retains,omitempty" json:"wife_retains,omitempty"`
	First       []BiName `yaml:"first" json:"first"`
	Last        []BiName `yaml:"last" json:"last"`
}

// SubcommunityRoute maps composite (iso3, heritage, religion, city) to a specialized naming pool.
type SubcommunityRoute struct {
	ID          string `yaml:"id" json:"id"`
	ISO3        string `yaml:"iso3,omitempty" json:"iso3,omitempty"`
	HeritageID  string `yaml:"heritage_id,omitempty" json:"heritage_id,omitempty"`
	ReligionID  string `yaml:"religion_id,omitempty" json:"religion_id,omitempty"`
	CityPattern string `yaml:"city_pattern,omitempty" json:"city_pattern,omitempty"`
	Pool        string `yaml:"pool" json:"pool"`
	Morph       string `yaml:"morph,omitempty" json:"morph,omitempty"`
	Order       string `yaml:"order,omitempty" json:"order,omitempty"`
	DualSurname string `yaml:"dual_surname,omitempty" json:"dual_surname,omitempty"`
	Patronymic  string `yaml:"patronymic,omitempty" json:"patronymic,omitempty"`
	Honorific   string `yaml:"honorific,omitempty" json:"honorific,omitempty"`
	WifeRetains *bool  `yaml:"wife_retains,omitempty" json:"wife_retains,omitempty"`
	Priority    int    `yaml:"priority,omitempty" json:"priority,omitempty"`
}

// MorphologyRule stores metadata for one of the 11 feminine surname inflection systems.
type MorphologyRule struct {
	System           string   `yaml:"system" json:"system"`
	InvariantSuffix  []string `yaml:"invariant_suffix,omitempty" json:"invariant_suffix,omitempty"`
	EraCutoverYear   int      `yaml:"era_cutover_year,omitempty" json:"era_cutover_year,omitempty"`
	MaritalStatusReq bool     `yaml:"marital_status_req,omitempty" json:"marital_status_req,omitempty"`
}

// IrregularPatronymic stores a YAML-driven irregular patronymic override.
type IrregularPatronymic struct {
	System   string `yaml:"system" json:"system"`
	Father   string `yaml:"father" json:"father"`
	MaleEN   string `yaml:"male_en,omitempty" json:"male_en,omitempty"`
	FemaleEN string `yaml:"female_en,omitempty" json:"female_en,omitempty"`
	MaleRU   string `yaml:"male_ru,omitempty" json:"male_ru,omitempty"`
	FemaleRU string `yaml:"female_ru,omitempty" json:"female_ru,omitempty"`
}

// SinosphereTaboo holds Chinese/Korean surname-given taboo & homophone collision data.
type SinosphereTaboo struct {
	System           string              `yaml:"system" json:"system"`
	BannedSurnamePy  map[string][]string `yaml:"banned_surname_py,omitempty" json:"banned_surname_py,omitempty"`
	BannedGlobalPy   []string            `yaml:"banned_global_py,omitempty" json:"banned_global_py,omitempty"`
	UrbanMatrilineal float64             `yaml:"urban_matrilineal,omitempty" json:"urban_matrilineal,omitempty"`
}

// NamesTableData holds all YAML-loaded naming pools and 186-country nationality/onomastics maps
// hydrated from packs/modern-2026/names_*.yaml.
type NamesTableData struct {
	CulturePools          map[string]CulturePool `yaml:"culture_pools" json:"culture_pools"`
	ISOCultureMap         map[string]string      `yaml:"iso_culture_map" json:"iso_culture_map"`
	Nationalities         map[string]BiName      `yaml:"nationalities" json:"nationalities"`
	FemRussianDemonymMap  map[string]string      `yaml:"fem_russian_demonym_overrides" json:"fem_russian_demonym_overrides"`
	NeutralOriginRUByISO3 map[string]string      `yaml:"neutral_origin_ru" json:"neutral_origin_ru"`
	SubcommunityRoutes    []SubcommunityRoute    `yaml:"subcommunity_routes,omitempty" json:"subcommunity_routes,omitempty"`
	MorphologyRules       []MorphologyRule       `yaml:"morphology_rules,omitempty" json:"morphology_rules,omitempty"`
	IrregularPatronymics  []IrregularPatronymic  `yaml:"irregular_patronymics,omitempty" json:"irregular_patronymics,omitempty"`
	SinosphereTaboos      []SinosphereTaboo      `yaml:"sinosphere_taboos,omitempty" json:"sinosphere_taboos,omitempty"`
}

// HeritageTableData holds all YAML-loaded ethnicity specs, 186-country census tables, and city overrides
// hydrated from packs/modern-2026/heritage.yaml.
type HeritageTableData struct {
	Ethnicities    []EthnicitySpec              `yaml:"ethnicities" json:"ethnicities"`
	CountryWeights map[string][]EthnicityWeight `yaml:"country_weights" json:"country_weights"`
	CityOverrides  map[string][]EthnicityWeight `yaml:"city_overrides" json:"city_overrides"`
}

type namesTableSnapshot struct {
	pools        map[string]culturePool
	isoCulture   map[string]string
	nationality  map[string]biName
	femOverrides map[string]string
	neutralRU    map[string]string
	routes       []SubcommunityRoute
	morphRules   map[string]MorphologyRule
	irregPat     map[string]IrregularPatronymic // key: system|lower(father)
	taboos       map[string]SinosphereTaboo
}

type heritageTableSnapshot struct {
	registry   map[string]EthnicitySpec
	countries  map[string][]EthnicityWeight
	cities     map[string][]EthnicityWeight
	isoList    []string
	cityIDList []string
}

var (
	namesRegistry    atomic.Pointer[namesTableSnapshot]
	heritageRegistry atomic.Pointer[heritageTableSnapshot]
)

func buildCulturePoolRuntime(p CulturePool) culturePool {
	cp := culturePool{
		order:       p.Order,
		morph:       p.Morph,
		dualSurname: p.DualSurname,
		patronymic:  p.Patronymic,
		honorific:   p.Honorific,
		wifeRetains: p.WifeRetains,
		first:       make([]biName, len(p.First)),
		last:        make([]biName, len(p.Last)),
	}
	if cp.order == "" {
		cp.order = NameOrderGivenFirst
	}
	if cp.morph == "" {
		cp.morph = MorphInvariant
	}
	for i, n := range p.First {
		var w [4]uint64
		if len(n.W) == 4 {
			for e := 0; e < 4; e++ {
				if n.W[e] == 0 {
					w[e] = 1
				} else {
					w[e] = n.W[e]
				}
			}
		} else {
			w = [4]uint64{100, 100, 100, 100}
		}
		cp.first[i] = biName{
			en:  n.EN,
			ru:  n.RU,
			w:   w,
			py:  slices.Clone(n.Py),
			hz:  n.Hz,
			syl: slices.Clone(n.Syl),
		}
	}
	lastWeights := make([]uint64, len(p.Last))
	for i, n := range p.Last {
		wt := n.Wt
		if wt == 0 {
			wt = 100
		}
		cp.last[i] = biName{
			en:  n.EN,
			ru:  n.RU,
			wt:  wt,
			py:  slices.Clone(n.Py),
			hz:  n.Hz,
			syl: slices.Clone(n.Syl),
		}
		lastWeights[i] = wt
	}
	if len(lastWeights) > 0 {
		if tbl, err := NewAliasTable(lastWeights); err == nil {
			cp.lastAlias = tbl
		}
	}
	half := len(cp.first) / 2
	if half > 0 {
		for era := 0; era < 4; era++ {
			mW := make([]uint64, half)
			fW := make([]uint64, half)
			for i := 0; i < half; i++ {
				mW[i] = max(cp.first[i*2].w[era], 1)
				fW[i] = max(cp.first[i*2+1].w[era], 1)
			}
			if tbl, err := NewAliasTable(mW); err == nil {
				cp.maleAlias[era] = tbl
			}
			if tbl, err := NewAliasTable(fW); err == nil {
				cp.femaleAlias[era] = tbl
			}
		}
	}
	return cp
}

// SetNamesData atomically replaces the active naming pools and nationality tables from pack YAML.
func SetNamesData(data *NamesTableData) {
	if data == nil {
		namesRegistry.Store(nil)
		return
	}
	snap := &namesTableSnapshot{
		pools:        make(map[string]culturePool, len(data.CulturePools)),
		isoCulture:   make(map[string]string, len(data.ISOCultureMap)),
		nationality:  make(map[string]biName, len(data.Nationalities)),
		femOverrides: make(map[string]string, len(data.FemRussianDemonymMap)),
		neutralRU:    make(map[string]string, len(data.NeutralOriginRUByISO3)),
		routes:       make([]SubcommunityRoute, len(data.SubcommunityRoutes)),
		morphRules:   make(map[string]MorphologyRule, len(data.MorphologyRules)),
		irregPat:     make(map[string]IrregularPatronymic, len(data.IrregularPatronymics)),
		taboos:       make(map[string]SinosphereTaboo, len(data.SinosphereTaboos)),
	}
	for k, p := range data.CulturePools {
		snap.pools[k] = buildCulturePoolRuntime(p)
	}
	for k, v := range data.ISOCultureMap {
		snap.isoCulture[strings.ToUpper(strings.TrimSpace(k))] = v
	}
	for k, v := range data.Nationalities {
		snap.nationality[strings.ToUpper(strings.TrimSpace(k))] = biName{en: v.EN, ru: v.RU}
	}
	for k, v := range data.FemRussianDemonymMap {
		snap.femOverrides[k] = v
	}
	for k, v := range data.NeutralOriginRUByISO3 {
		snap.neutralRU[strings.ToUpper(strings.TrimSpace(k))] = v
	}
	for i, r := range data.SubcommunityRoutes {
		r.ISO3 = strings.ToUpper(strings.TrimSpace(r.ISO3))
		r.HeritageID = strings.TrimSpace(r.HeritageID)
		r.ReligionID = strings.TrimSpace(r.ReligionID)
		r.CityPattern = strings.ToLower(strings.TrimSpace(r.CityPattern))
		if r.WifeRetains != nil {
			v := *r.WifeRetains
			r.WifeRetains = &v
		}
		snap.routes[i] = r
	}
	slices.SortFunc(snap.routes, func(a, b SubcommunityRoute) int {
		if a.Priority != b.Priority {
			if a.Priority > b.Priority {
				return -1
			}
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	for _, m := range data.MorphologyRules {
		m.InvariantSuffix = slices.Clone(m.InvariantSuffix)
		snap.morphRules[m.System] = m
	}
	for _, p := range data.IrregularPatronymics {
		key := strings.ToLower(strings.TrimSpace(p.System)) + "|" + strings.ToLower(strings.TrimSpace(p.Father))
		snap.irregPat[key] = p
	}
	for _, t := range data.SinosphereTaboos {
		nt := SinosphereTaboo{
			System:           t.System,
			BannedGlobalPy:   slices.Clone(t.BannedGlobalPy),
			UrbanMatrilineal: t.UrbanMatrilineal,
		}
		if len(t.BannedSurnamePy) > 0 {
			nt.BannedSurnamePy = make(map[string][]string, len(t.BannedSurnamePy))
			for sk, sv := range t.BannedSurnamePy {
				nt.BannedSurnamePy[strings.ToLower(sk)] = slices.Clone(sv)
			}
		}
		snap.taboos[t.System] = nt
	}
	namesRegistry.Store(snap)
}

// HasNamesData reports whether pack naming tables have been hydrated.
func HasNamesData() bool {
	return namesRegistry.Load() != nil
}

// SetHeritageData atomically replaces the active ethnicity registry and country/city census tables from pack YAML.
func SetHeritageData(data *HeritageTableData) {
	if data == nil {
		heritageRegistry.Store(nil)
		return
	}
	snap := &heritageTableSnapshot{
		registry:   make(map[string]EthnicitySpec, len(data.Ethnicities)),
		countries:  make(map[string][]EthnicityWeight, len(data.CountryWeights)),
		cities:     make(map[string][]EthnicityWeight, len(data.CityOverrides)),
		isoList:    make([]string, 0, len(data.CountryWeights)),
		cityIDList: make([]string, 0, len(data.CityOverrides)),
	}
	for _, spec := range data.Ethnicities {
		snap.registry[spec.ID] = spec
	}
	for k, w := range data.CountryWeights {
		iso := strings.ToUpper(strings.TrimSpace(k))
		if iso == "" {
			continue
		}
		snap.countries[iso] = slices.Clone(w)
		snap.isoList = append(snap.isoList, iso)
	}
	slices.Sort(snap.isoList)
	for k, w := range data.CityOverrides {
		id := strings.TrimSpace(k)
		if id == "" {
			continue
		}
		snap.cities[id] = slices.Clone(w)
		snap.cityIDList = append(snap.cityIDList, id)
	}
	slices.Sort(snap.cityIDList)
	heritageRegistry.Store(snap)
}

// HasHeritageData reports whether pack heritage tables have been hydrated.
func HasHeritageData() bool {
	return heritageRegistry.Load() != nil
}

// ExportNamesData exports the active naming pools and nationality maps for canonical YAML generation.
func ExportNamesData() NamesTableData {
	snap := namesRegistry.Load()
	if snap == nil {
		return NamesTableData{
			CulturePools:          map[string]CulturePool{},
			ISOCultureMap:         map[string]string{},
			Nationalities:         map[string]BiName{},
			FemRussianDemonymMap:  map[string]string{},
			NeutralOriginRUByISO3: map[string]string{},
		}
	}
	out := NamesTableData{
		CulturePools:          make(map[string]CulturePool, len(snap.pools)),
		ISOCultureMap:         make(map[string]string, len(snap.isoCulture)),
		Nationalities:         make(map[string]BiName, len(snap.nationality)),
		FemRussianDemonymMap:  make(map[string]string, len(snap.femOverrides)),
		NeutralOriginRUByISO3: make(map[string]string, len(snap.neutralRU)),
		SubcommunityRoutes:    slices.Clone(snap.routes),
	}
	for k, p := range snap.pools {
		cp := CulturePool{
			Order:       p.order,
			Morph:       p.morph,
			DualSurname: p.dualSurname,
			Patronymic:  p.patronymic,
			Honorific:   p.honorific,
			WifeRetains: p.wifeRetains,
			First:       make([]BiName, len(p.first)),
			Last:        make([]BiName, len(p.last)),
		}
		for i, n := range p.first {
			cp.First[i] = BiName{
				EN:  n.en,
				RU:  n.ru,
				W:   []uint64{n.w[0], n.w[1], n.w[2], n.w[3]},
				Py:  slices.Clone(n.py),
				Hz:  n.hz,
				Syl: slices.Clone(n.syl),
			}
		}
		for i, n := range p.last {
			cp.Last[i] = BiName{
				EN:  n.en,
				RU:  n.ru,
				Wt:  n.wt,
				Py:  slices.Clone(n.py),
				Hz:  n.hz,
				Syl: slices.Clone(n.syl),
			}
		}
		out.CulturePools[k] = cp
	}
	for k, v := range snap.isoCulture {
		out.ISOCultureMap[k] = v
	}
	for k, v := range snap.nationality {
		out.Nationalities[k] = BiName{EN: v.en, RU: v.ru}
	}
	for k, v := range snap.femOverrides {
		out.FemRussianDemonymMap[k] = v
	}
	for k, v := range snap.neutralRU {
		out.NeutralOriginRUByISO3[k] = v
	}
	for _, m := range snap.morphRules {
		m.InvariantSuffix = slices.Clone(m.InvariantSuffix)
		out.MorphologyRules = append(out.MorphologyRules, m)
	}
	slices.SortFunc(out.MorphologyRules, func(a, b MorphologyRule) int { return strings.Compare(a.System, b.System) })
	for _, p := range snap.irregPat {
		out.IrregularPatronymics = append(out.IrregularPatronymics, p)
	}
	slices.SortFunc(out.IrregularPatronymics, func(a, b IrregularPatronymic) int {
		if c := strings.Compare(a.System, b.System); c != 0 {
			return c
		}
		return strings.Compare(a.Father, b.Father)
	})
	for _, t := range snap.taboos {
		nt := SinosphereTaboo{
			System:           t.System,
			BannedGlobalPy:   slices.Clone(t.BannedGlobalPy),
			UrbanMatrilineal: t.UrbanMatrilineal,
		}
		if len(t.BannedSurnamePy) > 0 {
			nt.BannedSurnamePy = make(map[string][]string, len(t.BannedSurnamePy))
			for sk, sv := range t.BannedSurnamePy {
				nt.BannedSurnamePy[sk] = slices.Clone(sv)
			}
		}
		out.SinosphereTaboos = append(out.SinosphereTaboos, nt)
	}
	slices.SortFunc(out.SinosphereTaboos, func(a, b SinosphereTaboo) int { return strings.Compare(a.System, b.System) })
	return out
}

// ExportHeritageData exports the active ethnicity specs and country/city weights for canonical YAML generation.
func ExportHeritageData() HeritageTableData {
	snap := heritageRegistry.Load()
	if snap == nil {
		return HeritageTableData{
			CountryWeights: map[string][]EthnicityWeight{},
			CityOverrides:  map[string][]EthnicityWeight{},
		}
	}
	specs := make([]EthnicitySpec, 0, len(snap.registry))
	for _, s := range snap.registry {
		specs = append(specs, s)
	}
	slices.SortFunc(specs, func(a, b EthnicitySpec) int {
		return strings.Compare(a.ID, b.ID)
	})
	out := HeritageTableData{
		Ethnicities:    specs,
		CountryWeights: make(map[string][]EthnicityWeight, len(snap.countries)),
		CityOverrides:  make(map[string][]EthnicityWeight, len(snap.cities)),
	}
	for k, w := range snap.countries {
		out.CountryWeights[k] = slices.Clone(w)
	}
	for k, w := range snap.cities {
		out.CityOverrides[k] = slices.Clone(w)
	}
	return out
}
