package career_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/career"
)

func TestV0102CareerFocusPenaltyDragsSideHustlesAndRSUVesting(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(910, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	cb := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBank, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 50_000_000_000, "seed")
	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:            "USA",
		Currency:        "usd",
		CPIIndex:        1.0,
		IncomeTaxRate:   0.20,
		CentralBankID:   cb.ID,
		TreasuryID:      tr.ID,
		HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID:        ctry.ID,
		MedianFormalWage: 600_000,
	})

	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 10,
	})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 100_000_000, "payroll")

	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, reg, modern.CompMarket, modern.MarketComponent{
		SectorID:  "tech",
		CountryID: ctry.ID,
		Currency:  "usd",
		Price:     10_000, // $100/share
	})

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:stress": 30, "core:stat:education": 80, "core:stat:health": 90},
	})
	ws.ActiveActorID = actor.ID

	// Self-managed player business + overloaded side hustle + FocusRecover drains performance down to 35 floor.
	selfBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(selfBiz, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "consumer", Currency: "usd", PlayerOwned: true, HasGM: false,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: selfBiz.ID, Kind: kernel.RelOwns})

	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:              30,
		ResidenceCountryID:    ctry.ID,
		TaxResidencyCountryID: ctry.ID,
		ResidenceCityID:       city.ID,
		BandwidthCap:          100,
		BandwidthUsed:         120,
		ActiveSideHustle:      modern.SideHustleFreelanceConsulting,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID:        firm.ID,
		EmployerCityID:    city.ID,
		EmployerCountryID: ctry.ID,
		CareerDefID:       "senior_software_engineer",
		SectorID:          "tech",
		TrackID:           "tech",
		Rung:              4,
		Currency:          "usd",
		MonthlySalary:     1_000_000,
		BaseMonthlySalary: 1_000_000,
		BandwidthCost:     48,
		Performance:       50.0,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm.ID, Kind: kernel.RelEmployedBy})

	// Schedule 100-share (100,000 millis) RSU vesting: cliff at tick 12 (25 shares), end at tick 48.
	ws.Contracts.Vesting = append(ws.Contracts.Vesting, kernel.VestingSchedule{
		ID:             1,
		Grantor:        firm.ID,
		Recipient:      actor.ID,
		TargetEntityID: mkt.ID,
		TotalUnits:     100_000,
		CliffTick:      12,
		EndTick:        48,
		Active:         true,
	})
	ws.Contracts.RebuildIndexes()

	bus := kernel.NewEventBus()
	reliefCount := 0
	bus.Subscribe(modern.EventReliefShock, func(_ *kernel.TickContext, e kernel.Event) error {
		if p, ok := e.Payload.(modern.ReliefShockPayload); ok && p.Key == "rsu_vest_cliff" {
			reliefCount++
		}
		return nil
	})

	sys := career.New()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Ticks 1..11: FocusRecover (-1.5) + selfBiz (-2.5) + overloaded hustle (-1.0) = -5.0/mo -> floors at 35 before tick 11,
	// no RSU vests before cliff, side hustle pays monthly taxed earnings.
	ws.Focus = kernel.FocusRecover
	trBefore := ws.Ledger.Balance(tr.ID, "usd")
	for tick := kernel.Tick(1); tick <= 11; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("career tick %d: %v", tick, err)
		}
		_ = bus.Drain(ctx)
	}
	ccMid, _, _ := kernel.GetComponent[modern.CareerComponent](actor, reg, modern.CompCareer)
	if ccMid.Performance > 42.5 {
		t.Fatalf("expected FocusRecover + hybrid + side-hustle overload to drag performance near floor, got %.2f", ccMid.Performance)
	}
	if len(ws.Graph.FindBetween(actor.ID, mkt.ID, kernel.RelOwns)) != 0 {
		t.Fatal("expected zero RSU shares vested before 12m cliff")
	}
	if ws.Ledger.Balance(tr.ID, "usd") <= trBefore {
		t.Fatal("expected adult side hustle and salary tax withholdings into treasury")
	}

	// Tick 12: RSU cliff fires (25,000 gross millis -> 20% tax = 20,000 net millis = 20 shares, $500 tax to Treasury),
	// gross $2,500 vs $10k salary (< 2x), so let's also add a high-grant RSU cliff check >= 2x salary!
	ws.Clock.Tick = 12
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("career cliff tick: %v", err)
	}
	_ = bus.Drain(ctx)
	ownEdges := ws.Graph.FindBetween(actor.ID, mkt.ID, kernel.RelOwns)
	if len(ownEdges) != 1 || int64(math.Round(ws.Graph.Get(ownEdges[0]).Meta["qty_millis"])) != 20_000 {
		t.Fatalf("expected 20,000 net RSU milli-shares vested at tick 12, edges=%+v", ownEdges)
	}

	// Large cliff (>= 2x monthly salary) triggers EventReliefShock("rsu_vest_cliff").
	ws.Contracts.Vesting = append(ws.Contracts.Vesting, kernel.VestingSchedule{
		ID:             2,
		Grantor:        firm.ID,
		Recipient:      actor.ID,
		TargetEntityID: mkt.ID,
		TotalUnits:     1_200_000, // 25% cliff = 300 shares * $100 = $30,000 >= 2x $10,000
		CliffTick:      13,
		EndTick:        49,
		Active:         true,
	})
	ws.Clock.Tick = 13
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("large cliff tick: %v", err)
	}
	_ = bus.Drain(ctx)
	if reliefCount == 0 {
		t.Fatal("expected large RSU cliff (>= 2x monthly salary) to emit EventReliefShock")
	}

	// Firm bankruptcy forfeits remaining unvested RSU schedules and inflicts bankruptcy layoff trauma/stress on active actor.
	bus.Emit(kernel.Event{Type: modern.EventFirmBankrupt, Tick: ws.Clock.Tick, Seq: ws.NextEventSeq(), Payload: modern.FirmBankruptPayload{FirmID: firm.ID}})
	_ = bus.Drain(ctx)
	for _, s := range ws.Contracts.Vesting {
		if s.Active {
			t.Fatalf("expected all unvested RSU schedules forfeited after firm bankruptcy, still active: %+v", s)
		}
	}
	pcAfterBankrupt, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if len(pcAfterBankrupt.ActiveTraumas) == 0 || actor.BaseStats["core:stat:stress"] <= 40 {
		t.Fatalf("expected bankruptcy shock & trauma on active actor, stress=%.2f traumas=%+v",
			actor.BaseStats["core:stat:stress"], pcAfterBankrupt.ActiveTraumas)
	}

	// Teen part-time hustle: earns 0.18x wage, remits 50% to parent, and auto-clears cleanly at Age 18!
	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	teen := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:education": 30},
	})
	_ = kernel.SetComponent(teen, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           16,
		ResidenceCountryID: ctry.ID,
		ResidenceCityID:    city.ID,
		ActiveSideHustle:   modern.SideHustleTeenPartTime,
		TeenWorkRemitShare: 0.50,
	})
	ws.Graph.Add(kernel.Relation{From: teen.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 85})
	ws.Clock.Tick = 14
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("teen tick: %v", err)
	}
	if ws.Ledger.Balance(parent.ID, "usd") != 54_000 || ws.Ledger.Balance(teen.ID, "usd") != 54_000 {
		t.Fatalf("expected 50/50 split of 108,000 teen shift (54k each), parent=%d teen=%d",
			ws.Ledger.Balance(parent.ID, "usd"), ws.Ledger.Balance(teen.ID, "usd"))
	}
	tpc, _, _ := kernel.GetComponent[modern.PersonComponent](teen, reg, modern.CompPerson)
	tpc.AgeYears = 18
	_ = kernel.SetComponent(teen, reg, modern.CompPerson, tpc)
	ws.Clock.Tick = 15
	_ = sys.Tick(ctx)
	tpcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](teen, reg, modern.CompPerson)
	if tpcAfter.ActiveSideHustle != "" || tpcAfter.TeenWorkRemitShare != 0 {
		t.Fatalf("expected teen_part_time auto-cleared at Age 18, got %+v", tpcAfter)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation: %v", err)
	}
}

