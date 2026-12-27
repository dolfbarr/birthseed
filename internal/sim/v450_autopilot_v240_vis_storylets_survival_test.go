package sim

import (
	"encoding/json"
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func TestV450AutopilotV240VisibilityStoryletsAndSurvival(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(4585, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     28,
		StartingCashUSD: 2_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	ws.Clock.Tick = 24
	actor := ws.Entities.Get(ws.ActiveActorID)

	setPC := func(fn func(*modern.PersonComponent)) {
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		fn(&pc)
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	}

	// --- 1. autopilot_v240.go: runAutopilotChildhoodActivity + executeAutopilotV240Parity across all 7 branches ---
	var chron int
	// Childhood activity across intellect/willpower/charisma peaks.
	setPC(func(pc *modern.PersonComponent) {
		pc.AgeYears = 12
		pc.ChildhoodActivity = ""
		pc.Innate = modern.InnateAttributes{Physique: 8, Intellect: 12, Willpower: 14, Charisma: 16}
	})
	pcChild, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	eng.runAutopilotChildhoodActivity(modern.CharacterProfile{}, &pcChild, actor, &chron)

	// Retirement pursuit (wellness, board, memoir), estate will, self elder care, naturalization, FO, R&D/proxy fight, secrets counter-intel.
	actor.BaseStats["core:stat:reputation"] = 70
	actor.BaseStats["core:stat:stress"] = 10
	_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, kernel.ReserveCurrency, 2_000_000_000, "test:uhnw")
	setPC(func(pc *modern.PersonComponent) {
		pc.AgeYears = 74
		pc.Retired = true
		pc.RetirementPursuit = ""
		pc.SelfElderCareMode = ""
	})
	runV240 := func(prof modern.CharacterProfile) int {
		pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		exec := 0
		eng.executeAutopilotV240Parity(prof, actor, &pcNow, &exec, 3, &chron)
		return exec
	}
	// Guard: burnout stops immediately.
	if n := runV240(modern.CharacterProfile{ChronicBurnout: true}); n != 0 {
		t.Fatalf("burnout must skip v240 parity, got %d", n)
	}
	baseProf := modern.CharacterProfile{
		AgeYears: 74, Health: 85, Stress: 20, BurnoutGuardStress: 80,
		Preset: modern.AutopilotPresetAmbitious, RunwayMonths: 12, NetWorthUSD: 2_000_000_000,
		LiquidCashUSD: 500_000_000, ExcessLiquidityUSD: 100_000_000, BusinessCount: 1,
	}
	// Step 1: Retirement pursuit -> board; then clear & test cautious -> memoir and low health -> wellness.
	_ = runV240(baseProf)
	setPC(func(pc *modern.PersonComponent) { pc.RetirementPursuit = "" })
	pCaut := baseProf
	pCaut.Preset = modern.AutopilotPresetCautious
	_ = runV240(pCaut)
	setPC(func(pc *modern.PersonComponent) { pc.RetirementPursuit = "" })
	pLowH := baseProf
	pLowH.Health = 60
	_ = runV240(pLowH)
	// Step 2: Estate will (now RetirementPursuit is set so it falls through to step 2).
	_ = runV240(baseProf)
	// Step 3: Self elder care.
	_ = runV240(baseProf)
	// Step 5: Family office.
	_ = runV240(baseProf)
	// Step 6: Business R&D + proxy fight.
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
		PlayerOwned: true, Currency: kernel.ReserveCurrency, SectorID: "tech",
		MonthlyPayroll: 100_000, BoardPressure: 80, Headcount: 10,
	})
	_ = ws.Ledger.Mint(ws.Clock.Tick, biz.ID, kernel.ReserveCurrency, 2_000_000, "biz:cash")
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})
	_ = runV240(baseProf)
	// Step 7: Secrets counter-intel.
	secEnt, sc := modern.FindOrCreateSecretsStore(ws, eng.Components)
	modern.UpsertSecret(&sc, modern.SecretRecord{
		SubjectID: actor.ID, Kind: modern.SecretKindAccountingFraud, Severity: 80, EvidenceStrength: 70, CreatedTick: 5,
	})
	_ = kernel.SetComponent(secEnt, eng.Components, modern.CompSecrets, sc)
	_ = runV240(baseProf)

	// --- 2. ui_visibility.go: exercise all asset types, debt, spouse/partner/child, elder parent, abroad kin, secrets, classroom filter, seenPanels diff ---
	if (*Engine)(nil).QueryUIVisibility("standard").IsAdult {
		t.Fatal("nil engine UIVisibility must not be adult")
	}
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, eng.Components, modern.CompProperty, modern.PropertyComponent{
		PropertyClass: modern.PropClassLandAgri, PropertyTier: modern.TierSuburban,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})
	depItem := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(depItem, eng.Components, modern.CompDeposit, modern.DepositComponent{Principal: 100_000})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: depItem.ID, Kind: kernel.RelOwns})
	bondItem := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bondItem, eng.Components, modern.CompBond, modern.BondHoldingComponent{Principal: 100_000})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bondItem.ID, Kind: kernel.RelOwns})
	plainItem := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: plainItem.ID, Kind: kernel.RelOwns})
	loan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(loan, eng.Components, modern.CompLoan, modern.LoanComponent{RemainingPrincipal: 50_000})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: loan.ID, Kind: kernel.RelOwes})
	civilP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: civilP.ID, Kind: kernel.RelCivilPartner})
	elderP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(elderP, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 70, ResidenceCountryID: 99999})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: elderP.ID, Kind: kernel.RelParent})
	childE := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: childE.ID, Kind: kernel.RelChild})
	setPC(func(pc *modern.PersonComponent) {
		pc.AgeYears = 35
		pc.Retired = false
		pc.ActiveICLLoans = []modern.ActiveICLLoan{{RemainingPrincipal: 10_000}}
		pc.PendingStudentLoans = []modern.DeferredStudentLoan{{Principal: 10_000}}
		pc.PensionContribMonthsByISO = map[string]int{"USA": 12}
	})
	visStd := eng.QueryUIVisibilityWithSeen("standard", []string{PanelMoney, " "})
	visClass := eng.QueryUIVisibility("classroom")
	if !visStd.ShowHomestead || !visStd.ShowElderCare || !visStd.ShowSecrets || !visStd.ShowTotalDebt || !visStd.ShowJointBudget {
		t.Fatalf("QueryUIVisibility flags mismatch: %+v", visStd)
	}
	if !slices.Contains(visStd.UnlockedPanels, PanelPeopleCrime) || slices.Contains(visClass.UnlockedPanels, PanelPeopleCrime) {
		t.Fatal("classroom filter must hide PanelPeopleCrime")
	}
	if slices.Contains(visStd.NewUnlocks, PanelMoney) {
		t.Fatal("seen PanelMoney must not appear in NewUnlocks")
	}

	// --- 3. commands_storylets_v240.go: cost & resolver across all 3 bidirectional storylets ---
	relNPC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: relNPC.ID, Kind: kernel.RelSibling, Strength: 60})
	tctx := &kernel.TickContext{State: ws, Components: eng.Components}
	for _, st := range []struct {
		id      string
		choices []string
	}{
		{modern.StoryletNPCKinBailout, []string{"send_bailout", "offer_partial", "decline"}},
		{modern.StoryletNPCVentureInvite, []string{"coinvest_full", "advise_only", "decline"}},
		{modern.StoryletNPCReconciliation, []string{"host_dinner", "meet_coffee", "decline"}},
	} {
		intr := kernel.PendingInterrupt{StoryletID: st.id, TargetID: relNPC.ID, Amount: 200_000, Resource: kernel.ReserveCurrency}
		for _, ch := range st.choices {
			_, _, _ = eng.npcBidirectionalInterruptCostLocal(ws, intr, ch)
			eng.resolveNPCBidirectionalStoryletChoice(tctx, intr, ch)
		}
		// Also test TargetID==0 fallback to HouseholdPoolID.
		_, _, _ = eng.npcBidirectionalInterruptCostLocal(ws, kernel.PendingInterrupt{StoryletID: st.id, Amount: 100_000}, st.choices[0])
	}

	// --- 4. commands_survival.go: reconcileWelfareAndBankruptcyOnLoad, FileBankruptcy, ApplyWelfare, DayLabor, RequestFamilyShelter ---
	// Pre-0.16.1 load migration path.
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		if cEnt := ws.Entities.Get(cid); cEnt != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); ok {
				cc.WelfareTier = "invalid_tier"
				_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, cc)
				break
			}
		}
	}
	eng.reconcileWelfareAndBankruptcyOnLoad("0.15.0")

	// Use a fresh distressed engine for clean survival commands!
	sEng, err := NewPlayableModernEngine(4586, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     26,
		StartingCashUSD: 10_000,
	})
	if err != nil {
		t.Fatalf("sEng: %v", err)
	}
	sws := sEng.State
	sws.Clock.Tick = 10
	sActor := sws.Entities.Get(sws.ActiveActorID)
	setSPC := func(fn func(*modern.PersonComponent)) {
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](sActor, sEng.Components, modern.CompPerson)
		fn(&pc)
		_ = kernel.SetComponent(sActor, sEng.Components, modern.CompPerson, pc)
	}
	// adultSurvivalContext age<18 and incarcerated guards.
	setSPC(func(pc *modern.PersonComponent) { pc.AgeYears = 16 })
	if p := sEng.Preview("en", kernel.CommandEnvelope{Type: CmdDayLabor}); p.Valid || p.Status != wire.ActionStatusAgeLocked {
		t.Fatalf("underage day_labor preview = %+v", p)
	}
	setSPC(func(pc *modern.PersonComponent) { pc.AgeYears = 26; pc.LegalStatus = modern.LegalStatusIncarcerated })
	if p := sEng.Preview("en", kernel.CommandEnvelope{Type: CmdDayLabor}); p.Valid || p.Status != wire.ActionStatusBlocked {
		t.Fatalf("incarcerated day_labor preview = %+v", p)
	}
	setSPC(func(pc *modern.PersonComponent) { pc.LegalStatus = modern.LegalStatusClean })

	// DayLabor execute + cooldown.
	balDL := sws.Ledger.Balance(sActor.ID, kernel.ReserveCurrency)
	if _, err := sEng.Apply(kernel.CommandEnvelope{Type: CmdDayLabor}); err != nil {
		t.Fatalf("CmdDayLabor: %v", err)
	}
	if sws.Ledger.Balance(sActor.ID, kernel.ReserveCurrency) <= balDL {
		t.Fatal("CmdDayLabor must credit pay")
	}
	if p := sEng.Preview("en", kernel.CommandEnvelope{Type: CmdDayLabor}); p.Valid || p.Status != wire.ActionStatusCooldown {
		t.Fatalf("day_labor cooldown preview = %+v", p)
	}

	// ApplyWelfare: bad JSON, invalid program, UI prereq, UI execute, already enrolled completed, basic_aid execute.
	if _, err := sEng.Apply(kernel.CommandEnvelope{Type: CmdApplyWelfare, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad welfare JSON must fail")
	}
	badWelf, _ := MarshalPayload(ApplyWelfarePayload{Program: "invalid"})
	if _, err := sEng.Apply(kernel.CommandEnvelope{Type: CmdApplyWelfare, Payload: badWelf}); err == nil {
		t.Fatal("invalid welfare program must fail")
	}
	uiRaw, _ := MarshalPayload(ApplyWelfarePayload{Program: modern.WelfareProgramUnemployment})
	if p := sEng.Preview("en", kernel.CommandEnvelope{Type: CmdApplyWelfare, Payload: uiRaw}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("UI without layoff preview = %+v", p)
	}
	setSPC(func(pc *modern.PersonComponent) {
		pc.LastLayoffInvoluntary = true
		pc.LastLayoffSalaryLocal = 400_000
		pc.LastLayoffTick = sws.Clock.Tick - 1
	})
	if _, err := sEng.Apply(kernel.CommandEnvelope{Type: CmdApplyWelfare, Payload: uiRaw}); err != nil {
		t.Fatalf("ApplyWelfare UI: %v", err)
	}
	if p := sEng.Preview("en", kernel.CommandEnvelope{Type: CmdApplyWelfare, Payload: uiRaw}); p.Valid || p.Status != wire.ActionStatusCompleted {
		t.Fatalf("already enrolled UI preview = %+v", p)
	}
	// Basic aid.
	aidRaw, _ := MarshalPayload(ApplyWelfarePayload{Program: modern.WelfareProgramBasicAid})
	if _, err := sEng.Apply(kernel.CommandEnvelope{Type: CmdApplyWelfare, Payload: aidRaw}); err != nil {
		t.Fatalf("ApplyWelfare basic_aid: %v", err)
	}

	// FileBankruptcy: not insolvent prereq, insolvent execute, already bankrupt blocked.
	if p := sEng.Preview("en", kernel.CommandEnvelope{Type: CmdFileBankruptcy}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("non-insolvent bankruptcy preview = %+v", p)
	}
	// Add huge unsecured loan to trigger voluntary insolvency.
	badLoan := sws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(badLoan, sEng.Components, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindCreditLine, Currency: kernel.ReserveCurrency, RemainingPrincipal: 50_000_000,
	})
	sws.Graph.Add(kernel.Relation{From: sActor.ID, To: badLoan.ID, Kind: kernel.RelOwes})
	if _, err := sEng.Apply(kernel.CommandEnvelope{Type: CmdFileBankruptcy}); err != nil {
		t.Fatalf("CmdFileBankruptcy: %v", err)
	}
	if p := sEng.Preview("en", kernel.CommandEnvelope{Type: CmdFileBankruptcy}); p.Valid || p.Status != wire.ActionStatusBlocked {
		t.Fatalf("already bankrupt preview = %+v", p)
	}

	// RequestFamilyShelter: already with parents, housing distress prereq, missing parent prereq, happy path exiting emergency housing.
	setSPC(func(pc *modern.PersonComponent) { pc.HousingMode = modern.HousingParents })
	if p := sEng.Preview("en", kernel.CommandEnvelope{Type: CmdRequestFamilyShelter}); p.Valid || p.Status != wire.ActionStatusCompleted {
		t.Fatalf("already with parents preview = %+v", p)
	}
	setSPC(func(pc *modern.PersonComponent) { pc.HousingMode = modern.HousingRent })
	if p := sEng.Preview("en", kernel.CommandEnvelope{Type: CmdRequestFamilyShelter}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("non-distress shelter preview = %+v", p)
	}
	var actorCityID kernel.EntityID
	setSPC(func(pc *modern.PersonComponent) {
		pc.HousingMode = modern.HousingEmergency
		actorCityID = pc.ResidenceCityID
	})
	// Ensure a living local parent with strength >= 30 exists.
	locParent := sws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(locParent, sEng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 58, ResidenceCityID: actorCityID})
	sws.Graph.Add(kernel.Relation{From: sActor.ID, To: locParent.ID, Kind: kernel.RelParent, Strength: 75})
	if _, err := sEng.Apply(kernel.CommandEnvelope{Type: CmdRequestFamilyShelter}); err != nil {
		t.Fatalf("CmdRequestFamilyShelter: %v", err)
	}
	pcAfterSh, _, _ := kernel.GetComponent[modern.PersonComponent](sActor, sEng.Components, modern.CompPerson)
	if pcAfterSh.HousingMode != modern.HousingParents {
		t.Fatalf("expected HousingParents after shelter, got %q", pcAfterSh.HousingMode)
	}
}
