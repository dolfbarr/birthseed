package statsdb

import (
	"slices"
	"strings"
	"sync/atomic"
)

// BiName holds a canonical bilingual EN/RU proper name or demonym pair.
type BiName struct {
	EN string `yaml:"en" json:"en"`
	RU string `yaml:"ru" json:"ru"`
}

// CulturePool holds alternating male/female first names and family surnames for one cultural naming pool.
type CulturePool struct {
	First []BiName `yaml:"first" json:"first"`
	Last  []BiName `yaml:"last" json:"last"`
}

// NamesTableData holds all YAML-loaded naming pools and 186-country nationality/demonym maps
// hydrated from packs/modern-2026/names.yaml.
type NamesTableData struct {
	CulturePools          map[string]CulturePool `yaml:"culture_pools" json:"culture_pools"`
	ISOCultureMap         map[string]string      `yaml:"iso_culture_map" json:"iso_culture_map"`
	Nationalities         map[string]BiName      `yaml:"nationalities" json:"nationalities"`
	FemRussianDemonymMap  map[string]string      `yaml:"fem_russian_demonym_overrides" json:"fem_russian_demonym_overrides"`
	NeutralOriginRUByISO3 map[string]string      `yaml:"neutral_origin_ru" json:"neutral_origin_ru"`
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
	}
	for k, p := range data.CulturePools {
		cp := culturePool{
			first: make([]biName, len(p.First)),
			last:  make([]biName, len(p.Last)),
		}
		for i, n := range p.First {
			cp.first[i] = biName{en: n.EN, ru: n.RU}
		}
		for i, n := range p.Last {
			cp.last[i] = biName{en: n.EN, ru: n.RU}
		}
		snap.pools[k] = cp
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
	}
	for k, p := range snap.pools {
		cp := CulturePool{
			First: make([]BiName, len(p.first)),
			Last:  make([]BiName, len(p.last)),
		}
		for i, n := range p.first {
			cp.First[i] = BiName{EN: n.en, RU: n.ru}
		}
		for i, n := range p.last {
			cp.Last[i] = BiName{EN: n.en, RU: n.ru}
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
