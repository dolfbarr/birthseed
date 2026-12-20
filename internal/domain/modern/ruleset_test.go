package modern_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

type stubRulesetCatalog struct {
	rs *modern.WorldRuleset
}

func (s stubRulesetCatalog) StatDef(kernel.StatID) (kernel.StatDef, bool) {
	return kernel.StatDef{}, false
}

func (s stubRulesetCatalog) ItemDef(string) (kernel.ItemDef, bool) { return kernel.ItemDef{}, false }

func (s stubRulesetCatalog) ResourceDef(kernel.ResourceID) (kernel.ResourceDef, bool) {
	return kernel.ResourceDef{}, false
}

func (s stubRulesetCatalog) SimPackHash() string { return "stub" }

func (s stubRulesetCatalog) Ruleset() any { return s.rs }

func TestV200WorldRulesetHelpersAndReserveCPI(t *testing.T) {
	t.Parallel()

	if got := modern.ActiveRuleset(nil); got != modern.DefaultModern2026Ruleset() {
		t.Fatalf("expected nil catalog to resolve DefaultModern2026Ruleset")
	}
	custom := &modern.WorldRuleset{
		ID:                  "scifi-2240",
		ReserveCurrency:     "credits",
		ReserveAnchorISO3:   "SOL",
		ReserveBaselineInf:  0.015,
		ReserveBaselineRate: 0.03,
		PPPWageAnchorMinor:  400_000,
		ValidRegions:        []string{"inner_sol", "belt"},
		ValidationBounds: modern.RulesetValidationBounds{
			LifeExpectancyMin: 60,
			LifeExpectancyMax: 220,
			IncomeGiniMin:     0.15,
			IncomeGiniMax:     0.80,
			WealthGiniMin:     0.30,
			WealthGiniMax:     0.98,
		},
	}
	if got := modern.ActiveRuleset(stubRulesetCatalog{rs: custom}); got != custom {
		t.Fatalf("expected custom ruleset from RulesetProvider")
	}
	b := custom.EffectiveValidationBounds()
	if b.LifeExpectancyMin != 60 || b.LifeExpectancyMax != 220 || b.IncomeGiniMin != 0.15 || b.WealthGiniMax != 0.98 {
		t.Fatalf("unexpected custom bounds: %+v", b)
	}
	var nilRS *modern.WorldRuleset
	if defB := nilRS.EffectiveValidationBounds(); defB.LifeExpectancyMax != 100 {
		t.Fatalf("expected default bounds for nil ruleset, got %+v", defB)
	}
	if inf, rate := custom.EffectiveReserveBaseline(); inf != 0.015 || rate != 0.03 {
		t.Fatalf("unexpected custom reserve baseline: inf=%v rate=%v", inf, rate)
	}
	if inf, rate := nilRS.EffectiveReserveBaseline(); inf != 0.025 || rate != 0.04 {
		t.Fatalf("unexpected default reserve baseline: inf=%v rate=%v", inf, rate)
	}
	if custom.EffectivePPPWageAnchor() != 400_000 || nilRS.EffectivePPPWageAnchor() != 600_000 {
		t.Fatalf("unexpected PPP wage anchor")
	}
	if !custom.IsValidRegion("belt") || custom.IsValidRegion("europe") {
		t.Fatalf("unexpected custom region validation")
	}
	if !nilRS.IsValidRegion("europe") || nilRS.IsValidRegion("belt") {
		t.Fatalf("unexpected default region validation")
	}
	if !modern.IsCanonicalPoolDefID("modern:pool:capital_markets", "capital_markets") ||
		!modern.IsCanonicalPoolDefID("core:pool:capital_markets", "capital_markets") ||
		modern.IsCanonicalPoolDefID("other:pool:capital_markets", "capital_markets") {
		t.Fatalf("unexpected IsCanonicalPoolDefID result")
	}

	// ReserveAnchorCPIIndex falls back cleanly to non-USD reserve country.
	ws := kernel.NewWorldState(1, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "credits", Name: "Credits", Symbol: "¤", Kind: "currency", BaseFX: 1.0},
	}, 1, 2, 3)
	ws.Ledger.SetReserveCurrency("credits")
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	cEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cEnt, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "SOL", Currency: "credits", CPIIndex: 1.25,
	})
	if cpi := modern.ReserveAnchorCPIIndex(ws, reg, "SOL"); cpi != 1.25 {
		t.Fatalf("expected SOL CPI 1.25, got %v", cpi)
	}
	if cpi := modern.USCPIIndex(ws, reg); cpi != 1.25 {
		t.Fatalf("expected USCPIIndex fallback to active reserve currency credits CPI 1.25, got %v", cpi)
	}
}
