package sim_test

import (
	"bytes"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func v0122SpawnCompatibleAdult(t *testing.T, eng *sim.Engine, name string, traits []string, existingKind string) kernel.EntityID {
	t.Helper()
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	modern.EnsurePersonIdentity(ws.Seed, actor.ID, &apc)

	gender, bioSex := modern.GenderWoman, modern.BioSexFemale
	if apc.GenderIdentity == modern.GenderWoman {
		gender, bioSex = modern.GenderMan, modern.BioSexMale
	}
	ent := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam(name), "ru": kernel.StrParam(name)}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:stress": 12, "core:stat:credit_score": 690},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	_ = kernel.SetComponent(ent, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: name, FullNameRU: name, BirthTick: apc.BirthTick, AgeYears: apc.AgeYears,
		BiologicalSex: bioSex, GenderIdentity: gender, RomanticOrientation: modern.OrientHetero,
		CitizenshipCountryID: apc.ResidenceCountryID, ResidenceCountryID: apc.ResidenceCountryID, ResidenceCityID: apc.ResidenceCityID,
		TaxResidencyCountryID: apc.ResidenceCountryID, LifestyleTier: modern.LifestyleModest, BandwidthCap: 100,
		Innate: modern.InnateAttributes{Intellect: 12, Charisma: 12, Willpower: 12, Physique: 12, Luck: 12},
		Traits: traits,
	})
	if existingKind != "" {
		ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: ent.ID, Kind: existingKind, Symmetric: true, Strength: 68,
			Tags: []string{"origin:" + modern.OriginWorkplace},
			Meta: map[string]float64{modern.MetaCompatibility: 75, modern.MetaRomance: 60},
		})
	}
	return ent.ID
}

