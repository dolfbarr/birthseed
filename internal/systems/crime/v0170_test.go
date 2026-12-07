package crime_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/crime"
)

func newCrimeTestWorld(t *testing.T, iso3 string) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, *kernel.Entity) {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(17010, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	treasury := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = ws.Ledger.Mint(0, pool.ID, kernel.ReserveCurrency, 100_000_000, "test:seed")

	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cc := modern.CountryComponent{
		ISO3:            iso3,
		Currency:        kernel.ReserveCurrency,
		HouseholdPoolID: pool.ID,
		TreasuryID:      treasury.ID,
		GDPPerCapitaUSD: 55_000,
	}
	modern.HydrateCountryGovernance(&cc)
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, cc)

	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "test:city", Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID:        ctry.ID,
		MedianFormalWage: 400_000,
	})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 20, "core:stat:education": 60, "core:stat:reputation": 10},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:            28,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
		ResidenceCountryID:  ctry.ID,
		ResidenceCityID:     city.ID,
		LegalStatus:         modern.LegalStatusClean,
	})
	return ws, reg, pool.ID, actor
}

func TestCrimeSystemHeatDecayRacketDelayedInvestigationsAndPublicCitation(t *testing.T) {
	t.Parallel()

	ws, reg, capPoolID, actor := newCrimeTestWorld(t, "USA")
	bus := kernel.NewEventBus()
	sys := crime.New(capPoolID)
	sys.Subscribe(bus)
	if sys.Name() != "modern:crime" || sys.Phase() != kernel.PhasePlayer {
		t.Fatalf("unexpected metadata: %s / %v", sys.Name(), sys.Phase())
	}

	// 1. Heat decay for free and incarcerated person + active NPC.
	npc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(npc, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 25, IllicitHeat: 20})

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.IllicitHeat = 30
	pc.RacketActive = true
	pc.RacketCityID = pc.ResidenceCityID
	pc.DelayedInvestigations = []modern.DelayedInvestigation{
		{ID: "expired", OffenseID: modern.OffenseFenceGoods, Class: modern.OffenseClassFelProperty, CountryISO3: "USA", IllicitUSD: 500_000, AnnualHazard: 0.99, ExpiresTick: 0},
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)

	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 1: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC leak after racket payout: %v", err)
	}

	after1, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if after1.DirtyProceedsUSD <= 0 {
		t.Fatalf("expected DirtyProceedsUSD > 0 from solo racket, got %d", after1.DirtyProceedsUSD)
	}
	if after1.UnderworldRep <= 0 {
		t.Fatalf("expected UnderworldRep > 0 from racket, got %.2f", after1.UnderworldRep)
	}
	if len(after1.DelayedInvestigations) != 0 {
		t.Fatalf("expected expired DelayedInvestigation pruned, got %+v", after1.DelayedInvestigations)
	}
	npcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](npc, reg, modern.CompPerson)
	if npcAfter.IllicitHeat != 18.5 {
		t.Fatalf("expected NPC heat decay 20 -> 18.5, got %.2f", npcAfter.IllicitHeat)
	}

	// 2. Redenomination & FirmBankrupt event handlers execute cleanly.
	bus.Emit(kernel.Event{Type: modern.EventFirmBankrupt, Payload: modern.FirmBankruptPayload{FirmID: 999}})
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 10}})
	_ = bus.Drain(ctx)
	afterRedenom, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if afterRedenom.DirtyProceedsUSD >= after1.DirtyProceedsUSD {
		t.Fatalf("expected USD redenom event to rescale DirtyProceedsUSD (%d -> %d)", after1.DirtyProceedsUSD, afterRedenom.DirtyProceedsUSD)
	}

	// 3. High heat + delayed investigation bust eventually triggers arrest booking interrupt.
	busted := false
	afterRedenom.IllicitHeat = 95
	afterRedenom.DelayedInvestigations = []modern.DelayedInvestigation{
		{ID: "audit1", OffenseID: modern.OffenseEmbezzlement, Class: modern.OffenseClassFelWhiteCol, CountryISO3: "USA", IllicitUSD: 2_000_000, AnnualHazard: 0.99, ExpiresTick: 60},
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, afterRedenom)
	for tick := kernel.Tick(2); tick <= 36; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d: %v", tick, err)
		}
		cur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if cur.LegalStatus == modern.LegalStatusArrested && cur.PendingCase != nil && modern.HasPendingInterruptStorylet(ws, modern.StoryletCriminalArrestBooking) {
			busted = true
			break
		}
	}
	if !busted {
		t.Fatal("expected high-heat / delayed investigation / racket bust within 36 ticks")
	}

	// 4. Racket auto-suspends while incarcerated & heat decays at 3.0/tick.
	curPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	curPC.LegalStatus = modern.LegalStatusIncarcerated
	curPC.RacketActive = true
	curPC.PendingCase = nil
	curPC.IllicitHeat = 40
	ws.PendingInterrupts = nil
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, curPC)
	ws.Clock.Tick = 37
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("incarcerated tick: %v", err)
	}
	postInc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if postInc.RacketActive || postInc.IllicitHeat != 37.0 {
		t.Fatalf("expected racket suspended and heat decayed by 3.0, got active=%v heat=%.1f", postInc.RacketActive, postInc.IllicitHeat)
	}

	// 5. v0.13.1 non-discreet identity public expression citation in restrictive jurisdiction.
	ws2, reg2, pool2, actor2 := newCrimeTestWorld(t, "IRN")
	bus2 := kernel.NewEventBus()
	sys2 := crime.New(pool2)
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor2, reg2, modern.CompPerson)
	pc2.RomanticOrientation = modern.OrientHomo
	if actor2.Tags == nil {
		actor2.Tags = make(map[string]bool)
	}
	actor2.Tags["discreet_opt_out"] = true
	_ = kernel.SetComponent(actor2, reg2, modern.CompPerson, pc2)
	ctx2 := &kernel.TickContext{State: ws2, Bus: bus2, Components: reg2}

	cited := false
	for tick := kernel.Tick(1); tick <= 240; tick++ {
		ws2.Clock.Tick = tick
		if err := sys2.Tick(ctx2); err != nil {
			t.Fatalf("cite tick %d: %v", tick, err)
		}
		if modern.HasPendingInterruptStorylet(ws2, modern.StoryletPublicExpressionCitation) {
			cited = true
			break
		}
	}
	if !cited {
		t.Fatal("expected StoryletPublicExpressionCitation when non-discreet in IRN within 240 ticks")
	}

	// 6. Business front, fallback wage, non-usd redenom, delayed tail trigger with defense tier 2, and relation discreet tags.
	ws3, reg3, pool3, actor3 := newCrimeTestWorld(t, "USA")
	bus3 := kernel.NewEventBus()
	sys3 := crime.New(pool3)
	sys3.Subscribe(bus3)
	// Bad payload / non-usd redenom no-ops
	bus3.Emit(kernel.Event{Type: modern.EventFirmBankrupt, Payload: "bad"})
	bus3.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "eur", Factor: 10}})
	ctx3 := &kernel.TickContext{State: ws3, Bus: bus3, Components: reg3}
	_ = bus3.Drain(ctx3)

	biz := ws3.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	ws3.Graph.Add(kernel.Relation{From: actor3.ID, To: biz.ID, Kind: kernel.RelOwns})
	partner := ws3.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws3.Graph.Add(kernel.Relation{From: actor3.ID, To: partner.ID, Kind: kernel.RelPartner, Tags: []string{"discreet_mode"}})

	pc3, _, _ := kernel.GetComponent[modern.PersonComponent](actor3, reg3, modern.CompPerson)
	if ci := ws3.Entities.Get(pc3.ResidenceCityID); ci != nil {
		_ = kernel.SetComponent(ci, reg3, modern.CompCity, modern.CityComponent{CountryID: pc3.ResidenceCountryID, MedianFormalWage: 0})
	}
	pc3.LegalDefenseTier = 2
	pc3.RacketActive = true
	pc3.DelayedInvestigations = []modern.DelayedInvestigation{
		{ID: "t2", OffenseID: modern.OffenseEmbezzlement, Class: modern.OffenseClassFelWhiteCol, CountryISO3: "USA", IllicitUSD: 2_000_000, AnnualHazard: 0.99, ExpiresTick: 60},
	}
	_ = kernel.SetComponent(actor3, reg3, modern.CompPerson, pc3)
	hitTail := false
	for tick := kernel.Tick(1); tick <= 36; tick++ {
		ws3.Clock.Tick = tick
		if err := sys3.Tick(ctx3); err != nil {
			t.Fatalf("ws3 tick %d: %v", tick, err)
		}
		cur, _, _ := kernel.GetComponent[modern.PersonComponent](actor3, reg3, modern.CompPerson)
		if cur.PendingCase != nil {
			hitTail = true
			break
		}
	}
	if !hitTail {
		t.Fatal("expected delayed investigation / racket trigger in ws3")
	}

	// Standalone high-heat sting without delayed investigations or racket.
	ws4, reg4, pool4, actor4 := newCrimeTestWorld(t, "USA")
	sys4 := crime.New(pool4)
	pc4, _, _ := kernel.GetComponent[modern.PersonComponent](actor4, reg4, modern.CompPerson)
	pc4.IllicitHeat = 99
	pc4.DirtyProceedsUSD = 2_000_000
	_ = kernel.SetComponent(actor4, reg4, modern.CompPerson, pc4)
	ctx4 := &kernel.TickContext{State: ws4, Bus: kernel.NewEventBus(), Components: reg4}
	hitSting := false
	for tick := kernel.Tick(1); tick <= 48; tick++ {
		ws4.Clock.Tick = tick
		if err := sys4.Tick(ctx4); err != nil {
			t.Fatalf("ws4 tick %d: %v", tick, err)
		}
		cur, _, _ := kernel.GetComponent[modern.PersonComponent](actor4, reg4, modern.CompPerson)
		if cur.PendingCase != nil {
			hitSting = true
			break
		}
		cur.IllicitHeat = 99
		_ = kernel.SetComponent(actor4, reg4, modern.CompPerson, cur)
	}
	if !hitSting {
		t.Fatal("expected high-heat sting within 48 ticks")
	}

	// Verify age < 16 & missing geo skip safely without panic.
	ws5, reg5, pool5, actor5 := newCrimeTestWorld(t, "IRN")
	sys5 := crime.New(pool5)
	pc5, _, _ := kernel.GetComponent[modern.PersonComponent](actor5, reg5, modern.CompPerson)
	pc5.AgeYears = 12
	_ = kernel.SetComponent(actor5, reg5, modern.CompPerson, pc5)
	ctx5 := &kernel.TickContext{State: ws5, Bus: kernel.NewEventBus(), Components: reg5}
	ws5.Clock.Tick = 1
	if err := sys5.Tick(ctx5); err != nil {
		t.Fatalf("minor tick: %v", err)
	}
	pc5.AgeYears = 25
	pc5.RomanticOrientation = modern.OrientHomo
	ws5.Graph.Add(kernel.Relation{From: actor5.ID, To: partner.ID, Kind: kernel.RelPartner, Tags: []string{"discreet_opt_out"}})
	pc5.ResidenceCountryID = 999999
	_ = kernel.SetComponent(actor5, reg5, modern.CompPerson, pc5)
	ws5.Clock.Tick = 2
	if err := sys5.Tick(ctx5); err != nil {
		t.Fatalf("no-geo tick: %v", err)
	}

	// Cover discreet_mode on actor tag & divorced/active RelSpouse branches + nil bus safety.
	sys5.Subscribe(nil)
	ws6, reg6, pool6, actor6 := newCrimeTestWorld(t, "IRN")
	sys6 := crime.New(pool6)
	p6a := ws6.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	p6b := ws6.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws6.Graph.Add(kernel.Relation{From: actor6.ID, To: p6a.ID, Kind: kernel.RelSpouse, Tags: []string{modern.StageDivorced}})
	ws6.Graph.Add(kernel.Relation{From: actor6.ID, To: p6b.ID, Kind: kernel.RelPartner, Tags: []string{"discreet_mode"}})
	pc6, _, _ := kernel.GetComponent[modern.PersonComponent](actor6, reg6, modern.CompPerson)
	pc6.RomanticOrientation = modern.OrientHomo
	_ = kernel.SetComponent(actor6, reg6, modern.CompPerson, pc6)
	ctx6 := &kernel.TickContext{State: ws6, Bus: kernel.NewEventBus(), Components: reg6}
	for tick := kernel.Tick(1); tick <= 6; tick++ {
		ws6.Clock.Tick = tick
		_ = sys6.Tick(ctx6)
	}
	actor6.Tags = map[string]bool{"discreet_mode": true}
	ws6.Clock.Tick = 7
	if err := sys6.Tick(ctx6); err != nil {
		t.Fatalf("discreet tag tick: %v", err)
	}

	// 7. Partnered same-sex non-discreet actor in IRN does not double-fire in crime system, and shared identity cooldown suppresses StoryletPublicExpressionCitation.
	ws7, reg7, pool7, actor7 := newCrimeTestWorld(t, "IRN")
	sys7 := crime.New(pool7)
	p7 := ws7.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(p7, reg7, modern.CompPerson, modern.PersonComponent{AgeYears: 25, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHomo})
	ws7.Graph.Add(kernel.Relation{From: actor7.ID, To: p7.ID, Kind: kernel.RelPartner, Tags: []string{"discreet_opt_out"}})
	pc7, _, _ := kernel.GetComponent[modern.PersonComponent](actor7, reg7, modern.CompPerson)
	pc7.RomanticOrientation = modern.OrientHomo
	actor7.Tags = map[string]bool{"discreet_opt_out": true}
	_ = kernel.SetComponent(actor7, reg7, modern.CompPerson, pc7)
	ctx7 := &kernel.TickContext{State: ws7, Bus: kernel.NewEventBus(), Components: reg7}
	for tick := kernel.Tick(1); tick <= 60; tick++ {
		ws7.Clock.Tick = tick
		ws7.PendingInterrupts = nil
		if err := sys7.Tick(ctx7); err != nil {
			t.Fatalf("partnered tick %d: %v", tick, err)
		}
		if modern.HasPendingInterruptStorylet(ws7, modern.StoryletPublicExpressionCitation) {
			t.Fatal("expected partnered non-discreet actor not to double-fire crime StoryletPublicExpressionCitation")
		}
	}
	// Verify StoryletIdentityExpressionCitation cooldown suppresses solo StoryletPublicExpressionCitation.
	ws2.PendingInterrupts = nil
	ws2.StoryletCooldowns[modern.StoryletPublicExpressionCitation] = 0
	ws2.StoryletCooldowns[modern.StoryletIdentityExpressionCitation] = ws2.Clock.Tick + 100
	ws2.Clock.Tick++
	if err := sys2.Tick(ctx2); err != nil {
		t.Fatalf("cooldown sync tick: %v", err)
	}
	if modern.HasPendingInterruptStorylet(ws2, modern.StoryletPublicExpressionCitation) {
		t.Fatal("expected active identity expression cooldown to suppress duplicate crime expression citation")
	}
}
