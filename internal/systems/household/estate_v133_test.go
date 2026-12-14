package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func TestV0133HouseholdCustodyUpkeepTermLifeExpiryAndBereavementEstate(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(133, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 100_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "usd", CPIIndex: 1.0, InheritanceTaxRate: 0.15, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 400_000, RentIndex: 1.0, MonthlyDepthUSD: 1_000_000_000,
	})

	// 1. Term Life auto-expiration at age >= 65 and custody:primary_other upkeep halving.
	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 85, "core:stat:stress": 10},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 2_000_000, "actor_cash")
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 65, BirthTick: -65 * 12, ResidenceCityID: city.ID, ResidenceCountryID: country.ID, TaxResidencyCountryID: country.ID,
		LifestyleTier: modern.LifestyleModest, ChildCareTier: modern.ChildCareFamily,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		TermLifeTier: modern.TermLifeTier5x, TermLifeFaceLocal: 24_000_000, TermLifeCurrency: "usd", TermLifeExpiresAge: 65,
	})
	ws.Contracts.Add(kernel.Contract{
		Kind: "term_life", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: actor.ID, Payee: hh.ID, Resource: "usd", Amount: 5000, Active: true,
	})

	child := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 5},
	})
	_ = kernel.SetComponent(child, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 10, BirthTick: -10 * 12, ResidenceCityID: city.ID, ResidenceCountryID: country.ID, TaxResidencyCountryID: country.ID,
	})
	coParent := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 10},
	})
	_ = kernel.SetComponent(coParent, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, BirthTick: -40 * 12, ResidenceCityID: city.ID, ResidenceCountryID: country.ID, TaxResidencyCountryID: country.ID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Tags: []string{modern.TagCustodyPrimaryOther}})
	ws.Graph.Add(kernel.Relation{From: coParent.ID, To: child.ID, Kind: kernel.RelChild})
	ws.Contracts.Add(kernel.Contract{
		Kind: "child_support", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: actor.ID, Payee: coParent.ID, Resource: "usd", Amount: 20_000, Active: true,
	})

	sys := household.New()
	bus := kernel.NewEventBus()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("household tick: %v", err)
	}
	socAfter, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, reg, modern.CompSocial)
	if socAfter.TermLifeTier != "" || socAfter.TermLifeFaceLocal != 0 {
		t.Fatalf("expected term life profile cleared at age 65, got %+v", socAfter)
	}
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Kind == "term_life" {
			t.Fatal("expected term_life contract deactivated at age 65")
		}
	}

	// 2. Co-parent death transfers sole custody (custody:primary_actor) and terminates child_support contract.
	bus.Emit(kernel.Event{
		Type: modern.EventPersonDied, Tick: ws.Clock.Tick, Seq: ws.NextEventSeq(),
		Payload: modern.PersonDiedPayload{PersonID: coParent.ID, AgeYears: 40},
	})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("drain co-parent death: %v", err)
	}
	childEdges := ws.Graph.FindBetween(actor.ID, child.ID, kernel.RelChild)
	if len(childEdges) == 0 || modern.RelationCustody(ws.Graph.Get(childEdges[0])) != modern.CustodyPrimaryActor {
		t.Fatal("expected sole custody transferred to surviving actor on co-parent death")
	}
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Kind == "child_support" {
			t.Fatal("expected child_support deactivated on co-parent death")
		}
	}

	// 3. Last surviving parent death settles estate into minor_guardianship trust & enqueues family_bereavement_estate.
	minorChild := child
	ws.ActiveActorID = minorChild.ID
	lastParent := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 10},
	})
	_ = kernel.SetComponent(lastParent, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 42, ResidenceCityID: city.ID, ResidenceCountryID: country.ID, TaxResidencyCountryID: country.ID,
	})
	_ = kernel.SetComponent(lastParent, reg, modern.CompSocial, modern.SocialProfileComponent{
		Will: modern.WillConfig{Preset: modern.WillPresetEqualFamily},
	})
	_ = ws.Ledger.Mint(ws.Clock.Tick, lastParent.ID, "usd", 5_000_000, "parent_savings")
	ws.Graph.Add(kernel.Relation{From: minorChild.ID, To: lastParent.ID, Kind: kernel.RelParent, Strength: 75})
	ws.Graph.Add(kernel.Relation{From: lastParent.ID, To: minorChild.ID, Kind: kernel.RelChild, Strength: 75})
	guardianSib := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 85}})
	_ = kernel.SetComponent(guardianSib, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 24, ResidenceCityID: city.ID, ResidenceCountryID: country.ID})
	ws.Graph.Add(kernel.Relation{From: minorChild.ID, To: guardianSib.ID, Kind: kernel.RelSibling, Symmetric: true, Strength: 70})

	actor.Alive = false
	lastParent.Alive = false
	bus.Emit(kernel.Event{
		Type: modern.EventPersonDied, Tick: ws.Clock.Tick, Seq: ws.NextEventSeq(),
		Payload: modern.PersonDiedPayload{PersonID: lastParent.ID, AgeYears: 42},
	})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("drain last parent death: %v", err)
	}
	minorPC, _, _ := kernel.GetComponent[modern.PersonComponent](minorChild, reg, modern.CompPerson)
	if len(minorPC.TrustFunds) != 1 || minorPC.TrustFunds[0].Kind != modern.TrustKindMinorGuardianship || minorPC.TrustFunds[0].UnlockAge != 18 {
		t.Fatalf("expected minor_guardianship trust on last parent death, got %+v", minorPC.TrustFunds)
	}
	if len(ws.Graph.Incoming(minorChild.ID, kernel.RelGuardian)) != 1 {
		t.Fatal("expected adult kin RelGuardian attached when minor orphaned")
	}
	hasBereavementStory := false
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == modern.StoryletFamilyBereavementEstate {
			hasBereavementStory = true
			break
		}
	}
	if !hasBereavementStory {
		t.Fatal("expected family_bereavement_estate interrupt queued on last surviving parent death")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error: %v", err)
	}
}
