package career_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/career"
)

func TestCareerNetworkInviteLetterPanelSkipAndPromotionRivalV130(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(91302, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 100_000_000, "hh")
	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:unemployment": 0.04,
	}})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.22, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: us.ID, MedianFormalWage: 600_000, Population: 5_000_000,
	})
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: city.ID, SectorID: "tech", Currency: "usd", Headcount: 20,
	})
	_ = ws.Ledger.Mint(0, firm.ID, "usd", 50_000_000, "payroll")

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 90, "core:stat:stress": 15, "core:stat:education": 82, "core:stat:reputation": 35,
	}})
	boss := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(boss, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 44, ResidenceCountryID: us.ID, ResidenceCityID: city.ID})
	mentor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(mentor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 50, ResidenceCountryID: us.ID, ResidenceCityID: city.ID})

	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: mentor.ID, Kind: kernel.RelMentor, Strength: 85,
		Meta: map[string]float64{modern.MetaInfluence: 0.85},
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: boss.ID, Kind: kernel.RelBoss, Strength: 82,
		Meta: map[string]float64{modern.MetaInfluence: 0.80, modern.MetaEmployerID: float64(firm.ID)},
	})

	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 27, ResidenceCountryID: us.ID, ResidenceCityID: city.ID,
		JobSearchActive: true, JobSearchMonthsActive: 5,
		Innate: modern.InnateAttributes{Intellect: 15, Physique: 12, Charisma: 14, Willpower: 14, Luck: 15},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		ActiveLetters: []modern.RecommendationLetter{
			{
				ID: "ltr_career_1", Category: modern.LetterCareer, IssuerID: boss.ID, IssuerKind: kernel.RelBoss,
				IssuerInf: 0.80, OddsLogDelta: 0.45, OfferBumpPct: 5, BypassScreen: true, IssuedAt: 0, ExpiresAt: 24,
			},
		},
	})
	ws.ActiveActorID = actor.ID
	ws.Focus = kernel.FocusGrindCareer

	sys := career.New().WithCatalog([]modern.CareerDef{
		{ID: "software_engineer", NameKey: "modern.career.software_engineer", SectorID: "tech", TrackID: "tech", Rung: 2, WageMult: 1.5, MinEducation: 55, BandwidthCost: 40},
		{ID: "senior_swe", NameKey: "modern.career.senior_swe", SectorID: "tech", TrackID: "tech", Rung: 3, WageMult: 2.2, MinEducation: 65, BandwidthCost: 42, NextICCareerID: "staff_swe", NextMgmtCareerID: "eng_manager"},
		{ID: "staff_swe", NameKey: "modern.career.staff_swe", SectorID: "tech", TrackID: "tech", Rung: 4, Branch: modern.BranchIC, WageMult: 2.8, MinEducation: 70, BandwidthCost: 44},
		{ID: "eng_manager", NameKey: "modern.career.eng_manager", SectorID: "tech", TrackID: "tech", Rung: 4, Branch: modern.BranchManagement, WageMult: 2.9, MinEducation: 70, BandwidthCost: 45},
	}, nil)

	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Step until job search triggers an invite and consumes the career recommendation letter.
	consumed := false
	for tick := kernel.Tick(1); tick <= 12; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("search tick %d: %v", tick, err)
		}
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if pc.ActiveInterview != nil {
			if pc.ActiveInterview.Stage != "panel_queued" || pc.ActiveInterview.ReferredByID != boss.ID || pc.ActiveInterview.OfferBumpPct != 5 {
				t.Fatalf("expected panel_queued with boss referral, got %+v", pc.ActiveInterview)
			}
			soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, reg, modern.CompSocial)
			if len(soc.ActiveLetters) != 0 {
				t.Fatalf("expected consumed career letter removed, remaining=%d", len(soc.ActiveLetters))
			}
			consumed = true
			// Advance 1 tick so panel_queued transitions cleanly to panel interrupt.
			ws.Clock.Tick++
			if err := sys.Tick(ctx); err != nil {
				t.Fatalf("panel tick: %v", err)
			}
			pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
			if pc2.ActiveInterview.Stage != "panel" {
				t.Fatalf("expected panel_queued -> panel transition, got %q", pc2.ActiveInterview.Stage)
			}
			break
		}
	}
	if !consumed {
		t.Fatal("expected job search with high network score and pity to consume career letter within 12 months")
	}

	// Test annual promotion evaluation with rival drag & boss sponsor lift.
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	apc.ActiveInterview = nil
	apc.JobSearchActive = false
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, apc)
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCountryID: us.ID, CareerDefID: "senior_swe", SectorID: "tech", Rung: 3,
		TenureMonths: 23, Performance: 88, Currency: "usd", MonthlySalary: 900_000, BandwidthCost: 42,
	})
	rival := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(rival, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 29})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: rival.ID, Kind: kernel.RelRival, Symmetric: true, Strength: 20, Meta: map[string]float64{modern.MetaRivalry: 65}})

	ws.PendingInterrupts = nil
	ws.Clock.Tick = 24
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("promo tick: %v", err)
	}
}
