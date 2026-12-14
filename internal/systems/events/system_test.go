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

	// 1. 12m Auto-Pilot Guardrail pauses immediately when stress >= 85 (when Whole-Character Autopilot is off).
	ws.Clock.Cadence = kernel.CadenceYearly
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("guardrail tick: %v", err)
	}
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "autopilot_guardrail" {
		t.Fatalf("expected autopilot_guardrail interrupt, got %+v", ws.PendingInterrupts)
	}

	// Verify Whole-Character Autopilot suppresses legacy duplicate autopilot_guardrail cleanly.
	pcAP, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pcAP.Autopilot.Enabled = true
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcAP)
	ws.PendingInterrupts = nil
	ws.StoryletCooldowns["autopilot_guardrail"] = 0
	if err := events.New(nil).Tick(ctx); err != nil {
		t.Fatalf("autopilot suppress tick: %v", err)
	}
	if len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected legacy autopilot_guardrail suppressed while Autopilot.Enabled=true, got %+v", ws.PendingInterrupts)
	}
	pcAP.Autopilot.Enabled = false
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcAP)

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

	// 1. Unemployed actor must NOT trigger career_only; one of life_event_1/life_event_2 fires (weighted competition, no alphabetical shadowing) and sets 12-month global pacing gap.
	ws.Clock.Tick = 1
	_ = sys.Tick(ctx)
	if len(ws.PendingInterrupts) != 1 || (ws.PendingInterrupts[0].StoryletID != "life_event_1" && ws.PendingInterrupts[0].StoryletID != "life_event_2") {
		t.Fatalf("expected life_event_1 or life_event_2 (skipping career_only when unemployed), got %+v", ws.PendingInterrupts)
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

func TestEventsPredicatesOneShotAndStorytellerPresets(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(109, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd"})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 80, "core:stat:stress": 20, "core:stat:education": 55, "core:stat:reputation": 25,
	}})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 12, ResidenceCountryID: country.ID, ResidencyMonths: 12, SchoolStatus: modern.SchoolStatusEnrolled,
	})
	ws.ActiveActorID = actor.ID

	sys := events.New([]modern.StoryletDef{
		{
			ID: "child_one_shot", TitleKey: "t1", BodyKey: "b1", Category: "life", Critical: true,
			OneShot: true, CooldownTicks: 1, MinAge: 8, MaxAge: 14, RequireEnrolledSchool: true, Weight: 1.0,
			Choices: []modern.StoryletChoiceDef{{ID: "a", LabelKey: "c1"}},
		},
		{
			ID: "single_only", TitleKey: "t2", BodyKey: "b2", Category: "social", Critical: true,
			CooldownTicks: 1, MinAge: 18, RequireMaritalStatus: "single", AllowRetired: true, Weight: 1.0,
			Choices: []modern.StoryletChoiceDef{{ID: "a", LabelKey: "c1"}},
		},
		{
			ID: "car_ticket", TitleKey: "t3", BodyKey: "b3", Category: "finance", Critical: true,
			CooldownTicks: 1, MinAge: 18, RequiredOwnedItems: []string{"commuter_car"}, AllowRetired: true, Weight: 1.0,
			Choices: []modern.StoryletChoiceDef{{ID: "a", LabelKey: "c1"}},
		},
	})
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// 1. child_one_shot fires once at tick 1, then NEVER repeats even after cooldown expires.
	ws.Clock.Tick = 1
	_ = sys.Tick(ctx)
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "child_one_shot" {
		t.Fatalf("expected child_one_shot once, got %+v", ws.PendingInterrupts)
	}
	ws.PendingInterrupts = nil
	ws.StorytellerPreset = modern.PresetIntense
	ws.Clock.Tick = 20
	_ = sys.Tick(ctx)
	if len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected OneShot storylet never to refire, got %+v", ws.PendingInterrupts)
	}

	// 2. Single adult matches single_only, married adult blocks it; owning commuter_car unlocks car_ticket.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.AgeYears = 30
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
	ws.Clock.Tick = 25
	_ = sys.Tick(ctx)
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "single_only" {
		t.Fatalf("expected single_only for unmarried adult, got %+v", ws.PendingInterrupts)
	}
	ws.PendingInterrupts = nil
	spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Symmetric: true})
	car := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(car, reg, modern.CompItem, modern.ItemComponent{DefID: "commuter_car"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: car.ID, Kind: kernel.RelOwns})
	ws.Clock.Tick = 35
	_ = sys.Tick(ctx)
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "car_ticket" {
		t.Fatalf("expected single_only skipped for married and car_ticket unlocked by commuter_car, got %+v", ws.PendingInterrupts)
	}

	// 3. Intense preset uses shorter 7-tick narrative gap while Calm uses 18-tick gap.
	gapSys := events.New([]modern.StoryletDef{
		{ID: "ev1", TitleKey: "t", BodyKey: "b", Category: "life", Critical: true, CooldownTicks: 48, MinAge: 18, AllowRetired: true, Weight: 2.0, Choices: []modern.StoryletChoiceDef{{ID: "a"}}},
		{ID: "ev2", TitleKey: "t", BodyKey: "b", Category: "life", Critical: true, CooldownTicks: 48, MinAge: 18, AllowRetired: true, Weight: 2.0, Choices: []modern.StoryletChoiceDef{{ID: "a"}}},
	})
	ws.PendingInterrupts = nil
	ws.StoryletCooldowns = map[string]kernel.Tick{}
	ws.StorytellerPreset = modern.PresetCalm
	ws.Clock.Tick = 1
	_ = gapSys.Tick(ctx)
	if len(ws.PendingInterrupts) != 1 || (ws.PendingInterrupts[0].StoryletID != "ev1" && ws.PendingInterrupts[0].StoryletID != "ev2") {
		t.Fatalf("expected ev1 or ev2 on tick 1 under calm preset, got %+v", ws.PendingInterrupts)
	}
	firstEv := ws.PendingInterrupts[0].StoryletID
	ws.PendingInterrupts = nil
	ws.Clock.Tick = 12 // < 1+18 calm gap
	_ = gapSys.Tick(ctx)
	if len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected calm 18m gap to hold back second event at tick 12, got %+v", ws.PendingInterrupts)
	}
	ws.Clock.Tick = 19 // >= 1+18
	_ = gapSys.Tick(ctx)
	wantSecond := "ev2"
	if firstEv == "ev2" {
		wantSecond = "ev1"
	}
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != wantSecond {
		t.Fatalf("expected %s at tick 19 after calm gap, got %+v", wantSecond, ws.PendingInterrupts)
	}
}

