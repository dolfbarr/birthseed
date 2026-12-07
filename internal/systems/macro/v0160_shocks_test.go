package macro_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/macro"
)

func TestMacroRegimeShocksHaircutTariffExpiryAndHousingCycles(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(77, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "rub", Symbol: "₽", BaseFX: 90.0},
	}, 1, 2, 3)

	usa := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		macro.StatGDPGrowth: 0.03, macro.StatInflation: 0.03, macro.StatPolicyRate: 0.01, macro.StatUnemployment: 0.04, macro.StatStability: 85,
	}})
	_ = kernel.SetComponent(usa, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", PotentialGDP: 0.02, TargetInflation: 0.02, NaturalUnemp: 0.04, NeutralRate: 0.03, CPIIndex: 1.0,
	})
	chn := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		macro.StatGDPGrowth: 0.04, macro.StatInflation: 0.02, macro.StatPolicyRate: 0.02, macro.StatUnemployment: 0.05, macro.StatStability: 80,
	}})
	_ = kernel.SetComponent(chn, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "CHN", Currency: "usd", PotentialGDP: 0.03, TargetInflation: 0.02, NaturalUnemp: 0.05, NeutralRate: 0.03, CPIIndex: 1.0,
	})
	fragile := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		macro.StatGDPGrowth: -0.02, macro.StatInflation: 0.28, macro.StatPolicyRate: 0.12, macro.StatUnemployment: 0.11, macro.StatStability: 30,
	}})
	_ = kernel.SetComponent(fragile, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "RUS", Currency: "rub", PotentialGDP: 0.02, TargetInflation: 0.04, NaturalUnemp: 0.05, NeutralRate: 0.05, CPIIndex: 1.0,
	})

	holder := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = holder.ID
	bond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bond, reg, modern.CompBond, modern.BondHoldingComponent{
		CountryID: fragile.ID, Currency: "rub", Principal: 1_000_000, CouponRate: 0.12, YieldRate: 0.12, PurchaseCost: 1_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: holder.ID, To: bond.ID, Kind: kernel.RelOwns})

	// Seed an active Trade War with matching RelTariffs edges expiring at Tick 15, plus Housing Boom ready to overheat.
	ws.Clock.Tick = 12
	mrEnt, mr := modern.FindOrCreateMacroRegime(ws, reg)
	mr.ActiveShocks = []modern.ActiveMacroShock{
		{ID: "trade_12", Kind: modern.ShockTradeWar, Severity: 1.0, StartTick: 12, EndTick: 14},
		{ID: "boom_12", Kind: modern.ShockHousingBoom, Severity: 1.0, StartTick: 12, EndTick: 40, AffectedCountries: []kernel.EntityID{usa.ID}},
	}
	mr.HousingHeatByCty[usa.ID] = 0.72
	_ = kernel.SetComponent(mrEnt, reg, modern.CompMacroRegime, mr)
	ws.Graph.Add(kernel.Relation{From: usa.ID, To: chn.ID, Kind: kernel.RelTariffs, Strength: 0.25, CreatedAt: 12})
	ws.Graph.Add(kernel.Relation{From: chn.ID, To: usa.ID, Kind: kernel.RelTariffs, Strength: 0.25, CreatedAt: 12})

	bus := kernel.NewEventBus()
	haircutSeen := false
	bus.Subscribe(modern.EventSovereignHaircut, func(_ *kernel.TickContext, e kernel.Event) error {
		if p, ok := e.Payload.(modern.SovereignHaircutPayload); ok && p.CountryID == fragile.ID {
			haircutSeen = true
		}
		return nil
	})

	sys := macro.New()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Step through ticks until TradeWar expires (>= 14), HousingBust triggers, and endogenous haircut fires.
	bustSeen := false
	for i := 0; i < 45; i++ {
		fragile.BaseStats[macro.StatInflation] = 0.30
		fragile.BaseStats[macro.StatStability] = 30
		if i == 2 {
			// Flip USA real rate above +3% to pop hot housing boom -> housing bust.
			usa.BaseStats[macro.StatPolicyRate] = 0.10
		}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("macro tick %d: %v", i, err)
		}
		_ = bus.Drain(ctx)
		if _, cur, okM := modern.FindMacroRegime(ws, reg); okM {
			if _, ok := modern.HasActiveShock(cur, modern.ShockHousingBust, usa.ID); ok {
				bustSeen = true
			}
		}
		ws.Clock.Tick++
	}

	if len(ws.Graph.Incoming(chn.ID, kernel.RelTariffs)) != 0 || len(ws.Graph.Incoming(usa.ID, kernel.RelTariffs)) != 0 {
		t.Fatal("expected ShockTradeWar expiry to clean up RelTariffs edges")
	}
	if !haircutSeen {
		t.Fatal("expected endogenous ShockSovereignHaircut event for fragile high-inflation country")
	}
	bondAfter, _, _ := kernel.GetComponent[modern.BondHoldingComponent](bond, reg, modern.CompBond)
	if bondAfter.Principal >= 1_000_000 || bondAfter.HaircutCount < 1 || bondAfter.MoratoriumUntilTick <= 12 {
		t.Fatalf("expected bond haircut write-down and moratorium, got %+v", bondAfter)
	}
	fragCC, _, _ := kernel.GetComponent[modern.CountryComponent](fragile, reg, modern.CompCountry)
	if fragCC.CapitalControlRate < 0.20 || ws.Ledger.FXRates["rub"] <= 90.0 {
		t.Fatalf("expected sovereign haircut capital controls >= 0.20 and FX devaluation > 90: ctrl=%.2f fx=%.2f",
			fragCC.CapitalControlRate, ws.Ledger.FXRates["rub"])
	}

	if !bustSeen {
		t.Fatal("expected overheated USA housing boom to bust when realRate > 3%")
	}

	// Verify organic HousingBoom trigger across seeds (heat > 0.45 && realRate < 0).
	boomSeen := false
	for seed := uint64(1); seed <= 120 && !boomSeen; seed++ {
		regB := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(regB)
		wsB := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
		}, 1, 2, 3)
		wsB.Clock.Tick = 12
		c := wsB.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
			macro.StatGDPGrowth: 0.05, macro.StatInflation: 0.05, macro.StatPolicyRate: 0.01, macro.StatUnemployment: 0.04, macro.StatStability: 80,
		}})
		_ = kernel.SetComponent(c, regB, modern.CompCountry, modern.CountryComponent{
			ISO3: "FRA", Currency: "usd", PotentialGDP: 0.02, TargetInflation: 0.02, NaturalUnemp: 0.04, NeutralRate: 0.03, CPIIndex: 1.0,
		})
		mrBEnt, mrB := modern.FindOrCreateMacroRegime(wsB, regB)
		mrB.HousingHeatByCty[c.ID] = 0.50
		_ = kernel.SetComponent(mrBEnt, regB, modern.CompMacroRegime, mrB)
		if err := macro.New().Tick(&kernel.TickContext{State: wsB, Bus: kernel.NewEventBus(), Components: regB}); err != nil {
			t.Fatalf("boom tick: %v", err)
		}
		_, curB, _ := modern.FindMacroRegime(wsB, regB)
		if _, ok := modern.HasActiveShock(curB, modern.ShockHousingBoom, c.ID); ok {
			boomSeen = true
		}
	}
	if !boomSeen {
		t.Fatal("expected organic ShockHousingBoom launch across seed sweep")
	}
}

