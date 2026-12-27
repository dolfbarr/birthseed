package opportunities_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/opportunities"
)

func v450OppWorld(t *testing.T, seed uint64) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	res := []kernel.ResourceDef{
		{ID: "usd", Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0},
		{ID: "aud", Name: "AUD", Symbol: "A$", Kind: "currency", BaseFX: 1.5},
	}
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), res, 1, 2, 3)
	pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "CAN", Currency: "usd", CPIIndex: 1.0, InformalEmpRate: 0.25, ChildLabourRate: 0.01,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: ctry.ID, MedianFormalWage: 400_000,
	})
	// Second domestic city for business_trip & foreign WHV/MNC city (Australia) for cultural_exchange/expat_posting.
	branchCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(branchCity, reg, modern.CompCity, modern.CityComponent{
		CountryID: ctry.ID, MedianFormalWage: 380_000,
	})
	_ = branchCity
	aus := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(aus, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "AUS", Currency: "aud", CPIIndex: 1.0, SanctionRisk: 0.05,
	})
	sydney := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(sydney, reg, modern.CompCity, modern.CityComponent{
		CountryID: aus.ID, MedianFormalWage: 500_000,
	})
	return ws, reg, pool.ID, ctry.ID, city.ID, sydney.ID
}

func TestV450OpportunitiesGuardsAndYouthAndSenior(t *testing.T) {
	t.Parallel()

	sys := opportunities.New()
	if sys.Name() != "opportunities" || sys.Phase() != kernel.PhasePlayer {
		t.Fatalf("unexpected metadata: %s %v", sys.Name(), sys.Phase())
	}

	ws, reg, _, ctryID, cityID, _ := v450OppWorld(t, 11)
	ctx := &kernel.TickContext{State: ws, Components: reg}

	// 1. ActiveActorID == 0 returns cleanly.
	ws.Clock.Tick = 3
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick no actor: %v", err)
	}

	// 2. Dead actor returns cleanly.
	dead := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	ws.ActiveActorID = dead.ID
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick dead actor: %v", err)
	}

	// 3. Actor missing CompPerson returns cleanly.
	noPC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = noPC.ID
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick missing CompPerson: %v", err)
	}

	// 4. Actor with missing city/country, missing CompCity, missing CompCountry returns cleanly.
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 25, ResidenceCityID: 99999, ResidenceCountryID: ctryID})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick missing city: %v", err)
	}
	bareCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 25, ResidenceCityID: bareCity.ID, ResidenceCountryID: ctryID})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick missing CompCity: %v", err)
	}
	bareCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 25, ResidenceCityID: cityID, ResidenceCountryID: bareCtry.ID})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick missing CompCountry: %v", err)
	}

	// 5. Toddler (<6) and incarcerated actor receive zero opportunities.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 4, ResidenceCityID: cityID, ResidenceCountryID: ctryID})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick toddler: %v", err)
	}
	if len(ws.Opportunities) != 0 {
		t.Fatalf("expected 0 opps for toddler, got %d", len(ws.Opportunities))
	}

	// 6. Bankrupt + retired + ResidencyMonths < 6 => allCats empty => returns 0 opportunities even on tick 0.
	ws.Clock.Tick = 0
	ws.Focus = kernel.FocusScoutDeals
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 70, Retired: true, BankruptUntilTick: 24, ResidencyMonths: 2,
		ResidenceCityID: cityID, ResidenceCountryID: ctryID,
	})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick retired+bankrupt: %v", err)
	}
	// May spawn senior_mentorship only probabilistically; adult pool itself yields no business/career/uni/life cards.
	for _, o := range ws.Opportunities {
		if o.Kind != "senior_mentorship" && o.Kind != "board_advisory" {
			t.Fatalf("expected no non-senior opportunity when allCats empty, got %+v", o)
		}
	}
}

