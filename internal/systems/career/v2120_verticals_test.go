package career

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2120InventorLabAndSportsMonthlyTick(t *testing.T) {
	t.Parallel()

	comps := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(comps)
	ws := kernel.NewWorldState(212002, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	bus := kernel.NewEventBus()

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, DefID: "modern:country:usa", Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:household:USA", Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, kernel.ReserveCurrency, 500_000_000, "test:init_pool")
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, DefID: "modern:treasury:USA", Alive: true})
	_ = kernel.SetComponent(country, comps, modern.CompCountry, modern.CountryComponent{
		ISO3:            "USA",
		Currency:        kernel.ReserveCurrency,
		CPIIndex:        1.0,
		HouseholdPoolID: hh.ID,
		TreasuryID:      tr.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:nyc", Alive: true})
	_ = kernel.SetComponent(city, comps, modern.CompCity, modern.CityComponent{CountryID: country.ID, MedianFormalWage: 500_000})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		DefID:     "modern:person:player",
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statEducation: 82, statHealth: 85, statReputation: 50, statStress: 20},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, comps, modern.CompPerson, modern.PersonComponent{
		AgeYears:           32,
		ResidenceCountryID: country.ID,
		ResidenceCityID:    city.ID,
		Prototypes: []modern.PrototypeProject{
			{
				ID:           "proto_sw_1",
				Domain:       modern.ProtoDomainSoftware,
				SectorID:     "tech",
				Stage:        modern.ProtoStagePrototyping,
				BudgetUSD:    500_000,
				MonthsTotal:  2,
				MonthsDone:   0,
				QualityScore: 50,
				StartedTick:  0,
			},
			{
				ID:           "proto_hw_2",
				Domain:       modern.ProtoDomainHardware,
				SectorID:     "consumer",
				Stage:        modern.ProtoStagePrototyping,
				BudgetUSD:    800_000,
				MonthsTotal:  2,
				MonthsDone:   0,
				QualityScore: 70,
				StartedTick:  0,
			},
			{
				ID:                 "proto_comm_3",
				Domain:             modern.ProtoDomainCleanEnergy,
				SectorID:           "energy",
				Stage:              modern.ProtoStageCommercialized,
				BudgetUSD:          1_000_000,
				MonthlyRoyaltyUSD:  200_000,
				CommercializedTick: 0,
			},
		},
		SportsProfile: &modern.SportsCareerState{
			Active:                true,
			DisciplineID:          modern.SportDisciplineCombatMMA,
			LeagueID:              modern.SportLeagueNational,
			DivisionRank:          8,
			PeakWear:              20,
			SuspendedUntilTick:    2,
			SuspensionReason:      modern.SportSuspendMedical,
			EndorsementTier:       modern.SportEndorseNational,
			EndorsementMonthlyUSD: 300_000,
			EndorsementUntilTick:  5,
		},
	})

	sys := New()
	for tick := kernel.Tick(1); tick <= 6; tick++ {
		ws.Clock.Tick = tick
		ctx := &kernel.TickContext{State: ws, Components: comps, Bus: bus}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		if err := ws.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("tick %d conservation error: %v", tick, err)
		}
	}

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, comps, modern.CompPerson)
	if pc.Prototypes[0].Stage != modern.ProtoStageReady {
		t.Fatalf("expected software prototype to reach ready stage, got %+v", pc.Prototypes[0])
	}
	if pc.Prototypes[1].Stage != modern.ProtoStageReady && pc.Prototypes[1].Stage != modern.ProtoStageFailed {
		t.Fatalf("expected hardware prototype to finish regulatory review, got %+v", pc.Prototypes[1])
	}
	if pc.Prototypes[2].LifetimeRevenueUSD <= 0 || pc.Prototypes[2].MonthlyRoyaltyUSD >= 200_000 {
		t.Fatalf("expected commercialized prototype to pay royalties and decay quarterly, got %+v", pc.Prototypes[2])
	}
	if pc.SportsProfile.SuspendedUntilTick != 0 || pc.SportsProfile.PeakWear >= 20 {
		t.Fatalf("expected medical suspension cleared and wear recovered, got %+v", pc.SportsProfile)
	}
	if pc.SportsProfile.LifetimePurseUSD <= 0 || pc.SportsProfile.EndorsementMonthlyUSD != 0 {
		t.Fatalf("expected endorsement paid then expired at tick 5, got %+v", pc.SportsProfile)
	}

	// Verify anti-doping suspension voids active endorsement immediately.
	pc.SportsProfile.SuspendedUntilTick = 12
	pc.SportsProfile.SuspensionReason = modern.SportSuspendAntiDoping
	pc.SportsProfile.EndorsementTier = modern.SportEndorseGlobal
	pc.SportsProfile.EndorsementMonthlyUSD = 1_000_000
	pc.SportsProfile.EndorsementUntilTick = 18
	_ = kernel.SetComponent(actor, comps, modern.CompPerson, pc)

	ws.Clock.Tick = 7
	if err := sys.Tick(&kernel.TickContext{State: ws, Components: comps, Bus: bus}); err != nil {
		t.Fatalf("tick 7: %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, comps, modern.CompPerson)
	if pcAfter.SportsProfile.EndorsementMonthlyUSD != 0 || pcAfter.SportsProfile.EndorsementTier != modern.SportEndorseNone {
		t.Fatalf("expected anti-doping suspension to void endorsement, got %+v", pcAfter.SportsProfile)
	}
}
