package sim_test

import (
	"math"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func TestV0191LayoffEPLAndSectorVolatilitySync(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(19101, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State

	eplByISO := make(map[string]float64, 8)
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(cid), eng.Components, modern.CompCountry)
		if ok {
			eplByISO[cc.ISO3] = cc.LayoffEPLMult
		}
	}
	for _, iso := range []string{"USA", "DEU", "JPN", "SGP", "TUR", "NGA"} {
		if eplByISO[iso] <= 0 {
			t.Fatalf("%s missing LayoffEPLMult on CountryComponent", iso)
		}
	}
	if !(eplByISO["USA"] < eplByISO["JPN"] && eplByISO["JPN"] < eplByISO["DEU"]) {
		t.Fatalf("expected OECD EPL strictness ordering USA < JPN < DEU: %.2f < %.2f < %.2f",
			eplByISO["USA"], eplByISO["JPN"], eplByISO["DEU"])
	}

	// Verify SectorDef.Volatility from packs/modern-2026/sectors.yaml is honored instead of fallback defaults.
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		mc, ok, _ := kernel.GetComponent[modern.MarketComponent](ws.Entities.Get(mid), eng.Components, modern.CompMarket)
		if !ok {
			continue
		}
		sec, okSec := eng.Bundle.Sectors[mc.SectorID]
		if !okSec || sec.Volatility <= 0 {
			continue
		}
		if math.Abs(mc.Volatility-sec.Volatility) > 1e-6 {
			t.Fatalf("sector %s Volatility mismatch: market=%.4f yaml=%.4f", mc.SectorID, mc.Volatility, sec.Volatility)
		}
	}
}
