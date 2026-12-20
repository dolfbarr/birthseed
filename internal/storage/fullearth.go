package storage

import (
	"fmt"
	"slices"
	"strings"
)

// DefaultAttributions returns the active YAML-hydrated commercial open-data license attributions.
func DefaultAttributions() []DataAttribution {
	if snap := fullEarthRegistry.Load(); snap != nil {
		return slices.Clone(snap.attributions)
	}
	return nil
}

// DefaultFullEarthDataset returns cloned slices of the active YAML-hydrated 186-country, 1,116-city dataset.
// Callers may safely mutate returned slices without affecting the cached immutable snapshot.
func DefaultFullEarthDataset() ([]WorldCountryRecord, []WorldCityRecord, []HistoricalSeriesPoint, []DataAttribution) {
	if snap := fullEarthRegistry.Load(); snap != nil {
		return slices.Clone(snap.countries), slices.Clone(snap.cities), slices.Clone(snap.historical), slices.Clone(snap.attributions)
	}
	return nil, nil, nil, nil
}

// DefaultFullEarthDatasetRef returns immutable read-only slices and prebuilt lookup indices
// hydrated from packs/modern-2026/world_earth.yaml. Callers MUST NOT mutate the returned slices or maps.
func DefaultFullEarthDatasetRef() (
	[]WorldCountryRecord,
	[]WorldCityRecord,
	[]HistoricalSeriesPoint,
	[]DataAttribution,
	map[string]WorldCountryRecord,
	map[string]WorldCityRecord,
) {
	if snap := fullEarthRegistry.Load(); snap != nil {
		return snap.countries, snap.cities, snap.historical, snap.attributions, snap.countryByISO, snap.cityByID
	}
	return nil, nil, nil, nil, nil, nil
}

// Canonical Launch Screen birth-region filter identifiers (v0.8.1).
const (
	BirthRegionWholeWorld = "whole_world"
	BirthRegionEurope     = "europe"
	BirthRegionAsia       = "asia"
	BirthRegionAfrica     = "africa"
	BirthRegionAmericas   = "americas"
	BirthRegionMENA       = "mena"
	BirthRegionCore6      = "core_6"
)

// BirthRegionOrder returns the canonical Launch Screen birth-region filter order.
func BirthRegionOrder() []string {
	return []string{
		BirthRegionWholeWorld,
		BirthRegionEurope,
		BirthRegionAsia,
		BirthRegionAfrica,
		BirthRegionAmericas,
		BirthRegionMENA,
		BirthRegionCore6,
	}
}

// NormalizeBirthRegion normalizes empty or unknown filter strings to BirthRegionWholeWorld.
func NormalizeBirthRegion(filter string) string {
	switch strings.ToLower(strings.TrimSpace(filter)) {
	case BirthRegionEurope:
		return BirthRegionEurope
	case BirthRegionAsia:
		return BirthRegionAsia
	case BirthRegionAfrica:
		return BirthRegionAfrica
	case BirthRegionAmericas:
		return BirthRegionAmericas
	case BirthRegionMENA:
		return BirthRegionMENA
	case BirthRegionCore6:
		return BirthRegionCore6
	default:
		return BirthRegionWholeWorld
	}
}

// MatchesBirthRegion deterministically classifies any sovereign country into the requested
// Launch Screen birth-region filter group.
func MatchesBirthRegion(iso3, datasetRegion, filter string) bool {
	iso := strings.ToUpper(strings.TrimSpace(iso3))
	switch NormalizeBirthRegion(filter) {
	case BirthRegionWholeWorld:
		return true
	case BirthRegionEurope:
		return datasetRegion == "europe"
	case BirthRegionAsia:
		return datasetRegion == "east_asia" || datasetRegion == "south_southeast_asia"
	case BirthRegionAfrica:
		return datasetRegion == "sub_saharan_africa" || isNorthAfricaISO3(iso)
	case BirthRegionAmericas:
		return datasetRegion == "north_america" || (datasetRegion == "latin_america_oceania" && !isOceaniaISO3(iso))
	case BirthRegionMENA:
		return datasetRegion == "mena"
	case BirthRegionCore6:
		return isCore6ISO3(iso)
	default:
		return true
	}
}

func isNorthAfricaISO3(iso string) bool {
	switch iso {
	case "EGY", "MAR", "TUN", "DZA", "LBY", "SDN", "MRT":
		return true
	default:
		return false
	}
}

func isOceaniaISO3(iso string) bool {
	switch iso {
	case "AUS", "NZL", "PNG", "FJI", "SLB", "VUT", "WSM", "TON":
		return true
	default:
		return false
	}
}

func isCore6ISO3(iso string) bool {
	switch iso {
	case "USA", "DEU", "JPN", "SGP", "TUR", "NGA":
		return true
	default:
		return false
	}
}

// IsSyntheticCityName reports whether cityNameEN is a synthetic directional/placeholder city name
// (e.g., "<Country> Port/North/South/West/East" or "Metro N").
func IsSyntheticCityName(countryNameEN, cityNameEN string) bool {
	if countryNameEN == "" || cityNameEN == "" {
		return false
	}
	for _, suffix := range []string{" Port", " North", " South", " West", " East"} {
		if cityNameEN == countryNameEN+suffix {
			return true
		}
	}
	return strings.HasPrefix(cityNameEN, countryNameEN+" Metro ")
}

// CanonicalSectorBonusesJSON formats sorted sector bonuses JSON without map-order nondeterminism.
func CanonicalSectorBonusesJSON(bonuses map[string]float64) string {
	if len(bonuses) == 0 {
		return "{}"
	}
	keys := make([]string, 0, len(bonuses))
	for k := range bonuses {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var b strings.Builder
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		_, _ = fmt.Fprintf(&b, "%q:%g", k, bonuses[k])
	}
	b.WriteByte('}')
	return b.String()
}
