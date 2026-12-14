package modern_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestOngoingStressLoadWithBreakdownMatchesOngoingStressLoad(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   modern.OngoingStressInput
	}{
		{
			name: "overloaded_sick_grieving_exec",
			in: modern.OngoingStressInput{
				AgeYears:                  42,
				Employed:                  true,
				CareerRung:                5,
				CareerBranch:              "management",
				LiquidRunwayMonths:        2.5,
				SelfManagedBizCount:       2,
				SelfManagedHeadcounts:     []int{14, 6},
				BizDistressCount:          1,
				BizRivalReactionCount:     1,
				BizDebtCount:              1,
				ActiveSideHustle:          true,
				SideHustleAmbientStress:   3.2,
				SelfRentalCount:           2,
				VacantRentalCount:         1,
				AgencyRentalCount:         1,
				MinorChildAgesMonths:      []int{18, 96},
				SingleParent:              true,
				LifestyleTier:             modern.LifestyleLuxury,
				HousingMode:               modern.HousingRent,
				OvercrowdedSlots:          1,
				UpkeepShortfall:           true,
				HasArrears:                true,
				LDRActive:                 true,
				SocialSupportContacts:     3,
				ItemStressOffset:          -2.5,
				ErgonomicOverloadRelief:   true,
				Focus:                     kernel.FocusGrindCareer,
				Tick:                      120,
				HealthAmbientStressOffset: 4.5,
				ActiveTraumas: []modern.StressTrauma{
					{
						ID:          "bereave:1",
						Kind:        "bereavement",
						SourceKey:   "modern.story.bereavement.title",
						InitialLoad: 12.0,
						HalfLifeMo:  6.0,
						StartTick:   118,
						ExpiresTick: 142,
						BWPenalty:   5,
					},
				},
			},
		},
		{
			name: "incarcerated_emergency_recovering",
			in: modern.OngoingStressInput{
				AgeYears:              29,
				JobSearchActive:       true,
				UnemployedMonths:      8,
				LiquidRunwayMonths:    0.5,
				LegalStatus:           modern.LegalStatusIncarcerated,
				EmergencyHousing:      true,
				Conscripted:           true,
				ConscriptionHarshness: 0.7,
				Focus:                 kernel.FocusRecover,
				Tick:                  60,
			},
		},
		{
			name: "minor_dependent_minimal",
			in: modern.OngoingStressInput{
				AgeYears:     10,
				SchoolStatus: "enrolled",
				HasMinor:     true,
				Tick:         12,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			want := modern.OngoingStressLoad(tc.in)
			bd := modern.OngoingStressLoadWithBreakdown(tc.in)
			if bd.Output.WorkLifeAmbient != want.WorkLifeAmbient ||
				bd.Output.NonSuppressibleFloor != want.NonSuppressibleFloor ||
				bd.Output.TraumaBWPenalty != want.TraumaBWPenalty ||
				bd.Output.ChildBW != want.ChildBW ||
				bd.Output.BusinessBW != want.BusinessBW ||
				bd.Output.ConcurrentSwitchBW != want.ConcurrentSwitchBW ||
				bd.Output.EffectiveTarget != want.EffectiveTarget {
				t.Fatalf("breakdown output mismatch: got %+v, want %+v", bd.Output, want)
			}
		})
	}

	bd := modern.OngoingStressLoadWithBreakdown(cases[0].in)
	if len(bd.StressDrivers) == 0 || len(bd.FloorDrivers) == 0 || len(bd.BWDrivers) == 0 {
		t.Fatalf("expected itemized drivers across stress/floor/bw, got stress=%d floor=%d bw=%d",
			len(bd.StressDrivers), len(bd.FloorDrivers), len(bd.BWDrivers))
	}
	if bd.SocialBuffer >= 0 || bd.ItemOffset >= 0 || bd.TraumaLoad <= 0 {
		t.Fatalf("expected negative SocialBuffer (%v), negative ItemOffset (%v), positive TraumaLoad (%v)",
			bd.SocialBuffer, bd.ItemOffset, bd.TraumaLoad)
	}
}

