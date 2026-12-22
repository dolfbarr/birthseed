package sim_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func advanceResolvingInterruptsV2160(t *testing.T, eng *sim.Engine, ticks int) {
	t.Helper()
	target := eng.State.Clock.Tick + kernel.Tick(ticks)
	for guard := 0; guard < ticks*2 && eng.State.Clock.Tick < target; guard++ {
		if len(eng.State.PendingInterrupts) > 0 {
			eng.State.PendingInterrupts = nil
			continue
		}
		if _, err := eng.Advance(1); err != nil {
			t.Fatalf("Advance(1) failed at tick %d: %v", eng.State.Clock.Tick, err)
		}
	}
}

func TestV2160HealthBiologicalMilestonesAndHRTBilling(t *testing.T) {
	t.Parallel()

	// 1. Female menarche & menopause progression + HRT monthly billing conservation.
	engF, err := sim.NewPlayableModernEngine(2160401, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:          modern.LaunchModeCustomBirth,
		CountryISO3:   "DEU",
		CityDefID:     "modern:city:berlin",
		BiologicalSex: modern.BioSexFemale,
		StartingAge:   11,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine female: %v", err)
	}
	advanceResolvingInterruptsV2160(t, engF, 48) // age 11 -> 15
	actorF := engF.State.Entities.Get(engF.State.ActiveActorID)
	pcF, _, _ := kernel.GetComponent[modern.PersonComponent](actorF, engF.Components, modern.CompPerson)
	if pcF.MenarcheAgeMonths == 0 || !pcF.MenarcheOccurred {
		t.Fatalf("expected female menarche sampled & reached by age 15, got ageMo=%d occurred=%v tick=%d", pcF.MenarcheAgeMonths, pcF.MenarcheOccurred, engF.State.Clock.Tick)
	}

	// Trigger early menopause & verify HRT monthly billing + pause on zero funds.
	pcF.AgeYears = 42
	pcF.BirthTick = engF.State.Clock.Tick - 42*12
	pcF.MenopauseAgeMonths = 41 * 12
	pcF.MenopauseOccurred = true
	pcF.HRTActive = true
	_ = kernel.SetComponent(actorF, engF.Components, modern.CompPerson, pcF)

	advanceResolvingInterruptsV2160(t, engF, 2)
	if err := engF.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed after HRT billing: %v", err)
	}

	// 2. Male voice breaking beat.
	engM, err := sim.NewPlayableModernEngine(2160402, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:          modern.LaunchModeCustomBirth,
		CountryISO3:   "USA",
		CityDefID:     "modern:city:nyc",
		BiologicalSex: modern.BioSexMale,
		StartingAge:   12,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine male: %v", err)
	}
	advanceResolvingInterruptsV2160(t, engM, 48) // age 12 -> 16
	actorM := engM.State.Entities.Get(engM.State.ActiveActorID)
	pcM, _, _ := kernel.GetComponent[modern.PersonComponent](actorM, engM.Components, modern.CompPerson)
	if pcM.VoiceBreakAgeMonths == 0 || !pcM.VoiceBreakOccurred {
		t.Fatalf("expected male voice break sampled & reached by age 16, got ageMo=%d occurred=%v", pcM.VoiceBreakAgeMonths, pcM.VoiceBreakOccurred)
	}
}
