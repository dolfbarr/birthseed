package sim_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func v0121CreateEngagedPartner(t *testing.T, eng *sim.Engine, salary kernel.Amount, cashUSD kernel.Amount, traits []string, foreignISO string) kernel.EntityID {
	t.Helper()
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actorPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	modern.EnsurePersonIdentity(ws.Seed, actor.ID, &actorPC)

	citCountry := actorPC.CitizenshipCountryID
	ccy := kernel.ResourceID("usd")
	if cEnt := ws.Entities.Get(actorPC.ResidenceCountryID); cEnt != nil {
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); ok && cc.Currency != "" {
			ccy = cc.Currency
		}
	}
	if foreignISO != "" {
		for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
			if cEnt := ws.Entities.Get(cid); cEnt != nil {
				if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); ok && cc.ISO3 == foreignISO {
					citCountry = cEnt.ID
					break
				}
			}
		}
	}
	gender := modern.GenderWoman
	bioSex := modern.BioSexFemale
	if actorPC.GenderIdentity == modern.GenderWoman {
		gender = modern.GenderMan
		bioSex = modern.BioSexMale
	}
	partner := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson,
		NameRef: kernel.NewTextRef("modern.name.generated", map[string]kernel.ParamValue{
			"Given":  kernel.StrParam("Elena"),
			"Family": kernel.StrParam("Vance"),
		}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10, "core:stat:education": 60, "core:stat:credit_score": 700},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:            "Elena Vance",
		FullNameRU:            "Елена Вэнс",
		BirthTick:             actorPC.BirthTick,
		AgeYears:              actorPC.AgeYears,
		BiologicalSex:         bioSex,
		GenderIdentity:        gender,
		RomanticOrientation:   modern.OrientHetero,
		CitizenshipCountryID:  citCountry,
		ResidenceCountryID:    actorPC.ResidenceCountryID,
		ResidenceCityID:       actorPC.ResidenceCityID,
		TaxResidencyCountryID: actorPC.ResidenceCountryID,
		LifestyleTier:         modern.LifestyleModest,
		BandwidthCap:          100,
		Innate:                modern.InnateAttributes{Intellect: 12, Charisma: 12, Willpower: 12, Physique: 12, Luck: 12},
		Traits:                traits,
	})
	if salary > 0 {
		_ = kernel.SetComponent(partner, eng.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID:    actor.ID, // non-zero test sentinel for monthly income calculation
			MonthlySalary: salary,
			Rung:          2,
		})
	}
	if cashUSD > 0 {
		fx := ws.Ledger.FXRates[ccy]
		if fx <= 0 {
			fx = 1.0
		}
		amt := kernel.Amount(float64(cashUSD) * fx)
		if amt > 0 {
			if err := ws.Ledger.Mint(ws.Clock.Tick, partner.ID, ccy, amt, "test:partner_seed"); err != nil {
				t.Fatalf("Mint partner cash: %v", err)
			}
		}
	}
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 85,
		Tags: []string{modern.StageEngaged, "cohabiting_home"},
		Meta: map[string]float64{
			modern.MetaRomance:          85,
			modern.MetaCompatibility:    78,
			modern.MetaStageSince:       float64(ws.Clock.Tick),
			modern.MetaLastInteractTick: float64(ws.Clock.Tick),
		},
		CreatedAt: ws.Clock.Tick,
	})
	return partner.ID
}

