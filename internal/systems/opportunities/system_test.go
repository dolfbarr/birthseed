package opportunities_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/opportunities"
)

func TestOpportunitiesGenerationExpiryAndLowWealthBootstrap(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(21, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "ngn", Symbol: "₦", BaseFX: 1500},
	}, 1, 2, 3)

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "NGA", Currency: "ngn", CPIIndex: 1.0})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: country.ID, MedianFormalWage: 25_000_000})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 25, ResidencyMonths: 12, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
	ws.ActiveActorID = actor.ID
	ws.Focus = kernel.FocusScoutDeals

	sys := opportunities.New()
	if sys.Name() != "opportunities" || sys.Phase() != kernel.PhasePlayer {
		t.Fatal("unexpected opportunities metadata")
	}
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Tick 0: low-wealth unemployed actor must receive a micro_venture opportunity with affordable cost.
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 0: %v", err)
	}
	if len(ws.Opportunities) != 2 {
		t.Fatalf("expected 2 opportunities under FocusScoutDeals, got %d", len(ws.Opportunities))
	}
	if ws.Opportunities[0].Kind != "micro_venture" || ws.Opportunities[0].Price != 0 {
		t.Fatalf("expected sweat-equity micro_venture for 0-cash bootstrap, got %+v", ws.Opportunities[0])
	}

	// Non-quarter tick should neither spawn nor prematurely expire.
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 1: %v", err)
	}
	if len(ws.Opportunities) != 2 {
		t.Fatalf("expected 2 opportunities still active at tick 1, got %d", len(ws.Opportunities))
	}

	// Advance across 40 quarters (10 years) with wealthy employed actor:
	// verify realistic paced spawn rate (~1.4/year, NOT every quarter) AND all adult kinds appear.
	_ = ws.Ledger.Mint(1, actor.ID, "ngn", 900_000_000, "rich")
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 55})
	ws.Focus = kernel.FocusGrindCareer
	ws.Opportunities = nil
	kinds := map[string]bool{}
	spawnedNormal := 0
	for q := 1; q <= 40; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("quarter %d: %v", q, err)
		}
		spawnedNormal += len(ws.Opportunities)
		for _, o := range ws.Opportunities {
			kinds[o.Kind] = true
		}
		ws.Opportunities = nil // clear to measure raw pacing
	}
	if spawnedNormal < 2 || spawnedNormal > 18 {
		t.Fatalf("expected paced normal opportunity count in [2, 18] across 10 years, got %d", spawnedNormal)
	}
	if kinds["job_offer"] {
		t.Fatal("expected zero unsolicited job_offer spam under normal focus without FocusScoutDeals")
	}
	// Also test FocusScoutDeals spawns meaningfully more leads across 28 quarters, including career offers.
	ws.Focus = kernel.FocusScoutDeals
	spawnedScout := 0
	for q := 41; q <= 68; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("scout quarter %d: %v", q, err)
		}
		spawnedScout += len(ws.Opportunities)
		for _, o := range ws.Opportunities {
			kinds[o.Kind] = true
		}
		ws.Opportunities = nil
	}
	if spawnedScout < 8 {
		t.Fatalf("expected FocusScoutDeals to produce >= 8 leads across 7 years, got %d", spawnedScout)
	}
	// High-reputation character under normal focus can still receive rare headhunter referrals.
	ws.Focus = kernel.FocusRecover
	actor.BaseStats["core:stat:reputation"] = 50
	for q := 69; q <= 100; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		_ = sys.Tick(ctx)
		for _, o := range ws.Opportunities {
			kinds[o.Kind] = true
		}
		ws.Opportunities = nil
	}
	for _, want := range []string{"job_offer", "skill_grant", "cultural_exchange", "community_project", "discount_property"} {
		if !kinds[want] {
			t.Fatalf("expected opportunity kind %q to be generated across run, saw %v", want, kinds)
		}
	}

	// Cover age-gated youth paths: age < 10 gets none; age 10-14 enrolled gets school_club; age 15 gets skill_grant; age 16+ gets uni_scholarship.
	ws.Opportunities = nil
	ws.Clock.Tick = 180
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 5, ResidenceCountryID: country.ID, ResidenceCityID: city.ID})
	_ = sys.Tick(ctx)
	if len(ws.Opportunities) != 0 {
		t.Fatalf("expected 0 opportunities for age 5 child, got %d", len(ws.Opportunities))
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 14, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, SchoolStatus: modern.SchoolStatusEnrolled,
	})
	clubFound := false
	for q := 61; q <= 85; q++ {
		ws.Opportunities = nil
		ws.Clock.Tick = kernel.Tick(q * 3)
		_ = sys.Tick(ctx)
		if len(ws.Opportunities) == 1 {
			if ws.Opportunities[0].Kind == "uni_scholarship" {
				t.Fatalf("age 14 child must NEVER receive premature uni_scholarship")
			}
			if ws.Opportunities[0].Kind == "school_club" && ws.Opportunities[0].Price == 0 {
				clubFound = true
				break
			}
		}
	}
	if !clubFound {
		t.Fatalf("expected paced free school_club for age 14 enrolled student across quarters")
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 15, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, SchoolStatus: modern.SchoolStatusEnrolled,
	})
	grantFound := false
	for q := 86; q <= 120; q++ {
		ws.Opportunities = nil
		ws.Clock.Tick = kernel.Tick(q * 3)
		_ = sys.Tick(ctx)
		if len(ws.Opportunities) == 1 && ws.Opportunities[0].Kind == "skill_grant" && ws.Opportunities[0].Price == 0 {
			grantFound = true
			break
		}
	}
	if !grantFound {
		t.Fatalf("expected paced free skill_grant for age 15 teen across quarters")
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 16, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, SchoolStatus: modern.SchoolStatusEnrolled,
	})
	scholFound := false
	for q := 121; q <= 170; q++ {
		ws.Opportunities = nil
		ws.Clock.Tick = kernel.Tick(q * 3)
		_ = sys.Tick(ctx)
		if len(ws.Opportunities) == 1 && ws.Opportunities[0].Kind == "uni_scholarship" {
			scholFound = true
			break
		}
	}
	if !scholFound {
		t.Fatalf("expected uni_scholarship unlocked at age 16+ across quarters")
	}

	// Cover inactive/dead/missing-geo guard branches.
	ws.Clock.Tick = 60
	ws.ActiveActorID = 0
	_ = sys.Tick(ctx)
	ws.ActiveActorID = actor.ID
	actor.Alive = false
	_ = sys.Tick(ctx)
	actor.Alive = true
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{ResidenceCountryID: 9999, ResidenceCityID: 9999})
	_ = sys.Tick(ctx)
}