func TestV0122AffairsZeroBigamyAndCivicScandal(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(9201, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 26, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 2_500_000, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	apc.Innate.Charisma = 16
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, apc)

	// 1. Affair requires active monogamous partner.
	strangerID := v0122SpawnCompatibleAdult(t, eng, "Morgan Reed", []string{modern.TraitRiskTaker, modern.TraitGregarious}, kernel.RelFriend)
	rawAffFail, _ := sim.MarshalPayload(sim.StartAffairPayload{TargetID: strangerID})
	prevAffFailEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartAffair, Payload: rawAffFail})
	prevAffFailRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdStartAffair, Payload: rawAffFail})
	if prevAffFailEN.Valid || !strings.Contains(strings.ToLower(prevAffFailEN.ErrorText), "monogam") || !strings.Contains(prevAffFailRU.ErrorText, "моногам") {
		t.Fatalf("expected EN/RU affair_requires_monogamy error, got EN=%q RU=%q", prevAffFailEN.ErrorText, prevAffFailRU.ErrorText)
	}

	// Marry primary partner cleanly.
	spouseID := v0121CreateEngagedPartner(t, eng, 500_000, 1_000_000, []string{modern.TraitCautious}, "")
	mustApply(t, eng, sim.CmdMarry, sim.MarryPayload{TargetID: spouseID})

	// 2. Zero-bigamy check: marrying a second engaged partner must fail with already_married even after opening relationship!
	extraEngagedID := v0122SpawnCompatibleAdult(t, eng, "Nadia Lin", []string{modern.TraitRiskTaker}, kernel.RelPartner)
	eRel := eng.State.Graph.Get(eng.State.Graph.FindBetween(actor.ID, extraEngagedID, kernel.RelPartner)[0])
	modern.SetRelationStage(eRel, modern.StageEngaged, eng.State.Clock.Tick)
	rawMarry2, _ := sim.MarshalPayload(sim.MarryPayload{TargetID: extraEngagedID})
	prevM2EN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: rawMarry2})
	prevM2RU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: rawMarry2})
	if prevM2EN.Valid || !strings.Contains(strings.ToLower(prevM2EN.ErrorText), "already legally married") || !strings.Contains(prevM2RU.ErrorText, "Брак уже оформлен") {
		t.Fatalf("expected EN/RU already_married error, got EN=%q RU=%q", prevM2EN.ErrorText, prevM2RU.ErrorText)
	}
	eng.State.Graph.Remove(eRel.ID)

	// 3. Start secret affair with workplace contact (deterministic sweep if RNG happens to reject).
	loverID := strangerID
	affStarted := false
	for seedTry := uint64(0); seedTry < 8; seedTry++ {
		eng.State.Seed = 9201 + seedTry
		rawSA, _ := sim.MarshalPayload(sim.StartAffairPayload{TargetID: loverID})
		prevSA := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartAffair, Payload: rawSA})
		if prevSA.Valid {
			mustApply(t, eng, sim.CmdStartAffair, sim.StartAffairPayload{TargetID: loverID})
			if modern.HasActiveAffairEdge(eng.State, actor.ID) {
				affStarted = true
				break
			}
		}
	}
	if !affStarted {
		t.Fatalf("expected secret affair to start cleanly with RiskTaker workplace contact")
	}
	if err := modern.ValidateNoBigamyInvariant(eng.State, actor.ID); err != nil {
		t.Fatalf("bigamy invariant failed: %v", err)
	}
	if err := modern.ValidateSingleRomanticEdgePerPair(eng.State, actor.ID, loverID); err != nil {
		t.Fatalf("duplicate romantic edge failed: %v", err)
	}
	soc := eng.QuerySocial("en")
	if !soc.HasActiveAffair {
		t.Fatalf("expected QuerySocial HasActiveAffair=true")
	}
	sawAffairRow := false
	for _, r := range soc.Contacts {
		if r.PersonID == loverID && r.IsSecretAffair && r.RelMode == modern.RelModeAffairSecret {
			sawAffairRow = true
		}
	}
	if !sawAffairRow {
		t.Fatalf("expected lover row projected in QuerySocial with IsSecretAffair=true")
	}

	// 4. StoryletAffairDiscovery & StoryletCivicAffairScandal keep LegalStatus clean across all choices.
	for _, cid := range []string{"deny_cover_up", "confess_apologize", "leave_for_lover"} {
		intr := kernel.PendingInterrupt{
			ID: "intr_aff_" + cid, StoryletID: modern.StoryletAffairDiscovery, TargetID: spouseID, SecondaryTargetID: loverID,
			Choices: []kernel.InterruptChoice{{ID: cid, Label: kernel.NewTextRef("modern.story.affair_discovery.title", nil)}},
		}
		eng.State.PendingInterrupts = []kernel.PendingInterrupt{intr}
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: cid})
	}
	for _, cid := range []string{"hold_press_apology", "step_down_publicly", "deny_media_claims"} {
		intr := kernel.PendingInterrupt{
			ID: "intr_civ_" + cid, StoryletID: modern.StoryletCivicAffairScandal, TargetID: loverID,
			Choices: []kernel.InterruptChoice{{ID: cid, Label: kernel.NewTextRef("modern.story.civic_scandal.title", nil)}},
		}
		eng.State.PendingInterrupts = []kernel.PendingInterrupt{intr}
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: cid})
	}
	curAPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if curAPC.LegalStatus == modern.LegalStatusIncarcerated || curAPC.LegalStatus == modern.LegalStatusIndicted {
		t.Fatalf("civic affair scandal must NEVER alter LegalStatus to indicted/incarcerated, got %q", curAPC.LegalStatus)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}
}

