package main

import (
	"fmt"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// Scenario 16 (v1.3.0): Active Parenting, Elder Care, Pet Inheritance & 3-Gen Literary Dynasty Saga.
func runActiveFamilyElderAndDynastySaga() ScenarioReport {
	rep := ScenarioReport{Name: "16. Active Parenting, Elder Care, Pet Custody & Dynasty Saga"}
	eng, err := sim.NewPlayableModernEngine(13099, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     36,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:ber",
		StartingCashUSD: 90_000_000,
	})
	if err != nil {
		rep.FailureReason = fmt.Sprintf("init engine: %v", err)
		return rep
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	addRel := func(name string, age int, kind string) kernel.EntityID {
		e := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: true, CreatedAt: ws.Clock.Tick,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam(name), "ru": kernel.StrParam(name)}),
			BaseStats: map[kernel.StatID]float64{
				"core:stat:health":    92,
				"core:stat:stress":    12,
				"core:stat:education": 55,
			},
		})
		_ = kernel.SetComponent(e, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: age, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
			CitizenshipCountryID: pc.CitizenshipCountryID, TaxResidencyCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: e.ID, Kind: kind, Strength: 80, CreatedAt: ws.Clock.Tick})
		if kind == kernel.RelChild {
			ws.Graph.Add(kernel.Relation{From: e.ID, To: actor.ID, Kind: kernel.RelParent, Strength: 80, CreatedAt: ws.Clock.Tick})
		}
		return e.ID
	}
	ch1 := addRel("Clara Weber", 10, kernel.RelChild)
	ch2 := addRel("Jonas Weber", 16, kernel.RelChild)
	par := addRel("Heinrich Weber", 78, kernel.RelParent)

	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Pets = append(hc.Pets, modern.PetRecord{ID: "pet_saga_1", Species: modern.PetSpeciesDog, NameKey: "modern.pet.name.dog_0", Health: 92})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

	apply := func(cmdType string, payload any) error {
		raw, _ := sim.MarshalPayload(payload)
		_, aErr := eng.Apply(kernel.CommandEnvelope{Type: cmdType, Payload: raw})
		return aErr
	}
	if err := apply(sim.CmdSetChildSchool, sim.SetChildSchoolPayload{ChildID: ch1, Plan: modern.ChildSchoolPrivate}); err != nil {
		rep.FailureReason = "child1 school: " + err.Error()
		return rep
	}
	if err := apply(sim.CmdSetChildFocus, sim.SetChildFocusPayload{ChildID: ch1, Focus: modern.ChildFocusSTEMCraft}); err != nil {
		rep.FailureReason = "child1 focus: " + err.Error()
		return rep
	}
	if err := apply(sim.CmdToggleChildExtra, sim.ToggleChildExtraPayload{ChildID: ch1, ExtraID: modern.ExtraRoboticsCoding, Enroll: true}); err != nil {
		rep.FailureReason = "child1 extra: " + err.Error()
		return rep
	}
	if err := apply(sim.CmdMentorChild, sim.MentorChildPayload{ChildID: ch1, Kind: modern.ParentMentorHomework}); err != nil {
		rep.FailureReason = "child1 mentor: " + err.Error()
		return rep
	}
	if err := apply(sim.CmdSetChildFocus, sim.SetChildFocusPayload{ChildID: ch2, Focus: modern.ChildFocusArtsCulture}); err != nil {
		rep.FailureReason = "child2 focus: " + err.Error()
		return rep
	}
	if err := apply(sim.CmdSetParentCare, sim.SetParentCarePayload{ParentID: par, Mode: modern.ParentCareInHomeAide}); err != nil {
		rep.FailureReason = "parent care: " + err.Error()
		return rep
	}

	for i := 0; i < 3; i++ {
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			_ = apply(sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
		}
		if _, err := eng.StepOneTick(); err != nil {
			rep.FailureReason = fmt.Sprintf("step %d: %v", i, err)
			return rep
		}
		rep.TicksExecuted++
	}
	for len(ws.PendingInterrupts) > 0 {
		intr := ws.PendingInterrupts[0]
		_ = apply(sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
	}

	// Pass to adult heir with pet inheritance & export Dynasty Saga in EN/RU.
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 66
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	ch2Ent := ws.Entities.Get(ch2)
	ch2PC, _, _ := kernel.GetComponent[modern.PersonComponent](ch2Ent, eng.Components, modern.CompPerson)
	ch2PC.AgeYears = 25
	_ = kernel.SetComponent(ch2Ent, eng.Components, modern.CompPerson, ch2PC)

	if err := apply(sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: ch2, PetCustodyOverride: modern.PetCustodyTransferHeir}); err != nil {
		rep.FailureReason = "pass to heir: " + err.Error()
		return rep
	}
	heirHC, _, _ := kernel.GetComponent[modern.HealthComponent](ch2Ent, eng.Components, modern.CompHealth)
	if len(heirHC.Pets) != 1 {
		rep.FailureReason = fmt.Sprintf("expected 1 inherited pet, got %d", len(heirHC.Pets))
		return rep
	}
	for _, lang := range []string{"en", "ru"} {
		md, _, err := eng.ExportBiographyWithOptions(lang, "md", "first_person", "dynasty_saga")
		if err != nil || len(md) == 0 || strings.Contains(string(md), "[missing:") {
			rep.FailureReason = fmt.Sprintf("dynasty saga export (%s) invalid: %v", lang, err)
			return rep
		}
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		rep.FailureReason = "conservation: " + err.Error()
		return rep
	}
	rep.FinalAge = 25
	rep.Passed = true
	return rep
}
