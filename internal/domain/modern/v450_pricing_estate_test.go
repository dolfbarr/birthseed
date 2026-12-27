package modern

import (
	"math"
	"testing"

	"birthseed/internal/kernel"
)

type v450PricingCatalog struct {
	items map[string]kernel.ItemDef
}

func (c v450PricingCatalog) ItemDef(id string) (kernel.ItemDef, bool) {
	v, ok := c.items[id]
	return v, ok
}

func (v450PricingCatalog) ResourceDef(_ kernel.ResourceID) (kernel.ResourceDef, bool) {
	return kernel.ResourceDef{}, false
}

func (v450PricingCatalog) Render(_, key string, _ map[string]kernel.ParamValue, _ func(kernel.EntityID) string) string {
	return key
}

func (v450PricingCatalog) StatDef(id kernel.StatID) (kernel.StatDef, bool) {
	return kernel.StatDef{ID: id}, false
}
func (v450PricingCatalog) SimPackHash() string { return "v450_test" }

func TestV450PricingModelsResaleEffectsAndTags(t *testing.T) {
	t.Parallel()

	// HobbySpeedMultiplier.
	eff := ItemAggregateEffects{HobbySpeedByDomain: map[string]float64{HobbyDomainArts: 0.20, "painting": 0.25}}
	if got := eff.HobbySpeedMultiplier(HobbyDomainArts, "painting"); math.Abs(got-1.35) > 1e-9 {
		t.Fatalf("HobbySpeedMultiplier clamped = %f, want 1.35", got)
	}

	// CountryHealthcareRegime & HardwareImportMult across every branch.
	if CountryHealthcareRegime("GBR", 45_000) == "" || CountryHealthcareRegime("NGA", 2_000) == "" {
		t.Fatal("CountryHealthcareRegime returned empty")
	}
	for _, tc := range []struct {
		iso, slot string
		tags      []string
		gdp       int64
		want      float64
	}{
		{"USA", "", nil, 70_000, 1.08},
		{"DEU", "", nil, 50_000, 1.19},
		{"JPN", "", nil, 40_000, 1.10},
		{"SGP", "", []string{"vehicle"}, 75_000, 2.40},
		{"SGP", "", nil, 75_000, 1.09},
		{"TUR", "", []string{"vehicle"}, 12_000, 1.55},
		{"TUR", "", nil, 12_000, 1.24},
		{"NGA", "utility", nil, 2_000, 1.12},
		{"NGA", "", nil, 2_000, 1.18},
		{"FRA", "", nil, 45_000, 1.21},
		{"CAN", "", nil, 55_000, 1.10},
		{"BRA", "", []string{"vehicle"}, 10_000, 1.32},
		{"BRA", "", nil, 10_000, 1.18},
		{"KEN", "", nil, 2_000, 1.20},
	} {
		if got := HardwareImportMult(tc.iso, tc.slot, tc.tags, tc.gdp); got != tc.want {
			t.Fatalf("HardwareImportMult(%s,%s,%v,%d)=%f want %f", tc.iso, tc.slot, tc.tags, tc.gdp, got, tc.want)
		}
	}

	// PPPScale, ScaleUSD2026LocalPPP, roundNonZeroAmount edge cases.
	if PPPScale(nil, nil, 1.0, 1.0) != 1.0 {
		t.Fatal("nil city PPPScale must be 1.0")
	}
	if ScaleUSD2026LocalPPP(nil, nil, nil, nil, 0) != 0 {
		t.Fatal("zero baseUSDMinor must return 0")
	}
	if roundNonZeroAmount(0) != 0 || roundNonZeroAmount(math.NaN()) != 0 || roundNonZeroAmount(25) != 100 {
		t.Fatal("roundNonZeroAmount edge cases failed")
	}

	comps := kernel.NewComponentRegistry()
	if err := RegisterAll(comps); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(4501, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "ngn", Symbol: "N", BaseFX: 1500.0},
	}, 1, 2, 3)
	ws.RedenomFactor = map[kernel.ResourceID]float64{"ngn": 1.0}
	ws.Clock.Tick = 6 // summer month -> extremeClimate true

	usaEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{"modern:stat:stability": 55}})
	usaCC := CountryComponent{ISO3: "USA", Currency: "usd", GDPPerCapitaUSD: 75_000, CPIIndex: 1.35, PPPAnchorMinor: 600_000}
	_ = kernel.SetComponent(usaEnt, comps, CompCountry, usaCC)
	ngaCC := CountryComponent{ISO3: "NGA", Currency: "ngn", GDPPerCapitaUSD: 2_000, CPIIndex: 1.40, PPPAnchorMinor: 600_000}
	gbrCC := CountryComponent{ISO3: "GBR", Currency: "usd", GDPPerCapitaUSD: 48_000, CPIIndex: 1.10}
	nyc := CityComponent{CountryID: usaEnt.ID, MedianFormalWage: 600_000, CostOfLivingMult: 1.25, Population: 8_000_000}
	lagos := CityComponent{MedianFormalWage: 250_000, CostOfLivingMult: 0.45, Population: 14_000_000}

	if ScaleUSD2026LocalPPP(ws, comps, &nyc, &usaCC, 50_000) <= 0 {
		t.Fatal("ScaleUSD2026LocalPPP should be positive")
	}

	// ComputeItemPricingWithShock across all pricing models, health regimes, tax retainer, exam fees, EV shield, trade war.
	car := &CareerComponent{CareerDefID: "swe", Rung: 3, RemoteTier: RemoteOnsite}
	pPlusUS, uPlusUS := ComputeItemPricingWithShock(ws, comps, &nyc, &usaCC, car, kernel.ItemDef{
		ID: "health_plan_plus", Surface: kernel.SurfaceSubscription, UpkeepPerMonth: 60_000,
	}, 0, false)
	_, uPlusUK := ComputeItemPricingWithShock(ws, comps, &nyc, &gbrCC, car, kernel.ItemDef{
		ID: "health_plan_plus", Surface: kernel.SurfaceSubscription, UpkeepPerMonth: 60_000,
	}, 0, false)
	_, uPlusNG := ComputeItemPricingWithShock(ws, comps, &lagos, &ngaCC, car, kernel.ItemDef{
		ID: "health_plan_plus", Surface: kernel.SurfaceSubscription, UpkeepPerMonth: 60_000,
	}, 0, false)
	_, uBasicUK := ComputeItemPricingWithShock(ws, comps, &nyc, &gbrCC, car, kernel.ItemDef{
		ID: "basic_health_plan", Surface: kernel.SurfaceSubscription, UpkeepPerMonth: 30_000,
	}, 0, false)
	_, uBasicNG := ComputeItemPricingWithShock(ws, comps, &lagos, &ngaCC, car, kernel.ItemDef{
		ID: "basic_health_plan", Surface: kernel.SurfaceSubscription, UpkeepPerMonth: 30_000,
	}, 0, false)
	if pPlusUS != 0 || uPlusUS <= 0 || uPlusUK <= 0 || uPlusNG <= 0 || uBasicUK <= 0 || uBasicNG <= 0 {
		t.Fatalf("unexpected health subscription pricing: p=%d us=%d uk=%d ng=%d buk=%d bng=%d", pPlusUS, uPlusUS, uPlusUK, uPlusNG, uBasicUK, uBasicNG)
	}
	_, uRetBase := ComputeItemPricing(ws, comps, &nyc, &usaCC, car, kernel.ItemDef{ID: "tax_legal_retainer", Surface: kernel.SurfaceSubscription, UpkeepPerMonth: 50_000}, 100_000)
	_, uRetUHNW := ComputeItemPricing(ws, comps, &nyc, &usaCC, car, kernel.ItemDef{ID: "tax_legal_retainer", Surface: kernel.SurfaceSubscription, UpkeepPerMonth: 50_000}, 2_000_000_000)
	if uRetUHNW <= uRetBase*2 {
		t.Fatalf("UHNW retainer (%d) should be ~2.5x base (%d)", uRetUHNW, uRetBase)
	}
	pExamDom, uExamDom := ComputeItemPricing(ws, comps, &nyc, &usaCC, car, kernel.ItemDef{ID: "bar_exam", Surface: kernel.SurfaceCredential, BasePrice: 100_000, JurisdictionScoped: true}, 0)
	pExamGlob, _ := ComputeItemPricing(ws, comps, &nyc, &usaCC, car, kernel.ItemDef{ID: "cfa", Surface: kernel.SurfaceCredential, BasePrice: 100_000}, 0)
	if pExamDom <= 0 || uExamDom != 0 || pExamGlob <= 0 {
		t.Fatalf("exam fee pricing invalid: dom=%d glob=%d", pExamDom, pExamGlob)
	}
	pReg, uReg := ComputeItemPricingWithShock(ws, comps, &nyc, &usaCC, car, kernel.ItemDef{
		ID: "scooter", PricingModel: kernel.PricingRegionalIndexed, Slot: "transport", BasePrice: 200_000, UpkeepPerMonth: 10_000,
	}, 0, true)
	pRegNoWar, _ := ComputeItemPricingWithShock(ws, comps, &nyc, &usaCC, car, kernel.ItemDef{
		ID: "scooter", PricingModel: kernel.PricingRegionalIndexed, Slot: "transport", BasePrice: 200_000, UpkeepPerMonth: 10_000,
	}, 0, false)
	if pReg <= pRegNoWar || uReg <= 0 {
		t.Fatalf("trade war tariff failed: war=%d nowar=%d upkeep=%d", pReg, pRegNoWar, uReg)
	}
	pAsset, uAsset := ComputeItemPricing(ws, comps, &nyc, &usaCC, car, kernel.ItemDef{
		ID: "ev_sedan", PricingModel: kernel.PricingAssetTier, Slot: "transport", BasePrice: 4_000_000, UpkeepPerMonth: 40_000, GrantedTags: []string{"vehicle", "ev_drivetrain"},
	}, 0)
	pHW, uHW := ComputeItemPricing(ws, comps, &nyc, &usaCC, car, kernel.ItemDef{
		ID: "laptop", Slot: "computing", BasePrice: 150_000, UpkeepPerMonth: 5_000,
	}, 0)
	if pAsset <= 0 || uAsset <= 0 || pHW <= 0 || uHW <= 0 {
		t.Fatalf("asset/hw pricing invalid: %d %d %d %d", pAsset, uAsset, pHW, uHW)
	}

	// EstimateItemResaleValue across appreciating cap, depreciating floor, heirloom bonus, non-resalable surfaces.
	if EstimateItemResaleValue(ItemComponent{PurchasePrice: 100_000, Liquidity: 0}, 50) != 0 ||
		EstimateItemResaleValue(ItemComponent{PurchasePrice: 100_000, Liquidity: 0.8, Surface: string(kernel.SurfaceCredential)}, 50) != 0 {
		t.Fatal("illiquid/credential resale must be 0")
	}
	appVal := EstimateItemResaleValue(ItemComponent{
		PurchasePrice: 100_000, Liquidity: 0.9, AcquiredTick: 0, AppreciationPerMonth: 0.10, IsHeirloom: true, HeirloomGenCount: 3,
	}, 100)
	depVal := EstimateItemResaleValue(ItemComponent{
		PurchasePrice: 100_000, Liquidity: 0.8, AcquiredTick: 0, DepreciationPerMonth: 0.20,
	}, 100)
	if appVal <= 360_000 || depVal != 12_000 {
		t.Fatalf("unexpected resale values: app=%d dep=%d", appVal, depVal)
	}

	// AggregateActorItemEffects + EnergyShockVehicleUpkeepScale + PrivateJetUpkeepScale + EstimateMonthlyItemUpkeep + RebuildActorItemTags.
	cat := v450PricingCatalog{items: map[string]kernel.ItemDef{
		"solar_backup": {
			ID: "solar_backup", Slot: "utility", BasePrice: 500_000, UpkeepPerMonth: 5_000,
			GrantedTags: []string{"grid_resilient", "climate_controlled", "home_cooking", "remote_ready", "pro_gear", "active_commute", "ergonomic_setup", "connected_mobile", "status", "transit_pass", "fitness_gear", "arts_gear", "maker_gear", "home_medical", TagAssistiveMobility, TagAssistiveHearing, TagAssistiveVision, TagAssistiveAAC},
			Effects: kernel.ItemFunctionalEffects{
				CommuteBWSave: 8, DomesticBWSave: 10, WealthYieldBonusBps: 300,
				CrimeHazardDiscount: 0.30, TravelLDRStressExempt: true, MedicalCostDiscount: 0.50,
				HobbySpeedBonus: 0.15, AmbientStressOffset: -2.0, AmbientStressCond: "high_outage_grid",
			},
		},
		"ev_car": {
			ID: "ev_car", Slot: "transport", BasePrice: 3_000_000, UpkeepPerMonth: 30_000,
			GrantedTags: []string{"vehicle", "ev_drivetrain"},
			Effects: kernel.ItemFunctionalEffects{
				CommuteBWSave: 4, AmbientStressOffset: -1.5, AmbientStressCond: "onsite_job",
				HobbySpeedBonus: 0.10, HobbyDomains: []string{HobbyDomainSports, "running"},
			},
		},
		"cheap_car": {
			ID: "cheap_car", Slot: "transport", BasePrice: 500_000, UpkeepPerMonth: 20_000,
			GrantedTags: []string{"vehicle"},
		},
		"private_jet": {
			ID: "private_jet", BasePrice: 50_000_000, UpkeepPerMonth: 500_000,
			GrantedTags: []string{"vehicle", "private_aviation", "retained_counsel"},
			Effects: kernel.ItemFunctionalEffects{
				AmbientStressOffset: -1.0, AmbientStressCond: "extreme_climate",
			},
		},
		"sports_watch": {
			ID: "sports_watch", BasePrice: 20_000,
			Effects: kernel.ItemFunctionalEffects{AmbientStressOffset: -1.0, AmbientStressCond: "active_sports_hobby"},
		},
		"ergo_chair": {
			ID: "ergo_chair", BasePrice: 40_000,
			Effects: kernel.ItemFunctionalEffects{AmbientStressOffset: -1.0, AmbientStressCond: "high_bw_work"},
		},
		"gated_gear": {
			ID: "gated_gear", Surface: kernel.SurfaceStore, BasePrice: 50_000, RequiredCredTags: []string{"missing_cred"},
			Effects: kernel.ItemFunctionalEffects{StudyRateBonus: 0.99},
		},
		"bar_exam_license": {
			ID: "bar_exam_license", Surface: kernel.SurfaceCredential, JurisdictionScoped: true,
			Effects: kernel.ItemFunctionalEffects{StudyRateBonus: 0.50},
		},
	}}

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, Tags: map[string]bool{"atpl_pilot": true, "pro_gear": true}})
	pc := PersonComponent{ResidenceCountryID: usaEnt.ID, BandwidthUsed: 60}
	_ = kernel.SetComponent(actor, comps, CompPerson, pc)
	_ = kernel.SetComponent(actor, comps, CompHobbies, HobbiesComponent{
		Hobbies: []HobbyRecord{{Active: true, Domain: HobbyDomainSports}},
	})
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, comps, CompProperty, PropertyComponent{IsPrimary: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})

	addItem := func(defID, jur string, tick kernel.Tick) {
		it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
		_ = kernel.SetComponent(it, comps, CompItem, ItemComponent{
			DefID: defID, Currency: "usd", UpkeepMonthly: 10_000, JurisdictionISO3: jur, AcquiredTick: tick,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: it.ID, Kind: kernel.RelOwns})
	}
	addItem("solar_backup", "", 1)
	addItem("ev_car", "", 2)
	addItem("cheap_car", "", 1)
	addItem("private_jet", "", 3)
	addItem("sports_watch", "", 4)
	addItem("ergo_chair", "", 5)
	addItem("gated_gear", "", 6)
	addItem("bar_exam_license", "JPN", 7)

	agg := AggregateActorItemEffects(ws, comps, cat, actor.ID, &nyc, &usaCC, &pc, car)
	if agg.StudyRateBonus != 0 {
		t.Fatalf("gated/unrecognized items leaked StudyRateBonus=%f", agg.StudyRateBonus)
	}
	if agg.CommuteBWSave != 5 || agg.DomesticBWSave != 8 || agg.WealthYieldBonusBps != 250 {
		t.Fatalf("cap enforcement failed: commute=%d domestic=%d wealth=%d", agg.CommuteBWSave, agg.DomesticBWSave, agg.WealthYieldBonusBps)
	}
	if agg.AmbientStressOffset != MaxItemStressModifier {
		t.Fatalf("AmbientStressOffset=%f want clamped %f", agg.AmbientStressOffset, MaxItemStressModifier)
	}
	if !agg.HasEVDrivetrain || !agg.HasAssistiveAAC || !agg.TravelLDRStressExempt {
		t.Fatalf("missing expected aggregate flags: %+v", agg)
	}

	// Active energy shock -> EV +5%, ICE +35%; private jet pilot discount 70/100.
	mrEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: MacroRegimePoolDefID, Alive: true})
	_ = kernel.SetComponent(mrEnt, comps, CompMacroRegime, MacroRegimeComponent{
		ActiveShocks: []ActiveMacroShock{{Kind: ShockEnergy, Severity: 1.0}},
	})
	if n, d := EnergyShockVehicleUpkeepScale(ws, comps, usaEnt.ID, []string{"vehicle", "ev_drivetrain"}); n != 105 || d != 100 {
		t.Fatalf("EV shock scale = %d/%d, want 105/100", n, d)
	}
	if n, d := EnergyShockVehicleUpkeepScale(ws, comps, usaEnt.ID, []string{"vehicle"}); n != 135 || d != 100 {
		t.Fatalf("ICE shock scale = %d/%d, want 135/100", n, d)
	}
	if n, d := PrivateJetUpkeepScale(ws, actor.ID, "private_jet"); n != 70 || d != 100 {
		t.Fatalf("PrivateJet pilot discount = %d/%d, want 70/100", n, d)
	}
	if upkeep := EstimateMonthlyItemUpkeep(ws, comps, cat, actor.ID, &nyc, &usaCC, car, 0); upkeep <= 0 {
		t.Fatalf("EstimateMonthlyItemUpkeep = %d, want > 0", upkeep)
	}

	RebuildActorItemTags(ws, comps, cat, actor)
	if !actor.Tags["retained_counsel"] || !actor.Tags["ev_drivetrain"] {
		t.Fatalf("RebuildActorItemTags missing expected tags: %+v", actor.Tags)
	}
	pcAfter, _, _ := kernel.GetComponent[PersonComponent](actor, comps, CompPerson)
	if !pcAfter.TaxRetainerActive {
		t.Fatal("expected TaxRetainerActive synced to true")
	}
}

