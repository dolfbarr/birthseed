package storage

import (
	"cmp"
	"slices"
	"strings"
	"sync/atomic"
)

// FullEarthTableData holds the canonical YAML-loaded 186-country, 1,116-city dataset
// hydrated from packs/modern-2026/world_earth.yaml.
type FullEarthTableData struct {
	Countries    []WorldCountryRecord    `yaml:"countries" json:"countries"`
	Cities       []WorldCityRecord       `yaml:"cities" json:"cities"`
	Historical   []HistoricalSeriesPoint `yaml:"historical" json:"historical"`
	Attributions []DataAttribution       `yaml:"attributions" json:"attributions"`
}

type fullEarthSnapshot struct {
	countries    []WorldCountryRecord
	cities       []WorldCityRecord
	historical   []HistoricalSeriesPoint
	attributions []DataAttribution
	countryByISO map[string]WorldCountryRecord
	cityByID     map[string]WorldCityRecord
	digest       string
}

var fullEarthRegistry atomic.Pointer[fullEarthSnapshot]

// SetFullEarthData atomically replaces the active full-Earth dataset with an immutable snapshot
// hydrated from packs/modern-2026/world_earth.yaml.
func SetFullEarthData(data *FullEarthTableData) {
	if data == nil {
		fullEarthRegistry.Store(nil)
		return
	}
	cs := slices.Clone(data.Countries)
	slices.SortFunc(cs, func(a, b WorldCountryRecord) int {
		return strings.Compare(a.ISO3, b.ISO3)
	})
	cis := slices.Clone(data.Cities)
	slices.SortFunc(cis, func(a, b WorldCityRecord) int {
		if c := cmp.Compare(b.Population, a.Population); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	hist := slices.Clone(data.Historical)
	attrs := slices.Clone(data.Attributions)
	slices.SortFunc(attrs, func(a, b DataAttribution) int {
		return strings.Compare(a.SourceID, b.SourceID)
	})
	cByISO := make(map[string]WorldCountryRecord, len(cs))
	for _, c := range cs {
		cByISO[c.ISO3] = c
	}
	ciByID := make(map[string]WorldCityRecord, len(cis))
	for _, ci := range cis {
		ciByID[ci.ID] = ci
	}
	digest := ComputeWorldDataDigest(WorldDataBundleV3{
		Countries:    cs,
		Cities:       cis,
		Historical:   hist,
		Attributions: attrs,
	})
	fullEarthRegistry.Store(&fullEarthSnapshot{
		countries:    cs,
		cities:       cis,
		historical:   hist,
		attributions: attrs,
		countryByISO: cByISO,
		cityByID:     ciByID,
		digest:       digest,
	})
}

// HasFullEarthData reports whether pack world_earth.yaml data has been hydrated.
func HasFullEarthData() bool {
	return fullEarthRegistry.Load() != nil
}
