package modern

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestScenarioAndQuickStartValidators(t *testing.T) {
	for _, d := range []string{ScenarioDiffStandard, ScenarioDiffHard, ScenarioDiffExtreme} {
		if !IsValidScenarioDifficulty(d) {
			t.Fatalf("expected valid difficulty %s", d)
		}
	}
	if IsValidScenarioDifficulty("impossible") {
		t.Fatal("expected invalid difficulty")
	}

	for _, c := range []string{ScenarioCatMigration, ScenarioCatMacro, ScenarioCatDynasty, ScenarioCatCivic, ScenarioCatBusiness} {
		if !IsValidScenarioCategory(c) {
			t.Fatalf("expected valid category %s", c)
		}
	}
	if IsValidScenarioCategory("space") {
		t.Fatal("expected invalid category")
	}

	if MedalRank(ScenarioMedalNone) != 0 || MedalRank(ScenarioMedalBronze) != 1 ||
		MedalRank(ScenarioMedalSilver) != 2 || MedalRank(ScenarioMedalGold) != 3 {
		t.Fatal("unexpected medal rank ordering")
	}
	if !IsValidScenarioMedal("") || !IsValidScenarioMedal("gold") || IsValidScenarioMedal("platinum") {
		t.Fatal("unexpected medal validation")
	}

	for _, ok := range []string{
		ScenarioObjNetWorthUSD, ScenarioObjOwnBusinessEV, ScenarioObjTakePublicIPO,
		ScenarioObjCivicRung, ScenarioObjCitizenshipISO, ScenarioObjDynastyGen,
		ScenarioObjDegreeTier, ScenarioObjSurviveYear, ScenarioObjSurviveAge,
		ScenarioObjRealNWPreserve, ScenarioObjZeroCriminalHist,
	} {
		if !IsValidScenarioObjectiveKind(ok) {
			t.Fatalf("expected valid objective kind %s", ok)
		}
	}
	if IsValidScenarioObjectiveKind("bogus") {
		t.Fatal("expected invalid objective kind")
	}

	for _, fk := range []string{
		ScenarioFailDeathBeforeWin, ScenarioFailBankruptcy, ScenarioFailConviction,
		ScenarioFailIllicitAccepted, ScenarioFailEmigrated, ScenarioFailDeadlineYear,
	} {
		if !IsValidScenarioFailRuleKind(fk) {
			t.Fatalf("expected valid fail kind %s", fk)
		}
	}
	if IsValidScenarioFailRuleKind("bogus") {
		t.Fatal("expected invalid fail kind")
	}

	for _, sh := range []string{"", ShockEnergy, ShockCreditCrisis, ShockTradeWar, ShockSovereignHaircut, ShockHousingBoom, ShockHousingBust} {
		if !IsValidMacroShockKind(sh) {
			t.Fatalf("expected valid shock %s", sh)
		}
	}
	if IsValidMacroShockKind("alien_invasion") {
		t.Fatal("expected invalid shock")
	}

	presets := AllQuickStartPresets()
	if len(presets) != 4 {
		t.Fatalf("expected 4 quickstart presets, got %d", len(presets))
	}
	wantAges := map[string]int{
		QuickStartAge18: 18,
		QuickStartAge25: 25,
		QuickStartAge35: 35,
		QuickStartAge50: 50,
	}
	for _, p := range presets {
		if !IsValidQuickStartPreset(p) || NormalizeQuickStartPreset(" "+p+" ") != p {
			t.Fatalf("preset normalization failed for %q", p)
		}
		if QuickStartStartingAge(p) != wantAges[p] {
			t.Fatalf("preset %s age = %d, want %d", p, QuickStartStartingAge(p), wantAges[p])
		}
	}
	if !IsValidQuickStartPreset("") || IsValidQuickStartPreset("age99_invalid") || QuickStartStartingAge("bad") != 0 {
		t.Fatal("invalid quickstart preset checks failed")
	}

	ss := AddUniqueString(nil, "b")
	ss = AddUniqueString(ss, "a")
	ss = AddUniqueString(ss, "a")
	ss = AddUniqueString(ss, "")
	if len(ss) != 2 || ss[0] != "a" || ss[1] != "b" {
		t.Fatalf("AddUniqueString unexpected: %v", ss)
	}
}

