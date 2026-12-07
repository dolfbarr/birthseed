package modern_test

import (
	"math"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestV0160MacroShocksBondsCOLAAndUnionDomainMath(t *testing.T) {
	t.Parallel()

	// 1. MacroRegime entity creation, shock lookup, energy exporter ISO & sector volatility/dividend defaults.
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(1601, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	ent, mr := modern.FindOrCreateMacroRegime(ws, reg)
	if ent == nil || ent.DefID != modern.MacroRegimePoolDefID {
		t.Fatalf("expected canonical macro_regime pool entity, got %+v", ent)
	}
	ent2, mr2, ok := modern.FindMacroRegime(ws, reg)
	if !ok || ent2.ID != ent.ID || mr2.CreditSpreadAdd != 0 {
		t.Fatalf("expected FindMacroRegime hit matching created pool: ok=%v", ok)
	}
	mr.ActiveShocks = []modern.ActiveMacroShock{
		{ID: "sh1", Kind: modern.ShockEnergy, Severity: 1.0, StartTick: 1, EndTick: 15},
		{ID: "sh2", Kind: modern.ShockTradeWar, Severity: 1.0, StartTick: 2, EndTick: 20, AffectedCountries: []kernel.EntityID{42}},
	}
	if _, has := modern.HasActiveShock(mr, modern.ShockEnergy, 99); !has {
		t.Fatal("expected global ShockEnergy to match country 99")
	}
	if _, has := modern.HasActiveShock(mr, modern.ShockTradeWar, 42); !has {
		t.Fatal("expected targeted ShockTradeWar to match country 42")
	}
	if _, has := modern.HasActiveShock(mr, modern.ShockTradeWar, 99); has {
		t.Fatal("expected targeted ShockTradeWar NOT to match country 99")
	}
	if !modern.IsEnergyExporterISO("USA") || !modern.IsEnergyExporterISO("NGA") || modern.IsEnergyExporterISO("DEU") {
		t.Fatal("unexpected IsEnergyExporterISO classification")
	}
	for _, sec := range []string{"tech", "energy", "finance", "real_estate", "consumer", "defense", "healthcare", "legal", "unknown"} {
		vol, div := modern.DefaultSectorVolAndDiv(sec)
		if vol <= 0 || div <= 0 {
			t.Fatalf("expected positive default vol & div for %q, got vol=%v div=%v", sec, vol, div)
		}
	}

	// 2. Duration bonds: yields, par-at-issuance parity, duration rally/drop, clamping, and moratorium discount.
	if modern.NormalizeBondTenor(12) != 12 || modern.NormalizeBondTenor(120) != 120 || modern.NormalizeBondTenor(7) != 60 {
		t.Fatal("unexpected NormalizeBondTenor normalization")
	}
	y1 := modern.SovereignBondYield(0.04, 85, 0.025, 12)
	y5 := modern.SovereignBondYield(0.04, 85, 0.025, 60)
	y10 := modern.SovereignBondYield(0.04, 85, 0.025, 120)
	if !(y1 < y5 && y5 < y10) {
		t.Fatalf("expected upward term slope y1 < y5 < y10, got %.4f / %.4f / %.4f", y1, y5, y10)
	}
	yEM := modern.SovereignBondYield(0.18, 40, 0.25, 120)
	if yEM <= y10 {
		t.Fatalf("expected higher EM sovereign spread/inflation yield (%.4f vs %.4f)", yEM, y10)
	}

	bond10 := modern.BondHoldingComponent{
		CountryID:    42,
		Currency:     "usd",
		Principal:    1_000_000,
		YieldRate:    y10,
		CouponRate:   y10,
		TenorMonths:  120,
		IssuedTick:   0,
		MaturityTick: 120,
		PurchaseCost: 1_000_000,
	}
	if par := modern.ComputeBondMarketValue(bond10, y10, 0); par != 1_000_000 {
		t.Fatalf("expected exact par valuation when yield==coupon, got %d", par)
	}
	if rally := modern.ComputeBondMarketValue(bond10, 0.01, 1); rally <= bond10.Principal {
		t.Fatalf("expected duration gain when market yield drops (0.0475 -> 0.01), got %d", rally)
	}
	if drop := modern.ComputeBondMarketValue(bond10, 0.14, 1); drop >= bond10.Principal {
		t.Fatalf("expected duration loss when market yield spikes, got %d", drop)
	}
	bondMor := bond10
	bondMor.MoratoriumUntilTick = 12
	if morVal := modern.ComputeBondMarketValue(bondMor, y10, 1); morVal >= 800_000 {
		t.Fatalf("expected 25%% moratorium distress discount, got %d", morVal)
	}

	// EstimateNetWorthUSD uses duration bond PV instead of stale face value.
	ctry := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindCountry,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"modern:stat:policy_rate": 0.005, "modern:stat:stability": 90, "modern:stat:inflation": 0.01},
	})
	bond10.CountryID = ctry.ID
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	bondEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bondEnt, reg, modern.CompBond, bond10)
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bondEnt.ID, Kind: kernel.RelOwns})
	if nw := modern.EstimateNetWorthUSD(ws, reg, actor.ID); nw <= bond10.Principal {
		t.Fatalf("expected EstimateNetWorthUSD to reflect bond duration rally above face %d, got %d", bond10.Principal, nw)
	}

	// 3. Partial COLA, Trade Unions, Storyteller frequency & Trade War +18% item pricing.
	if gap := modern.ComputeCOLAGap(1.12, 1.0); math.Abs(gap-0.12) > 1e-6 {
		t.Fatalf("expected 12%% COLA gap, got %.4f", gap)
	}
	ptHealthy := modern.ComputeAnnualCOLAPassThrough(0.035, 0.045, 75, 0)
	ptDistressed := modern.ComputeAnnualCOLAPassThrough(0.08, 0.045, 45, 3)
	if ptHealthy < 0.55 || ptHealthy > 0.80 || ptDistressed >= 0.50 {
		t.Fatalf("expected healthy pass-through in [0.55,0.80] (%.3f) > distressed <0.50 (%.3f)", ptHealthy, ptDistressed)
	}
	dues := modern.ComputeUnionMonthlyDues(500_000, 300_000)
	if dues != 6_000 {
		t.Fatalf("expected 1.2%% of $5,000 = $60 (6000 minor units), got %d", dues)
	}
	if modern.UnionLayoffHazardMult(true, "tech", "tech") != 0.70 || modern.UnionLayoffHazardMult(true, "tech", "finance") != 1.0 {
		t.Fatal("unexpected UnionLayoffHazardMult")
	}
	if modern.UnionInterviewBonus(true, "tech", "tech") != 0.04 || modern.UnionInterviewBonus(false, "tech", "tech") != 0.0 {
		t.Fatal("unexpected UnionInterviewBonus")
	}
	if modern.StorytellerConfigFor(modern.PresetCalm).MacroShockFreqMult >= modern.StorytellerConfigFor(modern.PresetIntense).MacroShockFreqMult {
		t.Fatal("expected Calm MacroShockFreqMult < Intense")
	}

	cc := &modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0, GDPPerCapitaUSD: 75000}
	city := &modern.CityComponent{MedianFormalWage: 600_000, CostOfLivingMult: 1.0}
	itDef := kernel.ItemDef{ID: "used_laptop", BasePrice: 50_000, PricingModel: kernel.PricingGlobalHardware}
	pBase, _ := modern.ComputeItemPricingWithShock(ws, reg, city, cc, nil, itDef, 0, false)
	pWar, _ := modern.ComputeItemPricingWithShock(ws, reg, city, cc, nil, itDef, 0, true)
	if pWar <= pBase || math.Abs(float64(pWar)/float64(pBase)-1.18) > 0.02 {
		t.Fatalf("expected ~+18%% Trade War hardware price surge: base=%d war=%d", pBase, pWar)
	}

	// Energy shock vehicle upkeep scale: baseline 1/1 -> ICE +35% -> EV +5%, non-vehicle 1/1.
	if n, d := modern.EnergyShockVehicleUpkeepScale(ws, reg, ctry.ID, []string{"vehicle"}); n != 1 || d != 1 {
		t.Fatalf("expected 1/1 without energy shock, got %d/%d", n, d)
	}
	mrEnt, mr := modern.FindOrCreateMacroRegime(ws, reg)
	mr.ActiveShocks = []modern.ActiveMacroShock{{Kind: modern.ShockEnergy, StartTick: 1, EndTick: 12}}
	_ = kernel.SetComponent(mrEnt, reg, modern.CompMacroRegime, mr)
	if n, d := modern.EnergyShockVehicleUpkeepScale(ws, reg, ctry.ID, []string{"vehicle"}); n != 135 || d != 100 {
		t.Fatalf("expected ICE vehicle +35%% energy shock scale (135/100), got %d/%d", n, d)
	}
	if n, d := modern.EnergyShockVehicleUpkeepScale(ws, reg, ctry.ID, []string{"vehicle", "ev_drivetrain"}); n != 105 || d != 100 {
		t.Fatalf("expected EV vehicle +5%% energy shock scale (105/100), got %d/%d", n, d)
	}
	if n, d := modern.EnergyShockVehicleUpkeepScale(ws, reg, ctry.ID, []string{"remote_ready"}); n != 1 || d != 1 {
		t.Fatalf("expected non-vehicle 1/1 scale during energy shock, got %d/%d", n, d)
	}
}