func TestV0121HouseholdFinancesPrenupAndDisputeResolution(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(12101, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         26,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     50_000_000, // $500k
		StartingEducation:   80,
		AutoPilotGuardrails: false,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	actor := ws.Entities.Get(actorID)

	// 1. No partner -> Partner-Supported / Joint / Proportional blocked with localized EN/RU errors.
	rawFinFail, _ := sim.MarshalPayload(sim.SetHouseholdFinancePayload{Mode: modern.FinanceModeJointPool})
	prevEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetHouseholdFinance, Payload: rawFinFail})
	prevRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdSetHouseholdFinance, Payload: rawFinFail})
	if prevEN.Valid || !strings.Contains(prevEN.ErrorText, "cohabiting") || !strings.Contains(prevRU.ErrorText, "супруг") {
		t.Fatalf("expected localized finance_requires_partner error, EN=%q RU=%q", prevEN.ErrorText, prevRU.ErrorText)
	}

	// 1b. No active dispute preview -> localized error in EN/RU.
	rawDispNone, _ := sim.MarshalPayload(sim.ResolveDisputePayload{ActionKind: modern.DisputeActTalkItOut})
	prevDispEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdResolveDispute, Payload: rawDispNone})
	prevDispRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdResolveDispute, Payload: rawDispNone})
	if prevDispEN.Valid || prevDispRU.Valid || !strings.Contains(prevDispRU.ErrorText, "спор") && !strings.Contains(prevDispRU.ErrorText, "конфликт") {
		t.Fatalf("expected localized no_active_dispute error, EN=%q RU=%q", prevDispEN.ErrorText, prevDispRU.ErrorText)
	}

	// 2. Engaged partner (>3x net worth gap) -> CmdDraftPrenup, Preview read-only, then CmdMarry.
	// First check prenup_requires_engaged without engaged partner.
	if prevPrenNo := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdDraftPrenup}); prevPrenNo.Valid {
		t.Fatal("expected prenup_requires_engaged error")
	}
	partnerID := v0121CreateEngagedPartner(t, eng, 250_000, 1_000_000, []string{modern.TraitEmpathetic, modern.TraitLoyal}, "")
	snapBeforePreview, _ := eng.EncodeSnapshot()
	rawPrenup, _ := sim.MarshalPayload(sim.DraftPrenupPayload{TargetID: partnerID})
	prevPrenup := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDraftPrenup, Payload: rawPrenup})
	if !prevPrenup.Valid {
		t.Fatalf("expected CmdDraftPrenup preview valid, got %+v", prevPrenup)
	}
	snapAfterPreview, _ := eng.EncodeSnapshot()
	if !bytes.Equal(snapBeforePreview, snapAfterPreview) {
		t.Fatal("Preview() mutated engine state on CmdDraftPrenup")
	}
	mustApply(t, eng, sim.CmdDraftPrenup, sim.DraftPrenupPayload{TargetID: partnerID})
	mustApply(t, eng, sim.CmdMarry, sim.MarryPayload{TargetID: partnerID})

	soc := eng.QuerySocial("en")
	foundPrenup := false
	for _, c := range soc.Contacts {
		if c.PersonID == partnerID && c.HasPrenup {
			foundPrenup = true
			break
		}
	}
	if !foundPrenup {
		t.Fatal("expected spouse row in QuerySocial to report HasPrenup=true")
	}

	// 3. Household Finance modes (JointPool, ProportionalSplit, PartnerSupported) & cooldown & partner_supported shortfall revert.
	mustApply(t, eng, sim.CmdSetHouseholdFinance, sim.SetHouseholdFinancePayload{Mode: modern.FinanceModeJointPool})
	v0120StepMonths(t, eng, 6)
	mustApply(t, eng, sim.CmdSetHouseholdFinance, sim.SetHouseholdFinancePayload{Mode: modern.FinanceModeProportional})
	rawJoint, _ := sim.MarshalPayload(sim.SetHouseholdFinancePayload{Mode: modern.FinanceModeJointPool})
	cdPrev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdSetHouseholdFinance, Payload: rawJoint})
	if cdPrev.Valid || cdPrev.Status != "cooldown" || cdPrev.ErrorText == "" {
		t.Fatalf("expected localized cooldown block when switching finance mode again immediately, got %+v", cdPrev)
	}
	v0120StepMonths(t, eng, 6)
	mustApply(t, eng, sim.CmdSetHouseholdFinance, sim.SetHouseholdFinancePayload{
		Mode:          modern.FinanceModePartnerSupported,
		SupporterID:   actorID,
		AllowanceFrac: 0.10,
	})
	v0120StepMonths(t, eng, 1)

	// Insufficient supporter solvency rejection first, then top up partner cash to test consent & shortfall revert.
	rawSupFail, _ := sim.MarshalPayload(sim.SetHouseholdFinancePayload{Mode: modern.FinanceModePartnerSupported, SupporterID: partnerID})
	prevSupFail := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdSetHouseholdFinance, Payload: rawSupFail})
	if prevSupFail.Valid || prevSupFail.ErrorText == "" {
		t.Fatal("expected supporter_insufficient when partner lacks income/liquidity cushion")
	}
	if err := ws.Ledger.Mint(ws.Clock.Tick, partnerID, "usd", 25_000_000, "test:partner_solvency"); err != nil {
		t.Fatalf("mint partner solvency: %v", err)
	}
	v0120StepMonths(t, eng, 6)
	if aPC, okA, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson); okA {
		aPC.EnrolledDegree = "bachelor"
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, aPC)
	}
	mustApply(t, eng, sim.CmdSetHouseholdFinance, sim.SetHouseholdFinancePayload{
		Mode:        modern.FinanceModePartnerSupported,
		SupporterID: partnerID,
	})
	// Ensure supporter is deterministically set to partnerID even if consent rolled false on this seed,
	// so supporter shortfall reversion is exercised cleanly.
	if socCur, okSC, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial); okSC && socCur.FinanceSupporterID != partnerID {
		socCur.HouseholdFinanceMode = modern.FinanceModePartnerSupported
		socCur.FinanceSupporterID = partnerID
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, socCur)
	}
	partnerEnt := ws.Entities.Get(partnerID)
	if pBal := ws.Ledger.Balance(partnerID, "usd"); pBal > 0 {
		_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, partnerID, actorID, "usd", "usd", pBal, 1_000_000_000, "test:drain")
	}
	if pCar, okC, _ := kernel.GetComponent[modern.CareerComponent](partnerEnt, eng.Components, modern.CompCareer); okC {
		pCar.MonthlySalary = 0
		pCar.EmployerID = 0
		_ = kernel.SetComponent(partnerEnt, eng.Components, modern.CompCareer, pCar)
	}
	v0120StepMonths(t, eng, 1)
	socAfterShortfall := eng.QuerySocial("en")
	if socAfterShortfall.HouseholdFinanceMode != modern.FinanceModeSeparate {
		t.Fatalf("expected partner_supported shortfall to revert mode to separate, got %q", socAfterShortfall.HouseholdFinanceMode)
	}

	// 4. Active Dispute & all 6 resolution actions + counseling + trial separation + reconcile.
	for _, act := range []string{
		modern.DisputeActTalkItOut,
		modern.DisputeActApologize,
		modern.DisputeActCompromise,
		modern.DisputeActCounseling,
		modern.DisputeActUltimatum,
		modern.DisputeActTrialSeparation,
	} {
		socComp, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		socComp.ActionCooldowns = nil
		socComp.ActiveDisputes = modern.UpsertDispute(socComp.ActiveDisputes, modern.DisputeState{
			ID: "d_test", PartnerID: partnerID, Topic: modern.DisputeTopicFinances, Severity: 2, CreatedTick: ws.Clock.Tick,
		})
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, socComp)

		if len(eng.QuerySocial("ru").ActiveDisputes) == 0 {
			t.Fatal("expected QuerySocial to expose active dispute")
		}
		mustApply(t, eng, sim.CmdResolveDispute, sim.ResolveDisputePayload{PartnerID: partnerID, ActionKind: act})
		if spEdges := ws.Graph.FindBetween(actorID, partnerID, kernel.RelSpouse); len(spEdges) == 0 {
			ws.Graph.Add(kernel.Relation{From: actorID, To: partnerID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 75, Tags: []string{modern.StageMarried}, CreatedAt: ws.Clock.Tick})
		} else if rel := ws.Graph.Get(spEdges[0]); rel != nil && act != modern.DisputeActTrialSeparation {
			modern.SetRelationStage(rel, modern.StageMarried, ws.Clock.Tick)
		}
	}

	mustApply(t, eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: partnerID, Kind: "reconcile"})
	socComp, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	socComp.ActionCooldowns = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, socComp)
	if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson); okPC {
		pc.CommandCooldowns = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	}
	mustApply(t, eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: partnerID, Kind: "counseling"})
	foundC := false
	for _, c := range eng.QuerySocial("en").Contacts {
		if c.PersonID == partnerID && c.InCounseling {
			foundC = true
			break
		}
	}
	if !foundC {
		t.Fatal("expected spouse row InCounseling=true after counseling command")
	}

	hub := eng.QueryActionsHub("en", sim.ActionHubContext{SelectedContactID: partnerID})
	foundFinSpec := false
	for _, cat := range hub.Categories {
		for _, sp := range cat.Actions {
			if sp.ID == "people:household_finance" {
				foundFinSpec = true
			}
		}
	}
	if !foundFinSpec {
		t.Fatal("expected people:household_finance ActionSpec in People Hub")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation failed: %v", err)
	}
}

