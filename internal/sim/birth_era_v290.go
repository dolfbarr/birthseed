package sim

import (
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// Canonical historical birth-era presets (v2.9.0).
// Macro baselines are calibrated to OWID / Maddison Project / FRED historical decade averages:
// - 1960: Post-war Bretton Woods expansion (higher real growth, moderate inflation, low policy rates).
// - 1980: Volcker disinflation era (high nominal policy rates, elevated inflation, slower early growth).
// - 2000: Great Moderation / dot-com transition (moderate inflation, mid policy rates, steady growth).
// - 2026: Default modern-2026 pack baseline (no modification).
const (
	BirthEra1960 = "1960"
	BirthEra1980 = "1980"
	BirthEra2000 = "2000"
	BirthEra2026 = "2026"
)

// BirthEraOptions returns canonical historical birth era IDs in chronological order.
func BirthEraOptions() []string {
	return []string{BirthEra1960, BirthEra1980, BirthEra2000, BirthEra2026}
}

// NormalizeBirthEra canonicalizes an era selector to one of 1960 | 1980 | 2000 | 2026 (default 2026).
func NormalizeBirthEra(era string) string {
	switch strings.TrimSpace(strings.ToLower(era)) {
	case "1960", "1960s":
		return BirthEra1960
	case "1980", "1980s":
		return BirthEra1980
	case "2000", "2000s":
		return BirthEra2000
	default:
		return BirthEra2026
	}
}

// BirthEraStartYear returns the calendar StartYear for the normalized birth era.
func BirthEraStartYear(era string) int {
	switch NormalizeBirthEra(era) {
	case BirthEra1960:
		return 1960
	case BirthEra1980:
		return 1980
	case BirthEra2000:
		return 2000
	default:
		return 2026
	}
}

// ApplyBirthEra configures the world calendar StartYear and deterministic historical macro baselines
// for a multi-decade birth era (1960, 1980, 2000, or 2026). Safe to call on a freshly bootstrapped world.
func ApplyBirthEra(ws *kernel.WorldState, reg *kernel.ComponentRegistry, era string) {
	if ws == nil {
		return
	}
	norm := NormalizeBirthEra(era)
	if norm == BirthEra2026 && strings.TrimSpace(era) == "" {
		return
	}
	startYear := BirthEraStartYear(norm)
	ws.Clock.Calendar.StartYear = startYear
	if reg == nil || ws.Entities == nil {
		return
	}

	var growthDelta, inflDelta, rateDelta float64
	switch norm {
	case BirthEra1960:
		growthDelta = 0.014
		inflDelta = -0.005
		rateDelta = -0.010
	case BirthEra1980:
		growthDelta = -0.006
		inflDelta = 0.045
		rateDelta = 0.055
	case BirthEra2000:
		growthDelta = 0.004
		inflDelta = -0.003
		rateDelta = 0.005
	default:
		return
	}

	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		ent := ws.Entities.Get(cid)
		if ent == nil {
			continue
		}
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, reg, modern.CompCountry)
		if !ok {
			continue
		}
		cc.TargetInflation = clampEraFloat(cc.TargetInflation+inflDelta, 0.005, 0.20)
		cc.NeutralRate = clampEraFloat(cc.NeutralRate+rateDelta, 0.005, 0.22)
		cc.PrevPolicyRate = clampEraFloat(cc.PrevPolicyRate+rateDelta, 0.0025, 0.25)
		if ent.BaseStats != nil {
			if v, ok := ent.BaseStats["modern:stat:gdp_growth"]; ok {
				ent.BaseStats["modern:stat:gdp_growth"] = clampEraFloat(v+growthDelta, -0.04, 0.12)
			}
			if v, ok := ent.BaseStats["modern:stat:inflation"]; ok {
				ent.BaseStats["modern:stat:inflation"] = clampEraFloat(v+inflDelta, 0.005, 0.35)
			}
			if v, ok := ent.BaseStats["modern:stat:policy_rate"]; ok {
				ent.BaseStats["modern:stat:policy_rate"] = clampEraFloat(v+rateDelta, 0.0025, 0.25)
			}
		}
		_ = kernel.SetComponent(ent, reg, modern.CompCountry, cc)
	}
}

func clampEraFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
