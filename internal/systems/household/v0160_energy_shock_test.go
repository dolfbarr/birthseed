package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

type v0160MockCatalog struct {
	items map[string]kernel.ItemDef
}

func (v0160MockCatalog) StatDef(kernel.StatID) (kernel.StatDef, bool) { return kernel.StatDef{}, false }

func (c v0160MockCatalog) ItemDef(id string) (kernel.ItemDef, bool) {
	d, ok := c.items[id]
	return d, ok
}

func (v0160MockCatalog) ResourceDef(kernel.ResourceID) (kernel.ResourceDef, bool) {
	return kernel.ResourceDef{}, false
}
func (v0160MockCatalog) SimPackHash() string { return "test" }

func TestHouseholdEnergyShockLivingAndVehicleUpkeepShields(t *testing.T) {
	t.Parallel()

	cat := v0160MockCatalog{
		items: map[string]kernel.ItemDef{
			"gas_car": {
				ID: "gas_car", Slot: "transport", PricingModel: kernel.PricingGlobalHardware,
				BasePrice: 2_000_000, UpkeepPerMonth: 20_000, GrantedTags: []string{"vehicle"},
			},
			"ev_car": {
				ID: "ev_car", Slot: "transport", PricingModel: kernel.PricingGlobalHardware,
				BasePrice: 3_000_000, UpkeepPerMonth: 20_000, GrantedTags: []string{"vehicle", "ev_drivetrain"},
			},
			"solar_battery": {
				ID: "solar_battery", Slot: "home", PricingModel: kernel.PricingLocalPPP,
				BasePrice: 500_000, UpkeepPerMonth: 0, GrantedTags: []string{"grid_resilient"},
			},
		},
	}

	runSpend := func(withShock, withGridShield, evVehicle bool) (spent, estItemUpkeep kernel.Amount) {
		reg := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(reg)
		ws := kernel.NewWorldState(63, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
		}, 1, 2, 3)

		tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
		hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")

		country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
		cc := modern.CountryComponent{
			ISO3: "DEU", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 82, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
		}
		_ = kernel.SetComponent(country, reg, modern.CompCountry, cc)
		city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
		cityComp := modern.CityComponent{
			CountryID: country.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0, MonthlyDepthUSD: 10_000_000,
		}
		_ = kernel.SetComponent(city, reg, modern.CompCity, cityComp)

		actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
			"core:stat:health": 80, "core:stat:stress": 20,
		}})
		ws.ActiveActorID = actor.ID
		_ = ws.Ledger.Mint(0, actor.ID, "usd", 5_000_000, "start")
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 30, BirthTick: -360, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, LifestyleTier: modern.LifestyleModest,
		})

		vehDef := "gas_car"
		if evVehicle {
			vehDef = "ev_car"
		}
		veh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: vehDef, Alive: true})
		_ = kernel.SetComponent(veh, reg, modern.CompItem, modern.ItemComponent{
			DefID: vehDef, Surface: string(kernel.SurfaceStore), Currency: "usd",
			PurchasePrice: 2_000_000, UpkeepMonthly: 20_000,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: veh.ID, Kind: kernel.RelOwns})

		if withGridShield {
			sb := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "solar_battery", Alive: true})
			_ = kernel.SetComponent(sb, reg, modern.CompItem, modern.ItemComponent{
				DefID: "solar_battery", Surface: string(kernel.SurfaceStore), Currency: "usd",
				PurchasePrice: 500_000,
			})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: sb.ID, Kind: kernel.RelOwns})
		}
		if withShock {
			mrEnt, mr := modern.FindOrCreateMacroRegime(ws, reg)
			mr.ActiveShocks = []modern.ActiveMacroShock{{Kind: modern.ShockEnergy, Severity: 1.0, StartTick: 1, EndTick: 12}}
			_ = kernel.SetComponent(mrEnt, reg, modern.CompMacroRegime, mr)
		}

		est := modern.EstimateMonthlyItemUpkeep(ws, reg, cat, actor.ID, &cityComp, &cc, nil, 5_000_000)
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg, Catalog: cat}
		if err := household.New().Tick(ctx); err != nil {
			t.Fatalf("household tick: %v", err)
		}
		return 5_000_000 - ws.Ledger.Balance(actor.ID, "usd"), est
	}

	baseSpend, baseEst := runSpend(false, false, false)
	shockICESpend, shockICEEst := runSpend(true, false, false)
	shockShieldEVSpend, shockEVEst := runSpend(true, true, true)

	if shockICEEst <= baseEst || shockEVEst >= shockICEEst {
		t.Fatalf("expected EstimateMonthlyItemUpkeep ICE surge > EV shield > baseline: base=%d ev=%d ice=%d", baseEst, shockEVEst, shockICEEst)
	}
	if shockICESpend <= shockShieldEVSpend || shockShieldEVSpend <= baseSpend {
		t.Fatalf("expected runtime spend ICE (%d) > Grid+EV (%d) > baseline (%d)", shockICESpend, shockShieldEVSpend, baseSpend)
	}
}
