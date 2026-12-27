package events

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func setupV450EventsWorld(seed uint64) (*kernel.WorldState, *kernel.ComponentRegistry, *kernel.EventBus, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	ws.RedenomFactor["usd"] = 1.0

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 100_000_000, "init")
	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:            "JPN",
		Currency:        "usd",
		CPIIndex:        1.0,
		HouseholdPoolID: hh.ID,
		Region:          "east_asia",
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID:              country.ID,
		MedianFormalWage:       500_000,
		Latitude:               35.6,
		PropertyIndex:          1.2,
		RentIndex:              1.1,
		BuildingCodeResilience: 0.25,
		CoastalTsunamiRisk:     true,
		SeismicAnnualProb:      0.95,
		FloodAnnualProb:        0.95,
		DroughtHeatAnnualProb:  0.95,
		CycloneAnnualProb:      0.95,
	})
	return ws, reg, kernel.NewEventBus(), hh.ID, country.ID, city.ID
}

func TestV450MatchesStoryletPreconditionsComprehensive(t *testing.T) {
	t.Parallel()

	base := storyletEvalCtx{
		age:                      30,
		health:                   80,
		stress:                   30,
		education:                50,
		reputation:               20,
		residencyMonths:          24,
		nwUSD:                    100_000,
		iso3:                     "USA",
		region:                   "north_america",
		sectorID:                 "tech",
		trackID:                  "engineering",
		careerDefID:              "software_engineer",
		publications:             3,
		hasCivicOffice:           true,
		syndicateRank:            2,
		hasLivingParents:         true,
		maxParentAge:             65,
		hasChildren:              true,
		hasMinorChild:            true,
		childAges:                []int{8},
		elderCareNeed:            modern.CareNeedDaily,
		ownsRentalProperty:       true,
		activeHobbies:            map[string]float64{"music": 40},
		activeHobbyCount:         1,
		petCount:                 1,
		hasPartnerOrDating:       true,
		ownsPrimaryHome:          true,
		hasVehicleOrTransit:      true,
		housingMode:              modern.HousingOwnedPrimary,
		isEmployed:               true,
		isBusinessOwner:          true,
		careerRung:               3,
		isStudent:                false,
		enrolledSchool:           false,
		enrolledDegree:           false,
		married:                  true,
		partnerStages:            map[string]bool{"married": true},
		maxRelStrain:             40,
		hasLDR:                   true,
		ownedItems:               map[string]bool{"laptop": true},
		actorTags:                map[string]bool{"vip": true},
		activeCredTags:           []string{"bar_license"},
		dynastyGen:               2,
		hasFamilyOffice:          true,
		hasOwnSecret:             true,
		ownSecretKinds:           map[string]bool{modern.SecretKindBribery: true},
		maxOwnSecretSeverity:     70,
		holdsLeverage:            true,
		hasActiveNDA:             true,
		isExpat:                  true,
		religionID:               "christian_protestant",
		heritage:                 []modern.HeritageShare{{EthnicityID: "han", WeightBPS: 5000}},
		diasporaNetworks:         []string{"chinatown"},
		stateless:                true,
		unregisteredBirth:        true,
		isReturningDay:           true,
		hasTraditionalLivelihood: true,
		hasBilateralFriction:     true,
		isMultipleBirth:          true,
		contentFilter:            "standard",
		curTick:                  300,
		memoryAnchors:            []modern.MemoryAnchor{{ID: "a1", Kind: modern.AnchorKindCreative, Tick: 10}},
	}

	// Verify positive match with all positive predicates simultaneously satisfied.
	allPass := modern.StoryletDef{
		ID:                           "all_pass",
		MinAge:                       25,
		MaxAge:                       40,
		MinParentAge:                 60,
		MinChildAge:                  5,
		MaxChildAge:                  12,
		MinElderCareNeed:             modern.CareNeedLight,
		RequireOwnsRentalProperty:    true,
		RequireSectorIDs:             []string{"tech"},
		RequireTrackIDs:              []string{"engineering"},
		TargetRole:                   "software_engineer",
		MinPublications:              2,
		RequireCivicOffice:           true,
		MinSyndicateRank:             1,
		RequireActiveHobby:           "music",
		MinHobbySkill:                30,
		MinEducation:                 40,
		MaxEducation:                 60,
		MinReputation:                10,
		MinResidencyMonths:           12,
		MinNetWorthUSD:               50_000,
		MaxNetWorthUSD:               200_000,
		RequireNotBankrupt:           true,
		RequireHasPets:               true,
		RequireHousingModes:          []string{modern.HousingOwnedPrimary},
		RequireEmployed:              true,
		RequireBusinessOwner:         true,
		MinCareerRung:                2,
		MaxCareerRung:                4,
		RequireNotStudent:            true,
		RequireMaritalStatus:         "married",
		RequirePartnerStage:          "married",
		MinRelStrain:                 30,
		RequireLDR:                   true,
		RequiredOwnedItems:           []string{"laptop"},
		RequiredTags:                 []string{"vip"},
		ForbiddenTags:                []string{"banned"},
		MinDynastyGeneration:         2,
		RequireFamilyOffice:          true,
		RequireHasOwnSecret:          true,
		RequireSecretKinds:           []string{modern.SecretKindBribery},
		MinSecretSeverity:            50,
		RequireHoldsLeverage:         true,
		RequireActiveNDA:             true,
		RequireAnchorKind:            modern.AnchorKindCreative,
		RequireExpat:                 true,
		RequireReligions:             []string{"christian"},
		RequireHeritageIDs:           []string{"han"},
		RequireDiasporaNetwork:       "chinatown",
		RequireStateless:             true,
		RequireUnregisteredBirth:     true,
		RequireReturningDay:          true,
		RequireTraditionalLivelihood: true,
		RequireBilateralFriction:     true,
		RequireMultipleBirth:         true,
	}
	if !matchesStorylet(allPass, base) {
		t.Fatalf("expected allPass storylet to match base evalCtx")
	}

	// Table of single-predicate rejection cases covering every uncovered return-false branch in matchesStorylet.
	failCases := []struct {
		name string
		st   modern.StoryletDef
		mod  func(*storyletEvalCtx)
	}{
		{"MinParentAge", modern.StoryletDef{MinParentAge: 75}, nil},
		{"MinChildAge_mismatch", modern.StoryletDef{MinChildAge: 10}, nil},
		{"MaxChildAge_mismatch", modern.StoryletDef{MaxChildAge: 5}, nil},
		{"MinElderCareNeed", modern.StoryletDef{MinElderCareNeed: modern.CareNeedFullTime}, nil},
		{"RequireOwnsRentalProperty", modern.StoryletDef{RequireOwnsRentalProperty: true}, func(c *storyletEvalCtx) { c.ownsRentalProperty = false }},
		{"RequireSectorIDs", modern.StoryletDef{RequireSectorIDs: []string{"finance"}}, nil},
		{"RequireTrackIDs", modern.StoryletDef{RequireTrackIDs: []string{"legal"}}, nil},
		{"TargetRole", modern.StoryletDef{TargetRole: "doctor"}, nil},
		{"MinPublications", modern.StoryletDef{MinPublications: 5}, nil},
		{"RequireCivicOffice", modern.StoryletDef{RequireCivicOffice: true}, func(c *storyletEvalCtx) { c.hasCivicOffice = false }},
		{"MinSyndicateRank", modern.StoryletDef{MinSyndicateRank: 4}, nil},
		{"MinHobbySkill_any_pass", modern.StoryletDef{MinHobbySkill: 90}, nil},
		{"MaxEducation", modern.StoryletDef{MaxEducation: 30}, nil},
		{"MinResidencyMonths", modern.StoryletDef{MinResidencyMonths: 48}, nil},
		{"MaxNetWorthUSD", modern.StoryletDef{MaxNetWorthUSD: 10_000}, nil},
		{"RequireBankrupt", modern.StoryletDef{RequireBankrupt: true}, nil},
		{"RequireNotBankrupt", modern.StoryletDef{RequireNotBankrupt: true}, func(c *storyletEvalCtx) { c.isBankrupt = true }},
		{"RequireNoPets", modern.StoryletDef{RequireNoPets: true}, nil},
		{"RequireHasPets", modern.StoryletDef{RequireHasPets: true}, func(c *storyletEvalCtx) { c.petCount = 0 }},
		{"RequireNoHobbies", modern.StoryletDef{RequireNoHobbies: true}, nil},
		{"RequireNoPartner", modern.StoryletDef{RequireNoPartner: true}, nil},
		{"RequireNotOwnsPrimaryHome", modern.StoryletDef{RequireNotOwnsPrimaryHome: true}, nil},
		{"RequireNoVehicle", modern.StoryletDef{RequireNoVehicle: true}, nil},
		{"RequireBusinessOwner", modern.StoryletDef{RequireBusinessOwner: true}, func(c *storyletEvalCtx) { c.isBusinessOwner = false }},
		{"MaxCareerRung", modern.StoryletDef{MaxCareerRung: 2}, nil},
		{"RequireNotStudent", modern.StoryletDef{RequireNotStudent: true}, func(c *storyletEvalCtx) { c.isStudent = true }},
		{"RequireEnrolledSchool", modern.StoryletDef{RequireEnrolledSchool: true}, nil},
		{"RequireEnrolledDegree", modern.StoryletDef{RequireEnrolledDegree: true}, nil},
		{"RequireMaritalStatus_single", modern.StoryletDef{RequireMaritalStatus: "single"}, nil},
		{"RequirePartnerStage", modern.StoryletDef{RequirePartnerStage: "engaged"}, nil},
		{"MinRelStrain", modern.StoryletDef{MinRelStrain: 80}, nil},
		{"RequireLDR", modern.StoryletDef{RequireLDR: true}, func(c *storyletEvalCtx) { c.hasLDR = false }},
		{"RequiredOwnedItems", modern.StoryletDef{RequiredOwnedItems: []string{"yacht"}}, nil},
		{"ForbiddenTags", modern.StoryletDef{ForbiddenTags: []string{"vip"}}, nil},
		{"MinDynastyGeneration", modern.StoryletDef{MinDynastyGeneration: 4}, nil},
		{"RequireFamilyOffice", modern.StoryletDef{RequireFamilyOffice: true}, func(c *storyletEvalCtx) { c.hasFamilyOffice = false }},
		{"RequireHasOwnSecret", modern.StoryletDef{RequireHasOwnSecret: true}, func(c *storyletEvalCtx) { c.hasOwnSecret = false }},
		{"RequireSecretKinds", modern.StoryletDef{RequireSecretKinds: []string{modern.SecretKindKompromat}}, nil},
		{"MinSecretSeverity", modern.StoryletDef{MinSecretSeverity: 90}, nil},
		{"RequireHoldsLeverage", modern.StoryletDef{RequireHoldsLeverage: true}, func(c *storyletEvalCtx) { c.holdsLeverage = false }},
		{"RequireActiveNDA", modern.StoryletDef{RequireActiveNDA: true}, func(c *storyletEvalCtx) { c.hasActiveNDA = false }},
		{"RequireAnchorKind", modern.StoryletDef{RequireAnchorKind: modern.AnchorKindCareer}, nil},
		{"SuppressInClassroom", modern.StoryletDef{SuppressInClassroom: true}, func(c *storyletEvalCtx) { c.contentFilter = "classroom" }},
		{"RequireExpat", modern.StoryletDef{RequireExpat: true}, func(c *storyletEvalCtx) { c.isExpat = false }},
		{"RequireReligions", modern.StoryletDef{RequireReligions: []string{"buddhist"}}, nil},
		{"RequireHeritageIDs", modern.StoryletDef{RequireHeritageIDs: []string{"yoruba"}}, nil},
		{"RequireDiasporaNetwork", modern.StoryletDef{RequireDiasporaNetwork: "little_italy"}, nil},
		{"RequireStateless", modern.StoryletDef{RequireStateless: true}, func(c *storyletEvalCtx) { c.stateless = false }},
		{"RequireUnregisteredBirth", modern.StoryletDef{RequireUnregisteredBirth: true}, func(c *storyletEvalCtx) { c.unregisteredBirth = false }},
		{"RequireReturningDay", modern.StoryletDef{RequireReturningDay: true}, func(c *storyletEvalCtx) { c.isReturningDay = false }},
		{"RequireTraditionalLivelihood", modern.StoryletDef{RequireTraditionalLivelihood: true}, func(c *storyletEvalCtx) { c.hasTraditionalLivelihood = false }},
		{"RequireBilateralFriction", modern.StoryletDef{RequireBilateralFriction: true}, func(c *storyletEvalCtx) { c.hasBilateralFriction = false }},
		{"RequireMultipleBirth", modern.StoryletDef{RequireMultipleBirth: true}, func(c *storyletEvalCtx) { c.isMultipleBirth = false }},
	}

	for _, tc := range failCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := base
			if tc.mod != nil {
				tc.mod(&c)
			}
			if matchesStorylet(tc.st, c) {
				t.Fatalf("case %s: expected matchesStorylet=false", tc.name)
			}
		})
	}
	// Also test MinHobbySkill without RequireActiveHobby matching cleanly.
	if !matchesStorylet(modern.StoryletDef{MinHobbySkill: 35}, base) {
		t.Fatalf("expected MinHobbySkill=35 without RequireActiveHobby to match")
	}
}