func TestOpportunitiesCategorizedPoolsAndOutOfSchoolCatchUp(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(606, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: country.ID, MedianFormalWage: 500_000})

	// 1. Out-of-school youth (Age 13) receives a guaranteed free catch-up grant immediately on quarter tick.
	youth := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 15}})
	ws.ActiveActorID = youth.ID
	_ = kernel.SetComponent(youth, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 13, ResidenceCountryID: country.ID, ResidenceCityID: city.ID, SchoolStatus: modern.SchoolStatusNotEnrolled,
	})
	sys := opportunities.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	ws.Clock.Tick = 3
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("youth tick: %v", err)
	}
	if len(ws.Opportunities) != 1 || ws.Opportunities[0].Category != modern.OppCatUniversity || ws.Opportunities[0].Price != 0 {
		t.Fatalf("expected guaranteed free university catch-up grant for out-of-school youth, got %+v", ws.Opportunities)
	}

	// 2. Wealthy high-edu adult scouting over 40 quarters sees all 4 categorized pools & tiered leads.
	ws.Opportunities = nil
	adult := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:education": 70, "core:stat:reputation": 40,
	}})
	ws.ActiveActorID = adult.ID
	ws.Focus = kernel.FocusScoutDeals
	_ = ws.Ledger.Mint(0, adult.ID, "usd", 50_000_000, "wealth")
	_ = kernel.SetComponent(adult, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, ResidencyMonths: 12, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
	})
	_ = kernel.SetComponent(adult, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 99, Rung: 2})

	cats := map[string]int{}
	tiers := map[string]int{}
	for q := 1; q <= 40; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		_ = sys.Tick(ctx)
		for _, o := range ws.Opportunities {
			cats[o.Category]++
			tiers[o.Tier]++
		}
		ws.Opportunities = nil
	}
	for _, c := range []string{modern.OppCatCareer, modern.OppCatUniversity, modern.OppCatBusiness, modern.OppCatLife} {
		if cats[c] == 0 {
			t.Fatalf("expected categorized opportunity pool %q to spawn, got %v", c, cats)
		}
	}
	for _, tier := range []string{modern.OppTierLikely, modern.OppTierStretch, modern.OppTierDream} {
		if tiers[tier] == 0 {
			t.Fatalf("expected tier %q to spawn, got %v", tier, tiers)
		}
	}

	// 3. WithCatalog respects CareerHistory + EarnedDegrees on laid-off senior worker, and NotSeekingJob suppresses career offers!
	sysCat := opportunities.New().WithCatalog(
		[]modern.CareerDef{
			{ID: "retail_associate", SectorID: "consumer", TrackID: "consumer", Branch: modern.BranchCore, Rung: 1, MinEducation: 15},
			{ID: "senior_software_engineer", SectorID: "tech", TrackID: "tech", Branch: modern.BranchIC, Rung: 4, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"cs_ict"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 58},
			{ID: "staff_engineer", SectorID: "tech", TrackID: "tech", Branch: modern.BranchIC, Rung: 5, RequiredDegree: modern.DegreeBachelors, RequiredMajors: []string{"cs_ict"}, MajorGateMode: modern.MajorGateSoft, MinEducation: 66},
		},
		[]modern.FacultyDef{{ID: "cs_ict", FavoredTracks: []string{"tech", "defense"}}},
	)
	_ = kernel.SetComponent(adult, reg, modern.CompCareer, modern.CareerComponent{})
	_ = kernel.SetComponent(adult, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		Degrees:       []string{modern.DegreeBachelors},
		EarnedDegrees: []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "USA"}},
		CareerHistory: []modern.TrackExperience{{TrackID: "tech", SectorID: "tech", TotalMonths: 48, PeakRung: 4, PeakBranch: modern.BranchIC, PeakRungTick: 120}},
	})
	sawSeniorTech := false
	for q := 41; q <= 70; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		ws.Opportunities = nil
		_ = sysCat.Tick(ctx)
		for _, o := range ws.Opportunities {
			if o.CareerDefID == "senior_software_engineer" || o.CareerDefID == "staff_engineer" {
				sawSeniorTech = true
			}
		}
	}
	if !sawSeniorTech {
		t.Fatal("expected WithCatalog opportunities to preserve senior tech offers via CareerHistory after layoff")
	}

	// Setting NotSeekingJob=true must suppress all OppCatCareer offers even under FocusScoutDeals.
	pcOptOut, _, _ := kernel.GetComponent[modern.PersonComponent](adult, reg, modern.CompPerson)
	pcOptOut.NotSeekingJob = true
	_ = kernel.SetComponent(adult, reg, modern.CompPerson, pcOptOut)
	for q := 71; q <= 95; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		ws.Opportunities = nil
		_ = sysCat.Tick(ctx)
		for _, o := range ws.Opportunities {
			if o.Category == modern.OppCatCareer {
				t.Fatalf("expected 0 OppCatCareer opportunities when NotSeekingJob=true, got %+v", o)
			}
		}
	}
}

