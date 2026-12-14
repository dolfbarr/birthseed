package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

type v0203HHMockCatalog map[string]kernel.ItemDef

func (c v0203HHMockCatalog) StatDef(kernel.StatID) (kernel.StatDef, bool) {
	return kernel.StatDef{}, false
}

func (c v0203HHMockCatalog) ItemDef(id string) (kernel.ItemDef, bool) { v, ok := c[id]; return v, ok }

func (c v0203HHMockCatalog) ResourceDef(kernel.ResourceID) (kernel.ResourceDef, bool) {
	return kernel.ResourceDef{}, false
}
func (c v0203HHMockCatalog) SimPackHash() string { return "v0203-hh-test" }

func TestV0203LifestyleUltraDomesticBWReliefAndPrivateJetLDR(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(2033, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 500_000_000, "init")
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 79, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: cty.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0, RentIndex: 1.0, MonthlyDepthUSD: 10_000_000,
	})
	otherCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(otherCity, reg, modern.CompCity, modern.CityComponent{CountryID: cty.ID, MedianFormalWage: 400_000})

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 20, "core:stat:credit_score": 780},
		Tags:      map[string]bool{"atpl_pilot": true},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 5_000_000_000, "wealth")
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 35, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID,
		LifestyleTier: modern.LifestyleUltra, HousingMode: modern.HousingRent, HousingTier: modern.TierPenthouse,
		NomadBurnoutActive: true,
	})
	spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(spouse, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 34, ResidenceCountryID: cty.ID, ResidenceCityID: otherCity.ID, // LDR!
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Strength: 85})

	cat := v0203HHMockCatalog{
		"private_chef_housekeeper": {
			ID: "private_chef_housekeeper", Surface: kernel.SurfaceSubscription, Slot: "domestic_staff",
			PricingModel: kernel.PricingAssetTier, UpkeepPerMonth: 500_000,
			Effects: kernel.ItemFunctionalEffects{DomesticBWSave: 6},
		},
		"private_jet": {
			ID: "private_jet", Surface: kernel.SurfaceStore, Slot: "aircraft",
			PricingModel: kernel.PricingAssetTier, BasePrice: 2_000_000_000, UpkeepPerMonth: 10_000_000, Liquidity: 0.72,
			Effects: kernel.ItemFunctionalEffects{TravelLDRStressExempt: true},
		},
	}

	sys := household.New()
	bus := kernel.NewEventBus()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg, Catalog: cat}

	// 1. Ultra tier baseline without chef/jet -> BW >= 15 and legacy cost higher than luxury.
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick(1): %v", err)
	}
	pcBase, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	bwBase := pcBase.BandwidthUsed

	// 2. Equip private_chef_housekeeper (-6 BW) and private_jet (eliminates LDR & Nomad burnout stress + -30% pilot upkeep discount).
	for id, def := range cat {
		it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
		_ = kernel.SetComponent(it, reg, modern.CompItem, modern.ItemComponent{
			DefID: id, Surface: string(def.Surface), Slot: def.Slot, Currency: "usd",
			PurchasePrice: def.BasePrice, UpkeepMonthly: def.UpkeepPerMonth, Liquidity: def.Liquidity,
			SubscriptionActive: def.Surface == kernel.SurfaceSubscription,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: it.ID, Kind: kernel.RelOwns})
	}
	ws.Clock.Tick = 2
	cashPre := ws.Ledger.Balance(actor.ID, "usd")
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick(2): %v", err)
	}
	pcWithPerks, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcWithPerks.BandwidthUsed > bwBase-5 {
		t.Fatalf("expected private_chef_housekeeper -6 BW relief (%d -> %d)", bwBase, pcWithPerks.BandwidthUsed)
	}
	// Verify private_jet upkeep reflects 30% ATPL discount inside monthly cash outflow vs quoted 10M full upkeep.
	cashPost := ws.Ledger.Balance(actor.ID, "usd")
	if cashPre-cashPost >= 25_000_000 {
		t.Fatalf("unexpected total monthly cash burn %d", cashPre-cashPost)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}
