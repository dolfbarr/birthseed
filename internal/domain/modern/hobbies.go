package modern

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"worldline/internal/kernel"
)

// Canonical hobby domains, engagement tiers, disciplines, and anti-exploit limits (v0.11.2).
const (
	HobbyDomainSports = "sports"
	HobbyDomainArts   = "arts"
	HobbyDomainTech   = "tech"

	HobbyTierCasual      = "casual"
	HobbyTierCompetitive = "competitive"
	HobbyTierElite       = "elite"

	HobbyBasketball = "basketball"
	HobbyFootball   = "football"
	HobbyTennis     = "tennis"
	HobbySwimming   = "swimming"
	HobbyMusic      = "music"
	HobbyWriting    = "writing"
	HobbyDesign     = "design"
	HobbyCoding     = "coding"
	HobbyChess      = "chess"
	HobbyRobotics   = "robotics"

	MaxActiveHobbies          = 2
	HobbyCmdCooldownMonths    = 3
	PublishWorkCooldownMonths = 6
	CompetitionCooldownMonths = 6
)

// HobbySpec defines static metadata for one of the 10 canonical childhood-to-adult hobby disciplines.
type HobbySpec struct {
	Discipline string
	Domain     string
}

var canonicalHobbies = []HobbySpec{
	{Discipline: HobbyBasketball, Domain: HobbyDomainSports},
	{Discipline: HobbyFootball, Domain: HobbyDomainSports},
	{Discipline: HobbySwimming, Domain: HobbyDomainSports},
	{Discipline: HobbyTennis, Domain: HobbyDomainSports},
	{Discipline: HobbyDesign, Domain: HobbyDomainArts},
	{Discipline: HobbyMusic, Domain: HobbyDomainArts},
	{Discipline: HobbyWriting, Domain: HobbyDomainArts},
	{Discipline: HobbyChess, Domain: HobbyDomainTech},
	{Discipline: HobbyCoding, Domain: HobbyDomainTech},
	{Discipline: HobbyRobotics, Domain: HobbyDomainTech},
}

// HobbyRecord tracks progression, tier commitments, awards, and injury pauses for a single discipline.
type HobbyRecord struct {
	Discipline      string      `json:"discipline"`
	Domain          string      `json:"domain"`
	Tier            string      `json:"tier"`
	Skill           float64     `json:"skill"`
	Active          bool        `json:"active"`
	BandwidthCost   int         `json:"bandwidth_cost"`
	StartedTick     kernel.Tick `json:"started_tick,omitempty"`
	MonthsActive    int         `json:"months_active,omitempty"`
	AwardsCount     int         `json:"awards_count,omitempty"`
	ScholarshipFrac float64     `json:"scholarship_frac,omitempty"`
	PeakTier        string      `json:"peak_tier,omitempty"`
	InjuryPaused    bool        `json:"injury_paused,omitempty"`
}

// HobbiesComponent stores an actor's lifelong hobby records, published works, competition medals,
// earned athletic/STEM scholarships, pro-athlete peak history, and command cooldowns.
type HobbiesComponent struct {
	Hobbies             []HobbyRecord `json:"hobbies,omitempty"`
	PublishedWorks      int           `json:"published_works,omitempty"`
	CompetitionMedals   int           `json:"competition_medals,omitempty"`
	STEMScholarshipFrac float64       `json:"stem_scholarship_frac,omitempty"`
	ProAthletePeakRung  int           `json:"pro_athlete_peak_rung,omitempty"`
	LastHobbyCmdTick    kernel.Tick   `json:"last_hobby_cmd_tick,omitempty"`
	LastPublishTick     kernel.Tick   `json:"last_publish_tick,omitempty"`
	LastCompetitionTick kernel.Tick   `json:"last_competition_tick,omitempty"`
}

// HobbySpecFor returns static metadata for discipline if recognized.
func HobbySpecFor(discipline string) (HobbySpec, bool) {
	for _, s := range canonicalHobbies {
		if s.Discipline == discipline {
			return s, true
		}
	}
	return HobbySpec{}, false
}