func TestV450EventsBuildEvalCtxChoiceReorderSeenDamperAndSecrets(t *testing.T) {
	t.Parallel()
	ws, reg, bus, _, countryID, cityID := setupV450EventsWorld(4530)
	ws.Clock.Tick = 300
	ws.Clock.Calendar.TicksPerYear = 0 // tests tpyEv<=0 fallback to 12

	actor := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			statHealth:            25.0,
			statStress:            50.0,
			statReputation:        75.0,
			"core:stat:education": 60.0,
		},
	})
	ws.ActiveActorID = actor.ID

	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parent, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 55,
		Typology: [4]int8{100, 100, 100, 100},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent})

	// Child -> Grandchild chain (indirect grandchild path in buildEvalCtx).
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	gchild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild})
	ws.Graph.Add(kernel.Relation{From: child.ID, To: gchild.ID, Kind: kernel.RelChild})

	// Secrets store with exposed secret (skipped), own secret with NDA, and held leverage secret.
	secEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: modern.SecretsPoolDefID, Alive: true})
	_ = kernel.SetComponent(secEnt, reg, modern.CompSecrets, modern.SecretsStoreComponent{
		Secrets: []modern.SecretRecord{
			{ID: "exp", SubjectID: actor.ID, Kind: modern.SecretKindBribery, ExposedTick: 10},
			{ID: "own", SubjectID: actor.ID, Kind: modern.SecretKindBribery, Severity: 80, NDAContractID: 5},
			{ID: "lev", SubjectID: parent.ID, Kind: modern.SecretKindKompromat, HolderIDs: []kernel.EntityID{actor.ID}, Severity: 65},
		},
	})

	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           22,
		ResidenceCountryID: countryID,
		ResidenceCityID:    cityID,
		HousingMode:        modern.HousingLiveaboardSailboat,
		Homestead:          &modern.HomesteadState{Kind: "orchard"},
		PassionProjects:    []modern.PassionProject{{ID: "pp1", Completed: false}},
		IdolCareer:         &modern.IdolCareerState{Active: true, Stage: "group_active"},
		Symphony:           &modern.SymphonyCareerState{Active: true, ChairRank: "principal_chair"},
		TaxRetainerActive:  true,
		Typology:           [4]int8{-100, -100, -100, -100},
		MemoryAnchors:      []modern.MemoryAnchor{{ID: "anc_1", Kind: modern.AnchorKindCreative, Tick: 10, TargetID: parent.ID}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID:  1,
		CareerDefID: "pro_athlete_football",
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: "fitness", Domain: modern.HobbyDomainSports, Active: true, Skill: 50},
		},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		YouthConduct: modern.YouthConductState{BadCompanyLevel: 2},
	})

	// Storylets:
	// 1. tax_audit_notice suppressed by TaxRetainerActive
	// 2. youth_peer_smoke_drink boosted by badCompanyLevel & damped by seenStorylets
	// 3. emergency health critical storylet with paid Choices[0] & free Choices[1] + RequireAnchorKind -> reorders free first!
	storylets := []modern.StoryletDef{
		{ID: "tax_audit_notice", Critical: true, Weight: 1.0, TitleKey: "t", BodyKey: "b"},
		{ID: "youth_peer_smoke_drink", Critical: false, Weight: 0.5, TitleKey: "t", BodyKey: "b"},
		{
			ID:                "emerg_reordered",
			Critical:          true,
			MaxHealth:         30,
			Weight:            2.0,
			OneShot:           true,
			RequireAnchorKind: modern.AnchorKindCreative,
			MinAnchorAgeYears: 10,
			TitleKey:          "modern.story.emerg.title",
			BodyKey:           "modern.story.emerg.body",
			Choices: []modern.StoryletChoiceDef{
				{ID: "paid_first", LabelKey: "c1", CostUSD: 50_000},
				{ID: "free_second", LabelKey: "c2", CostUSD: 0},
			},
		},
	}

	sys := New(storylets)
	sys.SetSeenStorylets([]string{"youth_peer_smoke_drink"}, false)
	sys.SetSeenStorylets(nil, true) // guard check
	sys.SetSeenStorylets([]string{"youth_peer_smoke_drink"}, false)

	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
	pcEval, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	eval := buildEvalCtx(ctx, actor, pcEval, actor.BaseStats[statStress], actor.BaseStats[statHealth], 0)
	if !eval.hasOwnSecret || !eval.holdsLeverage || !eval.hasActiveNDA {
		t.Fatalf("expected secrets evalCtx flags true: own=%v lev=%v nda=%v", eval.hasOwnSecret, eval.holdsLeverage, eval.hasActiveNDA)
	}
	if !eval.actorTags["housing_liveaboard"] || !eval.actorTags["has_homestead"] || !eval.actorTags["has_passion_project"] ||
		!eval.actorTags["has_idol_or_celeb"] || !eval.actorTags["has_music_or_symphony"] || !eval.actorTags["has_pro_sports"] ||
		!eval.actorTags["has_living_grandchild"] {
		t.Fatalf("missing expected domain evalTags: %+v", eval.actorTags)
	}

	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick failed: %v", err)
	}
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "emerg_reordered" {
		t.Fatalf("expected emerg_reordered interrupt, got %+v", ws.PendingInterrupts)
	}
	if ws.PendingInterrupts[0].Choices[0].ID != "free_second" {
		t.Fatalf("expected free choice reordered to index 0, got %+v", ws.PendingInterrupts[0].Choices)
	}
	if ws.PendingInterrupts[0].Body.Params["Target"].EntityID != parent.ID {
		t.Fatalf("expected anchor Target param = %d, got %+v", parent.ID, ws.PendingInterrupts[0].Body.Params)
	}
}

