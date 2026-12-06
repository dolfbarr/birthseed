package modern

import (
	"cmp"
	"slices"
	"strings"
)

const (
	HeritageTotalBPS      = 10000 // Exact 100.00% integer basis-point sum invariant
	MaxRetainedAncestries = 4     // Caps multi-generation dynasties cleanly
)

// DeclensionClass classifies surname morphology and Russian 6-case agreement rules.
type DeclensionClass string

const (
	DeclSlavicPossessive DeclensionClass = "slavic_possessive" // -ов/-ев/-ёв/-ин/-ын -> fem -а
	DeclSlavicAdjectival DeclensionClass = "slavic_adjectival" // -ский/-цкий/-ой/-ий -> fem -ская/-цкая/-ая
	DeclConsonantForeign DeclensionClass = "consonant_foreign" // Kim/Mueller/Okafor -> male declinable, fem indeclinable
	DeclIndeclinableAll  DeclensionClass = "indeclinable_all"  // -ко/-дзе/-швили/-о/-е/-и/-у -> invariant
	DeclVowelADeclinable DeclensionClass = "vowel_a_declinable"
)

// HeritageShare represents one ancestral ethno-cultural share in integer basis points.
// Stored slices on PersonComponent are normalized: 1 <= len <= MaxRetainedAncestries, WeightBPS > 0, sum == 10000.
type HeritageShare struct {
	EthnicityID string `json:"ethnicity_id"`
	WeightBPS   int    `json:"weight_bps"`
}

// NormalizeHeritage merges duplicate EthnicityIDs, enforces MaxRetainedAncestries,
// and apportions basis points strictly to 10000 via Hamilton largest-remainder arithmetic.
func NormalizeHeritage(in []HeritageShare) []HeritageShare {
	if len(in) == 0 {
		return nil
	}
	merged := make(map[string]int, len(in))
	for _, s := range in {
		id := strings.TrimSpace(s.EthnicityID)
		if id == "" || s.WeightBPS <= 0 {
			continue
		}
		merged[id] += s.WeightBPS
	}
	if len(merged) == 0 {
		return nil
	}
	out := make([]HeritageShare, 0, len(merged))
	for id, w := range merged {
		out = append(out, HeritageShare{EthnicityID: id, WeightBPS: w})
	}
	sortHeritage(out)
	if len(out) > MaxRetainedAncestries {
		out = out[:MaxRetainedAncestries]
	}

	total := 0
	for _, s := range out {
		total += s.WeightBPS
	}
	type remItem struct {
		idx int
		rem int
		raw int
		id  string
	}
	rems := make([]remItem, len(out))
	floorSum := 0
	for i := range out {
		num := out[i].WeightBPS * HeritageTotalBPS
		fl := num / total
		rems[i] = remItem{idx: i, rem: num % total, raw: out[i].WeightBPS, id: out[i].EthnicityID}
		out[i].WeightBPS = fl
		floorSum += fl
	}
	for i := range out {
		if out[i].WeightBPS == 0 {
			out[i].WeightBPS = 1
			floorSum++
		}
	}
	deficit := HeritageTotalBPS - floorSum
	if deficit > 0 {
		slices.SortFunc(rems, func(a, b remItem) int {
			if c := cmp.Compare(b.rem, a.rem); c != 0 {
				return c
			}
			if c := cmp.Compare(b.raw, a.raw); c != 0 {
				return c
			}
			return cmp.Compare(a.id, b.id)
		})
		for i := 0; i < deficit && i < len(rems); i++ {
			out[rems[i].idx].WeightBPS++
		}
	} else if deficit < 0 {
		out[0].WeightBPS += deficit
	}
	sortHeritage(out)
	return out
}

// BlendParentHeritage computes the exact deterministic commutative 50/50 heritage blend of two parents.
func BlendParentHeritage(parentA, parentB []HeritageShare) []HeritageShare {
	a := NormalizeHeritage(parentA)
	b := NormalizeHeritage(parentB)
	if len(a) == 0 {
		return b
	}
	if len(b) == 0 {
		return a
	}
	combined := make([]HeritageShare, 0, len(a)+len(b))
	combined = append(combined, a...)
	combined = append(combined, b...)
	return NormalizeHeritage(combined)
}

// PrimaryEthnicity returns the highest-weight EthnicityID (or "" if unset).
func PrimaryEthnicity(h []HeritageShare) string {
	if len(h) == 0 {
		return ""
	}
	norm := NormalizeHeritage(h)
	if len(norm) == 0 {
		return ""
	}
	return norm[0].EthnicityID
}

// HeritageOverlap returns the actor's ancestry share in [0.0, 1.0] for targetEthID.
func HeritageOverlap(h []HeritageShare, targetEthID string) float64 {
	targetEthID = strings.TrimSpace(targetEthID)
	if targetEthID == "" {
		return 0.0
	}
	for _, s := range h {
		if s.EthnicityID == targetEthID {
			return float64(s.WeightBPS) / float64(HeritageTotalBPS)
		}
	}
	return 0.0
}

func sortHeritage(h []HeritageShare) {
	slices.SortFunc(h, func(a, b HeritageShare) int {
		if c := cmp.Compare(b.WeightBPS, a.WeightBPS); c != 0 {
			return c
		}
		return cmp.Compare(a.EthnicityID, b.EthnicityID)
	})
}

// CountryIntermarriageRate returns empirical baseline probability of interethnic partnership for parent-pair generation.
func CountryIntermarriageRate(iso3, cityDefID string) float64 {
	base := 0.08
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "USA":
		base = 0.19
	case "SGP":
		base = 0.18
	case "BRA":
		base = 0.30
	case "CAN":
		base = 0.18
	case "AUS":
		base = 0.20
	case "GBR":
		base = 0.15
	case "FRA":
		base = 0.16
	case "DEU", "CHE", "BEL":
		base = 0.14
	case "RUS", "KAZ":
		base = 0.10
	case "ZAF":
		base = 0.09
	case "NGA", "TUR":
		base = 0.06
	case "JPN", "KOR", "CHN":
		base = 0.03
	case "IND", "PAK", "BGD":
		base = 0.02
	}
	if strings.Contains(cityDefID, "nyc") || strings.Contains(cityDefID, "london") || strings.Contains(cityDefID, "frankfurt") || strings.Contains(cityDefID, "brussels") {
		base += 0.04
	}
	if base > 0.45 {
		base = 0.45
	}
	return base
}

// CountrySurnameNorm returns whether mothers traditionally retain maiden surnames ("retain_own") or adopt a shared family surname ("shared_family").
func CountrySurnameNorm(iso3 string) string {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "ESP", "MEX", "COL", "PER", "BOL", "GTM", "ARG", "CHL", "VEN", "ECU", "PRY", "PAN", "HND", "SLV", "NIC", "DOM", "CUB", "PRI",
		"CHN", "TWN", "HKG", "MAC", "KOR", "PRK", "VNM",
		"SAU", "ARE", "QAT", "KWT", "BHR", "OMN", "EGY", "MAR", "DZA", "TUN", "LBY", "JOR", "LBN", "IRQ", "SYR", "YEM", "SDN", "MRT", "PSE", "IRN":
		return "retain_own"
	default:
		return "shared_family"
	}
}
