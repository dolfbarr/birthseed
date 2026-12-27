package modern

import (
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// v2.17.0 G1: Country-authentic secondary school tracks, cutoffs, selective magnet schools,
// high-stakes national entrance exams, cram-school retake years, club tournaments,
// homeschooling, clinical futoko school refusal, bullying reporting, and personal quirks.

// Country-authentic secondary pathway IDs stored in PersonComponent.SecondaryTrackID (omitempty).
const (
	SecTrackDACHGymnasium       = "dach_gymnasium"
	SecTrackDACHRealschule      = "dach_realschule"
	SecTrackDACHHauptschule     = "dach_hauptschule"
	SecTrackDACHAbendgymnasium  = "dach_abendgymnasium"
	SecTrackUKGrammarALevels    = "uk_grammar_alevels"
	SecTrackUKComprehensive     = "uk_comprehensive_alevels"
	SecTrackUKBTECApprentice    = "uk_btec_apprenticeship"
	SecTrackFRALyceeGeneral     = "fra_lycee_general"
	SecTrackFRALyceeTechno      = "fra_lycee_technologique"
	SecTrackFRALyceePro         = "fra_lycee_professionnel"
	SecTrackEAAcademicPrep      = "ea_academic_prep"
	SecTrackEAVocationalHS      = "ea_vocational_hs"
	SecTrackStandardAcademic    = "standard_academic"
	SecTrackStandardVocational  = "standard_vocational"
	SchoolEntryStandard         = "standard"
	SchoolEntryRedshirt         = "redshirt"
	SchoolEntryEarly            = "early_entry"
	MagnetGiftedScience         = "gifted_science"
	MagnetArts                  = "arts_magnet"
	MagnetSports                = "sports_magnet"
	HomeschoolPolicyLegal       = "legal"
	HomeschoolPolicyRestricted  = "restricted"
	ExamRetakeBWCost            = 16
	ExamRetakeDurationMonths    = 12
	ClubTournamentStageDistrict = 1
	ClubTournamentStageRegional = 2
	ClubTournamentStageNational = 3
)

// Personal taste & quirk tags (v2.17.0 G1).
const (
	QuirkCoffee       = "quirk:coffee"
	QuirkTea          = "quirk:tea"
	QuirkNightOwl     = "quirk:night_owl"
	QuirkEarlyBird    = "quirk:early_bird"
	QuirkBookworm     = "quirk:bookworm"
	QuirkThriftHunter = "quirk:thrift_hunter"
)

// Bullying reporting paths (v2.17.0 G1).
const (
	BullyPathReportPrincipal = "report_teacher_principal"
	BullyPathTellParents     = "tell_parents"
	BullyPathSchoolCounselor = "school_counselor"
	BullyPathBystanderSolid  = "bystander_solidarity"
	BullyPathRequestTransfer = "request_school_transfer"
)

// NationalExamDef describes a country's high-stakes university entrance examination.
type NationalExamDef struct {
	ID             string
	LocaleKey      string
	RetakeLabelKey string
	MinTier1Score  float64
	MinTier2Score  float64
	MinTier3Score  float64
	StressLoad     float64
}

// SchoolCalendarCutoffMonth returns the country academic-calendar school entry cutoff month (1..12).
// Sep 1 (9) for US/EU/RU/CN/default, Apr 1 (4) for JP, Mar 1 (3) for KR, Jan 1 (1) for Southern Hemisphere.
func SchoolCalendarCutoffMonth(iso3 string) int {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "JPN":
		return 4
	case "KOR":
		return 3
	case "AUS", "NZL", "BRA", "ARG", "CHL", "ZAF", "PER", "URY", "PRY", "BOL", "ECU", "SGP", "MYS", "IDN":
		return 1
	default:
		return 9
	}
}

// IsBorderBirthMonth reports whether birthMonth (1..12) falls in the border window just before
// or on the academic-calendar cutoff month where redshirting / early-entry decisions arise.
func IsBorderBirthMonth(iso3 string, birthMonth int) bool {
	if birthMonth < 1 || birthMonth > 12 {
		return false
	}
	cutoff := SchoolCalendarCutoffMonth(iso3)
	prev := cutoff - 1
	if prev < 1 {
		prev = 12
	}
	return birthMonth == cutoff || birthMonth == prev
}

