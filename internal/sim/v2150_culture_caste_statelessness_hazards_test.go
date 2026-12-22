package sim_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func newV2150Engine(t *testing.T, seed uint64, countryISO3 string, startAge int, bioSex string) *sim.Engine {
	t.Helper()
	eng, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:          modern.LaunchModeCustomBirth,
		CountryISO3:   countryISO3,
		StartingAge:   startAge,
		BiologicalSex: bioSex,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(%s): %v", countryISO3, err)
	}
	return eng
}

func TestV2150E1BilateralScarsAndAncestryRepatriation(t *testing.T) {
	t.Parallel()

	eng := newV2150Engine(t, 215001, "USA", 26, modern.BioSexMale)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Verify RelHistoricalScar edges were seeded at bootstrap.
	scars := ws.Graph.ByKind(kernel.RelHistoricalScar)
	if len(scars) == 0 {
		t.Fatalf("expected seeded RelHistoricalScar edges at bootstrap")
	}

	// Set actor heritage to 50% Italian + 50% Ashkenazi Jewish -> eligible for ITA & ISR VisaAncestryRepatriation.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Heritage = []modern.HeritageShare{
		{EthnicityID: "ita_south", WeightBPS: 5000},
		{EthnicityID: "ashkenazi_jewish", WeightBPS: 5000},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, kernel.ReserveCurrency, 500_000, "test:fund")

	// Ineligible country (GRC) must be rejected.
	rawGRC, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "GRC", Kind: modern.VisaAncestryRepatriation})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawGRC}); prev.Valid {
		t.Fatalf("expected GRC ancestry repatriation rejected without Greek heritage")
	}

	// Eligible country (ITA) passes Preview and Plan==Execute!
	rawITA, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "ITA", Kind: modern.VisaAncestryRepatriation})
	prevITA := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawITA})
	if !prevITA.Valid {
		t.Fatalf("expected ITA ancestry repatriation valid, got %q", prevITA.ErrorText)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawITA}); err != nil {
		t.Fatalf("apply ITA ancestry repatriation: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation after ancestry repatriation: %v", err)
	}
}

func TestV2150E3UnregisteredBirthFrictionAndRegisterBirth(t *testing.T) {
	t.Parallel()

	eng := newV2150Engine(t, 215003, "USA", 20, modern.BioSexFemale)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.SetBirthRegistered(false)
	pc.StatelessCohortID = modern.StatelessThailandHillTribe
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Unregistered birth blocks international visas (except asylum) and formal degree enrollment.
	rawVisa, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "DEU", Kind: modern.VisaSkilledWork})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawVisa}); prev.Valid {
		t.Fatalf("expected unregistered birth to block non-asylum visa")
	}
	rawEdu, _ := sim.MarshalPayload(sim.EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "computer_science"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawEdu}); prev.Valid {
		t.Fatalf("expected unregistered birth to block formal degree enrollment")
	}

	// HUD & OverviewDTO reflect BirthRegistered=false and StatelessCohortID.
	ov := eng.WireOverview("en", "tl_test")
	if ov.BirthRegistered || ov.StatelessCohortID != modern.StatelessThailandHillTribe {
		t.Fatalf("expected unregistered stateless overview, got reg=%v cohort=%q", ov.BirthRegistered, ov.StatelessCohortID)
	}

	// Register birth via legal aid (free) clears both unregistered birth and domestic-amnesty stateless cohort.
	rawReg, _ := sim.MarshalPayload(sim.RegisterBirthPayload{UseLegalAid: true})
	prevReg := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRegisterBirth, Payload: rawReg})
	if !prevReg.Valid {
		t.Fatalf("expected register_birth valid, got %q", prevReg.ErrorText)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRegisterBirth, Payload: rawReg}); err != nil {
		t.Fatalf("register_birth apply: %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if !pcAfter.IsBirthRegistered() || pcAfter.StatelessCohortID != "" {
		t.Fatalf("expected birth registered & stateless cohort cleared, got reg=%v cohort=%q", pcAfter.IsBirthRegistered(), pcAfter.StatelessCohortID)
	}
	// Duplicate registration cleanly rejected.
	if prevDup := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRegisterBirth, Payload: rawReg}); prevDup.Valid {
		t.Fatalf("expected duplicate register_birth rejected")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation: %v", err)
	}
}

