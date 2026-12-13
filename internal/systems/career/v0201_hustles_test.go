package career_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/career"
)

func TestV0201NewSideHustlesYieldBonusesAndTenure(t *testing.T) {
	t.Parallel()

	cat := careerHookCatalog{
		"home_pc": {
			ID: "home_pc", Surface: kernel.SurfaceStore, Slot: "computer",
			GrantedTags: []string{"remote_ready"},
			Effects:     kernel.ItemFunctionalEffects{FreelanceYieldBonus: 0.20},
		},
		"commuter_car": {
			ID: "commuter_car", Surface: kernel.SurfaceStore, Slot: "transport",
			GrantedTags: []string{"vehicle"},
		},
		"medical_board_license": {
			ID: "medical_board_license", Surface: kernel.SurfaceStore, Slot: "license",
			JurisdictionScoped: true, GrantedTags: []string{"licensed_md"},
		},
	}

	setup := func(hustle string, items []string, degrees []modern.EarnedDegree, hobby *modern.HobbiesComponent, monthsBefore int, withTechWave bool, tags map[string]bool) (kernel.Amount, modern.PersonComponent, float64) {
		reg := kernel.NewComponentRegistry()
		_ = modern.RegisterAll(reg)
		ws := kernel.NewWorldState(202602, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
			{ID: "usd", Symbol: "$", BaseFX: 1.0},
		}, 1, 2, 3)
		hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
		_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "pool")
		if withTechWave {
			tw := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:techwaves", Alive: true})
			_ = kernel.SetComponent(tw, reg, modern.CompTechWaves, modern.TechWavesComponent{
				Waves: []modern.TechWaveRecord{{ID: "ai_automation", Phase: modern.WavePhaseBoom, Maturity: 1.0, BoostSectorID: "tech"}},
			})
		}
		ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
		_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
			ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.20, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
		})
		city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
		_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: ctry.ID, MedianFormalWage: 500_000})

		actor := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: true,
			BaseStats: map[kernel.StatID]float64{"core:stat:education": 85, "core:stat:health": 88, "core:stat:reputation": 65},
			Tags:      tags,
		})
		ws.ActiveActorID = actor.ID
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 30, ResidenceCountryID: ctry.ID, TaxResidencyCountryID: ctry.ID, ResidenceCityID: city.ID,
			ActiveSideHustle: hustle, SideHustleMonths: monthsBefore, EarnedDegrees: degrees,
		})
		if hobby != nil {
			_ = kernel.SetComponent(actor, reg, modern.CompHobbies, *hobby)
		}
		for _, id := range items {
			it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: id, Alive: true})
			_ = kernel.SetComponent(it, reg, modern.CompItem, modern.ItemComponent{DefID: id, Surface: "store", Slot: cat[id].Slot, JurisdictionISO3: "USA"})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: it.ID, Kind: kernel.RelOwns, Strength: 100})
		}

		sys := career.New()
		ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg, Catalog: cat}
		ws.Clock.Tick = 1
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("career tick (%s): %v", hustle, err)
		}
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		return ws.Ledger.Balance(actor.ID, "usd"), pcAfter, actor.BaseStats["core:stat:reputation"]
	}

	// 1. Academic tutoring scales with STEM degree.
	tutBase, pcTut, _ := setup(modern.SideHustleAcademicTutoring, nil, nil, nil, 0, false, nil)
	tutDeg, _, _ := setup(modern.SideHustleAcademicTutoring, nil, []modern.EarnedDegree{{Tier: "bachelors", MajorID: "cs_ict"}}, nil, 0, false, nil)
	if tutDeg <= tutBase || pcTut.SideHustleMonths != 1 {
		t.Fatalf("expected academic_tutoring degree bonus (%d > %d) & SideHustleMonths=1 (got %d)", tutDeg, tutBase, pcTut.SideHustleMonths)
	}

	// 2. Rideshare driver earns much more with vehicle.
	rideNoCar, _, _ := setup(modern.SideHustleRideshareDriver, nil, nil, nil, 0, false, nil)
	rideCar, _, _ := setup(modern.SideHustleRideshareDriver, []string{"commuter_car"}, nil, nil, 0, false, nil)
	if rideCar <= rideNoCar {
		t.Fatalf("expected rideshare_driver vehicle boost (%d > %d)", rideCar, rideNoCar)
	}

	// 3. Skilled handyman works and benefits from trade certification.
	handy, _, _ := setup(modern.SideHustleSkilledHandyman, nil, nil, nil, 3, false, map[string]bool{"trade_certified": true})
	if handy <= 0 {
		t.Fatalf("expected positive skilled_handyman income, got %d", handy)
	}

	// 4. Creator channel scales with filmmaking hobby + boosts reputation.
	creBase, _, _ := setup(modern.SideHustleCreatorChannel, []string{"home_pc"}, nil, nil, 0, false, nil)
	creHobby, _, repAfter := setup(modern.SideHustleCreatorChannel, []string{"home_pc"}, nil, &modern.HobbiesComponent{
		PublishedWorks: 3,
		Hobbies:        []modern.HobbyRecord{{Discipline: modern.HobbyFilmmaking, Skill: 80}},
	}, 0, false, nil)
	if creHobby <= creBase || repAfter <= 65 {
		t.Fatalf("expected creator_channel hobby/published bonus (%d > %d) and rep gain (%v > 65)", creHobby, creBase, repAfter)
	}

	// 5. Licensed advisory scales strongly with active license.
	advNoLic, _, _ := setup(modern.SideHustleLicensedAdvisory, nil, nil, nil, 0, false, nil)
	advLic, _, _ := setup(modern.SideHustleLicensedAdvisory, []string{"medical_board_license"}, nil, nil, 0, false, nil)
	if advLic <= advNoLic {
		t.Fatalf("expected licensed_advisory license yield > unlicensed penalty (%d > %d)", advLic, advNoLic)
	}

	// 6. Indie app sideproject compounds after 12 months + Coding hobby + TechWave.
	appNew, _, _ := setup(modern.SideHustleIndieAppSideproject, []string{"home_pc"}, nil, nil, 2, false, nil)
	appMature, pcApp, _ := setup(modern.SideHustleIndieAppSideproject, []string{"home_pc"}, nil, &modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyCoding, Skill: 80}},
	}, 12, true, nil)
	if appMature <= appNew || pcApp.SideHustleMonths != 13 {
		t.Fatalf("expected indie_app mature+coding+techwave bonus (%d > %d) & SideHustleMonths=13 (%d)", appMature, appNew, pcApp.SideHustleMonths)
	}
}
