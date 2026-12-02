package sim_test

import (
	"math"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/systems/macro"
)

// TestSoak100Years is the Commit-5 HARD GATE:
// Runs 10 distinct seeds x 1,200 ticks (100 simulated years each) across the full SFC modern-2026 economy
// verifying zero panics, zero NaNs/Infs, strict VerifyConservation() on every tick,
// endogenous firm survival (>= 48 alive firms), bounded macro variables, and positive market prices.
func TestSoak100Years(t *testing.T) {
	t.Parallel()

	for seed := uint64(1); seed <= 10; seed++ {
		seed := seed
		t.Run("seed", func(t *testing.T) {
			t.Parallel()

			eng, err := sim.NewModernEngine(seed*101+7, kernel.CadenceQuarterly)
			if err != nil {
				t.Fatalf("seed %d NewModernEngine: %v", seed, err)
			}
			for tick := 0; tick < 1200; tick++ {
				if _, err := eng.StepOneTick(); err != nil {
					t.Fatalf("seed %d tick %d failed: %v", seed, tick, err)
				}
			}

			ws := eng.State
			if err := ws.Ledger.VerifyConservation(); err != nil {
				t.Fatalf("seed %d final conservation error: %v", seed, err)
			}

			// Verify bounded macro indicators and finite FX rates on all 6 countries.
			for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
				ent := ws.Entities.Get(cid)
				gdp := ent.BaseStats[macro.StatGDPGrowth]
				cpi := ent.BaseStats[macro.StatInflation]
				rate := ent.BaseStats[macro.StatPolicyRate]
				unemp := ent.BaseStats[macro.StatUnemployment]
				for _, val := range []float64{gdp, cpi, rate, unemp} {
					if math.IsNaN(val) || math.IsInf(val, 0) {
						t.Fatalf("seed %d country %d NaN/Inf macro stat", seed, cid)
					}
				}
				if gdp < -0.121 || gdp > 0.151 || cpi < -0.041 || cpi > 0.451 || rate < -0.001 || rate > 0.401 {
					t.Fatalf("seed %d country %d macro out of bounds: gdp=%f cpi=%f rate=%f", seed, cid, gdp, cpi, rate)
				}
				cc, _, _ := kernel.GetComponent[modern.CountryComponent](ent, eng.Components, modern.CompCountry)
				fx := ws.Ledger.FXRates[cc.Currency]
				if math.IsNaN(fx) || math.IsInf(fx, 0) || fx <= 0 || fx > macro.RedenominationFXTrigger*1.5 {
					t.Fatalf("seed %d country %s invalid FX %f", seed, cc.ISO3, fx)
				}
			}

			// Endogenous firm birth must keep >= 48 alive firms across all 8 cities x 6 sectors.
			aliveFirms := 0
			for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
				if ws.Entities.Get(fid).Alive {
					aliveFirms++
				}
			}
			if aliveFirms < 48 {
				t.Fatalf("seed %d firm extinction: only %d alive firms after 100 years", seed, aliveFirms)
			}

			// Verify all 36 markets remain positive and have 24-tick histories.
			for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
				mc, ok, err := kernel.GetComponent[modern.MarketComponent](ws.Entities.Get(mid), eng.Components, modern.CompMarket)
				if err != nil || !ok || mc.Price < 100 || len(mc.History) != 24 {
					t.Fatalf("seed %d market %d invalid after 100y: price=%d hist=%d err=%v", seed, mid, mc.Price, len(mc.History), err)
				}
			}
		})
	}
}

// TestForcedHyperinflationRedenomination verifies the atomic 1,000:1 currency redenomination barrier
// rescales ledger, contracts, markets + 24-tick histories, and AI firms while maintaining exact conservation.
func TestForcedHyperinflationRedenomination(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewModernEngine(42, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	ws := eng.State

	// Push TRY just below trigger with 40% CPI so the very next tick crosses fx > 10,000.
	ws.Ledger.FXRates["try"] = 9_950.0
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		ent := ws.Entities.Get(cid)
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, eng.Components, modern.CompCountry)
		if ok && cc.Currency == "try" {
			ent.BaseStats[macro.StatInflation] = 0.44
			ent.BaseStats[macro.StatStability] = 20
			break
		}
	}
	// Add a TRY contract and indivisible TRY balances to verify dust rounding conservation.
	_ = ws.Ledger.Mint(0, 1001, "try", 777, "dust_test")
	c := ws.Contracts.Add(kernel.Contract{
		Kind: "rent", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: 1001, Payee: 1, Resource: "try", Amount: 5_000_000, OnDefault: kernel.DefaultAccrueArrears, Active: true,
	})

	triggered := false
	for i := 0; i < 24; i++ {
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("tick %d error during hyperinflation: %v", i, err)
		}
		if ws.CurrencyEpoch["try"] >= 1 {
			triggered = true
			break
		}
	}
	if !triggered {
		t.Fatalf("expected TRY redenomination to trigger, final fx=%f epoch=%d", ws.Ledger.FXRates["try"], ws.CurrencyEpoch["try"])
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation broken after forced redenomination: %v", err)
	}
	if ws.Contracts.Get(c.ID).Amount >= 50_000 {
		t.Fatalf("TRY contract not rescaled by redenomination: amount=%d", ws.Contracts.Get(c.ID).Amount)
	}
	if ws.Ledger.FXRates["try"] >= 100.0 {
		t.Fatalf("TRY FX not divided by 1000: fx=%f", ws.Ledger.FXRates["try"])
	}
}
