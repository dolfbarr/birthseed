package modern_test

import (
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func setupPensionDomainWorld(t *testing.T) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	t.Helper()
	ws := kernel.NewWorldState(16201, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.92},
		{ID: "sgd", Symbol: "S$", BaseFX: 1.35},
		{ID: "try", Symbol: "₺", BaseFX: 35.0},
		{ID: "rub", Symbol: "₽", BaseFX: 90.0},
	}, 1, 2, 3)
	ws.RedenomFactor = map[kernel.ResourceID]float64{"usd": 1, "eur": 1, "sgd": 1, "try": 1, "rub": 1}

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true, DefID: "modern:pool:capital_markets"})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true, DefID: "modern:pool:household"})
	usaTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true, DefID: "core:treasury:usa"})
	deuTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true, DefID: "core:treasury:deu"})

	usa := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindCountry,
		Alive:     true,
		DefID:     "modern:country:usa",
		BaseStats: map[kernel.StatID]float64{"modern:stat:policy_rate": 0.045, "modern:stat:inflation": 0.025},
	})
	usaCC := modern.CountryComponent{
		ISO3:               "USA",
		Currency:           "usd",
		CPIIndex:           1.0,
		IncomeTaxRate:      0.26,
		CapGainsTaxRate:    0.20,
		InheritanceTaxRate: 0.35,
		TreasuryID:         usaTr.ID,
		HouseholdPoolID:    hhPool.ID,
		GDPPerCapitaUSD:    85000,
		WelfareTier:        modern.WelfareModerateOECD,
	}
	modern.HydrateCountryPension(&usaCC)
	_ = kernel.SetComponent(usa, reg, modern.CompCountry, usaCC)

	deu := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindCountry,
		Alive:     true,
		DefID:     "modern:country:deu",
		BaseStats: map[kernel.StatID]float64{"modern:stat:policy_rate": 0.030, "modern:stat:inflation": 0.020},
	})
	deuCC := modern.CountryComponent{
		ISO3:               "DEU",
		Currency:           "eur",
		CPIIndex:           1.0,
		IncomeTaxRate:      0.34,
		CapGainsTaxRate:    0.26,
		InheritanceTaxRate: 0.15,
		TreasuryID:         deuTr.ID,
		HouseholdPoolID:    hhPool.ID,
		GDPPerCapitaUSD:    55000,
		WelfareTier:        modern.WelfareStrongNordicEU,
	}
	modern.HydrateCountryPension(&deuCC)
	_ = kernel.SetComponent(deu, reg, modern.CompCountry, deuCC)

	nyc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true, DefID: "modern:city:nyc"})
	_ = kernel.SetComponent(nyc, reg, modern.CompCity, modern.CityComponent{
		CountryID:        usa.ID,
		MedianFormalWage: 600_000,
		CostOfLivingMult: 1.4,
	})
	berlin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true, DefID: "modern:city:berlin"})
	_ = kernel.SetComponent(berlin, reg, modern.CompCity, modern.CityComponent{
		CountryID:        deu.ID,
		MedianFormalWage: 400_000,
		CostOfLivingMult: 1.05,
	})

	_ = ws.Ledger.Mint(0, usaTr.ID, "usd", 1_000_000_000, "init")
	_ = ws.Ledger.Mint(0, deuTr.ID, "eur", 1_000_000_000, "init")
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 1_000_000_000, "init")
	_ = ws.Ledger.Mint(0, hhPool.ID, "usd", 1_000_000_000, "init")

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, DefID: "modern:person:player"})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:              67,
		CitizenshipCountryID:  usa.ID,
		ResidenceCountryID:    usa.ID,
		ResidenceCityID:       nyc.ID,
		TaxResidencyCountryID: usa.ID,
		CitizenshipISO3s:      []string{"USA"},
	})
	return ws, reg, actor.ID, usaTr.ID, hhPool.ID, capPool.ID
}

