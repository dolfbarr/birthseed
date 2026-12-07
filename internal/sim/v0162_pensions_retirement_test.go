package sim_test

import (
	"math"
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func TestV0162RetirementCommandsRetireCashflowAndErrors(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(16201, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 35, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 5_000_000, StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	// Give actor an active firm job for employer match + payroll pension cashflow test.
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(ws.Clock.Tick, firm.ID, cc.Currency, 50_000_000, "payroll")
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm.ID, Kind: kernel.RelEmployedBy, CreatedAt: ws.Clock.Tick})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		CareerDefID: "engineer", SectorID: "tech", EmployerID: firm.ID, EmployerCountryID: pc.ResidenceCountryID,
		EmployerCityID: pc.ResidenceCityID, MonthlySalary: 1_000_000, Currency: cc.Currency,
	})

	// Check QueryCashflow shows payroll pension_contrib while employed.
	cfWork := eng.QueryCashflow("en")
	hasPenContrib := false
	for _, row := range cfWork.TaxAndStatutory {
		if row.Key == "pension_contrib" && row.AmountLocal > 0 {
			hasPenContrib = true
		}
	}
	if !hasPenContrib {
		t.Fatalf("expected QueryCashflow TaxAndStatutory to include pension_contrib while employed: %+v", cfWork.TaxAndStatutory)
	}

	// 1. Contribute $10,000 (1_000_000) to USA 401k/IRA: expects 4% employer match (+$400) + EET tax rebate at cc.IncomeTaxRate.
	rv := eng.QueryRetirement("en")
	if !rv.HasWrapper || rv.WrapperKey != "modern.ret.usa_401k_ira" || rv.AnnualCapLocal != 3_200_000 {
		t.Fatalf("unexpected USA QueryRetirement: %+v", rv)
	}
	rvRU := eng.QueryRetirement("ru")
	if rvRU.WrapperName == "" || rvRU.WrapperName == rv.WrapperName {
		t.Fatalf("expected localized RU WrapperName, got en=%q ru=%q", rv.WrapperName, rvRU.WrapperName)
	}
	contribRaw, _ := sim.MarshalPayload(sim.ContributeRetirementPayload{Amount: 1_000_000})
	contribEnv := kernel.CommandEnvelope{Type: sim.CmdContributeRetirement, Payload: contribRaw}
	prev := eng.Preview("en", contribEnv)
	if !prev.Valid || len(prev.GuaranteedDeltas) != 4 {
		t.Fatalf("expected valid contribute preview with 4 deltas (cash, ret bal, match, rebate), got %+v", prev)
	}
	cashBefore := ws.Ledger.Balance(actor.ID, cc.Currency)
	if _, err := eng.Apply(contribEnv); err != nil {
		t.Fatalf("CmdContributeRetirement: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation post-contrib: %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pcAfter.RetirementAccounts) != 1 || pcAfter.RetirementAccounts[0].Balance != 1_040_000 {
		t.Fatalf("expected 401k balance 1_040_000 ($10k + $400 match), got %+v", pcAfter.RetirementAccounts)
	}
	wantRebate, _ := kernel.MulDiv(1_000_000, int64(math.Round(cc.IncomeTaxRate*10_000)), 10_000)
	if gotCash := ws.Ledger.Balance(actor.ID, cc.Currency) - cashBefore; gotCash != -1_000_000+wantRebate {
		t.Fatalf("expected net cash delta %d after EET rebate (rate %.2f), got %d", -1_000_000+wantRebate, cc.IncomeTaxRate, gotCash)
	}

	// Check over-cap, negative, and under-18 localized errors in RU & Actions Hub entrypoint.
	overRaw, _ := sim.MarshalPayload(sim.ContributeRetirementPayload{Amount: 3_000_000})
	overPrev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdContributeRetirement, Payload: overRaw})
	if overPrev.Valid {
		t.Fatal("expected annual cap overflow to block contribution")
	}
	assertRUErrorTranslated(t, overPrev.ErrorText)

	zeroRaw, _ := sim.MarshalPayload(sim.ContributeRetirementPayload{Amount: 0})
	assertRUErrorTranslated(t, eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdContributeRetirement, Payload: zeroRaw}).ErrorText)

	hugeRaw, _ := sim.MarshalPayload(sim.WithdrawRetirementPayload{CountryISO3: "USA", Amount: 99_000_000})
	assertRUErrorTranslated(t, eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdWithdrawRetirement, Payload: hugeRaw}).ErrorText)
	assertRUErrorTranslated(t, eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdWithdrawRetirement, Payload: zeroRaw}).ErrorText)

	hub := eng.QueryActionsHub("en", sim.ActionHubContext{})
	hasRetAction := false
	for _, cat := range hub.Categories {
		for _, it := range cat.Actions {
			if it.IntentID == "retirement" {
				hasRetAction = true
			}
		}
	}
	if !hasRetAction {
		t.Fatal("expected money:retirement intent inside Actions Hub")
	}

	// 2. Early withdrawal at age 35 (< 60): 10% penalty + full cc.IncomeTaxRate EET tax.
	wRaw, _ := sim.MarshalPayload(sim.WithdrawRetirementPayload{CountryISO3: "USA", Amount: 100_000})
	wEnv := kernel.CommandEnvelope{Type: sim.CmdWithdrawRetirement, Payload: wRaw}
	wPrev := eng.Preview("en", wEnv)
	if !wPrev.Valid || len(wPrev.GuaranteedDeltas) != 4 {
		t.Fatalf("expected early withdraw preview with penalty & tax deltas, got %+v", wPrev)
	}
	cashPreW := ws.Ledger.Balance(actor.ID, cc.Currency)
	if _, err := eng.Apply(wEnv); err != nil {
		t.Fatalf("CmdWithdrawRetirement early: %v", err)
	}
	taxEarly, _ := kernel.MulDiv(100_000, int64(math.Round(cc.IncomeTaxRate*10_000)), 10_000)
	wantEarlyNet := 100_000 - 10_000 - taxEarly
	if delta := ws.Ledger.Balance(actor.ID, cc.Currency) - cashPreW; delta != wantEarlyNet {
		t.Fatalf("expected net early withdrawal payout %d, got %d", wantEarlyNet, delta)
	}

	// 3. Age >= 60 withdrawal has 0 penalty and reduced 0.65x retiree EET bracket.
	pcOld, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcOld.AgeYears = 67
	pcOld.BirthTick = ws.Clock.Tick - 67*12
	pcOld.PensionContribMonthsByISO = map[string]int{"USA": 420}
	pcOld.PensionAvgRealWageByISO = map[string]kernel.Amount{"USA": 800_000}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcOld)

	cashPreOldW := ws.Ledger.Balance(actor.ID, cc.Currency)
	if _, err := eng.Apply(wEnv); err != nil {
		t.Fatalf("CmdWithdrawRetirement senior: %v", err)
	}
	taxSenior, _ := kernel.MulDiv(100_000, int64(math.Round(cc.IncomeTaxRate*0.65*10_000)), 10_000)
	wantSeniorNet := 100_000 - taxSenior
	if delta := ws.Ledger.Balance(actor.ID, cc.Currency) - cashPreOldW; delta != wantSeniorNet {
		t.Fatalf("expected senior withdrawal net %d, got %d", wantSeniorNet, delta)
	}

	// 4. Retire at 67 -> Plan previews state_pension delta, Execute sets RetiredAtAge & enables QueryCashflow state_pension.
	retEnv := kernel.CommandEnvelope{Type: sim.CmdRetire}
	retPrev := eng.Preview("en", retEnv)
	if !retPrev.Valid || len(retPrev.GuaranteedDeltas) < 2 {
		t.Fatalf("expected CmdRetire preview to include state_pension delta, got %+v", retPrev)
	}
	if _, err := eng.Apply(retEnv); err != nil {
		t.Fatalf("CmdRetire: %v", err)
	}
	chRet := eng.QueryCharacter("en")
	if !chRet.HasRetirementInfo || chRet.StatePensionText == "" || chRet.MonthlyPassiveIncomeLocal <= 0 {
		t.Fatalf("expected CharacterView StatePensionText & MonthlyPassiveIncomeLocal populated, got %+v", chRet)
	}
	cfRet := eng.QueryCashflow("ru")
	hasStatePenCF := false
	for _, row := range cfRet.PassiveIncome {
		if row.Key == "state_pension" && row.AmountLocal > 0 {
			hasStatePenCF = true
		}
	}
	if !hasStatePenCF {
		t.Fatalf("expected QueryCashflow PassiveIncome to include state_pension when retired: %+v", cfRet.PassiveIncome)
	}
	if _, err := eng.Advance(1); err != nil {
		t.Fatalf("Advance tick post-retire: %v", err)
	}
	mdRU, err := eng.ExportDossierMarkdown("ru")
	if err != nil || !strings.Contains(mdRU, "Госпенсия") || !strings.Contains(mdRU, "Пенсионные счета") {
		t.Fatalf("expected ExportDossierMarkdown RU to include Госпенсия and Пенсионные счета, err=%v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation final: %v", err)
	}
}

