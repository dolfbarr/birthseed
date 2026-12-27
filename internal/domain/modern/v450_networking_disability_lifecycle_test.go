package modern

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestV450NetworkingV130FullCoverage(t *testing.T) {
	t.Parallel()

	// Priority & Pin normalization, circle BW, VIP pins cap.
	for _, p := range []string{PrioOff, PrioLow, PrioNorm, PrioHigh, "bogus"} {
		_ = CircleBWCost(p)
	}
	if NormalizePinLevel(PinHigh) != PinHigh || NormalizePinLevel("bogus") != PinNormal {
		t.Fatal("NormalizePinLevel mismatch")
	}
	if c, v, n := ComputeSocialCirclesBW(SocialProfileComponent{}, 15, false); c != 0 || v != 0 || n != 0 {
		t.Fatal("minor social circle BW must be 0")
	}
	pins := make(map[kernel.EntityID]string, 20)
	for i := kernel.EntityID(1); i <= 20; i++ {
		pins[i] = PinHigh
	}
	cbw, vbw, vcnt := ComputeSocialCirclesBW(SocialProfileComponent{
		CirclePriorities: map[string]string{CircleWork: PrioHigh},
		ContactPins:      pins,
	}, 30, true)
	if cbw <= 0 || vbw <= 0 || vcnt != MaxVIPPins {
		t.Fatalf("ComputeSocialCirclesBW got %d %d %d", cbw, vbw, vcnt)
	}

	// CircleForRelation & IsEligibleProjectAssistTarget & EffectiveCircleTier.
	if CircleForRelation(nil) != CircleFriends ||
		CircleForRelation(&kernel.Relation{Kind: kernel.RelParent}) != CircleFamily ||
		CircleForRelation(&kernel.Relation{Kind: kernel.RelSpouse}) != CirclePartner ||
		CircleForRelation(&kernel.Relation{Kind: kernel.RelBoss}) != CircleWork ||
		CircleForRelation(&kernel.Relation{Kind: kernel.RelInvestor}) != CircleUseful ||
		CircleForRelation(&kernel.Relation{Kind: kernel.RelRival}) != "" ||
		CircleForRelation(&kernel.Relation{Kind: kernel.RelFriend, Tags: []string{"origin:hobby"}}) != CircleUseful ||
		CircleForRelation(&kernel.Relation{Kind: kernel.RelFriend, Tags: []string{"hobby_run"}}) != CircleUseful {
		t.Fatal("CircleForRelation mismatch")
	}
	if IsEligibleProjectAssistTarget(nil, PersonComponent{AgeYears: 30}, CareerComponent{}, false) ||
		IsEligibleProjectAssistTarget(&kernel.Relation{Kind: kernel.RelColleague}, PersonComponent{AgeYears: 16}, CareerComponent{}, false) ||
		!IsEligibleProjectAssistTarget(&kernel.Relation{Kind: kernel.RelColleague}, PersonComponent{AgeYears: 35}, CareerComponent{}, false) ||
		!IsEligibleProjectAssistTarget(&kernel.Relation{Kind: kernel.RelFriend}, PersonComponent{AgeYears: 35}, CareerComponent{EmployerID: 9}, false) ||
		IsEligibleProjectAssistTarget(&kernel.Relation{Kind: kernel.RelParent}, PersonComponent{AgeYears: 50}, CareerComponent{EmployerID: 9}, true) {
		t.Fatal("IsEligibleProjectAssistTarget mismatch")
	}
	for _, f := range []kernel.FocusMode{kernel.FocusNetwork, kernel.FocusGrindCareer, kernel.FocusRecover, kernel.FocusScoutDeals, kernel.FocusUpskill} {
		for _, c := range AllCircles {
			if EffectiveCircleTier(PrioNorm, f, c) == "" {
				t.Fatalf("EffectiveCircleTier empty for %v/%s", f, c)
			}
		}
	}
	if stepPriorityTier(PrioOff, -1) != PrioOff || stepPriorityTier(PrioHigh, 1) != PrioHigh {
		t.Fatal("stepPriorityTier clamp failed")
	}

	// City hub score across tiers + InstTierRank + Influence ranges + ReachTier + TieStrengthWeight.
	_, tGlobal := ComputeCityHubScore(CityComponent{MedianFormalWage: 800_000, Population: 12_000_000, MonthlyDepthUSD: 50_000_000_000, SectorBonuses: map[string]float64{"tech": 0.25}}, 1.0, true)
	_, tLocal := ComputeCityHubScore(CityComponent{MedianFormalWage: 10_000, Population: 10_000, MonthlyDepthUSD: 1_000_000}, 0, false)
	_, tCap := ComputeCityHubScore(CityComponent{MedianFormalWage: 300_000, Population: 2_000_000, MonthlyDepthUSD: 2_000_000_000}, 1.0, true)
	if tGlobal != CityHubGlobal || tLocal != CityHubLocal || tCap < CityHubGlobal || tCap > CityHubLocal {
		t.Fatalf("ComputeCityHubScore tiers invalid: global=%d local=%d cap=%d", tGlobal, tLocal, tCap)
	}
	for _, tier := range []InstitutionTier{UniTier1GlobalElite, UniTier2NationalFlagship, UniTier3StandardRegional, UniTier4OpenUnderresourced, ""} {
		r := InstTierRank(tier)
		lo, hi := InfluenceRangeForInstTier(r)
		cLo, cHi := InfluenceRangeForCityTier(r)
		if lo >= hi || cLo >= cHi || ReachTierKeyForInfluence(hi) == "" {
			t.Fatalf("influence ranges failed for rank %d", r)
		}
	}
	if !IsDigitalSector("tech") || IsDigitalSector("energy") {
		t.Fatal("IsDigitalSector mismatch")
	}
	if TieStrengthWeight(nil, true) != 0.5 ||
		TieStrengthWeight(&kernel.Relation{Kind: kernel.RelColleague, Strength: 60}, true) != 1.20 ||
		TieStrengthWeight(&kernel.Relation{Kind: kernel.RelColleague, Strength: 80}, true) != 0.95 ||
		TieStrengthWeight(&kernel.Relation{Kind: kernel.RelColleague, Strength: 30}, true) != 0.75 ||
		TieStrengthWeight(&kernel.Relation{Kind: kernel.RelBoss, Strength: 75}, false) != 1.25 ||
		TieStrengthWeight(&kernel.Relation{Kind: kernel.RelFriend, Strength: 68}, false) != 1.00 ||
		TieStrengthWeight(&kernel.Relation{Kind: kernel.RelFriend, Strength: 40}, false) != 0.65 {
		t.Fatal("TieStrengthWeight mismatch")
	}

	// ComputeDomainNetworkScore across career, education, business, civic + counts + anti-bribery + taper + apprenticeship.
	if ComputeDomainNetworkScore(nil, 0, "career", "tech", 0) != 0 {
		t.Fatal("nil ComputeDomainNetworkScore must be 0")
	}
	ws := kernel.NewWorldState(4518, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
	a := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	addContact := func(kind string, str float64, tags []string) {
		c := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		ws.Graph.Add(kernel.Relation{From: a.ID, To: c.ID, Kind: kind, Strength: str, Tags: tags, Meta: map[string]float64{MetaInfluence: 0.7}})
	}
	addContact(kernel.RelFriend, 70, []string{"alumni:uni", "founder"})
	addContact(kernel.RelFriend, 70, nil) // filtered out for career/business
	addContact(kernel.RelProfessor, 80, nil)
	addContact(kernel.RelClient, 75, []string{"role:civic_official"})
	addContact(kernel.RelClient, 75, nil) // filtered out for civic
	addContact(kernel.RelFixer, 60, nil)
	addContact(kernel.RelSyndicateContact, 60, nil)
	addContact(kernel.RelCorruptOfficial, 60, nil)

	for _, dom := range []string{"career", "education", "business", "civic"} {
		if sc := ComputeDomainNetworkScore(ws, a.ID, dom, "tech", 1); sc <= 0 {
			t.Fatalf("ComputeDomainNetworkScore(%s) = %f, want > 0", dom, sc)
		}
	}
	if ComputeDomainNetworkScore(ws, a.ID, "unknown", "tech", 1) != 0 {
		t.Fatal("unknown domain score must be 0")
	}
	if CountNonFamilyLivingContacts(ws, a.ID) != 8 || CountNonFamilyLivingContacts(nil, 0) != 0 {
		t.Fatalf("CountNonFamilyLivingContacts = %d, want 8", CountNonFamilyLivingContacts(ws, a.ID))
	}
	totUW, fix, syn := CountUnderworldB6aContacts(ws, a.ID)
	if totUW != 2 || fix != 1 || syn != 1 || CountCorruptOfficials(ws, a.ID) != 1 {
		t.Fatalf("underworld counts mismatch: %d %d %d corr=%d", totUW, fix, syn, CountCorruptOfficials(ws, a.ID))
	}
	if _, _, _ = CountUnderworldB6aContacts(nil, 0); CountCorruptOfficials(nil, 0) != 0 {
		t.Fatal("nil underworld count must be 0")
	}

	// Odds, CoauthorTaper, ApprenticeshipDurationMonths, CanGiveGiftToRelation.
	if ComputeRecommendationIssueOdds(80, 1.0, 1.0, 0.05, true).FinalOdds <= 0 ||
		ComputeWarmIntroOdds(80, 1.0, 60, 0.05, 1.0).FinalOdds <= 0 ||
		ComputeInvestorPitchOdds(80, 0.05, 70, true, true, true, true).FinalOdds <= 0 {
		t.Fatal("networking odds helpers failed")
	}
	if CoauthorTaper(1) != 1.0 || CoauthorTaper(2) != 0.5 || CoauthorTaper(4) != 0.25 {
		t.Fatal("CoauthorTaper mismatch")
	}
	if ApprenticeshipDurationMonths("DEU") != 36 || ApprenticeshipDurationMonths("USA") != 24 {
		t.Fatal("ApprenticeshipDurationMonths mismatch")
	}
	if CanGiveGiftToRelation(nil) || CanGiveGiftToRelation(&kernel.Relation{Kind: kernel.RelBoss}) ||
		CanGiveGiftToRelation(&kernel.Relation{Kind: kernel.RelClient, Tags: []string{"role:civic_official"}}) ||
		!CanGiveGiftToRelation(&kernel.Relation{Kind: kernel.RelFriend}) {
		t.Fatal("CanGiveGiftToRelation mismatch")
	}
}

func TestV450DisabilityV2190AndLifecycleV240FullCoverage(t *testing.T) {
	t.Parallel()

	// disability_v2190.go
	presets := AllDisabilityStudioPresets()
	if len(presets) != 13 {
		t.Fatalf("AllDisabilityStudioPresets len=%d want 13", len(presets))
	}
	if NormalizeDisabilityPreset("unknown") != DisabilityPresetRandom {
		t.Fatal("unknown preset should normalize to random")
	}
	if DownSyndromeBirthProb(10) >= DownSyndromeBirthProb(45) || DownSyndromeBirthProb(60) <= 0 {
		t.Fatal("DownSyndromeBirthProb curve failed")
	}
	if CountryEarlyDiagnosisProb(HealthRegimeUTF) <= CountryEarlyDiagnosisProb(HealthRegimeMEP) ||
		CountryEarlyDiagnosisProb(HealthRegimeMEP) <= CountryEarlyDiagnosisProb("oop") {
		t.Fatal("CountryEarlyDiagnosisProb ordering failed")
	}
	if BuildDisabilityProfileFromPreset(DisabilityPresetNone, 30, HealthRegimeUTF, nil) != nil ||
		BuildDisabilityProfileFromPreset(DisabilityPresetRandom, 30, HealthRegimeUTF, nil) != nil {
		t.Fatal("none/nil-rng preset must return nil")
	}
	for _, p := range presets {
		if p == DisabilityPresetNone || p == DisabilityPresetRandom {
			continue
		}
		dp := BuildDisabilityProfileFromPreset(p, 30, HealthRegimeUTF, nil)
		if dp == nil || !dp.HasAnyCondition() {
			t.Fatalf("explicit preset %s returned nil/empty profile", p)
		}
		_ = ComputeNeurodivergenceUpsides(dp)
		_ = DisabilityEffectiveBandwidthFriction(dp, ItemAggregateEffects{})
		_ = DisabilityEffectiveBandwidthFriction(dp, ItemAggregateEffects{
			HasAssistiveMobility: true, HasAssistiveVision: true, HasAssistiveHearing: true, HasAssistiveAAC: true,
		})
	}
	// Sample random profiles across many draws to hit stochastic incidence paths.
	rng := kernel.NewRNG(4519, 1)
	for i := 0; i < 600; i++ {
		_ = BuildDisabilityProfileFromPreset(DisabilityPresetRandom, 42, HealthRegimeUTF, rng)
	}
	// Neurodivergence masking burnout & accommodation relief.
	dpNeuro := &DisabilityProfile{Autism: true, ADHD: true, Dyslexia: true, MaskingBurnout: 60}
	fUnacc := DisabilityEffectiveBandwidthFriction(dpNeuro, ItemAggregateEffects{})
	dpNeuro.AccommodationsGranted = true
	fAcc := DisabilityEffectiveBandwidthFriction(dpNeuro, ItemAggregateEffects{})
	if fAcc >= fUnacc {
		t.Fatalf("accommodations should reduce friction: unacc=%d acc=%d", fUnacc, fAcc)
	}
	if (*DisabilityProfile)(nil).HasAnyCondition() || ComputeNeurodivergenceUpsides(nil).AnalyticalSystemsBonus != 0 ||
		DisabilityEffectiveBandwidthFriction(nil, ItemAggregateEffects{}) != 0 {
		t.Fatal("nil DisabilityProfile guards failed")
	}
	for _, reg := range []string{HealthRegimeUTF, HealthRegimeMEP, "oop"} {
		if AssistiveDeviceOOPMultiplier(reg, true) > AssistiveDeviceOOPMultiplier(reg, false) {
			t.Fatalf("insurance should not increase OOP mult in %s", reg)
		}
	}
	if !IsAssistiveItemDef(kernel.ItemDef{GrantedTags: []string{TagAssistiveMobility}}) || IsAssistiveItemDef(kernel.ItemDef{GrantedTags: []string{"laptop"}}) {
		t.Fatal("IsAssistiveItemDef mismatch")
	}
	if HikikomoriOnsetHazard("JPN", 16, 12, 80, true, true) != 0 ||
		HikikomoriOnsetHazard("JPN", 25, 14, 80, true, true) <= HikikomoriOnsetHazard("USA", 25, 8, 50, false, false) {
		t.Fatal("HikikomoriOnsetHazard mismatch")
	}
	for _, sp := range []string{SpecialNeedsEarlyIntervention, SpecialNeedsIEPAdvocacy, SpecialNeedsRespiteCare, SpecialNeedsGuardianshipTrust} {
		if SpecialNeedsCareMonthlyUSD(sp) <= 0 {
			t.Fatalf("SpecialNeedsCareMonthlyUSD(%s) <= 0", sp)
		}
	}
	if SpecialNeedsCareMonthlyUSD("none") != 0 {
		t.Fatal("unknown special needs plan must return 0")
	}

	// lifecycle_v240.go
	if NormalizeYouthAllowancePolicy("bogus") != YouthAllowanceBalanced {
		t.Fatal("NormalizeYouthAllowancePolicy fallback failed")
	}
	for _, age := range []int{4, 8, 13, 16, 20} {
		for _, cls := range []string{FamilyClassWorkingClass, FamilyClassMiddleClass, FamilyClassAffluent, FamilyClassUltraWealthy, FamilyClassExtremePoverty} {
			amt := ComputeYouthAllowanceTarget(500_000, cls, age)
			for _, pol := range ValidYouthAllowancePolicies() {
				_ = ComputeYouthPocketSpend(amt, pol)
			}
		}
	}
	if ComputeYouthPocketSpend(0, YouthAllowanceSave) != 0 {
		t.Fatal("zero allowance must spend 0")
	}
	for _, h := range []string{HorizonMonth, HorizonYTD, "annual", "5_years", "lifetime", "since_inheritance", "other"} {
		if NormalizeCashflowHorizon(h) == "" {
			t.Fatalf("empty normalized horizon for %s", h)
		}
	}
	pts := []JournalPoint{{Tick: 1}, {Tick: 50}, {Tick: 95}}
	if FilterJournalByHorizon(nil, 100, 0, 0, "1y") != nil {
		t.Fatal("empty points must return nil")
	}
	for _, h := range []string{"1y", "2y", Horizon5Y, HorizonBirth, HorizonInheritance, "all"} {
		out := FilterJournalByHorizon(pts, 100, 10, 40, h)
		if len(out) == 0 {
			t.Fatalf("FilterJournalByHorizon(%s) returned empty", h)
		}
	}
	if len(FilterJournalByHorizon([]JournalPoint{{Tick: 1}}, 200, 0, 0, "1y")) != 1 {
		t.Fatal("FilterJournalByHorizon fallback to last point failed")
	}
	if !IsValidChildhoodActivity(ChildActCoding) || IsValidChildhoodActivity("bogus") ||
		!IsValidRetirementPursuit(RetPursuitBoard) || IsValidRetirementPursuit("bogus") {
		t.Fatal("childhood activity / retirement pursuit validation failed")
	}
	pf := ComputeProxyFightTerms(FirmComponent{BoardPressure: 50}, 1, 70, 20_000_000)
	if pf.AdvisoryFeeLocal < 250_000 || pf.WinOdds < 0.15 || pf.WinOdds > 0.90 {
		t.Fatalf("ComputeProxyFightTerms invalid: %+v", pf)
	}
	lbo := ComputeTakePrivateLBOQuote(FirmComponent{
		CapTable: []EquityHolder{
			{HolderID: 1, Role: EquityRoleFounder, EquityBps: 6000, Active: true},
			{HolderID: 2, Role: EquityRolePublicFloat, EquityBps: 4000, Active: true},
		},
	}, 1, 50_000_000, 50, 0.04)
	if lbo.FloatBps != 4000 || lbo.BuyoutTotal <= 0 || lbo.DebtPrincipal <= 0 || lbo.CashEquity <= 0 {
		t.Fatalf("ComputeTakePrivateLBOQuote invalid: %+v", lbo)
	}
	if ComputeTakePrivateLBOQuote(FirmComponent{}, 1, 50_000_000, 50, 0.04).FloatBps != 0 {
		t.Fatal("private firm LBO quote should be zero")
	}

	// NPCOrientationMarriageOutcome & NPCCanReproduce across all orientations and union tiers.
	if ok, _, _, _, _ := NPCOrientationMarriageOutcome(OrientAro, BioSexMale, GenderMan, CountryIdentityFamilyLaw{}, rng); ok {
		t.Fatal("aromantic NPC must not marry")
	}
	for _, tier := range []SameSexUnionTier{UnionMarriageEqual, UnionCivilUnion, UnionUnrecognizedLegal, UnionCriminalizedPrison, UnionCriminalizedCapital} {
		for _, orient := range []string{"", OrientHetero, OrientHomo, OrientBi} {
			_, _, _, _, _ = NPCOrientationMarriageOutcome(orient, BioSexFemale, "", CountryIdentityFamilyLaw{UnionTier: tier}, rng)
			_, _, _, _, _ = NPCOrientationMarriageOutcome(orient, "", "", CountryIdentityFamilyLaw{UnionTier: tier}, rng)
		}
	}
	if ok, art := NPCCanReproduce(BioSexFemale, BioSexMale, CountryIdentityFamilyLaw{}); !ok || art {
		t.Fatal("opposite-sex bio reproduction failed")
	}
	if ok, art := NPCCanReproduce(BioSexFemale, BioSexFemale, CountryIdentityFamilyLaw{ParentingTier: ParentingJointAdoptionART}); !ok || !art {
		t.Fatal("same-sex adoption/ART reproduction failed")
	}
	if ok, _ := NPCCanReproduce(BioSexFemale, BioSexFemale, CountryIdentityFamilyLaw{}); ok {
		t.Fatal("unsupported same-sex reproduction must be false")
	}
}