func TestUniScholarshipSuppressedWhenAlreadyEnrolledOrHoldingVoucher(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(710, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: country.ID, MedianFormalWage: 500_000})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 62}})
	ws.ActiveActorID = actor.ID
	ws.Focus = kernel.FocusUpskill
	sys := opportunities.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// 1. Enrolled student must NEVER spawn uni_scholarship (routes to lab_exchange or skill_grant).
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 20, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		EnrolledDegree: modern.DegreeBachelors, DegreeMonthsLeft: 36,
	})
	sawAlternative := false
	for q := 1; q <= 80; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		ws.Opportunities = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick q=%d: %v", q, err)
		}
		for _, o := range ws.Opportunities {
			if o.Kind == "uni_scholarship" {
				t.Fatalf("already-enrolled student must never spawn uni_scholarship (q=%d): %+v", q, o)
			}
			if o.Kind == "lab_exchange" || o.Kind == "skill_grant" {
				sawAlternative = true
			}
		}
	}
	if !sawAlternative {
		t.Fatal("expected already-enrolled student to receive alternative OppCatUniversity offers (lab_exchange/skill_grant)")
	}

	// 2. Unenrolled actor already holding a ScholarshipVoucherPct > 0 also never spawns duplicate uni_scholarship.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 17, ResidenceCountryID: country.ID, ResidenceCityID: city.ID,
		SchoolStatus: modern.SchoolStatusEnrolled, ScholarshipVoucherPct: 1.0,
	})
	for q := 81; q <= 140; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		ws.Opportunities = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("voucher tick q=%d: %v", q, err)
		}
		for _, o := range ws.Opportunities {
			if o.Kind == "uni_scholarship" {
				t.Fatalf("actor already holding scholarship voucher must not spawn duplicate uni_scholarship (q=%d): %+v", q, o)
			}
		}
	}
}

