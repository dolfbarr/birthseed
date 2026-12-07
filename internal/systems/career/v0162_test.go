package career_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/career"
)

func TestV0162PayrollPensionPAYGAndMandatoryProvidentSFC(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(1622, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "sgd", Symbol: "S$", BaseFX: 1.35},
	}, 1, 2, 3)

	usaTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	sgpTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	capP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true, DefID: "modern:pool:capital_markets"})
	for _, id := range []kernel.EntityID{usaTr.ID, sgpTr.ID, hh.ID, capP.ID} {
		_ = ws.Ledger.Mint(0, id, "usd", 500_000_000, "init")
		_ = ws.Ledger.Mint(0, id, "sgd", 500_000_000, "init")
	}

	usa := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	usaCC := modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.0, TreasuryID: usaTr.ID, HouseholdPoolID: hh.ID, GDPPerCapitaUSD: 85000,
	}
	modern.HydrateCountryPension(&usaCC)
	_ = kernel.SetComponent(usa, reg, modern.CompCountry, usaCC)
	nyc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(nyc, reg, modern.CompCity, modern.CityComponent{CountryID: usa.ID, MedianFormalWage: 600_000})

	sgp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	sgpCC := modern.CountryComponent{
		ISO3: "SGP", Currency: "sgd", CPIIndex: 1.0, IncomeTaxRate: 0.0, TreasuryID: sgpTr.ID, HouseholdPoolID: hh.ID, GDPPerCapitaUSD: 88000,
	}
	modern.HydrateCountryPension(&sgpCC)
	_ = kernel.SetComponent(sgp, reg, modern.CompCountry, sgpCC)
	sgpCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(sgpCity, reg, modern.CompCity, modern.CityComponent{CountryID: sgp.ID, MedianFormalWage: 500_000})

	firmUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	firmSG := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firmUS.ID, "usd", 100_000_000, "payroll")
	_ = ws.Ledger.Mint(0, firmSG.ID, "sgd", 100_000_000, "payroll")

	wUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 85, "core:stat:stress": 20}})
	_ = kernel.SetComponent(wUS, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: usa.ID, ResidenceCityID: nyc.ID, TaxResidencyCountryID: usa.ID,
	})
	_ = kernel.SetComponent(wUS, reg, modern.CompCareer, modern.CareerComponent{
		CareerDefID: "engineer", SectorID: "tech", EmployerID: firmUS.ID, EmployerCountryID: usa.ID, EmployerCityID: nyc.ID,
		MonthlySalary: 1_000_000, Currency: "usd",
	})

	wSG := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 85, "core:stat:stress": 20}})
	_ = kernel.SetComponent(wSG, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: sgp.ID, ResidenceCityID: sgpCity.ID, TaxResidencyCountryID: sgp.ID,
	})
	_ = kernel.SetComponent(wSG, reg, modern.CompCareer, modern.CareerComponent{
		CareerDefID: "engineer", SectorID: "tech", EmployerID: firmSG.ID, EmployerCountryID: sgp.ID, EmployerCityID: sgpCity.ID,
		MonthlySalary: 1_000_000, Currency: "sgd",
	})

	sys := career.New()
	bus := kernel.NewEventBus()
	sys.Subscribe(bus)
	ws.Clock.Tick = 1
	beforeTrUS := ws.Ledger.Balance(usaTr.ID, "usd")
	beforeCapSG := ws.Ledger.Balance(capP.ID, "sgd")

	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("career Tick: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}

	// USA worker: 6.2% emp (62_000) -> net 938_000; 6.2% er (62_000) -> Treasury +124_000.
	if bal := ws.Ledger.Balance(wUS.ID, "usd"); bal != 938_000 {
		t.Fatalf("expected USA net salary 938000 after 6.2%% OASDI deduction, got %d", bal)
	}
	if gotTr := ws.Ledger.Balance(usaTr.ID, "usd") - beforeTrUS; gotTr != 124_000 {
		t.Fatalf("expected USA Treasury +124000 (emp+er), got %d", gotTr)
	}
	pcUS, _, _ := kernel.GetComponent[modern.PersonComponent](wUS, reg, modern.CompPerson)
	if pcUS.PensionContribMonthsByISO["USA"] != 1 || pcUS.PensionAvgRealWageByISO["USA"] != 1_000_000 {
		t.Fatalf("unexpected USA pension accrual: months=%+v avg=%+v", pcUS.PensionContribMonthsByISO, pcUS.PensionAvgRealWageByISO)
	}

	// SGP worker: 20% emp (200_000) + 17% er (170_000) = 370_000 credited to CPF RetirementAccount in CapPool.
	if bal := ws.Ledger.Balance(wSG.ID, "sgd"); bal != 800_000 {
		t.Fatalf("expected SGP net salary 800000 after 20%% CPF deduction, got %d", bal)
	}
	if gotPool := ws.Ledger.Balance(capP.ID, "sgd") - beforeCapSG; gotPool != 370_000 {
		t.Fatalf("expected CapPool +370000 (20%%+17%% CPF), got %d", gotPool)
	}
	pcSG, _, _ := kernel.GetComponent[modern.PersonComponent](wSG, reg, modern.CompPerson)
	if len(pcSG.RetirementAccounts) != 1 || pcSG.RetirementAccounts[0].Balance != 370_000 || pcSG.RetirementAccounts[0].CostBasis != 370_000 {
		t.Fatalf("expected SGP CPF account Balance=CostBasis=370000, got %+v", pcSG.RetirementAccounts)
	}
}
