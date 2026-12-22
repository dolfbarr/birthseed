package modern

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestV2170SchoolTrackingCutoffsExamsAndBullying(t *testing.T) {
	t.Parallel()

	// 1. Academic calendar cutoffs & relative-age advantage.
	if got := SchoolCalendarCutoffMonth("JPN"); got != 4 {
		t.Fatalf("JPN cutoff=%d, want 4", got)
	}
	if got := SchoolCalendarCutoffMonth("KOR"); got != 3 {
		t.Fatalf("KOR cutoff=%d, want 3", got)
	}
	if got := SchoolCalendarCutoffMonth("AUS"); got != 1 {
		t.Fatalf("AUS cutoff=%d, want 1", got)
	}
	if got := SchoolCalendarCutoffMonth("USA"); got != 9 {
		t.Fatalf("USA cutoff=%d, want 9", got)
	}
	if !IsBorderBirthMonth("USA", 8) || !IsBorderBirthMonth("USA", 9) || IsBorderBirthMonth("USA", 3) || IsBorderBirthMonth("USA", 0) {
		t.Fatal("unexpected IsBorderBirthMonth results")
	}
	if !IsBorderBirthMonth("AUS", 12) || !IsBorderBirthMonth("AUS", 1) {
		t.Fatal("expected Dec/Jan border birth months for AUS")
	}
	advOld := RelativeAgeAdvantage("USA", 9, SchoolEntryStandard)
	advYoung := RelativeAgeAdvantage("USA", 8, SchoolEntryStandard)
	advRedshirt := RelativeAgeAdvantage("USA", 8, SchoolEntryRedshirt)
	advEarly := RelativeAgeAdvantage("USA", 9, SchoolEntryEarly)
	if advOld <= advYoung || advRedshirt <= advYoung || advEarly >= advOld {
		t.Fatalf("unexpected relative age ordering: old=%.3f young=%.3f red=%.3f early=%.3f", advOld, advYoung, advRedshirt, advEarly)
	}
	if RelativeAgeAdvantage("USA", 0, "") != 0 {
		t.Fatal("expected 0 relative age advantage when BirthMonth == 0")
	}
	// Primary entry check with cutoff & legacy BirthMonth==0 fallback.
	if !ShouldEnterPrimarySchoolAtTick(PersonComponent{}, 5, 6, "USA", 5) {
		t.Fatal("expected legacy BirthMonth==0 fallback at age 5->6")
	}
	pcJP := PersonComponent{BirthMonth: 5}
	if ShouldEnterPrimarySchoolAtTick(pcJP, 5, 6, "JPN", 3) {
		t.Fatal("expected JPN child not to enter before Apr cutoff")
	}
	if !ShouldEnterPrimarySchoolAtTick(pcJP, 6, 6, "JPN", 4) {
		t.Fatal("expected JPN child to enter at Apr cutoff")
	}
	pcRed := PersonComponent{BirthMonth: 8, SchoolEntryChoice: SchoolEntryRedshirt}
	if ShouldEnterPrimarySchoolAtTick(pcRed, 6, 6, "USA", 9) {
		t.Fatal("expected redshirted child not to enter at age 6")
	}
	if !ShouldEnterPrimarySchoolAtTick(pcRed, 6, 7, "USA", 9) {
		t.Fatal("expected redshirted child to enter at age 7 Sep cutoff")
	}
	pcEarly := PersonComponent{BirthMonth: 9, SchoolEntryChoice: SchoolEntryEarly}
	if !ShouldEnterPrimarySchoolAtTick(pcEarly, 4, 5, "USA", 9) {
		t.Fatal("expected early-entry child to enter at age 5 Sep cutoff")
	}

	// 2. Country-authentic secondary tracks & Abendgymnasium bridge.
	innHigh := InnateAttributes{Intellect: 16, Physique: 12, Charisma: 12, Willpower: 12}
	innLow := InnateAttributes{Intellect: 7, Physique: 10, Charisma: 10, Willpower: 10}
	if tr := AssignCountrySecondaryTrack("DEU", 35, innHigh, FamilyClassMiddleClass, ChildSchoolPublic); tr != SecTrackDACHGymnasium {
		t.Fatalf("DEU high track=%s", tr)
	}
	if tr := AssignCountrySecondaryTrack("DEU", 10, innLow, FamilyClassExtremePoverty, ChildSchoolPublic); tr != SecTrackDACHHauptschule {
		t.Fatalf("DEU low track=%s", tr)
	}
	if tr := AssignCountrySecondaryTrack("GBR", 35, innHigh, FamilyClassAffluent, ChildSchoolPrivate); tr != SecTrackUKGrammarALevels {
		t.Fatalf("GBR high track=%s", tr)
	}
	if tr := AssignCountrySecondaryTrack("FRA", 35, innHigh, FamilyClassMiddleClass, ChildSchoolTutored); tr != SecTrackFRALyceeGeneral {
		t.Fatalf("FRA high track=%s", tr)
	}
	if tr := AssignCountrySecondaryTrack("CHN", 35, innHigh, FamilyClassMiddleClass, ChildSchoolPublic); tr != SecTrackEAAcademicPrep {
		t.Fatalf("CHN high track=%s", tr)
	}
	if tr := AssignCountrySecondaryTrack("CHN", 10, innLow, FamilyClassExtremePoverty, ChildSchoolPublic); tr != SecTrackEAVocationalHS {
		t.Fatalf("CHN low track=%s", tr)
	}
	if !IsValidSecondaryTrackID(SecTrackDACHAbendgymnasium) || IsValidSecondaryTrackID("unknown") {
		t.Fatal("unexpected IsValidSecondaryTrackID")
	}
	if !CanEnrollAbendgymnasium("DEU", SecTrackDACHRealschule, 17) || CanEnrollAbendgymnasium("DEU", SecTrackDACHGymnasium, 17) || CanEnrollAbendgymnasium("DEU", SecTrackDACHRealschule, 14) {
		t.Fatal("unexpected CanEnrollAbendgymnasium")
	}

	// 3. Magnet schools & national exams.
	if !IsValidMagnetSchool(MagnetGiftedScience) || IsValidMagnetSchool("bogus") {
		t.Fatal("unexpected IsValidMagnetSchool")
	}
	if MagnetAdmissionOdds(MagnetGiftedScience, 40, 80, innHigh, []string{CongProdigy}, ChildActOlympiad) <= 0.50 {
		t.Fatal("expected strong gifted_science odds for prodigy olympiad student")
	}
	if MagnetAdmissionOdds(MagnetArts, 30, 80, innHigh, nil, ChildActArts) <= 0.25 {
		t.Fatal("expected viable arts_magnet odds")
	}
	if MagnetAdmissionOdds(MagnetSports, 25, 90, innHigh, []string{CongSportsTalent}, ChildActSports) <= 0.50 {
		t.Fatal("expected strong sports_magnet odds")
	}
	for _, kind := range []string{MagnetGiftedScience, MagnetArts, MagnetSports, ""} {
		em, hm, uw := MagnetMonthlyBonuses(kind)
		if em < 1.0 || hm < 1.0 || uw < 0 {
			t.Fatalf("bad magnet bonuses for %q: %v %v %v", kind, em, hm, uw)
		}
	}
	for _, iso := range []string{"CHN", "KOR", "JPN", "RUS", "FRA", "GBR", "USA", "BRA"} {
		ex := NationalExamForISO(iso)
		if ex.ID == "" || ex.LocaleKey == "" || ex.RetakeLabelKey == "" {
			t.Fatalf("incomplete NationalExamForISO(%s): %+v", iso, ex)
		}
		sc0 := ComputeNationalExamScore(55, 40, innHigh, []string{CongQuick}, MagnetGiftedScience, SecTrackEAAcademicPrep, 0, 0.04, 0)
		sc1 := ComputeNationalExamScore(55, 40, innHigh, []string{CongQuick}, MagnetGiftedScience, SecTrackEAAcademicPrep, 1, 0.04, 0)
		if sc1 <= sc0 && sc0 < 100 {
			t.Fatalf("expected retake uplift: sc0=%.1f sc1=%.1f", sc0, sc1)
		}
		if MaxUniTierForExamScore(ex, 95) != UniTier1GlobalElite || MaxUniTierForExamScore(ex, 30) != UniTier4OpenUnderresourced {
			t.Fatalf("unexpected MaxUniTierForExamScore for %s", iso)
		}
		if ExamScoreUniOddsDelta(ex, 95, UniTier1GlobalElite) <= ExamScoreUniOddsDelta(ex, 50, UniTier1GlobalElite) {
			t.Fatalf("expected higher exam score to raise Tier 1 odds in %s", iso)
		}
	}

	// 4. Club tournaments, homeschooling, futoko, bullying, quirks.
	if ClubTournamentLabelKey("JPN", ChildActSports) != "modern.tournament.koshien_interhigh" {
		t.Fatal("expected Koshien label for JPN sports")
	}
	if ClubTournamentAdvanceOdds(1, ChildActSports, 40, 90, innHigh, 60, MagnetSports) <= ClubTournamentAdvanceOdds(3, ChildActSports, 40, 90, innHigh, 60, MagnetSports) {
		t.Fatal("expected national stage harder than district stage")
	}
	if !CanHomeschool("USA", false) || CanHomeschool("DEU", false) || !CanHomeschool("DEU", true) {
		t.Fatal("unexpected homeschool legality")
	}
	if FutokoTriggerHazard(30, false, "JPN") != 0 || FutokoTriggerHazard(85, true, "JPN") <= FutokoTriggerHazard(85, true, "USA") {
		t.Fatal("unexpected futoko trigger hazard")
	}
	for _, bp := range []string{BullyPathReportPrincipal, BullyPathTellParents, BullyPathSchoolCounselor, BullyPathBystanderSolid, BullyPathRequestTransfer, "other"} {
		if p := BullyingResolutionOdds(bp, 0.85, ChildSchoolPrivate, 14); p < 0.15 || p > 0.95 {
			t.Fatalf("bullying odds out of bounds for %s: %v", bp, p)
		}
	}
	rng := kernel.SplitRNG(42, "quirks", 1, 120)
	qs := SampleYouthQuirkTags("JPN", []string{"curious", "disciplined"}, rng)
	if len(qs) < 1 || len(AllPersonalQuirkTags()) != 6 {
		t.Fatalf("unexpected quirks: %v", qs)
	}
}

