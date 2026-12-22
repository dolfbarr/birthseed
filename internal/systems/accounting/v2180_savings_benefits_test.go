package accounting_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/accounting"
)

func TestV2180HYSATIPSNamedBenefitsAlaskaPFDAndMoneylender(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(2180, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	capP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true, DefID: "modern:pool:capital_markets"})
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 500_000_000, "init")
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "hh_init")
	_ = ws.Ledger.Mint(0, capP.ID, "usd", 100_000_000, "cap_init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:policy_rate": 0.05,
		"modern:stat:stability":   88.0,
		"modern:stat:inflation":   0.03,
		"modern:stat:gdp_growth":  0.025,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
		CPIIndex: 1.20, AccountOwnershipRate: 0.94, WelfareTier: modern.WelfareModerateOECD,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "world:city:usa_anchorage", Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, AdminRegion: "Alaska",
	})

	alice := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:stress":       20.0,
		"core:stat:credit_score": 680.0,
	}})
	ws.ActiveActorID = alice.ID
	_ = kernel.SetComponent(alice, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		CitizenshipCountryID: country.ID, BankingTier: modern.BankingTierFormalBank,
	})
	_ = kernel.SetComponent(alice, reg, modern.CompHealth, modern.HealthComponent{
		AcquiredMobilityImpaired: true,
	})
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(child, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 5})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: child.ID, Kind: kernel.RelChild})

	// 1. HYSA liquid savings account.
	savEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(savEnt, reg, modern.CompSavings, modern.SavingsAccountComponent{
		CountryID: country.ID, Currency: "usd", Balance: 10_000_000, AnnualRate: 0.042,
	})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: savEnt.ID, Kind: kernel.RelOwns})

	// 2. Inflation-linked TIPS bond issued at CPI=1.00, now CPI=1.20.
	tipsEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(tipsEnt, reg, modern.CompBond, modern.BondHoldingComponent{
		CountryID: country.ID, Currency: "usd", Principal: 1_000_000, OriginalPrincipal: 1_000_000,
		CouponRate: 0.015, TenorMonths: 60, MaturityTick: 60, IsInflationLinked: true, IndexBaseCPI: 1.00,
	})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: tipsEnt.ID, Kind: kernel.RelOwns})

	// 3. Informal moneylender loan -> elevates stress.
	mlLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(mlLoan, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindMoneylender, CountryID: country.ID, Currency: "usd",
		LenderID: hh.ID, RemainingPrincipal: 200_000, AnnualRate: 0.65,
	})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: mlLoan.ID, Kind: kernel.RelOwes})

	bus := kernel.NewEventBus()
	sys := accounting.New()
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Set tick to October (month 10 -> SubUnit == 10, Tick == 9 in 0-based default calendar).
	ws.Clock.Tick = 9
	if ws.Clock.SubUnit(ws.Clock.Tick) != 10 {
		for tk := kernel.Tick(1); tk <= 24; tk++ {
			if ws.Clock.SubUnit(tk) == 10 {
				ws.Clock.Tick = tk
				break
			}
		}
	}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick failed: %v", err)
	}

	// Verify HYSA accrued interest, TIPS indexed to 1.2M, Named Benefits + Alaska PFD paid, Moneylender stress added, and SFC conserved!
	savAfter, _, _ := kernel.GetComponent[modern.SavingsAccountComponent](savEnt, reg, modern.CompSavings)
	if savAfter.AccruedInterest <= 0 {
		t.Fatalf("expected HYSA accrued interest > 0, got %+v", savAfter)
	}
	tipsAfter, _, _ := kernel.GetComponent[modern.BondHoldingComponent](tipsEnt, reg, modern.CompBond)
	if tipsAfter.Principal != 1_200_000 {
		t.Fatalf("expected TIPS principal indexed to 1_200_000 at CPI 1.20, got %d", tipsAfter.Principal)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](alice, reg, modern.CompPerson)
	if pcAfter.ActiveChildBenefitKey == "" || pcAfter.ActiveDisabilityBenefitKey == "" || pcAfter.LastPFDPayoutYear == 0 {
		t.Fatalf("expected child benefit, disability benefit, and Alaska PFD settled: %+v", pcAfter)
	}
	if alice.BaseStats["core:stat:stress"] <= 20.0 {
		t.Fatalf("expected moneylender collector stress > 20, got %.2f", alice.BaseStats["core:stat:stress"])
	}
	if ws.Ledger.Balance(alice.ID, "usd") <= 0 {
		t.Fatalf("expected positive cash inflows from HYSA + TIPS + Benefits + Alaska PFD")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestV2180AccountingEdgeBranchesUnbankedHYSASovereignDivAndSimLODOffshore(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(2181, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	capP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true, DefID: "modern:pool:capital_markets"})
	slPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true, DefID: "modern:pool:simlod"})
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 500_000_000, "init")
	_ = ws.Ledger.Mint(0, capP.ID, "usd", 100_000_000, "cap")

	_ = kernel.SetComponent(slPool, reg, modern.CompSimLOD, modern.SimLODComponent{
		Countries: []modern.SimLODCountry{{ISO3: "CHE", PolicyRate: 0.0175}},
	})
	nor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:policy_rate": 0.045,
		"modern:stat:inflation":   0.02,
	}})
	_ = kernel.SetComponent(nor, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "NOR", Currency: "usd", TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
		CPIIndex: 1.0, AccountOwnershipRate: 0.99, WelfareTier: modern.WelfareStrongNordicEU,
	})
	oslo := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(oslo, reg, modern.CompCity, modern.CityComponent{CountryID: nor.ID, MedianFormalWage: 500_000})

	bob := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = bob.ID
	_ = kernel.SetComponent(bob, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 32, ResidenceCountryID: nor.ID, ResidenceCityID: oslo.ID,
		CitizenshipCountryID: nor.ID, BankingTier: modern.BankingTierUnbanked,
		OffshoreBalanceUSD: 80_000_000, OffshoreJurisdiction: "CHE",
	})
	// Unbanked owner HYSA must earn zero interest.
	savEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(savEnt, reg, modern.CompSavings, modern.SavingsAccountComponent{
		CountryID: nor.ID, Currency: "usd", Balance: 1_000_000, AnnualRate: 0.04,
	})
	ws.Graph.Add(kernel.Relation{From: bob.ID, To: savEnt.ID, Kind: kernel.RelOwns})

	sys := accounting.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	for tk := kernel.Tick(1); tk <= 24; tk++ {
		if ws.Clock.SubUnit(tk) == 10 {
			ws.Clock.Tick = tk
			break
		}
	}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick failed: %v", err)
	}
	savAfter, _, _ := kernel.GetComponent[modern.SavingsAccountComponent](savEnt, reg, modern.CompSavings)
	if savAfter.AccruedInterest != 0 {
		t.Fatalf("expected unbanked HYSA to accrue 0 interest, got %d", savAfter.AccruedInterest)
	}
	// Mobile-money tier earns on micro-savings only; promoted host offshore jurisdiction uses host bond yield; clearing stale benefit keys; moneylender missed streak.
	bobPC, _, _ := kernel.GetComponent[modern.PersonComponent](bob, reg, modern.CompPerson)
	bobPC.BankingTier = modern.BankingTierMobileMoney
	bobPC.OffshoreJurisdiction = "NOR"
	bobPC.ActiveChildBenefitKey = "stale.child"
	bobPC.ActiveDisabilityBenefitKey = "stale.dis"
	_ = kernel.SetComponent(bob, reg, modern.CompPerson, bobPC)

	microEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(microEnt, reg, modern.CompSavings, modern.SavingsAccountComponent{
		CountryID: nor.ID, Currency: "usd", Balance: 500_000, IsMobileMicro: true,
	})
	ws.Graph.Add(kernel.Relation{From: bob.ID, To: microEnt.ID, Kind: kernel.RelOwns})

	// Add overdue moneylender loan with MissedStreak > 0.
	mlC := ws.Contracts.Add(kernel.Contract{
		Kind: "loan", Payer: bob.ID, Payee: hh.ID, Resource: "usd", Amount: 5_000, Active: true, MissedStreak: 2,
	})
	mlEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(mlEnt, reg, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindMoneylender, RemainingPrincipal: 50_000, ContractID: mlC.ID,
	})
	ws.Graph.Add(kernel.Relation{From: bob.ID, To: mlEnt.ID, Kind: kernel.RelOwes})

	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 2 failed: %v", err)
	}
	microAfter, _, _ := kernel.GetComponent[modern.SavingsAccountComponent](microEnt, reg, modern.CompSavings)
	if microAfter.AccruedInterest <= 0 {
		t.Fatalf("expected mobile micro-savings interest > 0, got %+v", microAfter)
	}
	bobPC2, _, _ := kernel.GetComponent[modern.PersonComponent](bob, reg, modern.CompPerson)
	if bobPC2.ActiveChildBenefitKey != "" || bobPC2.ActiveDisabilityBenefitKey != "" {
		t.Fatalf("expected stale child/disability benefit keys cleared, got %+v", bobPC2)
	}
	// Zero policy rate branch in settleSavingsAccounts.
	nor.BaseStats["modern:stat:policy_rate"] = 0.0
	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 3 (zero rate) failed: %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](bob, reg, modern.CompPerson)
	if pcAfter.LastPFDPayoutYear == 0 {
		t.Fatal("expected NOR sovereign citizen dividend paid in October")
	}
	if pcAfter.OffshoreBalanceUSD <= 80_000_000 {
		t.Fatal("expected SimLOD-anchored CHE offshore private-bank yield compounded")
	}
	// Also test mobile_money micro-savings accrual + ARE/QAT sovereign dividend branches.
	nor.BaseStats["modern:stat:policy_rate"] = 0.045
	pcAfter.BankingTier = modern.BankingTierMobileMoney
	pcAfter.LastPFDPayoutYear = 0
	_ = kernel.SetComponent(bob, reg, modern.CompPerson, pcAfter)
	savAfter.IsMobileMicro = true
	_ = kernel.SetComponent(savEnt, reg, modern.CompSavings, savAfter)
	norCC, _, _ := kernel.GetComponent[modern.CountryComponent](nor, reg, modern.CompCountry)
	norCC.ISO3 = "ARE"
	_ = kernel.SetComponent(nor, reg, modern.CompCountry, norCC)
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick mobile_money/ARE failed: %v", err)
	}
	savMob, _, _ := kernel.GetComponent[modern.SavingsAccountComponent](savEnt, reg, modern.CompSavings)
	if savMob.AccruedInterest <= 0 {
		t.Fatalf("expected mobile_money micro-savings to accrue interest, got %+v", savMob)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}