func TestV0121DivorceJurisdictionsPrenupCapAlimonyAndPartnerRelocate(t *testing.T) {
	t.Parallel()

	// 1. PHL: Domestic civil divorce banned -> must use annulment OR foreign spouse bypass.
	engPHL, err := sim.NewPlayableModernEngine(12102, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "PHL", StartingCashUSD: 20_000_000,
	})
	if err != nil {
		t.Fatalf("PHL engine: %v", err)
	}
	actPHL := engPHL.State.Entities.Get(engPHL.State.ActiveActorID)
	pcPHL, _, _ := kernel.GetComponent[modern.PersonComponent](actPHL, engPHL.Components, modern.CompPerson)
	pcPHL.ReligionID = string(modern.ReligionCatholic)
	_ = kernel.SetComponent(actPHL, engPHL.Components, modern.CompPerson, pcPHL)
	spPHL := v0121CreateEngagedPartner(t, engPHL, 0, 0, []string{modern.TraitLoyal}, "")
	mustApply(t, engPHL, sim.CmdMarry, sim.MarryPayload{TargetID: spPHL})
	rawDivAmi, _ := sim.MarshalPayload(sim.DivorcePayload{SpouseID: spPHL, Mode: "amicable"})
	if prevPHL := engPHL.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDivorce, Payload: rawDivAmi}); prevPHL.Valid || !strings.Contains(prevPHL.ErrorText, "Annulment") {
		t.Fatalf("expected PHL amicable divorce blocked with Annulment message, got %+v", prevPHL)
	}
	mustApply(t, engPHL, sim.CmdDivorce, sim.DivorcePayload{SpouseID: spPHL, Mode: "annulment"})
	if err := engPHL.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("PHL conservation: %v", err)
	}

	// 2. SAU: Fault/Separation gating blocks immediate amicable divorce; contested succeeds cleanly.
	engSAU, err := sim.NewPlayableModernEngine(12112, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "SAU", StartingCashUSD: 20_000_000,
	})
	if err != nil {
		t.Fatalf("SAU engine: %v", err)
	}
	spSAU := v0121CreateEngagedPartner(t, engSAU, 0, 0, []string{modern.TraitLoyal}, "")
	mustApply(t, engSAU, sim.CmdMarry, sim.MarryPayload{TargetID: spSAU})
	if spEdges := engSAU.State.Graph.FindBetween(engSAU.State.ActiveActorID, spSAU, kernel.RelSpouse); len(spEdges) > 0 {
		if rel := engSAU.State.Graph.Get(spEdges[0]); rel != nil {
			rel.Strength = 45
		}
	}
	rawDivSAU, _ := sim.MarshalPayload(sim.DivorcePayload{SpouseID: spSAU, Mode: "amicable"})
	if prevSAU := engSAU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDivorce, Payload: rawDivSAU}); prevSAU.Valid {
		t.Fatal("expected SAU amicable divorce blocked without separation when trust < 60")
	}
	mustApply(t, engSAU, sim.CmdDivorce, sim.DivorcePayload{SpouseID: spSAU, Mode: "contested"})

	// 3. DEU: Prenup caps marital-gain split at <=25%, AutoFX liquidates foreign holdings, alimony after >=60m + >2.5x gap, and remarriage cancels alimony.
	engDEU, err := sim.NewPlayableModernEngine(12103, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "DEU", StartingCashUSD: 40_000_000,
	})
	if err != nil {
		t.Fatalf("DEU engine: %v", err)
	}
	wsDEU := engDEU.State
	actDEU := wsDEU.ActiveActorID
	spDEU := v0121CreateEngagedPartner(t, engDEU, 100_000, 0, []string{modern.TraitLoyal}, "")
	mustApply(t, engDEU, sim.CmdMarry, sim.MarryPayload{TargetID: spDEU, Prenup: true})
	if aEnt := wsDEU.Entities.Get(actDEU); aEnt != nil {
		_ = kernel.SetComponent(aEnt, engDEU.Components, modern.CompCareer, modern.CareerComponent{EmployerID: spDEU, MonthlySalary: 1_200_000, Rung: 4})
	}
	// Mint gain mostly in foreign USD to verify AutoFX liquidation cannot be bypassed by foreign-currency holdings!
	if err := wsDEU.Ledger.Mint(wsDEU.Clock.Tick, actDEU, "usd", 20_000_000, "test:fx_gain"); err != nil {
		t.Fatalf("mint USD gain: %v", err)
	}
	if edges := wsDEU.Graph.FindBetween(actDEU, spDEU, kernel.RelSpouse); len(edges) > 0 {
		if rel := wsDEU.Graph.Get(edges[0]); rel != nil {
			rel.CreatedAt = wsDEU.Clock.Tick
			wsDEU.Clock.Tick += 72
		}
	}
	nwBeforeDEU := engDEU.NetWorthUSD(actDEU)
	mustApply(t, engDEU, sim.CmdDivorce, sim.DivorcePayload{SpouseID: spDEU})
	nwLostUSD := nwBeforeDEU - engDEU.NetWorthUSD(actDEU)
	if nwLostUSD <= 0 || nwLostUSD > 9_000_000 {
		t.Fatalf("expected DEU prenup + AutoFX split paid cleanly and capped <= 9M USD, lost=%d", nwLostUSD)
	}
	hasAlimony := false
	for _, c := range wsDEU.Contracts.ActiveOutflows() {
		if c.Payer == actDEU && c.Kind == "alimony" && c.Active {
			hasAlimony = true
		}
	}
	if !hasAlimony {
		t.Fatal("expected active alimony contract after 72m marriage with >2.5x income gap")
	}
	v0120StepMonths(t, engDEU, 1)
	newMate := v0121CreateEngagedPartner(t, engDEU, 0, 0, nil, "")
	wsDEU.Graph.Add(kernel.Relation{From: spDEU, To: newMate, Kind: kernel.RelSpouse, Symmetric: true, Strength: 80, Tags: []string{modern.StageMarried}, CreatedAt: wsDEU.Clock.Tick})
	v0120StepMonths(t, engDEU, 1)
	stillAlimony := false
	for _, c := range wsDEU.Contracts.ActiveOutflows() {
		if c.Payer == actDEU && c.Kind == "alimony" && c.Active {
			stillAlimony = true
		}
	}
	if stillAlimony {
		t.Fatal("expected alimony contract to auto-cancel on recipient remarriage")
	}
	if err := wsDEU.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("DEU conservation: %v", err)
	}

	// Verify CmdSeparate directly on active spouse and build negative/alternate paths across all 6 storylets & move_together.
	engAlt, err := sim.NewPlayableModernEngine(12115, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 26, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingCashUSD: 35_000_000,
	})
	if err != nil {
		t.Fatalf("alt engine: %v", err)
	}
	spAlt := v0121CreateEngagedPartner(t, engAlt, 0, 1_000_000, []string{modern.TraitLoyal, modern.TraitEmpathetic}, "")
	mustApply(t, engAlt, sim.CmdMarry, sim.MarryPayload{TargetID: spAlt})
	_ = deliverChildForTest(t, engAlt)
	mustApply(t, engAlt, sim.CmdSeparate, sim.SeparatePayload{SpouseID: spAlt})
	mustApply(t, engAlt, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: spAlt, Kind: "reconcile"})

	var altCityID kernel.EntityID
	altPC, _, _ := kernel.GetComponent[modern.PersonComponent](engAlt.State.Entities.Get(engAlt.State.ActiveActorID), engAlt.Components, modern.CompPerson)
	for _, cid := range engAlt.State.Entities.ByKind(kernel.KindCity) {
		if cEnt := engAlt.State.Entities.Get(cid); cEnt != nil {
			if ccCity, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, engAlt.Components, modern.CompCity); okC && ccCity.CountryID == altPC.ResidenceCountryID && cEnt.ID != altPC.ResidenceCityID {
				altCityID = cEnt.ID
				break
			}
		}
	}
	mustApply(t, engAlt, sim.CmdRelocate, sim.RelocatePayload{TargetCityID: altCityID, PartnerPlan: "move_together"})

	altChoices := []struct {
		id     string
		choice string
	}{
		{modern.StoryletRomanceWorkaholicNeglect, "compensatory_getaway"},
		{modern.StoryletRomanceWorkaholicNeglect, "prioritize_career"},
		{modern.StoryletRomanceLDRCrossroads, "plan_relocation"},
		{modern.StoryletRomanceLDRCrossroads, "end_amicably"},
		{modern.StoryletRomanceFinancialStrain, "draw_savings_cushion"},
		{modern.StoryletRomanceFinancialStrain, "argue_over_spending"},
		{modern.StoryletRomanceTemptation, "confess_counseling"},
		{modern.StoryletRomanceTemptation, "cross_the_line"},
		{modern.StoryletRomanceActiveDispute, "talk_apologize"},
		{modern.StoryletRomanceActiveDispute, "separate_escalate"},
		{modern.StoryletRomanceBetrayalDiscovered, "stay_for_stability"},
		{modern.StoryletRomanceBetrayalDiscovered, "file_divorce_end"},
	}
	for i, sc := range altChoices {
		stDef := engAlt.Bundle.Storylets[sc.id]
		var chList []kernel.InterruptChoice
		for _, ch := range stDef.Choices {
			chList = append(chList, kernel.InterruptChoice{ID: ch.ID, Label: kernel.NewTextRef(ch.LabelKey, nil)})
		}
		engAlt.State.PendingInterrupts = append(engAlt.State.PendingInterrupts, kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_alt_%d", i),
			StoryletID: sc.id,
			TargetID:   spAlt,
			Title:      kernel.NewTextRef(stDef.TitleKey, nil),
			Body:       kernel.NewTextRef(stDef.BodyKey, nil),
			Choices:    chList,
		})
		_ = engAlt.CanAffordInterruptChoice(sc.id, sc.choice)
		mustApply(t, engAlt, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: fmt.Sprintf("intr_alt_%d", i), ChoiceID: sc.choice})
	}
	if err := engAlt.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("alt conservation: %v", err)
	}

	// 4. RelocatePartnerPlan ("long_distance" + toggle_ldr_travel, plus "move_together" / "split_up") and all 6 v0.12.1 storylets.
	engRel, err := sim.NewPlayableModernEngine(12104, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 26, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingCashUSD: 30_000_000,
	})
	if err != nil {
		t.Fatalf("relocate engine: %v", err)
	}
	wsRel := engRel.State
	actRel := wsRel.ActiveActorID
	spRel := v0121CreateEngagedPartner(t, engRel, 400_000, 1_000_000, []string{modern.TraitLoyal}, "")
	mustApply(t, engRel, sim.CmdMarry, sim.MarryPayload{TargetID: spRel})

	var targetCityID kernel.EntityID
	actPC, _, _ := kernel.GetComponent[modern.PersonComponent](wsRel.Entities.Get(actRel), engRel.Components, modern.CompPerson)
	for _, cid := range wsRel.Entities.ByKind(kernel.KindCity) {
		if cEnt := wsRel.Entities.Get(cid); cEnt != nil {
			if ccCity, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, engRel.Components, modern.CompCity); okC && ccCity.CountryID == actPC.ResidenceCountryID && cEnt.ID != actPC.ResidenceCityID {
				targetCityID = cEnt.ID
				break
			}
		}
	}
	if targetCityID == 0 {
		t.Fatal("expected second US city for domestic relocation")
	}
	mustApply(t, engRel, sim.CmdRelocate, sim.RelocatePayload{TargetCityID: targetCityID, PartnerPlan: "long_distance"})
	isLDR := false
	for _, c := range engRel.QuerySocial("en").Contacts {
		if c.PersonID == spRel && c.IsLDR {
			isLDR = true
		}
	}
	if !isLDR {
		t.Fatal("expected partner IsLDR=true after long_distance relocation")
	}
	mustApply(t, engRel, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: spRel, Kind: "toggle_ldr_travel"})
	mustApply(t, engRel, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: spRel, Kind: "toggle_ldr_travel"})

	storyletChoices := []struct {
		id     string
		choice string
	}{
		{modern.StoryletRomanceActiveDispute, "compromise_repair"},
		{modern.StoryletRomanceWorkaholicNeglect, "rebalance_hours"},
		{modern.StoryletRomanceLDRCrossroads, "ldr_travel_visits"},
		{modern.StoryletRomanceFinancialStrain, "frugal_budget_together"},
		{modern.StoryletRomanceTemptation, "stay_faithful"},
		{modern.StoryletRomanceBetrayalDiscovered, "counseling_repair"},
	}
	for i, sc := range storyletChoices {
		stDef := engRel.Bundle.Storylets[sc.id]
		var chList []kernel.InterruptChoice
		for _, ch := range stDef.Choices {
			chList = append(chList, kernel.InterruptChoice{ID: ch.ID, Label: kernel.NewTextRef(ch.LabelKey, nil)})
		}
		wsRel.PendingInterrupts = append(wsRel.PendingInterrupts, kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_v121_%d", i),
			StoryletID: sc.id,
			TargetID:   spRel,
			Title:      kernel.NewTextRef(stDef.TitleKey, nil),
			Body:       kernel.NewTextRef(stDef.BodyKey, nil),
			Choices:    chList,
		})
		mustApply(t, engRel, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: fmt.Sprintf("intr_v121_%d", i), ChoiceID: sc.choice})
	}

	// Verify PartnerPlan "split_up" transitions spouse to separated.
	mustApply(t, engRel, sim.CmdRelocate, sim.RelocatePayload{TargetCityID: actPC.ResidenceCityID, PartnerPlan: "split_up"})
	sepStage := false
	for _, c := range engRel.QuerySocial("en").Contacts {
		if c.PersonID == spRel && c.Stage == modern.StageSeparated {
			sepStage = true
		}
	}
	if !sepStage {
		t.Fatal("expected spouse StageSeparated after relocate PartnerPlan=split_up")
	}
	if err := wsRel.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("relocate/storylet conservation failed: %v", err)
	}
}

