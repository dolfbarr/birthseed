package modern_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestBucketListSelectionAndProgressEvaluators(t *testing.T) {
	t.Parallel()

	cat := modern.BucketGoalCatalog()
	if len(cat) != 16 {
		t.Fatalf("expected 16 canonical bucket list goals, got %d", len(cat))
	}
	if len(modern.AllBucketCategories()) != 4 {
		t.Fatalf("expected 4 bucket list categories")
	}

	amb := modern.PersonComponent{
		Innate: modern.InnateAttributes{Willpower: 15, Intellect: 12, Charisma: 10, Physique: 10, Luck: 14},
		Traits: []string{"ambitious", "risk_taker"},
	}
	defaults := modern.DefaultBucketListForPerson(amb, 12)
	if len(defaults) != modern.BucketListMinSelection {
		t.Fatalf("expected %d default bucket goals, got %d", modern.BucketListMinSelection, len(defaults))
	}
	if defaults[0].GoalID != "reach_executive" || defaults[1].GoalID != "found_profitable_firm" {
		t.Fatalf("unexpected trait-aligned bucket defaults: %+v", defaults)
	}
	if r := modern.BucketFulfillmentRating(0, 3); r != "unfulfilled" {
		t.Fatalf("expected unfulfilled, got %q", r)
	}
	if r := modern.BucketFulfillmentRating(2, 3); r != "partial" {
		t.Fatalf("expected partial, got %q", r)
	}
	if r := modern.BucketFulfillmentRating(3, 3); r != "fulfilled" {
		t.Fatalf("expected fulfilled, got %q", r)
	}
	if r := modern.BucketFulfillmentRating(5, 5); r != "legendary" {
		t.Fatalf("expected legendary, got %q", r)
	}

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(21301, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 85})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 90})

	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{
		IsPrimary: true, Currency: "usd", CurrentValue: 110_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})

	heirItem := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(heirItem, reg, modern.CompItem, modern.ItemComponent{
		DefID: "watch", Surface: string(kernel.SurfaceStore), IsHeirloom: true, HeirloomGenCount: 2, Currency: "usd", PurchasePrice: 200_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: heirItem.ID, Kind: kernel.RelOwns})

	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{
		PlayerOwned: true, Currency: "usd", PositiveEBITDAStreak: 2,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})

	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		VisitedISO3s:           []string{"USA", "JPN", "DEU", "FRA", "ITA"},
		CitizenshipISO3s:       []string{"USA", "DEU"},
		B2AchievedLangs:        []string{"ja"},
		EarnedDegrees:          []modern.EarnedDegree{{Tier: modern.DegreePhD}},
		PublicationsCount:      1,
		DynastyGeneration:      2,
		TotalCharityDonatedUSD: 2_500_000,
		CivicOffice:            &modern.CivicOfficeState{PeakRung: 1},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{Rung: 6})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyChess, Tier: modern.HobbyTierElite}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Pets: []modern.PetRecord{{Species: modern.PetSpeciesDog, TherapyCertified: true}},
	})

	checks := []struct {
		id       string
		wantDone bool
		wantCur  int
	}{
		{"visit_5_countries", true, 5},
		{"visit_12_countries", false, 5},
		{"master_second_language", true, 1},
		{"dual_citizenship", true, 2},
		{"earn_graduate_degree", true, 1},
		{"publish_or_patent", true, 1},
		{"hobby_mastery", true, 1},
		{"train_therapy_pet", true, 1},
		{"own_primary_home", true, 1},
		{"build_family_home", true, 2},
		{"multi_gen_heirloom", true, 1},
		{"philanthropy_legacy", true, 25},
		{"reach_executive", true, 6},
		{"found_profitable_firm", false, 2},
		{"millionaire_net_worth", true, 1000},
		{"serve_civic_office", true, 1},
	}
	for _, tc := range checks {
		done, cur, _ := modern.EvaluateBucketGoalProgress(ws, reg, actor.ID, tc.id)
		if done != tc.wantDone || cur != tc.wantCur {
			t.Fatalf("goal %s: got done=%v cur=%d, want done=%v cur=%d", tc.id, done, cur, tc.wantDone, tc.wantCur)
		}
	}

	// Cover CountBucketProgress, fallback selections, LanguageFluencies, legacy Degrees, Foundation & ProfitMilestoneAwarded.
	list := []modern.BucketGoalRecord{
		{GoalID: "visit_5_countries", Completed: true},
		{GoalID: "own_primary_home", Completed: true},
		{GoalID: "reach_executive", Completed: false},
	}
	if comp, tot := modern.CountBucketProgress(list); comp != 2 || tot != 3 {
		t.Fatalf("expected CountBucketProgress 2/3, got %d/%d", comp, tot)
	}
	if _, ok := modern.LookupBucketGoal("nonexistent_goal"); ok {
		t.Fatal("expected unknown bucket goal false")
	}
	_ = modern.DefaultBucketListForPerson(modern.PersonComponent{Innate: modern.InnateAttributes{Intellect: 15, Physique: 14}}, 0)
	_ = modern.DefaultBucketListForPerson(modern.PersonComponent{Innate: modern.InnateAttributes{Charisma: 15}, Traits: []string{"loyal"}}, 0)
	_ = modern.DefaultBucketListForPerson(modern.PersonComponent{}, 0)

	if err := kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		CitizenshipCountryID: 1,
		LanguageFluencies:    map[string]float64{"fr": 72.0},
		Degrees:              []string{modern.DegreeMasters},
		Foundation:           &modern.PrivateFoundationAccount{ID: "f1"},
		CareerHistory:        []modern.TrackExperience{{PeakRung: 6}},
	}); err != nil {
		t.Fatal(err)
	}
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{
		PlayerOwned: true, Currency: "usd", ProfitMilestoneAwarded: true,
	})
	for _, id := range []string{"master_second_language", "earn_graduate_degree", "philanthropy_legacy", "reach_executive", "found_profitable_firm"} {
		if done, _, _ := modern.EvaluateBucketGoalProgress(ws, reg, actor.ID, id); !done {
			t.Fatalf("expected goal %s complete under secondary evaluators", id)
		}
	}
	if done, cur, target := modern.EvaluateBucketGoalProgress(ws, reg, actor.ID, "dual_citizenship"); done || cur != 1 || target != 2 {
		t.Fatalf("expected dual_citizenship fallback 1/2 incomplete, got done=%v %d/%d", done, cur, target)
	}
}