func TestV450OpportunitiesAllCategoriesWHVMNCAndCrisisRecovery(t *testing.T) {
	t.Parallel()

	ws, reg, poolID, ctryID, cityID, _ := v450OppWorld(t, 99)
	careers := []modern.CareerDef{
		{ID: "software_engineer", SectorID: "tech", MinEducation: 40, Rung: 1},
		{ID: "staff_engineer", SectorID: "tech", MinEducation: 55, Rung: 2},
		{ID: "vp_engineering", SectorID: "tech", MinEducation: 65, Rung: 4},
	}
	faculties := []modern.FacultyDef{
		{ID: "computer_science"},
	}
	sys := opportunities.New().WithCatalog(careers, faculties)

	// MNC employer with AUS footprint to exercise pickMNCExpatCity.
	mncFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(mncFirm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: cityID, SectorID: "tech", MNCGroupID: "mega_corp", MNCFootprintISO3s: []string{"AUS"},
	})

	// Strong cross-border contact & eligible cofounder contact.
	foreignFriend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 80}})
	_ = kernel.SetComponent(foreignFriend, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: 0, CitizenshipCountryID: ctryID,
	})
	localCofounder := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 78}})
	_ = kernel.SetComponent(localCofounder, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 29, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
	})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:education":  72,
			"core:stat:reputation": 65,
		},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:             25,
		ResidenceCountryID:   ctryID,
		ResidenceCityID:      cityID,
		CitizenshipCountryID: ctryID,
		ResidencyMonths:      12,
		SecondaryCompleted:   true,
		EarnedDegrees:        []modern.EarnedDegree{{MajorID: "humanities_languages"}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID:  mncFirm.ID,
		CareerDefID: "software_engineer",
		SectorID:    "tech",
		Rung:        2,
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: foreignFriend.ID, Kind: kernel.RelColleague, Strength: 80,
		Meta: map[string]float64{"tag:cross_border": 1},
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: localCofounder.ID, Kind: kernel.RelColleague, Strength: 75,
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Transfer(0, poolID, actor.ID, "usd", 10_000_000, "seed:wealth", true)

	seenKinds := make(map[string]int)
	ctx := &kernel.TickContext{State: ws, Components: reg}

	// Phase 1: ScoutDeals across 80 quarters -> exercises career, uni, business (franchise/property/cofounder/micro), life (expat/biz_trip/cultural_exchange WHV/community).
	ws.Focus = kernel.FocusScoutDeals
	for q := 1; q <= 80; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		ws.Opportunities = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Scout tick %d: %v", ws.Clock.Tick, err)
		}
		for _, o := range ws.Opportunities {
			seenKinds[o.Kind]++
			// QA-22 invariant: never offer currently held role.
			if o.CareerDefID == "software_engineer" {
				t.Fatalf("offered currently held role software_engineer: %+v", o)
			}
		}
	}

	// Phase 2: Enrolled uni student with FocusScoutDeals -> hits research_fellowship + uni_scholarship/lab_exchange/skill_grant.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.EnrolledDegree = "bachelor"
	pc.DegreeMonthsLeft = 24
	pc.EarnedDegrees = nil
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
	for q := 81; q <= 120; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		ws.Opportunities = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Enrolled tick %d: %v", ws.Clock.Tick, err)
		}
		for _, o := range ws.Opportunities {
			seenKinds[o.Kind]++
		}
	}

	// Phase 3: Normal focus + rareReferral + HousingEmergency crisis recovery multiplier + cash == 0 zero-cost cultural_exchange & WHV cost clamp.
	ws.Focus = kernel.FocusGrindCareer
	pc.EnrolledDegree = ""
	pc.DegreeMonthsLeft = 0
	pc.HousingMode = modern.HousingEmergency
	pc.ResidencyMonths = 2
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
	bal := ws.Ledger.Balance(actor.ID, "usd")
	_ = ws.Ledger.Transfer(360, actor.ID, poolID, "usd", bal, "drain:cash", false)
	for q := 121; q <= 170; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		ws.Opportunities = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Emergency tick %d: %v", ws.Clock.Tick, err)
		}
		for _, o := range ws.Opportunities {
			seenKinds[o.Kind]++
			if o.Price > 0 {
				t.Fatalf("zero-cash actor should not get priced opp %s with price=%d", o.Kind, o.Price)
			}
		}
	}

	// Phase 4: Test no-careers fallback & single-city pickDomesticBranchCity & duplicate career/non-career filtering.
	sysEmpty := opportunities.New()
	ws.Focus = kernel.FocusScoutDeals
	ws.Opportunities = []kernel.Opportunity{
		{ID: "pre1", Kind: "community_project", Category: modern.OppCatLife, TargetID: cityID, ExpiresAt: 999},
	}
	for q := 171; q <= 190; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		if err := sysEmpty.Tick(ctx); err != nil {
			t.Fatalf("Empty catalog tick %d: %v", ws.Clock.Tick, err)
		}
		ws.Opportunities = ws.Opportunities[:1]
	}

	for _, mustSee := range []string{"expat_posting", "business_trip", "cultural_exchange", "research_fellowship", "franchise_buyout", "discount_property"} {
		if seenKinds[mustSee] == 0 {
			t.Errorf("expected to generate opportunity kind %q across sweep; seen=%v", mustSee, seenKinds)
		}
	}
}

