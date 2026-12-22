package modern

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Canonical hobby domains, engagement tiers, disciplines, and anti-exploit limits (v0.11.2).
const (
	HobbyDomainSports         = "sports"
	HobbyDomainArts           = "arts"
	HobbyDomainTech           = "tech"
	HobbyDomainCivicLifestyle = "civic_lifestyle"

	HobbyTierCasual      = "casual"
	HobbyTierCompetitive = "competitive"
	HobbyTierElite       = "elite"

	HobbyBasketball     = "basketball"
	HobbyFootball       = "football"
	HobbyTennis         = "tennis"
	HobbySwimming       = "swimming"
	HobbyMartialArts    = "martial_arts"
	HobbySailing        = "sailing"
	HobbyMusic          = "music"
	HobbyWriting        = "writing"
	HobbyDesign         = "design"
	HobbyPhotography    = "photography"
	HobbyCoding         = "coding"
	HobbyChess          = "chess"
	HobbyRobotics       = "robotics"
	HobbyEsports        = "esports"
	HobbyFilmmaking     = "filmmaking_streaming"
	HobbyCulinary       = "culinary"
	HobbyGardening      = "gardening"
	HobbyVolunteering   = "volunteering"
	HobbyHikingOutdoors = "hiking_outdoors"

	// v2.19.0 I2: Para-Sports branch disciplines.
	HobbyParaAthletics        = "para_athletics"
	HobbyWheelchairBasketball = "wheelchair_basketball"
	HobbyParaSwimming         = "para_swimming"
	HobbyGoalball             = "goalball"

	// v2.21.0 K1: 11 Lifelong Cultural & Everyday Pastimes + Go (Baduk/Weiqi) (19 -> 30+, 35 total).
	HobbyCalligraphy    = "calligraphy"
	HobbyDIYWoodworking = "diy_woodworking"
	HobbyCamping        = "camping"
	HobbyStargazing     = "stargazing"
	HobbyBirdwatching   = "birdwatching"
	HobbySauna          = "sauna"
	HobbyBowling        = "bowling"
	HobbyGolf           = "golf"
	HobbyTeaCeremony    = "tea_ceremony"
	HobbyMangaComics    = "manga_comics"
	HobbyWalking        = "walking"
	HobbyGoBaduk        = "go_baduk"

	MaxActiveHobbies          = 16
	HobbyCmdCooldownMonths    = 3
	PublishWorkCooldownMonths = 6
	CompetitionCooldownMonths = 6
)

// HobbySpec defines static metadata for one of the canonical childhood-to-adult hobby disciplines.
type HobbySpec struct {
	Discipline       string
	Domain           string
	BaseCasualBW     int   // 6 for serious pursuits, 1..2 for restorative pastimes
	Restorative      bool  // lightweight restorative pastime (exempt from convex serious-hobby rank penalty)
	MonthlyUpkeepBps int64 // monthly gear/club upkeep as bps of scaled median wage (0 = zero-cost)
}

