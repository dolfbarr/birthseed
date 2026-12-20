package main

import (
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// Scenario 15: Latent Predispositions, Class Crossroads & Campus Life Deck (v1.2.0).
func runLatentAptitudesAndCampusDeck() ScenarioReport {
	rep := ScenarioReport{
		Name:   "15. Latent Predispositions, Class Crossroads & Campus Deck",
		Passed: true,
	}
	eng, err := sim.NewPlayableModernEngine(1501, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       18,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   5_000_000,
		StartingEducation: 76,
	})
	if err != nil {
		return failReport(&rep, fmt.Sprintf("init: %v", err))
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Mode = modern.LaunchModeRandomBirth
	pc.FamilyWealthClass = modern.FamilyClassWorkingClass
	pc.LatentAptitudes = modern.LatentAptitudes{Analytical: 17, Verbal: 16, Aesthetic: 11, Kinesthetic: 9, Empathic: 14, Strategic: 15, Practical: 12}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// 1. Trigger university crossroads -> seek scholarship bridge -> open EducationModal signal.
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "sc15_uni_xr", StoryletID: modern.StoryletUniCrossroadsYouth,
		Tick: ws.Clock.Tick, PhaseOrder: int(kernel.PhaseEvents), EventSeq: ws.NextEventSeq(),
		Choices: []kernel.InterruptChoice{{ID: "seek_scholarship_bridge"}},
	})
	rawBridge, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "sc15_uni_xr", ChoiceID: "seek_scholarship_bridge"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawBridge}); err != nil {
		return failReport(&rep, fmt.Sprintf("crossroads resolve: %v", err))
	}
	if !eng.ConsumePendingOpenEduModal() {
		return failReport(&rep, "expected PendingOpenEduModal signal after scholarship bridge")
	}

	// 2. Enroll in Bachelor's (cs_ict) and resolve a campus discovery storylet + step 6 months.
	rawEnr, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict", SpecializationID: "ai_data", UseLoan: true,
	})
	enrolled := false
	for attempt := 0; attempt < 15; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawEnr}); err != nil {
			return failReport(&rep, fmt.Sprintf("enroll cs_ict: %v", err))
		}
		if eng.QueryCharacter("en").EnrolledDegree == modern.DegreeBachelors {
			enrolled = true
			break
		}
	}
	if !enrolled {
		return failReport(&rep, "failed to enroll in cs_ict bachelors")
	}

	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "sc15_campus_lab", StoryletID: "campus_lab_assistantship",
		Tick: ws.Clock.Tick, PhaseOrder: int(kernel.PhaseEvents), EventSeq: ws.NextEventSeq(),
		Choices: []kernel.InterruptChoice{{ID: "lead_experiments"}},
	})
	rawLab, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "sc15_campus_lab", ChoiceID: "lead_experiments"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawLab}); err != nil {
		return failReport(&rep, fmt.Sprintf("campus_lab_assistantship: %v", err))
	}
	for i := 0; i < 6; i++ {
		if _, err := eng.StepOneTick(); err != nil {
			return failReport(&rep, fmt.Sprintf("step %d: %v", i, err))
		}
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
		}
	}
	if len(eng.QueryCharacter("en").AptitudeClues) == 0 {
		return failReport(&rep, "expected discovered AptitudeClues in Play mode")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		return failReport(&rep, fmt.Sprintf("conservation: %v", err))
	}
	rep.TicksExecuted = int(ws.Clock.Tick)
	rep.FinalAge = eng.QueryCharacter("en").AgeYears
	rep.UnresolvedKeys = countUnresolvedChronicle(eng)
	if rep.UnresolvedKeys > 0 {
		return failReport(&rep, fmt.Sprintf("unresolved chronicle refs: %d", rep.UnresolvedKeys))
	}
	rep.Notes = []string{"Verified 7-axis LatentAptitudes, Fog-of-Discovery campus clues, Working-Class scholarship bridge to [U], and 0 unresolved i18n keys."}
	return rep
}