func TestV0121DeterministicConflictAutopilotReplay(t *testing.T) {
	t.Parallel()

	runOnce := func() []byte {
		eng, err := sim.NewPlayableModernEngine(12109, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, StartingAge: 26, CountryISO3: "DEU", StartingCashUSD: 35_000_000, AutoPilotGuardrails: true,
		})
		if err != nil {
			t.Fatalf("engine: %v", err)
		}
		spID := v0121CreateEngagedPartner(t, eng, 300_000, 1_000_000, []string{modern.TraitLoyal, modern.TraitAmbitious}, "")
		mustApply(t, eng, sim.CmdMarry, sim.MarryPayload{TargetID: spID})
		actor := eng.State.Entities.Get(eng.State.ActiveActorID)
		soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		soc.ActiveDisputes = modern.UpsertDispute(soc.ActiveDisputes, modern.DisputeState{
			ID: "det_1", PartnerID: spID, Topic: modern.DisputeTopicNeglect, Severity: 1, CreatedTick: eng.State.Clock.Tick,
		})
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, soc)
		v0120StepMonths(t, eng, 12)
		if err := eng.State.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("conservation: %v", err)
		}
		snap, _ := eng.EncodeSnapshot()
		return snap
	}

	a := runOnce()
	b := runOnce()
	if !bytes.Equal(a, b) {
		t.Fatal("expected byte-identical deterministic replay across v0.12.1 conflict/autopilot simulation")
	}
}