// RelativeAgeAdvantage returns the peer relative-age bonus/penalty in [-0.06, +0.08]
// derived from birth month relative to the national academic cutoff and any entry choice.
func RelativeAgeAdvantage(iso3 string, birthMonth int, entryChoice string) float64 {
	if birthMonth < 1 || birthMonth > 12 {
		return 0
	}
	cutoff := SchoolCalendarCutoffMonth(iso3)
	// Months after cutoff: birthMonth == cutoff is oldest in cohort (+11m older than youngest).
	monthsAfterCutoff := (birthMonth - cutoff + 12) % 12
	// Map 0 (oldest, just after cutoff) -> +0.05, 11 (youngest, just before cutoff) -> -0.05.
	adv := (5.5 - float64(monthsAfterCutoff)) / 5.5 * 0.05
	switch strings.ToLower(strings.TrimSpace(entryChoice)) {
	case SchoolEntryRedshirt:
		adv += 0.04
	case SchoolEntryEarly:
		adv -= 0.04
	}
	return kernel.Clamp(adv, -0.06, 0.08)
}

// ShouldEnterPrimarySchoolAtTick evaluates whether a child crosses primary school entry at currentMonth (1..12)
// under the country's academic-calendar cutoff and optional redshirting / early-entry choice.
// Legacy fixtures with BirthMonth == 0 preserve exact birthday-only age-6 entry parity.
func ShouldEnterPrimarySchoolAtTick(pc PersonComponent, prevAge, age int, iso3 string, currentMonth int) bool {
	if pc.PrimaryEnrolled || pc.SchoolStatus == SchoolStatusCompleted {
		return false
	}
	if pc.BirthMonth < 1 || pc.BirthMonth > 12 {
		return prevAge < 6 && age >= 6
	}
	cutoff := SchoolCalendarCutoffMonth(iso3)
	targetAge := 6
	switch strings.ToLower(strings.TrimSpace(pc.SchoolEntryChoice)) {
	case SchoolEntryRedshirt:
		targetAge = 7
	case SchoolEntryEarly:
		targetAge = 5
	}
	if age > targetAge {
		return true
	}
	if age == targetAge && currentMonth == cutoff {
		return true
	}
	// If born before cutoff in same calendar year, enter at next cutoff tick once age >= targetAge.
	if age == targetAge && prevAge < targetAge && currentMonth >= cutoff {
		return true
	}
	return false
}

// IsValidSecondaryTrackID reports whether trackID is a recognized v2.17.0 country-authentic secondary track.
func IsValidSecondaryTrackID(trackID string) bool {
	switch trackID {
	case SecTrackDACHGymnasium, SecTrackDACHRealschule, SecTrackDACHHauptschule, SecTrackDACHAbendgymnasium,
		SecTrackUKGrammarALevels, SecTrackUKComprehensive, SecTrackUKBTECApprentice,
		SecTrackFRALyceeGeneral, SecTrackFRALyceeTechno, SecTrackFRALyceePro,
		SecTrackEAAcademicPrep, SecTrackEAVocationalHS,
		SecTrackStandardAcademic, SecTrackStandardVocational:
		return true
	default:
		return false
	}
}

// AssignCountrySecondaryTrack maps student academic standing, innate intellect, wealth tier, and schooling plan
// to the authentic national secondary track for iso3.
func AssignCountrySecondaryTrack(iso3 string, edu float64, inn InnateAttributes, wealthTier, schoolPlan string) string {
	n := inn.Normalized()
	score := edu + float64(n.Intellect-10)*1.6
	switch schoolPlan {
	case ChildSchoolPrivate:
		score += 8
	case ChildSchoolTutored:
		score += 4
	}
	switch wealthTier {
	case FamilyClassUltraWealthy, FamilyClassAffluent:
		score += 5
	case FamilyClassExtremePoverty:
		score -= 5
	}
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "DEU", "AUT", "CHE":
		if score >= 30 {
			return SecTrackDACHGymnasium
		}
		if score >= 19 {
			return SecTrackDACHRealschule
		}
		return SecTrackDACHHauptschule
	case "GBR":
		if score >= 34 {
			return SecTrackUKGrammarALevels
		}
		if score >= 20 {
			return SecTrackUKComprehensive
		}
		return SecTrackUKBTECApprentice
	case "FRA":
		if score >= 30 {
			return SecTrackFRALyceeGeneral
		}
		if score >= 20 {
			return SecTrackFRALyceeTechno
		}
		return SecTrackFRALyceePro
	case "CHN", "JPN", "KOR":
		if score >= 24 {
			return SecTrackEAAcademicPrep
		}
		return SecTrackEAVocationalHS
	default:
		if score >= 22 {
			return SecTrackStandardAcademic
		}
		return SecTrackStandardVocational
	}
}

