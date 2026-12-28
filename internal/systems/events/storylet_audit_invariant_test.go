package events

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func newAuditEventsFixture(t *testing.T) (*kernel.WorldState, *kernel.ComponentRegistry, *kernel.Entity, kernel.EntityID, kernel.EntityID) {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(48201, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: kernel.ReserveCurrency, GDPPerCapitaUSD: 70_000, Region: "north_america",
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true, DefID: "world:city:usa_miami"})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: cty.ID, Latitude: 42.0, CoastalTsunamiRisk: true,
	})
	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{
			statHealth: 85, statStress: 20, statEducation: 65, statReputation: 40,
		},
	})
	ws.ActiveActorID = actor.ID
	return ws, reg, actor, cty.ID, city.ID
}

func TestV482StoryletEvaluatorMutualExclusionConscriptionAndTags(t *testing.T) {
	t.Parallel()
	ws, reg, actor, ctyID, cityID := newAuditEventsFixture(t)
	ws.Clock.Tick = 10 // month 11 (autumn frost in northern hemisphere lat 42)
	ctx := &kernel.TickContext{State: ws, Components: reg}

	// 1. Age-17 university student MUST have enrolledSchool=false and enrolledDegree=true.
	pc := modern.PersonComponent{
		AgeYears:           17,
		ResidenceCountryID: ctyID,
		ResidenceCityID:    cityID,
		SchoolStatus:       modern.SchoolStatusEnrolled,
		EnrolledDegree:     modern.DegreeBachelors,
		DegreeMonthsLeft:   48,
		EnrolledDegrees: []modern.EnrolledDegree{
			{Tier: modern.DegreeBachelors, MonthsLeft: 48, TotalMonths: 48, StudyMode: modern.StudyModeFullTime},
		},
		HousingMode: modern.HousingEmergency,
		IdolCareer:  &modern.IdolCareerState{Active: true, Stage: modern.IdolStageTrainee},
		Conscription: modern.ConscriptionState{
			Status:     modern.ConscriptionStatusActive,
			MonthsLeft: 12,
		},
	}
	// Attach a disabled school-aged minor child, a living multiple-birth sibling, and an active moneylender contract.
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(child, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:     9,
		SchoolStatus: modern.SchoolStatusEnrolled,
		Disability:   &modern.DisabilityProfile{Autism: true},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 80})

	twin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	pc.MultipleBirthGroupID = 77
	_ = kernel.SetComponent(twin, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:             17,
		MultipleBirthGroupID: 77,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: twin.ID, Kind: kernel.RelSibling, Symmetric: true, Strength: 80})

	ws.Contracts.Add(kernel.Contract{
		Kind: "moneylender", Active: true, Payer: actor.ID, Payee: ctyID, Resource: kernel.ReserveCurrency,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyBasketball, Active: true, Skill: 50},
			{Discipline: modern.HobbyFilmmaking, Active: true, Skill: 45},
			{Discipline: modern.HobbyMusic, Active: true, Skill: 40},
		},
	})

	ec := buildEvalCtx(ctx, actor, pc, 20, 85, 100_000)
	if ec.enrolledSchool {
		t.Fatal("expected enrolledSchool=false when enrolled in university degree at age 17")
	}
	if !ec.enrolledDegree {
		t.Fatal("expected enrolledDegree=true")
	}
	if !ec.conscripted {
		t.Fatal("expected conscripted=true during full-time conscription")
	}
	if !ec.isMultipleBirth {
		t.Fatal("expected isMultipleBirth=true with living twin")
	}
	for _, wantTag := range []string{
		"has_disabled_minor_child",
		"has_enrolled_minor_child",
		"has_moneylender_debt",
		"has_living_multiple_sibling",
		"housing_emergency",
		"has_idol_career",
		"is_coastal_city",
		"enrolled_campus_degree",
		"season_autumn_frost",
		"has_sports_interest",
		"has_creative_studio",
		"has_music_or_symphony",
	} {
		if !ec.actorTags[wantTag] {
			t.Errorf("expected derived tag %q to be emitted in evalCtx", wantTag)
		}
	}

	// Civilian storylet MUST NOT match while conscripted; AllowConscripted/RequireConscripted MUST match.
	civ := modern.StoryletDef{ID: "civ_test", MinAge: 16, MaxAge: 30}
	if matchesStorylet(civ, ec) {
		t.Fatal("expected civilian storylet blocked during full-time conscription")
	}
	mil := modern.StoryletDef{ID: "mil_test", MinAge: 16, MaxAge: 30, RequireConscripted: true}
	if !matchesStorylet(mil, ec) {
		t.Fatal("expected RequireConscripted storylet to match during full-time conscription")
	}
	allowed := modern.StoryletDef{ID: "allow_test", MinAge: 16, MaxAge: 30, AllowConscripted: true}
	if !matchesStorylet(allowed, ec) {
		t.Fatal("expected AllowConscripted storylet to match during full-time conscription")
	}

	// Kill the twin -> RequireMultipleBirth MUST stop matching.
	twin.Alive = false
	ecDeadTwin := buildEvalCtx(ctx, actor, pc, 20, 85, 100_000)
	if ecDeadTwin.isMultipleBirth || ecDeadTwin.actorTags["has_living_multiple_sibling"] {
		t.Fatal("expected dead twin to clear isMultipleBirth and has_living_multiple_sibling")
	}
	// Open University degree -> enrolled_campus_degree must be false.
	pc.EnrolledDegrees = []modern.EnrolledDegree{
		{Tier: modern.DegreeBachelors, MonthsLeft: 48, TotalMonths: 48, StudyMode: modern.StudyModeOpenUniversity},
	}
	ecOpen := buildEvalCtx(ctx, actor, pc, 20, 85, 100_000)
	if ecOpen.actorTags["enrolled_campus_degree"] {
		t.Fatal("expected Open University degree NOT to emit enrolled_campus_degree")
	}
}