var canonicalHobbies = []HobbySpec{
	{Discipline: HobbyBasketball, Domain: HobbyDomainSports, BaseCasualBW: 6},
	{Discipline: HobbyFootball, Domain: HobbyDomainSports, BaseCasualBW: 6},
	{Discipline: HobbySwimming, Domain: HobbyDomainSports, BaseCasualBW: 6},
	{Discipline: HobbyTennis, Domain: HobbyDomainSports, BaseCasualBW: 6},
	{Discipline: HobbyMartialArts, Domain: HobbyDomainSports, BaseCasualBW: 6},
	{Discipline: HobbySailing, Domain: HobbyDomainSports, BaseCasualBW: 6},
	{Discipline: HobbyParaAthletics, Domain: HobbyDomainSports, BaseCasualBW: 6},
	{Discipline: HobbyWheelchairBasketball, Domain: HobbyDomainSports, BaseCasualBW: 6},
	{Discipline: HobbyParaSwimming, Domain: HobbyDomainSports, BaseCasualBW: 6},
	{Discipline: HobbyGoalball, Domain: HobbyDomainSports, BaseCasualBW: 6},
	{Discipline: HobbyBowling, Domain: HobbyDomainSports, BaseCasualBW: 2, Restorative: true, MonthlyUpkeepBps: 80},
	{Discipline: HobbyGolf, Domain: HobbyDomainSports, BaseCasualBW: 6, MonthlyUpkeepBps: 240},
	{Discipline: HobbyDesign, Domain: HobbyDomainArts, BaseCasualBW: 6},
	{Discipline: HobbyMusic, Domain: HobbyDomainArts, BaseCasualBW: 6},
	{Discipline: HobbyWriting, Domain: HobbyDomainArts, BaseCasualBW: 6},
	{Discipline: HobbyFilmmaking, Domain: HobbyDomainArts, BaseCasualBW: 6},
	{Discipline: HobbyCulinary, Domain: HobbyDomainArts, BaseCasualBW: 6},
	{Discipline: HobbyPhotography, Domain: HobbyDomainArts, BaseCasualBW: 6},
	{Discipline: HobbyCalligraphy, Domain: HobbyDomainArts, BaseCasualBW: 2, Restorative: true, MonthlyUpkeepBps: 50},
	{Discipline: HobbyTeaCeremony, Domain: HobbyDomainArts, BaseCasualBW: 2, Restorative: true, MonthlyUpkeepBps: 60},
	{Discipline: HobbyMangaComics, Domain: HobbyDomainArts, BaseCasualBW: 2, Restorative: true, MonthlyUpkeepBps: 50},
	{Discipline: HobbyChess, Domain: HobbyDomainTech, BaseCasualBW: 6},
	{Discipline: HobbyGoBaduk, Domain: HobbyDomainTech, BaseCasualBW: 6},
	{Discipline: HobbyCoding, Domain: HobbyDomainTech, BaseCasualBW: 6},
	{Discipline: HobbyRobotics, Domain: HobbyDomainTech, BaseCasualBW: 6, MonthlyUpkeepBps: 300},
	{Discipline: HobbyEsports, Domain: HobbyDomainTech, BaseCasualBW: 6},
	{Discipline: HobbyStargazing, Domain: HobbyDomainTech, BaseCasualBW: 2, Restorative: true},
	{Discipline: HobbyGardening, Domain: HobbyDomainCivicLifestyle, BaseCasualBW: 6},
	{Discipline: HobbyVolunteering, Domain: HobbyDomainCivicLifestyle, BaseCasualBW: 6},
	{Discipline: HobbyHikingOutdoors, Domain: HobbyDomainCivicLifestyle, BaseCasualBW: 6},
	{Discipline: HobbyDIYWoodworking, Domain: HobbyDomainCivicLifestyle, BaseCasualBW: 6, MonthlyUpkeepBps: 110},
	{Discipline: HobbyCamping, Domain: HobbyDomainCivicLifestyle, BaseCasualBW: 2, Restorative: true, MonthlyUpkeepBps: 60},
	{Discipline: HobbyBirdwatching, Domain: HobbyDomainCivicLifestyle, BaseCasualBW: 2, Restorative: true},
	{Discipline: HobbySauna, Domain: HobbyDomainCivicLifestyle, BaseCasualBW: 1, Restorative: true, MonthlyUpkeepBps: 90},
	{Discipline: HobbyWalking, Domain: HobbyDomainCivicLifestyle, BaseCasualBW: 1, Restorative: true},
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
	ProEsportsPeakRung  int           `json:"pro_esports_peak_rung,omitempty"`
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

// AllHobbyDisciplines returns the canonically ordered list of all 13 supported hobby disciplines.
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
	case HobbyDomainCivicLifestyle:
		return SoftCapFor((n.Charisma + n.Physique) / 2)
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
	case HobbyDomainCivicLifestyle:
		return 0.5*SocialRateMult(inn, cong) + 0.5*PhysRateMult(inn, cong)
	default:
		return 1.0
	}
}

// HobbyDisciplineSoftCap returns the aptitude-driven soft cap for a specific hobby discipline.
func HobbyDisciplineSoftCap(discipline, domain string, inn InnateAttributes, cong []string) float64 {
	if discipline == HobbyEsports {
		n := inn.Normalized()
		capVal := SoftCapFor((n.Intellect + n.Physique) / 2)
		if HasTrait(cong, CongSportsTalent) {
			capVal += 3.0
		}
		return clampApt(capVal, 35.0, 100.0)
	}
	return HobbySkillSoftCap(domain, inn, cong)
}

