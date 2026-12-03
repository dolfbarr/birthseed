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

	// 5. Verify world-reflects-character reactive events (inflation, boom, recession, tech wave boost & disruption).
	actor.Alive = true
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "c1", Alive: true})
	country.BaseStats = map[kernel.StatID]float64{"modern:stat:gdp_growth": 0.02, "modern:stat:inflation": 0.09}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 24, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 99, SectorID: "tech"})
	twPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:techwaves", Alive: true})
	_ = kernel.SetComponent(twPool, reg, modern.CompTechWaves, modern.TechWavesComponent{
		Waves: []modern.TechWaveRecord{
			{ID: "ai_automation", Phase: modern.WavePhaseBoom, BoostSectorID: "tech", DisruptSectorID: "finance"},
		},
	})

	reactive := events.New(nil)
	ws.Clock.Tick = 3
	_ = reactive.Tick(ctx) // triggers world_inflation_hit
	country.BaseStats["modern:stat:inflation"] = 0.02
	country.BaseStats["modern:stat:gdp_growth"] = 0.045
	ws.Clock.Tick = 6
	_ = reactive.Tick(ctx) // triggers world_boom_hit
	country.BaseStats["modern:stat:gdp_growth"] = -0.02
	ws.Clock.Tick = 9
	_ = reactive.Tick(ctx) // triggers world_recession_hit
	country.BaseStats["modern:stat:gdp_growth"] = 0.02
	ws.Clock.Tick = 12
	_ = reactive.Tick(ctx) // triggers world_tech_tailwind (tech)
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 99, SectorID: "finance"})
	ws.Clock.Tick = 39
	_ = reactive.Tick(ctx) // triggers world_tech_disrupt (finance)

	worldCount := 0
	for _, ch := range ws.Chronicle {
		if ch.Category == "world" {
			worldCount++
		}
	}
	if worldCount < 5 {
		t.Fatalf("expected all 5 character-reactive world events logged, got %d", worldCount)
	}
}

func TestEventsNarrativePacingGapAndRequireEmployed(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(77, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd"})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 80, "core:stat:stress": 20, "core:stat:education": 50,
	}})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 24, ResidenceCountryID: country.ID})
	ws.ActiveActorID = actor.ID

	sys := events.New([]modern.StoryletDef{
		{
			ID: "career_only", TitleKey: "t1", BodyKey: "b1", Category: "career", Critical: true, CooldownTicks: 24,
			MinAge: 18, MaxAge: 60, RequireEmployed: true, Weight: 1.0,
			Choices: []modern.StoryletChoiceDef{{ID: "a", LabelKey: "c1"}},
		},
		{
			ID: "life_event_1", TitleKey: "t2", BodyKey: "b2", Category: "life", Critical: true, CooldownTicks: 24,
			MinAge: 18, MaxAge: 60, Weight: 1.0,
			Choices: []modern.StoryletChoiceDef{{ID: "a", LabelKey: "c2"}},
		},
		{
			ID: "life_event_2", TitleKey: "t3", BodyKey: "b3", Category: "life", Critical: true, CooldownTicks: 24,
			MinAge: 18, MaxAge: 60, Weight: 1.0,
			Choices: []modern.StoryletChoiceDef{{ID: "a", LabelKey: "c3"}},
		},
		{
			ID: "health_crisis", TitleKey: "t4", BodyKey: "b4", Category: "health", Critical: true, CooldownTicks: 24,
			MinAge: 18, MaxAge: 60, MaxHealth: 35, Weight: 1.0,
			Choices: []modern.StoryletChoiceDef{{ID: "a", LabelKey: "c4"}},
		},
	})
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// 1. Unemployed actor must NOT trigger career_only; life_event_1 fires and sets 12-month global pacing gap.
	ws.Clock.Tick = 1
	_ = sys.Tick(ctx)
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "life_event_1" {
		t.Fatalf("expected life_event_1 (skipping career_only when unemployed), got %+v", ws.PendingInterrupts)
	}

	// 2. Within 12 months (tick 5), life_event_2 is suppressed by global narrative pacing gap!
	ws.PendingInterrupts = nil
	ws.Clock.Tick = 5
	_ = sys.Tick(ctx)
	if len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected 12m global narrative pacing gap to suppress life_event_2 at tick 5, got %+v", ws.PendingInterrupts)
	}

	// 3. Urgent health crisis bypasses the 12-month pacing gap!
	actor.BaseStats["core:stat:health"] = 30
	ws.Clock.Tick = 6
	_ = sys.Tick(ctx)
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "health_crisis" {
		t.Fatalf("expected urgent health_crisis to bypass pacing gap, got %+v", ws.PendingInterrupts)
	}

	// 4. After 12 months (tick 14), owning an active business satisfies RequireEmployed!
	actor.BaseStats["core:stat:health"] = 85
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})
	ws.PendingInterrupts = nil
	ws.Clock.Tick = 14
	_ = sys.Tick(ctx)
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "career_only" {
		t.Fatalf("expected career_only to fire after 12m gap for business owner, got %+v", ws.PendingInterrupts)
	}
}