func TestV450DisastersMultiAssetSortingTsunamiFloodDroughtAndFatality(t *testing.T) {
	t.Parallel()
	ws, reg, bus, _, countryID, cityID := setupV450EventsWorld(4531)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Verify unknown channel returns 0.
	if p := cityHazardAnnualProb(modern.CityComponent{}, "unknown_channel"); p != 0 {
		t.Fatalf("expected 0 hazard prob for unknown channel, got %f", p)
	}
	sys := New(nil)
	// Nil/empty guards for tickSchemaV3Disasters & emitWorldDisasterHeadline.
	sys.tickSchemaV3Disasters(nil)
	emitWorldDisasterHeadline(&kernel.TickContext{}, 1)

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 12.0, statStress: 30.0}, // low HP to test fatal disaster tail
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           78,
		ResidenceCountryID: countryID,
		ResidenceCityID:    cityID,
		Innate:             modern.DefaultInnateAttributes(),
	})

	// Add 2 properties (rental non-primary + primary with Condition=0, InsuranceLapsed=true) and 2 firms (tech + consumer with Productivity=0)
	// in reverse order to exercise multi-asset sorting in disasters.go:79-97!
	prop1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	prop2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop1, reg, modern.CompProperty, modern.PropertyComponent{CityID: cityID, Currency: "usd", CurrentValue: 500_000, Condition: 0, IsPrimary: false, InsuranceLapsed: true})
	_ = kernel.SetComponent(prop2, reg, modern.CompProperty, modern.PropertyComponent{CityID: cityID, Currency: "usd", CurrentValue: 800_000, Condition: 80, IsPrimary: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop2.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop1.ID, Kind: kernel.RelOwns})

	firm1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	firm2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firm1, reg, modern.CompFirm, modern.FirmComponent{CityID: cityID, SectorID: "tech", Productivity: 0})
	_ = kernel.SetComponent(firm2, reg, modern.CompFirm, modern.FirmComponent{CityID: cityID, SectorID: "consumer", Productivity: 1.0})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm2.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm1.ID, Kind: kernel.RelOwns})

	// Add smart_hvac_kit & solar_backup items.
	hvac := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(hvac, reg, modern.CompItem, modern.ItemComponent{DefID: "smart_hvac_kit"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: hvac.ID, Kind: kernel.RelOwns})
	solar := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(solar, reg, modern.CompItem, modern.ItemComponent{DefID: "solar_backup"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: solar.ID, Kind: kernel.RelOwns})

	var sawFatal, sawTsunami, sawFloodVacant bool
	for tick := kernel.Tick(1); tick <= 240; tick++ {
		ws.Clock.Tick = tick
		ws.StoryletCooldowns = make(map[string]kernel.Tick)
		ws.PendingInterrupts = nil
		actor.Alive = true
		actor.BaseStats[statHealth] = 8.0 // fragile elderly HP triggers fatal branch on major/catastrophic strike
		sys.tickSchemaV3Disasters(ctx)
		if !actor.Alive {
			sawFatal = true
		}
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == modern.StoryletDisasterTsunamiEvac {
				sawTsunami = true
			}
		}
		p1, _, _ := kernel.GetComponent[modern.PropertyComponent](prop1, reg, modern.CompProperty)
		if p1.VacantMonths > 0 {
			sawFloodVacant = true
		}
		if sawFatal && sawTsunami && sawFloodVacant {
			break
		}
	}
	if !sawFatal || !sawTsunami || !sawFloodVacant {
		t.Fatalf("expected disaster coverage: fatal=%v tsunami=%v floodVacant=%v", sawFatal, sawTsunami, sawFloodVacant)
	}
}