func TestMacroGlobalShockRollAndCreditSpread(t *testing.T) {
	t.Parallel()

	seenCredit := false
	seenEnergy := false
	seenTrade := false

	for seed := uint64(1); seed <= 250 && (!seenCredit || !seenEnergy || !seenTrade); seed++ {
		reg := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(reg)
		ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
			{ID: "eur", Symbol: "€", BaseFX: 0.92},
		}, 1, 2, 3)
		ws.StorytellerPreset = modern.PresetIntense
		ws.Clock.Tick = 12

		usa := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
			macro.StatGDPGrowth: 0.04, macro.StatInflation: 0.02, macro.StatPolicyRate: 0.01, macro.StatUnemployment: 0.04, macro.StatStability: 88,
		}})
		_ = kernel.SetComponent(usa, reg, modern.CompCountry, modern.CountryComponent{
			ISO3: "USA", Currency: "usd", PotentialGDP: 0.02, TargetInflation: 0.02, NaturalUnemp: 0.04, NeutralRate: 0.03, CPIIndex: 1.0,
		})
		chn := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
			macro.StatGDPGrowth: 0.05, macro.StatInflation: 0.02, macro.StatPolicyRate: 0.01, macro.StatUnemployment: 0.04, macro.StatStability: 85,
		}})
		_ = kernel.SetComponent(chn, reg, modern.CompCountry, modern.CountryComponent{
			ISO3: "CHN", Currency: "eur", PotentialGDP: 0.03, TargetInflation: 0.02, NaturalUnemp: 0.05, NeutralRate: 0.03, CPIIndex: 1.0,
		})

		mrEnt, mr := modern.FindOrCreateMacroRegime(ws, reg)
		mr.HousingHeatByCty[usa.ID] = 0.70
		mr.HousingHeatByCty[chn.ID] = 0.70
		_ = kernel.SetComponent(mrEnt, reg, modern.CompMacroRegime, mr)

		sys := macro.New()
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("seed %d tick: %v", seed, err)
		}
		_, curMR, _ := modern.FindMacroRegime(ws, reg)
		if _, ok := modern.HasActiveShock(curMR, modern.ShockEnergy, 0); ok {
			seenEnergy = true
			// Exercise ShockEnergy tick on exporter vs importer.
			ws.Clock.Tick++
			_ = sys.Tick(ctx)
		}
		if _, ok := modern.HasActiveShock(curMR, modern.ShockCreditCrisis, 0); ok {
			if curMR.CreditSpreadAdd != 0.035 {
				t.Fatalf("expected CreditSpreadAdd=0.035 on credit_crisis, got %f", curMR.CreditSpreadAdd)
			}
			seenCredit = true
			ws.Clock.Tick++
			_ = sys.Tick(ctx)
		}
		if _, ok := modern.HasActiveShock(curMR, modern.ShockTradeWar, 0); ok {
			if len(ws.Graph.Incoming(chn.ID, kernel.RelTariffs)) == 0 {
				t.Fatal("expected TradeWar to add RelTariffs edge")
			}
			seenTrade = true
			ws.Clock.Tick++
			_ = sys.Tick(ctx)
		}
	}
	if !seenCredit || !seenEnergy || !seenTrade {
		t.Fatalf("expected all 3 global shocks across seed sweep: energy=%v credit=%v trade=%v", seenEnergy, seenCredit, seenTrade)
	}
}