func TestEvaluateCriminalCareerImpactForTrackScienceAndSpecializationMatch(t *testing.T) {
	t.Parallel()

	rec := []modern.ConvictionRecord{
		{
			ID:             "conv-1",
			OffenseID:      "tax_evasion",
			Class:          modern.OffenseClassFelWhiteCol,
			CountryISO3:    "USA",
			ConvictedTick:  24,
			SentenceMonths: 12,
		},
	}
	blocked, delta := modern.EvaluateCriminalCareerImpactForTrack(rec, "tech", "science", 4, false)
	if !blocked || delta >= 0 {
		t.Fatalf("expected tech/science rung 4 felony block with negative delta, got blocked=%v delta=%v", blocked, delta)
	}
	blockedTech, _ := modern.EvaluateCriminalCareerImpactForTrack(rec, "tech", "tech", 2, false)
	if blockedTech {
		t.Fatalf("did not expect rung 2 tech track felony block")
	}

	cdef := modern.CareerDef{
		ID:             "quant_macro_researcher",
		SectorID:       "finance",
		TrackID:        "finance",
		RequiredDegree: "masters",
		RequiredMajors: []string{"economics_finance"},
		PreferredSpecs: []string{"macroeconomics"},
		MajorGateMode:  modern.MajorGateSoft,
	}
	faculties := []modern.FacultyDef{
		{
			ID: "economics_finance",
			Specializations: []modern.SpecializationDef{
				{ID: "macroeconomics", BonusTag: "macro_policy", OddsBonus: 0.14},
			},
		},
	}
	earned := []modern.EarnedDegree{
		{Tier: "masters", MajorID: "economics_finance", SpecializationID: "macroeconomics", CountryISO3: "USA"},
	}
	withFac := modern.EvaluateCareerMajorMatchWithFaculties(cdef, earned, nil, "USA", false, faculties)
	withoutFac := modern.EvaluateCareerMajorMatch(cdef, earned, nil, "USA", false)
	if !withFac.SpecMatch || math.Abs(withFac.SpecBonusDelta-0.14) > 1e-9 {
		t.Fatalf("expected SpecBonusDelta 0.14 from faculty spec, got %+v", withFac)
	}
	if !withoutFac.SpecMatch || math.Abs(withoutFac.SpecBonusDelta-0.05) > 1e-9 {
		t.Fatalf("expected nil-faculties fallback SpecBonusDelta 0.05, got %+v", withoutFac)
	}
	if withFac.SpecBonusDelta <= withoutFac.SpecBonusDelta {
		t.Fatalf("expected custom spec odds_bonus to raise SpecBonusDelta (%v vs %v)", withFac.SpecBonusDelta, withoutFac.SpecBonusDelta)
	}
}

func TestHomeMedicalAggregateAndNarrowMakerDomains(t *testing.T) {
	t.Parallel()

	ws, reg, actorID, usaCC, nycCity := newPricingWorld()
	cat := pricingCatalog{
		"home_medical_monitor": {
			ID: "home_medical_monitor", Surface: kernel.SurfaceStore, StoreAisle: "home_comfort",
			Slot: "medical_device", PricingModel: kernel.PricingRegionalIndexed, BasePrice: 32_000,
			GrantedTags: []string{"home_medical"},
		},
		"robotics_maker_kit": {
			ID: "robotics_maker_kit", Surface: kernel.SurfaceStore, StoreAisle: "hobby_fitness",
			Slot: "maker_kit", PricingModel: kernel.PricingRegionalIndexed, BasePrice: 65_000,
			GrantedTags: []string{"maker_gear"},
			Effects: kernel.ItemFunctionalEffects{
				HobbySpeedBonus: 0.14,
				HobbyDomains:    []string{"robotics", "coding"},
			},
		},
	}

	medEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "home_medical_monitor", Alive: true})
	_ = kernel.SetComponent(medEnt, reg, modern.CompItem, modern.ItemComponent{
		DefID: "home_medical_monitor", Surface: string(kernel.SurfaceStore), Slot: "medical_device", Currency: "usd",
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: medEnt.ID, Kind: kernel.RelOwns, Strength: 100})

	makerEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "robotics_maker_kit", Alive: true})
	_ = kernel.SetComponent(makerEnt, reg, modern.CompItem, modern.ItemComponent{
		DefID: "robotics_maker_kit", Surface: string(kernel.SurfaceStore), Slot: "maker_kit", Currency: "usd",
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: makerEnt.ID, Kind: kernel.RelOwns, Strength: 100})

	actor := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	agg := modern.AggregateActorItemEffects(ws, reg, cat, actorID, nycCity, usaCC, &pc, nil)

	if !agg.HasHomeMedical || !agg.HasMakerGear {
		t.Fatalf("expected HasHomeMedical & HasMakerGear true, got %+v", agg)
	}
	if mult := agg.HobbySpeedMultiplier("tech", "robotics"); math.Abs(mult-1.14) > 1e-9 {
		t.Fatalf("expected robotics speed mult 1.14, got %v", mult)
	}
	if mult := agg.HobbySpeedMultiplier("tech", "chess"); math.Abs(mult-1.0) > 1e-9 {
		t.Fatalf("expected chess not boosted by robotics_maker_kit, got %v", mult)
	}
	if mult := agg.HobbySpeedMultiplier("tech", "esports"); math.Abs(mult-1.0) > 1e-9 {
		t.Fatalf("expected esports not boosted by robotics_maker_kit, got %v", mult)
	}
}