func TestOpportunitiesEligibilityExpatForeignCityAndPresets(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(915, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.90},
	}, 1, 2, 3)

	usa := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(usa, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0})
	nyc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(nyc, reg, modern.CompCity, modern.CityComponent{CountryID: usa.ID, MedianFormalWage: 500_000})

	deu := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(deu, reg, modern.CompCountry, modern.CountryComponent{ISO3: "DEU", Currency: "eur", CPIIndex: 1.0})
	berlin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(berlin, reg, modern.CompCity, modern.CityComponent{CountryID: deu.ID, MedianFormalWage: 420_000})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:education": 72, "core:stat:reputation": 45,
	}})
	ws.ActiveActorID = actor.ID
	sys := opportunities.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// 1. Incarcerated adult receives 0 opportunities.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 32, ResidencyMonths: 48, ResidenceCountryID: usa.ID, ResidenceCityID: nyc.ID,
		LegalStatus: modern.LegalStatusIncarcerated, IncarceratedUntilTick: 100,
	})
	ws.Clock.Tick = 3
	_ = sys.Tick(ctx)
	if len(ws.Opportunities) != 0 {
		t.Fatalf("expected 0 opportunities while incarcerated, got %+v", ws.Opportunities)
	}

	// 2. Expat posting MUST always select foreign Berlin (CountryID != USA), never home NYC.
	ws.Focus = kernel.FocusScoutDeals
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 50_000_000, "init")
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 32, ResidencyMonths: 48, ResidenceCountryID: usa.ID, ResidenceCityID: nyc.ID,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 99, Rung: 3})
	sawExpat := false
	for q := 2; q <= 90; q++ {
		ws.Opportunities = nil
		ws.Clock.Tick = kernel.Tick(q * 3)
		_ = sys.Tick(ctx)
		for _, o := range ws.Opportunities {
			if o.Kind == "expat_posting" {
				sawExpat = true
				if o.TargetID != berlin.ID || o.TargetID == nyc.ID || o.Resource != "eur" {
					t.Fatalf("expected expat_posting to target foreign city Berlin (%d, eur), got target=%d res=%q", berlin.ID, o.TargetID, o.Resource)
				}
			}
		}
	}
	if !sawExpat {
		t.Fatal("expected expat_posting generated for eligible R3 adult across 90 quarters")
	}

	// 3. Retired adult receives no career, uni_scholarship, or expat opportunities.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 68, ResidencyMonths: 120, ResidenceCountryID: usa.ID, ResidenceCityID: nyc.ID, Retired: true,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{})
	for q := 91; q <= 140; q++ {
		ws.Opportunities = nil
		ws.Clock.Tick = kernel.Tick(q * 3)
		_ = sys.Tick(ctx)
		for _, o := range ws.Opportunities {
			switch o.Kind {
			case "job_offer", "headhunter_pitch", "research_fellowship", "uni_scholarship", "lab_exchange", "micro_venture", "cofounder_pitch", "expat_posting":
				t.Fatalf("retired adult must not receive %q opportunity: %+v", o.Kind, o)
			}
		}
	}
}