// SecondaryTrackUniOddsDelta returns the university admissions weight modifier for a country-authentic secondary track.
func SecondaryTrackUniOddsDelta(secondaryTrackID string) float64 {
	switch secondaryTrackID {
	case SecTrackDACHGymnasium, SecTrackUKGrammarALevels, SecTrackFRALyceeGeneral, SecTrackEAAcademicPrep:
		return 0.08
	case SecTrackDACHAbendgymnasium, SecTrackUKComprehensive, SecTrackFRALyceeTechno, SecTrackStandardAcademic:
		return 0.03
	case SecTrackDACHRealschule:
		return -0.04
	case SecTrackDACHHauptschule, SecTrackUKBTECApprentice, SecTrackFRALyceePro, SecTrackEAVocationalHS:
		return -0.10
	default:
		return 0.0
	}
}

// CanEnrollAbendgymnasium reports whether a student in a non-Gymnasium DACH or vocational track
// can take the Abendgymnasium / Fachabitur late academic bridge.
func CanEnrollAbendgymnasium(iso3, secondaryTrackID string, ageYears int) bool {
	if ageYears < 16 {
		return false
	}
	c := strings.ToUpper(strings.TrimSpace(iso3))
	switch secondaryTrackID {
	case SecTrackDACHRealschule, SecTrackDACHHauptschule:
		return c == "DEU" || c == "AUT" || c == "CHE" || c == ""
	case SecTrackUKBTECApprentice, SecTrackFRALyceePro, SecTrackEAVocationalHS, SecTrackStandardVocational:
		return true
	default:
		return false
	}
}

// IsValidMagnetSchool reports whether kind is a valid selective magnet high-school specialization.
func IsValidMagnetSchool(kind string) bool {
	switch kind {
	case MagnetGiftedScience, MagnetArts, MagnetSports:
		return true
	default:
		return false
	}
}

// MagnetAdmissionOdds computes deterministic admission probability for selective magnet schools (ages 12-15)
// in pure log-odds space.
func MagnetAdmissionOdds(kind string, edu, health float64, inn InnateAttributes, cong []string, childhoodAct string) float64 {
	n := inn.Normalized()
	var factors []LogOddsFactor
	switch kind {
	case MagnetGiftedScience:
		factors = append(factors,
			LogOddsFactor{LabelKey: "modern.odds.education", LogOddsDelta: clampApt((edu-24.0)*0.065, -0.75, 1.65)},
			LogOddsFactor{LabelKey: "modern.odds.intellect", LogOddsDelta: clampApt(float64(n.Intellect-10)*0.20, -0.85, 1.40)},
		)
		if HasTrait(cong, CongProdigy) || HasTrait(cong, CongQuick) {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.aptitude", LogOddsDelta: 0.65})
		}
		if childhoodAct == ChildActOlympiad || childhoodAct == ChildActCoding {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.activity", LogOddsDelta: 0.55})
		}
	case MagnetArts:
		factors = append(factors,
			LogOddsFactor{LabelKey: "modern.odds.education", LogOddsDelta: clampApt((edu-20.0)*0.048, -0.60, 1.20)},
			LogOddsFactor{LabelKey: "modern.odds.charisma", LogOddsDelta: clampApt(float64(n.Charisma-10)*0.18, -0.75, 1.30)},
		)
		if childhoodAct == ChildActArts {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.activity", LogOddsDelta: 0.72})
		}
	case MagnetSports:
		factors = append(factors,
			LogOddsFactor{LabelKey: "modern.odds.health", LogOddsDelta: clampApt((health-65.0)*0.038, -0.70, 1.10)},
			LogOddsFactor{LabelKey: "modern.odds.physique", LogOddsDelta: clampApt(float64(n.Physique-10)*0.22, -0.85, 1.45)},
		)
		if HasTrait(cong, CongSportsTalent) {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.aptitude", LogOddsDelta: 0.80})
		}
		if childhoodAct == ChildActSports {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.activity", LogOddsDelta: 0.72})
		}
	default:
		return 0
	}
	return ComputeLogOddsProb(0.28, factors, 0.08, 0.94)
}

