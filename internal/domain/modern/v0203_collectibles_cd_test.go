package modern_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

type v0203DomainCatalog map[string]kernel.ItemDef

func (c v0203DomainCatalog) StatDef(kernel.StatID) (kernel.StatDef, bool) {
	return kernel.StatDef{}, false
}

func (c v0203DomainCatalog) ItemDef(id string) (kernel.ItemDef, bool) {
	v, ok := c[id]
	return v, ok
}

func (c v0203DomainCatalog) ResourceDef(kernel.ResourceID) (kernel.ResourceDef, bool) {
	return kernel.ResourceDef{}, false
}

func (c v0203DomainCatalog) SimPackHash() string { return "v0203-domain-test" }

func TestV0203AppreciatingCollectiblesCDHelpersAndLifestyleUltra(t *testing.T) {
	t.Parallel()

	// 1. EstimateItemResaleValue appreciation compounds cleanly and caps at 4.0x.
	art := modern.ItemComponent{
		DefID:                "blue_chip_art_collection",
		Surface:              string(kernel.SurfaceStore),
		Currency:             "usd",
		PurchasePrice:        10_000_000, // $100,000
		Liquidity:            0.90,
		AppreciationPerMonth: 0.008, // +0.8%/mo
		AcquiredTick:         0,
	}
	r0 := modern.EstimateItemResaleValue(art, 0)
	r24 := modern.EstimateItemResaleValue(art, 24)
	r1000 := modern.EstimateItemResaleValue(art, 1000)
	if r0 != 9_000_000 {
		t.Fatalf("expected tick-0 resale=9000000, got %d", r0)
	}
	if r24 <= r0 {
		t.Fatalf("expected appreciating collectible to grow at 24m (%d -> %d)", r0, r24)
	}
	if wantCap := kernel.Amount(36_000_000); r1000 != wantCap {
		t.Fatalf("expected 4.0x appreciation cap (%d), got %d", wantCap, r1000)
	}

	// 2. LifestyleUltra cost multiplier, ongoing stress relief, and romance compatibility gap.
	if modern.LifestyleLivingMult(modern.LifestyleUltra) <= modern.LifestyleLivingMult(modern.LifestyleLuxury) {
		t.Fatalf("expected LifestyleUltra mult > LifestyleLuxury")
	}
	stLux := modern.OngoingStressLoad(modern.OngoingStressInput{AgeYears: 35, LifestyleTier: modern.LifestyleLuxury})
	stUltra := modern.OngoingStressLoad(modern.OngoingStressInput{AgeYears: 35, LifestyleTier: modern.LifestyleUltra})
	if stUltra.EffectiveTarget >= stLux.EffectiveTarget {
		t.Fatalf("expected LifestyleUltra lower ambient stress target than Luxury (ultra=%.2f lux=%.2f)", stUltra.EffectiveTarget, stLux.EffectiveTarget)
	}

	// 3. NormalizeMarketAssetClass & IsNonDividendAssetClass.
	if got := modern.NormalizeMarketAssetClass(modern.MarketComponent{IsCompanyListing: true}); got != modern.AssetClassCompanyIPO {
		t.Fatalf("expected IPO normalized class, got %q", got)
	}
	if got := modern.NormalizeMarketAssetClass(modern.MarketComponent{}); got != modern.AssetClassSectorEquity {
		t.Fatalf("expected empty market default sector_equity, got %q", got)
	}
	for _, nonDiv := range []string{modern.AssetClassGold, modern.AssetClassCommodity, modern.AssetClassCrypto} {
		if !modern.IsNonDividendAssetClass(nonDiv) {
			t.Fatalf("expected %q to be non-dividend", nonDiv)
		}
	}
	if modern.IsNonDividendAssetClass(modern.AssetClassIndexETF) {
		t.Fatal("expected index_etf to remain dividend-paying")
	}

	// 4. CD rates, early penalties, Offshore private-bank rates & PrivateJetUpkeepScale.
	r3 := modern.ComputeCDAnnualRate(0.04, 3, 0)
	r12 := modern.ComputeCDAnnualRate(0.04, 12, 0)
	r36 := modern.ComputeCDAnnualRate(0.04, 36, 150)
	if !(r3 < r12 && r12 < r36) {
		t.Fatalf("expected monotonic CD yield 3m < 12m < 36m+WM: %.4f %.4f %.4f", r3, r12, r36)
	}
	if modern.CDEarlyPenaltyBps(3) >= modern.CDEarlyPenaltyBps(36) {
		t.Fatal("expected longer CD tenor early break penalty >= short tenor")
	}
	if modern.OffshorePrivateBankYieldRate("CYM", 150) <= modern.OffshorePrivateBankYieldRate("CHE", 0) {
		t.Fatal("expected wealth manager + offshore yield uplift")
	}

	// 5. NetWorth, Bankruptcy & AggregateActorItemEffects for new fields and CompDeposit.
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(203, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	cp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true, DefID: "modern:pool:capital_markets"})
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 500_000_000, "init")

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: cty.ID, MedianFormalWage: 400_000})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, Tags: map[string]bool{"atpl_pilot": true}})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 38, ResidenceCityID: city.ID, ResidenceCountryID: cty.ID,
	})

	if num, den := modern.PrivateJetUpkeepScale(ws, actor.ID, "private_jet"); num != 70 || den != 100 {
		t.Fatalf("expected 70/100 ATPL crew discount on private_jet, got %d/%d", num, den)
	}

	cat := v0203DomainCatalog{
		"private_chef_housekeeper": {
			ID: "private_chef_housekeeper", Surface: kernel.SurfaceSubscription, Slot: "domestic_staff",
			UpkeepPerMonth: 500_000, Effects: kernel.ItemFunctionalEffects{DomesticBWSave: 6},
		},
		"private_security_detail": {
			ID: "private_security_detail", Surface: kernel.SurfaceSubscription, Slot: "private_security",
			UpkeepPerMonth: 900_000, Effects: kernel.ItemFunctionalEffects{CrimeHazardDiscount: 0.70},
		},
		"private_wealth_manager": {
			ID: "private_wealth_manager", Surface: kernel.SurfaceSubscription, Slot: "wealth_manager",
			UpkeepPerMonth: 450_000, Effects: kernel.ItemFunctionalEffects{WealthYieldBonusBps: 150},
		},
		"private_jet": {
			ID: "private_jet", Surface: kernel.SurfaceStore, Slot: "aircraft",
			BasePrice: 2_000_000_000, UpkeepPerMonth: 10_000_000, Liquidity: 0.72,
			Effects: kernel.ItemFunctionalEffects{TravelLDRStressExempt: true},
		},
	}
	for id, def := range cat {
		it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
		_ = kernel.SetComponent(it, reg, modern.CompItem, modern.ItemComponent{
			DefID: id, Surface: string(def.Surface), Slot: def.Slot, Currency: "usd",
			PurchasePrice: def.BasePrice, UpkeepMonthly: def.UpkeepPerMonth, Liquidity: def.Liquidity,
			SubscriptionActive: def.Surface == kernel.SurfaceSubscription,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: it.ID, Kind: kernel.RelOwns})
	}
	agg := modern.AggregateActorItemEffects(ws, reg, cat, actor.ID, nil, nil, nil, nil)
	if agg.DomesticBWSave != 6 || agg.CrimeHazardDiscount != 0.70 || !agg.TravelLDRStressExempt || agg.WealthYieldBonusBps != 150 {
		t.Fatalf("unexpected v0203 aggregated item effects: %+v", agg)
	}

	// CompDeposit included in NetWorth using Principal only (no double-count of AccruedInterest) and liquidated cleanly in bankruptcy.
	nwBefore := modern.EstimateNetWorthUSD(ws, reg, actor.ID)
	cd := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(cd, reg, modern.CompDeposit, modern.DepositComponent{
		CountryID: cty.ID, Currency: "usd", Principal: 5_000_000, AccruedInterest: 100_000, AnnualRate: 0.045, TenorMonths: 12, MaturityTick: 12,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: cd.ID, Kind: kernel.RelOwns})
	nwAfter := modern.EstimateNetWorthUSD(ws, reg, actor.ID)
	if nwDelta := nwAfter - nwBefore; nwDelta != 5_000_000 {
		t.Fatalf("expected EstimateNetWorthUSD to add Principal only (5000000), got %d", nwDelta)
	}

	trBalBefore := ws.Ledger.Balance(tr.ID, "usd")
	bRes, bErr := modern.ExecuteDeepBankruptcy(ws, reg, cat, nil, actor.ID, cp.ID, true)
	trPaid := trBalBefore - ws.Ledger.Balance(tr.ID, "usd")
	if bErr != nil || bRes.BondsLiquidated < 1 || cd.Alive || trPaid != 5_000_000 {
		t.Fatalf("expected CompDeposit liquidated for Principal only (5000000): err=%v alive=%v paid=%d res=%+v", bErr, cd.Alive, trPaid, bRes)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}
