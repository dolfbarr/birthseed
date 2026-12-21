package modern

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestV230WorldRulesetHelpersAndDefaults(t *testing.T) {
	var nilRS *WorldRuleset
	if nilRS.EffectiveFallbackISO3() != "USA" {
		t.Fatalf("nil fallback ISO3 mismatch: %q", nilRS.EffectiveFallbackISO3())
	}
	if nilRS.EffectiveReserveAnchorISO3() != "USA" {
		t.Fatalf("nil reserve anchor ISO3 mismatch: %q", nilRS.EffectiveReserveAnchorISO3())
	}
	if nilRS.EffectiveAngelMinNetWorth() <= 0 || nilRS.EffectiveLPMinNetWorth() <= 0 {
		t.Fatalf("expected positive default angel/LP thresholds")
	}
	if len(nilRS.EffectiveOffshoreJurisdictions()) == 0 {
		t.Fatalf("expected default offshore jurisdictions")
	}
	if !nilRS.IsOffshoreJurisdiction("CHE") || nilRS.IsOffshoreJurisdiction("ZZZ") {
		t.Fatalf("default offshore jurisdiction check failed")
	}
	if !nilRS.IsEnergyExporter("SAU") || nilRS.IsEnergyExporter("ZZZ") {
		t.Fatalf("default energy exporter check failed")
	}
	poles := nilRS.EffectiveTradeWarPoles()
	if len(poles) != 2 || poles[0] != "USA" || poles[1] != "CHN" {
		t.Fatalf("expected default USA/CHN poles, got %v", poles)
	}
	if !nilRS.IsSanctionedHardBan("PRK") || nilRS.IsSanctionedHardBan("USA") {
		t.Fatalf("default sanctioned hard ban check failed")
	}
	if _, ok := nilRS.CitizenshipTaxRuleForISO("USA"); !ok {
		t.Fatalf("expected default USA citizenship tax rule")
	}
	if len(nilRS.CitizenshipTaxISO3s()) == 0 {
		t.Fatalf("expected default citizenship tax ISO3s")
	}

	custom := &WorldRuleset{
		DefaultFallbackISO3: "SOL",
		ReserveAnchorISO3:   "SOL",
		AngelMinNetWorth:    50_000_00,
		LPMinNetWorth:       250_000_00,
		EnergyExporters:     map[string]bool{"TIT": true, "EUR": true},
		TradeWarPoles:       []string{"SOL", "MRS"},
		SanctionedHardBan:   map[string]bool{"BEL": true},
		OffshoreJurisdictions: []OffshoreJurisdictionDef{
			{ISO3: "CER", MinDepositMinor: 100_000_00, CRSReportingTier: "opaque"},
		},
		CitizenshipTaxStates: map[string]CitizenshipTaxRule{
			"SOL": {FEIEThresholdMinor: 200_000_00},
		},
	}
	if custom.EffectiveFallbackISO3() != "SOL" || custom.EffectiveReserveAnchorISO3() != "SOL" {
		t.Fatalf("custom fallback/anchor mismatch")
	}
	if custom.EffectiveAngelMinNetWorth() != 50_000_00 || custom.EffectiveLPMinNetWorth() != 250_000_00 {
		t.Fatalf("custom angel/LP thresholds mismatch")
	}
	if !custom.IsOffshoreJurisdiction("CER") || custom.IsOffshoreJurisdiction("CHE") {
		t.Fatalf("custom offshore jurisdiction check failed")
	}
	if _, ok := custom.OffshoreJurisdictionSpec("CER"); !ok {
		t.Fatalf("expected CER offshore spec")
	}
	if !custom.IsEnergyExporter("TIT") || custom.IsEnergyExporter("SAU") {
		t.Fatalf("custom energy exporter check failed")
	}
	cPoles := custom.EffectiveTradeWarPoles()
	if len(cPoles) != 2 || cPoles[0] != "SOL" || cPoles[1] != "MRS" {
		t.Fatalf("custom trade war poles mismatch: %v", cPoles)
	}
	if !custom.IsSanctionedHardBan("BEL") || custom.IsSanctionedHardBan("PRK") {
		t.Fatalf("custom hard ban check failed")
	}
	rule, ok := custom.CitizenshipTaxRuleForISO("SOL")
	if !ok || rule.FEIEThresholdMinor != 200_000_00 {
		t.Fatalf("custom citizenship tax rule mismatch: %+v ok=%v", rule, ok)
	}
	if _, ok := custom.CitizenshipTaxRuleForISO("USA"); ok {
		t.Fatalf("unexpected USA rule in custom sci-fi ruleset")
	}
	if isos := custom.CitizenshipTaxISO3s(); len(isos) != 1 || isos[0] != "SOL" {
		t.Fatalf("custom CitizenshipTaxISO3s mismatch: %v", isos)
	}

	pt := JournalPoint{NetWorthUSD: 12345, CashUSD: 5000}
	if pt.EffectiveNetWorthUSD() != kernel.Amount(12345) {
		t.Fatalf("EffectiveNetWorthUSD mismatch")
	}

	// Non-inherit empty ruleset & edge-case coverage.
	isolated := &WorldRuleset{
		InheritModern2026:   false,
		ReserveBaselineInf:  0.05,
		ReserveBaselineRate: 0.08,
		PPPWageAnchorMinor:  900_000,
		ValidRegions:        []string{"inner_belt", "outer_belt"},
		ValidationBounds: RulesetValidationBounds{
			LifeExpectancyMin: 50, LifeExpectancyMax: 140,
			IncomeGiniMin: 0.15, IncomeGiniMax: 0.80,
			WealthGiniMin: 0.30, WealthGiniMax: 0.98,
		},
	}
	if isolated.EffectiveFallbackISO3() != "" || isolated.EffectiveReserveAnchorISO3() != "" {
		t.Fatalf("isolated fallback/anchor should be empty")
	}
	if isolated.EffectiveOffshoreJurisdictions() != nil || isolated.IsOffshoreJurisdiction("") {
		t.Fatalf("isolated offshore should be nil/false")
	}
	if isolated.IsEnergyExporter("SAU") || isolated.IsEnergyExporter("") {
		t.Fatalf("isolated energy exporter should be false")
	}
	if isolated.EffectiveTradeWarPoles() != nil {
		t.Fatalf("isolated trade war poles should be nil")
	}
	if isolated.IsSanctionedHardBan("PRK") || isolated.IsSanctionedHardBan("") {
		t.Fatalf("isolated hard ban should be false")
	}
	if _, ok := isolated.CitizenshipTaxRuleForISO("USA"); ok {
		t.Fatalf("isolated citizenship tax should be false")
	}
	if _, ok := isolated.CitizenshipTaxRuleForISO(""); ok {
		t.Fatalf("empty ISO citizenship tax should be false")
	}
	if isolated.CitizenshipTaxISO3s() != nil {
		t.Fatalf("isolated CitizenshipTaxISO3s should be nil")
	}
	if inf, rate := isolated.EffectiveReserveBaseline(); inf != 0.05 || rate != 0.08 {
		t.Fatalf("unexpected reserve baseline: %v %v", inf, rate)
	}
	if isolated.EffectivePPPWageAnchor() != 900_000 {
		t.Fatalf("unexpected PPP wage anchor")
	}
	vb := isolated.EffectiveValidationBounds()
	if vb.LifeExpectancyMin != 50 || vb.WealthGiniMax != 0.98 {
		t.Fatalf("unexpected validation bounds: %+v", vb)
	}
	if !isolated.IsValidRegion("inner_belt") || isolated.IsValidRegion("europe") {
		t.Fatalf("IsValidRegion mismatch")
	}
	if !IsCanonicalPoolDefID("core:pool:treasury", "treasury") || !IsCanonicalPoolDefID("modern:pool:treasury", "treasury") {
		t.Fatalf("IsCanonicalPoolDefID mismatch")
	}
	anchorOnly := &WorldRuleset{ReserveAnchorISO3: "MAR"}
	if anchorOnly.EffectiveFallbackISO3() != "MAR" {
		t.Fatalf("anchor fallback mismatch")
	}
	multiTax := &WorldRuleset{CitizenshipTaxStates: map[string]CitizenshipTaxRule{"ZED": {}, "ALP": {}}}
	if got := multiTax.CitizenshipTaxISO3s(); len(got) != 2 || got[0] != "ALP" || got[1] != "ZED" {
		t.Fatalf("sorted CitizenshipTaxISO3s mismatch: %v", got)
	}
}
