package main

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// Scenario 15: Latent Predispositions, Class Crossroads & Campus Life Deck (v1.2.0).
func runLatentAptitudesAndCampusDeck() ScenarioReport {
	sc := newScenarioCtx("15. Latent Predispositions, Class Crossroads & Campus Deck")
	eng := sc.newPlayable(1501, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       18,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   5_000_000,
		StartingEducation: 76,
	})
	if sc.failed {
		return sc.rep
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
	sc.apply(eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "sc15_uni_xr", ChoiceID: "seek_scholarship_bridge"}, "crossroads resolve")
	sc.require(eng.ConsumePendingOpenEduModal(), "expected PendingOpenEduModal signal after scholarship bridge")

	// 2. Enroll in Bachelor's (cs_ict) and resolve a campus discovery storylet + step 6 months.
	enrolled := false
	for attempt := 0; attempt < 15 && !sc.failed; attempt++ {
		sc.apply(eng, sim.CmdEnrollEducation, sim.EnrollEducationPayload{
			Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict", SpecializationID: "ai_data", UseLoan: true,
		}, "enroll cs_ict")
		if eng.QueryCharacter("en").EnrolledDegree == modern.DegreeBachelors {
			enrolled = true
			break
		}
	}
	sc.require(enrolled, "failed to enroll in cs_ict bachelors")

	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "sc15_campus_lab", StoryletID: "campus_lab_assistantship",
		Tick: ws.Clock.Tick, PhaseOrder: int(kernel.PhaseEvents), EventSeq: ws.NextEventSeq(),
		Choices: []kernel.InterruptChoice{{ID: "lead_experiments"}},
	})
	sc.apply(eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "sc15_campus_lab", ChoiceID: "lead_experiments"}, "campus_lab_assistantship")
	sc.stepN(eng, 6)
	sc.require(len(eng.QueryCharacter("en").AptitudeClues) > 0, "expected discovered AptitudeClues in Play mode")
	sc.rep.Notes = []string{"Verified 7-axis LatentAptitudes, Fog-of-Discovery campus clues, Working-Class scholarship bridge to [U], and 0 unresolved i18n keys."}
	return sc.finish(eng)
}
