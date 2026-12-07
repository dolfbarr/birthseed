package career_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/career"
)

func TestV0161GarnishmentExemptFloorAndBankruptcyLayoffTelemetry(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(1618, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 500_000_000, "init")
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", IncomeTaxRate: 0.0, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	// Median wage 400_000 -> 0.55x exempt floor = 220_000.
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: cty.ID, MedianFormalWage: 400_000,
	})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 100_000_000, "payroll")

	// Low earner ($2,000 <= $2,200 exempt floor): zero garnishment.
	low := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 20}})
	_ = kernel.SetComponent(low, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 26, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID, BankruptUntilTick: 24,
	})
	_ = kernel.SetComponent(low, reg, modern.CompCareer, modern.CareerComponent{
		CareerDefID: "clerk", SectorID: "retail", EmployerID: firm.ID, EmployerCountryID: cty.ID, EmployerCityID: city.ID,
		MonthlySalary: 200_000, Currency: "usd",
	})

	// High earner ($4,200 -> 20% of ($4,200 - $2,200) = $400 garnished, leaving $3,800 net!).
	high := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 20}})
	_ = kernel.SetComponent(high, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 32, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID, BankruptUntilTick: 24,
	})
	_ = kernel.SetComponent(high, reg, modern.CompCareer, modern.CareerComponent{
		CareerDefID: "engineer", SectorID: "tech", EmployerID: firm.ID, EmployerCountryID: cty.ID, EmployerCityID: city.ID,
		MonthlySalary: 420_000, Currency: "usd",
	})

	sys := career.New()
	bus := kernel.NewEventBus()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("career Tick: %v", err)
	}
	if bal := ws.Ledger.Balance(low.ID, "usd"); bal != 200_000 {
		t.Fatalf("expected low earner <= 0.55x median protected from garnishment (200_000), got %d", bal)
	}
	if bal := ws.Ledger.Balance(high.ID, "usd"); bal != 380_000 {
		t.Fatalf("expected high earner garnished only 20%% above 0.55x median (380_000), got %d", bal)
	}

	// Firm bankruptcy layoff records LastLayoffSalaryLocal, LastLayoffInvoluntary, and +0.35 CrisisAdaptation.
	ws.ActiveActorID = high.ID
	bus.Emit(kernel.Event{
		Type:    modern.EventFirmBankrupt,
		Tick:    ws.Clock.Tick,
		Payload: modern.FirmBankruptPayload{FirmID: firm.ID},
	})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain: %v", err)
	}
	pcHigh, _, _ := kernel.GetComponent[modern.PersonComponent](high, reg, modern.CompPerson)
	if !pcHigh.LastLayoffInvoluntary || pcHigh.LastLayoffSalaryLocal != 420_000 || pcHigh.CrisisAdaptation < 0.34 {
		t.Fatalf("expected involuntary layoff salary=420_000 & CrisisAdaptation>=0.35, got %+v", pcHigh)
	}
}