func TestV0162TURStateMatchSGPWithdrawAndAutopilotRetirement(t *testing.T) {
	t.Parallel()

	// TUR BES 30% state match even when unemployed + over-cash block.
	turEng, err := sim.NewPlayableModernEngine(16204, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 32, CountryISO3: "TUR", CityDefID: "modern:city:istanbul",
		StartingCashUSD: 2_000_000,
	})
	if err != nil {
		t.Fatalf("turEng: %v", err)
	}
	trRaw, _ := sim.MarshalPayload(sim.ContributeRetirementPayload{Amount: 500_000})
	if _, err := turEng.Apply(kernel.CommandEnvelope{Type: sim.CmdContributeRetirement, Payload: trRaw}); err != nil {
		t.Fatalf("TUR state match contribute: %v", err)
	}
	tActor := turEng.State.Entities.Get(turEng.State.ActiveActorID)
	tPC, _, _ := kernel.GetComponent[modern.PersonComponent](tActor, turEng.Components, modern.CompPerson)
	if len(tPC.RetirementAccounts) != 1 || tPC.RetirementAccounts[0].Balance != 650_000 {
		t.Fatalf("expected TUR BES 30%% state match -> 650_000 balance, got %+v", tPC.RetirementAccounts)
	}
	hugeInRaw, _ := sim.MarshalPayload(sim.ContributeRetirementPayload{Amount: 2_000_000_000})
	assertRUErrorTranslated(t, turEng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdContributeRetirement, Payload: hugeInRaw}).ErrorText)

	// SGP TEE 0% tax withdrawal post UnlockAge + Autopilot retirement contribution & drawdown.
	sgpEng, err := sim.NewPlayableModernEngine(16205, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 60, CountryISO3: "SGP", CityDefID: "modern:city:singapore",
		StartingCashUSD: 8_000_000,
	})
	if err != nil {
		t.Fatalf("sgpEng: %v", err)
	}
	sPC, _, _ := kernel.GetComponent[modern.PersonComponent](sgpEng.State.Entities.Get(sgpEng.State.ActiveActorID), sgpEng.Components, modern.CompPerson)
	sPC.Autopilot = modern.AutopilotState{Enabled: true, Preset: modern.AutopilotPresetBalanced}
	_ = kernel.SetComponent(sgpEng.State.Entities.Get(sgpEng.State.ActiveActorID), sgpEng.Components, modern.CompPerson, sPC)

	sgRaw, _ := sim.MarshalPayload(sim.ContributeRetirementPayload{Amount: 200_000})
	if _, err := sgpEng.Apply(kernel.CommandEnvelope{Type: sim.CmdContributeRetirement, Payload: sgRaw}); err != nil {
		t.Fatalf("SGP CPF contribute: %v", err)
	}
	sgW, _ := sim.MarshalPayload(sim.WithdrawRetirementPayload{Amount: 50_000})
	sCashBefore := sgpEng.State.Ledger.Balance(sgpEng.State.ActiveActorID, "sgd")
	if _, err := sgpEng.Apply(kernel.CommandEnvelope{Type: sim.CmdWithdrawRetirement, Payload: sgW}); err != nil {
		t.Fatalf("SGP CPF withdraw: %v", err)
	}
	if sgpEng.State.Ledger.Balance(sgpEng.State.ActiveActorID, "sgd")-sCashBefore != 50_000 {
		t.Fatalf("expected SGP TEE 0%% withdrawal tax at age 60")
	}
	if _, err := sgpEng.Advance(6); err != nil {
		t.Fatalf("Autopilot Advance: %v", err)
	}
	if err := sgpEng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation SGP autopilot: %v", err)
	}
}

