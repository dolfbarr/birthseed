package statsdb

import (
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

type EthnicitySpec struct {
	ID              string `yaml:"id" json:"id"`
	LabelEN         string `yaml:"label_en" json:"label_en"`
	LabelRU         string `yaml:"label_ru" json:"label_ru"`
	NamingPoolID    string `yaml:"naming_pool_id" json:"naming_pool_id"`
	HeritageLangID  string `yaml:"heritage_lang_id" json:"heritage_lang_id"`
	DeclensionClass string `yaml:"declension_class" json:"declension_class"`
}

// EthnicityWeight stores an integer basis-point share within a city/country table.
type EthnicityWeight struct {
	EthnicityID string `yaml:"ethnicity_id" json:"ethnicity_id"`
	WeightBPS   int    `yaml:"weight_bps" json:"weight_bps"`
}

// LookupEthnicity retrieves the EthnicitySpec for id.
func LookupEthnicity(id string) (EthnicitySpec, bool) {
	if snap := heritageRegistry.Load(); snap != nil {
		spec, ok := snap.registry[strings.TrimSpace(id)]
		return spec, ok
	}
	return EthnicitySpec{}, false
}

// LookupEthnicityDeclension returns DeclensionClass for Heritage[0].EthnicityID or falls back cleanly.
func LookupEthnicityDeclension(ethID string) string {
	if spec, ok := LookupEthnicity(ethID); ok {
		return spec.DeclensionClass
	}
	return "consonant_foreign"
}

func gccCitizenEthnicity(iso3 string) string {
	switch iso3 {
	case "ARE":
		return "emirati_arab"
	case "QAT":
		return "qatari_arab"
	case "SAU":
		return "saudi_arab"
	case "KWT":
		return "kuwaiti_arab"
	case "BHR":
		return "bahraini_arab"
	case "OMN":
		return "omani_arab"
	default:
		return ""
	}
}

// AllCountryEthnicityISO3s returns all ISO3 codes covered by the hydrated heritage registry in sorted order.
func AllCountryEthnicityISO3s() []string {
	if snap := heritageRegistry.Load(); snap != nil {
		return slices.Clone(snap.isoList)
	}
	return nil
}

// CountryEthnicityWeights returns exact 10_000-BPS census weights for iso3.
func CountryEthnicityWeights(iso3 string) ([]EthnicityWeight, bool) {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	if snap := heritageRegistry.Load(); snap != nil {
		tbl, ok := snap.countries[code]
		return tbl, ok
	}
	return nil, false
}

// CityEthnicityWeights returns exact 10_000-BPS city sub-distribution overrides if present.
func CityEthnicityWeights(cityDefID string) ([]EthnicityWeight, bool) {
	if snap := heritageRegistry.Load(); snap != nil {
		w, ok := snap.cities[strings.TrimSpace(cityDefID)]
		return w, ok
	}
	return nil, false
}

// AllCityEthnicityOverrideIDs returns all city DefIDs in the hydrated city override registry in sorted order.
func AllCityEthnicityOverrideIDs() []string {
	if snap := heritageRegistry.Load(); snap != nil {
		return slices.Clone(snap.cityIDList)
	}
	return nil
}

func drawWeightAlias(rng *kernel.RNG, table []EthnicityWeight) string {
	if len(table) == 0 {
		return ""
	}
	weights := make([]uint64, len(table))
	for i, row := range table {
		w := row.WeightBPS
		if w <= 0 {
			w = 1
		}
		weights[i] = uint64(w)
	}
	at, err := NewAliasTable(weights)
	if err != nil {
		return table[0].EthnicityID
	}
	idx := at.Sample(rng)
	if idx < 0 || idx >= len(table) {
		return table[0].EthnicityID
	}
	return table[idx].EthnicityID
}

// SampleBirthEthnicity deterministically samples an EthnicityID using O(1) Vose Alias city/country census weights.
func SampleBirthEthnicity(countryISO3, cityDefID string, citizenOnly bool, rng *kernel.RNG) string {
	code := strings.ToUpper(strings.TrimSpace(countryISO3))
	if citizenOnly {
		if gccID := gccCitizenEthnicity(code); gccID != "" {
			return gccID
		}
	}
	if cityDefID != "" {
		if cTbl, ok := CityEthnicityWeights(cityDefID); ok && len(cTbl) > 0 {
			return drawWeightAlias(rng, cTbl)
		}
	}
	if tbl, ok := CountryEthnicityWeights(code); ok && len(tbl) > 0 {
		return drawWeightAlias(rng, tbl)
	}
	return "anglo_euro_american"
}

// SampleNonMixedBirthEthnicity samples a concrete non-"mixed_draw" EthnicityID, optionally excluding one ID for mixed pairs.
func SampleNonMixedBirthEthnicity(countryISO3, cityDefID string, excludeID string, rng *kernel.RNG) string {
	code := strings.ToUpper(strings.TrimSpace(countryISO3))
	tbl, ok := CityEthnicityWeights(cityDefID)
	if !ok || len(tbl) == 0 {
		tbl, _ = CountryEthnicityWeights(code)
	}
	filtered := make([]EthnicityWeight, 0, len(tbl))
	for _, w := range tbl {
		if w.EthnicityID == "mixed_draw" || (excludeID != "" && w.EthnicityID == excludeID) {
			continue
		}
		filtered = append(filtered, w)
	}
	if len(filtered) == 0 {
		if excludeID != "" {
			return excludeID
		}
		return SampleBirthEthnicity(code, cityDefID, false, rng)
	}
	return drawWeightAlias(rng, filtered)
}

// TopCountryEthnicities returns up to limit distinct non-mixed EthnicitySpecs sorted by national census weight for UI pickers.
func TopCountryEthnicities(iso3 string, limit int) []EthnicitySpec {
	tbl, ok := CountryEthnicityWeights(iso3)
	if !ok || len(tbl) == 0 {
		return nil
	}
	var out []EthnicitySpec
	for _, w := range tbl {
		if w.EthnicityID == "mixed_draw" {
			continue
		}
		if spec, has := LookupEthnicity(w.EthnicityID); has {
			out = append(out, spec)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out
}
