package health

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestHealthV0213GranularMentalHealthMedRemissionAndIsolation(t *testing.T) {
	t.Parallel()

	ws, reg, _, countryID, cityID := setupHealthTestWorld(21344)
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		statHealth: 85, statStress: 38,
	}})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 2_000_000, "cash")
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: countryID, ResidenceCityID: cityID, BandwidthCap: 100,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		TherapyActive:       true,
		TherapyStreakMonths: 5,
		PsychMedActive:      true,
		Chronics: []modern.ChronicCondition{
			{Kind: modern.MHKindDepression, Stage: "undiagnosed", Severity: 0.5, OnsetTick: 1},
		},
	})

	sys := New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Run 2 months: PsychMed should charge $75/mo (OOP-scaled) and stabilize undiagnosed depression -> managed without draining physical HP.
	for tick := kernel.Tick(1); tick <= 2; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation broken: %v", err)
	}
	hc1, _, _ := kernel.GetComponent[modern.HealthComponent](actor, reg, modern.CompHealth)
	if hc1.PsychMedStreakMonths != 2 || hc1.SocialIsolationMonths != 2 {
		t.Fatalf("expected psych med streak 2 and isolation 2, got %+v", hc1)
	}
	if dep, ok := modern.HasChronic(&hc1, modern.MHKindDepression); ok && dep.Stage == "undiagnosed" {
		t.Fatalf("expected psych med streak >= 2 to stabilize depression to managed (or remit)")
	}
	if actor.BaseStats[statHealth] < 84.5 {
		t.Fatalf("expected mental health track NOT to apply physical -0.30 HP wear, got hp=%v", actor.BaseStats[statHealth])
	}

	// Add 2 close supportive friends (strength >= 55) and verify SocialIsolationMonths clears & remission completes over time.
	for i := 0; i < 2; i++ {
		f := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: f.ID, Kind: kernel.RelFriend, Symmetric: true, Strength: 75})
	}
	remitted := false
	for tick := kernel.Tick(3); tick <= 36; tick++ {
		ws.Clock.Tick = tick
		actor.BaseStats[statStress] = 28
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		hcNow, _, _ := kernel.GetComponent[modern.HealthComponent](actor, reg, modern.CompHealth)
		if !modern.HasAnyMentalHealthCondition(&hcNow) {
			remitted = true
			break
		}
	}
	if !remitted {
		t.Fatal("expected combined therapy + psych med + social ties to achieve remission within 36m")
	}

	// Verify shortfall auto-pauses PsychMed cleanly.
	bal := ws.Ledger.Balance(actor.ID, "usd")
	if bal > 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, countryID, "usd", bal, "drain", false)
	}
	ws.Clock.Tick++
	_ = sys.Tick(ctx)
	hcPaused, _, _ := kernel.GetComponent[modern.HealthComponent](actor, reg, modern.CompHealth)
	if hcPaused.PsychMedActive {
		t.Fatal("expected PsychMedActive paused on $0 cash shortfall")
	}
}