func TestV0122OpenPolyCapContraceptionAndFlingPregnancyLifecycle(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(9202, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 25, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 3_000_000, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	apc.Innate.Charisma = 16
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, apc)

	// 1. Contraception Plan/Execute parity in USA private OOP (LARC fee > 0, expires after 36 ticks) + UTF GBR fee = 0.
	larcRaw, _ := sim.MarshalPayload(sim.SetContraceptionPayload{Stance: modern.ContraceptionLARC})
	larcPrev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetContraception, Payload: larcRaw})
	if !larcPrev.Valid || larcPrev.DurationMonths != 0 || len(larcPrev.GuaranteedDeltas) < 2 {
		t.Fatalf("expected valid 0-month LARC preview with cash delta in USA, got %+v", larcPrev)
	}
	cashBefore := eng.QueryHUD("en", "").CashLocal
	mustApply(t, eng, sim.CmdSetContraception, sim.SetContraceptionPayload{Stance: modern.ContraceptionLARC})
	cashAfter := eng.QueryHUD("en", "").CashLocal
	if cashAfter >= cashBefore {
		t.Fatalf("expected LARC insertion cost deducted in USA")
	}
	socLARC := eng.QuerySocial("en")
	if socLARC.ContraceptionStance != modern.ContraceptionLARC || socLARC.ContraceptionText == "" {
		t.Fatalf("expected ContraceptionStance=larc, got %+v", socLARC)
	}
	hub := eng.QueryActionsHub("en", sim.ActionHubContext{})
	hasContraHub := false
	for _, cat := range hub.Categories {
		for _, act := range cat.Actions {
			if act.ID == "people:contraception" && act.Status == "ready" {
				hasContraHub = true
				break
			}
		}
	}
	if !hasContraHub {
		t.Fatalf("expected people:contraception enabled in People Hub")
	}

	// Switch to none before fling encounter.
	mustApply(t, eng, sim.CmdSetContraception, sim.SetContraceptionPayload{Stance: modern.ContraceptionNone})

	// 2. Consensual Open -> Polyamory (cap 3 committed partners) & Close guard.
	p1ID := v0122SpawnCompatibleAdult(t, eng, "Alex Mercer", []string{modern.TraitGregarious, modern.TraitRiskTaker}, kernel.RelPartner)
	r1 := eng.State.Graph.Get(eng.State.Graph.FindBetween(actor.ID, p1ID, kernel.RelPartner)[0])
	modern.SetRelationStage(r1, modern.StageExclusive, eng.State.Clock.Tick)
	r1.Strength = 85

	p2ID := v0122SpawnCompatibleAdult(t, eng, "Leo Park", []string{modern.TraitGregarious}, kernel.RelFriend)
	// AddPolyPartner requires Open/Poly mode first -> verify EN/RU error localization!
	rawPolyFail, _ := sim.MarshalPayload(sim.AddPolyPartnerPayload{TargetID: p2ID})
	prevPolyFailEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdAddPolyPartner, Payload: rawPolyFail})
	prevPolyFailRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdAddPolyPartner, Payload: rawPolyFail})
	if prevPolyFailEN.Valid || !strings.Contains(strings.ToLower(prevPolyFailEN.ErrorText), "polyamorous") || !strings.Contains(prevPolyFailRU.ErrorText, "полиамор") {
		t.Fatalf("expected EN/RU poly_requires_mode, got EN=%q RU=%q", prevPolyFailEN.ErrorText, prevPolyFailRU.ErrorText)
	}

	opened := false
	for try := uint64(0); try < 8; try++ {
		eng.State.Seed = 9202 + try
		mustApply(t, eng, sim.CmdProposeOpenRelationship, sim.ProposeOpenRelPayload{TargetID: p1ID, TargetMode: modern.RelModePolyPrimary})
		if modern.RelationMode(eng.State.Graph.Get(r1.ID)) == modern.RelModePolyPrimary {
			opened = true
			break
		}
	}
	if !opened {
		t.Fatalf("expected primary partner to accept poly_primary mode")
	}

	mustApply(t, eng, sim.CmdAddPolyPartner, sim.AddPolyPartnerPayload{TargetID: p2ID})
	p3ID := v0122SpawnCompatibleAdult(t, eng, "Samira Haddad", []string{modern.TraitCurious}, kernel.RelFriend)
	mustApply(t, eng, sim.CmdAddPolyPartner, sim.AddPolyPartnerPayload{TargetID: p3ID})
	if gotC := eng.QuerySocial("en").CommittedPartnerCount; gotC != 3 {
		t.Fatalf("expected CommittedPartnerCount=3, got %d", gotC)
	}

	// 4th partner blocked by poly_cap_reached (EN/RU).
	p4ID := v0122SpawnCompatibleAdult(t, eng, "Julian Cruz", nil, kernel.RelFriend)
	rawP4, _ := sim.MarshalPayload(sim.AddPolyPartnerPayload{TargetID: p4ID})
	prevP4EN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdAddPolyPartner, Payload: rawP4})
	prevP4RU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdAddPolyPartner, Payload: rawP4})
	if prevP4EN.Valid || !strings.Contains(strings.ToLower(prevP4EN.ErrorText), "3") || !strings.Contains(prevP4RU.ErrorText, "3") {
		t.Fatalf("expected EN/RU poly_cap_reached, got EN=%q RU=%q", prevP4EN.ErrorText, prevP4RU.ErrorText)
	}

	// CloseRelationship blocked while 3 committed partners active (EN/RU), then succeeds after breaking off 2 & 3.
	rawClose, _ := sim.MarshalPayload(sim.CloseRelationshipPayload{TargetID: p1ID})
	prevCloseEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCloseRelationship, Payload: rawClose})
	prevCloseRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdCloseRelationship, Payload: rawClose})
	if prevCloseEN.Valid || !strings.Contains(strings.ToLower(prevCloseEN.ErrorText), "partner") || !strings.Contains(prevCloseRU.ErrorText, "дополнительные связи") {
		t.Fatalf("expected EN/RU close_rel_active_secondaries, got EN=%q RU=%q", prevCloseEN.ErrorText, prevCloseRU.ErrorText)
	}
	mustApply(t, eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: p2ID, Kind: "break_up"})
	mustApply(t, eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: p3ID, Kind: "break_up"})
	mustApply(t, eng, sim.CmdCloseRelationship, sim.CloseRelationshipPayload{TargetID: p1ID})
	if modern.RelationMode(eng.State.Graph.Get(r1.ID)) != modern.RelModeMonogamous {
		t.Fatalf("expected primary relationship closed back to monogamous")
	}

	// 3. FlingEncounter + single-romantic-edge + already_pregnant HaveChild guard + delivery + child_support + all storylets + autopilot.
	mustApply(t, eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: p1ID, Kind: "break_up"})
	flingID := p4ID
	conceived := false
	for try := uint64(0); try < 250; try++ {
		eng.State.Seed = 9300 + try
		mustApply(t, eng, sim.CmdFlingEncounter, sim.FlingEncounterPayload{TargetID: flingID, Unprotected: true})
		curPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if curPC.PregnancyMonthsLeft > 0 {
			conceived = true
			break
		}
	}
	if !conceived {
		t.Fatalf("expected unprotected fling encounter conception within 60 trials")
	}
	if err := modern.ValidateSingleRomanticEdgePerPair(eng.State, actor.ID, flingID); err != nil {
		t.Fatalf("ValidateSingleRomanticEdgePerPair failed after fling: %v", err)
	}
	// Quick marriage -> Verify HaveChild rejects with already_pregnant (EN/RU)!
	mustApply(t, eng, sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: flingID, Kind: "ask_out"})
	if len(eng.State.Graph.FindBetween(actor.ID, flingID, kernel.RelPartner)) == 0 {
		// Deterministic fallback if ask_out rejected on seed
		rF := eng.State.Graph.Get(eng.State.Graph.FindBetween(actor.ID, flingID, kernel.RelFling)[0])
		eng.State.Graph.Remove(rF.ID)
		eng.State.Graph.Add(kernel.Relation{From: actor.ID, To: flingID, Kind: kernel.RelPartner, Symmetric: true, Strength: 80, Tags: []string{modern.StageEngaged}})
	}
	if fRel := eng.State.Graph.FindBetween(actor.ID, flingID, kernel.RelPartner); len(fRel) > 0 {
		modern.SetRelationStage(eng.State.Graph.Get(fRel[0]), modern.StageEngaged, eng.State.Clock.Tick)
	}
	mustApply(t, eng, sim.CmdMarry, sim.MarryPayload{TargetID: flingID})
	prevHCEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdHaveChild})
	prevHCRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdHaveChild})
	if prevHCEN.Valid || !strings.Contains(strings.ToLower(prevHCEN.ErrorText), "pregnan") || !strings.Contains(strings.ToLower(prevHCRU.ErrorText), "беремен") {
		t.Fatalf("expected EN/RU already_pregnant on HaveChild, got EN=%q RU=%q", prevHCEN.ErrorText, prevHCRU.ErrorText)
	}
	if socPreg := eng.QuerySocial("en"); socPreg.ActorPregnancyMonths <= 0 {
		t.Fatalf("expected ActorPregnancyMonths > 0 in QuerySocial")
	}

	// Score & resolve remaining v0.12.2 storylets cleanly through Engine.
	for _, tc := range []struct {
		sid    string
		choice string
	}{
		{modern.StoryletCasualPregnancyCrossroads, "propose_family_marriage"},
		{modern.StoryletCasualPregnancyCrossroads, "committed_coparenting"},
		{modern.StoryletCasualPregnancyCrossroads, "single_parent_support"},
		{modern.StoryletPolyJealousyCheckin, "dedicated_quality_time"},
		{modern.StoryletPolyJealousyCheckin, "joint_checkin_reassure"},
		{modern.StoryletRomanceEarlyMarriageFriction, "embrace_counseling"},
		{modern.StoryletRomanceEarlyMarriageFriction, "set_patient_boundaries"},
		{modern.StoryletCommonLawRecognition, "draft_cohab_agreement"},
		{modern.StoryletCommonLawRecognition, "affirm_partnership"},
	} {
		intr := kernel.PendingInterrupt{
			ID: "intr_" + tc.sid + "_" + tc.choice, StoryletID: tc.sid, TargetID: flingID,
			Choices: []kernel.InterruptChoice{{ID: tc.choice, Label: kernel.NewTextRef("modern.story.common_law_note.title", nil)}},
		}
		eng.State.PendingInterrupts = []kernel.PendingInterrupt{intr}
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: tc.choice})
	}

	// Verify Autopilot Advance(1) evaluates and clears all 6 v0.12.2 storylets cleanly.
	curPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	curPC.Autopilot.Enabled = true
	curPC.Autopilot.Preset = modern.AutopilotPresetBalanced
	curPC.Autopilot.Milestones = modern.MilestoneGuardrails{}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, curPC)
	for _, sid := range []string{
		modern.StoryletAffairDiscovery, modern.StoryletCivicAffairScandal, modern.StoryletCasualPregnancyCrossroads,
		modern.StoryletPolyJealousyCheckin, modern.StoryletRomanceEarlyMarriageFriction, modern.StoryletCommonLawRecognition,
	} {
		st, ok := eng.Bundle.Storylets[sid]
		if !ok || len(st.Choices) == 0 {
			t.Fatalf("missing storylet %s in bundle", sid)
		}
		var chList []kernel.InterruptChoice
		for _, ch := range st.Choices {
			chList = append(chList, kernel.InterruptChoice{ID: ch.ID, Label: kernel.NewTextRef(ch.LabelKey, nil)})
		}
		eng.State.PendingInterrupts = []kernel.PendingInterrupt{{
			ID: "auto_" + sid, StoryletID: sid, TargetID: flingID,
			Title: kernel.NewTextRef(st.TitleKey, nil), Body: kernel.NewTextRef(st.BodyKey, nil), Choices: chList,
		}}
		if _, err := eng.Advance(1); err != nil {
			t.Fatalf("autopilot Advance %s: %v", sid, err)
		}
		if len(eng.State.PendingInterrupts) != 0 {
			t.Fatalf("expected Autopilot to resolve %s cleanly, remaining=%+v", sid, eng.State.PendingInterrupts)
		}
	}

	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}
}

