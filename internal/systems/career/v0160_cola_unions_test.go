package career_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/career"
)

func TestCareerSystemAnnualPartialCOLAAndTradeUnionDuesLapseAndLayoffShield(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(31, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 100_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:unemployment": 0.04,
	}})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.15, NaturalUnemp: 0.045, IncomeTaxRate: 0.20,
		TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 400_000, MonthlyDepthUSD: 10_000_000,
	})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", DistressStreak: 0,
	})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 50_000_000, "firm_cash")

	// 1. Employed actor at TenureMonths=11 (next tick=12) with lagging COLA CPI 1.0 vs live 1.15, plus UnionActive=true.
	emp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = emp.ID
	_ = ws.Ledger.Mint(0, emp.ID, "usd", 1_000_000, "cash")
	_ = kernel.SetComponent(emp, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: country.ID,
		UnionActive: true, UnionSectorID: "tech", UnionJoinedTick: 1,
	})
	_ = kernel.SetComponent(emp, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: country.ID,
		CareerDefID: "software_engineer", SectorID: "tech", Currency: "usd",
		MonthlySalary: 500_000, BaseMonthlySalary: 500_000, TenureMonths: 11, Performance: 72,
		LastCOLACPIIndex: 1.0,
	})

	// 2. Unemployed active union member with cash -> must pay unemployed reduced dues (0.6% scaled median wage).
	unempPaid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = ws.Ledger.Mint(0, unempPaid.ID, "usd", 50_000, "cash")
	_ = kernel.SetComponent(unempPaid, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		UnionActive: true, UnionSectorID: "tech", UnionJoinedTick: 1,
	})

	// 3. Unemployed active union member with $0 cash -> union lapses automatically.
	unempBroke := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(unempBroke, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		UnionActive: true, UnionSectorID: "tech", UnionJoinedTick: 1,
	})

	ws.Clock.Tick = 12
	sys := career.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("career tick: %v", err)
	}

	empCar, _, _ := kernel.GetComponent[modern.CareerComponent](emp, reg, modern.CompCareer)
	if empCar.MonthlySalary <= 500_000 || empCar.BaseMonthlySalary <= 500_000 || empCar.LastCOLACPIIndex <= 1.0 {
		t.Fatalf("expected annual partial COLA boost above 500_000, got sal=%d base=%d cpi=%.4f",
			empCar.MonthlySalary, empCar.BaseMonthlySalary, empCar.LastCOLACPIIndex)
	}

	// Unemployed member paid exact dues = ComputeUnionMonthlyDues(0, scaledMedianWage).
	expectedUnempDues := modern.ComputeUnionMonthlyDues(0, modern.ScaledNominalAmount(400_000, 1.15, 1.0))
	if got := ws.Ledger.Balance(unempPaid.ID, "usd"); got != 50_000-expectedUnempDues {
		t.Fatalf("expected unemployed union dues %d deducted from 50_000, got bal=%d", expectedUnempDues, got)
	}
	upPC, _, _ := kernel.GetComponent[modern.PersonComponent](unempPaid, reg, modern.CompPerson)
	if !upPC.UnionActive {
		t.Fatal("expected solvent unemployed member union to remain active")
	}
	ubPC, _, _ := kernel.GetComponent[modern.PersonComponent](unempBroke, reg, modern.CompPerson)
	if ubPC.UnionActive || ubPC.UnionSectorID != "" {
		t.Fatalf("expected broke union member to lapse cleanly, got %+v", ubPC)
	}
}

func TestCareerSystemCreditCrisisLayoffSpikeAndUnionMitigation(t *testing.T) {
	t.Parallel()

	countLayoffs := func(unionActive, creditCrisis bool) int {
		layoffs := 0
		for seed := uint64(1); seed <= 200; seed++ {
			reg := kernel.NewComponentRegistry()
			_ = modern.RegisterAll(reg)
			ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
				{ID: "usd", Symbol: "$", BaseFX: 1.0},
			}, 1, 2, 3)
			tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
			hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
			_ = ws.Ledger.Mint(0, hh.ID, "usd", 50_000_000, "init")
			c := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
				"modern:stat:unemployment": 0.14,
			}})
			_ = kernel.SetComponent(c, reg, modern.CompCountry, modern.CountryComponent{
				ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.2, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
			})
			city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
			_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: c.ID, MedianFormalWage: 400_000})
			firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
			_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{CityID: city.ID, SectorID: "tech", Currency: "usd", DistressStreak: 3})
			_ = ws.Ledger.Mint(0, firm.ID, "usd", 10_000_000, "firm_cash")
			p := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
			_ = ws.Ledger.Mint(0, p.ID, "usd", 500_000, "cash")
			_ = kernel.SetComponent(p, reg, modern.CompPerson, modern.PersonComponent{
				AgeYears: 30, ResidenceCountryID: c.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: c.ID,
				UnionActive: unionActive, UnionSectorID: "tech",
			})
			_ = kernel.SetComponent(p, reg, modern.CompCareer, modern.CareerComponent{
				EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: c.ID,
				CareerDefID: "software_engineer", SectorID: "tech", Currency: "usd",
				MonthlySalary: 400_000, BaseMonthlySalary: 400_000, TenureMonths: 14, Performance: 40,
			})
			if creditCrisis {
				mrEnt, mr := modern.FindOrCreateMacroRegime(ws, reg)
				mr.ActiveShocks = []modern.ActiveMacroShock{{Kind: modern.ShockCreditCrisis, Severity: 1.0, StartTick: 1, EndTick: 10}}
				_ = kernel.SetComponent(mrEnt, reg, modern.CompMacroRegime, mr)
			}
			ws.Clock.Tick = 5
			ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
			if err := career.New().Tick(ctx); err != nil {
				t.Fatalf("seed %d tick: %v", seed, err)
			}
			carAfter, _, _ := kernel.GetComponent[modern.CareerComponent](p, reg, modern.CompCareer)
			if carAfter.EmployerID == 0 {
				layoffs++
			}
		}
		return layoffs
	}

	base := countLayoffs(false, false)
	crisis := countLayoffs(false, true)
	unionProtected := countLayoffs(true, true)
	if crisis <= base {
		t.Fatalf("expected credit crisis to increase layoffs: base=%d crisis=%d", base, crisis)
	}
	if unionProtected >= crisis {
		t.Fatalf("expected union sector protection (-30%% hazard) to reduce crisis layoffs: crisis=%d union=%d", crisis, unionProtected)
	}
}
