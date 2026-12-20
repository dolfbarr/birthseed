package macro

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV140GeopoliticsSanctionsFreezeUnfreezeAndFiscalSnowball(t *testing.T) {
	ws := kernel.NewWorldState(42, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	comps := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(comps); err != nil {
		t.Fatal(err)
	}
	bus := kernel.NewEventBus()

	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	_ = ws.Ledger.Mint(0, capPool.ID, kernel.ReserveCurrency, 1_000_000_000_000, "test:seed")

	usa := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindCountry, DefID: "modern:country:usa", Alive: true,
		BaseStats: map[kernel.StatID]float64{
			StatGDPGrowth: 0.025, StatInflation: 0.025, StatPolicyRate: 0.04, StatUnemployment: 0.04, StatStability: 80,
		},
	})
	_ = kernel.SetComponent(usa, comps, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: kernel.ReserveCurrency, PotentialGDP: 0.022, TargetInflation: 0.02,
		NaturalUnemp: 0.04, NeutralRate: 0.035, CPIIndex: 1.0, RulingCoalition: modern.CoalitionProMarket,
		DebtToGDP: 1.24,
	})

	tur := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindCountry, DefID: "modern:country:tur", Alive: true,
		BaseStats: map[kernel.StatID]float64{
			StatGDPGrowth: 0.02, StatInflation: 0.18, StatPolicyRate: 0.16, StatUnemployment: 0.10, StatStability: 42,
		},
	})
	_ = kernel.SetComponent(tur, comps, modern.CompCountry, modern.CountryComponent{
		ISO3: "TUR", Currency: kernel.ReserveCurrency, PotentialGDP: 0.03, TargetInflation: 0.05,
		NaturalUnemp: 0.09, NeutralRate: 0.10, CPIIndex: 1.0, RulingCoalition: modern.CoalitionStateCap,
		SanctionRisk: 0.90, DebtToGDP: 0.85, ForeignDebtShare: 0.60,
	})

	// Person from TUR holding a USA market share + offshore balance.
	p := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(p, comps, modern.CompPerson, modern.PersonComponent{
		CitizenshipCountryID: tur.ID,
		ResidenceCountryID:   tur.ID,
		OffshoreBalanceUSD:   5_000_000,
		FrozenEscrowByCcy:    map[kernel.ResourceID]kernel.Amount{kernel.ReserveCurrency: 250_000},
	})
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, comps, modern.CompMarket, modern.MarketComponent{
		CountryID: usa.ID, Currency: kernel.ReserveCurrency, Price: 10_000,
	})
	ownRel := ws.Graph.Add(kernel.Relation{
		From: p.ID, To: mkt.ID, Kind: kernel.RelOwns,
		Meta: map[string]float64{"qty_millis": 1000},
	})

	ctx := &kernel.TickContext{State: ws, Components: comps, Bus: bus}
	// Run macro system across several quarters to exercise DebtToGDP snowball & geopolitics.
	sys := New()
	for tick := kernel.Tick(1); tick <= 24; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("macro tick %d: %v", tick, err)
		}
	}

	// Explicitly exercise freeze & unfreeze escrow release with strict conservation.
	countries := map[kernel.EntityID]modern.CountryComponent{}
	c1, _, _ := kernel.GetComponent[modern.CountryComponent](usa, comps, modern.CompCountry)
	c2, _, _ := kernel.GetComponent[modern.CountryComponent](tur, comps, modern.CompCountry)
	countries[usa.ID] = c1
	countries[tur.ID] = c2
	if c1.SovereignRating == "" || c2.DebtToGDP <= 0 {
		t.Fatalf("expected DebtToGDP and SovereignRating updated: usa=%+v tur=%+v", c1.SovereignRating, c2.DebtToGDP)
	}

	freezeCrossBorderAssetsForPair(ctx, usa.ID, tur.ID, countries)
	if ownRel.Meta["frozen_by"] != float64(usa.ID) {
		t.Fatalf("expected market holding frozen by USA, got %v", ownRel.Meta["frozen_by"])
	}
	pcFrozen, _, _ := kernel.GetComponent[modern.PersonComponent](p, comps, modern.CompPerson)
	if pcFrozen.FrozenOffshoreUSD != 5_000_000 {
		t.Fatalf("expected offshore frozen, got %d", pcFrozen.FrozenOffshoreUSD)
	}

	unfreezeCrossBorderAssetsForPair(ctx, usa.ID, tur.ID, capPool.ID)
	if ownRel.Meta["frozen_by"] != 0 {
		t.Fatalf("expected market holding unfrozen, got %v", ownRel.Meta["frozen_by"])
	}
	if ws.Ledger.Balance(p.ID, kernel.ReserveCurrency) != 250_000 {
		t.Fatalf("expected 250000 escrow released to owner, got %d", ws.Ledger.Balance(p.ID, kernel.ReserveCurrency))
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed: %v", err)
	}
	if id := SanctionModifierID(usa.ID, tur.ID); id == "" {
		t.Fatal("expected non-empty modifier ID")
	}

	// Also exercise property/bond/deposit/business freeze & unfreeze + sanctions de-escalation & lifting.
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	cityUSA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cityUSA, comps, modern.CompCity, modern.CityComponent{CountryID: usa.ID})
	_ = kernel.SetComponent(prop, comps, modern.CompProperty, modern.PropertyComponent{CityID: cityUSA.ID, Currency: kernel.ReserveCurrency})
	ws.Graph.Add(kernel.Relation{From: p.ID, To: prop.ID, Kind: kernel.RelOwns})
	bnd := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bnd, comps, modern.CompBond, modern.BondHoldingComponent{CountryID: usa.ID, Principal: 100_000})
	ws.Graph.Add(kernel.Relation{From: p.ID, To: bnd.ID, Kind: kernel.RelOwns})
	dep := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(dep, comps, modern.CompDeposit, modern.DepositComponent{CountryID: usa.ID, Principal: 100_000})
	ws.Graph.Add(kernel.Relation{From: p.ID, To: dep.ID, Kind: kernel.RelOwns})
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(biz, comps, modern.CompFirm, modern.FirmComponent{CityID: cityUSA.ID})
	ws.Graph.Add(kernel.Relation{From: p.ID, To: biz.ID, Kind: kernel.RelOwns})

	freezeCrossBorderAssetsForPair(ctx, usa.ID, tur.ID, countries)
	unfreezeCrossBorderAssetsForPair(ctx, usa.ID, tur.ID, capPool.ID)

	// Force sanction de-escalation & lifting when TUR stabilizes (clear any earlier escalated edges first).
	for _, rid := range ws.Graph.FindBetween(usa.ID, tur.ID, kernel.RelSanctions) {
		ws.Graph.Remove(rid)
	}
	ws.Graph.Add(kernel.Relation{From: usa.ID, To: tur.ID, Kind: kernel.RelSanctions, Strength: 0.30, CreatedAt: 24, ExpiresAt: 60})
	c2.SanctionRisk = 0.10
	c2.RulingCoalition = modern.CoalitionProMarket
	_ = kernel.SetComponent(tur, comps, modern.CompCountry, c2)
	tur.BaseStats[StatStability] = 75
	ws.Clock.Tick = 27
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("de-escalation tick 27: %v", err)
	}
	if len(ws.Graph.FindBetween(usa.ID, tur.ID, kernel.RelSanctions)) != 0 {
		t.Fatal("expected Tier-1 sanction lifted once SanctionRisk < 0.30 and Stability >= 60")
	}
}