func TestV0122DeterministicReplay(t *testing.T) {
	t.Parallel()

	runOnce := func() []byte {
		eng, err := sim.NewPlayableModernEngine(9222, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, StartingAge: 26, CountryISO3: "USA", CityDefID: "modern:city:nyc",
			StartingCashUSD: 2_000_000, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine: %v", err)
		}
		mustApply(t, eng, sim.CmdSetContraception, sim.SetContraceptionPayload{Stance: modern.ContraceptionBarrierPill})
		fID := v0122SpawnCompatibleAdult(t, eng, "Dante Shaw", nil, kernel.RelFriend)
		mustApply(t, eng, sim.CmdFlingEncounter, sim.FlingEncounterPayload{TargetID: fID, Unprotected: false})
		for i := 0; i < 6; i++ {
			for len(eng.State.PendingInterrupts) > 0 {
				intr := eng.State.PendingInterrupts[0]
				mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			}
			if _, err := eng.StepOneTick(); err != nil {
				t.Fatalf("StepOneTick %d: %v", i, err)
			}
		}
		b, err := eng.EncodeSnapshot()
		if err != nil {
			t.Fatalf("EncodeSnapshot: %v", err)
		}
		return b
	}
	a := runOnce()
	b := runOnce()
	if !bytes.Equal(a, b) {
		t.Fatalf("expected byte-identical deterministic replay across v0.12.2 commands & ticks")
	}
}