// AllHobbyDisciplines returns the canonically ordered list of all 10 supported hobby disciplines.
func AllHobbyDisciplines() []string {
	out := make([]string, len(canonicalHobbies))
	for i, s := range canonicalHobbies {
		out[i] = s.Discipline
	}
	return out
}

// HobbyTierRank maps casual -> 1, competitive -> 2, elite -> 3.
func HobbyTierRank(tier string) int {
	switch tier {
	case HobbyTierCasual:
		return 1
	case HobbyTierCompetitive:
		return 2
	case HobbyTierElite:
		return 3
	default:
		return 0
	}
}

// HobbyTierBandwidth returns monthly bandwidth consumption (6 / 12 / 18 BW).
func HobbyTierBandwidth(tier string) int {
	switch tier {
	case HobbyTierElite:
		return 18
	case HobbyTierCompetitive:
		return 12
	case HobbyTierCasual:
		return 6
	default:
		return 6
	}
}

// HobbyTierMonthlySkillGain returns baseline monthly skill gain before aptitude rate scaling & soft caps.
func HobbyTierMonthlySkillGain(tier string) float64 {
	switch tier {
	case HobbyTierElite:
		return 1.35
	case HobbyTierCompetitive:
		return 1.00
	default:
		return 0.65
	}
}

// HobbySkillSoftCap returns the personal aptitude-driven soft cap (before diminishing returns) for domain.
func HobbySkillSoftCap(domain string, inn InnateAttributes, cong []string) float64 {
	n := inn.Normalized()
	switch domain {
	case HobbyDomainSports:
		capVal := SoftCapFor(n.Physique)
		if HasTrait(cong, CongSportsTalent) {
			capVal += 6.0
		}
		return clampApt(capVal, 35.0, 100.0)
	case HobbyDomainArts:
		avg := (n.Intellect + n.Charisma) / 2
		return SoftCapFor(avg)
	case HobbyDomainTech:
		return SoftCapFor(n.Intellect)
	default:
		return SoftCapFor(10)
	}
}

// HobbySkillRateMult returns the aptitude velocity multiplier for training inside domain.
func HobbySkillRateMult(domain string, inn InnateAttributes, cong []string) float64 {
	switch domain {
	case HobbyDomainSports:
		return PhysRateMult(inn, cong)
	case HobbyDomainArts:
		return 0.5*EduRateMult(inn, cong) + 0.5*SocialRateMult(inn, cong)
	case HobbyDomainTech:
		return EduRateMult(inn, cong)
	default:
		return 1.0
	}
}

// ActiveHobbiesBandwidth computes total ongoing monthly bandwidth committed to non-paused active hobbies.
func ActiveHobbiesBandwidth(hc *HobbiesComponent) int {
	if hc == nil {
		return 0
	}
	used := 0
	for _, r := range hc.Hobbies {
		if r.Active && !r.InjuryPaused {
			used += max(r.BandwidthCost, HobbyTierBandwidth(r.Tier))
		}
	}
	return used
}

// HobbyPassiveStressContribution routes active hobby stress buffering cleanly through PassiveStressBuffer
// (max +0.10 atten and +0.60 mainEffect inside v0.10.2 global caps) rather than stacking additive flat drains.
// When stress >= 70 during competitive/elite training, returns +0.5 competitive pressure offset.
func HobbyPassiveStressContribution(hc *HobbiesComponent, stress float64) (atten, mainEffect, highStressCompOffset float64) {
	if hc == nil {
		return 0, 0, 0
	}
	hasCompPressure := false
	for _, r := range hc.Hobbies {
		if !r.Active || r.InjuryPaused {
			continue
		}
		switch r.Domain {
		case HobbyDomainSports:
			atten += 0.06
			mainEffect += 0.35
		case HobbyDomainArts:
			atten += 0.05
			mainEffect += 0.25
		case HobbyDomainTech:
			atten += 0.04
			mainEffect += 0.20
		}
		if r.Tier == HobbyTierCompetitive || r.Tier == HobbyTierElite {
			hasCompPressure = true
		}
	}
	atten = math.Min(0.10, atten)
	mainEffect = math.Min(0.60, mainEffect)
	if hasCompPressure && stress >= 70.0 {
		highStressCompOffset = 0.5
	}
	return atten, mainEffect, highStressCompOffset
}

