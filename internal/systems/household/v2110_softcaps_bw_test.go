package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func TestV2110SoftCapsBandwidthConcurrentDegreesAndChildExtrasStress(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(202611, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 500_000_000, "init")
	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.22, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: us.ID, MedianFormalWage: 500_000, RentIndex: 1.0,
	})

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 15, "core:stat:education": 60, "core:stat:reputation": 25},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 20_000_000, "cash")

	pc := modern.PersonComponent{
		AgeYears: 30, CitizenshipCountryID: us.ID, ResidenceCountryID: us.ID, ResidenceCityID: city.ID, TaxResidencyCountryID: us.ID,
		LifestyleTier: modern.LifestyleModest, BandwidthCap: 100,
		ActiveCivilCases: []modern.CivilLawsuit{
			{CaseID: "c1"}, {CaseID: "c2"}, {CaseID: "c3"},
		},
		AngelInvestments: []modern.AngelInvestment{
			{ID: "a1", Status: modern.PrivateWealthStatusActive},
			{ID: "a2", Status: modern.PrivateWealthStatusActive},
			{ID: "a3", Status: modern.PrivateWealthStatusActive},
		},
		LPFundCommitments: []modern.LPFundCommitment{
			{ID: "l1", Status: modern.PrivateWealthStatusActive},
			{ID: "l2", Status: modern.PrivateWealthStatusActive},
			{ID: "l3", Status: modern.PrivateWealthStatusActive},
		},
	}
	pc.SyncEnrolledDegrees([]modern.EnrolledDegree{
		{Tier: modern.DegreeBachelors, MonthsLeft: 13, MajorID: "cs_ict", MinorMajorID: "economics_finance", CountryISO3: "USA"},
		{Tier: modern.DegreeVocational, MonthsLeft: 13, MajorID: "applied_trades", CountryISO3: "USA"},
	})
	pc.SyncSideHustles([]modern.ActiveSideHustleRecord{
		{HustleID: modern.SideHustleGigDelivery},
		{HustleID: modern.SideHustleAcademicTutoring},
	})
	pc.SyncLanguageCourses([]string{modern.LangSpanish, modern.LangFrench})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)

	// 5 dating app matches (>3 adds DatingQueueExcessBW).
	for i := 0; i < 5; i++ {
		m := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: m.ID, Kind: kernel.RelAppMatch, Symmetric: true})
	}
	// 4 pinned opportunities (>2 adds PinnedOpportunitiesExcessBW).
	ws.Opportunities = []kernel.Opportunity{
		{ID: "o1", Pinned: true, ExpiresAt: 50},
		{ID: "o2", Pinned: true, ExpiresAt: 50},
		{ID: "o3", Pinned: true, ExpiresAt: 50},
		{ID: "o4", Pinned: true, ExpiresAt: 50},
	}
	// Minor child with 4 extracurriculars (>2 adds parent coordination stress).
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(child, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 10, ResidenceCountryID: us.ID, ResidenceCityID: city.ID,
		ChildDev: &modern.ChildDevState{
			Extracurriculars: []string{
				modern.ExtraYouthSports, modern.ExtraMusicArts, modern.ExtraDebateModelUN, modern.ExtraRoboticsCoding,
			},
		},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild})

	sys := household.New()
	ws.Clock.Tick = 1
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("household tick 1 (annual exam on concurrent degrees + soft-cap BW): %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	// Concurrent degrees + multi-hustles + 2 langs + dating>3 + opps>2 + angel/LP>4 + civil>2 + child extras must push BW > 100.
	if pcAfter.BandwidthUsed <= 100 {
		t.Fatalf("expected combined v2.11.0 soft-cap BW drivers > 100, got %d", pcAfter.BandwidthUsed)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}
}