func TestV0162PensionPolicyLookupAndArchetypes(t *testing.T) {
	t.Parallel()

	curated := modern.AllCuratedPensionISOs()
	if len(curated) != 35 {
		t.Fatalf("expected 35 curated pension ISOs, got %d", len(curated))
	}
	for _, iso := range curated {
		pol := modern.PensionPolicyForISO(iso, 0)
		if pol.StatRetireAge < 55 || pol.StatRetireAge > 70 {
			t.Fatalf("%s invalid StatRetireAge %d", iso, pol.StatRetireAge)
		}
		if pol.WrapperKey == "" || pol.WrapperArch == "" {
			t.Fatalf("%s missing WrapperKey or WrapperArch", iso)
		}
	}

	usa := modern.PensionPolicyForISO("USA", 85000)
	if usa.StatRetireAge != 67 || usa.WrapperArch != modern.WrapperVoluntaryTaxDeferred || usa.TaxTreatment != modern.RetirementTaxEET || usa.WrapperAnnualCapUSD != 3_200_000 {
		t.Fatalf("unexpected USA policy: %+v", usa)
	}
	tur := modern.PensionPolicyForISO("TUR", 15000)
	if !tur.StateMatch || tur.WrapperMatchRate != 0.30 || tur.StatRetireAge != 62 {
		t.Fatalf("unexpected TUR policy: %+v", tur)
	}
	sgp := modern.PensionPolicyForISO("SGP", 88000)
	if sgp.WrapperArch != modern.WrapperMandatoryProvident || sgp.VestYears != 0 || sgp.EarlyPenaltyRate != 0.15 {
		t.Fatalf("unexpected SGP policy: %+v", sgp)
	}
	are := modern.PensionPolicyForISO("ARE", 50000)
	if are.WrapperArch != modern.WrapperPAYGStateOnly || are.WrapperAnnualCapUSD != 0 {
		t.Fatalf("unexpected ARE policy: %+v", are)
	}

	if p := modern.PensionPolicyForISO("PER", 8000); p.WrapperArch != modern.WrapperMandatoryProvident || p.WrapperKey != "modern.ret.arch_provident" {
		t.Fatalf("expected PER mandatory_provident archetype, got %+v", p)
	}
	if p := modern.PensionPolicyForISO("DNK", 68000); p.WrapperArch != modern.WrapperVoluntaryTaxDeferred || p.WrapperAnnualCapUSD != 1_700_000 {
		t.Fatalf("expected DNK voluntary_tax_deferred with $17k cap, got %+v", p)
	}
	if p := modern.PensionPolicyForISO("EGY", 3600); p.WrapperArch != modern.WrapperPAYGStateOnly {
		t.Fatalf("expected EGY payg_state_only, got %+v", p)
	}
	if p := modern.PensionPolicyForISO("ETH", 1200); p.WrapperArch != modern.WrapperInformalFamilySupport {
		t.Fatalf("expected ETH informal_family_support, got %+v", p)
	}
	if p := modern.PensionPolicyForISO("ZZZ", 200000); p.WrapperArch != modern.WrapperVoluntaryTaxDeferred || p.WrapperAnnualCapUSD != 3_500_000 {
		t.Fatalf("expected high-GDP fallback voluntary capped at $35k, got %+v", p)
	}
	if p := modern.PensionPolicyForISO("ZZZ", 1500); p.WrapperArch != modern.WrapperInformalFamilySupport {
		t.Fatalf("expected low-GDP fallback informal_family_support, got %+v", p)
	}
	for _, iso := range modern.AllMappedPensionISOs() {
		pol := modern.PensionPolicyForISO(iso, 15000)
		if pol.WrapperArch == "" || pol.WrapperKey == "" {
			t.Fatalf("mapped ISO %s missing WrapperArch/Key: %+v", iso, pol)
		}
	}
	lc := modern.SimLODCountry{ISO3: "AUS", GDPPerCapitaUSD: 65000}
	modern.HydrateSimLODPension(&lc)
	if lc.StatRetireAge != 67 || lc.WrapperArch != modern.WrapperMandatoryProvident {
		t.Fatalf("HydrateSimLODPension failed for AUS: %+v", lc)
	}
	eff := modern.EffectiveCountryPensionPolicy(modern.CountryComponent{
		ISO3: "USA", Currency: "usd", StatRetireAge: 68, WrapperArch: modern.WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.usa_401k_ira", WrapperAnnualCapUSD: 4_000_000, WrapperMatchRate: 0.06,
	})
	if eff.StatRetireAge != 68 || eff.WrapperAnnualCapUSD != 4_000_000 || eff.WrapperMatchRate != 0.06 {
		t.Fatalf("EffectiveCountryPensionPolicy override mismatch: %+v", eff)
	}
}

