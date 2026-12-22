package modern_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV0170GovernanceAndCrimeFormulas(t *testing.T) {
	t.Parallel()

	// 1. 186-country governance hydration, heuristic fallback, and zero-value legacy safety.
	sgp := modern.DeriveCountryGovernance("SGP", "south_southeast_asia", "city_state_republic", 85_000, 0.92)
	deu := modern.DeriveCountryGovernance("DEU", "europe", "parliamentary_republic", 55_000, 0.88)
	nga := modern.DeriveCountryGovernance("NGA", "sub_saharan_africa", "presidential_republic", 2_200, 0.40)
	if sgp.EnforcementClearanceMult <= deu.EnforcementClearanceMult || deu.EnforcementClearanceMult <= nga.EnforcementClearanceMult {
		t.Fatalf("unexpected clearance ordering: SGP=%.2f DEU=%.2f NGA=%.2f", sgp.EnforcementClearanceMult, deu.EnforcementClearanceMult, nga.EnforcementClearanceMult)
	}
	if sgp.SentencingTier != modern.SentencingPunitive || deu.SentencingTier != modern.SentencingRehabilitative || nga.SentencingTier != modern.SentencingStandard {
		t.Fatalf("unexpected sentencing tiers: SGP=%s DEU=%s NGA=%s", sgp.SentencingTier, deu.SentencingTier, nga.SentencingTier)
	}
	// Heuristic derivations across uncurated ISOs (rehabilitative region, punitive junta, standard).
	lux := modern.DeriveCountryGovernance("LUX", "europe", "constitutional_monarchy", 110_000, 0.90)
	if lux.SentencingTier != modern.SentencingRehabilitative || modern.SentencingMultiplierForTier(lux.SentencingTier) != 0.65 {
		t.Fatalf("expected LUX rehabilitative 0.65x, got %+v", lux)
	}
	juntaGov := modern.DeriveCountryGovernance("ZZJ", "sub_saharan_africa", "military_junta", 900, 0.25)
	if juntaGov.SentencingTier != modern.SentencingPunitive || modern.SentencingMultiplierForTier(juntaGov.SentencingTier) != 1.60 {
		t.Fatalf("expected punitive junta gov, got %+v", juntaGov)
	}
	mliGov := modern.DeriveCountryGovernance("MLI", "sub_saharan_africa", "transitional_republic", 900, 0.25)
	if mliGov.SentencingTier != modern.SentencingStandard {
		t.Fatalf("expected MLI explicit standard sentencing tier, got %+v", mliGov)
	}
	stdGov := modern.DeriveCountryGovernance("", "south_asia", "parliamentary_republic", 4_000, 0.0)
	if stdGov.ISO3 != "USA" || stdGov.SentencingMult != 1.60 {
		t.Fatalf("expected empty ISO fallback to USA punitive 1.60, got %+v", stdGov)
	}

	var legacyCC modern.CountryComponent
	legacyCC.ISO3 = "USA"
	legacyEff := modern.EffectiveCountryGovernance(legacyCC)
	if legacyEff.CorruptionIndex <= 0 || legacyEff.EnforcementClearanceMult != 1.0 || legacyEff.SentencingTier != modern.SentencingPunitive {
		t.Fatalf("unexpected EffectiveCountryGovernance legacy USA: %+v", legacyEff)
	}
	modern.HydrateCountryGovernance(nil)
	modern.HydrateCountryGovernance(&legacyCC)
	if legacyCC.SentencingTier != modern.SentencingPunitive || legacyCC.RuleOfLaw <= 0 {
		t.Fatalf("HydrateCountryGovernance failed: %+v", legacyCC)
	}
	populated := modern.EffectiveCountryGovernance(legacyCC)
	if populated.CorruptionIndex != legacyCC.CorruptionIndex {
		t.Fatalf("expected EffectiveCountryGovernance populated branch to reuse hydrated fields, got %+v", populated)
	}
	modern.HydrateSimLODGovernance(nil)
	lod := modern.SimLODCountry{ISO3: "JPN", Region: "east_asia", GDPPerCapitaUSD: 40_000, Stability: 0.90}
	modern.HydrateSimLODGovernance(&lod)
	if lod.SentencingTier != modern.SentencingRehabilitative || lod.EnforcementClearanceMult <= 1.2 {
		t.Fatalf("HydrateSimLODGovernance failed: %+v", lod)
	}
	// [0..100] stability scale must normalize cleanly and all 186 ISO3s have explicit SentencingTier.
	lodPct := modern.SimLODCountry{ISO3: "ZZF", Region: "europe", GDPPerCapitaUSD: 45_000, Stability: 88.0}
	modern.HydrateSimLODGovernance(&lodPct)
	if lodPct.SentencingTier != modern.SentencingRehabilitative || lodPct.CorruptionIndex < 12.0 || lodPct.CorruptionIndex > 95.0 {
		t.Fatalf("HydrateSimLODGovernance [0..100] normalization failed: %+v", lodPct)
	}
	for _, iso := range modern.AllIdentityFamilyLawISO3s() {
		g := modern.DeriveCountryGovernance(iso, "europe", "parliamentary_republic", 20_000, 0.70)
		if g.SentencingTier == "" {
			t.Fatalf("empty SentencingTier for %s", iso)
		}
	}

	// 2. Dual-odds bounds across T0-T3, toggle racket & unknown lookup (14 offenses incl. 4 v2.19.0 T0 minor infractions).
	if len(modern.AllOffenseDefs()) != 14 {
		t.Fatalf("expected 14 T0-T3 offenses, got %d", len(modern.AllOffenseDefs()))
	}
	if _, ok := modern.OffenseDefByID("bogus_offense"); ok {
		t.Fatal("expected bogus offense lookup false")
	}
	defTheft, _ := modern.OffenseDefByID(modern.OffensePettyTheft)
	defSmug, _ := modern.OffenseDefByID(modern.OffenseSmugglingRun)
	defRkt, _ := modern.OffenseDefByID(modern.OffenseUndergroundRkt)
	defEmb, _ := modern.OffenseDefByID(modern.OffenseEmbezzlement)

	succT1 := modern.ComputeOffenseSuccessOdds(modern.OffenseSuccessInput{
		Def: defTheft, Innate: modern.InnateAttributes{Physique: 16, Luck: 15}, Stress: 75, GDPPerCapita: 60_000,
	})
	succT2 := modern.ComputeOffenseSuccessOdds(modern.OffenseSuccessInput{
		Def: defSmug, Innate: modern.InnateAttributes{Charisma: 15, Intellect: 15}, UnderworldRep: 40, HasBizFront: true,
	})
	succRkt := modern.ComputeOffenseSuccessOdds(modern.OffenseSuccessInput{Def: defRkt})
	succT3 := modern.ComputeOffenseSuccessOdds(modern.OffenseSuccessInput{
		Def: defEmb, Innate: modern.InnateAttributes{Intellect: 16}, Education: 90, CareerRung: 4, ComplianceRisk: 50,
	})
	if succT1.FinalOdds < 0.10 || succT2.FinalOdds <= defSmug.BaseSuccessOdds || succRkt.FinalOdds != 1.0 || succT3.FinalOdds > 0.92 {
		t.Fatalf("unexpected success odds across tiers: T1=%.3f T2=%.3f Rkt=%.3f T3=%.3f", succT1.FinalOdds, succT2.FinalOdds, succRkt.FinalOdds, succT3.FinalOdds)
	}

	detT2 := modern.ComputeOffenseDetectionOdds(modern.OffenseDetectionInput{
		Def: defSmug, Innate: modern.InnateAttributes{Intellect: 15, Luck: 14}, ClearanceMult: 0, IllicitHeat: 50, ActiveConvictions: 2, StakeUSD: 25_000_000, HasBizFront: true, LegalDefenseTier: 2,
	})
	detRkt := modern.ComputeOffenseDetectionOdds(modern.OffenseDetectionInput{
		Def: defRkt, ClearanceMult: 1.2, IllicitHeat: 25,
	})
	if detT2.FinalOdds < 0.03 || detT2.FinalOdds > 0.85 || detRkt.FinalOdds < 0.02 {
		t.Fatalf("unexpected detection odds: T2=%.3f Rkt=%.3f", detT2.FinalOdds, detRkt.FinalOdds)
	}

	// 3. BJS recalibrated trial odds & USSG sentencing scaling across all classes.
	t0 := modern.ComputeCriminalTrialOdds(0, modern.EvidenceModerate, 0, 10, 10, false)
	t1 := modern.ComputeCriminalTrialOdds(1, modern.EvidenceStrong, 2, -20, 8, false)
	t2 := modern.ComputeCriminalTrialOdds(2, modern.EvidenceWeak, 0, 60, 14, true)
	if t0.FinalOdds > 0.16 || t1.FinalOdds >= t0.FinalOdds || t2.FinalOdds <= t0.FinalOdds || t2.FinalOdds > 0.55 {
		t.Fatalf("unexpected criminal trial odds: T0=%.3f T1=%.3f T2=%.3f", t0.FinalOdds, t1.FinalOdds, t2.FinalOdds)
	}
	trialM, pleaM := modern.ComputeSentencingMonths(modern.OffenseClassMisdemeanor, 20_000, 0, 0, false)
	if trialM != 6 || pleaM != 0 {
		t.Fatalf("expected 1st-offense misdemeanor plea probation (6/0), got %d/%d", trialM, pleaM)
	}
	trialMRep, pleaMRep := modern.ComputeSentencingMonths(modern.OffenseClassMisdemeanor, 20_000, 1, 1.0, false)
	propT, _ := modern.ComputeSentencingMonths(modern.OffenseClassFelProperty, 2_000_000, 0, 1.0, false)
	violT, _ := modern.ComputeSentencingMonths(modern.OffenseClassFelViolent, 500_000, 0, 1.0, true)
	orgT, _ := modern.ComputeSentencingMonths(modern.OffenseClassFelOrganized, 15_000_000, 0, 1.0, false)
	wcT, wcP := modern.ComputeSentencingMonths(modern.OffenseClassFelWhiteCol, 100_000_000, 1, 1.60, false)
	if trialMRep <= 6 || pleaMRep < 6 || propT < 12 || violT < 66 || orgT < 36 || wcT <= wcP || wcT > 180 {
		t.Fatalf("unexpected sentencing outputs: mRep=%d/%d prop=%d viol=%d org=%d wc=%d/%d", trialMRep, pleaMRep, propT, violT, orgT, wcT, wcP)
	}

	// 4. Collateral hiring & country-authentic visa inadmissibility (strict INA vs moderate EU vs lenient).
	records := []modern.ConvictionRecord{{
		ID: "c1", OffenseID: modern.OffenseBurglary, Class: modern.OffenseClassFelProperty,
		ConvictedTick: 10, CompletedTick: 28, SentenceMonths: 18, Expunged: true, ExpungedTick: 50,
	}}
	// At tick 60 (< 28 + 60 = 88 waiver), strict INA still blocks despite domestic expungement; moderate EU clears.
	strictBlocked, _ := modern.EvaluateCriminalVisaImpact(records, modern.VisaCrimStrict, 60)
	modBlocked, modDelta := modern.EvaluateCriminalVisaImpact(records, modern.VisaCrimModerate, 60)
	strictPostWaiver, strictPostDelta := modern.EvaluateCriminalVisaImpact(records, modern.VisaCrimStrict, 120)
	if !strictBlocked || modBlocked || modDelta != 0 || strictPostWaiver || strictPostDelta >= 0 {
		t.Fatalf("unexpected visa divergence: strictPre=%v mod=%v/%v strictPost=%v/%v", strictBlocked, modBlocked, modDelta, strictPostWaiver, strictPostDelta)
	}
	misdRec := []modern.ConvictionRecord{{Class: modern.OffenseClassMisdemeanor, SentenceMonths: 6}, {Class: modern.OffenseClassFelOrganized, CompletedTick: 0, SentenceMonths: 24}}
	if _, d := modern.EvaluateCriminalVisaImpact(misdRec[:1], modern.VisaCrimStrict, 30); d >= 0 {
		t.Fatalf("expected minor misdemeanor strict penalty < 0, got %v", d)
	}
	if blk, _ := modern.EvaluateCriminalVisaImpact(misdRec, modern.VisaCrimModerate, 30); !blk {
		t.Fatal("expected unexpunged organized felony to block moderate visa")
	}
	if _, d := modern.EvaluateCriminalVisaImpact(misdRec, modern.VisaCrimLenient, 30); d >= 0 {
		t.Fatalf("expected lenient violent/organized unexpunged penalty < 0, got %v", d)
	}
	// Wiring into ComputeSkilledWorkVisaOdds & ComputeStudentVisaOdds.
	if sk := modern.ComputeSkilledWorkVisaOdds(modern.SkilledVisaOddsInput{TargetISO3: "USA", VisaCrimStrict: modern.VisaCrimStrict, CriminalRecord: misdRec[1:], NowTick: 10}); sk.FinalOdds >= 0.40 {
		t.Fatalf("expected skilled visa odds reduced by felony record, got %+v", sk)
	}
	if st := modern.ComputeStudentVisaOdds(modern.StudentVisaOddsInput{TargetISO3: "USA", CriminalRecord: misdRec[1:], NowTick: 10}); st.FinalOdds >= 0.40 {
		t.Fatalf("expected student visa odds reduced by felony record, got %+v", st)
	}

	if blk, _ := modern.EvaluateCriminalCareerImpact([]modern.ConvictionRecord{{Class: modern.OffenseClassFelProperty}}, "defense", 1, false); !blk {
		t.Fatal("expected unexpunged property felony to hard-block defense sector")
	}
	if blk, _ := modern.EvaluateCriminalCareerImpact([]modern.ConvictionRecord{{Class: modern.OffenseClassFelWhiteCol}}, "tech", 4, false); !blk {
		t.Fatal("expected unexpunged white-collar felony to hard-block executive Rung 4")
	}
	if _, d := modern.EvaluateCriminalCareerImpact([]modern.ConvictionRecord{{Class: modern.OffenseClassMisdemeanor}}, "tech", 2, false); d >= 0 {
		t.Fatalf("expected misdemeanor hiring penalty at Rung 2, got %v", d)
	}
	if blk, d := modern.EvaluateCriminalCareerImpact([]modern.ConvictionRecord{{Class: modern.OffenseClassFelProperty}}, "retail", 1, true); blk || math.Abs(d-0.10) > 1e-6 {
		t.Fatalf("expected RAND +0.35 GED offset against -0.25 at Rung 1, got blk=%v d=%.6f", blk, d)
	}

	// 5. AutopilotPresetUnderworld vs cautious/balanced hard-exclusion.
	crimeCand := modern.DecisionCandidate{ID: "offense", Outcome: modern.OutcomeVector{NetWorthDeltaUSD: 500_000, LegalHazard: true}}
	underworldProf := modern.BuildCharacterProfile(modern.CharacterProfileInput{
		Person: modern.PersonComponent{AgeYears: 28, Autopilot: modern.AutopilotState{Enabled: true, Preset: modern.AutopilotPresetUnderworld}},
		Health: 90, Stress: 20, LiquidCashUSD: 1_000_000,
	})
	balancedProf := modern.BuildCharacterProfile(modern.CharacterProfileInput{
		Person: modern.PersonComponent{AgeYears: 28, Autopilot: modern.AutopilotState{Enabled: true, Preset: modern.AutopilotPresetBalanced}},
		Health: 90, Stress: 20, LiquidCashUSD: 1_000_000,
	})
	if modern.IsHardExcludedCandidate(underworldProf, crimeCand) {
		t.Fatal("expected underworld preset to permit LegalHazard offenses")
	}
	if sc := modern.ScoreCandidate(underworldProf, crimeCand); sc.Score <= 0 {
		t.Fatalf("expected positive ScoreCandidate under underworld preset, got %+v", sc)
	}
	if !modern.IsHardExcludedCandidate(balancedProf, crimeCand) {
		t.Fatal("expected balanced preset to hard-exclude LegalHazard offenses")
	}

	// 6. Scaled legal defense costs, parole odds, expungement odds, routines, archetypes, wear.
	if c := modern.ScaledLegalDefenseCostUSD(1, &modern.LegalCase{Class: modern.OffenseClassMisdemeanor}); c != 350_000 {
		t.Fatalf("expected $3,500 tier-1 misdemeanor defense fee, got %d", c)
	}
	if c := modern.ScaledLegalDefenseCostUSD(2, &modern.LegalCase{Class: modern.OffenseClassFelOrganized}); c != 4_500_000 {
		t.Fatalf("expected $45,000 tier-2 organized defense fee, got %d", c)
	}
	if c := modern.ScaledLegalDefenseCostUSD(1, nil); c != 2_500_000 {
		t.Fatalf("expected $25,000 tier-1 fallback defense fee, got %d", c)
	}
	if c := modern.ScaledLegalDefenseCostUSD(2, nil); c != 12_000_000 {
		t.Fatalf("expected $120,000 tier-2 fallback defense fee, got %d", c)
	}
	if c := modern.ScaledLegalDefenseCostUSD(2, &modern.LegalCase{Class: modern.OffenseClassFelProperty}); c != 2_000_000 {
		t.Fatalf("expected $20,000 tier-2 T1 felony defense fee, got %d", c)
	}
	if c := modern.ScaledLegalDefenseCostUSD(0, nil); c != 0 {
		t.Fatalf("expected $0 public defender fee, got %d", c)
	}
	if p := modern.ComputeParoleOdds(80, true, true, 2, 1, 0.25); p.FinalOdds <= 0.55 {
		t.Fatalf("expected parole odds boost with good behavior & counsel, got %+v", p)
	}
	waitM, feeUSD, _ := modern.ExpungementWaitAndFee(modern.OffenseClassFelOrganized)
	waitP, feeP, _ := modern.ExpungementWaitAndFee(modern.OffenseClassFelProperty)
	waitMisd, feeMisd, _ := modern.ExpungementWaitAndFee(modern.OffenseClassMisdemeanor)
	if waitM != 120 || feeUSD != 800_000 || waitP != 60 || feeP != 350_000 || waitMisd != 36 || feeMisd != 100_000 {
		t.Fatalf("unexpected expungement waits/fees: org=%d/%d prop=%d/%d misd=%d/%d", waitM, feeUSD, waitP, feeP, waitMisd, feeMisd)
	}
	if eOdds := modern.ComputeExpungementOdds(modern.ConvictionRecord{Class: modern.OffenseClassFelProperty}, 1, -20, false, false, 1); eOdds.FinalOdds <= 0 {
		t.Fatalf("expected valid low-rep expungement odds, got %+v", eOdds)
	}
	if eOdds := modern.ComputeExpungementOdds(modern.ConvictionRecord{Class: modern.OffenseClassFelProperty}, 2, 50, true, true, 2); eOdds.FinalOdds <= 0.60 {
		t.Fatalf("expected boosted expungement odds with counsel/rep/emp, got %+v", eOdds)
	}
	if len(modern.AllPrisonRoutines()) != 6 || modern.NormalizePrisonRoutine("bogus") != modern.PrisonRoutineYardPT {
		t.Fatal("unexpected prison routine helpers")
	}
	for _, tc := range []struct{ iso, reg, want string }{
		{"USA", "", "white_collar_ring"},
		{"MEX", "", "cartel"},
		{"RUS", "", "bratva_eurasian"},
		{"JPN", "", "triad_yakuza"},
		{"EST", "", "cyber_syndicate"},
		{"ITA", "europe", "mafia_camorra"},
		{"ARG", "latin_america_oceania", "cartel"},
		{"MNG", "east_asia", "triad_yakuza"},
	} {
		if got := modern.RegionalSyndicateArchetype(tc.iso, tc.reg); got != tc.want {
			t.Fatalf("RegionalSyndicateArchetype(%s, %s) = %q, want %q", tc.iso, tc.reg, got, tc.want)
		}
	}
	if modern.PrisonDailyWear(90) != -0.25 || modern.PrisonDailyWear(55) != -0.45 || modern.PrisonDailyWear(20) != -0.80 {
		t.Fatal("unexpected PrisonDailyWear buckets")
	}

	// 7. B6a Underworld caps & CircleForRelation mapping.
	ws := kernel.NewWorldState(17001, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
	p := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	f1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	s1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: p.ID, To: f1.ID, Kind: kernel.RelFixer})
	ws.Graph.Add(kernel.Relation{From: p.ID, To: s1.ID, Kind: kernel.RelSyndicateContact})
	tot, fix, syn := modern.CountUnderworldB6aContacts(ws, p.ID)
	if tot != 2 || fix != 1 || syn != 1 {
		t.Fatalf("CountUnderworldB6aContacts = (%d,%d,%d), want (2,1,1)", tot, fix, syn)
	}
	if modern.CountNonFamilyLivingContacts(ws, p.ID) != 2 {
		t.Fatalf("expected B6a contacts counted in CountNonFamilyLivingContacts")
	}
	if modern.MaxNonFamilyLivingContacts != 32 || modern.MaxUnderworldB6aContacts != 4 {
		t.Fatalf("unexpected B6a/total caps: %d / %d", modern.MaxUnderworldB6aContacts, modern.MaxNonFamilyLivingContacts)
	}
	if modern.CircleForRelation(&kernel.Relation{Kind: kernel.RelFixer}) != modern.CircleUseful ||
		modern.CircleForRelation(&kernel.Relation{Kind: kernel.RelSyndicateContact}) != modern.CircleUseful {
		t.Fatal("expected B6a relations to map to CircleUseful")
	}

	// 8. Pure booking/court/parole builders & exposure checks.
	if modern.FormatUSDDisplay(150_000) != "$1,500" || modern.FormatUSDDisplay(-2_500_000) != "-$25,000" {
		t.Fatalf("unexpected FormatUSDDisplay output: %q / %q", modern.FormatUSDDisplay(150_000), modern.FormatUSDDisplay(-2_500_000))
	}
	rng := kernel.NewRNG(170, 2)
	lc := modern.BuildLegalCase(rng, 10, modern.OffenseBurglary, modern.OffenseClassFelProperty, "USA", 1_200_000, 0, deu, false)
	if lc.BailUSD <= 0 || lc.TrialMonths <= 0 || lc.TrialTick != 12 {
		t.Fatalf("unexpected LegalCase: %+v", lc)
	}
	arrIntr := modern.BuildArrestBookingInterrupt(10, lc)
	crtIntr := modern.BuildCriminalCourtInterrupt(12, lc, 0.25)
	parIntr := modern.BuildPrisonParoleInterrupt(24, 12, 0.55)
	if len(arrIntr.Choices) != 3 || len(crtIntr.Choices) != 2 || len(parIntr.Choices) != 2 {
		t.Fatal("unexpected interrupt choice counts")
	}
	if !modern.IsPublicExpressionExposed("IRN", "", modern.BioSexMale, modern.GenderMan, modern.OrientHomo, false) {
		t.Fatal("expected exposed public expression in restrictive jurisdiction when not discreet")
	}
	if modern.IsPublicExpressionExposed("IRN", "", modern.BioSexMale, modern.GenderMan, modern.OrientHomo, true) {
		t.Fatal("expected DiscreetMode to suppress public expression exposure")
	}
	totC, felC := modern.CountActiveConvictions([]modern.ConvictionRecord{
		{Class: modern.OffenseClassMisdemeanor},
		{Class: modern.OffenseClassFelProperty, Expunged: true},
		{Class: modern.OffenseClassFelOrganized},
	})
	if totC != 2 || felC != 1 {
		t.Fatalf("CountActiveConvictions = (%d,%d), want (2,1)", totC, felC)
	}
}