type careerHookCatalog map[string]kernel.ItemDef

func (c careerHookCatalog) StatDef(kernel.StatID) (kernel.StatDef, bool) {
	return kernel.StatDef{}, false
}

func (c careerHookCatalog) ItemDef(id string) (kernel.ItemDef, bool) { v, ok := c[id]; return v, ok }

func (c careerHookCatalog) ResourceDef(kernel.ResourceID) (kernel.ResourceDef, bool) {
	return kernel.ResourceDef{}, false
}
func (c careerHookCatalog) SimPackHash() string { return "career-hook-test" }

func TestCareerV0151HustleVehicleBikeAndGridResilientHooks(t *testing.T) {
	t.Parallel()

	cat := careerHookCatalog{
		"home_pc": {
			ID: "home_pc", Surface: kernel.SurfaceStore, Slot: "computer",
			GrantedTags: []string{"remote_ready"},
			Effects:     kernel.ItemFunctionalEffects{FreelanceYieldBonus: 0.20},
		},
		"city_bicycle": {
			ID: "city_bicycle", Surface: kernel.SurfaceStore, Slot: "micro_mobility",
			GrantedTags: []string{"active_commute"},
		},
		"commuter_car": {
			ID: "commuter_car", Surface: kernel.SurfaceStore, Slot: "transport",
			GrantedTags: []string{"vehicle"},
		},
		"solar_backup": {
			ID: "solar_backup", Surface: kernel.SurfaceStore, Slot: "utility",
			GrantedTags: []string{"grid_resilient"},
		},
	}

	runTick := func(hustle string, itemIDs []string, stability float64) (kernel.Amount, float64) {
		reg := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(reg)
		ws := kernel.NewWorldState(919, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
		}, 1, 2, 3)
		hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
		_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "seed")
		ctry := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindCountry, Alive: true,
			BaseStats: map[kernel.StatID]float64{"modern:stat:stability": stability},
		})
		_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
			ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.20, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
		})
		city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
		_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: ctry.ID, MedianFormalWage: 500_000})
		firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
		_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 10})
		_ = ws.Ledger.Mint(0, firm.ID, "usd", 50_000_000, "pay")

		actor := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: true,
			BaseStats: map[kernel.StatID]float64{"core:stat:education": 60, "core:stat:health": 90, "core:stat:stress": 20},
		})
		ws.ActiveActorID = actor.ID
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 26, ResidenceCountryID: ctry.ID, TaxResidencyCountryID: ctry.ID, ResidenceCityID: city.ID,
			ActiveSideHustle: hustle,
		})
		if stability < 62 {
			_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
				EmployerID: firm.ID, EmployerCityID: city.ID, EmployerCountryID: ctry.ID,
				CareerDefID: "software_engineer", SectorID: "tech", TrackID: "tech",
				Rung: 3, RemoteTier: modern.RemoteGlobal, Currency: "usd", MonthlySalary: 500_000, Performance: 60.0,
			})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm.ID, Kind: kernel.RelEmployedBy})
		}
		for _, id := range itemIDs {
			it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: id, Alive: true})
			_ = kernel.SetComponent(it, reg, modern.CompItem, modern.ItemComponent{DefID: id, Surface: "store", Slot: cat[id].Slot})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: it.ID, Kind: kernel.RelOwns, Strength: 100})
		}
		sys := career.New()
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg, Catalog: cat}
		ws.Clock.Tick = 1
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("career tick: %v", err)
		}
		var perf float64
		if c, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, reg, modern.CompCareer); ok {
			perf = c.Performance
		}
		return ws.Ledger.Balance(actor.ID, "usd"), perf
	}

	// 1. FreelanceYieldBonus applies to digital freelance, NOT gig_delivery.
	gigPC, _ := runTick(modern.SideHustleGigDelivery, []string{"home_pc"}, 80)
	gigBase, _ := runTick(modern.SideHustleGigDelivery, nil, 80)
	if gigPC != gigBase {
		t.Fatalf("expected FreelanceYieldBonus on home_pc NOT applied to gig_delivery: pc=%d base=%d", gigPC, gigBase)
	}
	digBase, _ := runTick(modern.SideHustleDigitalMicroshop, nil, 80)
	digPC, _ := runTick(modern.SideHustleDigitalMicroshop, []string{"home_pc"}, 80)
	if digPC <= digBase {
		t.Fatalf("expected FreelanceYieldBonus (+20%%) on digital_microshop with home_pc: pc=%d base=%d", digPC, digBase)
	}

	// 2. Gig delivery scales +12% with bike (HasActiveCommute) and +25% with car (HasVehicle).
	gigBike, _ := runTick(modern.SideHustleGigDelivery, []string{"city_bicycle"}, 80)
	gigCar, _ := runTick(modern.SideHustleGigDelivery, []string{"commuter_car"}, 80)
	if gigBike <= gigBase || gigCar <= gigBike {
		t.Fatalf("expected gig_delivery base (%d) < bike (%d) < car (%d)", gigBase, gigBike, gigCar)
	}

	// 3. Low-stability outage drag (-0.25 perf/mo) is shielded by solar_backup (HasGridResilient).
	_, perfUnshielded := runTick("", nil, 45)
	_, perfSolar := runTick("", []string{"solar_backup"}, 45)
	if perfSolar <= perfUnshielded || math.Abs((perfSolar-perfUnshielded)-0.25) > 1e-6 {
		t.Fatalf("expected +0.25 perf shield from grid_resilient solar_backup: unshielded=%.2f solar=%.2f", perfUnshielded, perfSolar)
	}
}