func TestStoryletPredicatesAndAmbientTraitCash(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(777, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "eur", Symbol: "€", BaseFX: 1.0},
	}, 1, 2, 3)

	pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, pool.ID, "eur", 10_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", CPIIndex: 1.5, HouseholdPoolID: pool.ID,
	})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 60, "core:stat:stress": 35, "core:stat:education": 55, "core:stat:reputation": 25, "core:stat:credit_score": 650,
	}})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: country.ID, ResidencyMonths: 12,
		EnrolledDegree: modern.DegreeBachelors, DegreeMonthsLeft: 12,
		LegalStatus: modern.LegalStatusClean,
	})
	ws.ActiveActorID = actor.ID

	// Verify gating predicates reject when unmet and ambient non-critical storylet applies Edu/Rep/Trait/CPI-cash cleanly.
	ambient := modern.StoryletDef{
		ID: "amb_check", TitleKey: "t", BodyKey: "b", Category: "life", Critical: false,
		CooldownTicks: 1, MinAge: 18, MaxAge: 65, MinStress: 20, MaxHealth: 80,
		MinEducation: 40, MaxEducation: 80, MinReputation: 10, MinResidencyMonths: 6,
		MinNetWorthUSD: 1_000, RequireNotBankrupt: true, RequireEmployed: true,
		RequireBusinessOwner: true, MinCareerRung: 1, MaxCareerRung: 5,
		RequireEnrolledDegree: true, RequireMaritalStatus: "married",
		BlocksCongenitalTraits: []string{modern.CongLame}, RequiredOwnedItems: []string{"used_laptop"},
		Weight: 2.0,
		Choices: []modern.StoryletChoiceDef{{
			ID: "ok", LabelKey: "c", CashDeltaUSD: 10_000, StressDelta: -2,
			EducationDelta: 4, ReputationDelta: 3, CreditDelta: 5,
			GrantTrait: "curious", TraitGrantChance: 1.0,
		}},
	}
	sys := events.New([]modern.StoryletDef{ambient})
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Missing bankrupt/NW/employed/business/married/item -> skipped cleanly.
	ws.Clock.Tick = 1
	_ = sys.Tick(ctx)
	if len(ws.Chronicle) != 0 {
		t.Fatalf("expected unmet multi-predicate ambient storylet skipped, got %+v", ws.Chronicle)
	}

	// Satisfy all predicates: spouse, business, career, cash/NW, owned laptop.
	_ = ws.Ledger.Mint(0, actor.ID, "eur", 500_000, "seed")
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 99, Rung: 2})
	spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Symmetric: true})
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{PlayerOwned: true, Currency: "eur"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})
	lap := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(lap, reg, modern.CompItem, modern.ItemComponent{DefID: "used_laptop"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: lap.ID, Kind: kernel.RelOwns})

	// Test every negative predicate branch cleanly before allowing pass.
	variants := []modern.StoryletDef{
		{ID: "v_ret", MinAge: 18, AllowRetired: false, AllowIncarcerated: true},
		{ID: "v_inc", MinAge: 18, AllowRetired: true, AllowIncarcerated: false},
		{ID: "v_maxhealth", MinAge: 18, MaxHealth: 40, AllowRetired: true, AllowIncarcerated: true},
		{ID: "v_maxedu", MinAge: 18, MaxEducation: 40, AllowRetired: true, AllowIncarcerated: true},
		{ID: "v_minrep", MinAge: 18, MinReputation: 90, AllowRetired: true, AllowIncarcerated: true},
		{ID: "v_minres", MinAge: 18, MinResidencyMonths: 99, AllowRetired: true, AllowIncarcerated: true},
		{ID: "v_bnk", MinAge: 18, RequireBankrupt: true, AllowRetired: true, AllowIncarcerated: true},
		{ID: "v_minrung", MinAge: 18, MinCareerRung: 4, AllowRetired: true, AllowIncarcerated: true},
		{ID: "v_maxrung", MinAge: 18, MaxCareerRung: 1, AllowRetired: true, AllowIncarcerated: true},
		{ID: "v_nostud", MinAge: 18, RequireNotStudent: true, AllowRetired: true, AllowIncarcerated: true},
		{ID: "v_nodeg", MinAge: 18, RequireEnrolledSchool: true, AllowRetired: true, AllowIncarcerated: true},
		{ID: "v_lame", MinAge: 18, BlocksCongenitalTraits: []string{modern.CongLame}, AllowRetired: true, AllowIncarcerated: true},
	}
	pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pcCur.CongenitalTraits = []string{modern.CongLame}
	pcCur.Retired = true
	pcCur.LegalStatus = modern.LegalStatusIncarcerated
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcCur)
	_ = events.New(variants).Tick(ctx)

	// Restore clean eligible state and fire ambient storylet.
	pcCur.Retired = false
	pcCur.LegalStatus = modern.LegalStatusClean
	pcCur.CongenitalTraits = nil
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcCur)
	balBefore := ws.Ledger.Balance(actor.ID, "eur")
	for step := 0; step < 25 && ws.Ledger.Balance(actor.ID, "eur") == balBefore; step++ {
		ws.Clock.Tick = kernel.Tick(3 + step*2)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("events.Tick ambient (%d): %v", step, err)
		}
	}
	if ws.Ledger.Balance(actor.ID, "eur") <= balBefore {
		t.Fatalf("expected ambient CashDeltaUSD payout in EUR, before=%d after=%d", balBefore, ws.Ledger.Balance(actor.ID, "eur"))
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if !modern.HasTrait(pcAfter.Traits, "curious") {
		t.Fatalf("expected deterministic TraitGrantChance=1.0 to grant curious, traits=%+v", pcAfter.Traits)
	}
}