func TestV450OpportunitiesFallbacksDedupAndHelperGuards(t *testing.T) {
	t.Parallel()

	ws, reg, poolID, ctryID, cityID, _ := v450OppWorld(t, 404)
	ctx := &kernel.TickContext{State: ws, Components: reg}

	// Add dead city, bare city, dead country, and high-sanction country to exercise WHV/MNC/branch helper guards.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	deadCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: false})
	deadCtryCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(deadCtryCity, reg, modern.CompCity, modern.CityComponent{CountryID: deadCtry.ID})
	sancCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(sancCtry, reg, modern.CompCountry, modern.CountryComponent{ISO3: "PRK", Currency: "usd", SanctionRisk: 0.90})
	sancCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(sancCity, reg, modern.CompCity, modern.CityComponent{CountryID: sancCtry.ID})

	// Foreign contact without cross_border tag (only ResidenceCountryID != home) + dead contact for hasStrongCrossBorderContact.
	deadContact := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	foreignContact := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(foreignContact, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: sancCtry.ID})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:education": 40, "core:stat:reputation": 10},
	})
	ws.ActiveActorID = actor.ID
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadContact.ID, Kind: kernel.RelFriend, Strength: 90})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: foreignContact.ID, Kind: kernel.RelFriend, Strength: 90})

	// 1. QA-22 duplicate CareerDefID (currently held & already pending) + duplicate non-career Kind/TargetID.
	singleCareerSys := opportunities.New().WithCatalog([]modern.CareerDef{
		{ID: "only_role", SectorID: "tech", MinEducation: 10, Rung: 1},
	}, nil)
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
		ResidencyMonths: 12,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 1, CareerDefID: "only_role", Rung: 1})
	ws.Focus = kernel.FocusScoutDeals
	for q := 1; q <= 25; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		ws.Opportunities = []kernel.Opportunity{
			{ID: "dup_c", Kind: "job_offer", Category: modern.OppCatCareer, CareerDefID: "only_role", ExpiresAt: 999},
			{ID: "dup_l", Kind: "community_project", Category: modern.OppCatLife, TargetID: cityID, ExpiresAt: 999},
		}
		if err := singleCareerSys.Tick(ctx); err != nil {
			t.Fatalf("QA-22 dedup tick: %v", err)
		}
		for _, o := range ws.Opportunities[2:] {
			if o.CareerDefID == "only_role" {
				t.Fatalf("duplicate CareerDefID leaked: %+v", o)
			}
			if o.Kind == "community_project" && o.TargetID == cityID {
				t.Fatalf("duplicate non-career opportunity leaked: %+v", o)
			}
		}
	}

	// 2. Empty career catalog + non-academic actor -> career branch returns false cleanly;
	// also test high ChildLabourRate (>0.38 clamp), low InformalEmpRate (<0.08 clamp), high InformalEmpRate (>0.42 clamp),
	// and business fallback branches (franchise-only, cofounder-only, micro-only).
	emptySys := opportunities.New()
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(ctryID), reg, modern.CompCountry)
	for _, cfg := range []struct {
		childLab float64
		informal float64
		cash     kernel.Amount
		retired  bool
		edu      float64
		resMo    int
		age      int
	}{
		{0.60, 0.0, 100, false, 80, 12, 30},      // ChildLabourRate > 0.38 clamp; edu > 75 disables skill_grant -> lab_exchange
		{0.0, 0.001, 2_200_000, true, 40, 2, 62}, // InformalEmpRate < 0.08 clamp; retired+5x wage -> franchise-only business fallback
		{0.0, 2.0, 500_000, false, 50, 2, 30},    // InformalEmpRate > 0.42 clamp; cofounder fallback without franchise/property
		{0.0, 0.0, 50_000, false, 40, 2, 30},     // low cash (>0, <cultCost), ResidencyMonths < 6 -> life expat/bizTrip fallback & micro fallback
		{0.0, 0.0, 50_000, false, 40, 12, 50},    // canSkillGrant only (age 50, no degrees, edu 40), canCommunity only (cash<cultCost)
	} {
		cc.ChildLabourRate = cfg.childLab
		cc.InformalEmpRate = cfg.informal
		_ = kernel.SetComponent(ws.Entities.Get(ctryID), reg, modern.CompCountry, cc)
		curBal := ws.Ledger.Balance(actor.ID, "usd")
		if curBal > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, poolID, "usd", curBal, "reset", true)
		}
		if cfg.cash > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, poolID, actor.ID, "usd", cfg.cash, "seed", true)
		}
		actor.BaseStats["core:stat:education"] = cfg.edu
		var degs []modern.EarnedDegree
		if cfg.edu >= 75 {
			degs = []modern.EarnedDegree{{MajorID: "computer_science"}}
		}
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: cfg.age, Retired: cfg.retired, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
			CitizenshipCountryID: ctryID, ResidencyMonths: cfg.resMo, EarnedDegrees: degs,
		})
		for q := 1; q <= 25; q++ {
			ws.Clock.Tick += 3
			ws.Opportunities = nil
			if err := emptySys.Tick(ctx); err != nil {
				t.Fatalf("Fallback sweep tick: %v", err)
			}
		}
	}

	// 3. Single-city domestic country exercises pickDomesticBranchCity currentCityID fallback.
	wsSingle, regS, _, ctryS, cityS, _ := v450OppWorld(t, 707)
	// Kill second domestic city so only cityS remains in ctryS.
	for _, cid := range wsSingle.Entities.ByKind(kernel.KindCity) {
		if cid != cityS {
			if ci, ok, _ := kernel.GetComponent[modern.CityComponent](wsSingle.Entities.Get(cid), regS, modern.CompCity); ok && ci.CountryID == ctryS {
				wsSingle.Entities.Get(cid).Alive = false
			}
		}
	}
	aS := wsSingle.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 40}})
	wsSingle.ActiveActorID = aS.ID
	_ = kernel.SetComponent(aS, regS, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: ctryS, ResidenceCityID: cityS, CitizenshipCountryID: ctryS,
	})
	_ = kernel.SetComponent(aS, regS, modern.CompCareer, modern.CareerComponent{EmployerID: 1, Rung: 1})
	wsSingle.Clock.Tick = 3
	wsSingle.Focus = kernel.FocusScoutDeals
	if err := opportunities.New().Tick(&kernel.TickContext{State: wsSingle, Components: regS}); err != nil {
		t.Fatalf("Single-city tick: %v", err)
	}
}

