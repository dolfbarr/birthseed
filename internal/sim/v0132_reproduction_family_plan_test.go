package sim_test

import (
	"bytes"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV0132FamilyPlanCommandsStoryletsQueriesAndLawGates(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(13201, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 36, CountryISO3: "SWE", CityDefID: "world:city:swe_stockholm",
		StartingCashUSD: 60_000_000, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine SWE: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.BiologicalSex = modern.BioSexFemale
	pc.GenderIdentity = modern.GenderWoman
	pc.RomanticOrientation = modern.OrientHetero
	pc.TransitionState = modern.TransitionNone
	pc.ContraceptionStance = modern.ContraceptionBarrierPill
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 99, EmployerCountryID: pc.ResidenceCountryID, EmployerCityID: pc.ResidenceCityID,
		Currency: "sek", MonthlySalary: 4_000_000, Rung: 4, RemoteTier: modern.RemoteOnsite,
	})

	// 1. Toggle TTC requires partner first; after marriage Preview is read-only and CmdFamilyPlan toggles TTC on/off.
	rawTTC, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: "toggle_ttc"})
	if prevNoPartner := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: rawTTC}); prevNoPartner.Valid {
		t.Fatal("expected toggle_ttc blocked without partner")
	}
	partnerID := marryEligiblePartnerForTest(t, eng)

	snapBefore, _ := eng.EncodeSnapshot()
	prevTTC := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: rawTTC})
	if !prevTTC.Valid || prevTTC.Odds == nil || prevTTC.Odds.BaseRate <= 0 {
		t.Fatalf("expected valid toggle_ttc preview with monthly fertility odds, got %+v", prevTTC)
	}
	snapAfter, _ := eng.EncodeSnapshot()
	if !bytes.Equal(snapBefore, snapAfter) {
		t.Fatal("Preview(toggle_ttc) mutated world state")
	}

	mustApply(t, eng, sim.CmdFamilyPlan, sim.FamilyPlanPayload{Kind: "toggle_ttc", PartnerID: partnerID})
	pc1, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if !pc1.TryingToConceive || pc1.ContraceptionStance != modern.ContraceptionNone {
		t.Fatalf("expected TryingToConceive=true and contraception cleared, got %+v", pc1)
	}
	if prevDupHC := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdHaveChild}); prevDupHC.Valid {
		t.Fatal("expected CmdHaveChild blocked when TTC already active")
	}
	if prevDupHCRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdHaveChild}); prevDupHCRU.Valid || prevDupHCRU.ErrorText == "" {
		t.Fatalf("expected RU error on already TTC, got %+v", prevDupHCRU)
	}

	// Pause TTC via second toggle, verify FamilyPlanOverview & ActionsHub.
	mustApply(t, eng, sim.CmdFamilyPlan, sim.FamilyPlanPayload{Kind: "toggle_ttc", PartnerID: partnerID})
	pcPaused, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcPaused.TryingToConceive {
		t.Fatal("expected TryingToConceive paused after second toggle_ttc")
	}

	hub := eng.QueryActionsHub("en", sim.ActionHubContext{})
	var foundFP bool
	for _, cat := range hub.Categories {
		for _, a := range cat.Actions {
			if a.ID == "people:family_planning" && a.IntentID == "family_planning" {
				foundFP = true
			}
		}
	}
	if !foundFP {
		t.Fatal("expected people:family_planning in QueryActionsHub")
	}
	if ovEN := eng.QueryFamilyPlanOverview("en"); ovEN.PartnerID != partnerID || ovEN.MonthlyTTCOddsPct <= 0 {
		t.Fatalf("unexpected QueryFamilyPlanOverview EN: %+v", ovEN)
	}
	if ovRU := eng.QueryFamilyPlanOverview("ru"); ovRU.StatusSummaryText == "" || ovRU.IVFCostText == "" {
		t.Fatalf("unexpected QueryFamilyPlanOverview RU: %+v", ovRU)
	}

	// 2. Preserve fertility before transition, verify repeat blocked, and start IVF cycle -> pregnancy -> prenatal upgrade!
	mustApply(t, eng, sim.CmdFamilyPlan, sim.FamilyPlanPayload{Kind: "preserve_fertility"})
	rawPres, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: "preserve_fertility"})
	if prevPres2 := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: rawPres}); prevPres2.Valid {
		t.Fatal("expected preserve_fertility blocked once already preserved")
	}

	rawPrenatEmpty, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: "set_prenatal_prep", PrepTier: modern.PrenatalPrepStandard})
	if prevNP := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: rawPrenatEmpty}); prevNP.Valid {
		t.Fatal("expected set_prenatal_prep blocked when not pregnant")
	}

	mustApply(t, eng, sim.CmdFamilyPlan, sim.FamilyPlanPayload{
		Kind: "start_ivf", PartnerID: partnerID, UseDonorEgg: false, UseDonorSperm: true,
	})
	rawIVF, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: "start_ivf"})
	if prevIVFDup := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: rawIVF}); prevIVFDup.Valid {
		t.Fatal("expected start_ivf blocked when cycle already active")
	}
	if sv := eng.QuerySocial("en"); sv.ActiveIVFMonthsLeft != 3 {
		t.Fatalf("expected ActiveIVFMonthsLeft=3 in QuerySocial, got %d", sv.ActiveIVFMonthsLeft)
	}

	// Force pregnancy active to verify set_prenatal_prep upgrade + StoryletPrenatalScreening35 + StoryletBirthParentalLeave + CmdEndParentalLeaveEarly.
	pcP, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcP.PregnancyMonthsLeft = 6
	pcP.PregnancyPartnerID = partnerID
	pcP.PregnancyFetusCount = 1
	pcP.PregnancyConfirmed = true
	pcP.PregnancyOrigin = modern.PregnancyOriginIVF
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcP)

	mustApply(t, eng, sim.CmdFamilyPlan, sim.FamilyPlanPayload{Kind: "set_prenatal_prep", PrepTier: modern.PrenatalPrepStandard})
	if pcS, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson); pcS.PrenatalPrepTier != modern.PrenatalPrepStandard {
		t.Fatalf("expected standard prenatal prep, got %q", pcS.PrenatalPrepTier)
	}
	mustApply(t, eng, sim.CmdFamilyPlan, sim.FamilyPlanPayload{Kind: "set_prenatal_prep", PrepTier: modern.PrenatalPrepComprehensive})
	if prevMaxPrep := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: rawPrenatEmpty}); prevMaxPrep.Valid {
		t.Fatal("expected comprehensive prenatal prep blocks further upgrades")
	}

	// Verify Month 5 screening interrupt effect formatting, affordability, and choices.
	ws.Clock.Tick = 10
	intrScreen := kernel.PendingInterrupt{
		ID: "intr_screen_test", StoryletID: modern.StoryletPrenatalScreening35, TargetID: actor.ID, Tick: ws.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "comprehensive_screening"}, {ID: "standard_screening"}, {ID: "decline_screening"}},
	}
	for _, cid := range []string{"comprehensive_screening", "standard_screening", "decline_screening"} {
		if eng.FormatInterruptChoiceEffects("en", modern.StoryletPrenatalScreening35, cid) == "" ||
			eng.FormatInterruptChoiceEffects("ru", modern.StoryletPrenatalScreening35, cid) == "" {
			t.Fatalf("expected EN/RU effect summary for prenatal choice %s", cid)
		}
		if !eng.CanAffordInterruptChoice(modern.StoryletPrenatalScreening35, cid) {
			t.Fatalf("expected wealthy actor able to afford prenatal choice %s", cid)
		}
		ws.PendingInterrupts = []kernel.PendingInterrupt{intrScreen}
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intrScreen.ID, ChoiceID: cid})
	}

	// Verify StoryletBirthParentalLeave + CmdEndParentalLeaveEarly + HealthView/SocialView + ActionsHub.
	rawEndLeave, _ := sim.MarshalPayload(sim.EndParentalLeaveEarlyPayload{})
	if prevNoLeave := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEndParentalLeaveEarly, Payload: rawEndLeave}); prevNoLeave.Valid {
		t.Fatal("expected CmdEndParentalLeaveEarly blocked when not on leave")
	}
	intrLeave := kernel.PendingInterrupt{
		ID: "intr_leave_test", StoryletID: modern.StoryletBirthParentalLeave, Tick: ws.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "take_full_leave"}, {ID: "take_short_leave"}, {ID: "keep_working"}},
	}
	for _, cid := range []string{"take_short_leave", "take_full_leave", "keep_working"} {
		if eng.FormatInterruptChoiceEffects("en", modern.StoryletBirthParentalLeave, cid) == "" ||
			eng.FormatInterruptChoiceEffects("ru", modern.StoryletBirthParentalLeave, cid) == "" {
			t.Fatalf("expected EN/RU effect summary for parental leave choice %s", cid)
		}
	}
	ws.PendingInterrupts = []kernel.PendingInterrupt{intrLeave}
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intrLeave.ID, ChoiceID: "take_full_leave"})
	hv := eng.QueryCharacter("en").Health
	if !hv.OnParentalLeave || hv.ParentalLeaveMonthsLeft != 6 || hv.ParentalLeavePayPct != 80 {
		t.Fatalf("expected SWE 6m 80%% parental leave on HealthView, got %+v", hv)
	}
	hubLeave := eng.QueryActionsHub("en", sim.ActionHubContext{})
	var foundEndLeave bool
	for _, cat := range hubLeave.Categories {
		for _, a := range cat.Actions {
			if a.ID == "people:end_parental_leave" {
				foundEndLeave = true
			}
		}
	}
	if !foundEndLeave {
		t.Fatal("expected people:end_parental_leave while on parental leave")
	}
	mustApply(t, eng, sim.CmdEndParentalLeaveEarly, sim.EndParentalLeaveEarlyPayload{})
	if hvAfter := eng.QueryCharacter("en").Health; hvAfter.OnParentalLeave {
		t.Fatal("expected OnParentalLeave=false after CmdEndParentalLeaveEarly")
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation check failed: %v", err)
	}
}