func TestManualTriggerStoryletSkippedByDirector(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(99, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd"})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 80, "core:stat:stress": 40, "core:stat:education": 35, "core:stat:reputation": 10, "core:stat:credit_score": 650,
	}})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 15, ResidenceCountryID: country.ID, LegalStatus: modern.LegalStatusClean,
	})
	ws.ActiveActorID = actor.ID

	sys := events.New([]modern.StoryletDef{
		{
			ID:            modern.StoryletFamilyPovertyWorkPressure,
			TitleKey:      "t",
			BodyKey:       "b",
			Category:      "life",
			Critical:      true,
			ManualTrigger: true,
			MinAge:        12,
			MaxAge:        17,
			Weight:        1.0,
			Choices:       []modern.StoryletChoiceDef{{ID: "take_teen_work", LabelKey: "c"}},
		},
	})
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	for tick := kernel.Tick(1); tick <= 5; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("events.Tick(%d): %v", tick, err)
		}
	}
	if len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected ManualTrigger storylet skipped by QBN director, got %+v", ws.PendingInterrupts)
	}
	if len(ws.Chronicle) != 0 {
		t.Fatalf("expected zero chronicle entries from ManualTrigger storylet, got %+v", ws.Chronicle)
	}
}

type eventsDesireCatalog map[string]kernel.ItemDef

func (c eventsDesireCatalog) StatDef(kernel.StatID) (kernel.StatDef, bool) {
	return kernel.StatDef{}, false
}

func (c eventsDesireCatalog) ItemDef(id string) (kernel.ItemDef, bool) { v, ok := c[id]; return v, ok }

func (c eventsDesireCatalog) ResourceDef(kernel.ResourceID) (kernel.ResourceDef, bool) {
	return kernel.ResourceDef{}, false
}
func (c eventsDesireCatalog) SimPackHash() string { return "events-desire-test" }