func TestOpportunitiesCulturalExchangeTargetsForeignWHVCity(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(707, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "eur", Symbol: "€", BaseFX: 0.92},
		{ID: "aud", Symbol: "A$", BaseFX: 1.52},
	}, 1, 2, 3)

	deu := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(deu, reg, modern.CompCountry, modern.CountryComponent{ISO3: "DEU", Currency: "eur", CPIIndex: 1.0})
	berlin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(berlin, reg, modern.CompCity, modern.CityComponent{CountryID: deu.ID, MedianFormalWage: 400_000})

	aus := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(aus, reg, modern.CompCountry, modern.CountryComponent{ISO3: "AUS", Currency: "aud", CPIIndex: 1.0})
	sydney := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(sydney, reg, modern.CompCity, modern.CityComponent{CountryID: aus.ID, MedianFormalWage: 550_000})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 24, CitizenshipCountryID: deu.ID, ResidenceCountryID: deu.ID, ResidenceCityID: berlin.ID,
	})
	_ = ws.Ledger.Mint(0, actor.ID, "eur", 20_000_000, "cash")
	ws.ActiveActorID = actor.ID
	ws.Focus = kernel.FocusScoutDeals

	sys := opportunities.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	sawAbroadCultural := false
	for q := 1; q <= 60; q++ {
		ws.Opportunities = nil
		ws.Clock.Tick = kernel.Tick(q * 3)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick q=%d: %v", q, err)
		}
		for _, o := range ws.Opportunities {
			if o.Kind == "cultural_exchange" {
				if o.TargetID == sydney.ID && o.Resource == "aud" {
					sawAbroadCultural = true
					break
				}
			}
		}
		if sawAbroadCultural {
			break
		}
	}
	if !sawAbroadCultural {
		t.Fatal("expected cultural_exchange to bind foreign WHV city Sydney with aud resource")
	}

	// Exhausting AUS WHV eligibility (and testing cash-constrained abroad Exchange + <18 guard) falls back cleanly.
	_ = ws.Ledger.Burn(0, actor.ID, "eur", 20_000_000, "spend", true)
	pcLow := pc2OrSelf(reg, actor)
	pcLow.AgeYears = 24
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcLow)
	ws.Opportunities = nil
	ws.Clock.Tick = 183
	_ = sys.Tick(ctx)

	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc2.UsedWorkingHolidays = []string{"AUS"}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc2)
	sawLocalCultural := false
	for q := 62; q <= 140; q++ {
		ws.Opportunities = nil
		ws.Clock.Tick = kernel.Tick(q * 3)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("fallback tick q=%d: %v", q, err)
		}
		for _, o := range ws.Opportunities {
			if o.Kind == "cultural_exchange" {
				if o.TargetID != berlin.ID || o.Resource != "eur" {
					t.Fatalf("expected local eur fallback at berlin (%d) once AUS WHV used, got target=%d res=%q", berlin.ID, o.TargetID, o.Resource)
				}
				sawLocalCultural = true
			}
		}
		if sawLocalCultural {
			break
		}
	}
	if !sawLocalCultural {
		t.Fatal("expected local cultural_exchange fallback after exhausting AUS WHV")
	}

	pc2.UsedWorkingHolidays = nil
	pc2.AgeYears = 17
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc2)
	ws.Opportunities = nil
	ws.Clock.Tick = 450
	_ = sys.Tick(ctx)
}