// MagnetMonthlyBonuses returns education velocity multiplier, hobby XP velocity multiplier,
// and university admission weight delta granted by a selective magnet high school.
func MagnetMonthlyBonuses(kind string) (eduMult, hobbyXPMult, uniWeightDelta float64) {
	switch kind {
	case MagnetGiftedScience:
		return 1.25, 1.15, 0.10
	case MagnetArts:
		return 1.10, 1.35, 0.08
	case MagnetSports:
		return 1.05, 1.40, 0.08
	default:
		return 1.0, 1.0, 0.0
	}
}

// NationalExamForISO returns the named country high-stakes university entrance exam definition.
func NationalExamForISO(iso3 string) NationalExamDef {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "CHN":
		return NationalExamDef{
			ID: "gaokao", LocaleKey: "modern.nat_exam.gaokao", RetakeLabelKey: "modern.retake.fudu",
			MinTier1Score: 84, MinTier2Score: 68, MinTier3Score: 50, StressLoad: 16,
		}
	case "KOR":
		return NationalExamDef{
			ID: "suneung", LocaleKey: "modern.nat_exam.suneung", RetakeLabelKey: "modern.retake.jaesu",
			MinTier1Score: 85, MinTier2Score: 68, MinTier3Score: 50, StressLoad: 16,
		}
	case "JPN":
		return NationalExamDef{
			ID: "kyotsu", LocaleKey: "modern.nat_exam.kyotsu", RetakeLabelKey: "modern.retake.ronin",
			MinTier1Score: 82, MinTier2Score: 66, MinTier3Score: 48, StressLoad: 14,
		}
	case "RUS":
		return NationalExamDef{
			ID: "ege", LocaleKey: "modern.nat_exam.ege", RetakeLabelKey: "modern.retake.cram_retake",
			MinTier1Score: 82, MinTier2Score: 65, MinTier3Score: 45, StressLoad: 13,
		}
	case "FRA":
		return NationalExamDef{
			ID: "bac", LocaleKey: "modern.nat_exam.bac", RetakeLabelKey: "modern.retake.cram_retake",
			MinTier1Score: 80, MinTier2Score: 64, MinTier3Score: 46, StressLoad: 12,
		}
	case "GBR":
		return NationalExamDef{
			ID: "alevels", LocaleKey: "modern.nat_exam.alevels", RetakeLabelKey: "modern.retake.cram_retake",
			MinTier1Score: 82, MinTier2Score: 65, MinTier3Score: 46, StressLoad: 12,
		}
	case "USA", "CAN":
		return NationalExamDef{
			ID: "sat_act", LocaleKey: "modern.nat_exam.sat_act", RetakeLabelKey: "modern.retake.cram_retake",
			MinTier1Score: 82, MinTier2Score: 65, MinTier3Score: 45, StressLoad: 11,
		}
	default:
		return NationalExamDef{
			ID: "national_exam", LocaleKey: "modern.nat_exam.generic", RetakeLabelKey: "modern.retake.cram_retake",
			MinTier1Score: 80, MinTier2Score: 64, MinTier3Score: 45, StressLoad: 11,
		}
	}
}