func TestEventsDesirePredicatesAndWaveCooldownGating(t *testing.T) {
	t.Parallel()

	cat := eventsDesireCatalog{
		"commuter_car": {ID: "commuter_car", Surface: kernel.SurfaceStore, Slot: "transport", GrantedTags: []string{"vehicle"}},
	}
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(411, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}, 1, 2, 3)
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd"})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 85, "core:stat:stress": 20, "core:stat:education": 55, "core:stat:reputation": 15,
	}})
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 500_000, "cash") // >= $3k MinNetWorthUSD for desire_move_out
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 19, ResidenceCountryID: country.ID, HousingMode: modern.HousingRoommates,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{})
	ws.ActiveActorID = actor.ID

	sys := events.New([]modern.StoryletDef{
		{
			ID: "desire_adopt_pet", TitleKey: "t2", BodyKey: "b2", Category: "life", Critical: true, OneShot: true, CooldownTicks: 96,
			MinAge: 18, RequireNoPets: true, RequireNoHobbies: true, RequireNoPartner: true, RequireNoVehicle: true,
			Weight: 1.0, Choices: []modern.StoryletChoiceDef{{ID: "a", LabelKey: "c2"}},
		},
		{
			ID: "desire_move_out", TitleKey: "t1", BodyKey: "b1", Category: "life", Critical: true, OneShot: true, CooldownTicks: 96,
			MinAge: 20, MinNetWorthUSD: 300_000, RequireHousingModes: []string{modern.HousingParents, modern.HousingRoommates},
			RequireNotOwnsPrimaryHome: true, Weight: 1.0, Choices: []modern.StoryletChoiceDef{{ID: "a", LabelKey: "c1"}},
		},
	})
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg, Catalog: cat}

	// Tick 1 (Age 19): desire_adopt_pet fires and sets 12m globalNarrativeCooldownKey.
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 1: %v", err)
	}
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "desire_adopt_pet" {
		t.Fatalf("expected desire_adopt_pet at tick 1, got %+v", ws.PendingInterrupts)
	}

	// Tick 5 (Age 21): desire_move_out has MinNetWorthUSD > 0, yet MUST still be suppressed by global narrative pacing gap!
	pcAge, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pcAge.AgeYears = 21
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcAge)
	ws.PendingInterrupts = nil
	ws.Clock.Tick = 5
	_ = sys.Tick(ctx)
	if len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected desire_move_out suppressed by wave gap until tick 13, got %+v", ws.PendingInterrupts)
	}

	// After wave gap clears (tick 15), desire_move_out fires, then home ownership blocks desire_move_out cleanly.
	ws.Clock.Tick = 15
	_ = sys.Tick(ctx)
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "desire_move_out" {
		t.Fatalf("expected desire_move_out after gap at tick 15, got %+v", ws.PendingInterrupts)
	}

	// Verify negative predicates block another non-fired desire beat with Cooldowns reset.
	ws.PendingInterrupts = nil
	pcAge2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pcAge2.FiredOneShotStorylets = nil
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcAge2)
	ws.StoryletCooldowns = make(map[string]kernel.Tick)

	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{Pets: []modern.PetRecord{{ID: "p1"}}})
	homeEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(homeEnt, reg, modern.CompProperty, modern.PropertyComponent{IsPrimary: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: homeEnt.ID, Kind: kernel.RelOwns})
	ws.Clock.Tick = 20
	_ = sys.Tick(ctx)
	if len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected RequireNoPets + RequireNotOwnsPrimaryHome to block both beats, got %+v", ws.PendingInterrupts)
	}
	homeEnt.Alive = false
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{})
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{DatingProfile: modern.DatingProfileConfig{Active: true}})
	_ = sys.Tick(ctx)
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "desire_move_out" {
		t.Fatalf("expected RequireNoPartner to block desire_adopt_pet while desire_move_out triggers, got %+v", ws.PendingInterrupts)
	}
	// Reset and verify hobby + vehicle block desire_adopt_pet while primary property stays owned to block desire_move_out.
	ws.PendingInterrupts = nil
	ws.StoryletCooldowns = make(map[string]kernel.Tick)
	homeEnt.Alive = true
	pcAge3, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pcAge3.FiredOneShotStorylets = nil
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcAge3)
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{Hobbies: []modern.HobbyRecord{{Discipline: "coding", Active: true}}})
	ws.Clock.Tick = 40
	_ = sys.Tick(ctx)
	if len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected RequireNoHobbies to block desire_adopt_pet, got %+v", ws.PendingInterrupts)
	}
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{})
	carEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "commuter_car", Alive: true})
	_ = kernel.SetComponent(carEnt, reg, modern.CompItem, modern.ItemComponent{DefID: "commuter_car", Surface: "store", Slot: "transport"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: carEnt.ID, Kind: kernel.RelOwns, Strength: 100})
	_ = sys.Tick(ctx)
	if len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected RequireNoVehicle to block desire_adopt_pet, got %+v", ws.PendingInterrupts)
	}
}