func TestV0162ActuarialAndAnnualCapAndNetWorthExcludesLiquid(t *testing.T) {
	t.Parallel()

	if m := modern.PensionActuarialMultiplier(67, 67); m != 1.0 {
		t.Fatalf("FRA multiplier = %v, want 1.0", m)
	}
	if m := modern.PensionActuarialMultiplier(62, 67); m != 0.70 {
		t.Fatalf("age 62 / 67 multiplier = %v, want 0.70 (-30%%)", m)
	}
	if m := modern.PensionActuarialMultiplier(55, 67); m != 0.70 {
		t.Fatalf("early floor multiplier = %v, want 0.70", m)
	}
	if m := modern.PensionActuarialMultiplier(70, 67); m < 1.215 || m > 1.217 {
		t.Fatalf("delayed 70 / 67 multiplier = %v, want ~1.216 (+21.6%%)", m)
	}
	if m := modern.PensionActuarialMultiplier(75, 65); m != 1.24 {
		t.Fatalf("delayed cap multiplier = %v, want 1.24 (+24%%)", m)
	}

	ws, reg, actorID, _, _, _ := setupPensionDomainWorld(t)
	if got := modern.FindCapitalMarketsPoolID(ws); got == 0 {
		t.Fatalf("FindCapitalMarketsPoolID returned 0")
	}

	cc := modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.50}
	pol := modern.PensionPolicyForISO("USA", 85000)
	if capAmt := modern.AnnualWrapperCapLocal(ws, cc, pol); capAmt != 4_800_000 {
		t.Fatalf("CPI 1.5x AnnualWrapperCapLocal = %d, want 4800000", capAmt)
	}
	ws.RedenomFactor["usd"] = 10.0
	if capAmt := modern.AnnualWrapperCapLocal(ws, cc, pol); capAmt != 480_000 {
		t.Fatalf("redenom 10x AnnualWrapperCapLocal = %d, want 480000", capAmt)
	}
	ws.RedenomFactor["usd"] = 1.0

	actor := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.RetirementAccounts = []modern.RetirementAccount{
		{CountryISO3: "USA", WrapperKey: "modern.ret.usa_401k_ira", Currency: "usd", TaxTreatment: modern.RetirementTaxEET, Balance: 5_000_000, CostBasis: 4_000_000, UnlockAge: 60, EarlyPenaltyRate: 0.10},
		{CountryISO3: "DEU", WrapperKey: "modern.ret.deu_riester", Currency: "eur", TaxTreatment: modern.RetirementTaxEET, Balance: 920_000, CostBasis: 800_000, UnlockAge: 62, EarlyPenaltyRate: 0.10},
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)

	if liq := modern.ComputeLiquidUSD(ws, actorID); liq != 0 {
		t.Fatalf("expected ComputeLiquidUSD = 0 when wealth is solely in retirement wrappers, got %d", liq)
	}
	if nw := modern.EstimateNetWorthUSD(ws, reg, actorID); nw != 6_000_000 {
		t.Fatalf("expected EstimateNetWorthUSD = 6000000 ($50k USD + €9.2k/0.92=$10k), got %d", nw)
	}

	rateEET := modern.ComputeRetirementMonthlyReturnRate(ws, reg, pc.RetirementAccounts[0])
	if rateEET < 0.0020 || rateEET > 0.0075 {
		t.Fatalf("monthly return rate %v outside [0.0020, 0.0075]", rateEET)
	}
	rateProv := modern.ComputeRetirementMonthlyReturnRate(ws, reg, modern.RetirementAccount{
		CountryISO3: "SGP", WrapperKey: "modern.ret.sgp_cpf", Currency: "sgd", TaxTreatment: modern.RetirementTaxTEE, EarlyPenaltyRate: 0.15,
	})
	if rateProv < 0.0025 {
		t.Fatalf("mandatory_provident return rate %v below 0.0025 floor", rateProv)
	}
	if m := modern.PensionActuarialMultiplier(65, 65); m != 1.0 {
		t.Fatalf("expected 1.0 at exact FRA, got %v", m)
	}
	if m := modern.PensionActuarialMultiplier(0, 67); m != 1.0 {
		t.Fatalf("expected 1.0 for zero claimAge fallback, got %v", m)
	}
}