func TestHobbiesV104AndJournalNetWorthFallback(t *testing.T) {
	t.Parallel()

	if f := modern.HobbyRecordScholarshipFrac(modern.HobbyRecord{Discipline: modern.HobbyMartialArts, Domain: modern.HobbyDomainSports, Skill: 75}); f != 1.0 {
		t.Fatalf("expected 1.0 scholarship for high-skill martial_arts, got %v", f)
	}
	if f := modern.HobbyRecordScholarshipFrac(modern.HobbyRecord{Discipline: modern.HobbySailing, Domain: modern.HobbyDomainSports, Skill: 60}); f != 0.50 {
		t.Fatalf("expected 0.50 scholarship for mid-skill sailing, got %v", f)
	}

	hc := &modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyPhotography, Domain: modern.HobbyDomainArts, Skill: 70, Active: true},
		},
	}
	if !modern.HasPhotographyHobbySynergy(hc) {
		t.Fatal("expected HasPhotographyHobbySynergy true at skill 70")
	}
	if b := modern.HobbyCareerExtraCredBonus(hc, modern.CareerDef{TrackID: "media"}); math.Abs(b-0.08) > 1e-9 {
		t.Fatalf("expected +0.08 photography bonus in media track, got %v", b)
	}
	if b := modern.HobbyCareerExtraCredBonus(hc, modern.CareerDef{TrackID: "creative"}); math.Abs(b-0.08) > 1e-9 {
		t.Fatalf("expected +0.08 photography bonus in creative track, got %v", b)
	}

	for _, nonComp := range []string{modern.HobbyGardening, modern.HobbyVolunteering, modern.HobbyHikingOutdoors} {
		if modern.IsCompetitiveHobby(nonComp) {
			t.Fatalf("expected %q to be non-competitive", nonComp)
		}
	}
	for _, comp := range []string{modern.HobbyMartialArts, modern.HobbySailing, modern.HobbyPhotography, modern.HobbyChess} {
		if !modern.IsCompetitiveHobby(comp) {
			t.Fatalf("expected %q to be competitive", comp)
		}
	}

	legacy := modern.JournalPoint{CashUSD: 250_000, NetWorthUSD: 0}
	if legacy.EffectiveNetWorthUSD() != 250_000 {
		t.Fatalf("expected legacy CashUSD fallback 250000, got %d", legacy.EffectiveNetWorthUSD())
	}
	modernPt := modern.JournalPoint{CashUSD: 50_000, NetWorthUSD: 900_000}
	if modernPt.EffectiveNetWorthUSD() != 900_000 {
		t.Fatalf("expected explicit NetWorthUSD 900000, got %d", modernPt.EffectiveNetWorthUSD())
	}
	debtPt := modern.JournalPoint{CashUSD: 10_000, NetWorthUSD: -120_000}
	if debtPt.EffectiveNetWorthUSD() != -120_000 {
		t.Fatalf("expected negative NetWorthUSD -120000 preserved, got %d", debtPt.EffectiveNetWorthUSD())
	}
}
