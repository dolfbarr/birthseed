package housing_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/housing"
)

func TestHousingSystemMacroBustAndTradeWarVacancyHazard(t *testing.T) {
	t.Parallel()

	runVacancy := func(propClass, shockKind string) bool {
		for seed := uint64(1); seed <= 80; seed++ {
			reg := kernel.NewComponentRegistry()
			_ = modern.RegisterAll(reg)
			ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
				{ID: "usd", Symbol: "$", BaseFX: 1.0},
			}, 1, 2, 3)

			hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
			tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
			_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")

			country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
				"modern:stat:unemployment": 0.05,
				"modern:stat:inflation":    0.02,
			}})
			_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
				ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.22, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
			})
			city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
			_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
				CountryID: country.ID, MedianFormalWage: 500_000, RentIndex: 1.0, PropertyIndex: 1.0,
			})
			owner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
			_ = kernel.SetComponent(owner, reg, modern.CompPerson, modern.PersonComponent{
				AgeYears: 35, ResidenceCityID: city.ID, ResidenceCountryID: country.ID,
			})
			prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
			_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{
				CityID: city.ID, Currency: "usd", PropertyClass: propClass, PurchasePrice: 30_000_000, CurrentValue: 30_000_000,
				MonthlyRent: 150_000, ManagedByAgency: true, Condition: 100, BaselinePropertyIndex: 1.0,
			})
			ws.Graph.Add(kernel.Relation{From: owner.ID, To: prop.ID, Kind: kernel.RelOwns})

			mrEnt, mr := modern.FindOrCreateMacroRegime(ws, reg)
			mr.ActiveShocks = []modern.ActiveMacroShock{{
				Kind: shockKind, Severity: 1.0, StartTick: 1, EndTick: 20, AffectedCountries: []kernel.EntityID{country.ID},
			}}
			_ = kernel.SetComponent(mrEnt, reg, modern.CompMacroRegime, mr)

			sys := housing.New()
			ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
			if err := sys.Tick(ctx); err != nil {
				t.Fatalf("housing tick: %v", err)
			}
			after, _, _ := kernel.GetComponent[modern.PropertyComponent](prop, reg, modern.CompProperty)
			if after.VacantMonths > 0 {
				return true
			}
		}
		return false
	}

	if !runVacancy(modern.PropClassResidential, modern.ShockHousingBust) {
		t.Fatal("expected ShockHousingBust to trigger residential vacancy across seed sweep")
	}
	if !runVacancy(modern.PropClassWarehouse, modern.ShockTradeWar) {
		t.Fatal("expected ShockTradeWar to trigger warehouse CRE vacancy across seed sweep")
	}
}
