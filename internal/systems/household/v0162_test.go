package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func TestV0162RetirementCompoundingYTDResetPayoutsAndRedenomination(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(1623, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "sgd", Symbol: "S$", BaseFX: 1.35},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	capP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true, DefID: "modern:pool:capital_markets"})
	for _, id := range []kernel.EntityID{tr.ID, hh.ID, capP.ID} {
		_ = ws.Ledger.Mint(0, id, "usd", 500_000_000, "init")
		_ = ws.Ledger.Mint(0, id, "sgd", 500_000_000, "init")
	}

	cty := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindCountry,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"modern:stat:policy_rate": 0.04, "modern:stat:inflation": 0.025},
	})
	cc := modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 80, TreasuryID: tr.ID, HouseholdPoolID: hh.ID, GDPPerCapitaUSD: 85000,
		WelfareTier: modern.WelfareModerateOECD,
	}
	modern.HydrateCountryPension(&cc)
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, cc)
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: cty.ID, MedianFormalWage: 600_000, CostOfLivingMult: 1.0, RentIndex: 1.0, MonthlyDepthUSD: 10_000_000,
	})

	sys := household.New()
	bus := kernel.NewEventBus()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Retiree with accrued USA state pension, 401k compounding, SGP provident annuity, and legacy parent contract skip check.
	retiree := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 80, "core:stat:stress": 20, "core:stat:credit_score": 740,
	}})
	ws.ActiveActorID = retiree.ID
	_ = ws.Ledger.Mint(0, retiree.ID, "usd", 2_000_000, "cash")
	_ = kernel.SetComponent(retiree, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:                  67,
		BirthTick:                 -67 * 12,
		ResidenceCountryID:        cty.ID,
		ResidenceCityID:           city.ID,
		CitizenshipCountryID:      cty.ID,
		CitizenshipISO3s:          []string{"USA"},
		HousingMode:               modern.HousingRoommates,
		LifestyleTier:             modern.LifestyleModest,
		Retired:                   true,
		RetiredAtAge:              67,
		PensionClaimAge:           67,
		PensionContribMonthsByISO: map[string]int{"USA": 420},
		PensionAvgRealWageByISO:   map[string]kernel.Amount{"USA": 600_000},
		RetirementAccounts: []modern.RetirementAccount{
			{CountryISO3: "USA", WrapperKey: "modern.ret.usa_401k_ira", Currency: "usd", TaxTreatment: modern.RetirementTaxEET, Balance: 10_000_000, CostBasis: 8_000_000, YTDContrib: 500_000, YTDResetYear: 0, UnlockAge: 60, EarlyPenaltyRate: 0.10},
			{CountryISO3: "SGP", WrapperKey: "modern.ret.sgp_cpf", Currency: "sgd", TaxTreatment: modern.RetirementTaxTEE, Balance: 2_000_000, CostBasis: 1_500_000, YTDResetYear: 0, UnlockAge: 55, EarlyPenaltyRate: 0.15},
		},
	})

	// Legacy parent with ProcessParentalRetirement active "pension" contract must NOT double-receive state payouts.
	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 80, "core:stat:stress": 20,
	}})
	_ = kernel.SetComponent(parent, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 68, BirthTick: -68 * 12, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID,
		CitizenshipCountryID: cty.ID, CitizenshipISO3s: []string{"USA"}, Retired: true,
		PensionContribMonthsByISO: map[string]int{"USA": 420}, PensionAvgRealWageByISO: map[string]kernel.Amount{"USA": 600_000},
	})
	ws.Contracts.Add(kernel.Contract{Kind: "pension", Direction: kernel.DirectionInflow, Priority: kernel.PriorityEssential, Payer: tr.ID, Payee: parent.ID, Resource: "usd", Amount: 210_000, Active: true})

	ws.Clock.Tick = 12 // Year 1 triggers YTDContrib reset from year 0.
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("household Tick: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}

	pcR, _, _ := kernel.GetComponent[modern.PersonComponent](retiree, reg, modern.CompPerson)
	if pcR.RetirementAccounts[0].YTDContrib != 0 || pcR.RetirementAccounts[0].YTDResetYear != 1 {
		t.Fatalf("expected YTDContrib reset at tick 12, got %+v", pcR.RetirementAccounts[0])
	}
	if pcR.RetirementAccounts[0].Balance <= 10_000_000 {
		t.Fatalf("expected monthly retirement compounding > 10_000_000, got %d", pcR.RetirementAccounts[0].Balance)
	}
	if balSGD := ws.Ledger.Balance(retiree.ID, "sgd"); balSGD <= 0 {
		t.Fatalf("expected SGP provident annuity payout > 0 SGD, got %d", balSGD)
	}
	// USA payout should match ~51% of 600_000 = 306_000 before upkeep; net balance should stay well above 2_000_000 - upkeep + 306_000.
	if balUSD := ws.Ledger.Balance(retiree.ID, "usd"); balUSD < 2_000_000 {
		t.Fatalf("expected USA state pension payout keeping retiree USD cash >= 2_000_000 after upkeep, got %d", balUSD)
	}
	if balPar := ws.Ledger.Balance(parent.ID, "usd"); balPar != 0 {
		t.Fatalf("expected parent with active legacy pension contract skipped by tickPensionsAndRetirement (accounting pays contract), got %d", balPar)
	}

	// Test redenomination scaling of RetirementAccounts.
	bus.Emit(kernel.Event{
		Type:    modern.EventCurrencyRedenominated,
		Tick:    ws.Clock.Tick,
		Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 100},
	})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain redenom: %v", err)
	}
	pcAfterRedenom, _, _ := kernel.GetComponent[modern.PersonComponent](retiree, reg, modern.CompPerson)
	if pcAfterRedenom.RetirementAccounts[0].Balance > 200_000 || pcAfterRedenom.RetirementAccounts[0].CostBasis != 80_000 {
		t.Fatalf("expected USD retirement account scaled by 1/100 on redenom, got %+v", pcAfterRedenom.RetirementAccounts[0])
	}
}