// HobbyDisciplineRateMult returns the aptitude training velocity multiplier for a specific hobby discipline.
func HobbyDisciplineRateMult(discipline, domain string, inn InnateAttributes, cong []string) float64 {
	if discipline == HobbyEsports {
		return 0.5*EduRateMult(inn, cong) + 0.5*PhysRateMult(inn, cong)
	}
	return HobbySkillRateMult(domain, inn, cong)
}

// HobbyBaseBandwidth returns discipline-aware monthly bandwidth (1-2 BW for restorative pastimes at casual tier,
// 6/12/18 BW for serious pursuits).
func HobbyBaseBandwidth(discipline, tier string) int {
	spec, ok := HobbySpecFor(discipline)
	if ok && spec.Restorative {
		switch tier {
		case HobbyTierElite:
			return 10
		case HobbyTierCompetitive:
			return 6
		default:
			if spec.BaseCasualBW > 0 {
				return spec.BaseCasualBW
			}
			return 2
		}
	}
	return HobbyTierBandwidth(tier)
}

// HobbyMonthlyUpkeepBps returns monthly gear/club upkeep in basis points of scaled median wage.
func HobbyMonthlyUpkeepBps(discipline string) int64 {
	if spec, ok := HobbySpecFor(discipline); ok {
		return spec.MonthlyUpkeepBps
	}
	return 0
}

// ActiveHobbiesBandwidth computes total ongoing monthly bandwidth committed to non-paused active hobbies,
// applying rank-indexed convex scaling baseBW*(1+0.25*(k-1)) across concurrent serious hobbies while keeping
// restorative pastimes at 1-2 BW (v2.11.0 N1 + v2.21.0 K1).
func ActiveHobbiesBandwidth(hc *HobbiesComponent) int {
	if hc == nil {
		return 0
	}
	used := 0
	seriousRank := 0
	for _, r := range hc.Hobbies {
		if r.Active && !r.InjuryPaused {
			spec, ok := HobbySpecFor(r.Discipline)
			if ok && spec.Restorative && r.Tier == HobbyTierCasual {
				bw := r.BandwidthCost
				if bw <= 0 || bw > 4 {
					bw = HobbyBaseBandwidth(r.Discipline, r.Tier)
				}
				used += bw
				continue
			}
			seriousRank++
			base := max(r.BandwidthCost, HobbyBaseBandwidth(r.Discipline, r.Tier))
			used += HobbyRankBandwidth(base, seriousRank)
		}
	}
	return used
}

// HobbyDIYMaintenanceDiscount returns property upkeep discount fraction (0..0.15) for active DIY woodworking.
func HobbyDIYMaintenanceDiscount(hc *HobbiesComponent) float64 {
	if hc == nil {
		return 0
	}
	for _, r := range hc.Hobbies {
		if r.Discipline == HobbyDIYWoodworking && r.Active && !r.InjuryPaused {
			return clampApt(0.05+r.Skill*0.001, 0.05, 0.15)
		}
	}
	return 0
}