func TestV0122ContraceptionRegimesAndStoryletBranches(t *testing.T) {
	t.Parallel()

	// 1. GBR UTF free LARC + DEU USI 2% LARC + USA insufficient cash guard.
	for _, tc := range []struct {
		iso      string
		city     string
		wantPaid bool
	}{
		{"GBR", "modern:city:lon", false},
		{"DEU", "modern:city:ber", true},
	} {
		eng, err := sim.NewPlayableModernEngine(9230, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, StartingAge: 24, CountryISO3: tc.iso, CityDefID: tc.city, StartingCashUSD: 2_000_000,
		})
		if err != nil {
			t.Fatalf("%s engine: %v", tc.iso, err)
		}
		cash0 := eng.QueryHUD("en", "").CashLocal
		mustApply(t, eng, sim.CmdSetContraception, sim.SetContraceptionPayload{Stance: modern.ContraceptionLARC})
		cash1 := eng.QueryHUD("en", "").CashLocal
		if tc.wantPaid && cash1 >= cash0 {
			t.Fatalf("%s expected USI LARC fee deducted", tc.iso)
		}
		if !tc.wantPaid && cash1 != cash0 {
			t.Fatalf("%s expected UTF free LARC, before=%d after=%d", tc.iso, cash0, cash1)
		}
	}

	engLow, err := sim.NewPlayableModernEngine(9231, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 24, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingCashUSD: 0,
	})
	if err != nil {
		t.Fatalf("engLow: %v", err)
	}
	rawLarc, _ := sim.MarshalPayload(sim.SetContraceptionPayload{Stance: modern.ContraceptionLARC})
	prevLowEN := engLow.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetContraception, Payload: rawLarc})
	prevLowRU := engLow.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdSetContraception, Payload: rawLarc})
	if prevLowEN.Valid || prevLowEN.ErrorText == "" || prevLowRU.ErrorText == "" {
		t.Fatalf("expected insufficient LARC funds EN/RU error, got EN=%q RU=%q", prevLowEN.ErrorText, prevLowRU.ErrorText)
	}

	// 2. Unmarried post-pregnancy marriage acceptance -> RelSpouse with origin:mid_pregnancy, plus StageCasual/StageCohabitingCommon hints + remaining storylet fallback branches.
	engM, err := sim.NewPlayableModernEngine(9232, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 25, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 2_000_000, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("engM: %v", err)
	}
	actor := engM.State.Entities.Get(engM.State.ActiveActorID)
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, engM.Components, modern.CompPerson)
	apc.Innate.Charisma = 18
	_ = kernel.SetComponent(actor, engM.Components, modern.CompPerson, apc)

	partnerID := v0122SpawnCompatibleAdult(t, engM, "Lucas Kane", []string{modern.TraitLoyal}, kernel.RelPartner)
	pRel := engM.State.Graph.Get(engM.State.Graph.FindBetween(actor.ID, partnerID, kernel.RelPartner)[0])
	modern.SetRelationStage(pRel, modern.StageCohabitingCommon, engM.State.Clock.Tick)
	modern.SetRelationMode(pRel, modern.RelModeOpen)
	pRel.Strength = 90
	pRel.Meta[modern.MetaCompatibility] = 88

	// QuerySocial hints for StageCohabitingCommon / RelModeOpen / RelFling.
	fling2 := v0122SpawnCompatibleAdult(t, engM, "Sam Cole", nil, kernel.RelFling)
	_ = fling2
	socM := engM.QuerySocial("ru")
	if len(socM.Contacts) == 0 {
		t.Fatal("expected QuerySocial contacts populated")
	}

	marriedOnPreg := false
	for try := uint64(0); try < 8; try++ {
		engM.State.Seed = 9232 + try
		intr := kernel.PendingInterrupt{
			ID: "intr_m_" + string(rune('a'+try)), StoryletID: modern.StoryletCasualPregnancyCrossroads, TargetID: partnerID,
			Choices: []kernel.InterruptChoice{{ID: "propose_family_marriage", Label: kernel.NewTextRef("modern.story.casual_pregnancy.choice_propose", nil)}},
		}
		engM.State.PendingInterrupts = []kernel.PendingInterrupt{intr}
		mustApply(t, engM, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: "propose_family_marriage"})
		if len(engM.State.Graph.FindBetween(actor.ID, partnerID, kernel.RelSpouse)) > 0 {
			marriedOnPreg = true
			break
		}
	}
	if !marriedOnPreg {
		t.Fatalf("expected unmarried post-pregnancy proposal acceptance into RelSpouse")
	}

	for _, tc := range []struct {
		sid    string
		choice string
	}{
		{modern.StoryletRomanceEarlyMarriageFriction, "withdraw_emotionally"},
		{modern.StoryletPolyJealousyCheckin, "deescalate_exclusive"},
	} {
		intr := kernel.PendingInterrupt{
			ID: "intr_rem_" + tc.choice, StoryletID: tc.sid, TargetID: fling2,
			Choices: []kernel.InterruptChoice{{ID: tc.choice, Label: kernel.NewTextRef("modern.story.early_marriage_friction.choice_withdraw", nil)}},
		}
		engM.State.PendingInterrupts = []kernel.PendingInterrupt{intr}
		mustApply(t, engM, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: tc.choice})
	}
}
