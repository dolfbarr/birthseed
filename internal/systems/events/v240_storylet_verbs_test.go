package events_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/events"
)

func TestV240StoryletChainTagsWageMultAndNewGates(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(240900, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, pool.ID, kernel.ReserveCurrency, 50_000_000, "init")
	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: kernel.ReserveCurrency, CPIIndex: 1.0, HouseholdPoolID: pool.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: cty.ID, MedianFormalWage: 500_000,
	})
	fo := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFamilyOffice, Alive: true})
	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 20, "core:stat:education": 60, "core:stat:reputation": 50},
		Tags:      map[string]bool{"blocked_tag": true, "to_remove": true},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Transfer(0, pool.ID, actor.ID, kernel.ReserveCurrency, 10_000_000, "seed", true)
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCityID: city.ID, ResidenceCountryID: cty.ID,
		DynastyGeneration: 2, FamilyOfficeID: fo.ID,
		PendingStoryletChains: []modern.ScheduledStoryletChain{
			{StoryletID: "chain_step_1", TriggerTick: 1},
		},
	})

	sys := events.New([]modern.StoryletDef{
		{
			ID: "chain_step_1", TitleKey: "t1", BodyKey: "b1", Category: "life",
			Critical: false, ManualTrigger: true, Weight: 1, CooldownTicks: 1,
			ForbiddenTags: []string{"never_set"}, MinDynastyGeneration: 2, RequireFamilyOffice: true,
			Choices: []modern.StoryletChoiceDef{{
				ID: "ok", LabelKey: "c1",
				AddTags:           []string{"added_tag"},
				RemoveTags:        []string{"to_remove"},
				ChainStoryletID:   "chain_step_2",
				ChainDelayTicks:   2,
				CashDeltaWageMult: 0.5,
			}},
		},
		{
			ID: "chain_step_2", TitleKey: "t2", BodyKey: "b2", Category: "life",
			Critical: true, ManualTrigger: true, Weight: 1, CooldownTicks: 1,
			Choices: []modern.StoryletChoiceDef{
				{ID: "finish", LabelKey: "c2"},
				{ID: "alt1", LabelKey: "c2"},
				{ID: "alt2", LabelKey: "c2"},
			},
		},
		{
			ID: "blocked_by_tag", TitleKey: "t3", BodyKey: "b3", Category: "life",
			Weight: 100, CooldownTicks: 1, ForbiddenTags: []string{"blocked_tag"},
			Choices: []modern.StoryletChoiceDef{{ID: "x", LabelKey: "c3"}},
		},
		{
			ID: "blocked_by_dyn", TitleKey: "t4", BodyKey: "b4", Category: "life",
			Weight: 100, CooldownTicks: 1, MinDynastyGeneration: 5,
			Choices: []modern.StoryletChoiceDef{{ID: "x", LabelKey: "c4"}},
		},
		{
			ID: "blocked_by_fo", TitleKey: "t5", BodyKey: "b5", Category: "life",
			Weight: 100, CooldownTicks: 1, RequireFamilyOffice: true,
			Choices: []modern.StoryletChoiceDef{{ID: "x", LabelKey: "c5"}},
		},
	})

	ctx := &kernel.TickContext{State: ws, Components: reg}
	ws.Clock.Tick = 1
	beforeCash := ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency)
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 1: %v", err)
	}
	if !actor.Tags["added_tag"] || actor.Tags["to_remove"] {
		t.Fatalf("expected AddTags/RemoveTags applied, got tags=%v", actor.Tags)
	}
	if afterCash := ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency); afterCash <= beforeCash {
		t.Fatalf("expected CashDeltaWageMult payout: before=%d after=%d", beforeCash, afterCash)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if len(pcAfter.PendingStoryletChains) != 1 || pcAfter.PendingStoryletChains[0].StoryletID != "chain_step_2" {
		t.Fatalf("expected chained step 2 scheduled, got %+v", pcAfter.PendingStoryletChains)
	}

	// Advance to tick 3 so critical chain_step_2 enqueues an interrupt.
	ws.Clock.Tick = 3
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 3: %v", err)
	}
	if len(ws.PendingInterrupts) == 0 || ws.PendingInterrupts[0].StoryletID != "chain_step_2" {
		t.Fatalf("expected critical chain_step_2 interrupt, got %+v", ws.PendingInterrupts)
	}

	// Clear FamilyOfficeID and verify blocked_by_fo / blocked_by_tag / blocked_by_dyn do not match.
	ws.PendingInterrupts = nil
	pcAfter.FamilyOfficeID = 0
	pcAfter.PendingStoryletChains = nil
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcAfter)
	ws.Clock.Tick = 4
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 4: %v", err)
	}
	if len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected gated storylets skipped, got %+v", ws.PendingInterrupts)
	}
}