// HobbyGolfNetworkingBonus returns additive executive/client hiring bonus from active Golf hobby.
func HobbyGolfNetworkingBonus(hc *HobbiesComponent) float64 {
	if HobbySkill(hc, HobbyGolf) >= 40 {
		return 0.06
	}
	return 0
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
		case HobbyDomainCivicLifestyle:
			atten += 0.06
			mainEffect += 0.30
		}
		switch r.Discipline {
		case HobbySauna, HobbyTeaCeremony, HobbyCalligraphy, HobbyCamping, HobbyStargazing, HobbyWalking:
			atten += 0.02
			mainEffect += 0.15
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
	hasLowInjuryCardio := false
	for _, r := range hc.Hobbies {
		if !r.Active || r.InjuryPaused {
			continue
		}
		if r.Discipline == HobbyWalking || r.Discipline == HobbySauna || r.Discipline == HobbyBirdwatching {
			hasLowInjuryCardio = true
			continue
		}
		if r.Domain != HobbyDomainSports || r.Discipline == HobbyBowling {
			continue
		}
		if rk := HobbyTierRank(r.Tier); rk > maxRank {
			maxRank = rk
		}
	}
	switch maxRank {
	case 3:
		injuryLogOddsDelta, chronicNCDLogOddsDelta = 0.65, -0.65
	case 2:
		injuryLogOddsDelta, chronicNCDLogOddsDelta = 0.35, -0.55
	case 1:
		injuryLogOddsDelta, chronicNCDLogOddsDelta = 0.15, -0.30
	}
	if hasLowInjuryCardio && chronicNCDLogOddsDelta > -0.22 {
		chronicNCDLogOddsDelta = -0.22
	}
	return injuryLogOddsDelta, chronicNCDLogOddsDelta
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
	case HobbyFootball, HobbyTennis, HobbySwimming, HobbyMartialArts, HobbySailing:
		if r.Skill >= 72 || r.PeakTier == HobbyTierElite || r.Tier == HobbyTierElite {
			return 1.0
		}
		if r.Skill >= 58 {
			return 0.50
		}
	}
	return 0
}

