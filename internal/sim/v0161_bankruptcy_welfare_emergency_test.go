package sim_test

import (
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func assertRUErrorTranslated(t *testing.T, errText string) {
	t.Helper()
	if errText == "" {
		t.Fatal("expected non-empty error text")
	}
	if strings.Contains(errText, "Действие сейчас недоступно:") {
		t.Fatalf("expected dedicated RU translation, fell back to generic prefix: %q", errText)
	}
}

func TestV0161SurvivalCommandsWelfareBankruptcyAndEmergencyHousing(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(16101, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "SWE", CityDefID: "modern:city:stockholm",
		StartingCashUSD: 0, StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Drain starting cash if any, give living local parent, and set up recent involuntary layoff + emergency housing.
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
	if bal := ws.Ledger.Balance(actor.ID, cc.Currency); bal > 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal, "test_drain", true)
	}
	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parent, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 58, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 40})

	pc.HousingMode = modern.HousingEmergency
	pc.EmergencyHousingMonths = 2
	pc.LastLayoffTick = ws.Clock.Tick
	pc.LastLayoffSalaryLocal = 450_000
	pc.LastLayoffInvoluntary = true
	pc.CitizenshipISO3s = []string{"SWE"}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// 1. Apply for Unemployment Insurance (immediate month-1 payout + QueryHUD + QueryCashflow).
	uiRaw, _ := sim.MarshalPayload(sim.ApplyWelfarePayload{Program: modern.WelfareProgramUnemployment})
	uiEnv := kernel.CommandEnvelope{Type: sim.CmdApplyWelfare, Payload: uiRaw}
	uiPrev := eng.Preview("en", uiEnv)
	if !uiPrev.Valid || len(uiPrev.GuaranteedDeltas) != 2 {
		t.Fatalf("expected valid UI preview with 2 deltas, got %+v", uiPrev)
	}
	cashBefore := ws.Ledger.Balance(actor.ID, cc.Currency)
	if _, err := eng.Apply(uiEnv); err != nil {
		t.Fatalf("apply_welfare UI: %v", err)
	}
	cashAfterUI := ws.Ledger.Balance(actor.ID, cc.Currency)
	if cashAfterUI <= cashBefore {
		t.Fatalf("expected immediate month-1 UI payout: before=%d after=%d", cashBefore, cashAfterUI)
	}
	if !eng.QueryHUD("en", "").WelfareActive || !eng.QueryHUD("en", "").EmergencyHousing {
		t.Fatalf("expected HUD WelfareActive and EmergencyHousing badges, got %+v", eng.QueryHUD("en", ""))
	}
	if eng.QueryHUD("ru", "").HousingModeText != "Экстренное жильё" {
		t.Fatalf("expected RU HousingEmergency mode label, got %q", eng.QueryHUD("ru", "").HousingModeText)
	}
	cf := eng.QueryCashflow("en")
	hasWelfareCF := false
	for _, row := range cf.ActiveIncome {
		if row.Key == "welfare_benefit" && row.AmountLocal > 0 {
			hasWelfareCF = true
		}
	}
	if !hasWelfareCF {
		t.Fatalf("expected welfare_benefit cashflow line, got %+v", cf.ActiveIncome)
	}

	// Duplicate enrollment blocked cleanly in RU.
	dupPrev := eng.Preview("ru", uiEnv)
	if dupPrev.Valid {
		t.Fatal("expected duplicate UI welfare enrollment blocked")
	}
	assertRUErrorTranslated(t, dupPrev.ErrorText)

	// 2. Day Labor: instant cash + stress/health + 1-month cooldown.
	dlRaw, _ := sim.MarshalPayload(sim.DayLaborPayload{})
	dlEnv := kernel.CommandEnvelope{Type: sim.CmdDayLabor, Payload: dlRaw}
	dlPrev := eng.Preview("en", dlEnv)
	if !dlPrev.Valid || len(dlPrev.GuaranteedDeltas) != 3 {
		t.Fatalf("expected valid day_labor preview, got %+v", dlPrev)
	}
	if _, err := eng.Apply(dlEnv); err != nil {
		t.Fatalf("day_labor: %v", err)
	}
	if ws.Ledger.Balance(actor.ID, cc.Currency) <= cashAfterUI {
		t.Fatal("expected day_labor cash increase")
	}
	dlCooldown := eng.Preview("ru", dlEnv)
	if dlCooldown.Valid {
		t.Fatal("expected day_labor 1-month cooldown")
	}
	assertRUErrorTranslated(t, dlCooldown.ErrorText)

	// 3. RequestFamilyShelter exits HousingEmergency -> HousingParents + grants EarnedResilientSurvivor.
	shRaw, _ := sim.MarshalPayload(sim.RequestFamilyShelterPayload{})
	shEnv := kernel.CommandEnvelope{Type: sim.CmdRequestFamilyShelter, Payload: shRaw}
	if !eng.Preview("en", shEnv).Valid {
		t.Fatalf("expected valid request_family_shelter preview: %s", eng.Preview("en", shEnv).ErrorText)
	}
	if _, err := eng.Apply(shEnv); err != nil {
		t.Fatalf("request_family_shelter: %v", err)
	}
	pcAfterShelter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcAfterShelter.HousingMode != modern.HousingParents || !slices.Contains(pcAfterShelter.EarnedTraits, modern.EarnedResilientSurvivor) {
		t.Fatalf("expected HousingParents + EarnedResilientSurvivor, got mode=%q earned=%v", pcAfterShelter.HousingMode, pcAfterShelter.EarnedTraits)
	}

	// Verify ActionsHub includes all survival & welfare actions.
	hub := eng.QueryActionsHub("en", sim.ActionHubContext{})
	var actionIDs []string
	for _, cat := range hub.Categories {
		for _, a := range cat.Actions {
			actionIDs = append(actionIDs, a.ID)
		}
	}
	for _, wantID := range []string{"survival:apply_welfare_ui", "survival:apply_welfare_aid", "survival:day_labor", "survival:request_family_shelter", "survival:file_bankruptcy"} {
		if !slices.Contains(actionIDs, wantID) {
			t.Fatalf("expected %q in ActionsHub", wantID)
		}
	}
}