func TestV450OpportunitiesIsolatedCategoryFallbacksAndDedup(t *testing.T) {
	t.Parallel()

	ws, reg, poolID, ctryID, cityID, _ := v450OppWorld(t, 909)
	ctx := &kernel.TickContext{State: ws, Components: reg}
	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:education": 52, "core:stat:reputation": 10},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Transfer(0, poolID, actor.ID, "usd", 1_000, "small_cash", true)

	// 1. Isolate OppCatCareer ONLY (Bankrupt disables Business, Age 60 disables Uni, ResidencyMonths=0 + small cash disables Life).
	// Verify held CareerDefID skip, pending duplicate CareerDefID skip (with empty Category), and empty-catalog returns false.
	singleSys := opportunities.New().WithCatalog([]modern.CareerDef{
		{ID: "only_role", SectorID: "tech", MinEducation: 10, Rung: 1},
	}, nil)
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 63, ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
		BankruptUntilTick: 9999, ResidencyMonths: 0,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 1, CareerDefID: "only_role", Rung: 1})
	ws.Focus = kernel.FocusScoutDeals
	for q := 1; q <= 20; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		ws.Opportunities = nil
		if err := singleSys.Tick(ctx); err != nil {
			t.Fatalf("Held role skip tick: %v", err)
		}
		if len(ws.Opportunities) != 0 {
			t.Fatalf("expected 0 offers when only catalog role is already held, got %+v", ws.Opportunities)
		}
	}

	// Actor NOT holding only_role, but only_role already pending with Category == "" (triggers usedCats fallback & CareerDefID dup).
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{})
	for q := 21; q <= 40; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		ws.Opportunities = []kernel.Opportunity{
			{ID: "pre_role", Kind: "job_offer", CareerDefID: "only_role", ExpiresAt: 9999},
		}
		if err := singleSys.Tick(ctx); err != nil {
			t.Fatalf("Pending role dup tick: %v", err)
		}
		if len(ws.Opportunities) != 1 {
			t.Fatalf("expected duplicate CareerDefID rejected, got %+v", ws.Opportunities)
		}
	}

	// Empty career catalog + JobSearchTargetTrack forces PickCareerForOpportunity=="" to exercise all no-role fallbacks
	// for both non-academic (returns false) and academic (falls back to research_fellowship) actors.
	emptySys := opportunities.New()
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 63, ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
		BankruptUntilTick: 9999, ResidencyMonths: 0, JobSearchTargetTrack: "nonexistent_track",
	})
	actor.BaseStats["core:stat:education"] = 40
	for q := 41; q <= 70; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		ws.Opportunities = nil
		if err := emptySys.Tick(ctx); err != nil {
			t.Fatalf("Unmatched track non-academic tick: %v", err)
		}
		if len(ws.Opportunities) != 0 {
			t.Fatalf("expected 0 offers with unmatched targetTrack & non-academic actor, got %+v", ws.Opportunities)
		}
	}
	// Academic actor with unmatched targetTrack falls back to research_fellowship.
	actor.BaseStats["core:stat:education"] = 75
	sawFallbackFellowship := false
	for q := 71; q <= 95; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		ws.Opportunities = nil
		if err := emptySys.Tick(ctx); err != nil {
			t.Fatalf("Unmatched track academic tick: %v", err)
		}
		for _, o := range ws.Opportunities {
			if o.Kind == "research_fellowship" {
				sawFallbackFellowship = true
			}
		}
	}
	if !sawFallbackFellowship {
		t.Fatal("expected academic actor to fall back to research_fellowship when PickCareerForOpportunity returns empty")
	}
	actor.BaseStats["core:stat:education"] = 52

	// 2. Isolate OppCatLife ONLY (Retired + Bankrupt + ResidencyMonths=12 -> only community_project eligible) -> triggers non-career dup.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 68, Retired: true, ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
		BankruptUntilTick: 9999, ResidencyMonths: 12,
	})
	for q := 71; q <= 90; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		ws.Opportunities = []kernel.Opportunity{
			{ID: "pre_comm", Kind: "community_project", TargetID: cityID, ExpiresAt: 9999},
		}
		if err := emptySys.Tick(ctx); err != nil {
			t.Fatalf("Non-career dup tick: %v", err)
		}
		for _, o := range ws.Opportunities[1:] {
			if o.Kind == "community_project" && o.TargetID == cityID {
				t.Fatalf("duplicate community_project leaked: %+v", o)
			}
		}
	}

	// 3. Isolate OppCatUniversity ONLY:
	// (a) canSkillGrant only (Age 45, edu 50, no degrees) -> hits fallback case canSkillGrant when roll >= 0.45.
	// (b) canLabExchange only (Age 45, edu 80, earned degree) -> hits case canLabExchange with cost > cash clamp.
	// (c) canUniScholarship (Age 22, SecondaryCompleted, no degrees, edu 50, low cash) -> hits uni_scholarship with cost > cash clamp.
	for _, cfg := range []struct {
		age    int
		edu    float64
		sec    bool
		hasDeg bool
	}{
		{45, 50, false, false},
		{45, 80, false, true},
		{22, 50, true, false},
	} {
		actor.BaseStats["core:stat:education"] = cfg.edu
		var degs []modern.EarnedDegree
		if cfg.hasDeg {
			degs = []modern.EarnedDegree{{MajorID: "computer_science"}}
		}
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: cfg.age, NotSeekingJob: true, SecondaryCompleted: cfg.sec,
			ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
			BankruptUntilTick: 9999, ResidencyMonths: 0, EarnedDegrees: degs,
		})
		for q := 91; q <= 120; q++ {
			ws.Clock.Tick += 3
			ws.Opportunities = nil
			if err := emptySys.Tick(ctx); err != nil {
				t.Fatalf("Uni isolation (age=%d edu=%.0f) tick: %v", cfg.age, cfg.edu, err)
			}
		}
	}

	// 3b. Exercise pickMNCExpatCity with dead/bare cities and WHV FX fallback (zero FXRates).
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	mncF := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(mncF, reg, modern.CompFirm, modern.FirmComponent{CityID: cityID, MNCGroupID: "g1", MNCFootprintISO3s: []string{"AUS"}})
	ws.Ledger.FXRates["usd"] = 0
	ws.Ledger.FXRates["aud"] = 0
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: mncF.ID, Rung: 2})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 24, NotSeekingJob: true, ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
		BankruptUntilTick: 9999, ResidencyMonths: 0,
	})
	for q := 1; q <= 15; q++ {
		ws.Clock.Tick += 3
		ws.Opportunities = nil
		if err := emptySys.Tick(ctx); err != nil {
			t.Fatalf("MNC/WHV FX fallback tick: %v", err)
		}
	}
	ws.Ledger.FXRates["usd"] = 1.0
	ws.Ledger.FXRates["aud"] = 1.5
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{})

	// 4. Cofounder contact selection guards (weak edge <35, dead contact, minor <18, valid adult contact).
	weakC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	deadC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	minorC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(minorC, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 15})
	adultC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(adultC, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: weakC.ID, Kind: kernel.RelFriend, Strength: 20})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadC.ID, Kind: kernel.RelFriend, Strength: 80})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: minorC.ID, Kind: kernel.RelFriend, Strength: 85})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: adultC.ID, Kind: kernel.RelFriend, Strength: 70})

	_ = ws.Ledger.Transfer(ws.Clock.Tick, poolID, actor.ID, "usd", 500_000, "cofounder_cash", true)
	actor.BaseStats["core:stat:education"] = 50
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 45, NotSeekingJob: true, ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
		ResidencyMonths: 0,
	})
	sawCofounder := false
	for q := 1; q <= 40; q++ {
		ws.Clock.Tick += 3
		ws.Opportunities = nil
		if err := emptySys.Tick(ctx); err != nil {
			t.Fatalf("Cofounder tick: %v", err)
		}
		for _, o := range ws.Opportunities {
			if o.Kind == "cofounder_pitch" {
				sawCofounder = true
				if o.TargetID != adultC.ID {
					t.Fatalf("expected adult eligible cofounder %d, got %d", adultC.ID, o.TargetID)
				}
			}
		}
	}
	if !sawCofounder {
		t.Fatal("expected cofounder_pitch generated with adult contact")
	}
}
