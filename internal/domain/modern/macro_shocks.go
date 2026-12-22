package modern

import (
	"slices"

	"birthseed/internal/kernel"
)

// Canonical macro shock regime kinds (v0.16.0 / v2.18.0).
const (
	ShockEnergy           = "energy_shock"
	ShockCreditCrisis     = "credit_crisis"
	ShockTradeWar         = "trade_war"
	ShockSovereignHaircut = "sovereign_haircut"
	ShockHousingBoom      = "housing_boom"
	ShockHousingBust      = "housing_bust"
	ShockCurrencyCrisis   = "currency_crisis"
)

// FindMacroRegime retrieves the canonical MacroRegime pool entity and component if present.
func FindMacroRegime(ws *kernel.WorldState, reg *kernel.ComponentRegistry) (*kernel.Entity, MacroRegimeComponent, bool) {
	if ws == nil || reg == nil {
		return nil, MacroRegimeComponent{}, false
	}
	for _, pid := range ws.Entities.ByDef(MacroRegimePoolDefID) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		mr, ok, err := kernel.GetComponent[MacroRegimeComponent](ent, reg, CompMacroRegime)
		if err == nil && ok {
			return ent, mr, true
		}
	}
	return nil, MacroRegimeComponent{}, false
}

// FindOrCreateMacroRegime retrieves or lazily initializes modern:pool:macro_regime on KindPool ($0 ledger balance).
func FindOrCreateMacroRegime(ws *kernel.WorldState, reg *kernel.ComponentRegistry) (*kernel.Entity, MacroRegimeComponent) {
	if ent, mr, ok := FindMacroRegime(ws, reg); ok {
		return ent, mr
	}
	if ws == nil || reg == nil {
		return nil, MacroRegimeComponent{}
	}
	ent := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPool,
		DefID:     MacroRegimePoolDefID,
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	mr := MacroRegimeComponent{
		HousingHeatByCty: make(map[kernel.EntityID]float64),
	}
	_ = kernel.SetComponent(ent, reg, CompMacroRegime, mr)
	return ent, mr
}

// IsEnergyExporterISO reports whether ISO3 is a net energy/hydrocarbon exporter during commodity shocks.
func IsEnergyExporterISO(iso3 string) bool {
	switch iso3 {
	case "USA", "NGA", "NOR", "CAN", "AUS", "RUS", "SAU", "ARE", "QAT", "KWT",
		"OMN", "IRQ", "IRN", "KAZ", "AZE", "DZA", "AGO", "BRA", "COL", "MEX",
		"VEN", "BRN", "MYS", "IDN", "TTO", "GUY", "LBY", "TKM":
		return true
	default:
		return false
	}
}

// HasActiveShock returns the active shock matching kind and optional countryID (0 matches any country).
func HasActiveShock(regime MacroRegimeComponent, kind string, countryID kernel.EntityID) (ActiveMacroShock, bool) {
	for _, sh := range regime.ActiveShocks {
		if sh.Kind != kind {
			continue
		}
		if countryID != 0 && len(sh.AffectedCountries) > 0 && !slices.Contains(sh.AffectedCountries, countryID) {
			continue
		}
		return sh, true
	}
	return ActiveMacroShock{}, false
}

// DefaultSectorVolAndDiv returns canonical monthly volatility and base annual dividend yield per sector.
func DefaultSectorVolAndDiv(sectorID string) (vol, divYield float64) {
	switch sectorID {
	case "tech":
		return 0.045, 0.008
	case "energy":
		return 0.040, 0.042
	case "finance":
		return 0.032, 0.032
	case "real_estate":
		return 0.026, 0.048
	case "consumer":
		return 0.022, 0.026
	case "defense":
		return 0.025, 0.022
	case "healthcare":
		return 0.024, 0.020
	case "legal":
		return 0.022, 0.030
	default:
		return 0.028, 0.025
	}
}