func TestFindOrCreateScenarioStateAndTaxProjectionParity(t *testing.T) {
	reg := kernel.NewComponentRegistry()
	if err := RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	res := []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.92},
	}
	ws := kernel.NewWorldState(42, kernel.DefaultMonthlyCalendar(), res, 1, 2, 3)

	if _, _, ok := FindScenarioState(ws, reg); ok {
		t.Fatal("expected no scenario state initially")
	}
	ent, sc := FindOrCreateScenarioState(ws, reg)
	if ent == nil || sc.ScenarioID != "" {
		t.Fatalf("unexpected created scenario entity: %+v %+v", ent, sc)
	}
	sc.ScenarioID = "refugee_to_founder"
	sc.Status = ScenarioStatusActive
	if err := kernel.SetComponent(ent, reg, CompScenario, sc); err != nil {
		t.Fatalf("SetComponent: %v", err)
	}
	_, got, ok := FindScenarioState(ws, reg)
	if !ok || got.ScenarioID != "refugee_to_founder" {
		t.Fatalf("FindScenarioState mismatch: ok=%v got=%+v", ok, got)
	}

	// Build USA + DEU + ARE entities for income/CGT tax projection parity test.
	usTreas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "us_t", Alive: true})
	deTreas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "de_t", Alive: true})
	dePool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "de_h", Alive: true})
	aeTreas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "ae_t", Alive: true})

	usC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, DefID: "modern:country:usa", Alive: true})
	_ = kernel.SetComponent(usC, reg, CompCountry, CountryComponent{
		ISO3: "USA", Currency: "usd", IncomeTaxRate: 0.28, CapGainsTaxRate: 0.20, CPIIndex: 1.0, TreasuryID: usTreas.ID,
	})
	deC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, DefID: "modern:country:deu", Alive: true})
	_ = kernel.SetComponent(deC, reg, CompCountry, CountryComponent{
		ISO3: "DEU", Currency: "eur", IncomeTaxRate: 0.35, CapGainsTaxRate: 0.26, EqCGTExemptMonths: 0, PropCGTExemptMonths: 120, CPIIndex: 1.0, TreasuryID: deTreas.ID, HouseholdPoolID: dePool.ID,
	})
	aeC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, DefID: "modern:country:are", Alive: true})
	_ = kernel.SetComponent(aeC, reg, CompCountry, CountryComponent{
		ISO3: "ARE", Currency: "usd", IncomeTaxRate: 0.0, CapGainsTaxRate: 0.0, CPIIndex: 1.0, TreasuryID: aeTreas.ID,
	})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "p", Alive: true})
	pc := PersonComponent{
		CitizenshipCountryID:  usC.ID,
		ResidenceCountryID:    aeC.ID,
		TaxResidencyCountryID: aeC.ID,
		ReligionID:            string(ReligionCatholic),
	}
	_ = kernel.SetComponent(actor, reg, CompPerson, pc)
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 5_000_000, "test_mint")

	// Estimate vs live Withhold parity for US citizen in ARE earning $20,000/mo (> FEIE monthly cap).
	gross := kernel.Amount(2_000_000)
	est := EstimateIncomeTaxBreakdown(ws, reg, actor.ID, pc, "usd", gross, true, aeC.ID)
	liveNet := WithholdIncomeTaxForIncome(ws, reg, actor.ID, pc, "usd", gross, true, aeC.ID)
	if liveNet != est.NetLocal {
		t.Fatalf("tax parity mismatch: liveNet=%d est.NetLocal=%d bd=%+v", liveNet, est.NetLocal, est)
	}
	if est.HostPITLocal != 0 || est.USResidualLocal <= 0 {
		t.Fatalf("expected 0 ARE PIT + positive US CBT residual, got %+v", est)
	}

	// CGT breakdown for US citizen in ARE vs DEU property 10y holding exemption.
	aeCC, _, _ := kernel.GetComponent[CountryComponent](aeC, reg, CompCountry)
	cgtAE := EstimateCapitalGainsTaxBreakdown(ws, reg, pc, aeCC, 1_000_000, 24, false, false)
	if cgtAE.HostTaxLocal != 0 || cgtAE.USResidualLocal != 200_000 {
		t.Fatalf("expected US CBT 20%% CGT residual in ARE, got %+v", cgtAE)
	}
	deCC, _, _ := kernel.GetComponent[CountryComponent](deC, reg, CompCountry)
	pcDE := PersonComponent{CitizenshipCountryID: deC.ID, ResidenceCountryID: deC.ID, TaxResidencyCountryID: deC.ID}
	cgtDEProp := EstimateCapitalGainsTaxBreakdown(ws, reg, pcDE, deCC, 1_000_000, 120, true, false)
	if !cgtDEProp.HostExempt || cgtDEProp.TotalTaxLocal != 0 {
		t.Fatalf("expected DEU 10y property exemption, got %+v", cgtDEProp)
	}
}