func TestOpportunitiesV142MNCFootprintExpatAndDomesticBusinessTrip(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(1428, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.92},
		{ID: "sgd", Symbol: "S$", BaseFX: 1.35},
	}, 1, 2, 3)

	usa := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(usa, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0})
	nyc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(nyc, reg, modern.CompCity, modern.CityComponent{CountryID: usa.ID, MedianFormalWage: 650_000})
	aus := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(aus, reg, modern.CompCity, modern.CityComponent{CountryID: usa.ID, MedianFormalWage: 540_000})

	deu := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(deu, reg, modern.CompCountry, modern.CountryComponent{ISO3: "DEU", Currency: "eur", CPIIndex: 1.0})
	ber := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(ber, reg, modern.CompCity, modern.CityComponent{CountryID: deu.ID, MedianFormalWage: 420_000})

	sgp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(sgp, reg, modern.CompCountry, modern.CountryComponent{ISO3: "SGP", Currency: "sgd", CPIIndex: 1.0})
	sgCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(sgCity, reg, modern.CompCity, modern.CityComponent{CountryID: sgp.ID, MedianFormalWage: 580_000})

	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: nyc.ID, SectorID: "tech", MNCGroupID: "mnc:stratos_cloudworks", MNCFootprintISO3s: []string{"USA", "SGP"},
	})

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:education": 80, "core:stat:reputation": 55},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, CitizenshipCountryID: usa.ID, ResidenceCountryID: usa.ID, ResidenceCityID: nyc.ID, ResidencyMonths: 24,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: nyc.ID, EmployerCountryID: usa.ID, Rung: 3, SectorID: "tech",
	})
	ws.ActiveActorID = actor.ID
	ws.Focus = kernel.FocusScoutDeals
	sys := opportunities.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	sawMNCExpat := false
	sawBizTrip := false
	for q := 1; q <= 120; q++ {
		ws.Opportunities = nil
		ws.Clock.Tick = kernel.Tick(q * 3)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("v142 tick q=%d: %v", q, err)
		}
		for _, o := range ws.Opportunities {
			if o.Kind == "expat_posting" {
				sawMNCExpat = true
				if o.TargetID != sgCity.ID {
					t.Fatalf("expected MNC footprint preference to select SGP city (%d), got %d", sgCity.ID, o.TargetID)
				}
			}
			if o.Kind == "business_trip" {
				sawBizTrip = true
				if o.TargetID != aus.ID || o.Resource != "usd" {
					t.Fatalf("expected domestic business_trip to Austin (%d, usd), got target=%d res=%q", aus.ID, o.TargetID, o.Resource)
				}
			}
		}
	}
	if !sawMNCExpat || !sawBizTrip {
		t.Fatalf("expected both MNC expat_posting (%v) and domestic business_trip (%v)", sawMNCExpat, sawBizTrip)
	}

	// Cover single-city fallback in pickDomesticBranchCity & unpromoted MNC footprint fallback in pickMNCExpatCity.
	chi := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(chi, reg, modern.CompCity, modern.CityComponent{CountryID: usa.ID, MedianFormalWage: 580_000})
	_ = chi
	_ = kernel.SetComponent(firm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: ber.ID, SectorID: "tech", MNCGroupID: "mnc:stratos", MNCFootprintISO3s: []string{"ARE"},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, CitizenshipCountryID: deu.ID, ResidenceCountryID: deu.ID, ResidenceCityID: ber.ID, ResidencyMonths: 24,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, EmployerCityID: ber.ID, EmployerCountryID: deu.ID, Rung: 3, SectorID: "tech",
	})
	sawFallbackExpat, sawSingleCityBiz := false, false
	for q := 121; q <= 200; q++ {
		ws.Opportunities = nil
		ws.Clock.Tick = kernel.Tick(q * 3)
		_ = sys.Tick(ctx)
		for _, o := range ws.Opportunities {
			if o.Kind == "expat_posting" && o.TargetID != 0 {
				sawFallbackExpat = true
			}
			if o.Kind == "business_trip" && o.TargetID == ber.ID {
				sawSingleCityBiz = true
			}
		}
		if sawFallbackExpat && sawSingleCityBiz {
			break
		}
	}
	if !sawFallbackExpat || !sawSingleCityBiz {
		t.Fatalf("expected fallback expat (%v) and single-city business_trip (%v)", sawFallbackExpat, sawSingleCityBiz)
	}
}

func pc2OrSelf(reg *kernel.ComponentRegistry, ent *kernel.Entity) modern.PersonComponent {
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](ent, reg, modern.CompPerson)
	return pc
}