// HobbySportsHealthModifiers returns peak active non-paused sports log-odds deltas for Channel B Injury
// (positive) and Channel C Chronic NCD prevention (negative).
func HobbySportsHealthModifiers(hc *HobbiesComponent) (injuryLogOddsDelta, chronicNCDLogOddsDelta float64) {
	if hc == nil {
		return 0, 0
	}
	maxRank := 0
	for _, r := range hc.Hobbies {
		if !r.Active || r.InjuryPaused || r.Domain != HobbyDomainSports {
			continue
		}
		if rk := HobbyTierRank(r.Tier); rk > maxRank {
			maxRank = rk
		}
	}
	switch maxRank {
	case 3:
		return 0.65, -0.65
	case 2:
		return 0.35, -0.55
	case 1:
		return 0.15, -0.30
	default:
		return 0, 0
	}
}

// HobbyRecordScholarshipFrac evaluates athletic Bachelor's tuition waiver (0.0, 0.50, or 1.00)
// for a single sports hobby record based on real-world NCAA headcount vs. equivalency selectivity.
func HobbyRecordScholarshipFrac(r HobbyRecord) float64 {
	if r.Domain != HobbyDomainSports {
		return 0
	}
	switch r.Discipline {
	case HobbyBasketball:
		if r.Skill >= 65 && (HobbyTierRank(r.PeakTier) >= 2 || HobbyTierRank(r.Tier) >= 2) {
			return 1.0
		}
	case HobbyFootball, HobbyTennis, HobbySwimming:
		if r.Skill >= 72 || r.PeakTier == HobbyTierElite || r.Tier == HobbyTierElite {
			return 1.0
		}
		if r.Skill >= 58 {
			return 0.50
		}
	}
	return 0
}

// HobbyAthleticScholarshipFrac returns the highest Bachelor's tuition scholarship fraction (0.0, 0.50, 1.00)
// earned across athletic pathways and national/international STEM olympiad medals.
func HobbyAthleticScholarshipFrac(hc *HobbiesComponent) float64 {
	if hc == nil {
		return 0
	}
	best := clampApt(hc.STEMScholarshipFrac, 0, 1.0)
	for _, r := range hc.Hobbies {
		if sf := math.Max(r.ScholarshipFrac, HobbyRecordScholarshipFrac(r)); sf > best {
			best = sf
		}
	}
	return best
}

// ScholarshipDiscountWithHobbies combines birth/academic merit scholarships with earned youth athletic
// and STEM competition scholarships (applicable specifically to undergraduate Bachelor's degrees).
func ScholarshipDiscountWithHobbies(inn InnateAttributes, cong []string, edu, minEdu float64, degreeTier string, hc *HobbiesComponent) float64 {
	base := ScholarshipDiscount(inn, cong, edu, minEdu)
	if degreeTier == DegreeBachelors && hc != nil {
		if hobFrac := HobbyAthleticScholarshipFrac(hc); hobFrac > base {
			return hobFrac
		}
	}
	return base
}

// HobbyMaxSkillInDomain returns the highest skill accumulated across active or archived hobbies in domain.
func HobbyMaxSkillInDomain(hc *HobbiesComponent, domain string) float64 {
	if hc == nil {
		return 0
	}
	best := 0.0
	for _, r := range hc.Hobbies {
		if r.Domain == domain && r.Skill > best {
			best = r.Skill
		}
	}
	return best
}

// HobbySkill returns the recorded skill for a specific discipline (or 0 if absent).
func HobbySkill(hc *HobbiesComponent, discipline string) float64 {
	if hc == nil {
		return 0
	}
	for _, r := range hc.Hobbies {
		if r.Discipline == discipline {
			return r.Skill
		}
	}
	return 0
}