func TestV0162EdgeBranchesAREZeroingAndAutopilotDrawdown(t *testing.T) {
	t.Parallel()

	// 1. PAYG-only country (ARE) blocks CmdContributeRetirement; Age < 18 blocks contribution; empty account blocks withdrawal.
	areEng, err := sim.NewPlayableModernEngine(16206, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "ARE", CityDefID: "modern:city:dubai",
		StartingCashUSD: 2_000_000,
	})
	if err != nil {
		t.Fatalf("areEng: %v", err)
	}
	areRaw, _ := sim.MarshalPayload(sim.ContributeRetirementPayload{Amount: 50_000})
	assertRUErrorTranslated(t, areEng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdContributeRetirement, Payload: areRaw}).ErrorText)
	assertRUErrorTranslated(t, areEng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdWithdrawRetirement, Payload: areRaw}).ErrorText)
	if rvARE := areEng.QueryRetirement("ru"); rvARE.HasWrapper || len(rvARE.Accounts) != 0 {
		t.Fatalf("expected ARE HasWrapper=false, got %+v", rvARE)
	}

	// Age < 18 block.
	youngEng, err := sim.NewPlayableModernEngine(16207, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 16, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 500_000,
	})
	if err != nil {
		t.Fatalf("youngEng: %v", err)
	}
	assertRUErrorTranslated(t, youngEng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdContributeRetirement, Payload: areRaw}).ErrorText)

	// 2. Full withdrawal of non-residence foreign account removes zeroed entry + Autopilot retiree drawdown when cash runway < 6m.
	eng, err := sim.NewPlayableModernEngine(16208, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 67, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 50_000,
	})
	if err != nil {
		t.Fatalf("eng: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	capPool := modern.FindCapitalMarketsPoolID(ws)
	_ = ws.Ledger.Mint(ws.Clock.Tick, capPool, "usd", 10_000_000, "ret_seed")
	_ = ws.Ledger.Mint(ws.Clock.Tick, capPool, "eur", 1_000_000, "ret_seed_eur")
	pc.Retired = true
	pc.RetiredAtAge = 67
	pc.PensionClaimAge = 67
	pc.Autopilot = modern.AutopilotState{Enabled: true, Preset: modern.AutopilotPresetBalanced}
	pc.RetirementAccounts = []modern.RetirementAccount{
		{CountryISO3: "DEU", WrapperKey: "modern.ret.deu_riester", Currency: "eur", TaxTreatment: modern.RetirementTaxEET, Balance: 200_000, CostBasis: 150_000, UnlockAge: 62, EarlyPenaltyRate: 0.10},
		{CountryISO3: "USA", WrapperKey: "modern.ret.usa_401k_ira", Currency: "usd", TaxTreatment: modern.RetirementTaxEET, Balance: 8_000_000, CostBasis: 6_000_000, UnlockAge: 60, EarlyPenaltyRate: 0.10},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	wFullDEU, _ := sim.MarshalPayload(sim.WithdrawRetirementPayload{CountryISO3: "DEU", Amount: 200_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdWithdrawRetirement, Payload: wFullDEU}); err != nil {
		t.Fatalf("withdraw full DEU: %v", err)
	}
	pcPostW, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pcPostW.RetirementAccounts) != 1 || pcPostW.RetirementAccounts[0].CountryISO3 != "USA" {
		t.Fatalf("expected zeroed foreign DEU account removed leaving USA only, got %+v", pcPostW.RetirementAccounts)
	}
	for _, ccy := range []kernel.ResourceID{"usd", "eur"} {
		if b := ws.Ledger.Balance(actor.ID, ccy); b > 1_000 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, capPool, ccy, b, "test_drain_low_runway", true)
		}
	}
	if _, err := eng.Advance(6); err != nil {
		t.Fatalf("Advance retired autopilot drawdown: %v", err)
	}
	pcPostAuto, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pcPostAuto.RetirementAccounts) == 0 || pcPostAuto.RetirementAccounts[0].Balance >= 8_000_000 {
		t.Fatalf("expected Autopilot retiree drawdown on low cash runway, got %+v", pcPostAuto.RetirementAccounts)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestV0162SuccessionLiquidatesRetirementAndSnapshotMigration(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(16202, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 68, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 2_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	capPoolID := modern.FindCapitalMarketsPoolID(ws)
	if capPoolID == 0 {
		t.Fatal("missing capital_markets pool")
	}

	// Fund retirement balance directly via SFC transfer into CapPool.
	_ = ws.Ledger.Mint(ws.Clock.Tick, capPoolID, "eur", 10_000_000, "test_seed")
	pc.RetirementAccounts = []modern.RetirementAccount{
		{CountryISO3: "DEU", WrapperKey: "modern.ret.deu_riester", Currency: "eur", TaxTreatment: modern.RetirementTaxEET, Balance: 5_000_000, UnlockAge: 62},
	}
	pc.Retired = true
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Spawn adult heir child and run CmdPassToHeir on death.
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, BirthTick: ws.Clock.Tick - 360, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 95})
	ws.Graph.Add(kernel.Relation{From: child.ID, To: actor.ID, Kind: kernel.RelParent, Strength: 95})
	actor.Alive = false

	passRaw, _ := sim.MarshalPayload(sim.PassToHeirPayload{HeirID: child.ID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdPassToHeir, Payload: passRaw}); err != nil {
		t.Fatalf("CmdPassToHeir: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation post-succession: %v", err)
	}
	// Heir should have inherited liquidated EUR retirement balance (less DEU estate/probate).
	if heirEUR := ws.Ledger.Balance(child.ID, "eur"); heirEUR < 3_500_000 {
		t.Fatalf("expected heir to receive liquidated DEU retirement proceeds (>= 3.5M EUR minor), got %d", heirEUR)
	}
	oldPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(oldPC.RetirementAccounts) != 0 {
		t.Fatalf("expected predecessor RetirementAccounts cleared on succession, got %+v", oldPC.RetirementAccounts)
	}

	// Test pre-v0.16.2 snapshot migration hydrating CountryComponent & SimLODCountry pension fields.
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
	cc.StatRetireAge = 0
	cc.WrapperArch = ""
	_ = kernel.SetComponent(ccEnt, eng.Components, modern.CompCountry, cc)
	rawSnap, err := kernel.EncodeSnapshot(ws, kernel.SnapshotMeta{
		SimVersion: "0.16.1", PackSimHash: eng.Bundle.SimPackHash(),
	}, eng.Components)
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	eng2, err := sim.NewPlayableModernEngine(16203, kernel.CadenceMonthly, sim.LaunchOptions{Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc"})
	if err != nil {
		t.Fatalf("eng2: %v", err)
	}
	if _, err := eng2.LoadSnapshot(rawSnap); err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	ccLoaded, _, _ := kernel.GetComponent[modern.CountryComponent](eng2.State.Entities.Get(ccEnt.ID), eng2.Components, modern.CompCountry)
	if !modern.HasHydratedPension(ccLoaded) || ccLoaded.StatRetireAge != 67 || ccLoaded.WrapperArch != modern.WrapperVoluntaryTaxDeferred {
		t.Fatalf("expected DEU pension hydrated on load from v0.16.1 snapshot, got %+v", ccLoaded)
	}
}