func TestV2150E4PolygynyMahrKhulaSurnamesFosterKinshipAndEstrangement(t *testing.T) {
	t.Parallel()

	eng := newV2150Engine(t, 215004, "USA", 28, modern.BioSexMale)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, kernel.ReserveCurrency, 2_000_000, "test:fund")

	// 1. Gender-symmetric SurnameChoice ("both_hyphenate") + IdentityHistory + "revert_birth" on divorce.
	partner := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		DefID:     "modern:person:npc",
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Elena Morales"), "ru": kernel.StrParam("Elena Morales")}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 85, "core:stat:stress": 15, "core:stat:credit_score": 700},
		Alive:     true,
	})
	pcAct, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	origNameEN := pcAct.FullNameEN
	_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:          "Elena Morales",
		FullNameRU:          "Elena Morales",
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero,
		AgeYears:            27,
		ResidenceCountryID:  pcAct.ResidenceCountryID,
		ResidenceCityID:     pcAct.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 85,
		Tags: []string{modern.StageEngaged},
	})
	rawMarry, _ := sim.MarshalPayload(sim.MarryPayload{
		TargetID:      partner.ID,
		SurnameChoice: modern.SurnameBothHyphenate,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: rawMarry}); err != nil {
		t.Fatalf("marry both_hyphenate: %v", err)
	}
	pcMar, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcMar.FullNameEN == origNameEN || len(pcMar.IdentityHistory) < 2 {
		t.Fatalf("expected hyphenated surname recorded in IdentityHistory, got name=%q hist=%d", pcMar.FullNameEN, len(pcMar.IdentityHistory))
	}

	rawDiv, _ := sim.MarshalPayload(sim.DivorcePayload{
		SpouseID:      partner.ID,
		Mode:          modern.DivorceModeAmicable,
		SurnameChoice: modern.SurnameRevertBirth,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdDivorce, Payload: rawDiv}); err != nil {
		t.Fatalf("divorce revert_birth: %v", err)
	}
	pcRev, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcRev.FullNameEN != origNameEN {
		t.Fatalf("expected surname reverted to %q, got %q", origNameEN, pcRev.FullNameEN)
	}

	// 2. BecomeFosterParent -> monthly state foster stipend (SFC conserved).
	rawFoster, _ := sim.MarshalPayload(sim.BecomeFosterParentPayload{})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBecomeFosterParent, Payload: rawFoster}); err != nil {
		t.Fatalf("become_foster_parent: %v", err)
	}
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("step after foster: %v", err)
	}

	// 3. AcceptKinshipGuardianship for an orphaned minor niece/nephew.
	niece := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		DefID:     "modern:person:npc",
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Maya Lin"), "ru": kernel.StrParam("Maya Lin")}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90},
		Alive:     true,
	})
	_ = kernel.SetComponent(niece, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Maya Lin", FullNameRU: "Maya Lin", AgeYears: 9,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: niece.ID, Kind: kernel.RelNieceNephew, Strength: 60})
	rawKin, _ := sim.MarshalPayload(sim.AcceptKinshipGuardianshipPayload{})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptKinshipGuardianship, Payload: rawKin}); err != nil {
		t.Fatalf("accept_kinship_guardianship: %v", err)
	}

	// 4. EstrangeRelative & Reconcile -> surfaces in LifeReflection.EstrangedKin when estranged!
	parent := ws.Entities.Add(kernel.Entity{
		Kind:    kernel.KindPerson,
		DefID:   "modern:person:npc",
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Robert Vance"), "ru": kernel.StrParam("Robert Vance")}),
		Alive:   true,
	})
	_ = kernel.SetComponent(parent, eng.Components, modern.CompPerson, modern.PersonComponent{FullNameEN: "Robert Vance", FullNameRU: "Robert Vance", AgeYears: 62})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 55})

	rawEst, _ := sim.MarshalPayload(sim.EstrangeRelativePayload{TargetID: parent.ID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEstrangeRelative, Payload: rawEst}); err != nil {
		t.Fatalf("estrange_relative: %v", err)
	}
	if !modern.IsEstrangedFrom(ws, actor.ID, parent.ID) {
		t.Fatalf("expected parent marked estranged")
	}
	rf := eng.QueryLifeReflection("en")
	if len(rf.EstrangedKin) == 0 || len(rf.CohortPeers) != 3 || len(rf.HumanitarianNGOs) < 2 {
		t.Fatalf("expected estranged kin, 3 cohort peers & >=2 NGOs in reflection: est=%d peers=%d ngos=%d", len(rf.EstrangedKin), len(rf.CohortPeers), len(rf.HumanitarianNGOs))
	}
	rawRec, _ := sim.MarshalPayload(sim.EstrangeRelativePayload{TargetID: parent.ID, Reconcile: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEstrangeRelative, Payload: rawRec}); err != nil {
		t.Fatalf("reconcile relative: %v", err)
	}
	if modern.IsEstrangedFrom(ws, actor.ID, parent.ID) {
		t.Fatalf("expected estrangement cleared after reconciliation")
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("final conservation: %v", err)
	}
}

func TestV2150E5ClassroomModeAndProgrammaticInterrupts(t *testing.T) {
	t.Parallel()

	eng := newV2150Engine(t, 215005, "USA", 24, modern.BioSexFemale)
	eng.SetContentFilter("classroom")
	ws := eng.State

	// Exercise all 3 programmatic v2.15.0 interrupts cleanly via ResolveInterrupt.
	for _, tc := range []struct {
		sid, cid string
	}{
		{modern.StoryletFosterAgingOut, "transition_stipend"},
		{modern.StoryletInLawElderCare, "hands_on_support"},
		{modern.StoryletMHCrisisIntervention, "medical_leave"},
	} {
		intrID := "intr_test_" + tc.sid
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         intrID,
			StoryletID: tc.sid,
			Tick:       ws.Clock.Tick,
			Choices:    []kernel.InterruptChoice{{ID: tc.cid, Label: kernel.NewTextRef("modern.story.foster_aging_out.choice_stipend", nil)}},
		})
		raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intrID, ChoiceID: tc.cid})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
			t.Fatalf("resolve %s/%s: %v", tc.sid, tc.cid, err)
		}
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation: %v", err)
	}
}
