package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func TestV0161WelfareEmergencyHousingBankruptcyCrashShockAndAudit(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(1617, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "E", BaseFX: 0.90},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	capP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true, DefID: "modern:pool:capital_markets"})
	for _, id := range []kernel.EntityID{tr.ID, hh.ID, capP.ID} {
		_ = ws.Ledger.Mint(0, id, "usd", 500_000_000, "init")
	}

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	ctyComp := modern.CountryComponent{
		ISO3: "SWE", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 82, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
		WelfareTier: modern.WelfareStrongNordicEU,
	}
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, ctyComp)
	otherCty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(otherCty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 81, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: cty.ID, MedianFormalWage: 400_000, CostOfLivingMult: 1.0, RentIndex: 1.0, MonthlyDepthUSD: 10_000_000,
	})

	sys := household.New()
	bus := kernel.NewEventBus()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// 1. Emergency housing health decay halving below HP=25, floor >= 12, rep decay, outreach rescue at HP<=20, conditional CrisisAdaptation lock.
	homeless := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 19, "core:stat:stress": 30, "core:stat:reputation": 10, "core:stat:credit_score": 500,
	}})
	ws.ActiveActorID = homeless.ID
	_ = kernel.SetComponent(homeless, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, BirthTick: -360, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID,
		HousingMode: modern.HousingEmergency, CrisisAdaptation: 0.70, BandwidthCap: 100,
	})
	for m := 1; m <= 3; m++ {
		ws.Clock.Tick = kernel.Tick(m)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("emergency tick %d: %v", m, err)
		}
	}
	if homeless.BaseStats["core:stat:health"] < 12.0 {
		t.Fatalf("expected Emergency housing HP floor >= 12, got %.2f", homeless.BaseStats["core:stat:health"])
	}
	if homeless.BaseStats["core:stat:reputation"] >= 9.0 {
		t.Fatalf("expected reputation decay while in Emergency housing, got %.2f", homeless.BaseStats["core:stat:reputation"])
	}
	pcH, _, _ := kernel.GetComponent[modern.PersonComponent](homeless, reg, modern.CompPerson)
	if pcH.CrisisAdaptation < 0.69 {
		t.Fatalf("expected CrisisAdaptation NOT to decay during Emergency housing, got %.3f", pcH.CrisisAdaptation)
	}
	foundRescue := false
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == "emergency_outreach_rescue" {
			foundRescue = true
		}
	}
	if !foundRescue {
		t.Fatal("expected emergency_outreach_rescue interrupt queued when Emergency housing HP <= 20")
	}

	// 2. PeakNetWorth6mUSD crash shock + reset, plus unretained $0-cash audit ComplianceRisk escalation.
	investor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 85, "core:stat:stress": 10, "core:stat:reputation": 25, "core:stat:credit_score": 720,
	}})
	ws.ActiveActorID = investor.ID
	ws.PendingInterrupts = nil
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, reg, modern.CompMarket, modern.MarketComponent{Currency: "usd", Price: 1_000_000})
	ws.Graph.Add(kernel.Relation{
		From: investor.ID, To: mkt.ID, Kind: kernel.RelOwns,
		Meta: map[string]float64{"qty": 1000, "qty_millis": 1_000_000}, // $10M equity, $0 cash
	})
	_ = kernel.SetComponent(investor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 35, BirthTick: -420, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID,
		HousingMode: modern.HousingRoommates, PeakNetWorth6mUSD: 1_000_000_000, ComplianceRisk: 10,
	})
	// Drop stock value 60% -> NW falls to $4M (<= 50% of $10M peak) -> crash shock fires & resets peak to ~$4M.
	_ = kernel.SetComponent(mkt, reg, modern.CompMarket, modern.MarketComponent{Currency: "usd", Price: 400_000})
	ws.Clock.Tick = 10
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("crash tick: %v", err)
	}
	pcInv, _, _ := kernel.GetComponent[modern.PersonComponent](investor, reg, modern.CompPerson)
	if pcInv.LastNWCrashShockTick != 10 || pcInv.PeakNetWorth6mUSD > 410_000_000 || pcInv.CrisisAdaptation < 0.19 {
		t.Fatalf("unexpected crash shock/reset state: tick=%d peak=%d ca=%.2f", pcInv.LastNWCrashShockTick, pcInv.PeakNetWorth6mUSD, pcInv.CrisisAdaptation)
	}

	// Verify unretained $0-cash audit bumps ComplianceRisk by +8 across Tier-3 ($12M) equity checks.
	_ = kernel.SetComponent(mkt, reg, modern.CompMarket, modern.MarketComponent{Currency: "usd", Price: 1_200_000})
	ws.StoryletCooldowns["tax_audit_notice"] = 0
	auditFired := false
	for m := 0; m <= 400; m++ {
		ws.Clock.Tick = kernel.Tick(20 + m)
		beforeAudit := pcInv.AuditCount
		household.CheckCapitalVisibilityV0102(ctx, investor, &pcInv, ctyComp)
		if pcInv.AuditCount > beforeAudit {
			auditFired = true
			break
		}
	}
	if !auditFired || pcInv.ComplianceRisk < 18.0 {
		t.Fatalf("expected unretained $0-cash visibility audit with +8 ComplianceRisk escalation, fired=%v risk=%.2f", auditFired, pcInv.ComplianceRisk)
	}

	// 3. Welfare payout, salary phase-out >= 0.85x median wage, and foreign move termination.
	beneficiary := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 80}})
	ws.ActiveActorID = beneficiary.ID
	_ = kernel.SetComponent(beneficiary, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 29, BirthTick: -348, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID,
		HousingMode: modern.HousingRoommates, WelfareProgram: modern.WelfareProgramBasicAid,
		WelfareMonthsLeft: 6, WelfareMonthlyLocal: 120_000, WelfareCurrency: "usd", WelfareCountryID: cty.ID,
	})
	_ = ws.Ledger.Mint(ws.Clock.Tick, beneficiary.ID, "usd", 200_000, "roommate_cover")
	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("welfare tick: %v", err)
	}
	pcW, _, _ := kernel.GetComponent[modern.PersonComponent](beneficiary, reg, modern.CompPerson)
	if pcW.WelfareMonthsLeft != 5 || pcW.WelfareProgram != modern.WelfareProgramBasicAid {
		t.Fatalf("expected welfare paid and decremented to 5 months, got prog=%q left=%d", pcW.WelfareProgram, pcW.WelfareMonthsLeft)
	}
	// Moving country terminates welfare cleanly on next tick.
	pcW.ResidenceCountryID = otherCty.ID
	_ = kernel.SetComponent(beneficiary, reg, modern.CompPerson, pcW)
	ws.Clock.Tick++
	_ = sys.Tick(ctx)
	pcW, _, _ = kernel.GetComponent[modern.PersonComponent](beneficiary, reg, modern.CompPerson)
	if pcW.WelfareProgram != "" || pcW.WelfareMonthsLeft != 0 {
		t.Fatalf("expected welfare cleared after moving abroad, got prog=%q left=%d", pcW.WelfareProgram, pcW.WelfareMonthsLeft)
	}
	// Salary >= 0.85x median (340_000) phases out BasicAid cleanly.
	pcW.ResidenceCountryID = cty.ID
	pcW.WelfareProgram = modern.WelfareProgramBasicAid
	pcW.WelfareMonthsLeft = 4
	pcW.WelfareMonthlyLocal = 100_000
	pcW.WelfareCurrency = "usd"
	pcW.WelfareCountryID = cty.ID
	_ = kernel.SetComponent(beneficiary, reg, modern.CompPerson, pcW)
	_ = kernel.SetComponent(beneficiary, reg, modern.CompCareer, modern.CareerComponent{EmployerID: tr.ID, MonthlySalary: 350_000, Currency: "usd"})
	ws.Clock.Tick++
	_ = sys.Tick(ctx)
	pcW, _, _ = kernel.GetComponent[modern.PersonComponent](beneficiary, reg, modern.CompPerson)
	if pcW.WelfareProgram != "" {
		t.Fatalf("expected basic_aid phased out on >=0.85x median wage employment, got %q", pcW.WelfareProgram)
	}
	// Natural 1-month UI expiry + re-hire UI clear + currency redenomination rescaling of WelfareMonthlyLocal & LastLayoffSalaryLocal.
	pcW.WelfareProgram = modern.WelfareProgramUnemployment
	pcW.WelfareMonthsLeft = 1
	pcW.WelfareMonthlyLocal = 100_000
	pcW.WelfareCurrency = "usd"
	pcW.WelfareCountryID = cty.ID
	_ = kernel.SetComponent(beneficiary, reg, modern.CompPerson, pcW)
	_ = kernel.SetComponent(beneficiary, reg, modern.CompCareer, modern.CareerComponent{})
	ws.Clock.Tick++
	_ = sys.Tick(ctx)
	pcW, _, _ = kernel.GetComponent[modern.PersonComponent](beneficiary, reg, modern.CompPerson)
	if pcW.WelfareProgram != "" || pcW.WelfareMonthsLeft != 0 {
		t.Fatalf("expected natural UI expiry after last month, got prog=%q left=%d", pcW.WelfareProgram, pcW.WelfareMonthsLeft)
	}
	// Clear UI on hire.
	pcW.WelfareProgram = modern.WelfareProgramUnemployment
	pcW.WelfareMonthsLeft = 4
	pcW.WelfareMonthlyLocal = 200_000
	pcW.WelfareCurrency = "usd"
	pcW.WelfareCountryID = cty.ID
	pcW.LastLayoffSalaryLocal = 300_000
	_ = kernel.SetComponent(beneficiary, reg, modern.CompPerson, pcW)
	sys.Subscribe(bus)
	_ = ws.RedenominateAll("usd", 10)
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Tick: ws.Clock.Tick, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 10}})
	_ = bus.Drain(ctx)
	pcW, _, _ = kernel.GetComponent[modern.PersonComponent](beneficiary, reg, modern.CompPerson)
	if pcW.WelfareMonthlyLocal != 20_000 || pcW.LastLayoffSalaryLocal != 30_000 {
		t.Fatalf("expected redenomination scaling on welfare/layoff salary, got welfare=%d layoff=%d", pcW.WelfareMonthlyLocal, pcW.LastLayoffSalaryLocal)
	}
	_ = kernel.SetComponent(beneficiary, reg, modern.CompCareer, modern.CareerComponent{EmployerID: tr.ID, MonthlySalary: 100_000, Currency: "usd"})
	ws.Clock.Tick++
	_ = sys.Tick(ctx)
	pcW, _, _ = kernel.GetComponent[modern.PersonComponent](beneficiary, reg, modern.CompPerson)
	if pcW.WelfareProgram != "" {
		t.Fatalf("expected UI terminated on re-employment, got %q", pcW.WelfareProgram)
	}

	// 4. Destitute roommates adult enters HousingEmergency after grace shortfall AND DebtDistressStreak >= 3 triggers Deep Bankruptcy.
	debtor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 80, "core:stat:stress": 15, "core:stat:credit_score": 650,
	}})
	ws.ActiveActorID = debtor.ID
	_ = kernel.SetComponent(debtor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, BirthTick: -336, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID,
		HousingMode: modern.HousingRoommates, LifestyleTier: modern.LifestyleFrugal,
	})
	cl := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	clC := ws.Contracts.Add(kernel.Contract{
		Kind: "credit_line", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt,
		Payer: debtor.ID, Payee: hh.ID, Resource: "usd", Amount: 50_000, Active: true,
	})
	_ = kernel.SetComponent(cl, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindCreditLine, Currency: "usd", ContractID: clC.ID, RemainingPrincipal: 500_000,
	})
	ws.Graph.Add(kernel.Relation{From: debtor.ID, To: cl.ID, Kind: kernel.RelOwes})
	ws.Contracts.RebuildIndexes()
	for m := 1; m <= 4; m++ {
		ws.Clock.Tick++
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("destitute debtor tick %d: %v", m, err)
		}
	}
	pcMid, _, _ := kernel.GetComponent[modern.PersonComponent](debtor, reg, modern.CompPerson)
	if pcMid.HousingMode != modern.HousingRoommates || pcMid.BankruptcyCount == 0 {
		t.Fatalf("expected SWE 5-month eviction grace to hold through month 4 and bankruptcy to trigger, got %+v", pcMid)
	}
	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("destitute debtor tick 5: %v", err)
	}
	pcDeb, _, _ := kernel.GetComponent[modern.PersonComponent](debtor, reg, modern.CompPerson)
	if pcDeb.HousingMode != modern.HousingEmergency || pcDeb.BankruptcyCount == 0 || pcDeb.BankruptUntilTick <= ws.Clock.Tick {
		t.Fatalf("expected destitute roommates debtor in HousingEmergency + Deep Bankruptcy triggered after grace, got %+v", pcDeb)
	}
}
