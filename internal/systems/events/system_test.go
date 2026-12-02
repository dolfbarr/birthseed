package events_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/events"
)

func TestEventsDirectorCriticalAmbientAndAutoPilotGuardrail(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(31, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 50_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", HouseholdPoolID: hh.ID})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 80, "core:stat:stress": 90, "core:stat:education": 40, "core:stat:reputation": 10, "core:stat:credit_score": 650,
	}})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 25, ResidenceCountryID: country.ID, AutoPilotGuardrails: true,
	})
	ws.ActiveActorID = actor.ID

	storylets := []modern.StoryletDef{
		{
			ID: "burnout", TitleKey: "t1", BodyKey: "b1", Category: "health", Critical: true, CooldownTicks: 12,
			MinAge: 18, MaxAge: 90, MinStress: 85, Weight: 1.0,
			Choices: []modern.StoryletChoiceDef{{ID: "rest", LabelKey: "c1", CostUSD: 0}},
		},
		{
			ID: "windfall", TitleKey: "t2", BodyKey: "b2", Category: "career", Critical: false, CooldownTicks: 1,
			MinAge: 18, MaxAge: 90, Weight: 10.0,
			Choices: []modern.StoryletChoiceDef{{ID: "take", LabelKey: "c2", CashDeltaUSD: 100_000, EducationDelta: 2}},
		},
		{
			ID: "bankrupt_only", TitleKey: "t3", BodyKey: "b3", Category: "finance", Critical: true,
			RequireBankrupt: true, Weight: 1.0,
			Choices: []modern.StoryletChoiceDef{{ID: "ok", LabelKey: "c3"}},
		},
	}

	sys := events.New(storylets)
	if sys.Name() != "events" || sys.Phase() != kernel.PhaseEvents {
		t.Fatal("unexpected events metadata")
	}
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// 1. 12m Auto-Pilot Guardrail pauses immediately when stress >= 85.
	ws.Clock.Cadence = kernel.CadenceYearly
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("guardrail tick: %v", err)
	}
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "autopilot_guardrail" {
		t.Fatalf("expected autopilot_guardrail interrupt, got %+v", ws.PendingInterrupts)
	}

	// 2. Switch to 3m quarterly cadence: critical burnout storylet + ambient windfall fire cleanly.
	ws.PendingInterrupts = nil
	ws.Clock.Cadence = kernel.CadenceQuarterly
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("storylet tick: %v", err)
	}
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "burnout" {
		t.Fatalf("expected burnout critical interrupt, got %+v", ws.PendingInterrupts)
	}
	if ws.Ledger.Balance(actor.ID, "usd") != 100_000 || actor.BaseStats["core:stat:education"] != 42 {
		t.Fatalf("expected ambient windfall applied: bal=%d edu=%f", ws.Ledger.Balance(actor.ID, "usd"), actor.BaseStats["core:stat:education"])
	}

	// 3. Cooldown prevents duplicate critical interrupt on next tick; bankrupt storylet fires when bankrupt.
	ws.PendingInterrupts = nil
	ws.Clock.Tick = 2
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.BankruptUntilTick = 30
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("bankrupt storylet tick: %v", err)
	}
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "bankrupt_only" {
		t.Fatalf("expected bankrupt_only interrupt, got %+v", ws.PendingInterrupts)
	}

	// 4. Exercise filter mismatches (MinAge, MaxAge, MaxHealth, MinNetWorthUSD), arrears guardrail, and dead/no actor guards.
	extra := events.New([]modern.StoryletDef{
		{ID: "age_lo", MinAge: 50, Weight: 1.0, Critical: true, Choices: []modern.StoryletChoiceDef{{ID: "a"}}},
		{ID: "age_hi", MaxAge: 20, Weight: 1.0, Critical: true, Choices: []modern.StoryletChoiceDef{{ID: "a"}}},
		{ID: "hp_low", MaxHealth: 20, Weight: 1.0, Critical: true, Choices: []modern.StoryletChoiceDef{{ID: "a"}}},
		{ID: "rich", MinNetWorthUSD: 999_999_999, Weight: 1.0, Critical: true, Choices: []modern.StoryletChoiceDef{{ID: "a"}}},
	})
	ws.PendingInterrupts = nil
	ws.Clock.Tick = 10
	ws.Clock.Cadence = kernel.CadenceYearly
	actor.BaseStats["core:stat:stress"] = 10
	actor.BaseStats["core:stat:health"] = 80
	_ = ws.Ledger.Transfer(10, actor.ID, hh.ID, "usd", ws.Ledger.Balance(actor.ID, "usd"), "drain", false)
	ws.Contracts.Add(kernel.Contract{Kind: "debt", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt, Payer: actor.ID, Payee: hh.ID, Resource: "usd", Amount: 100, ArrearsAmount: 500, Active: true})
	_ = extra.Tick(ctx)
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "autopilot_guardrail" {
		t.Fatalf("expected arrears autopilot_guardrail, got %+v", ws.PendingInterrupts)
	}
	ws.Clock.Cadence = kernel.CadenceQuarterly
	ws.PendingInterrupts = nil
	_ = extra.Tick(ctx)
	ws.ActiveActorID = 0
	_ = extra.Tick(ctx)
	ws.ActiveActorID = actor.ID
	actor.Alive = false
	_ = extra.Tick(ctx)
}