// ComputeNationalExamScore calculates a deterministic 0..100 entrance exam percentile score.
func ComputeNationalExamScore(
	edu, stress float64,
	inn InnateAttributes,
	cong []string,
	magnetSchool, secondaryTrackID string,
	retakeCount int,
	relAgeAdv float64,
	noiseMinus1To1 float64,
) float64 {
	n := inn.Normalized()
	score := 22.0 + edu*0.92 + float64(n.Intellect-10)*2.2 + float64(n.Willpower-10)*0.8
	if HasTrait(cong, CongProdigy) {
		score += 10.0
	} else if HasTrait(cong, CongQuick) {
		score += 5.0
	}
	if magnetSchool == MagnetGiftedScience {
		score += 6.0
	} else if magnetSchool != "" {
		score += 3.0
	}
	score += SecondaryTrackUniOddsDelta(secondaryTrackID) * 50.0
	score += relAgeAdv * 45.0
	if retakeCount > 0 {
		score += math.Min(float64(retakeCount)*11.0, 22.0)
	}
	if stress >= 80 {
		score -= 9.0
	} else if stress >= 65 {
		score -= 4.0
	}
	score += kernel.Clamp(noiseMinus1To1, -1.0, 1.0) * 6.0
	return kernel.Clamp(math.Round(score*10.0)/10.0, 5.0, 100.0)
}

// MaxUniTierForExamScore returns the highest domestic InstitutionTier unlocked by a national exam score.
func MaxUniTierForExamScore(exam NationalExamDef, score float64) InstitutionTier {
	switch {
	case score >= exam.MinTier1Score:
		return UniTier1GlobalElite
	case score >= exam.MinTier2Score:
		return UniTier2NationalFlagship
	case score >= exam.MinTier3Score:
		return UniTier3StandardRegional
	default:
		return UniTier4OpenUnderresourced
	}
}

// ExamScoreUniOddsDelta converts an existing NationalExamScore into a smooth admission odds delta
// for targetTier so strong exam scores reward Tier 1/2 entry and retake years meaningfully uplift odds.
func ExamScoreUniOddsDelta(exam NationalExamDef, score float64, targetTier InstitutionTier) float64 {
	if score <= 0 {
		return 0
	}
	switch targetTier {
	case UniTier1GlobalElite:
		return kernel.Clamp((score-exam.MinTier1Score)*0.010, -0.22, 0.16)
	case UniTier2NationalFlagship:
		return kernel.Clamp((score-exam.MinTier2Score)*0.008, -0.14, 0.14)
	case UniTier3StandardRegional:
		return kernel.Clamp((score-exam.MinTier3Score)*0.006, -0.06, 0.10)
	default:
		return 0.04
	}
}

// ClubTournamentLabelKey returns the country/activity authentic high-school tournament name key.
func ClubTournamentLabelKey(iso3, activity string) string {
	c := strings.ToUpper(strings.TrimSpace(iso3))
	if activity == ChildActOlympiad || activity == ChildActCoding {
		return "modern.tournament.academic_olympiad"
	}
	if activity == ChildActArts {
		return "modern.tournament.arts_showcase"
	}
	if c == "JPN" {
		return "modern.tournament.koshien_interhigh"
	}
	return "modern.tournament.varsity_nationals"
}

// ClubTournamentAdvanceOdds computes the probability of advancing past stage (1=district, 2=regional, 3=national).
func ClubTournamentAdvanceOdds(stage int, activity string, edu, health float64, inn InnateAttributes, hobbySkill float64, magnet string) float64 {
	n := inn.Normalized()
	base := 0.62 - float64(max(stage-1, 0))*0.15
	switch activity {
	case ChildActSports:
		base += clampApt(float64(n.Physique-10)*0.035, -0.15, 0.25)
		base += clampApt((health-70)*0.004, -0.10, 0.12)
		if magnet == MagnetSports {
			base += 0.12
		}
	case ChildActOlympiad, ChildActCoding:
		base += clampApt(float64(n.Intellect-10)*0.035, -0.15, 0.25)
		base += clampApt((edu-30)*0.005, -0.10, 0.15)
		if magnet == MagnetGiftedScience {
			base += 0.12
		}
	default:
		base += clampApt(float64(n.Charisma-10)*0.030, -0.12, 0.22)
		if magnet == MagnetArts {
			base += 0.12
		}
	}
	base += clampApt(hobbySkill*0.003, 0, 0.18)
	return kernel.Clamp(base, 0.12, 0.92)
}