func TestV0161VoluntaryBankruptcyLocksGarnishmentOutreachAndMigration(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(16102, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 32, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 2_000_000, StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	// Attach high credit-line debt + active job so garnishment & bankruptcy locks show up cleanly.
	clLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	clCon := ws.Contracts.Add(kernel.Contract{
		Kind: "credit_line", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt,
		Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 100_000, ArrearsAmount: 500_000, Active: true,
	})
	_ = kernel.SetComponent(clLoan, eng.Components, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindCreditLine, Currency: cc.Currency, ContractID: clCon.ID, RemainingPrincipal: 25_000_000, CreditLimit: 30_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: clLoan.ID, Kind: kernel.RelOwes})

	// Add non-dischargeable student loan + high-salary job to inspect cashflow garnishment line.
	ws.Contracts.Add(kernel.Contract{
		Kind: "student_loan_standard", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt,
		Payer: actor.ID, Payee: cc.TreasuryID, Resource: cc.Currency, Amount: 40_000, Active: true,
	})
	ws.Contracts.RebuildIndexes()
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, cc.Currency, 50_000_000, "firm")
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		CareerDefID: "swe_senior", SectorID: "tech", EmployerID: firm.ID, EmployerCountryID: pc.ResidenceCountryID,
		MonthlySalary: 1_500_000, Currency: cc.Currency,
	})

	chBefore := eng.QueryCharacter("en")
	if !chBefore.CanFileBankruptcy {
		t.Fatalf("expected CanFileBankruptcy=true on $250k credit line debt")
	}

	bkRaw, _ := sim.MarshalPayload(sim.FileBankruptcyPayload{})
	bkEnv := kernel.CommandEnvelope{Type: sim.CmdFileBankruptcy, Payload: bkRaw}
	if !eng.Preview("en", bkEnv).Valid {
		t.Fatalf("expected valid file_bankruptcy preview: %s", eng.Preview("en", bkEnv).ErrorText)
	}
	if _, err := eng.Apply(bkEnv); err != nil {
		t.Fatalf("file_bankruptcy apply: %v", err)
	}

	// Verify bankruptcy locks on credit line, auto loan, and luxury lease in RU.
	drawRaw, _ := sim.MarshalPayload(sim.DrawCreditLinePayload{Amount: 50_000})
	drawPrev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdDrawCreditLine, Payload: drawRaw})
	if drawPrev.Valid {
		t.Fatal("expected DrawCreditLine blocked while bankrupt")
	}
	assertRUErrorTranslated(t, drawPrev.ErrorText)

	autoRaw, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "commuter_car", FinanceAutoLoan: true})
	autoPrev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: autoRaw})
	if autoPrev.Valid {
		t.Fatal("expected FinanceAutoLoan blocked while bankrupt")
	}
	assertRUErrorTranslated(t, autoPrev.ErrorText)

	luxRaw, _ := sim.MarshalPayload(sim.ChangeHousingPayload{Mode: modern.HousingRent, Tier: modern.TierPenthouse})
	luxPrev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdChangeHousing, Payload: luxRaw})
	if luxPrev.Valid {
		t.Fatal("expected luxury lease blocked while bankrupt")
	}
	assertRUErrorTranslated(t, luxPrev.ErrorText)

	// Verify QueryCashflow displays Bankruptcy Wage Garnishment.
	cf := eng.QueryCashflow("en")
	hasGarnish := false
	for _, line := range cf.TaxAndStatutory {
		if line.Key == "bankruptcy_garnishment" && line.AmountLocal > 0 {
			hasGarnish = true
		}
	}
	if !hasGarnish {
		t.Fatalf("expected bankruptcy_garnishment in Cashflow TaxAndStatutory, got %+v", cf.TaxAndStatutory)
	}

	// Test emergency_outreach_rescue choice caseworker plan enrolls basic_aid & boosts HP.
	ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
		ID: "intr_rescue", StoryletID: "emergency_outreach_rescue", Tick: ws.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "accept_caseworker_plan"}},
	})
	pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcNow.HousingMode = modern.HousingEmergency
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
	actor.BaseStats["core:stat:health"] = 18
	resRaw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr_rescue", ChoiceID: "accept_caseworker_plan"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: resRaw}); err != nil {
		t.Fatalf("resolve emergency_outreach_rescue: %v", err)
	}
	if actor.BaseStats["core:stat:health"] < 23 {
		t.Fatalf("expected outreach rescue health boost, got %.1f", actor.BaseStats["core:stat:health"])
	}

	// Exiting HousingEmergency via CmdChangeHousing to HousingRoommates grants EarnedResilientSurvivor.
	if bal := ws.Ledger.Balance(actor.ID, cc.Currency); bal < 1_000_000 {
		_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, cc.Currency, 1_000_000, "recover_deposit")
	}
	exitRaw, _ := sim.MarshalPayload(sim.ChangeHousingPayload{Mode: modern.HousingRoommates})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdChangeHousing, Payload: exitRaw}); err != nil {
		t.Fatalf("exit emergency via roommates: %v", err)
	}
	pcExit, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcExit.HousingMode != modern.HousingRoommates || !slices.Contains(pcExit.EarnedTraits, modern.EarnedResilientSurvivor) {
		t.Fatalf("expected HousingRoommates + EarnedResilientSurvivor after exit, got %+v", pcExit)
	}

	// Test pre-v0.16.1 save migration hydrating missing WelfareTier on CountryComponent & SimLOD.
	ccEnt = ws.Entities.Get(pcExit.ResidenceCountryID)
	cc, _, _ = kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
	cc.WelfareTier = ""
	_ = kernel.SetComponent(ccEnt, eng.Components, modern.CompCountry, cc)
	rawSnap, err := kernel.EncodeSnapshot(ws, kernel.SnapshotMeta{
		SimVersion: "0.16.0", PackSimHash: eng.Bundle.SimPackHash(),
	}, eng.Components)
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	eng2, err := sim.NewPlayableModernEngine(16103, kernel.CadenceMonthly, sim.LaunchOptions{Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc"})
	if err != nil {
		t.Fatalf("eng2: %v", err)
	}
	if _, err := eng2.LoadSnapshot(rawSnap); err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	ccLoaded, _, _ := kernel.GetComponent[modern.CountryComponent](eng2.State.Entities.Get(ccEnt.ID), eng2.Components, modern.CompCountry)
	if !modern.IsValidWelfareTier(ccLoaded.WelfareTier) {
		t.Fatalf("expected WelfareTier hydrated on load from 0.16.0 snapshot, got %q", ccLoaded.WelfareTier)
	}
}
