package main

import (
	"fmt"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// Scenario 13: Medical & Surgical Pipeline (RUS Ординатура + DEU 48m GEM + Surgical Residency Gate + SFC).
func runMedicalAndSurgicalPipeline() ScenarioReport {
	rep := ScenarioReport{
		Name:   "13. Medical & Surgical Pipeline (GEM, Residency & Board Cert)",
		Passed: true,
	}
	eng, err := sim.NewPlayableModernEngine(1301, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       23,
		CountryISO3:       "RUS",
		CityDefID:         "modern:city:moscow",
		StartingCashUSD:   8_000_000,
		StartingEducation: 84,
	})
	if err != nil {
		return failReport(&rep, fmt.Sprintf("init: %v", err))
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "natural_sciences", CountryISO3: "RUS"}}
	pc.Degrees = []string{modern.DegreeBachelors}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Verify 48m GEM credit in RUS for Natural Sciences BA.
	cat := eng.QueryEducationCatalog("ru")
	gemOK := false
	for _, d := range cat.Degrees {
		if d.Tier == modern.DegreeProfessional && d.GEMEligible && d.DurationMonths == 48 {
			gemOK = true
		}
	}
	if !gemOK {
		return failReport(&rep, "expected 48m GEM credit for STEM BA in RUS")
	}

	// Complete MD + Medical Board License + 36m CIS Surgical Ординатура -> unlock Attending Surgeon!
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.EarnedDegrees = append(pc.EarnedDegrees, modern.EarnedDegree{
		Tier: modern.DegreeProfessional, MajorID: "medicine_clinical", SpecializationID: "surgery", CountryISO3: "RUS",
	})
	pc.Degrees = append(pc.Degrees, modern.DegreeProfessional)
	pc.ClinicalTraining = &modern.ClinicalTrainingProgress{
		Track: "surgery", CountryISO3: "RUS", CompletedMonths: 34, RequiredMonths: 36,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if actor.Tags == nil {
		actor.Tags = make(map[string]bool)
	}
	actor.Tags["licensed_md"] = true

	var healthFirmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fc, okF, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(fid), eng.Components, modern.CompFirm)
		if okF && fc.SectorID == "healthcare" {
			healthFirmID = fid
			break
		}
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: healthFirmID, EmployerCountryID: pc.ResidenceCountryID, EmployerCityID: pc.ResidenceCityID,
		CareerDefID: "surgical_resident", SectorID: "healthcare", TrackID: "medicine", Rung: 2,
		MonthlySalary: 250_000, Currency: "rub", BandwidthCost: 58, Performance: 84,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: healthFirmID, Kind: kernel.RelEmployedBy, CreatedAt: ws.Clock.Tick})

	// Attending Surgeon must be blocked until surgical residency completes.
	rawSurg, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "attending_surgeon"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawSurg}); prev.Valid {
		return failReport(&rep, "attending_surgeon should be blocked before surgical residency finishes")
	}
	for i := 0; i < 3; i++ {
		if _, err := eng.StepOneTick(); err != nil {
			return failReport(&rep, fmt.Sprintf("step %d: %v", i, err))
		}
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
		}
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawSurg}); !prev.Valid {
		return failReport(&rep, fmt.Sprintf("attending_surgeon still blocked after 36m surgical residency: %s", prev.ErrorText))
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
	rep.Notes = []string{"Verified 48m GEM credit, 36m CIS surgical residency progression, Attending Surgeon gate, and 0 unresolved i18n keys."}
	return rep
}

// Scenario 14: Legal & Judicial Pipeline (Civil-Law MA, Clerkship, Bar, Bench Separation of Powers & Layoff Immunity).
func runLegalAndJudicialPipeline() ScenarioReport {
	rep := ScenarioReport{
		Name:   "14. Legal & Judicial Pipeline (Civil-Law MA, Bar, Bench & Ethics)",
		Passed: true,
	}
	eng, err := sim.NewPlayableModernEngine(1401, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       28,
		CountryISO3:       "RUS",
		CityDefID:         "modern:city:moscow",
		StartingCashUSD:   10_000_000,
		StartingEducation: 86,
	})
	if err != nil {
		return failReport(&rep, fmt.Sprintf("init: %v", err))
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeMasters, MajorID: "law_jurisprudence", SpecializationID: "litigation", CountryISO3: "RUS"}}
	pc.Degrees = []string{modern.DegreeBachelors, modern.DegreeMasters}
	pc.CareerHistory = []modern.TrackExperience{{TrackID: "law", SectorID: "legal", TotalMonths: 60, PeakRung: 3}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Verify both bar_exam_license and judicial_exam_license are unlocked with Law MA + 60m experience.
	for _, licID := range []string{"bar_exam_license", "judicial_exam_license"} {
		rawLic, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: licID})
		if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLic}); !prev.Valid {
			return failReport(&rep, fmt.Sprintf("expected %s eligible: %s", licID, prev.ErrorText))
		}
	}

	// Seat actor as Trial Judge and verify Separation of Powers + layoff immunity across 6 ticks.
	var legalFirmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fc, okF, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(fid), eng.Components, modern.CompFirm)
		if okF && fc.SectorID == "legal" {
			legalFirmID = fid
			break
		}
	}
	if actor.Tags == nil {
		actor.Tags = make(map[string]bool)
	}
	actor.Tags["judicial_qualified"] = true
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: legalFirmID, EmployerCountryID: pc.ResidenceCountryID, EmployerCityID: pc.ResidenceCityID,
		CareerDefID: "trial_judge", SectorID: "legal", TrackID: "law", Rung: 4,
		MonthlySalary: 500_000, Currency: "rub", BandwidthCost: 50, Performance: 88, TenureMonths: 24,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: legalFirmID, Kind: kernel.RelEmployedBy, CreatedAt: ws.Clock.Tick})

	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "consumer", SeedCapital: 500_000})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz}); prev.Valid {
		return failReport(&rep, "sitting judge must be barred from starting business")
	}
	if note := eng.QueryCharacter("en").JudicialRestrictionNote; !strings.Contains(note, "Separation of Powers") {
		return failReport(&rep, fmt.Sprintf("missing judicial restriction notice: %q", note))
	}

	for i := 0; i < 6; i++ {
		if _, err := eng.StepOneTick(); err != nil {
			return failReport(&rep, fmt.Sprintf("step %d: %v", i, err))
		}
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			if intr.StoryletID == modern.StoryletCareerLayoffNotice {
				return failReport(&rep, "sitting judge received corporate layoff notice")
			}
			rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
		}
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
	rep.Notes = []string{"Verified Civil-Law MA parity, CIS Bar/Judicial exam gates, Separation of Powers, and judicial layoff immunity."}
	return rep
}