// HomeschoolPolicyForISO returns "legal" or "restricted" (medical exemption only) for iso3.
func HomeschoolPolicyForISO(iso3 string) string {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "DEU", "SWE", "JPN", "KOR", "CHN", "GRC", "BRA", "NLD", "ESP", "TUR":
		return HomeschoolPolicyRestricted
	default:
		return HomeschoolPolicyLegal
	}
}

// CanHomeschool reports whether homeschooling is legally allowed in iso3 given medicalExemption.
func CanHomeschool(iso3 string, medicalExemption bool) bool {
	if medicalExemption {
		return true
	}
	return HomeschoolPolicyForISO(iso3) == HomeschoolPolicyLegal
}

// FutokoTriggerHazard returns the monthly hazard of clinical school refusal (futoko), distinct from truancy.
func FutokoTriggerHazard(stress float64, hasAnxietyOrDep bool, iso3 string) float64 {
	if stress < 68 && !hasAnxietyOrDep {
		return 0
	}
	h := 0.0
	if stress >= 68 {
		h += (stress - 65.0) * 0.0018
	}
	if hasAnxietyOrDep {
		h += 0.025
	}
	if strings.EqualFold(iso3, "JPN") || strings.EqualFold(iso3, "KOR") {
		h *= 1.35
	}
	return kernel.Clamp(h, 0, 0.14)
}

// BullyingResolutionOdds computes the resolution probability for a student bullying reporting path
// scaled by country institutional RuleOfLaw, school tier, and student charisma.
func BullyingResolutionOdds(path string, ruleOfLaw float64, schoolPlan string, charisma int) float64 {
	rol := kernel.Clamp(ruleOfLaw, 0.1, 1.0)
	tierBonus := 0.0
	switch schoolPlan {
	case ChildSchoolPrivate:
		tierBonus = 0.08
	case ChildSchoolTutored:
		tierBonus = 0.03
	}
	var base float64
	switch path {
	case BullyPathReportPrincipal:
		base = 0.32 + rol*0.42 + tierBonus
	case BullyPathTellParents:
		base = 0.45 + rol*0.28 + tierBonus
	case BullyPathSchoolCounselor:
		base = 0.38 + rol*0.38 + tierBonus
	case BullyPathBystanderSolid:
		base = 0.40 + float64(charisma-10)*0.03 + rol*0.18
	case BullyPathRequestTransfer:
		base = 0.65 + rol*0.20 + tierBonus
	default:
		base = 0.35
	}
	return kernel.Clamp(base, 0.15, 0.95)
}

// AllPersonalQuirkTags returns all 6 canonical personal taste & quirk tags.
func AllPersonalQuirkTags() []string {
	return []string{
		QuirkCoffee,
		QuirkTea,
		QuirkNightOwl,
		QuirkEarlyBird,
		QuirkBookworm,
		QuirkThriftHunter,
	}
}

// SampleYouthQuirkTags deterministically assigns 1-2 personal taste/quirk tags for ages 10-16.
func SampleYouthQuirkTags(iso3 string, traits []string, rng *kernel.RNG) []string {
	if rng == nil {
		return nil
	}
	out := make([]string, 0, 2)
	// Beverage preference: tea more common in East/South Asia & UK, coffee elsewhere.
	teaBias := 0.38
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "CHN", "JPN", "IND", "GBR", "TUR", "RUS", "LKA", "KEN", "MAR":
		teaBias = 0.68
	}
	if rng.Float64() < teaBias {
		out = append(out, QuirkTea)
	} else {
		out = append(out, QuirkCoffee)
	}
	// Second quirk: chronotype or habit.
	candidates := []string{QuirkNightOwl, QuirkEarlyBird, QuirkBookworm, QuirkThriftHunter}
	if slices.Contains(traits, "disciplined") || slices.Contains(traits, "ambitious") {
		candidates = append(candidates, QuirkEarlyBird)
	}
	if slices.Contains(traits, "curious") || slices.Contains(traits, "analytical") {
		candidates = append(candidates, QuirkBookworm)
	}
	if slices.Contains(traits, "frugal") {
		candidates = append(candidates, QuirkThriftHunter)
	}
	pick := candidates[rng.IntN(len(candidates))]
	if !slices.Contains(out, pick) {
		out = append(out, pick)
	}
	return out
}
