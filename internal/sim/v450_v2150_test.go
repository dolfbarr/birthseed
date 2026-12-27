package sim

import (
	"encoding/json"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func TestV450V2150CommandsSurnamesAndInterrupts(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(4582, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     28,
		StartingCashUSD: 15_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	setPC := func(fn func(*modern.PersonComponent)) {
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		fn(&pc)
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	}

	// 1. register_birth: bad JSON, age<14, already registered, non-domestic stateless blocked, legal aid, paid + clear domestic stateless.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRegisterBirth, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad register_birth JSON must fail")
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 10 })
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdRegisterBirth}); p.Valid || p.Status != wire.ActionStatusAgeLocked {
		t.Fatalf("age < 14 register_birth preview = %+v", p)
	}
	setPC(func(pc *modern.PersonComponent) {
		pc.AgeYears = 28
		pc.BirthUnregistered = false
		pc.StatelessCohortID = ""
	})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdRegisterBirth}); p.Valid || p.Status != wire.ActionStatusCompleted {
		t.Fatalf("already registered preview = %+v", p)
	}
	// Stateless cohort where domestic registration is not available while registered -> blocked.
	setPC(func(pc *modern.PersonComponent) {
		pc.StatelessCohortID = modern.StatelessRohingya
		pc.BirthUnregistered = false
	})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdRegisterBirth}); p.Valid || p.Status != wire.ActionStatusBlocked {
		t.Fatalf("non-domestic stateless preview = %+v", p)
	}
	// Unregistered + legal aid (free) -> registers cleanly.
	setPC(func(pc *modern.PersonComponent) { pc.StatelessCohortID = ""; pc.BirthUnregistered = true })
	aidRaw, _ := MarshalPayload(RegisterBirthPayload{UseLegalAid: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRegisterBirth, Payload: aidRaw}); err != nil {
		t.Fatalf("register_birth legal aid: %v", err)
	}
	// Paid late birth registration + domestic stateless cohort clearance.
	setPC(func(pc *modern.PersonComponent) {
		pc.BirthUnregistered = true
		pc.StatelessCohortID = modern.StatelessThailandHillTribe
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRegisterBirth}); err != nil {
		t.Fatalf("register_birth paid: %v", err)
	}
	pcReg, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if !pcReg.IsBirthRegistered() {
		t.Fatal("birth should be registered after CmdRegisterBirth")
	}

	// 2. become_foster_parent: bad JSON, age<25/incarcerated/emergency housing prereq, happy path placing foster child + RelGuardian.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdBecomeFosterParent, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad become_foster_parent JSON must fail")
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 22 })
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdBecomeFosterParent}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("age < 25 foster preview = %+v", p)
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 28 })
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdBecomeFosterParent}); err != nil {
		t.Fatalf("become_foster_parent: %v", err)
	}
	if len(ws.Graph.Outgoing(actor.ID, kernel.RelGuardian)) == 0 {
		t.Fatal("expected RelGuardian edge after become_foster_parent")
	}

	// 3. accept_kinship_guardianship: bad JSON, underage, no orphaned kin, auto-discover orphaned niece/nephew, explicit target, already guarded blocked.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAcceptKinshipGuardianship, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad kinship JSON must fail")
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 16 })
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdAcceptKinshipGuardianship}); p.Valid || p.Status != wire.ActionStatusAgeLocked {
		t.Fatalf("underage kinship preview = %+v", p)
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 28 })
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdAcceptKinshipGuardianship}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("no orphaned kin preview = %+v", p)
	}
	// Create orphaned minor niece + non-orphan minor (with living parent) to verify filter.
	orphan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(orphan, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 9})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: orphan.ID, Kind: kernel.RelNieceNephew})
	nonOrphan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	livParent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(nonOrphan, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 8})
	ws.Graph.Add(kernel.Relation{From: nonOrphan.ID, To: livParent.ID, Kind: kernel.RelParent})
	rawNonOrp, _ := MarshalPayload(AcceptKinshipGuardianshipPayload{TargetChildID: nonOrphan.ID})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdAcceptKinshipGuardianship, Payload: rawNonOrp}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("non-orphan target preview = %+v", p)
	}
	// Auto-discover orphan and accept kinship guardianship.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAcceptKinshipGuardianship}); err != nil {
		t.Fatalf("accept_kinship_guardianship auto: %v", err)
	}
	// Re-applying with same orphan fails since already under actor's guardianship.
	rawOrp, _ := MarshalPayload(AcceptKinshipGuardianshipPayload{TargetChildID: orphan.ID})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdAcceptKinshipGuardianship, Payload: rawOrp}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("already-guarded orphan preview = %+v", p)
	}

	// 4. estrange_relative: bad JSON, underage, invalid target/self/unrelated, estrange (clears ParentCarePlan), reconcile.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEstrangeRelative, Payload: json.RawMessage("{bad")}); err == nil {
		t.Fatal("bad estrange_relative JSON must fail")
	}
	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parent, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 62})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 70})
	setPC(func(pc *modern.PersonComponent) {
		pc.AgeYears = 16
		pc.ParentCarePlans = []modern.ParentCarePlan{{ParentID: parent.ID, Mode: modern.ParentCareHandsOn}}
	})
	rawEst, _ := MarshalPayload(EstrangeRelativePayload{TargetID: parent.ID})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdEstrangeRelative, Payload: rawEst}); p.Valid || p.Status != wire.ActionStatusAgeLocked {
		t.Fatalf("underage estrange preview = %+v", p)
	}
	setPC(func(pc *modern.PersonComponent) { pc.AgeYears = 28 })
	rawSelf, _ := MarshalPayload(EstrangeRelativePayload{TargetID: actor.ID})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdEstrangeRelative, Payload: rawSelf}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("self estrange preview = %+v", p)
	}
	rawUnrel, _ := MarshalPayload(EstrangeRelativePayload{TargetID: 999999})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: CmdEstrangeRelative, Payload: rawUnrel}); p.Valid || p.Status != wire.ActionStatusPrereq {
		t.Fatalf("unrelated estrange preview = %+v", p)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEstrangeRelative, Payload: rawEst}); err != nil {
		t.Fatalf("estrange_relative: %v", err)
	}
	if !modern.IsEstrangedFrom(ws, actor.ID, parent.ID) {
		t.Fatal("parent should be estranged after CmdEstrangeRelative")
	}
	pcPostEst, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pcPostEst.ParentCarePlans) != 0 {
		t.Fatal("estranging parent should remove active ParentCarePlan for that parent")
	}
	rawRec, _ := MarshalPayload(EstrangeRelativePayload{TargetID: parent.ID, Reconcile: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEstrangeRelative, Payload: rawRec}); err != nil {
		t.Fatalf("reconcile relative: %v", err)
	}
	if modern.IsEstrangedFrom(ws, actor.ID, parent.ID) {
		t.Fatal("parent should no longer be estranged after reconcile")
	}

	// 5. applyMaritalSurnameChoice across all 6 surname policies + default shared_family fallback.
	partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	aPC := modern.PersonComponent{FullNameEN: "Anna Smith", FullNameRU: "Анна Смит", BiologicalSex: modern.BioSexFemale}
	pPC := modern.PersonComponent{FullNameEN: "John Miller", FullNameRU: "Джон Миллер", BiologicalSex: modern.BioSexMale}
	_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, pPC)
	if applyMaritalSurnameChoice(ws, eng.Components, actor, &aPC, partner, &pPC, "USA", modern.SurnameKeep) {
		t.Fatal("SurnameKeep should not change surnames")
	}
	if !applyMaritalSurnameChoice(ws, eng.Components, actor, &aPC, partner, &pPC, "USA", modern.SurnameTakePartner) {
		t.Fatal("SurnameTakePartner should update actor surname")
	}
	if !applyMaritalSurnameChoice(ws, eng.Components, actor, &aPC, partner, &pPC, "USA", modern.SurnameRevertBirth) {
		t.Fatal("SurnameRevertBirth should revert actor surname")
	}
	if !applyMaritalSurnameChoice(ws, eng.Components, actor, &aPC, partner, &pPC, "USA", modern.SurnamePartnerTakesSelf) {
		t.Fatal("SurnamePartnerTakesSelf should update partner surname")
	}
	pPC.FullNameEN, pPC.FullNameRU = "John Miller", "Джон Миллер"
	if !applyMaritalSurnameChoice(ws, eng.Components, actor, &aPC, partner, &pPC, "USA", modern.SurnameBothHyphenate) {
		t.Fatal("SurnameBothHyphenate should hyphenate surnames")
	}
	aPC.FullNameEN, aPC.FullNameRU = "Anna Smith", "Анна Смит"
	pPC.FullNameEN, pPC.FullNameRU = "John Miller", "Джон Миллер"
	if !applyMaritalSurnameChoice(ws, eng.Components, actor, &aPC, partner, &pPC, "USA", modern.SurnameMatrilineal) {
		t.Fatal("SurnameMatrilineal should update male partner surname")
	}
	pPC.FullNameEN, pPC.FullNameRU = "John Miller", "Джон Миллер"
	if !applyMaritalSurnameChoice(ws, eng.Components, actor, &aPC, partner, &pPC, "USA", "") {
		t.Fatal("default shared_family USA should update surname")
	}

	// 6. resolveV2150ProgrammaticInterrupt across StoryletFosterAgingOut, StoryletInLawElderCare, StoryletMHCrisisIntervention, unknown.
	tctx := &kernel.TickContext{State: ws, Components: eng.Components}
	inLaw := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: inLaw.ID, Kind: kernel.RelInLaw, Strength: 50})
	for _, ch := range []string{"transition_stipend", "independent_housing", "adult_adoption_tie"} {
		if !eng.resolveV2150ProgrammaticInterrupt(tctx, kernel.PendingInterrupt{StoryletID: modern.StoryletFosterAgingOut}, ch) {
			t.Fatalf("StoryletFosterAgingOut/%s returned false", ch)
		}
	}
	for _, ch := range []string{"share_care_cost", "hands_on_support", "decline_politely"} {
		if !eng.resolveV2150ProgrammaticInterrupt(tctx, kernel.PendingInterrupt{StoryletID: modern.StoryletInLawElderCare, TargetID: inLaw.ID}, ch) {
			t.Fatalf("StoryletInLawElderCare/%s returned false", ch)
		}
	}
	for _, ch := range []string{"medical_leave", "reach_out", "defer"} {
		if !eng.resolveV2150ProgrammaticInterrupt(tctx, kernel.PendingInterrupt{StoryletID: modern.StoryletMHCrisisIntervention}, ch) {
			t.Fatalf("StoryletMHCrisisIntervention/%s returned false", ch)
		}
	}
	if eng.resolveV2150ProgrammaticInterrupt(tctx, kernel.PendingInterrupt{StoryletID: "unknown_v2150"}, "x") {
		t.Fatal("unknown storylet must return false")
	}
}