func TestV482ReligiousFamilyAliasesAndDelayedChainRevalidation(t *testing.T) {
	t.Parallel()
	cases := []struct {
		req   string
		actor string
		want  bool
	}{
		{"islam", string(modern.ReligionSunniIslam), true},
		{"islam", string(modern.ReligionShiaIslam), true},
		{"christian", string(modern.ReligionCatholic), true},
		{"christian", string(modern.ReligionProtestant), true},
		{"christian", string(modern.ReligionOrthodox), true},
		{"judaism", string(modern.ReligionJewish), true},
		{"buddhism", string(modern.ReligionBuddhist), true},
		{"hinduism", string(modern.ReligionHindu), true},
		{"islam", string(modern.ReligionCatholic), false},
		{"judaism", string(modern.ReligionUnaffiliated), false},
	}
	for _, tc := range cases {
		if got := matchesReligionReq(tc.req, tc.actor); got != tc.want {
			t.Errorf("matchesReligionReq(%q, %q) = %v, want %v", tc.req, tc.actor, got, tc.want)
		}
	}

	// Delayed chain re-validation MUST drop stale chains when prerequisites become invalid (e.g., incarcerated).
	ws, reg, actor, ctyID, cityID := newAuditEventsFixture(t)
	ws.Clock.Tick = 5
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           17,
		ResidenceCountryID: ctyID,
		ResidenceCityID:    cityID,
		LegalStatus:        modern.LegalStatusIncarcerated,
		SchoolStatus:       modern.SchoolStatusCompleted,
		EnrolledDegree:     modern.DegreeBachelors,
		DegreeMonthsLeft:   36,
		PendingStoryletChains: []modern.ScheduledStoryletChain{
			{StoryletID: "stale_school_chain", TriggerTick: 5},
		},
	})
	sys := New([]modern.StoryletDef{
		{
			ID: "stale_school_chain", TitleKey: "t", BodyKey: "b", Category: "social",
			Critical: true, ManualTrigger: true, RequireEnrolledSchool: true, MinAge: 14, MaxAge: 17, Weight: 1.0,
			Choices: []modern.StoryletChoiceDef{{ID: "ok", LabelKey: "c"}},
		},
	})
	if err := sys.Tick(&kernel.TickContext{State: ws, Components: reg}); err != nil {
		t.Fatalf("Tick failed: %v", err)
	}
	if len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected stale delayed chain to be dropped, got interrupts: %+v", ws.PendingInterrupts)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if len(pcAfter.PendingStoryletChains) != 0 {
		t.Fatalf("expected stale chain pruned from PendingStoryletChains, got %+v", pcAfter.PendingStoryletChains)
	}
}
