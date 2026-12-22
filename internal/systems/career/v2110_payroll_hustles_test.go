package career_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/career"
)

func TestV2110EmployerPayrollArrearsAndMultiSideHustleDR(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(202611, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.20, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: us.ID, MedianFormalWage: 500_000,
	})

	// Real employer firm with CompFirm but only partial cash (100K vs 500K salary).
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 100_000, "partial_cash")
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 10,
	})

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:education": 70, "core:stat:health": 90, "core:stat:stress": 10},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, CitizenshipCountryID: us.ID, ResidenceCountryID: us.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: us.ID,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: us.ID,
		CareerDefID: "software_engineer", SectorID: "tech", TrackID: "tech", Rung: 2,
		Currency: "usd", MonthlySalary: 500_000, BaseMonthlySalary: 500_000, BandwidthCost: 42, Performance: 65,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm.ID, Kind: kernel.RelEmployedBy})

	sys := career.New()
	bus := kernel.NewEventBus()
	ws.Clock.Tick = 1
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("career tick 1 (partial cash): %v", err)
	}
	fcAfter, _, _ := kernel.GetComponent[modern.FirmComponent](firm, reg, modern.CompFirm)
	if fcAfter.PayrollArrears != 400_000 || fcAfter.PayrollArrearsStreak != 1 || fcAfter.DistressStreak < 1 {
		t.Fatalf("expected 400_000 payroll arrears & distress escalation, got %+v", fcAfter)
	}
	if ws.Ledger.Balance(firm.ID, "usd") != 0 {
		t.Fatalf("expected firm cash drained to 0 (no silent pool overdraft), got %d", ws.Ledger.Balance(firm.ID, "usd"))
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation after arrears: %v", err)
	}

	// Refill firm cash and tick again -> full salary paid, PayrollArrearsStreak resets to 0.
	_ = ws.Ledger.Transfer(ws.Clock.Tick, hh.ID, firm.ID, "usd", 2_000_000, "test:fund_firm", true)
	ws.Clock.Tick = 2
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("career tick 2 (solvent): %v", err)
	}
	fcSolvent, _, _ := kernel.GetComponent[modern.FirmComponent](firm, reg, modern.CompFirm)
	if fcSolvent.PayrollArrearsStreak != 0 {
		t.Fatalf("expected PayrollArrearsStreak reset to 0 after solvent payroll, got %d", fcSolvent.PayrollArrearsStreak)
	}

	// Verify multi-side-hustle DR: 2 concurrent hustles pay less than 2x single hustle and advance both MonthsActive.
	worker1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 70, "core:stat:health": 90}})
	pc1 := modern.PersonComponent{AgeYears: 25, CitizenshipCountryID: us.ID, ResidenceCountryID: us.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: us.ID}
	pc1.SyncSideHustles([]modern.ActiveSideHustleRecord{{HustleID: modern.SideHustleGigDelivery}})
	_ = kernel.SetComponent(worker1, reg, modern.CompPerson, pc1)

	worker2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 70, "core:stat:health": 90}})
	pc2 := modern.PersonComponent{AgeYears: 25, CitizenshipCountryID: us.ID, ResidenceCountryID: us.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: us.ID}
	pc2.SyncSideHustles([]modern.ActiveSideHustleRecord{
		{HustleID: modern.SideHustleGigDelivery},
		{HustleID: modern.SideHustleAcademicTutoring},
	})
	_ = kernel.SetComponent(worker2, reg, modern.CompPerson, pc2)

	ws.Clock.Tick = 3
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("career tick 3 (multi-hustle): %v", err)
	}
	bal1 := ws.Ledger.Balance(worker1.ID, "usd")
	bal2 := ws.Ledger.Balance(worker2.ID, "usd")
	if bal1 <= 0 || bal2 <= bal1 {
		t.Fatalf("expected 2 concurrent hustles to earn more than 1 with DR: bal1=%d bal2=%d", bal1, bal2)
	}
	pc2After, _, _ := kernel.GetComponent[modern.PersonComponent](worker2, reg, modern.CompPerson)
	if len(pc2After.ActiveSideHustles) != 2 || pc2After.ActiveSideHustles[0].MonthsActive != 1 || pc2After.ActiveSideHustles[1].MonthsActive != 1 {
		t.Fatalf("expected both concurrent side hustles advanced: %+v", pc2After.ActiveSideHustles)
	}
}