// IsCompetitiveHobby reports whether discipline participates in ranked/cash competitions.
func IsCompetitiveHobby(discipline string) bool {
	sp, ok := HobbySpecFor(discipline)
	if !ok {
		return false
	}
	return sp.Domain != HobbyDomainCivicLifestyle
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

// HasCulinaryHobbySynergy returns true when culinary skill reaches >= 65.
func HasCulinaryHobbySynergy(hc *HobbiesComponent) bool {
	return HobbySkill(hc, HobbyCulinary) >= 65
}

// HasFilmmakingHobbySynergy returns true when filmmaking/streaming skill reaches >= 65.
func HasFilmmakingHobbySynergy(hc *HobbiesComponent) bool {
	return HobbySkill(hc, HobbyFilmmaking) >= 65
}

// HasPhotographyHobbySynergy returns true when photography skill reaches >= 65.
func HasPhotographyHobbySynergy(hc *HobbiesComponent) bool {
	return HobbySkill(hc, HobbyPhotography) >= 65
}

// HobbyCareerExtraCredBonus returns additive hiring/interview odds bonus from hobby synergies for role cdef.
func HobbyCareerExtraCredBonus(hc *HobbiesComponent, cdef CareerDef) float64 {
	if hc == nil {
		return 0
	}
	track := careerTrackOf(cdef)
	bonus := 0.0
	if HasTechHobbySynergy(hc) && (track == "tech" || track == "science") {
		bonus += 0.12
	}
	if HasChessMasterSynergy(hc) && (track == "finance" || track == "tech") {
		bonus += 0.05
	}
	if HasCulinaryHobbySynergy(hc) && track == "hospitality" {
		bonus += 0.10
	}
	if HasFilmmakingHobbySynergy(hc) && track == "media" {
		bonus += 0.08
	}
	if HasPhotographyHobbySynergy(hc) && (track == "media" || track == "creative") {
		bonus += 0.08
	}
	if HobbySkill(hc, HobbyGolf) >= 40 && (track == "finance" || track == "law" || track == "real_estate" || track == "consumer") {
		bonus += 0.06
	}
	if HobbySkill(hc, HobbyStargazing) >= 50 && (track == "science" || track == "tech") {
		bonus += 0.04
	}
	if HobbySkill(hc, HobbyGoBaduk) >= 75 && (track == "strategy" || track == "tech" || track == "finance") {
		bonus += 0.05
	}
	return bonus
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

// EsportsMonthlyPerfDrag returns post-Age-24 reflex senescence performance drag (-6.0/yr 24-26, -18.0/yr 27+).
func EsportsMonthlyPerfDrag(ageYears int) float64 {
	switch {
	case ageYears >= 27:
		return 18.0 / 12.0
	case ageYears >= 24:
		return 6.0 / 12.0
	default:
		return 0
	}
}

// IsProAthleteCareer reports whether careerDefID belongs to the active pro athlete ladder.
func IsProAthleteCareer(careerDefID string) bool {
	return strings.HasPrefix(careerDefID, "pro_athlete_")
}

// IsEsportsProCareer reports whether careerDefID belongs to the pro esports ladder.
func IsEsportsProCareer(careerDefID string) bool {
	return strings.HasPrefix(careerDefID, "esports_")
}

// IsCoachingCareer reports whether careerDefID belongs to the pro coaching ladder.
func IsCoachingCareer(careerDefID string) bool {
	return careerDefID == "youth_coach" || careerDefID == "club_head_coach" || careerDefID == "national_team_coach"
}

// IsCreativeProCareer reports whether careerDefID belongs to the legacy or dedicated v2.21.0 arts/performing ladders.
func IsCreativeProCareer(careerDefID string) bool {
	switch careerDefID {
	case "indie_creator", "published_author_musician", "acclaimed_creative_director", "cultural_icon",
		"musician_session_player", "musician_touring_artist", "musician_recording_headliner", "musician_hof_virtuoso",
		"artist_gallery_exhibitor", "artist_represented_fine", "artist_museum_retrospective", "artist_master_sculptor",
		"actor_stage_extra", "actor_supporting_cast", "actor_lead", "actor_screen_icon",
		"dancer_corps_ballet", "dancer_soloist", "dancer_principal", "dancer_choreographer_director",
		"writer_freelance_essayist", "writer_debut_novelist", "writer_bestselling_author", "writer_literary_laureate",
		"director_indie_short", "director_feature", "director_festival_auteur", "director_studio_visionary":
		return true
	default:
		return false
	}
}

// IsDancerCareer reports whether careerDefID is an active stage-performing dancer role with an athletic peak curve.
func IsDancerCareer(careerDefID string) bool {
	return careerDefID == "dancer_corps_ballet" || careerDefID == "dancer_soloist" || careerDefID == "dancer_principal"
}

// DancerMonthlyPerfDrag returns post-Age-30 physical senescence drag for stage dancers (choreographer/director is exempt).
func DancerMonthlyPerfDrag(ageYears int) float64 {
	switch {
	case ageYears >= 36:
		return 8.0 / 12.0
	case ageYears >= 31:
		return 3.5 / 12.0
	default:
		return 0
	}
}

// IsIdolCareer reports whether careerDefID belongs to the K-Pop / Pop Idol career track.
func IsIdolCareer(careerDefID string) bool {
	return careerDefID == "idol_trainee" || careerDefID == "idol_group_member" ||
		careerDefID == "idol_lead_star" || careerDefID == "idol_solo_producer"
}

// IsSymphonyCareer reports whether careerDefID belongs to the Symphony Orchestra career track.
func IsSymphonyCareer(careerDefID string) bool {
	return careerDefID == "symphony_section_musician" || careerDefID == "symphony_principal_chair" ||
		careerDefID == "symphony_concertmaster" || careerDefID == "symphony_conductor"
}

// IsGoProCareer reports whether careerDefID belongs to the professional Go (Baduk / Weiqi) ladder.
func IsGoProCareer(careerDefID string) bool {
	return careerDefID == "go_insei_pro" || careerDefID == "go_high_dan_pro" || careerDefID == "go_title_holder"
}

// IsChessProCareer reports whether careerDefID belongs to the competitive chess ladder.
func IsChessProCareer(careerDefID string) bool {
	return careerDefID == "pro_chess_master" ||
		careerDefID == "chess_grandmaster" ||
		careerDefID == "world_chess_contender"
}

// IsTechProHobbyCareer reports whether careerDefID belongs to the pro tech-hobby ladder.
func IsTechProHobbyCareer(careerDefID string) bool {
	return careerDefID == "open_source_maintainer" ||
		careerDefID == "bug_bounty_specialist" ||
		careerDefID == "indie_tech_fellow"
}

// IsSpecialHobbyCareer reports whether careerDefID requires dedicated hobby progression or pro transition.
func IsSpecialHobbyCareer(careerDefID string) bool {
	return IsProAthleteCareer(careerDefID) ||
		IsEsportsProCareer(careerDefID) ||
		IsCoachingCareer(careerDefID) ||
		IsCreativeProCareer(careerDefID) ||
		IsIdolCareer(careerDefID) ||
		IsSymphonyCareer(careerDefID) ||
		IsChessProCareer(careerDefID) ||
		IsGoProCareer(careerDefID) ||
		IsTechProHobbyCareer(careerDefID)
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
	if ageYears < 16 {
		return false, "age < 16"
	}
	sportsSk := HobbyMaxSkillInDomain(hc, HobbyDomainSports)
	artsSk := HobbyMaxSkillInDomain(hc, HobbyDomainArts)
	musicSk := HobbySkill(hc, HobbyMusic)
	writingSk := HobbySkill(hc, HobbyWriting)
	filmSk := HobbySkill(hc, HobbyFilmmaking)
	chessSk := HobbySkill(hc, HobbyChess)
	goSk := HobbySkill(hc, HobbyGoBaduk)
	esportsSk := HobbySkill(hc, HobbyEsports)
	codingSk := HobbySkill(hc, HobbyCoding)
	roboticsSk := HobbySkill(hc, HobbyRobotics)
	techCraftSk := math.Max(codingSk, roboticsSk)
	peakRung := 0
	esportsPeak := 0
	works := 0
	medals := 0
	if hc != nil {
		peakRung = hc.ProAthletePeakRung
		esportsPeak = hc.ProEsportsPeakRung
		works = hc.PublishedWorks
		medals = hc.CompetitionMedals
	}

	switch careerDefID {
	case "pro_athlete_rookie":
		if ageYears < 17 {
			return false, "age < 17"
		}
		if ageYears > 26 {
			return false, "pro athlete rookie window closes at age 26"
		}
		paraSportsSk := math.Max(
			math.Max(HobbySkill(hc, HobbyParaAthletics), HobbySkill(hc, HobbyWheelchairBasketball)),
			math.Max(HobbySkill(hc, HobbyParaSwimming), HobbySkill(hc, HobbyGoalball)),
		)
		if mobilityImpaired && paraSportsSk < 78 {
			return false, "requires para-sports skill >= 78 when mobility-impaired"
		}
		if !mobilityImpaired && sportsSk < 78 {
			return false, "requires sports hobby skill >= 78"
		}
		return true, ""
	case "pro_athlete_starter", "pro_athlete_allstar", "pro_athlete_legend":
		if ageYears < 17 {
			return false, "age < 17"
		}
		wantPeak := 1
		switch careerDefID {
		case "pro_athlete_allstar":
			wantPeak = 2
		case "pro_athlete_legend":
			wantPeak = 3
		}
		paraSportsSk := math.Max(
			math.Max(HobbySkill(hc, HobbyParaAthletics), HobbySkill(hc, HobbyWheelchairBasketball)),
			math.Max(HobbySkill(hc, HobbyParaSwimming), HobbySkill(hc, HobbyGoalball)),
		)
		eligibleSkill := sportsSk >= 78
		if mobilityImpaired {
			eligibleSkill = paraSportsSk >= 78
		}
		if ageYears >= 44 || !eligibleSkill || peakRung < wantPeak {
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
	case "musician_session_player", "artist_gallery_exhibitor", "actor_stage_extra", "writer_freelance_essayist", "director_indie_short":
		if ageYears < 18 || math.Max(artsSk, math.Max(musicSk, math.Max(writingSk, filmSk))) < 55 {
			return false, "requires age 18+ and arts hobby skill >= 55"
		}
		return true, ""
	case "musician_touring_artist", "artist_represented_fine", "actor_supporting_cast", "writer_debut_novelist", "director_feature":
		if ageYears < 18 || artsSk < 68 || works < 1 {
			return false, "requires arts skill >= 68 and 1+ published work"
		}
		return true, ""
	case "musician_recording_headliner", "artist_museum_retrospective", "actor_lead", "writer_bestselling_author", "director_festival_auteur":
		if ageYears < 18 || artsSk < 78 || works < 2 {
			return false, "requires arts skill >= 78 and 2+ published works"
		}
		return true, ""
	case "musician_hof_virtuoso", "artist_master_sculptor", "actor_screen_icon", "writer_literary_laureate", "director_studio_visionary":
		if ageYears < 18 || artsSk < 84 || works < 4 || rep < 60 {
			return false, "requires arts skill >= 84, 4+ published works, and Reputation >= 60"
		}
		return true, ""
	case "dancer_corps_ballet":
		if ageYears < 16 || ageYears > 32 || math.Max(artsSk, sportsSk) < 55 {
			return false, "requires age 16-32 and arts/sports skill >= 55"
		}
		return true, ""
	case "dancer_soloist", "dancer_principal":
		if ageYears < 18 || ageYears > 38 || math.Max(artsSk, sportsSk) < 70 {
			return false, "requires age 18-38 and arts/sports skill >= 70"
		}
		return true, ""
	case "dancer_choreographer_director":
		if ageYears < 24 || math.Max(artsSk, sportsSk) < 72 || rep < 40 {
			return false, "requires age 24+, arts/sports skill >= 72, and Reputation >= 40"
		}
		return true, ""
	case "idol_trainee":
		if ageYears < 13 || ageYears > 21 || math.Max(musicSk, artsSk) < 30 {
			return false, "requires age 13-21 and music/arts skill >= 30"
		}
		return true, ""
	case "idol_group_member":
		if ageYears < 15 || ageYears > 32 || math.Max(musicSk, artsSk) < 55 {
			return false, "requires age 15-32 and music/arts skill >= 55"
		}
		return true, ""
	case "idol_lead_star", "idol_solo_producer":
		if ageYears < 18 || math.Max(musicSk, artsSk) < 70 || rep < 45 {
			return false, "requires music/arts skill >= 70 and Reputation >= 45"
		}
		return true, ""
	case "symphony_section_musician":
		if ageYears < 18 || musicSk < 60 {
			return false, "requires age 18+ and music skill >= 60"
		}
		return true, ""
	case "symphony_principal_chair", "symphony_concertmaster":
		if ageYears < 20 || musicSk < 75 {
			return false, "requires music skill >= 75"
		}
		return true, ""
	case "symphony_conductor":
		if ageYears < 24 || musicSk < 82 || rep < 45 {
			return false, "requires music skill >= 82 and Reputation >= 45"
		}
		return true, ""
	case "go_insei_pro":
		if ageYears < 16 || goSk < 72 {
			return false, "requires age 16+ and go_baduk skill >= 72"
		}
		return true, ""
	case "go_high_dan_pro":
		if ageYears < 18 || goSk < 84 {
			return false, "requires go_baduk skill >= 84"
		}
		return true, ""
	case "go_title_holder":
		if ageYears < 18 || goSk < 92 || medals < 1 {
			return false, "requires go_baduk skill >= 92 and 1+ medal"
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
	case "esports_rookie":
		if ageYears > 24 {
			return false, "pro esports rookie window is ages 16-24"
		}
		if esportsSk < 76 {
			return false, "requires esports hobby skill >= 76"
		}
		return true, ""
	case "esports_pro_starter":
		if ageYears >= 29 || esportsSk < 80 || (esportsPeak < 1 && (esportsSk < 84 || medals < 1)) {
			return false, "requires prior pro esports standing or medal and esports >= 80"
		}
		return true, ""
	case "esports_world_finalist":
		if ageYears >= 29 || esportsSk < 88 || medals < 1 {
			return false, "requires age < 29, esports skill >= 88, and 1+ medal"
		}
		return true, ""
	case "esports_hall_of_famer":
		if ageYears >= 30 || esportsSk < 94 || medals < 2 || rep < 55 {
			return false, "requires age < 30, esports skill >= 94, 2+ medals, and Reputation >= 55"
		}
		return true, ""
	case "open_source_maintainer":
		if ageYears < 18 || techCraftSk < 74 || (medals < 1 && works < 1) {
			return false, "requires coding/robotics skill >= 74 and 1+ medal or published work"
		}
		return true, ""
	case "bug_bounty_specialist":
		if ageYears < 18 || codingSk < 82 || medals < 1 {
			return false, "requires coding skill >= 82 and 1+ competition medal"
		}
		return true, ""
	case "indie_tech_fellow":
		if ageYears < 18 || techCraftSk < 94 || medals < 3 || rep < 60 {
			return false, "requires coding/robotics skill >= 94, 3+ medals, and Reputation >= 60"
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