func TestV2170HigherEdResearchExamsAndMilitaryDomain(t *testing.T) {
	t.Parallel()

	// G2: StudyMode, credit carryover, exchange, named research & h-index.
	if !IsValidStudyMode("") || !IsValidStudyMode(StudyModePartTimeEvening) || !IsValidStudyMode(StudyModeOpenUniversity) || IsValidStudyMode("bogus") {
		t.Fatal("unexpected IsValidStudyMode")
	}
	if StudyModeDurationMult(StudyModePartTimeEvening) != 1.5 || StudyModeDurationMult(StudyModeFullTime) != 1.0 {
		t.Fatal("unexpected StudyModeDurationMult")
	}
	if bw := StudyModeBandwidthCost(18, StudyModePartTimeEvening); bw < 8 || bw > 12 {
		t.Fatalf("part-time BW=%d outside 8..12", bw)
	}
	if bw := StudyModeBandwidthCost(18, StudyModeOpenUniversity); bw < 8 || bw > 12 {
		t.Fatalf("open uni BW=%d outside 8..12", bw)
	}
	if StudyModeWorkingDropoutMult(StudyModePartTimeEvening) != 0.50 || StudyModeWorkingDropoutMult(StudyModeFullTime) != 1.0 {
		t.Fatal("unexpected StudyModeWorkingDropoutMult")
	}
	if !SeniorAuditorTuitionWaiver("USA", 68, StudyModeOpenUniversity) || SeniorAuditorTuitionWaiver("USA", 60, StudyModeOpenUniversity) {
		t.Fatal("unexpected SeniorAuditorTuitionWaiver")
	}
	creds := RecordDroppedDegreeCredits(nil, "cs_ict", 24)
	if save, src := ComputeCreditCarryoverMonths(creds, "cs_ict", 48); save != 18 || src != "cs_ict" {
		t.Fatalf("same-faculty carryover got (%d,%s), want (18,cs_ict)", save, src)
	}
	if save, src := ComputeCreditCarryoverMonths(creds, "natural_sciences", 48); save != 12 || src != "cs_ict" {
		t.Fatalf("adjacent-faculty carryover got (%d,%s), want (12,cs_ict)", save, src)
	}
	if SemesterExchangeProgramKey("DEU", "FRA") != "erasmus" || SemesterExchangeProgramKey("USA", "JPN") != "bilateral" {
		t.Fatal("unexpected SemesterExchangeProgramKey")
	}
	if SemesterExchangeStipendUSD("DEU", "FRA") <= SemesterExchangeStipendUSD("USA", "JPN") {
		t.Fatal("expected Erasmus stipend >= bilateral")
	}
	recs := []ResearchRecord{
		{ID: "p1", Title: DefaultResearchTopicForFaculty("cs_ict"), Field: "cs_ict", JournalTier: 1, Citations: 12},
		{ID: "p2", Title: "t2", Field: "cs_ict", JournalTier: 2, Citations: 5, IsThesis: true},
		{ID: "p3", Title: "t3", Field: "cs_ict", JournalTier: 3, Citations: 1},
	}
	if h := ComputeHIndex(recs); h != 2 {
		t.Fatalf("h-index=%d, want 2", h)
	}
	rng := kernel.SplitRNG(77, "cites", 1, 240)
	added, nextH := TickResearchCitations(recs, 60, rng)
	if added <= 0 || nextH < 2 {
		t.Fatalf("expected citation accrual, added=%d nextH=%d", added, nextH)
	}
	if ResearchAcademicHiringBonus(recs, nextH) <= 0 {
		t.Fatal("expected positive academic hiring bonus")
	}
	if JournalTierForRoll(85, 16, true, 0.05) != 1 || JournalTierForRoll(50, 10, false, 0.95) != 3 {
		t.Fatal("unexpected JournalTierForRoll")
	}

	// G3: Localized exams, civil service, commodity cycle, foreign relicensing adaptation.
	if LocalizedLicenseExamKey("medical_board_license", "USA") != "modern.license_exam.usmle" ||
		LocalizedLicenseExamKey("bar_exam_license", "DEU") != "modern.license_exam.staatsexamen" ||
		LocalizedLicenseExamKey("teaching_license", "GBR") != "modern.license_exam.qts" {
		t.Fatal("unexpected LocalizedLicenseExamKey")
	}
	for _, iso := range []string{"CHN", "IND", "KOR", "FRA", "USA", "JPN", "BRA"} {
		cs := CivilServiceExamForISO(iso)
		if cs.ID == "" || cs.FeeUSD <= 0 || cs.BaseOdds <= 0 {
			t.Fatalf("bad CivilServiceExamForISO(%s): %+v", iso, cs)
		}
	}
	if !IsCommodityIndexedTrack("mining", "energy") || !IsCommodityIndexedTrack("agritech", "consumer") || IsCommodityIndexedTrack("tech", "tech") {
		t.Fatal("unexpected IsCommodityIndexedTrack")
	}
	if got := ApplyCommodityCycleToAmount(1_000_000, 1.20); got != 1_200_000 {
		t.Fatalf("ApplyCommodityCycleToAmount=%d, want 1200000", got)
	}
	if reqB2, mo := ForeignRelicensingAdaptationPolicy("USA", "DEU", "medical_board_license"); !reqB2 || mo != 12 {
		t.Fatalf("USA->DEU medical adaptation=(%v,%d), want (true,12)", reqB2, mo)
	}
	if reqB2, mo := ForeignRelicensingAdaptationPolicy("USA", "DEU", "bar_exam_license"); !reqB2 || mo != 6 {
		t.Fatalf("USA->DEU bar adaptation=(%v,%d), want (true,6)", reqB2, mo)
	}
	if reqB2, mo := ForeignRelicensingAdaptationPolicy("DEU", "FRA", "medical_board_license"); reqB2 || mo != 0 {
		t.Fatalf("DEU->FRA auto recognition should need no adaptation, got (%v,%d)", reqB2, mo)
	}
	if !HasHostLanguageB2(map[string]float64{LangGerman: 65}, "DEU") || HasHostLanguageB2(map[string]float64{LangGerman: 40}, "DEU") {
		t.Fatal("unexpected HasHostLanguageB2")
	}

	// G4: Military academies, officer promotion boards, aviator ATPL, 20-year pension, survivor gratuity.
	if _, ok := MilitaryAcademyForISO("CRI"); ok {
		t.Fatal("expected CRI (NoStandingArmy) to have no military academy")
	}
	for _, iso := range []string{"USA", "KOR", "JPN", "CHN", "RUS", "GBR", "FRA", "DEU"} {
		acad, ok := MilitaryAcademyForISO(iso)
		if !ok || acad.DurationMonths <= 0 || acad.ObligationMonths < 60 {
			t.Fatalf("unexpected academy for %s: ok=%v %+v", iso, ok, acad)
		}
	}
	if !IsCommissionedOfficerRole("military_aviator") || IsCommissionedOfficerRole("enlisted_specialist") {
		t.Fatal("unexpected IsCommissionedOfficerRole")
	}
	if OfficerBoardWindowMonths(1) != 36 || OfficerBoardWindowMonths(3) != 48 || OfficerBoardWindowMonths(5) != 60 {
		t.Fatal("unexpected OfficerBoardWindowMonths")
	}
	inn := InnateAttributes{Intellect: 14, Willpower: 14}
	if OfficerBoardPromotionOdds(1, 80, 70, 50, inn, true) <= OfficerBoardPromotionOdds(5, 45, 50, 10, inn, false) {
		t.Fatal("expected O-1 strong performer to out-promote O-5 weak performer")
	}
	ms := &MilitaryCareerState{
		AviationDutyMonths:     60,
		PensionVested:          true,
		PensionBaseMonthlyReal: 1_000_000,
		PensionReplacementPct:  ComputeMilitaryPensionReplacement(240),
	}
	if !HasMilitaryAviatorATPLCredit(ms) {
		t.Fatal("expected ATPL credit at 60m aviation duty")
	}
	if ms.PensionReplacementPct != 0.40 || ComputeMilitaryPensionReplacement(360) != 0.50 || ComputeMilitaryPensionReplacement(239) != 0 {
		t.Fatalf("unexpected military pension replacement: 240m=%.2f 360m=%.2f", ms.PensionReplacementPct, ComputeMilitaryPensionReplacement(360))
	}
	if nom := MilitaryPensionMonthlyNominal(ms, 1.25, 1.0); nom != 500_000 {
		t.Fatalf("expected CPI-indexed pension 500000, got %d", nom)
	}
	if buyout := MilitaryAcademyBuyoutLocal(40, 500_000); buyout != 6_000_000 {
		t.Fatalf("buyout=%d, want 6000000", buyout)
	}
	lump, stip := LineOfDutySurvivorGratuityLocal(800_000, 500_000)
	if lump != 9_600_000 || stip != 320_000 {
		t.Fatalf("survivor gratuity=(%d,%d), want (9600000,320000)", lump, stip)
	}
}