func TestV450EstateWaterfallValuationTaxAndAll9Tiers(t *testing.T) {
	t.Parallel()

	if RetirementExemptionUSDForISO("USA", 80_000) != USARetirementExemptionUSD {
		t.Fatal("USA retirement exemption mismatch")
	}
	if RetirementExemptionUSDForISO("IND", 0) <= 0 || RetirementExemptionUSDForISO("IND", 2_500) >= USARetirementExemptionUSD {
		t.Fatal("non-USA retirement exemption scaling mismatch")
	}

	// ComputeUnifiedEstateOrGiftTaxUSD: living annual exclusion, exemption consumption, taxable gift, death estate.
	if tax, used := ComputeUnifiedEstateOrGiftTaxUSD(0, 0.40, "USA", 0, false, 1.0); tax != 0 || used != 0 {
		t.Fatal("zero estate must yield zero tax")
	}
	if tax, used := ComputeUnifiedEstateOrGiftTaxUSD(1_000_000, 0.40, "USA", 0, true, 1.0); tax != 0 || used != 0 {
		t.Fatalf("gift under annual exclusion should be tax-free and not burn lifetime exemption: tax=%d used=%d", tax, used)
	}
	if tax, used := ComputeUnifiedEstateOrGiftTaxUSD(5_000_000, 0.40, "USA", 0, true, 1.0); tax != 0 || used != 3_200_000 {
		t.Fatalf("gift within lifetime exemption mismatch: tax=%d used=%d", tax, used)
	}
	taxGift, usedGift := ComputeUnifiedEstateOrGiftTaxUSD(2_000_000_000, 0.40, "USA", 1_000_000_000, true, 1.0)
	if taxGift <= 0 || usedGift <= 1_000_000_000 {
		t.Fatalf("large living gift should incur tax: tax=%d used=%d", taxGift, usedGift)
	}
	taxDeath, _ := ComputeUnifiedEstateOrGiftTaxUSD(2_000_000_000, 0.40, "USA", 1_000_000_000, false, 0)
	if taxDeath <= 0 {
		t.Fatalf("large death estate should incur tax: %d", taxDeath)
	}

	// Full 9-tier Estate Valuation + RaiseEstateLiquidityUSD test preserving strict SFC!
	comps := kernel.NewComponentRegistry()
	if err := RegisterAll(comps); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(4502, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	lender := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 500_000_000, "init")
	_ = ws.Ledger.Mint(0, hhPool.ID, "usd", 500_000_000, "init")

	owner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	coOwner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	heir := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	escrow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, owner.ID, "usd", 100_000, "init") // $1k initial cash
	_ = ws.Ledger.Mint(0, escrow.ID, "usd", 500_000, "init")

	// Tier 1: Savings, CD, Bond.
	savEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(savEnt, comps, CompSavings, SavingsAccountComponent{Currency: "usd", Balance: 200_000})
	cdEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(cdEnt, comps, CompDeposit, DepositComponent{Currency: "usd", Principal: 300_000, AccruedInterest: 10_000})
	bondEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bondEnt, comps, CompBond, BondHoldingComponent{Currency: "usd", Principal: 400_000, YieldRate: 0.04, CouponRate: 0.04})

	// Tier 2: Equity (full + partial test).
	mktEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mktEnt, comps, CompMarket, MarketComponent{Currency: "usd", Price: 10_000})

	// Tier 3: Collectible.
	itemEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(itemEnt, comps, CompItem, ItemComponent{Currency: "usd", PurchasePrice: 500_000, Liquidity: 0.80, Surface: "store"})

	// Tier 5: Non-primary property with senior mortgage, co-owner, and business premises.
	loanEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	cLoan := ws.Contracts.Add(kernel.Contract{Payer: owner.ID, Payee: lender.ID, Resource: "usd", ArrearsAmount: 50_000, Active: true})
	_ = kernel.SetComponent(loanEnt, comps, CompLoan, LoanComponent{Currency: "usd", RemainingPrincipal: 200_000, LenderID: lender.ID, ContractID: cLoan.ID})
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: loanEnt.ID, Kind: kernel.RelOwes})

	bizOccupied := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	npProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = ws.Ledger.Mint(0, bizOccupied.ID, "usd", 1_000_000, "init")
	_ = kernel.SetComponent(bizOccupied, comps, CompFirm, FirmComponent{
		Currency: "usd", PlayerOwned: true, TrailingEBITDA: []kernel.Amount{200_000, 200_000}, PremisesPropertyID: npProp.ID,
	})
	_ = kernel.SetComponent(npProp, comps, CompProperty, PropertyComponent{
		Currency: "usd", CurrentValue: 1_000_000, IsPrimary: false, LoanEntityID: loanEnt.ID,
		CoOwnerID: coOwner.ID, CoOwnerShareBps: 2500, OccupiedByBusinessID: bizOccupied.ID,
	})

	// Tier 7: Primary property.
	priProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(priProp, comps, CompProperty, PropertyComponent{Currency: "usd", CurrentValue: 1_000_000, IsPrimary: true})

	// Tier 8: Private business WITH heir (skipped) + private business WITHOUT heir (sold).
	bizHeir := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = ws.Ledger.Mint(0, bizHeir.ID, "usd", 1_000_000, "init")
	_ = kernel.SetComponent(bizHeir, comps, CompFirm, FirmComponent{
		Currency: "usd", PlayerOwned: true, TrailingEBITDA: []kernel.Amount{200_000}, HeirGMID: heir.ID,
	})

	// Tier 9: Family Office GP sweep.
	foEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFamilyOffice, Alive: true})
	_ = ws.Ledger.Mint(0, foEnt.ID, "usd", 1_500_000, "init")
	_ = kernel.SetComponent(foEnt, comps, CompFamilyOffice, FamilyOfficeComponent{
		OwnerID: owner.ID, Currency: "usd", GPCapital: 1_500_000,
	})

	pc := PersonComponent{
		OffshoreBalanceUSD: 600_000,
		FrozenOffshoreUSD:  100_000,
		TrustFunds: []TrustFundAccount{{
			Kind: TrustKindChildTrust, Status: "locked", CreatedTick: 0, EscrowEntityID: escrow.ID, Currency: "usd",
		}},
		AngelInvestments: []AngelInvestment{{
			ID: "ang1", Status: PrivateWealthStatusActive, InvestedLocal: 400_000, Currency: "usd",
		}},
		LPFundCommitments: []LPFundCommitment{{
			ID: "lp1", Status: PrivateWealthStatusActive, CalledLocal: 400_000, CurrentNAVLocal: 400_000, Currency: "usd",
		}},
	}
	_ = kernel.SetComponent(owner, comps, CompPerson, pc)

	for _, to := range []kernel.EntityID{savEnt.ID, cdEnt.ID, bondEnt.ID, itemEnt.ID, npProp.ID, priProp.ID, bizOccupied.ID, bizHeir.ID, foEnt.ID} {
		ws.Graph.Add(kernel.Relation{From: owner.ID, To: to, Kind: kernel.RelOwns})
	}
	ws.Graph.Add(kernel.Relation{
		From: owner.ID, To: mktEnt.ID, Kind: kernel.RelOwns,
		Meta: map[string]float64{"qty_millis": 50_000, "cost_basis": 400_000},
	})

	// Valuation covers all asset classes + debts.
	val := ComputeUnifiedEstateValuationUSD(ws, comps, owner.ID)
	if val.CashUSD != 100_000 || val.EquitiesUSD != 500_000 || val.BondsAndCDsUSD <= 0 ||
		val.CollectiblesUSD != 400_000 || val.PropertiesUSD <= 0 || val.PrivateBizUSD <= 0 ||
		val.FamilyOfficeGPUSD <= 0 || val.OffshoreUSD != 600_000 || val.ClawbackTrustsUSD != 500_000 ||
		val.TotalDebtsUSD != 250_000 || val.GrossEstateUSD <= 0 {
		t.Fatalf("unexpected estate valuation summary: %+v", val)
	}

	// Nil / zero guards for ComputeUnifiedEstateValuationUSD & RaiseEstateLiquidityUSD.
	if emptyVal := ComputeUnifiedEstateValuationUSD(nil, comps, 0); emptyVal.GrossEstateUSD != 0 {
		t.Fatal("nil valuation should be zero")
	}
	if r, c, _, _ := RaiseEstateLiquidityUSD(ws, comps, owner.ID, capPool.ID, hhPool.ID, 50_000, "usd"); r != 0 || c != 0 {
		t.Fatalf("sufficient cash should trigger 0 liquidations, got r=%d c=%d", r, c)
	}

	// Request huge needUSD so ALL 9 tiers execute, verifying heir-protected business stays owned!
	raised, count, propsSold, bizSold := RaiseEstateLiquidityUSD(ws, comps, owner.ID, capPool.ID, hhPool.ID, 50_000_000, "usd")
	if raised <= 0 || count < 9 || propsSold != 2 || bizSold != 1 {
		t.Fatalf("expected all 9 tiers to liquidate (heir firm spared): raised=%d count=%d props=%d biz=%d", raised, count, propsSold, bizSold)
	}
	if ws.Ledger.Balance(coOwner.ID, "usd") <= 0 || ws.Ledger.Balance(lender.ID, "usd") != 200_000 {
		t.Fatalf("co-owner/lender proceeds missing: coOwner=%d lender=%d", ws.Ledger.Balance(coOwner.ID, "usd"), ws.Ledger.Balance(lender.ID, "usd"))
	}
	// Verify partial equity liquidation branch explicitly on a fresh equity holding.
	ws.Graph.Add(kernel.Relation{
		From: owner.ID, To: mktEnt.ID, Kind: kernel.RelOwns,
		Meta: map[string]float64{"qty_millis": 100_000, "cost_basis": 800_000},
	})
	curCash := ws.Ledger.Balance(owner.ID, "usd")
	pRaised, pCnt, _, _ := RaiseEstateLiquidityUSD(ws, comps, owner.ID, capPool.ID, hhPool.ID, curCash+150_000, "usd")
	if pRaised < 150_000 || pCnt != 1 {
		t.Fatalf("partial equity liquidation failed: raised=%d cnt=%d", pRaised, pCnt)
	}
}
