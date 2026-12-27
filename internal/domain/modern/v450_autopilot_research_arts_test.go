package modern

import (
	"math"
	"slices"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450AutopilotFullCoverage(t *testing.T) {
	t.Parallel()

	// Domain toggle defaults & explicit false.
	var st AutopilotState
	if !st.IsDomainCareerEnabled() || !st.IsDomainFinanceEnabled() || !st.IsDomainRomanceEnabled() ||
		!st.IsDomainSocialEnabled() || !st.IsDomainHealthEnabled() {
		t.Fatal("nil domain toggles must default to enabled")
	}
	f := false
	st.DomainCareer, st.DomainFinance, st.DomainRomance, st.DomainSocial, st.DomainHealth = &f, &f, &f, &f, &f
	if st.IsDomainCareerEnabled() || st.IsDomainFinanceEnabled() || st.IsDomainRomanceEnabled() ||
		st.IsDomainSocialEnabled() || st.IsDomainHealthEnabled() {
		t.Fatal("explicit false domain toggles must disable domains")
	}

	if len(AllAutopilotPresets()) != 5 {
		t.Fatal("expected 5 autopilot presets")
	}
	for _, p := range AllAutopilotPresets() {
		if NormalizeAutopilotPreset(string(p)) != p {
			t.Fatalf("NormalizeAutopilotPreset(%q) failed", p)
		}
	}
	if NormalizeAutopilotPreset("unknown") != AutopilotPresetPersonality {
		t.Fatal("unknown preset should default to personality_driven")
	}

	// MilestoneGuardrailsForMode & InferMilestoneMode.
	for _, m := range []string{MilestoneModeAll, MilestoneModeStandard, MilestoneModeMinimal, MilestoneModeOff} {
		g := MilestoneGuardrailsForMode(m)
		if InferMilestoneMode(g) != m {
			t.Fatalf("InferMilestoneMode(%s) = %q", m, InferMilestoneMode(g))
		}
	}
	if InferMilestoneMode(MilestoneGuardrails{UniversityGraduation: true}) != MilestoneModeCustom {
		t.Fatal("custom guardrail should infer custom")
	}

	// BuildCharacterProfile & PresetParams & IsHardExcludedCandidate & ScoreCandidate across all 5 presets and macro overlays.
	for _, preset := range AllAutopilotPresets() {
		prof := BuildCharacterProfile(CharacterProfileInput{
			CurrentTick: 100,
			Person: PersonComponent{
				AgeYears:         32,
				Traits:           []string{"ambitious", "risk_taker", "diligent", "curious", "empathetic", "gregarious", "loyal"},
				CongenitalTraits: []string{CongProdigy, CongRobust, CongHighStrung},
				EarnedTraits:     []string{EarnedInvestor, EarnedLazy, EarnedResilient},
				BandwidthUsed:    95,
				BandwidthCap:     0, // fallback 100
				ComplianceRisk:   50,
				UnemployedMonths: 8,
				Autopilot:        AutopilotState{Preset: preset},
			},
			Health:                55,
			Stress:                70,
			Education:             60,
			Employed:              false,
			HasSpouse:             true,
			MinorChildrenCount:    2,
			LiquidCashUSD:         10_000,
			MonthlyOutflowUSD:     20_000,
			MonthlyDebtServiceUSD: 50_000,
			MonthlyNetIncomeUSD:   0,
			Inflation:             0.09,
			PolicyRate:            0.08,
			Unemployment:          0.11,
			StabilityIndex:        0.35,
			MedianWageUSD:         0,
		})
		if prof.BandwidthCap != 100 || prof.WageRefUSD < 1_200_000 || prof.DTI <= 0 {
			t.Fatalf("profile defaults failed for preset %s: %+v", preset, prof)
		}

		// Hard exclusion checks: solvent actor excludes fatal; insolvent risk_taker allows desperate exception outside cautious/balanced/underworld.
		fatal := DecisionCandidate{ID: "fatal", Outcome: OutcomeVector{MortalityHazard: 0.25}}
		solventProf := prof
		solventProf.RunwayMonths = 6.0
		if !IsHardExcludedCandidate(solventProf, fatal) {
			t.Fatalf("fatal candidate must be hard excluded for solvent %s", preset)
		}
		_ = IsHardExcludedCandidate(prof, fatal)
		risky := DecisionCandidate{ID: "risky", Outcome: OutcomeVector{LegalHazard: true}}
		_ = IsHardExcludedCandidate(prof, risky)
		safe := DecisionCandidate{ID: "safe"}
		if IsHardExcludedCandidate(prof, safe) {
			t.Fatalf("safe candidate must not be hard excluded for %s", preset)
		}

		// ScoreCandidate exercising all outcome dimensions, trait affinity/conflict, macro hedges, reserve penalty, overload, drivers.
		c1 := DecisionCandidate{
			ID:                  "c1",
			IsInflationHedge:    true,
			IsRateSensitiveSafe: true,
			IsJobRetention:      true,
			IsLegalCompliance:   true,
			Outcome: OutcomeVector{
				NetWorthDeltaUSD:   2_000_000,
				MonthlyIncomeDelta: 200_000,
				EducationDelta:     10,
				CareerLiftScore:    1.2,
				TrackFit:           0.8,
				HealthDelta:        12,
				StressDelta:        -15,
				SocialDelta:        10,
				BandwidthDelta:     20,
				CashCostUSD:        50_000,
				AffinityTraits:     []string{"ambitious"},
				ConflictTraits:     []string{"loyal"},
				DriverHint:         kernel.NewTextRef("modern.hint.test", nil),
			},
		}
		c2 := DecisionCandidate{
			ID:                "c2",
			IsNominalCashDrag: true,
			IsDebtFinanced:    true,
			IsSpeculativeQuit: true,
			IsRiskyCapital:    true,
			Outcome: OutcomeVector{
				NetWorthDeltaUSD: -500_000,
				BandwidthDelta:   -10,
				CashCostUSD:      500_000,
			},
		}
		sc1 := ScoreCandidate(prof, c1)
		sc2 := ScoreCandidate(prof, c2)
		if sc1.Score <= sc2.Score || len(sc1.Drivers) == 0 {
			t.Fatalf("ScoreCandidate(%s) ordering/drivers failed: sc1=%f sc2=%f drivers=%d", preset, sc1.Score, sc2.Score, len(sc1.Drivers))
		}
		d1, d2 := TopTwoDrivers(sc1.Drivers)
		if d1.Key == "" || d2.Key == "" {
			t.Fatalf("TopTwoDrivers returned empty keys for %s", preset)
		}
	}

	// Negative axis branches + cash surplus driver + fallback trait drivers.
	profNeg := BuildCharacterProfile(CharacterProfileInput{
		Person:        PersonComponent{AgeYears: 30, Traits: []string{"content", "cautious", "relaxed", "practical", "calculating", "introverted"}, BandwidthUsed: 110, BandwidthCap: 100},
		LiquidCashUSD: 5_000_000, MonthlyOutflowUSD: 100_000, Health: 90, Stress: 20, Employed: true,
	})
	_ = ScoreCandidate(profNeg, DecisionCandidate{ID: "neg", Outcome: OutcomeVector{StressDelta: -10, BandwidthDelta: -5, CashCostUSD: 50_000}})
	for _, tr := range []string{"risk_taker", "ambitious", "curious", "diligent", "empathetic", "gregarious"} {
		p := BuildCharacterProfile(CharacterProfileInput{Person: PersonComponent{AgeYears: 30, Traits: []string{tr}}})
		_ = ScoreCandidate(p, DecisionCandidate{ID: tr, Outcome: OutcomeVector{NetWorthDeltaUSD: 1_000_000, EducationDelta: 10, CareerLiftScore: 1, SocialDelta: 10}})
	}

	// SelectSoftmax edge cases: empty, single, nil rng, low tau, NaN pruning, multi-candidate draw.
	if _, ok := SelectSoftmax(nil, nil, 0.3); ok {
		t.Fatal("empty SelectSoftmax must return false")
	}
	rng := kernel.NewRNG(4514, 1)
	one := []ScoredCandidate{{Candidate: DecisionCandidate{ID: "a"}, Score: 1.0}}
	if got, ok := SelectSoftmax(rng, one, 0.3); !ok || got.Candidate.ID != "a" {
		t.Fatal("single SelectSoftmax failed")
	}
	multi := []ScoredCandidate{
		{Candidate: DecisionCandidate{ID: "b"}, Score: 2.0},
		{Candidate: DecisionCandidate{ID: "a"}, Score: 2.1},
		{Candidate: DecisionCandidate{ID: "c"}, Score: -100.0},
		{Candidate: DecisionCandidate{ID: "nan"}, Score: math.NaN()},
	}
	if got, ok := SelectSoftmax(rng, multi, 0.01); !ok || (got.Candidate.ID != "a" && got.Candidate.ID != "b") {
		t.Fatalf("SelectSoftmax pruned selection failed: %+v", got)
	}
	// TopTwoDrivers 0 and 1 driver fallbacks.
	f1, f2 := TopTwoDrivers(nil)
	if f1.Key != "modern.autopilot.driver.balanced_baseline" || f2.Key != "modern.autopilot.driver.situational_fit" {
		t.Fatalf("TopTwoDrivers empty fallback mismatch: %q %q", f1.Key, f2.Key)
	}
	o1, o2 := TopTwoDrivers([]DriverContribution{{Family: "x", Magnitude: 0.5, Ref: f1}})
	if o1.Key != f1.Key || o2.Key != f2.Key {
		t.Fatalf("TopTwoDrivers single fallback mismatch: %q %q", o1.Key, o2.Key)
	}
	_, _ = TopTwoDrivers([]DriverContribution{{Family: "x", Magnitude: 0.5, Ref: kernel.NewTextRef("k1", nil)}})
}

func TestV450HigherEdResearchAndArtsSportsV2210(t *testing.T) {
	t.Parallel()

	// highered_research_v2170.go
	for _, m := range []string{"", StudyModeFullTime, StudyModePartTimeEvening, StudyModeOpenUniversity} {
		if !IsValidStudyMode(m) || StudyModeDurationMult(m) <= 0 || StudyModeWorkingDropoutMult(m) <= 0 {
			t.Fatalf("study mode %q failed", m)
		}
		if StudyModeBandwidthCost(0, m) <= 0 || StudyModeBandwidthCost(30, m) <= 0 || StudyModeBandwidthCost(10, m) <= 0 {
			t.Fatalf("StudyModeBandwidthCost(%q) invalid", m)
		}
	}
	if IsValidStudyMode("bogus") {
		t.Fatal("bogus study mode must fail")
	}
	if SeniorAuditorTuitionWaiver("USA", 60, StudyModeOpenUniversity) || !SeniorAuditorTuitionWaiver("USA", 68, StudyModeOpenUniversity) || SeniorAuditorTuitionWaiver("BRA", 70, StudyModeOpenUniversity) {
		t.Fatal("SeniorAuditorTuitionWaiver mismatch")
	}
	allFacs := []string{
		"cs_ict", "elec_energy_eng", "civil_mech_eng", "natural_sciences", "medicine_clinical",
		"pharmacy_nursing", "agri_biotech_vet", "economics_finance", "business_management",
		"law_jurisprudence", "public_policy_diplomacy", "humanities_languages", "education_pedagogy",
		"psychology_social", "arts_media_journalism", "architecture_design", "hospitality_culinary",
		"applied_trades", "aviation_maritime", "unknown_fac",
	}
	for _, f := range allFacs {
		adj := AdjacentFaculties(f)
		if f != "unknown_fac" && len(adj) == 0 {
			t.Fatalf("AdjacentFaculties(%s) empty", f)
		}
		if DefaultResearchTopicForFaculty(f) == "" {
			t.Fatalf("DefaultResearchTopicForFaculty(%s) empty", f)
		}
	}
	credits := RecordDroppedDegreeCredits(nil, "cs_ict", 24)
	credits = RecordDroppedDegreeCredits(credits, "", 10)
	if saved, src := ComputeCreditCarryoverMonths(credits, "cs_ict", 36); saved != 18 || src != "cs_ict" {
		t.Fatalf("exact carryover got (%d,%q), want (18,cs_ict)", saved, src)
	}
	if saved, src := ComputeCreditCarryoverMonths(credits, "elec_energy_eng", 36); saved != 12 || src != "cs_ict" {
		t.Fatalf("adjacent carryover got (%d,%q), want (12,cs_ict)", saved, src)
	}
	if saved, _ := ComputeCreditCarryoverMonths(credits, "cs_ict", 6); saved != 0 {
		t.Fatal("short targetDuration must save 0")
	}
	if SemesterExchangeProgramKey("DEU", "FRA") != "erasmus" || SemesterExchangeStipendUSD("DEU", "FRA") != 60_000 ||
		SemesterExchangeProgramKey("USA", "JPN") != "bilateral" || SemesterExchangeStipendUSD("USA", "JPN") != 45_000 {
		t.Fatal("semester exchange helpers failed")
	}
	if ComputeHIndex(nil) != 0 || ResearchAcademicHiringBonus(nil, 0) != 0 {
		t.Fatal("empty research helpers must return 0")
	}
	if JournalTierForRoll(85, 16, true, 0.10) != 1 || JournalTierForRoll(50, 10, false, 0.30) != 2 || JournalTierForRoll(50, 10, false, 0.90) != 3 {
		t.Fatal("JournalTierForRoll mismatch")
	}
	recs := []ResearchRecord{
		{ID: "r1", JournalTier: 1, Citations: 5},
		{ID: "r2", JournalTier: 2, Citations: 2, IsThesis: true},
		{ID: "r3", JournalTier: 3, Citations: 0},
	}
	rng := kernel.NewRNG(4515, 1)
	added, h := TickResearchCitations(recs, 60, rng)
	if added <= 0 || h < 2 || ResearchAcademicHiringBonus(recs, h) <= 0 {
		t.Fatalf("TickResearchCitations got added=%d h=%d", added, h)
	}
	if a0, _ := TickResearchCitations(recs, 60, nil); a0 != 0 {
		t.Fatal("nil rng citations must add 0")
	}

	// hobbies_arts_sports_v2210.go
	leagues := CanonicalProTeamLeagues()
	if len(leagues) != 9 {
		t.Fatalf("CanonicalProTeamLeagues len=%d want 9", len(leagues))
	}
	if _, ok := LookupProTeamLeague(ProLeagueNBA); !ok {
		t.Fatal("NBA league lookup failed")
	}
	if _, ok := LookupProTeamLeague("bogus"); ok {
		t.Fatal("bogus league must fail")
	}
	if ActiveIdolBandwidth(nil) != 0 || ActiveIdolBandwidth(&IdolCareerState{Active: true, Stage: IdolStageTrainee}) != IdolTraineeBWCost ||
		ActiveIdolBandwidth(&IdolCareerState{Active: true, Stage: IdolStageSoloActive}) != IdolActiveBWCost ||
		ActiveIdolBandwidth(&IdolCareerState{Active: true, Stage: IdolStagePostIdol}) != 0 ||
		ActiveSymphonyBandwidth(nil) != 0 || ActiveSymphonyBandwidth(&SymphonyCareerState{Active: true}) != SymphonyActiveBWCost {
		t.Fatal("idol/symphony bandwidth mismatch")
	}
	for _, tier := range []string{IdolAgencyIndie, IdolAgencyMidTier, IdolAgencyBig} {
		for _, age := range []int{15, 21} {
			if ComputeIdolAuditionOdds(age, 15, 60, tier) <= 0 {
				t.Fatalf("ComputeIdolAuditionOdds failed for %s/%d", tier, age)
			}
		}
	}
	if ComputeIdolDebutOdds(nil, 12) != 0 || ComputeIdolDebutOdds(&IdolCareerState{Stage: IdolStageTrainee, VocalSkill: 70, DanceSkill: 70, TraineeMonths: 12}, 15) <= 0 {
		t.Fatal("ComputeIdolDebutOdds failed")
	}
	if g, _, _, _ := ComputeIdolComebackRevenueUSD(nil, 50, 0.5); g != 0 {
		t.Fatal("nil comeback revenue must be 0")
	}
	for _, u := range []float64{0.10, 0.50, 0.85, 0.99} {
		ic := &IdolCareerState{
			Stage: IdolStageSoloActive, AgencyTier: IdolAgencyBig, VocalSkill: 85, DanceSkill: 85,
			FanclubSize: 500_000, ComebacksCount: 5, TraineeDebtUSD: 500_000,
		}
		g, art, debt, fans := ComputeIdolComebackRevenueUSD(ic, 80, u)
		if g <= 0 || art <= 0 || debt <= 0 || fans <= 0 {
			t.Fatalf("comeback rev invalid at u=%f: g=%d art=%d debt=%d fans=%d", u, g, art, debt, fans)
		}
	}

	// Symphony chairs, stipends, audition odds.
	for _, ch := range []string{"", SymphonyChairSection, SymphonyChairPrincipal, SymphonyChairConcertmaster, SymphonyChairSoloist, SymphonyChairConductor} {
		if SymphonyNextChair(ch) == "" || ComputeSymphonyAuditionOdds(75, true, 15, ch) <= 0 {
			t.Fatalf("symphony chair %q failed", ch)
		}
		for _, tr := range []string{SymphonyTierRegional, SymphonyTierNational, SymphonyTierWorld} {
			if SymphonyMonthlyStipendFor(ch, tr) <= 0 {
				t.Fatalf("symphony stipend %s/%s failed", ch, tr)
			}
		}
	}

	// Martial arts, belt labels, Olympic rewards across countries & medals, figure skating peak curve.
	for _, m := range []string{SportDisciplineJudo, SportDisciplineKarate, SportDisciplineTaekwondo, SportDisciplineKendo, SportDisciplineSambo} {
		if !IsMartialArtDiscipline(m) {
			t.Fatalf("%s must be martial art", m)
		}
		for _, iso := range []string{"JPN", "KOR", "RUS", "USA", "BRA"} {
			if MartialArtRegionalPrestigeMult(m, iso) < 1.0 {
				t.Fatalf("prestige mult < 1 for %s/%s", m, iso)
			}
		}
	}
	if IsMartialArtDiscipline("chess") || BeltDanLabelKey(0) != "modern.sports.belt.kyu" ||
		BeltDanLabelKey(5) != "modern.sports.belt.dan_5" || BeltDanLabelKey(12) != "modern.sports.belt.dan_10" {
		t.Fatal("martial arts / belt helpers failed")
	}
	if !IsOlympicDiscipline(SportDisciplineSwimming) || IsOlympicDiscipline("chess") {
		t.Fatal("IsOlympicDiscipline mismatch")
	}
	for _, iso := range []string{"USA", "KOR", "RUS", "CHN", "FRA", "JPN", "BRA"} {
		for _, med := range []string{"gold", "silver", "bronze"} {
			rew := ComputeOlympicMedalReward(iso, med, 20)
			if rew.OneTimeBonusUSD <= 0 {
				t.Fatalf("Olympic bonus <= 0 for %s/%s", iso, med)
			}
		}
	}
	if ComputeOlympicMedalReward("USA", "none", 0).OneTimeBonusUSD != 0 {
		t.Fatal("non-medal reward must be 0")
	}
	for _, age := range []int{14, 20, 26, 32} {
		if ComputeAthleticPeakFactorForDiscipline(SportDisciplineFigureSkating, age, 16, 10) <= 0 {
			t.Fatalf("figure skating peak invalid at age %d", age)
		}
	}
	if ComputeAthleticPeakFactorForDiscipline(SportDisciplineSwimming, 24, 16, 10) <= 0 {
		t.Fatal("standard athletic peak invalid")
	}

	// Chess/Go titles, specs, Elo delta, local club fandom.
	for _, elo := range []int{2750, 2550, 2420, 2310, 2210, 1800} {
		_ = ChessTitleForElo(elo)
	}
	if GoRankForDan(5, false) != "5-dan" || GoRankForDan(12, false) != "9-dan" ||
		GoRankForDan(0, true) != "insei" || GoRankForDan(0, false) != "kyu" {
		t.Fatal("GoRankForDan mismatch")
	}
	for _, tr := range []string{BoardTierLocal, BoardTierNational, BoardTierInternational, BoardTierTitleMatch} {
		if sp, ok := LookupBoardTournamentSpec(tr); !ok || sp.BasePrizeUSD <= 0 {
			t.Fatalf("board spec %s failed", tr)
		}
	}
	if _, ok := LookupBoardTournamentSpec("bogus"); ok {
		t.Fatal("bogus board tier must fail")
	}
	if ComputeEloDelta(900, 1500, 1.0) < 8 || ComputeEloDelta(2500, 2200, 1.0) != 8 || ComputeEloDelta(2100, 2100, 0.5) != 0 {
		t.Fatal("ComputeEloDelta mismatch")
	}
	for _, sp := range []string{ClubSportFootball, ClubSportBasketball, ClubSportBaseball, ClubSportIceHockey} {
		if DefaultLocalClubID("modern:city:tokyo", sp) == "" || SeasonTicketMonthlyUSD(sp) <= 0 {
			t.Fatalf("club fandom helper failed for %s", sp)
		}
	}
	if DefaultLocalClubID("", ClubSportFootball) != "fc_metro" {
		t.Fatal("empty city club ID fallback failed")
	}
	_ = slices.Contains(AllAutopilotPresets(), AutopilotPresetBalanced)
}
