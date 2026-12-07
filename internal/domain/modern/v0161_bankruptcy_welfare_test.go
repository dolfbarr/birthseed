package modern_test

import (
	"math"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestV0161WelfareTiersPoliciesAndBenefits(t *testing.T) {
	t.Parallel()

	cases := []struct {
		iso  string
		gdp  float64
		want string
	}{
		{"DEU", 55_000, modern.WelfareStrongNordicEU},
		{"SWE", 58_000, modern.WelfareStrongNordicEU},
		{"USA", 82_000, modern.WelfareModerateOECD},
		{"SGP", 88_000, modern.WelfareProvidentCityState},
		{"TUR", 14_000, modern.WelfareEmergingContributory},
		{"NGA", 2_200, modern.WelfareMinimalInformal},
		{"XXX", 1_500, modern.WelfareMinimalInformal},
		{"YYY", 10_000, modern.WelfareEmergingContributory},
		{"ZZZ", 35_000, modern.WelfareModerateOECD},
	}
	for _, tc := range cases {
		if got := modern.WelfareTierForISO(tc.iso, tc.gdp); got != tc.want {
			t.Fatalf("WelfareTierForISO(%s, %.0f) = %q, want %q", tc.iso, tc.gdp, got, tc.want)
		}
	}

	sgpPol := modern.WelfarePolicyFor(modern.WelfareProvidentCityState)
	if !sgpPol.RequiresCitizenOrPR || sgpPol.UIMaxMonths != 3 {
		t.Fatalf("unexpected SGP provident policy: %+v", sgpPol)
	}
	if amt, mo := modern.ComputeUIBenefitMonthly(sgpPol, 500_000, 400_000, false); amt != 0 || mo != 0 {
		t.Fatalf("expected non-citizen expat in SGP excluded from UI, got amt=%d mo=%d", amt, mo)
	}
	if amt := modern.ComputeSocialAssistMonthly(sgpPol, 400_000, false); amt != 0 {
		t.Fatalf("expected non-citizen expat in SGP 0 social assist, got %d", amt)
	}
	if amt, mo := modern.ComputeUIBenefitMonthly(sgpPol, 500_000, 400_000, true); amt != 100_000 || mo != 3 {
		t.Fatalf("expected citizen UI in SGP 100000 for 3m, got amt=%d mo=%d", amt, mo)
	}

	euPol := modern.WelfarePolicyFor(modern.WelfareStrongNordicEU)
	if amt, mo := modern.ComputeUIBenefitMonthly(euPol, 1_000_000, 400_000, true); mo != 18 || amt != 540_000 {
		t.Fatalf("expected DEU capped UI 540000 (1.35x 400k) for 18m, got amt=%d mo=%d", amt, mo)
	}
	if assist := modern.ComputeSocialAssistMonthly(euPol, 400_000, false); assist != 96_000 {
		t.Fatalf("expected DEU expat social assist 96000, got %d", assist)
	}

	expat := modern.PersonComponent{
		CitizenshipISO3s: []string{"USA"},
		ActiveVisas:      []modern.VisaRecord{{CountryISO3: "SGP", Kind: modern.VisaSkilledWork}},
	}
	if modern.IsCitizenOrPermanentResident(expat, "SGP", 10) {
		t.Fatal("expected skilled_work expat in SGP not treated as citizen/PR")
	}
	expat.ActiveVisas = append(expat.ActiveVisas, modern.VisaRecord{CountryISO3: "SGP", Kind: modern.VisaPermanentRes})
	if !modern.IsCitizenOrPermanentResident(expat, "SGP", 10) {
		t.Fatal("expected PR visa holder in SGP treated as citizen/PR")
	}
}

func TestV0161CrisisAdaptationEmergencyStressAndAutopilotExpiry(t *testing.T) {
	t.Parallel()

	ca := modern.BumpCrisisAdaptation(0.50, 0.60)
	if ca != 1.0 {
		t.Fatalf("expected CrisisAdaptation clamped at 1.0, got %.2f", ca)
	}
	if math.Abs(modern.CrisisHazardMultiplier(1.0)-0.35) > 1e-6 {
		t.Fatalf("expected hazard mult floor 0.35 at ca=1.0, got %.3f", modern.CrisisHazardMultiplier(1.0))
	}
	if math.Abs(modern.CrisisRecoveryMultiplier(1.0)-2.20) > 1e-6 {
		t.Fatalf("expected recovery mult 2.20 at ca=1.0, got %.3f", modern.CrisisRecoveryMultiplier(1.0))
	}

	inn := modern.DefaultInnateAttributes()
	baseShock := modern.StressEventShock(20.0, inn, nil, 0)
	survShock := modern.StressEventShockWithEarned(20.0, inn, nil, []string{modern.EarnedResilientSurvivor}, 0)
	if math.Abs(survShock-baseShock*0.90) > 1e-6 {
		t.Fatalf("expected resilient_survivor -10%% shock: base=%.3f surv=%.3f", baseShock, survShock)
	}
	ov := modern.BandwidthOverloadStress(150, 100, inn, nil, 1.0)
	ov0 := modern.BandwidthOverloadStress(150, 100, inn, nil, 0.0)
	if math.Abs(ov-ov0*0.50) > 1e-6 {
		t.Fatalf("expected 50%% overload damp at ca=1.0: ca1=%.3f ca0=%.3f", ov, ov0)
	}

	emStress := modern.OngoingStressLoad(modern.OngoingStressInput{
		AgeYears: 28, HousingMode: modern.HousingEmergency, EmergencyHousing: true, LifestyleTier: modern.LifestyleFrugal,
	})
	if emStress.NonSuppressibleFloor < 9.0 {
		t.Fatalf("expected >= 9.0 non-suppressible floor in emergency housing, got %.2f", emStress.NonSuppressibleFloor)
	}

	// Verify BuildCharacterProfile checks CurrentTick < BankruptUntilTick instead of > 0.
	profActive := modern.BuildCharacterProfile(modern.CharacterProfileInput{
		CurrentTick: 10, Person: modern.PersonComponent{AgeYears: 28, BankruptUntilTick: 20},
	})
	profExpired := modern.BuildCharacterProfile(modern.CharacterProfileInput{
		CurrentTick: 20, Person: modern.PersonComponent{AgeYears: 28, BankruptUntilTick: 20},
	})
	if !profActive.Bankrupt || profExpired.Bankrupt {
		t.Fatalf("expected Bankrupt true at tick 10 and false at tick 20, got %v / %v", profActive.Bankrupt, profExpired.Bankrupt)
	}
}

func TestV0161DeepBankruptcyLiquidationHomesteadExemptionsAndSFC(t *testing.T) {
	t.Parallel()

	ws := kernel.NewWorldState(16101, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	ws.Clock.Tick = 12

	comps := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(comps); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	bus := kernel.NewEventBus()

	treasury := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true, DefID: "treasury"})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true, DefID: "hh_pool"})
	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true, DefID: "modern:pool:capital_markets"})
	lender := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true, DefID: "lender"})
	_ = ws.Ledger.Mint(0, treasury.ID, "usd", 1_000_000_000, "init")
	_ = ws.Ledger.Mint(0, hhPool.ID, "usd", 1_000_000_000, "init")
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 1_000_000_000, "init")
	_ = ws.Ledger.Mint(0, lender.ID, "usd", 1_000_000_000, "init")

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, DefID: "us"})
	_ = kernel.SetComponent(cty, comps, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, TreasuryID: treasury.ID, HouseholdPoolID: hhPool.ID,
		WelfareTier: modern.WelfareModerateOECD,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true, DefID: "nyc"})
	_ = kernel.SetComponent(city, comps, modern.CompCity, modern.CityComponent{
		CountryID: cty.ID, MedianFormalWage: 400_000, CostOfLivingMult: 1.4, PropertyIndex: 1.0, RentIndex: 1.0,
	})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, DefID: "hero"})
	actor.BaseStats = map[kernel.StatID]float64{"core:stat:credit_score": 620}
	_ = kernel.SetComponent(actor, comps, modern.CompPerson, modern.PersonComponent{
		AgeYears: 34, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID,
		HousingMode: modern.HousingOwnedPrimary, HousingTier: modern.TierFamily,
		CitizenshipISO3s: []string{"USA"},
	})

	// Equity holding ($100 * 10 shares = $1,000), bond ($2,000), luxury watch (liquidated), laptop (exempt).
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true, DefID: "us_tech"})
	_ = kernel.SetComponent(mkt, comps, modern.CompMarket, modern.MarketComponent{CountryID: cty.ID, SectorID: "tech", Currency: "usd", Price: 10_000})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mkt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 10_000}})

	bond := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true, DefID: "us_bond"})
	_ = kernel.SetComponent(bond, comps, modern.CompBond, modern.BondHoldingComponent{
		CountryID: cty.ID, Currency: "usd", Principal: 200_000, TenorMonths: 60, CouponRate: 0.04, YieldRate: 0.04,
		IssuedTick: 1, MaturityTick: 61, PurchaseCost: 200_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bond.ID, Kind: kernel.RelOwns})

	lux := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true, DefID: "luxury_watch"})
	_ = kernel.SetComponent(lux, comps, modern.CompItem, modern.ItemComponent{
		DefID: "luxury_watch", Surface: string(kernel.SurfaceStore), Slot: "personal_luxury",
		Currency: "usd", PurchasePrice: 800_000, Liquidity: 0.85,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: lux.ID, Kind: kernel.RelOwns})

	laptop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true, DefID: "work_laptop"})
	_ = kernel.SetComponent(laptop, comps, modern.CompItem, modern.ItemComponent{
		DefID: "work_laptop", Surface: string(kernel.SurfaceStore), Slot: "computer",
		Currency: "usd", PurchasePrice: 120_000, Liquidity: 0.70,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: laptop.ID, Kind: kernel.RelOwns})

	// Underwater primary home ($30k value vs $50k mortgage -> cleanly surrendered without deficiency trap).
	home := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true, DefID: "home"})
	mortLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true, DefID: "mort_loan"})
	mortContract := ws.Contracts.Add(kernel.Contract{
		Kind: "mortgage", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt,
		Payer: actor.ID, Payee: lender.ID, Resource: "usd", Amount: 25_000, ArrearsAmount: 50_000,
		CollateralEntityID: home.ID, Active: true,
	})
	_ = kernel.SetComponent(mortLoan, comps, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindMortgage, CountryID: cty.ID, Currency: "usd", LenderID: lender.ID,
		CollateralEntityID: home.ID, ContractID: mortContract.ID, OriginalPrincipal: 5_000_000, RemainingPrincipal: 5_000_000,
	})
	_ = kernel.SetComponent(home, comps, modern.CompProperty, modern.PropertyComponent{
		CityID: city.ID, Currency: "usd", CurrentValue: 3_000_000, IsPrimary: true, LoanEntityID: mortLoan.ID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: home.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mortLoan.ID, Kind: kernel.RelOwes})

	// Dischargeable credit line + recourse deficiency + non-dischargeable student loan.
	clLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true, DefID: "cl_loan"})
	clContract := ws.Contracts.Add(kernel.Contract{
		Kind: "credit_line", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt,
		Payer: actor.ID, Payee: lender.ID, Resource: "usd", Amount: 100_000, ArrearsAmount: 1_500_000, Active: true,
	})
	_ = kernel.SetComponent(clLoan, comps, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindCreditLine, CountryID: cty.ID, Currency: "usd", LenderID: lender.ID,
		ContractID: clContract.ID, RemainingPrincipal: 2_000_000, CreditLimit: 3_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: clLoan.ID, Kind: kernel.RelOwes})

	stuContract := ws.Contracts.Add(kernel.Contract{
		Kind: "student_loan:bachelors", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt,
		Payer: actor.ID, Payee: treasury.ID, Resource: "usd", Amount: 40_000, ArrearsAmount: 80_000, Active: true,
	})
	ws.Contracts.RebuildIndexes()

	cat := mockModernCatalog{
		items: map[string]kernel.ItemDef{
			"luxury_watch": {ID: "luxury_watch", Surface: kernel.SurfaceStore, Slot: "personal_luxury", PricingModel: kernel.PricingAssetTier},
			"work_laptop":  {ID: "work_laptop", Surface: kernel.SurfaceStore, Slot: "computer"},
		},
	}

	metrics := modern.ComputeInsolvencyMetrics(ws, comps, actor.ID, 400_000, "usd")
	if !metrics.CanFileVoluntary || !metrics.MeetsInvoluntary {
		t.Fatalf("expected voluntary and involuntary triggers true, got %+v", metrics)
	}

	res, err := modern.ExecuteDeepBankruptcy(ws, comps, cat, bus, actor.ID, capPool.ID, true)
	if err != nil {
		t.Fatalf("ExecuteDeepBankruptcy: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
	if res.EquitiesLiquidated != 1 || res.BondsLiquidated != 1 || res.PropertiesLiquidated != 1 || res.ItemsLiquidated != 1 {
		t.Fatalf("unexpected liquidation counts: %+v", res)
	}
	if !res.MovedToEmergency || !laptop.Alive || lux.Alive || clLoan.Alive || home.Alive {
		t.Fatalf("expected emergency housing fallback, laptop kept, lux/credit_line/underwater home cleared: res=%+v laptop=%v lux=%v cl=%v home=%v",
			res, laptop.Alive, lux.Alive, clLoan.Alive, home.Alive)
	}
	if stu := ws.Contracts.Get(stuContract.ID); stu == nil || !stu.Active {
		t.Fatalf("expected non-dischargeable student_loan preserved, got %+v", stu)
	}
	if cash := ws.Ledger.Balance(actor.ID, "usd"); cash < 200_000 {
		t.Fatalf("expected 0.50x median survival cash preserved (200k), got %d", cash)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, comps, modern.CompPerson)
	if pcAfter.BankruptUntilTick != 48 || pcAfter.BankruptcyCount != 1 || pcAfter.HousingMode != modern.HousingEmergency || pcAfter.CrisisAdaptation < 0.99 {
		t.Fatalf("unexpected post-bankruptcy person state: %+v", pcAfter)
	}
	if g := modern.ComputeGarnishedBankruptcyAmount(250_000, 400_000); g != 6_000 {
		t.Fatalf("expected 20%% garnishment above 220k floor = 6000, got %d", g)
	}
	if g0 := modern.ComputeGarnishedBankruptcyAmount(200_000, 400_000); g0 != 0 {
		t.Fatalf("expected 0 garnishment below floor, got %d", g0)
	}
}

func TestV0161BankruptcyHomesteadRentParentsAndHelpers(t *testing.T) {
	t.Parallel()

	// Exercise StressGainMultWithEarned, GrantEarnedTrait, HousingEmergency helpers, EffectiveWelfareTier, and nil/zero guards.
	var p modern.PersonComponent
	if !modern.GrantEarnedTrait(&p, modern.EarnedResilientSurvivor) || modern.GrantEarnedTrait(&p, modern.EarnedResilientSurvivor) {
		t.Fatal("expected idempotent GrantEarnedTrait")
	}
	if mult := modern.StressGainMultWithEarned(modern.DefaultInnateAttributes(), nil, p.EarnedTraits); math.Abs(mult-0.90) > 1e-6 {
		t.Fatalf("expected 0.90 StressGainMultWithEarned, got %.3f", mult)
	}
	if mode := modern.NormalizeHousingMode("invalid"); mode != modern.HousingRent {
		t.Fatalf("expected fallback HousingRent, got %q", mode)
	}
	if mode := modern.NormalizeHousingMode(modern.HousingEmergency); mode != modern.HousingEmergency {
		t.Fatalf("expected HousingEmergency preserved, got %q", mode)
	}
	if r := modern.ComputeHousingMonthlyRent(400_000, 1.0, modern.HousingEmergency, "", false, false); r != 0 {
		t.Fatalf("expected 0 rent in emergency housing, got %d", r)
	}
	if oc := modern.ComputeOvercrowdedSlots(modern.HousingEmergency, "", 2); oc != 2 {
		t.Fatalf("expected 2 overcrowded slots in emergency housing, got %d", oc)
	}
	if tier := modern.EffectiveWelfareTier(modern.CountryComponent{ISO3: "DEU"}); tier != modern.WelfareStrongNordicEU {
		t.Fatalf("expected DEU strong_nordic_eu, got %q", tier)
	}
	if amt := modern.ComputeSocialAssistMonthly(modern.WelfarePolicyFor(modern.WelfareMinimalInformal), 1_000, true); amt != 100 {
		t.Fatalf("expected min floor 100 social assist, got %d", amt)
	}
	if modern.HasLivingLocalParent(nil, nil, 0, 0, 45) {
		t.Fatal("expected false for nil HasLivingLocalParent")
	}
	if modern.ComputeGarnishedBankruptcyAmount(-10, 400_000) != 0 {
		t.Fatal("expected 0 garnishment on non-positive salary")
	}
	if _, err := modern.ExecuteDeepBankruptcy(nil, nil, mockModernCatalog{}, nil, 0, 0, true); err == nil {
		t.Fatal("expected error for nil ExecuteDeepBankruptcy")
	}

	// Build second scenario: current primary homestead (KEPT), rental CRE w/ business premises (LIQUIDATED),
	// 2 vehicles (modest exempt + luxury/extra liquidated), overdue rent contract, and living local parent.
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(16102, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	ws.Clock.Tick = 10
	treas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	capP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true, DefID: "modern:pool:capital_markets"})
	_ = ws.Ledger.Mint(0, treas.ID, "usd", 500_000_000, "init")
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
	_ = ws.Ledger.Mint(0, capP.ID, "usd", 500_000_000, "init")

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, TreasuryID: treas.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: cty.ID, MedianFormalWage: 400_000})

	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parent, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 62, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID,
		HousingMode: modern.HousingOwnedPrimary, CitizenshipISO3s: []string{"USA"},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 60})
	if !modern.HasLivingLocalParent(ws, reg, actor.ID, city.ID, 45) {
		t.Fatal("expected living local parent detected")
	}

	// Retained homestead ($4M value vs $3M current mortgage -> equity $1M <= 24 * $4k = $96k? Keep equity <= 9_600_000!).
	home := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	hLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	hc := ws.Contracts.Add(kernel.Contract{Kind: "mortgage", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt, Payer: actor.ID, Payee: capP.ID, Resource: "usd", Amount: 120_000, Active: true})
	_ = kernel.SetComponent(hLoan, reg, modern.CompLoan, modern.LoanComponent{LoanKind: modern.LoanKindMortgage, Currency: "usd", CollateralEntityID: home.ID, ContractID: hc.ID, RemainingPrincipal: 3_000_000})
	_ = kernel.SetComponent(home, reg, modern.CompProperty, modern.PropertyComponent{CityID: city.ID, Currency: "usd", CurrentValue: 5_000_000, IsPrimary: true, LoanEntityID: hLoan.ID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: home.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: hLoan.ID, Kind: kernel.RelOwes})

	// Secondary CRE linked to player firm (liquidated cleanly and firm PremisesPropertyID cleared).
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	cre := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{CityID: city.ID, PremisesPropertyID: cre.ID, Currency: "usd"})
	_ = kernel.SetComponent(cre, reg, modern.CompProperty, modern.PropertyComponent{CityID: city.ID, Currency: "usd", CurrentValue: 2_000_000, OccupiedByBusinessID: biz.ID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: cre.ID, Kind: kernel.RelOwns})

	// 2 modest cars: first kept via exemption, second liquidated! Plus overdue rent arrears & auto loan on car 2.
	car1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(car1, reg, modern.CompItem, modern.ItemComponent{DefID: "sedan", Surface: string(kernel.SurfaceStore), Slot: "vehicle", Currency: "usd", PurchasePrice: 400_000, Liquidity: 0.7})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: car1.ID, Kind: kernel.RelOwns})
	car2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(car2, reg, modern.CompItem, modern.ItemComponent{DefID: "sedan", Surface: string(kernel.SurfaceStore), Slot: "vehicle", Currency: "usd", PurchasePrice: 500_000, Liquidity: 0.8})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: car2.ID, Kind: kernel.RelOwns})
	aLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	ac := ws.Contracts.Add(kernel.Contract{Kind: "auto_loan", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt, Payer: actor.ID, Payee: capP.ID, Resource: "usd", Amount: 20_000, Active: true})
	_ = kernel.SetComponent(aLoan, reg, modern.CompLoan, modern.LoanComponent{LoanKind: modern.LoanKindAuto, Currency: "usd", CollateralEntityID: car2.ID, ContractID: ac.ID, RemainingPrincipal: 100_000})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: aLoan.ID, Kind: kernel.RelOwes})

	rentC := ws.Contracts.Add(kernel.Contract{Kind: "rent", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential, Payer: actor.ID, Payee: hh.ID, Resource: "usd", Amount: 100_000, ArrearsAmount: 200_000, MissedStreak: 2, Active: true})
	ws.Contracts.RebuildIndexes()

	cat := mockModernCatalog{items: map[string]kernel.ItemDef{"sedan": {ID: "sedan", Surface: kernel.SurfaceStore, Slot: "vehicle"}}}
	res, err := modern.ExecuteDeepBankruptcy(ws, reg, cat, nil, actor.ID, capP.ID, false)
	if err != nil {
		t.Fatalf("ExecuteDeepBankruptcy: %v", err)
	}
	if !res.KeptPrimaryHome || res.PropertiesLiquidated != 1 || res.ItemsLiquidated != 1 || !car1.Alive || car2.Alive || rentC.Active {
		t.Fatalf("unexpected homestead/CRE/car2/rent bankruptcy outcomes: res=%+v car1=%v car2=%v rentActive=%v", res, car1.Alive, car2.Alive, rentC.Active)
	}
	if bizFC, _, _ := kernel.GetComponent[modern.FirmComponent](biz, reg, modern.CompFirm); bizFC.PremisesPropertyID != 0 {
		t.Fatalf("expected PremisesPropertyID cleared on firm, got %d", bizFC.PremisesPropertyID)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestV0161BankruptcyForeignSweepRedenomAndTinyArrears(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	cal := kernel.CalendarDef{StartYear: 2026, TicksPerYear: 12}
	ws := kernel.NewWorldState(1613, cal, []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "E", BaseFX: 0.90},
	}, 1, 2, 3)
	ws.RedenomFactor["usd"] = 10

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	capP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true, DefID: "modern:pool:capital_markets"})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 50_000_000, "init")
	_ = ws.Ledger.Mint(0, hh.ID, "eur", 50_000_000, "init")
	_ = ws.Ledger.Mint(0, capP.ID, "usd", 50_000_000, "init")

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	// MedianFormalWage 500_000 / RedenomFactor 10 = 50_000 scaled nominal wage.
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: cty.ID, MedianFormalWage: 500_000})

	// 1. Two tiny bills ($10 each on $5k city median wage -> scaled wage 50_000) must NOT trigger involuntary bankruptcy.
	small := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(small, reg, modern.CompPerson, modern.PersonComponent{ResidenceCountryID: cty.ID, ResidenceCityID: city.ID})
	ws.Contracts.Add(kernel.Contract{Kind: "credit_line", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt, Payer: small.ID, Payee: hh.ID, Resource: "usd", Amount: 500, ArrearsAmount: 1_000, Active: true})
	ws.Contracts.Add(kernel.Contract{Kind: "rent", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential, Payer: small.ID, Payee: hh.ID, Resource: "usd", Amount: 500, ArrearsAmount: 1_000, Active: true})
	ws.Contracts.RebuildIndexes()
	mSmall := modern.ComputeInsolvencyMetrics(ws, reg, small.ID, 50_000, "usd")
	if mSmall.MeetsInvoluntary {
		t.Fatalf("tiny 2-bill arrears must not trigger involuntary bankruptcy: %+v", mSmall)
	}

	// 2. RedenomFactor scaling + foreign-currency balance sweep after local cash floor exhausted.
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{ResidenceCountryID: cty.ID, ResidenceCityID: city.ID})
	// Exempt local cash floor = 0.50 * (500_000 / 10) = 25_000. Give 30_000 USD (5_000 swept) + 100_000 EUR (~111_111 USD swept).
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 30_000, "local")
	_ = ws.Ledger.Mint(0, actor.ID, "eur", 100_000, "fx")
	ws.Contracts.Add(kernel.Contract{
		Kind: "credit_line", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt,
		Payer: actor.ID, Payee: hh.ID, Resource: "usd", Amount: 5_000, ArrearsAmount: 200_000, Active: true,
	})
	ws.Contracts.RebuildIndexes()

	res, err := modern.ExecuteDeepBankruptcy(ws, reg, nil, nil, actor.ID, capP.ID, true)
	if err != nil {
		t.Fatalf("ExecuteDeepBankruptcy foreign sweep: %v", err)
	}
	if got := ws.Ledger.Balance(actor.ID, "usd"); got != 25_000 {
		t.Fatalf("expected redenominated 0.50x exempt local floor 25_000 usd, got %d", got)
	}
	if gotEUR := ws.Ledger.Balance(actor.ID, "eur"); gotEUR != 0 {
		t.Fatalf("expected foreign EUR swept toward 200_000 discharge, remaining=%d", gotEUR)
	}
	if res.SweptToCreditors <= 5_000 {
		t.Fatalf("expected SweptToCreditors > 5_000 with FX sweep, got %d", res.SweptToCreditors)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}
