package modern

import (
	"strings"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450BioBilateralElderAptLangEmblemSoftcaps(t *testing.T) {
	rng := kernel.NewRNG(4540, 1)

	// biology_v2160.go
	if SampleMenarcheAgeMonths("USA", "", 50_000, "", 2000, "", nil) != 148 ||
		SampleVoiceBreakAgeMonths("USA", "", 50_000, "", 2000, "", nil) != 161 ||
		SampleMenopauseAgeMonths("USA", "", 50_000, false, false, nil) != 606 {
		t.Fatal("nil-rng biology fallbacks mismatch")
	}
	for _, tc := range []struct {
		iso, reg, tier, cls string
		gdp                 float64
		yr                  int
	}{
		{"NGA", "sub_saharan_africa", SettlementRural, FamilyClassExtremePoverty, 2_000, 1940},
		{"IND", "south_asia", "rural", FamilyClassWorkingClass, 3_000, 1980},
		{"USA", "north_america", "", FamilyClassAffluent, 65_000, 2005},
		{"POL", "europe", "", FamilyClassMiddleClass, 22_000, 2010},
		{"BRA", "latam", "", FamilyClassMiddleClass, 9_000, 2015},
		{"HTI", "caribbean", "", FamilyClassMiddleClass, 2_000, 2022},
	} {
		m := SampleMenarcheAgeMonths(tc.iso, tc.reg, tc.gdp, tc.tier, tc.yr, tc.cls, rng)
		v := SampleVoiceBreakAgeMonths(tc.iso, tc.reg, tc.gdp, tc.tier, tc.yr, tc.cls, rng)
		mp := SampleMenopauseAgeMonths(tc.iso, tc.reg, tc.gdp, true, true, rng)
		if m < MinMenarcheAgeMonths || m > MaxMenarcheAgeMonths ||
			v < MinVoiceBreakMonths || v > MaxVoiceBreakMonths ||
			mp < MinMenopauseAgeMonths || mp > MaxMenopauseAgeMonths {
			t.Fatalf("biology sample out of bounds for %s: m=%d v=%d mp=%d", tc.iso, m, v, mp)
		}
	}
	// Sample menopause enough times to hit POI, early, and normal branches.
	for i := 0; i < 60; i++ {
		_ = SampleMenopauseAgeMonths("USA", "", 60_000, true, true, rng)
	}
	if AnnualSurgicalMenopauseProb(25, "USA", 60_000) != 0 ||
		AnnualSurgicalMenopauseProb(56, "USA", 60_000) != 0 ||
		AnnualSurgicalMenopauseProb(32, "USA", 60_000) <= 0 ||
		AnnualSurgicalMenopauseProb(38, "IND", 2_500) <= 0 ||
		AnnualSurgicalMenopauseProb(43, "NGA", 2_000) <= 0 ||
		AnnualSurgicalMenopauseProb(48, "DEU", 50_000) <= 0 ||
		AnnualSurgicalMenopauseProb(52, "DEU", 50_000) <= 0 {
		t.Fatal("AnnualSurgicalMenopauseProb mismatch")
	}
	if EarlyMenopauseNCDMultiplier(PersonComponent{BiologicalSex: BioSexMale}) != 1.0 ||
		EarlyMenopauseNCDMultiplier(PersonComponent{BiologicalSex: BioSexFemale, MenopauseOccurred: true, MenopauseAgeMonths: 50 * 12}) != 1.0 ||
		EarlyMenopauseNCDMultiplier(PersonComponent{BiologicalSex: BioSexFemale, MenopauseOccurred: true, MenopauseAgeMonths: 40 * 12, HRTActive: true}) != 1.08 ||
		EarlyMenopauseNCDMultiplier(PersonComponent{BiologicalSex: BioSexFemale, SurgicalMenopause: true, MenopauseAgeMonths: 39 * 12}) != 1.35 {
		t.Fatal("EarlyMenopauseNCDMultiplier mismatch")
	}
	if EffectiveMenopauseAgeMonths(PersonComponent{}) != DefaultMenopauseMonths ||
		FecundabilityFactorForPerson(PersonComponent{MenopauseOccurred: true, AgeYears: 30}) != 0 ||
		FecundabilityFactorForPerson(PersonComponent{AgeYears: 16}) != 0 ||
		FecundabilityFactorForPerson(PersonComponent{AgeYears: 55, MenopauseAgeMonths: 52 * 12}) != 0 ||
		FecundabilityFactorForPerson(PersonComponent{AgeYears: 50, MenopauseAgeMonths: 53 * 12}) <= 0 {
		t.Fatal("FecundabilityFactorForPerson mismatch")
	}
	if MonthlyTTCConceptionProbForPerson(PersonComponent{AgeYears: 46}, 40, 85) <= 0 ||
		MonthlyTTCConceptionProbForPerson(PersonComponent{AgeYears: 55}, 80, 10) != 0 ||
		MonthlyUnplannedConceptionProbForPerson(PersonComponent{AgeYears: 28}, ContraceptionBarrierPill, 40, 85) <= 0 ||
		MonthlyUnplannedConceptionProbForPerson(PersonComponent{AgeYears: 28}, ContraceptionLARC, 80, 10) <= 0 ||
		MonthlyUnplannedConceptionProbForPerson(PersonComponent{AgeYears: 28}, "", 80, 10) <= 0 ||
		MonthlyUnplannedConceptionProbForPerson(PersonComponent{AgeYears: 60}, "", 80, 10) != 0 {
		t.Fatal("conception prob helpers mismatch")
	}

	// bilateral_history_v2150.go
	if SharedHistoricalBlocs("", "USA") != nil || SharedHistoricalBlocs("USA", "USA") != nil {
		t.Fatal("SharedHistoricalBlocs empty/self must return nil")
	}
	for _, pair := range [][2]string{
		{"SWE", "NOR"},
		{"DEU", "FRA"},
		{"SAU", "ARE"},
		{"ESP", "MEX"},
		{"PRT", "BRA"},
		{"RUS", "KAZ"},
		{"SRB", "HRV"},
		{"SGP", "THA"},
		{"GBR", "AUS"},
		{"FRA", "SEN"},
		{"ISR", "SAU"},
		{"USA", "IRN"},
		{"USA", "CUB"},
	} {
		if tie, ok := LookupBilateralHistory(pair[0], pair[1]); !ok || tie.FromISO3 == "" {
			t.Fatalf("expected bilateral tie for %v", pair)
		}
		for _, yr := range []int{1965, 1985, 2005, 2026} {
			_, _ = SeedBilateralScarStrength(pair[0], pair[1], yr)
		}
	}
	if _, ok := LookupBilateralHistory("JPN", "BRA"); ok {
		t.Fatal("unrelated pair JPN/BRA should not have curated tie")
	}
	ws := kernel.NewWorldState(4541, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
	cUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cIR := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cCU := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cNO := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cSE := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	ws.Graph.Add(kernel.Relation{From: cUS.ID, To: cIR.ID, Kind: kernel.RelHistoricalScar, Strength: -0.80})
	ws.Graph.Add(kernel.Relation{From: cUS.ID, To: cCU.ID, Kind: kernel.RelHistoricalScar, Strength: -0.60})
	ws.Graph.Add(kernel.Relation{From: cNO.ID, To: cSE.ID, Kind: kernel.RelHistoricalScar, Strength: 0.70})
	if blk, delta := EvaluateBilateralVisaBarrier(ws, cUS.ID, cIR.ID, "USA", "IRN"); !blk || delta != -3.0 {
		t.Fatalf("non-recognition barrier mismatch: %v %f", blk, delta)
	}
	if blk, delta := EvaluateBilateralVisaBarrier(ws, cUS.ID, cCU.ID, "USA", "CUB"); blk || delta != -1.35 {
		t.Fatalf("visa barrier mismatch: %v %f", blk, delta)
	}
	if blk, delta := EvaluateBilateralVisaBarrier(ws, cNO.ID, cSE.ID, "NOR", "SWE"); blk || delta <= 0 {
		t.Fatalf("positive scar mismatch: %v %f", blk, delta)
	}
	if pen := EvaluateDefenseClearancePenalty(ws, cUS.ID, "USA", []string{"USA", "IRN"}, map[string]kernel.EntityID{"IRN": cIR.ID}); pen < 0.60 {
		t.Fatalf("EvaluateDefenseClearancePenalty = %f want >= 0.60", pen)
	}
	if EvaluateDefenseClearancePenalty(ws, cUS.ID, "", []string{"IRN"}, nil) != 0 {
		t.Fatal("empty host must return 0 clearance penalty")
	}
	if _, _, ok := EligibleForAncestryRepatriation(PersonComponent{Heritage: []HeritageShare{{EthnicityID: "ashkenazi_jewish", WeightBPS: 5000}}}, "ISR"); !ok {
		t.Fatal("ISR ancestry repatriation should pass")
	}
	if _, _, ok := EligibleForAncestryRepatriation(PersonComponent{Heritage: []HeritageShare{{EthnicityID: "", WeightBPS: 5000}}}, "ISR"); ok {
		t.Fatal("empty ethnicity must not qualify")
	}
	if _, _, ok := EligibleForAncestryRepatriation(PersonComponent{}, "ZZZ"); ok || len(AllAncestryRepatriationISO3s()) < 8 {
		t.Fatal("AllAncestryRepatriationISO3s / unknown ISO mismatch")
	}

	// elder_care_v130.go
	if CareNeedTier(nil) != CareNeedNone ||
		CareNeedTier(&ElderAutonomyState{MobilityTier: MobilityHomebound, CognitiveTier: CognitiveMemoryCare}) != CareNeedFullTime ||
		CareNeedTier(&ElderAutonomyState{MobilityTier: MobilityAssisted, CognitiveTier: CognitiveMild}) != CareNeedDaily ||
		CareNeedTier(&ElderAutonomyState{MobilityTier: MobilityAssisted}) != CareNeedLight ||
		CareNeedRank(CareNeedFullTime) != 3 || CareNeedRank("unknown") != 0 {
		t.Fatal("CareNeedTier / Rank mismatch")
	}
	if !IsParentElderCareEligible(PersonComponent{AgeYears: 50}, HealthComponent{}, ParentCareHandsOn) ||
		!IsParentElderCareEligible(PersonComponent{AgeYears: 66}, HealthComponent{}, ParentCareNone) ||
		!IsParentElderCareEligible(PersonComponent{AgeYears: 55}, HealthComponent{ElderAutonomy: &ElderAutonomyState{MobilityTier: MobilityAssisted}}, ParentCareNone) ||
		!IsParentElderCareEligible(PersonComponent{AgeYears: 61}, HealthComponent{AcquiredMobilityImpaired: true}, ParentCareNone) ||
		IsParentElderCareEligible(PersonComponent{AgeYears: 55}, HealthComponent{}, ParentCareNone) {
		t.Fatal("IsParentElderCareEligible mismatch")
	}
	if len(AllSelfElderCareModes()) != 4 || NormalizeSelfElderCareMode("bogus") != SelfElderCareIndependent {
		t.Fatal("SelfElderCareModes mismatch")
	}
	pcElder := PersonComponent{ParentCareMode: ParentCareHandsOn}
	if GetParentCareMode(pcElder, 99) != ParentCareHandsOn {
		t.Fatal("legacy scalar parent care fallback failed")
	}
	SetParentCarePlan(&pcElder, ParentCarePlan{ParentID: 20, Mode: ParentCareInHomeAide})
	SetParentCarePlan(&pcElder, ParentCarePlan{ParentID: 10, Mode: ParentCareFacility})
	SetParentCarePlan(&pcElder, ParentCarePlan{ParentID: 10, Mode: ParentCareSiblingSplit})
	if GetParentCareMode(pcElder, 10) != ParentCareSiblingSplit || GetParentCareMode(pcElder, 999) != ParentCareNone || pcElder.ParentCareMode != ParentCareInHomeAide {
		t.Fatalf("SetParentCarePlan mismatch: %+v", pcElder.ParentCarePlans)
	}
	for _, m := range []string{ParentCareNone, ParentCareHandsOn, ParentCareSiblingSplit, ParentCareInHomeAide, ParentCareFacility} {
		_ = ParentCareQuality(m)
		_ = ParentCareBondDelta(m, CareNeedFullTime)
		_ = ParentCareBandwidthForNeed(m, CareNeedFullTime)
		_ = ParentCareStressForNeed(m, CareNeedFullTime)
		_ = ParentCareMonthlyCostForNeed(m, &ElderAutonomyState{CognitiveTier: CognitiveMemoryCare}, 400_000)
	}
	for _, m := range AllSelfElderCareModes() {
		_ = SelfElderCareQuality(m, CareNeedDaily)
		_ = SelfElderCareMonthlyCostLocal(m, &ElderAutonomyState{CognitiveTier: CognitiveMemoryCare}, 400_000)
	}
	for _, q := range []float64{0.92, 0.84, 0.74, 0.68, 0.20} {
		_ = ElderCareHealthWearMult(q, CareNeedDaily)
		_ = ElderCareMortalityMult(q, CareNeedDaily)
	}
	if PhysioMonthlyCostLocal(0) != 0 || PhysioMonthlyCostLocal(100_000) != 8_000 ||
		ElderBandwidthPenaltyPct(nil) != 0 || ElderBandwidthPenaltyPct(&ElderAutonomyState{MobilityTier: MobilityAssisted}) != 0.10 ||
		ElderBandwidthPenaltyPct(&ElderAutonomyState{MobilityTier: MobilityHomebound}) != 0.25 {
		t.Fatal("PhysioMonthlyCostLocal / ElderBandwidthPenaltyPct mismatch")
	}
	if ch, _ := RollElderAutonomyAnnual(nil, 70, 60, false, false, false, 1, 1, 1); ch {
		t.Fatal("nil ElderAutonomy must not change")
	}
	ea := &ElderAutonomyState{MobilityTier: MobilityAssisted, CognitiveTier: CognitiveMild, PhysioActive: true, ActiveCareQuality: 0.85}
	for tk := kernel.Tick(1); tk <= 60; tk++ {
		_, _ = RollElderAutonomyAnnual(ea, 86, 80, true, true, true, 4542, 7, tk)
	}

	// latent_aptitudes.go
	if len(AllAptitudeAxes()) != 7 || !(LatentAptitudes{}).IsZero() || SampleLatentAptitudes(nil) != DefaultLatentAptitudes() {
		t.Fatal("LatentAptitudes defaults mismatch")
	}
	lat := LatentAptitudes{Analytical: 19, Verbal: 18, Aesthetic: 17, Kinesthetic: 16, Empathic: 15, Strategic: 14, Practical: 25}
	if lat.Axis("unknown") != 10 || lat.Normalized().Practical != 20 {
		t.Fatal("LatentAptitudes.Axis / Normalized mismatch")
	}
	lat.SetAxis(AptAxisPractical, 18)
	var nilLat *LatentAptitudes
	nilLat.SetAxis(AptAxisAnalytical, 12)
	inherited := InheritLatentAptitudes(lat, DefaultLatentAptitudes(), rng)
	if inherited.IsZero() {
		t.Fatal("InheritLatentAptitudes returned zero")
	}
	if EffectiveLatentAptitudes(PersonComponent{}, 4543, 9).IsZero() {
		t.Fatal("EffectiveLatentAptitudes backfill returned zero")
	}
	var disc map[string]string
	disc, st1, ch1 := AdvanceAptitudeDiscovery(disc, AptAxisAnalytical)
	disc, st2, ch2 := AdvanceAptitudeDiscovery(disc, AptAxisAnalytical)
	_, st3, ch3 := AdvanceAptitudeDiscovery(disc, AptAxisAnalytical)
	if !ch1 || st1 != AptDiscHinted || !ch2 || st2 != AptDiscObserved || ch3 || st3 != AptDiscObserved {
		t.Fatal("AdvanceAptitudeDiscovery state machine mismatch")
	}
	if _, _, chEmpty := AdvanceAptitudeDiscovery(disc, ""); chEmpty {
		t.Fatal("empty axis must not change")
	}
	if AptitudeClueLocaleKey(AptAxisAnalytical, 16, AptDiscUndiscovered) != "" ||
		AptitudeClueLocaleKey(AptAxisAnalytical, 16, AptDiscHinted) == "" ||
		AptitudeClueLocaleKey(AptAxisAnalytical, 5, AptDiscHinted) == "" ||
		AptitudeClueLocaleKey(AptAxisAnalytical, 10, AptDiscObserved) == "" ||
		AptitudeClueLocaleKey(AptAxisAnalytical, 10, AptDiscHinted) != "" {
		t.Fatal("AptitudeClueLocaleKey mismatch")
	}
	for _, tr := range []string{"tech", "finance", "medicine", "allied_health", "law", "policy", "energy", "trades", "creative", "sports", "education", "strategy", "hospitality", "real_estate", "military", "unknown"} {
		_ = TrackAptitudeAffinity(lat, tr)
		_ = PrimaryAxisForTrack(tr)
		_ = VocationAlignmentStressDelta(lat, tr)
	}
	lowLat := LatentAptitudes{Analytical: 2, Verbal: 2, Aesthetic: 2, Kinesthetic: 2, Empathic: 2, Strategic: 2, Practical: 2}
	if VocationAlignmentStressDelta(lowLat, "tech") < 2.0 || VocationAlignmentStressDelta(lat, "tech") >= 0 || VocationAlignmentStressDelta(lat, "") != 0 {
		t.Fatal("VocationAlignmentStressDelta bounds mismatch")
	}
	for _, maj := range []string{"cs_ict", "elec_energy_eng", "medicine_clinical", "pharmacy_nursing", "law_jurisprudence", "economics_finance", "arts_media_journalism", "architecture_design", "applied_trades", "psychology_social", "public_policy_diplomacy", "humanities_languages", "hospitality_culinary", "unknown"} {
		_ = FacultyAptitudeAffinity(lat, maj)
		_ = PrimaryAxisForFaculty(maj)
		_ = StudyVelocityMultFromAptitude(lat, maj)
	}
	for _, hob := range []string{HobbySwimming, HobbyMusic, HobbyWriting, HobbyChess, HobbyCoding, HobbyCulinary, HobbyVolunteering, "unknown"} {
		_ = PrimaryAxisForHobby(hob)
		_ = HobbyVelocityMultFromAptitude(lat, hob)
	}
	if SoftCapBonusFromAptitude(0.05) != 0 || SoftCapBonusFromAptitude(0.9) <= 4.0 {
		t.Fatal("SoftCapBonusFromAptitude mismatch")
	}
	for _, wc := range []string{FamilyClassUltraWealthy, FamilyClassAffluent, FamilyClassMiddleClass, FamilyClassWorkingClass, FamilyClassExtremePoverty, "other"} {
		if UniCrossroadsAnnualProb(wc, false) <= UniCrossroadsAnnualProb(wc, true) {
			t.Fatalf("youth uni prob should exceed adult for %s", wc)
		}
	}

	// languages_v140.go
	for _, iso := range []string{"GBR", "RUS", "DEU", "JPN", "KOR", "FRA", "IND", "USA"} {
		sl := PreferredSignLanguageForISO(iso)
		if !IsSignLanguage(sl) {
			t.Fatalf("PreferredSignLanguageForISO(%s) = %q not a sign language", iso, sl)
		}
	}
	if IsSignLanguage(LangEnglish) || MacroLanguageMetaFor("unknown_lang").ID != LangLocalNational || len(AllLanguageProfileISO3s()) != 186 {
		t.Fatal("language metadata mismatch")
	}
	if !LanguagesMatch(LangThai, LangLocalNational+":LAO") ||
		!LanguagesMatch(LangLocalNational+":ROU", LangLocalNational+":MDA") ||
		!LanguagesMatch(LangLocalNational+":SRB", LangLocalNational+":HRV") ||
		LanguagesMatch(LangEnglish, LangFrench) {
		t.Fatal("LanguagesMatch intelligibility mismatch")
	}
	if TargetAge18EnglishBaseline("USA", 10, "public") != 100.0 ||
		TargetAge18EnglishBaseline("NLD", 14, "private") <= TargetAge18EnglishBaseline("JPN", 8, "tutored") {
		t.Fatal("TargetAge18EnglishBaseline mismatch")
	}
	langs := SeedInitialLanguages("DEU", 12, 13, "private")
	if langs[LangGerman] != 100.0 || langs[LangEnglish] <= 0 {
		t.Fatalf("SeedInitialLanguages(DEU) = %+v", langs)
	}
	if CEFRBand(0) != "" || CEFRBand(10) != "A1" || CEFRBand(25) != "A2" || CEFRBand(45) != "B1" || CEFRBand(65) != "B2" || CEFRBand(85) != "C1" || CEFRBand(96) != "C2" {
		t.Fatal("CEFRBand thresholds mismatch")
	}
	if LanguageCourseMonthlyGain(LangSpanish, map[string]float64{LangFrench: 80}, 14) <= LanguageCourseMonthlyGain(LangJapanese, nil, 10) {
		t.Fatal("cognate romance gain must exceed unrelated FSI 2.2 gain")
	}
	if ImmersionMonthlyGain(LangGerman, true) <= ImmersionMonthlyGain(LangGerman, false) {
		t.Fatal("onsite immersion must exceed passive residence immersion")
	}
	if ForeignJobLanguageLogDelta(map[string]float64{LangEnglish: 90}, "NLD", "tech") != -0.25 ||
		ForeignJobLanguageLogDelta(map[string]float64{LangEnglish: 90}, "DEU", "legal") != -1.45 ||
		ForeignJobLanguageLogDelta(map[string]float64{LangEnglish: 90}, "JPN", "consumer") != -0.95 ||
		ForeignJobLanguageLogDelta(map[string]float64{LangGerman: 80}, "DEU", "legal") != 0 {
		t.Fatal("ForeignJobLanguageLogDelta mismatch")
	}
	if SocialLanguageFriendMult(map[string]float64{}, "") != 1.0 ||
		SocialLanguageFriendMult(map[string]float64{}, "DEU") != 0.85 ||
		SocialLanguageFriendMult(map[string]float64{LangGerman: 60}, "DEU") != 1.0 {
		t.Fatal("SocialLanguageFriendMult mismatch")
	}
	if len(LearnableLanguagesForTarget("DEU")) < 20 {
		t.Fatal("LearnableLanguagesForTarget too short")
	}
	var pcLang PersonComponent
	RecordB2Achieved(&pcLang, LangSpanish, 55)
	if HasB2Achieved(pcLang, LangSpanish) {
		t.Fatal("score < 60 must not record B2")
	}
	RecordB2Achieved(&pcLang, LangSpanish, 65)
	if !HasB2Achieved(pcLang, LangSpanish) {
		t.Fatal("score >= 60 must record B2")
	}

	// typology_emblem.go
	if RelativeLuminanceHex("#bad") != 0 || RelativeLuminanceHex("#FFFFFF") <= RelativeLuminanceHex("#000000") {
		t.Fatal("RelativeLuminanceHex mismatch")
	}
	if hex := OklchToSRGBHex(0.65, 0.35, 145); !strings.HasPrefix(hex, "#") || len(hex) != 7 {
		t.Fatalf("OklchToSRGBHex out-of-gamut projection invalid: %q", hex)
	}
	if OklchToSRGBHex(-1, -1, 0) != "#000000" {
		t.Fatal("clamped OKLCH black mismatch")
	}
	for _, ax := range [][4]int8{
		{-80, -80, -80, -80},
		{-40, 60, -20, 50},
		{70, -30, 80, -60},
		{90, 90, 90, 90},
	} {
		badge := TypologyTUIBadge(ax)
		if len([]rune(badge)) != 3 {
			t.Fatalf("TypologyTUIBadge(%v) = %q want 3 runes", ax, badge)
		}
		asp := [4]int8{40, -20, 60, 30}
		svgDark := BuildTypologyEmblemSVG(ax, &asp, true)
		svgLight := BuildTypologyEmblemSVG(ax, nil, false)
		if !strings.Contains(svgDark, "<svg") || !strings.Contains(svgLight, "<svg") {
			t.Fatal("BuildTypologyEmblemSVG missing svg tag")
		}
	}

	// softcaps_v2110.go
	if !ExceedsPhysicalBWCeiling(100, 100, 76) || ExceedsPhysicalBWCeiling(100, 0, 10) ||
		HobbyRankBandwidth(0, 2) <= 6 || HobbyRankSkillDR(2) >= 1.0 ||
		SideHustleEarningsDR(2) >= 1.0 || EnrolledDegreeVelocityDR(2) >= 1.0 ||
		LanguageCourseInterferenceDR(2) != 0.80 || LanguageCoursesBandwidth(0) != 0 || LanguageCoursesBandwidth(3) != 12 ||
		CreativeProjectQualityDR(4) >= 1.0 || VIPPinConvexBandwidth(0) != 0 || VIPPinConvexBandwidth(5) <= 15 ||
		DatingQueueExcessBW(5) != 4 || PinnedOpportunitiesExcessBW(4) != 4 ||
		AngelLPOversightBW(3, 3) != 2 || CivilCasesExcessBW(4) != 8 ||
		CovertOpsExposureHeatMult(3) <= 1.5 || SyndicateQuadraticWiretapRisk(15, 4) <= 0 ||
		!*BoolPtr(true) {
		t.Fatal("softcaps_v2110 DR/BW helpers mismatch")
	}
	var pcSoft PersonComponent
	pcSoft.ActiveSideHustle = "rideshare"
	pcSoft.SideHustleMonths = 5
	if !pcSoft.HasActiveSideHustle("rideshare") || pcSoft.HasActiveSideHustle("") {
		t.Fatal("legacy side hustle promotion failed")
	}
	pcSoft.SyncSideHustles([]ActiveSideHustleRecord{{HustleID: "rideshare", MonthsActive: 6}, {HustleID: "rideshare"}})
	if len(pcSoft.ActiveSideHustles) != 1 {
		t.Fatal("SyncSideHustles dedupe failed")
	}
	pcSoft.SyncSideHustles(nil)
	if pcSoft.ActiveSideHustle != "" {
		t.Fatal("SyncSideHustles clear failed")
	}
	pcSoft.EnrolledDegree = DegreeBachelors
	pcSoft.DegreeMonthsLeft = 24
	if !pcSoft.HasAnyEnrolledDegree() {
		t.Fatal("legacy enrolled degree promotion failed")
	}
	pcSoft.SyncEnrolledDegrees([]EnrolledDegree{{Tier: DegreeMasters, MonthsLeft: 18}})
	pcSoft.SyncEnrolledDegrees(nil)
	if pcSoft.HasAnyEnrolledDegree() {
		t.Fatal("SyncEnrolledDegrees clear failed")
	}
	pcSoft.ActiveLanguageCourse = LangSpanish
	if !pcSoft.HasActiveLanguageCourse(LangSpanish) || pcSoft.HasActiveLanguageCourse("") {
		t.Fatal("legacy language course promotion failed")
	}
	pcSoft.SyncLanguageCourses([]string{LangSpanish, LangFrench, LangSpanish})
	if len(pcSoft.ActiveLanguageCourses) != 2 {
		t.Fatal("SyncLanguageCourses dedupe failed")
	}
	pcSoft.SyncLanguageCourses(nil)
	var cs CreativeStudioComponent
	cs.ActiveProject = &CreativeProject{ID: "p1"}
	if len(cs.EffectiveActiveProjects()) != 1 {
		t.Fatal("legacy ActiveProject promotion failed")
	}
	cs.SyncActiveProjects([]CreativeProject{{ID: "p2"}})
	if cs.ActiveProject == nil || cs.ActiveProject.ID != "p2" {
		t.Fatal("SyncActiveProjects mirror failed")
	}
	cs.SyncActiveProjects(nil)
	if cs.ActiveProject != nil {
		t.Fatal("SyncActiveProjects clear failed")
	}
}