// HasHobbyPeakTier returns true if any hobby in domain reached at least minTier (or higher).
func HasHobbyPeakTier(hc *HobbiesComponent, domain, minTier string) bool {
	if hc == nil {
		return false
	}
	wantRank := HobbyTierRank(minTier)
	for _, r := range hc.Hobbies {
		if r.Domain == domain && (HobbyTierRank(r.PeakTier) >= wantRank || HobbyTierRank(r.Tier) >= wantRank) {
			return true
		}
	}
	return false
}

// HasTechHobbySynergy returns true when coding or robotics skill >= 65 and at least 1 competition medal is earned.
func HasTechHobbySynergy(hc *HobbiesComponent) bool {
	if hc == nil || hc.CompetitionMedals < 1 {
		return false
	}
	return HobbySkill(hc, HobbyCoding) >= 65 || HobbySkill(hc, HobbyRobotics) >= 65
}

// HasChessMasterSynergy returns true when chess skill reaches >= 78 (national master threshold).
func HasChessMasterSynergy(hc *HobbiesComponent) bool {
	return HobbySkill(hc, HobbyChess) >= 78
}

// ProAthleteMonthlyPerfDrag returns post-Age-30 physical senescence performance drag (-4/yr 30-33, -9/yr 34+).
func ProAthleteMonthlyPerfDrag(ageYears int) float64 {
	switch {
	case ageYears >= 34:
		return 9.0 / 12.0
	case ageYears >= 30:
		return 4.0 / 12.0
	default:
		return 0
	}
}

// IsProAthleteCareer reports whether careerDefID belongs to the active pro athlete ladder.
func IsProAthleteCareer(careerDefID string) bool {
	return strings.HasPrefix(careerDefID, "pro_athlete_")
}

// IsCoachingCareer reports whether careerDefID belongs to the pro coaching ladder.
func IsCoachingCareer(careerDefID string) bool {
	return careerDefID == "youth_coach" || careerDefID == "club_head_coach" || careerDefID == "national_team_coach"
}

// IsCreativeProCareer reports whether careerDefID belongs to the arts/writing creative ladder.
func IsCreativeProCareer(careerDefID string) bool {
	return careerDefID == "indie_creator" ||
		careerDefID == "published_author_musician" ||
		careerDefID == "acclaimed_creative_director" ||
		careerDefID == "cultural_icon"
}

// IsChessProCareer reports whether careerDefID belongs to the competitive chess ladder.
func IsChessProCareer(careerDefID string) bool {
	return careerDefID == "pro_chess_master" ||
		careerDefID == "chess_grandmaster" ||
		careerDefID == "world_chess_contender"
}

// IsSpecialHobbyCareer reports whether careerDefID requires dedicated hobby progression or pro transition.
func IsSpecialHobbyCareer(careerDefID string) bool {
	return IsProAthleteCareer(careerDefID) ||
		IsCoachingCareer(careerDefID) ||
		IsCreativeProCareer(careerDefID) ||
		IsChessProCareer(careerDefID)
}

// CoachingMonthsFromHistory returns total accumulated career months in the coaching track.
func CoachingMonthsFromHistory(effHist []TrackExperience) int {
	for _, h := range effHist {
		if h.TrackID == "coaching" {
			return h.TotalMonths
		}
	}
	return 0
}