func TestV0162TotalizationBreakdownAndBankruptcyExemption(t *testing.T) {
	t.Parallel()

	ws, reg, actorID, usaTr, _, capPool := setupPensionDomainWorld(t)
	actor := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.PensionContribMonthsByISO = map[string]int{
		"DEU": 36,
		"USA": 96,
	}
	pc.PensionAvgRealWageByISO = map[string]kernel.Amount{
		"DEU": 400_000,
		"USA": 600_000,
	}
	pc.Retired = true
	pc.RetiredAtAge = 67
	pc.PensionClaimAge = 67
	pc.RetirementAccounts = []modern.RetirementAccount{
		{CountryISO3: "USA", WrapperKey: "modern.ret.usa_401k_ira", Currency: "usd", TaxTreatment: modern.RetirementTaxEET, Balance: 8_500_000, CostBasis: 7_000_000, UnlockAge: 60, EarlyPenaltyRate: 0.10},
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)

	entries, floor, _, total := modern.EstimateMonthlyStatePensionBreakdown(ws, reg, actorID, pc, 67)
	if len(entries) != 2 {
		t.Fatalf("expected 2 sorted country entries, got %d", len(entries))
	}
	if entries[0].CountryISO3 != "DEU" || entries[1].CountryISO3 != "USA" {
		t.Fatalf("expected sorted [DEU USA], got %+v", entries)
	}
	if !entries[0].Vested || !entries[1].Vested {
		t.Fatalf("expected both DEU and USA vested via totalization (132m total): %+v", entries)
	}
	if floor != 0 {
		t.Fatalf("expected 0 social old-age floor when vested PAYG payout in USA exists, got %d", floor)
	}
	if total <= 0 {
		t.Fatalf("expected positive total monthly state pension, got %d", total)
	}

	metrics := modern.ComputeInsolvencyMetrics(ws, reg, actorID, 600_000, "usd")
	if metrics.MonthlyIncomeLocal != total {
		t.Fatalf("expected InsolvencyMetrics.MonthlyIncomeLocal (%d) to include state pension (%d)", metrics.MonthlyIncomeLocal, total)
	}

	_ = ws.Ledger.Mint(0, actorID, "usd", 1_000_000, "test_seed")
	bus := kernel.NewEventBus()
	if _, bErr := modern.ExecuteDeepBankruptcy(ws, reg, nil, bus, actorID, capPool, true); bErr != nil {
		t.Fatalf("ExecuteDeepBankruptcy: %v", bErr)
	}
	afterPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if len(afterPC.RetirementAccounts) != 1 || afterPC.RetirementAccounts[0].Balance != 8_500_000 {
		t.Fatalf("expected bankruptcy-exempt RetirementAccount untouched ($85k), got %+v", afterPC.RetirementAccounts)
	}
	if !slices.Equal([]int{afterPC.PensionContribMonthsByISO["DEU"], afterPC.PensionContribMonthsByISO["USA"]}, []int{36, 96}) {
		t.Fatalf("expected PensionContribMonthsByISO preserved across bankruptcy, got %+v", afterPC.PensionContribMonthsByISO)
	}

	pcPoor := afterPC
	pcPoor.PensionContribMonthsByISO = nil
	pcPoor.RetirementAccounts = []modern.RetirementAccount{
		{CountryISO3: "SGP", WrapperKey: "modern.ret.sgp_cpf", Currency: "sgd", TaxTreatment: modern.RetirementTaxTEE, Balance: 500_000, UnlockAge: 55, EarlyPenaltyRate: 0.15},
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcPoor)
	_ = ws.Ledger.Transfer(ws.Clock.Tick, actorID, usaTr, "usd", ws.Ledger.Balance(actorID, "usd"), "test:drain", false)
	_, poorFloor, provAnn, poorTotal := modern.EstimateMonthlyStatePensionBreakdown(ws, reg, actorID, pcPoor, 67)
	if poorFloor <= 0 || provAnn <= 0 || poorTotal != poorFloor+provAnn {
		t.Fatalf("expected positive floor + provident annuity, got floor=%d prov=%d total=%d", poorFloor, provAnn, poorTotal)
	}
}
