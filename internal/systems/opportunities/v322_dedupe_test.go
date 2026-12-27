package opportunities_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/opportunities"
)

func TestV322QA21CustodyGateAndQA22Deduplication(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(322221, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, InformalEmpRate: 0.25,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: cty.ID, MedianFormalWage: 500_000,
	})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "services", Currency: "usd",
	})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	actor.BaseStats["core:stat:education"] = 80
	actor.BaseStats["core:stat:reputation"] = 70
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 10_000_000, "seed")
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, CareerDefID: "store_manager", TrackID: "retail", SectorID: "services",
		Rung: 2, MonthlySalary: 500_000, Currency: "usd",
	})

	// 1. QA-21: Pretrial detained actor must receive zero opportunities.
	pc := modern.PersonComponent{
		AgeYears:           28,
		ResidenceCountryID: cty.ID,
		ResidenceCityID:    city.ID,
		LegalStatus:        modern.LegalStatusArrested,
		PendingCase:        &modern.LegalCase{DetainedPretrial: true},
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
	sys := opportunities.New().WithCatalog([]modern.CareerDef{
		{ID: "store_manager", NameKey: "k.store_manager", TrackID: "retail", SectorID: "services", Rung: 2, MinEducation: 20},
		{ID: "senior_mgr", NameKey: "k.senior_mgr", TrackID: "retail", SectorID: "services", Rung: 3, MinEducation: 20},
		{ID: "junior_dev", NameKey: "k.junior_dev", TrackID: "tech", SectorID: "services", Rung: 1, MinEducation: 20},
	}, []modern.FacultyDef{
		{ID: "cs_ict", NameKey: "k.cs"},
		{ID: "business_mgmt", NameKey: "k.biz"},
	})
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	ws.Clock.Tick = 3
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick detained: %v", err)
	}
	if len(ws.Opportunities) != 0 {
		t.Fatalf("expected 0 opportunities while detained pretrial, got %d", len(ws.Opportunities))
	}

	// 2. QA-22: Free employed actor must never receive offers for exact held CareerDefID or duplicates.
	pc.LegalStatus = modern.LegalStatusClean
	pc.PendingCase = nil
	pc.JobSearchActive = true
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
	ws.Focus = kernel.FocusGrindCareer
	ws.Opportunities = []kernel.Opportunity{
		{ID: "pre_1", Kind: "job_offer", CareerDefID: "senior_mgr", ExpiresAt: 999},
		{ID: "pre_2", Kind: "micro_venture", TargetID: city.ID, ExpiresAt: 999},
	}
	for q := 1; q <= 60; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		if len(ws.Opportunities) >= 3 {
			ws.Opportunities = ws.Opportunities[:2]
		}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick q=%d: %v", q, err)
		}
		seenCareers := map[string]bool{}
		seenKindTarget := map[string]bool{}
		for _, o := range ws.Opportunities {
			if o.CareerDefID == "store_manager" {
				t.Fatalf("QA-22: received offer for already-held exact role store_manager")
			}
			if o.CareerDefID != "" {
				if seenCareers[o.CareerDefID] {
					t.Fatalf("QA-22: duplicate career offer %q in pending queue", o.CareerDefID)
				}
				seenCareers[o.CareerDefID] = true
			} else {
				k := o.Kind + ":" + string(rune(o.TargetID))
				if seenKindTarget[k] {
					t.Fatalf("QA-22: duplicate non-career offer kind=%q target=%d", o.Kind, o.TargetID)
				}
				seenKindTarget[k] = true
			}
		}
	}
}