func TestV0132SurrogacyAdoptionMatchAndNeedCashErrors(t *testing.T) {
	t.Parallel()

	// DEU bans domestic surrogacy, allows cross-border surrogacy, allows adoption.
	eng, err := sim.NewPlayableModernEngine(13202, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 33, CountryISO3: "DEU", CityDefID: "world:city:deu_berlin",
		StartingCashUSD: 80_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine DEU: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	partnerID := marryEligiblePartnerForTest(t, eng)

	// 1. Domestic surrogacy blocked in DEU; CrossBorder succeeds.
	rawSurrDom, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: "start_surrogacy", PartnerID: partnerID, CrossBorder: false})
	if prevDom := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: rawSurrDom}); prevDom.Valid {
		t.Fatal("expected domestic surrogacy blocked in DEU")
	}
	mustApply(t, eng, sim.CmdFamilyPlan, sim.FamilyPlanPayload{Kind: "start_surrogacy", PartnerID: partnerID, CrossBorder: true})
	rawSurrCB, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: "start_surrogacy", PartnerID: partnerID, CrossBorder: true})
	if prevDupSurr := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: rawSurrCB}); prevDupSurr.Valid {
		t.Fatal("expected duplicate surrogacy blocked while active")
	}
	if sv := eng.QuerySocial("en"); sv.ActiveSurrogacyMonthsLeft <= 0 {
		t.Fatalf("expected ActiveSurrogacyMonthsLeft > 0, got %d", sv.ActiveSurrogacyMonthsLeft)
	}
	if socDEU, okS, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial); !okS || socDEU.ActiveSurrogacy == nil || socDEU.ActiveSurrogacy.ExtraterritorialRisk {
		t.Fatalf("expected DEU cross-border surrogacy NOT to set ExtraterritorialRisk, got %+v", socDEU.ActiveSurrogacy)
	}
	// Verify ITA (only country with ExtraterritorialSurrBan=true) sets ExtraterritorialRisk=true.
	itaID, err := eng.PromoteCountryToActive("ITA")
	if err != nil {
		t.Fatalf("PromoteCountryToActive ITA: %v", err)
	}
	var romeID kernel.EntityID
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCity) {
		if ci, okC, _ := kernel.GetComponent[modern.CityComponent](eng.State.Entities.Get(cid), eng.Components, modern.CompCity); okC && ci.CountryID == itaID {
			romeID = cid
			break
		}
	}
	origPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	socITAPre, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	origSurr := socITAPre.ActiveSurrogacy
	socITAPre.ActiveSurrogacy = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, socITAPre)
	pcITA := origPC
	pcITA.ResidenceCountryID = itaID
	pcITA.ResidenceCityID = romeID
	pcITA.CitizenshipCountryID = itaID
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcITA)
	mustApply(t, eng, sim.CmdFamilyPlan, sim.FamilyPlanPayload{Kind: "start_surrogacy", PartnerID: partnerID, CrossBorder: true})
	if socITAPost, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial); socITAPost.ActiveSurrogacy == nil || !socITAPost.ActiveSurrogacy.ExtraterritorialRisk {
		t.Fatalf("expected ITA cross-border surrogacy to set ExtraterritorialRisk=true, got %+v", socITAPost.ActiveSurrogacy)
	} else {
		socITAPost.ActiveSurrogacy = origSurr
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, socITAPost)
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, origPC)

	// 2. Legal/financial adoption gates & request_prep_time / withdraw_match / welcome_child_home.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.LegalStatus = modern.LegalStatusIndicted
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	rawAdopt, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: "start_adoption", PartnerID: partnerID, AdoptBracket: modern.AdoptBracketYoung})
	if prevLegal := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: rawAdopt}); prevLegal.Valid {
		t.Fatal("expected indicted actor blocked from adoption")
	}
	pc.LegalStatus = modern.LegalStatusClean
	pc.BankruptUntilTick = ws.Clock.Tick + 12
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if prevBankrupt := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: rawAdopt}); prevBankrupt.Valid {
		t.Fatal("expected bankrupt actor blocked from adoption")
	}
	pc.BankruptUntilTick = 0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	mustApply(t, eng, sim.CmdFamilyPlan, sim.FamilyPlanPayload{Kind: "start_adoption", PartnerID: partnerID, AdoptBracket: modern.AdoptBracketInfant, International: true})
	if prevDupAd := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: rawAdopt}); prevDupAd.Valid {
		t.Fatal("expected active adoption blocks second application")
	}

	// Match storylet: request_prep_time -> withdraw_match (35% refund) -> restart adoption -> welcome_child_home!
	intrAd := kernel.PendingInterrupt{
		ID: "intr_ad_1", StoryletID: modern.StoryletFamilyAdoptionMatch, Tick: ws.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "welcome_child_home"}, {ID: "request_prep_time"}, {ID: "withdraw_match"}},
	}
	for _, cid := range []string{"welcome_child_home", "request_prep_time", "withdraw_match"} {
		if eng.FormatInterruptChoiceEffects("en", modern.StoryletFamilyAdoptionMatch, cid) == "" ||
			eng.FormatInterruptChoiceEffects("ru", modern.StoryletFamilyAdoptionMatch, cid) == "" {
			t.Fatalf("expected EN/RU effects for adoption match choice %s", cid)
		}
	}
	ws.PendingInterrupts = []kernel.PendingInterrupt{intrAd}
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intrAd.ID, ChoiceID: "request_prep_time"})
	socAd1, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	if socAd1.ActiveAdoption == nil || socAd1.ActiveAdoption.MonthsLeft != 3 {
		t.Fatalf("expected MonthsLeft=3 after request_prep_time, got %+v", socAd1.ActiveAdoption)
	}

	ws.PendingInterrupts = []kernel.PendingInterrupt{intrAd}
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intrAd.ID, ChoiceID: "withdraw_match"})
	socAd2, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	if socAd2.ActiveAdoption != nil {
		t.Fatal("expected ActiveAdoption cleared after withdraw_match")
	}

	mustApply(t, eng, sim.CmdFamilyPlan, sim.FamilyPlanPayload{Kind: "start_adoption", PartnerID: partnerID, AdoptBracket: modern.AdoptBracketOlder})
	ws.PendingInterrupts = []kernel.PendingInterrupt{intrAd}
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intrAd.ID, ChoiceID: "welcome_child_home"})
	kids := ws.Graph.Outgoing(actor.ID, kernel.RelChild)
	if len(kids) != 1 {
		t.Fatalf("expected 1 adopted child linked, got %d", len(kids))
	}
	kidPC, _, _ := kernel.GetComponent[modern.PersonComponent](ws.Entities.Get(kids[0].To), eng.Components, modern.CompPerson)
	if kidPC.AgeYears != 10 || kidPC.SchoolStatus != modern.SchoolStatusEnrolled {
		t.Fatalf("expected older bracket child age 10 enrolled in school, got %+v", kidPC)
	}

	// 3. NeedCash localized errors in EN/RU for low-cash actor + zero invalid unknown kind error.
	engBroke, err := sim.NewPlayableModernEngine(13203, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 1_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine broke: %v", err)
	}
	for _, kind := range []string{"preserve_fertility", "start_surrogacy", "start_adoption"} {
		rawBroke, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: kind, CrossBorder: true, AdoptBracket: modern.AdoptBracketInfant})
		pEN := engBroke.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: rawBroke})
		pRU := engBroke.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: rawBroke})
		if pEN.Valid || pEN.Status != wire.ActionStatusNeedCash || !strings.Contains(pRU.ErrorText, "Недостаточно") {
			t.Fatalf("expected NeedCash EN/RU error for %s, got EN=%+v RU=%+v", kind, pEN, pRU)
		}
	}
	rawBad, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: "bad_kind"})
	if pBad := engBroke.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: rawBad}); pBad.Valid {
		t.Fatal("expected unknown kind rejected")
	}

	// 4. Postpartum cooldown, medical transition, CanAffordInterruptChoice(false), partner gestation prenatal, and infant adoption parental leave.
	engBrokePC, _, _ := kernel.GetComponent[modern.PersonComponent](engBroke.State.Entities.Get(engBroke.State.ActiveActorID), engBroke.Components, modern.CompPerson)
	engBrokePC.BiologicalSex = modern.BioSexFemale
	engBrokePC.GenderIdentity = modern.GenderWoman
	engBrokePC.RomanticOrientation = modern.OrientHetero
	engBrokePC.TransitionState = modern.TransitionNone
	engBrokePC.PostpartumCooldownUntilTick = engBroke.State.Clock.Tick + 3
	_ = kernel.SetComponent(engBroke.State.Entities.Get(engBroke.State.ActiveActorID), engBroke.Components, modern.CompPerson, engBrokePC)
	_ = marryEligiblePartnerForTest(t, engBroke)
	if pPP := engBroke.Preview("en", kernel.CommandEnvelope{Type: sim.CmdHaveChild}); pPP.Valid {
		t.Fatal("expected postpartum cooldown rejection on CmdHaveChild")
	}
	engBrokePC.PostpartumCooldownUntilTick = 0
	engBrokePC.TransitionState = modern.TransitionMedical
	_ = kernel.SetComponent(engBroke.State.Entities.Get(engBroke.State.ActiveActorID), engBroke.Components, modern.CompPerson, engBrokePC)
	if pMed := engBroke.Preview("en", kernel.CommandEnvelope{Type: sim.CmdHaveChild}); pMed.Valid {
		t.Fatal("expected medical transition rejection on CmdHaveChild")
	}
	if engBroke.CanAffordInterruptChoice(modern.StoryletPrenatalScreening35, "comprehensive_screening") {
		t.Fatal("expected low-cash actor unable to afford comprehensive prenatal screening")
	}

	// Male actor with employed job adopting an infant -> spawns age-0 newborn trauma + enqueues parental leave!
	engInf, err := sim.NewPlayableModernEngine(13204, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 32, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 60_000_000, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine infant: %v", err)
	}
	wsI := engInf.State
	aI := wsI.Entities.Get(wsI.ActiveActorID)
	pcI, _, _ := kernel.GetComponent[modern.PersonComponent](aI, engInf.Components, modern.CompPerson)
	_ = kernel.SetComponent(aI, engInf.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 99, EmployerCountryID: pcI.ResidenceCountryID, EmployerCityID: pcI.ResidenceCityID,
		Currency: "usd", MonthlySalary: 600_000, Rung: 4, RemoteTier: modern.RemoteOnsite,
	})
	partnerInfID := marryEligiblePartnerForTest(t, engInf)
	pInf := wsI.Entities.Get(partnerInfID)
	ppcI, _, _ := kernel.GetComponent[modern.PersonComponent](pInf, engInf.Components, modern.CompPerson)
	ppcI.PregnancyMonthsLeft = 5
	ppcI.PregnancyPartnerID = aI.ID
	_ = kernel.SetComponent(pInf, engInf.Components, modern.CompPerson, ppcI)
	// Partner gestation prenatal prep upgrade via CmdFamilyPlan + screening storylet!
	mustApply(t, engInf, sim.CmdFamilyPlan, sim.FamilyPlanPayload{Kind: "set_prenatal_prep", PrepTier: modern.PrenatalPrepStandard})
	wsI.PendingInterrupts = []kernel.PendingInterrupt{{
		ID: "intr_partner_scr", StoryletID: modern.StoryletPrenatalScreening35, TargetID: partnerInfID, Tick: wsI.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "comprehensive_screening"}},
	}}
	mustApply(t, engInf, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_partner_scr", ChoiceID: "comprehensive_screening"})

	mustApply(t, engInf, sim.CmdFamilyPlan, sim.FamilyPlanPayload{Kind: "start_adoption", PartnerID: partnerInfID, AdoptBracket: modern.AdoptBracketInfant})
	wsI.PendingInterrupts = []kernel.PendingInterrupt{{
		ID: "intr_ad_inf", StoryletID: modern.StoryletFamilyAdoptionMatch, Tick: wsI.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "welcome_child_home"}},
	}}
	mustApply(t, engInf, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_ad_inf", ChoiceID: "welcome_child_home"})
	if len(wsI.PendingInterrupts) == 0 || wsI.PendingInterrupts[0].StoryletID != modern.StoryletBirthParentalLeave {
		t.Fatalf("expected StoryletBirthParentalLeave enqueued after employed infant adoption, got %+v", wsI.PendingInterrupts)
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation check failed: %v", err)
	}
}
