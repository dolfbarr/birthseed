package health

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/statsdb"
)

func TestReligionAbstinenceCongregationFloorAndCivilPartnerV131(t *testing.T) {
	t.Parallel()

	// 1. HabitAbstinenceLogOdds strictly lowers alcohol initiation odds for observant Muslims vs secular peers.
	obsDelta := modern.HabitAbstinenceLogOdds(modern.HabitAlcohol, modern.ReligionSunniIslam, modern.ReligiosityObservant)
	if obsDelta >= 0 {
		t.Fatalf("expected negative abstinence log-odds delta for observant Sunni alcohol, got %v", obsDelta)
	}
	secProb := statsdb.ComputeLogOddsProb(0.02, nil, 0.002, 0.18)
	relProb := statsdb.ComputeLogOddsProb(0.02, []statsdb.LogOddsFactor{{LabelKey: "modern.factor.belief", LogOddsDelta: obsDelta}}, 0.002, 0.18)
	if relProb >= secProb {
		t.Fatalf("expected religious abstinence prob (%v) < secular (%v)", relProb, secProb)
	}

	// 2. RelCivilPartner counts toward countSupportiveNonUsingContacts & Congregation sobriety floor runs cleanly inside System.Tick.
	ws, reg, _, countryID, cityID := setupHealthTestWorld(11310)
	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 85, statStress: 68},
	})
	partner := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 88, statStress: 15},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:             29,
		BandwidthCap:         100,
		Innate:               modern.DefaultInnateAttributes(),
		ResidenceCountryID:   countryID,
		ResidenceCityID:      cityID,
		CitizenshipCountryID: countryID,
		ReligionID:           string(modern.ReligionProtestant),
		UpbringingReligionID: string(modern.ReligionProtestant),
		Religiosity:          string(modern.ReligiosityObservant),
	})
	_ = kernel.SetComponent(partner, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 28})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Habits: []modern.HabitTrackState{{
			Kind:           modern.HabitSmoking,
			Stage:          modern.HabitStageRemission,
			ExposureMonths: 24,
			MonthsSober:    1,
		}},
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: partner.ID, Kind: kernel.RelCivilPartner, Symmetric: true, Strength: 75,
		Tags: []string{modern.StageCivilUnion},
	})

	if cnt := countSupportiveNonUsingContacts(ws, actor.ID); cnt != 1 {
		t.Fatalf("expected RelCivilPartner with strength 75 counted as supportive contact (1), got %d", cnt)
	}

	sys := New()
	bus := kernel.NewEventBus()
	for tick := kernel.Tick(1); tick <= 6; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
			t.Fatalf("health tick %d: %v", tick, err)
		}
	}
}
