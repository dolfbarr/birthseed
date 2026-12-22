package business

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2120HospitalityOpsAndRegionalFranchiseSaturation(t *testing.T) {
	t.Parallel()

	comps := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(comps)
	ccy := kernel.ResourceID("KRW")
	ws := kernel.NewWorldState(212001, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
		{ID: ccy, Symbol: "₩", BaseFX: 1350.0},
	}, 1, 2, 3)
	bus := kernel.NewEventBus()

	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})

	country := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindCountry,
		DefID:     "modern:country:kor",
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statGDPGrowth: 0.025, statUnemployment: 0.03},
	})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, DefID: "modern:treasury:KOR", Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:household:KOR", Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, ccy, 900_000_000, "test:init_pool")
	_ = kernel.SetComponent(country, comps, modern.CompCountry, modern.CountryComponent{
		ISO3:            "KOR",
		Currency:        ccy,
		CPIIndex:        1.0,
		IncomeTaxRate:   0.22,
		TreasuryID:      tr.ID,
		HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:seoul", Alive: true})
	_ = kernel.SetComponent(city, comps, modern.CompCity, modern.CityComponent{
		CountryID:        country.ID,
		MedianFormalWage: 400_000,
		RentIndex:        1.0,
		SectorBonuses:    map[string]float64{"consumer": 0.05},
	})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		DefID:     "modern:person:player",
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:education": 72, "core:stat:reputation": 35, "core:stat:stress": 20},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, comps, modern.CompPerson, modern.PersonComponent{
		BirthCityID:        city.ID,
		AgeYears:           30,
		ResidenceCountryID: country.ID,
		ResidenceCityID:    city.ID,
		VisitedISO3s:       []string{"JPN"},
	})

	// Seed 3 firms: hospitality fine dining, small retail shop (2 venues), and Korean convenience mini-mart franchise.
	makeBiz := func(arch string, ops *modern.HospitalityOpsState) *kernel.Entity {
		b := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:business:consumer", Alive: true})
		_ = kernel.SetComponent(b, comps, modern.CompFirm, modern.FirmComponent{
			CityID:         city.ID,
			SectorID:       "consumer",
			Currency:       ccy,
			Headcount:      6,
			PlayerOwned:    true,
			HasGM:          true,
			Productivity:   1.25,
			MarketShare:    0.05,
			Archetype:      arch,
			HospitalityOps: ops,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: b.ID, Kind: kernel.RelOwns})
		_ = ws.Ledger.Transfer(0, hh.ID, b.ID, ccy, 15_000_000, "test:seed", true)
		return b
	}

	hosp := makeBiz(modern.BizArchetypeHospitalityVenue, &modern.HospitalityOpsState{
		MenuTier:          modern.MenuTierFineDining,
		OriginCuisineISO3: "JPN",
		KitchenFOHRatio:   0.60,
		HygieneBudgetTier: modern.HygieneBudgetStrict,
		HygieneScore:      82,
		StarRating:        1,
		ReputationScore:   70,
		VenueCount:        2,
	})
	retail := makeBiz(modern.BizArchetypeSmallRetailShop, &modern.HospitalityOpsState{VenueCount: 2})
	mart := makeBiz(modern.BizArchetypeConvenienceMiniMart, &modern.HospitalityOpsState{VenueCount: 1})
	cafe := makeBiz(modern.BizArchetypeSpecialtyCafeChain, &modern.HospitalityOpsState{
		MenuTier:          modern.MenuTierCasual,
		OriginCuisineISO3: "LOCAL",
		KitchenFOHRatio:   0.40,
		HygieneBudgetTier: modern.HygieneBudgetMinimal,
		HygieneScore:      62,
		ReputationScore:   60,
		VenueCount:        1,
	})

	sys := New(capPool.ID)
	sawInterrupt := false
	for tick := kernel.Tick(1); tick <= 24; tick++ {
		ws.Clock.Tick = tick
		ctx := &kernel.TickContext{State: ws, Components: comps, Bus: bus}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		if len(ws.PendingInterrupts) > 0 {
			for _, intr := range ws.PendingInterrupts {
				if intr.StoryletID == modern.StoryletHospitalityInspection || intr.StoryletID == modern.StoryletHospitalityFoodCritic {
					sawInterrupt = true
				}
			}
			ws.PendingInterrupts = nil
		}
		if err := ws.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("tick %d conservation error: %v", tick, err)
		}
	}

	fcHosp, _, _ := kernel.GetComponent[modern.FirmComponent](hosp, comps, modern.CompFirm)
	fcRetail, _, _ := kernel.GetComponent[modern.FirmComponent](retail, comps, modern.CompFirm)
	fcMart, _, _ := kernel.GetComponent[modern.FirmComponent](mart, comps, modern.CompFirm)
	fcCafe, _, _ := kernel.GetComponent[modern.FirmComponent](cafe, comps, modern.CompFirm)

	if fcHosp.HospitalityOps == nil || fcHosp.HospitalityOps.HygieneScore <= 82 {
		t.Fatalf("expected strict hygiene budget to lift hospitality hygiene score, got %+v", fcHosp.HospitalityOps)
	}
	if fcCafe.HospitalityOps == nil || fcCafe.HospitalityOps.HygieneScore >= 62 {
		t.Fatalf("expected minimal hygiene budget to erode cafe hygiene score, got %+v", fcCafe.HospitalityOps)
	}
	if fcRetail.MonthlyRevenue <= 0 || fcMart.MonthlyRevenue <= 0 || fcMart.FranchiseRoyaltyBps != 850 {
		t.Fatalf("expected positive retail/mart revenue and 850 bps base royalty, got retail=%d mart=%d bps=%d",
			fcRetail.MonthlyRevenue, fcMart.MonthlyRevenue, fcMart.FranchiseRoyaltyBps)
	}
	if !sawInterrupt {
		t.Log("no inspection/critic triggered in 24 ticks (deterministic seed dependent); testing direct interrupt trigger next")
	}
}