// MeetsHobbyCareerGate checks whether an actor satisfies special entry prerequisites for pro sports, coaching,
// creative arts, or competitive chess careers. Non-special roles always return true.
func MeetsHobbyCareerGate(
	careerDefID string,
	ageYears int,
	rep float64,
	cha int,
	hasBachelors, mobilityImpaired bool,
	coachMonths int,
	hc *HobbiesComponent,
) (bool, string) {
	if !IsSpecialHobbyCareer(careerDefID) {
		return true, ""
	}
	if ageYears < 17 {
		return false, "age < 17"
	}
	sportsSk := HobbyMaxSkillInDomain(hc, HobbyDomainSports)
	artsSk := HobbyMaxSkillInDomain(hc, HobbyDomainArts)
	chessSk := HobbySkill(hc, HobbyChess)
	peakRung := 0
	works := 0
	medals := 0
	if hc != nil {
		peakRung = hc.ProAthletePeakRung
		works = hc.PublishedWorks
		medals = hc.CompetitionMedals
	}

	switch careerDefID {
	case "pro_athlete_rookie":
		if ageYears > 26 {
			return false, "pro athlete rookie window closes at age 26"
		}
		if mobilityImpaired {
			return false, "mobility impairment blocks active pro athlete career"
		}
		if sportsSk < 78 {
			return false, "requires sports hobby skill >= 78"
		}
		return true, ""
	case "pro_athlete_starter", "pro_athlete_allstar", "pro_athlete_legend":
		wantPeak := 1
		switch careerDefID {
		case "pro_athlete_allstar":
			wantPeak = 2
		case "pro_athlete_legend":
			wantPeak = 3
		}
		if ageYears >= 37 || mobilityImpaired || sportsSk < 78 || peakRung < wantPeak {
			return false, "requires prior pro athlete standing, sports skill >= 78, and physical eligibility"
		}
		return true, ""
	case "youth_coach":
		if ageYears < 18 {
			return false, "requires age 18+"
		}
		if peakRung >= 1 || (HasHobbyPeakTier(hc, HobbyDomainSports, HobbyTierElite) && hasBachelors) {
			return true, ""
		}
		return false, "requires former pro athlete history or elite youth squad + Bachelor's degree"
	case "club_head_coach":
		if ageYears < 18 || (peakRung < 2 && coachMonths < 60) {
			return false, "requires Pro Starter+ career or 5y coaching experience"
		}
		return true, ""
	case "national_team_coach":
		if ageYears < 18 || (peakRung < 2 && coachMonths < 60) || rep < 55 || cha < 12 {
			return false, "requires senior coaching record, Reputation >= 55, and Charisma >= 12"
		}
		return true, ""
	case "indie_creator":
		if ageYears < 18 || artsSk < 72 {
			return false, "requires age 18+ and arts hobby skill >= 72"
		}
		return true, ""
	case "published_author_musician":
		if ageYears < 18 || artsSk < 72 || works < 1 {
			return false, "requires arts skill >= 72 and 1+ published work"
		}
		return true, ""
	case "acclaimed_creative_director":
		if ageYears < 18 || artsSk < 72 || works < 2 {
			return false, "requires arts skill >= 72 and 2+ published works"
		}
		return true, ""
	case "cultural_icon":
		if ageYears < 18 || artsSk < 72 || works < 4 || rep < 65 {
			return false, "requires arts skill >= 72, 4+ published works, and Reputation >= 65"
		}
		return true, ""
	case "pro_chess_master":
		if ageYears < 18 || chessSk < 78 {
			return false, "requires age 18+ and chess skill >= 78"
		}
		return true, ""
	case "chess_grandmaster":
		if ageYears < 18 || chessSk < 86 {
			return false, "requires chess skill >= 86"
		}
		return true, ""
	case "world_chess_contender":
		if ageYears < 18 || chessSk < 94 || medals < 1 {
			return false, "requires chess skill >= 94 and competition medal"
		}
		return true, ""
	default:
		return true, ""
	}
}

// UpsertHobby inserts or updates a hobby record and keeps the slice canonically sorted by Discipline.
func UpsertHobby(hobbies []HobbyRecord, next HobbyRecord) []HobbyRecord {
	out := make([]HobbyRecord, 0, len(hobbies)+1)
	replaced := false
	for _, h := range hobbies {
		if h.Discipline == next.Discipline {
			out = append(out, next)
			replaced = true
		} else {
			out = append(out, h)
		}
	}
	if !replaced {
		out = append(out, next)
	}
	slices.SortFunc(out, func(a, b HobbyRecord) int {
		return cmp.Compare(a.Discipline, b.Discipline)
	})
	return out
}
