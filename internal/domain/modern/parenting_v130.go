package modern

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Active parenting developmental focus tracks (v1.3.0).
const (
	ChildFocusBalanced         = "balanced"
	ChildFocusAcademics        = "academics"
	ChildFocusSTEMCraft        = "stem_craft"
	ChildFocusArtsCulture      = "arts_culture"
	ChildFocusAthletics        = "athletics"
	ChildFocusSocialLeadership = "social_leadership"
	ChildFocusPracticalTrade   = "practical_trade"
)

// Extracurricular enrollment identifiers (v1.3.0, max 2 per minor child).
const (
	ExtraRoboticsCoding = "robotics_coding"
	ExtraMusicArts      = "music_arts"
	ExtraYouthSports    = "youth_sports"
	ExtraDebateModelUN  = "debate_mun"
	ExtraCommunityScout = "community_scout"
	ExtraLanguageClub   = "language_club"
)

// Teenage crossroads counsel options (Age 16-17).
const (
	CrossroadsUndecided = ""
	CrossroadsUniPrep   = "uni_prep"
	CrossroadsTradeApp  = "apprenticeship"
	CrossroadsGapYear   = "gap_year"
	CrossroadsWorkforce = "workforce_entry"
)

// Co-funding university modes chosen at Age 16-17 crossroads.
const (
	CoFundNone    = "none"
	CoFundPartial = "partial"
	CoFundFull    = "full"
)

// Active parental mentoring session modes (CmdMentorChild).
const (
	ParentMentorHomework    = "homework_tutor"
	ParentMentorHobbyCraft  = "shared_hobby"
	ParentMentorLifeCounsel = "life_counsel"
	ParentMentorFamilyTrip  = "weekend_outing"
)

// Pet custody policies for CmdPassToHeir & WillConfig.
const (
	PetCustodyTransferHeir = "transfer_to_heir"
	PetCustodyRehome       = "rehome_shelter"
	PetCustodyStayRetiree  = "keep_with_retiree"
)

// v1.3.0 dynamic interrupt storylet IDs.
const (
	StoryletChildSecondaryTrack = "child_secondary_track"
	StoryletChildTeenCrossroads = "child_teen_crossroads"
	StoryletElderReciprocalCare = "elder_reciprocal_care_offer"
	MaxChildExtracurriculars    = 6
	ChildMentorCooldownTicks    = 3
	MaxInheritedPets            = 4
)

// ChildDevState tracks active developmental choices, extracurriculars, and parental engagement
// for a minor child (ages 0-17). Persisted on the child's PersonComponent with omitempty.
type ChildDevState struct {
	Focus                string        `json:"focus,omitempty"`
	Extracurriculars     []string      `json:"extracurriculars,omitempty"`
	ParentInvolvement    float64       `json:"parent_involvement,omitempty"`
	LastMentoredTick     kernel.Tick   `json:"last_mentored_tick,omitempty"`
	MentorSessionsCount  int           `json:"mentor_sessions_count,omitempty"`
	SecondaryTrackChosen bool          `json:"secondary_track_chosen,omitempty"`
	CrossroadsChoice     string        `json:"crossroads_choice,omitempty"`
	CrossroadsPrompted   bool          `json:"crossroads_prompted,omitempty"`
	CoFundUniMode        string        `json:"cofund_uni_mode,omitempty"`
	CoFundCapLocal       kernel.Amount `json:"cofund_cap_local,omitempty"`

	// v2.19.0 I2: Disabled child caregiving & special-needs planning (omitempty).
	SpecialNeedsCarePlan   string `json:"special_needs_care_plan,omitempty"`
	TherapySubsidized      bool   `json:"therapy_subsidized,omitempty"`
	IEPAdvocacyActive      bool   `json:"iep_advocacy_active,omitempty"`
	RespiteCareActive      bool   `json:"respite_care_active,omitempty"`
	GuardianshipTrustSetup bool   `json:"guardianship_trust_setup,omitempty"`
}

// AllChildFocuses returns all 7 canonical developmental focus tracks in deterministic order.
func AllChildFocuses() []string {
	return []string{
		ChildFocusBalanced,
		ChildFocusAcademics,
		ChildFocusSTEMCraft,
		ChildFocusArtsCulture,
		ChildFocusAthletics,
		ChildFocusSocialLeadership,
		ChildFocusPracticalTrade,
	}
}

// NormalizeChildFocus canonicalizes a developmental focus string.
func NormalizeChildFocus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case ChildFocusAcademics:
		return ChildFocusAcademics
	case ChildFocusSTEMCraft:
		return ChildFocusSTEMCraft
	case ChildFocusArtsCulture:
		return ChildFocusArtsCulture
	case ChildFocusAthletics:
		return ChildFocusAthletics
	case ChildFocusSocialLeadership:
		return ChildFocusSocialLeadership
	case ChildFocusPracticalTrade:
		return ChildFocusPracticalTrade
	default:
		return ChildFocusBalanced
	}
}

// ChildFocusAxes returns the 2 primary LatentAptitudes axes probed by a focus track.
func ChildFocusAxes(focus string) [2]string {
	switch NormalizeChildFocus(focus) {
	case ChildFocusAcademics:
		return [2]string{AptAxisAnalytical, AptAxisVerbal}
	case ChildFocusSTEMCraft:
		return [2]string{AptAxisAnalytical, AptAxisPractical}
	case ChildFocusArtsCulture:
		return [2]string{AptAxisAesthetic, AptAxisVerbal}
	case ChildFocusAthletics:
		return [2]string{AptAxisKinesthetic, AptAxisPractical}
	case ChildFocusSocialLeadership:
		return [2]string{AptAxisEmpathic, AptAxisStrategic}
	case ChildFocusPracticalTrade:
		return [2]string{AptAxisPractical, AptAxisKinesthetic}
	default:
		return [2]string{AptAxisAnalytical, AptAxisEmpathic}
	}
}

// AllChildExtras returns all 6 extracurricular IDs in deterministic order.
func AllChildExtras() []string {
	return []string{
		ExtraRoboticsCoding,
		ExtraMusicArts,
		ExtraYouthSports,
		ExtraDebateModelUN,
		ExtraCommunityScout,
		ExtraLanguageClub,
	}
}

// NormalizeChildExtra validates and normalizes an extracurricular ID.
func NormalizeChildExtra(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case ExtraRoboticsCoding:
		return ExtraRoboticsCoding, true
	case ExtraMusicArts:
		return ExtraMusicArts, true
	case ExtraYouthSports:
		return ExtraYouthSports, true
	case ExtraDebateModelUN:
		return ExtraDebateModelUN, true
	case ExtraCommunityScout:
		return ExtraCommunityScout, true
	case ExtraLanguageClub:
		return ExtraLanguageClub, true
	default:
		return "", false
	}
}

// ChildExtraAxes returns the 2 primary LatentAptitudes axes associated with an extracurricular.
func ChildExtraAxes(extraID string) [2]string {
	switch extraID {
	case ExtraRoboticsCoding:
		return [2]string{AptAxisAnalytical, AptAxisPractical}
	case ExtraMusicArts:
		return [2]string{AptAxisAesthetic, AptAxisVerbal}
	case ExtraYouthSports:
		return [2]string{AptAxisKinesthetic, AptAxisStrategic}
	case ExtraDebateModelUN:
		return [2]string{AptAxisVerbal, AptAxisStrategic}
	case ExtraCommunityScout:
		return [2]string{AptAxisEmpathic, AptAxisPractical}
	case ExtraLanguageClub:
		return [2]string{AptAxisVerbal, AptAxisEmpathic}
	default:
		return [2]string{AptAxisAnalytical, AptAxisVerbal}
	}
}

// ChildExtraMonthlyCostLocal computes the monthly fee (2.5% of scaled median wage, floor 100 minor units).
func ChildExtraMonthlyCostLocal(scaledMedianWage kernel.Amount) kernel.Amount {
	if scaledMedianWage <= 0 {
		return 100
	}
	amt, err := kernel.MulDiv(scaledMedianWage, 25, 1000)
	if err != nil || amt < 100 {
		return 100
	}
	return amt
}

// AllParentMentorKinds returns all 4 canonical mentoring session kinds.
func AllParentMentorKinds() []string {
	return []string{
		ParentMentorHomework,
		ParentMentorHobbyCraft,
		ParentMentorLifeCounsel,
		ParentMentorFamilyTrip,
	}
}

// NormalizeParentMentorKind canonicalizes a mentoring session kind.
func NormalizeParentMentorKind(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case ParentMentorHomework:
		return ParentMentorHomework, true
	case ParentMentorHobbyCraft:
		return ParentMentorHobbyCraft, true
	case ParentMentorLifeCounsel:
		return ParentMentorLifeCounsel, true
	case ParentMentorFamilyTrip:
		return ParentMentorFamilyTrip, true
	default:
		return "", false
	}
}

// ParentMentorAxes returns the 2 LatentAptitudes axes probed during a mentoring session.
func ParentMentorAxes(kind string) [2]string {
	switch kind {
	case ParentMentorHomework:
		return [2]string{AptAxisAnalytical, AptAxisVerbal}
	case ParentMentorHobbyCraft:
		return [2]string{AptAxisAesthetic, AptAxisPractical}
	case ParentMentorLifeCounsel:
		return [2]string{AptAxisEmpathic, AptAxisStrategic}
	default:
		return [2]string{AptAxisKinesthetic, AptAxisEmpathic}
	}
}

// NormalizeCrossroadsChoice canonicalizes a teenage crossroads counsel value.
func NormalizeCrossroadsChoice(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case CrossroadsUniPrep:
		return CrossroadsUniPrep
	case CrossroadsTradeApp:
		return CrossroadsTradeApp
	case CrossroadsGapYear:
		return CrossroadsGapYear
	case CrossroadsWorkforce:
		return CrossroadsWorkforce
	default:
		return CrossroadsUndecided
	}
}

// NormalizeCoFundMode canonicalizes university co-funding modes.
func NormalizeCoFundMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case CoFundPartial:
		return CoFundPartial
	case CoFundFull:
		return CoFundFull
	default:
		return CoFundNone
	}
}

// NormalizePetCustodyPolicy canonicalizes pet custody succession policies.
func NormalizePetCustodyPolicy(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case PetCustodyRehome:
		return PetCustodyRehome
	case PetCustodyStayRetiree:
		return PetCustodyStayRetiree
	default:
		return PetCustodyTransferHeir
	}
}

// EnsureChildDev initializes ChildDev on a minor child with a sane baseline involvement (55)
// so legacy v1.0.0 saves transition smoothly.
func EnsureChildDev(pc *PersonComponent) *ChildDevState {
	if pc.ChildDev == nil {
		pc.ChildDev = &ChildDevState{
			Focus:             ChildFocusBalanced,
			ParentInvolvement: 55,
		}
	}
	if pc.ChildDev.Focus == "" {
		pc.ChildDev.Focus = ChildFocusBalanced
	}
	return pc.ChildDev
}

// HasChildExtra reports whether the child is currently enrolled in extraID.
func HasChildExtra(dev *ChildDevState, extraID string) bool {
	if dev == nil {
		return false
	}
	return slices.Contains(dev.Extracurriculars, extraID)
}

// AddChildExtra enrolls extraID in sorted order while enforcing MaxChildExtracurriculars.
func AddChildExtra(dev *ChildDevState, extraID string) bool {
	if dev == nil || extraID == "" || slices.Contains(dev.Extracurriculars, extraID) {
		return false
	}
	if len(dev.Extracurriculars) >= MaxChildExtracurriculars {
		return false
	}
	dev.Extracurriculars = append(dev.Extracurriculars, extraID)
	slices.Sort(dev.Extracurriculars)
	return true
}

// RemoveChildExtra drops extraID while maintaining canonical sorted order.
func RemoveChildExtra(dev *ChildDevState, extraID string) bool {
	if dev == nil {
		return false
	}
	idx := slices.Index(dev.Extracurriculars, extraID)
	if idx < 0 {
		return false
	}
	dev.Extracurriculars = slices.Delete(dev.Extracurriculars, idx, idx+1)
	return true
}

// ChildFocusEduBonus returns monthly education accrual lift from developmental focus.
func ChildFocusEduBonus(focus string) float64 {
	switch NormalizeChildFocus(focus) {
	case ChildFocusAcademics:
		return 0.10
	case ChildFocusSTEMCraft:
		return 0.08
	case ChildFocusArtsCulture, ChildFocusSocialLeadership:
		return 0.05
	case ChildFocusPracticalTrade, ChildFocusAthletics:
		return 0.03
	default:
		return 0.02
	}
}

// PickChildMajor deterministically chooses an Age 18 university major ID weighted by
// LatentAptitudes (0.55), ChildDev focus/extracurriculars (0.30), and SplitRNG noise (0.15).
func PickChildMajor(pc PersonComponent, seed uint64, childID kernel.EntityID, tick kernel.Tick) string {
	lat := EffectiveLatentAptitudes(pc, seed, childID)
	rng := kernel.SplitRNG(seed, "parenting.major_pick", childID, tick)

	candidates := []string{
		"computer_science",
		"engineering",
		"economics_finance",
		"natural_sciences",
		"medicine_clinical",
		"law_jurisprudence",
		"arts_media",
		"humanities_history",
		"business_management",
		"applied_trades",
		"public_policy",
		"psychology_social",
	}

	focus := ChildFocusBalanced
	var extras []string
	if pc.ChildDev != nil {
		focus = NormalizeChildFocus(pc.ChildDev.Focus)
		extras = pc.ChildDev.Extracurriculars
	}

	bestID := candidates[0]
	bestScore := -1e9
	for _, m := range candidates {
		aptNorm := FacultyAptitudeAffinity(lat, m) / 20.0
		devBoost := 0.0
		switch focus {
		case ChildFocusAcademics:
			if m == "natural_sciences" || m == "medicine_clinical" || m == "law_jurisprudence" || m == "economics_finance" {
				devBoost += 0.65
			}
		case ChildFocusSTEMCraft:
			if m == "computer_science" || m == "engineering" || m == "natural_sciences" {
				devBoost += 0.75
			}
		case ChildFocusArtsCulture:
			if m == "arts_media" || m == "humanities_history" {
				devBoost += 0.80
			}
		case ChildFocusAthletics:
			if m == "medicine_clinical" || m == "psychology_social" || m == "applied_trades" {
				devBoost += 0.55
			}
		case ChildFocusSocialLeadership:
			if m == "public_policy" || m == "law_jurisprudence" || m == "business_management" || m == "economics_finance" {
				devBoost += 0.75
			}
		case ChildFocusPracticalTrade:
			if m == "applied_trades" || m == "engineering" {
				devBoost += 0.80
			}
		}
		for _, ex := range extras {
			switch ex {
			case ExtraRoboticsCoding:
				if m == "computer_science" || m == "engineering" {
					devBoost += 0.35
				}
			case ExtraMusicArts:
				if m == "arts_media" || m == "humanities_history" {
					devBoost += 0.35
				}
			case ExtraDebateModelUN:
				if m == "law_jurisprudence" || m == "public_policy" {
					devBoost += 0.35
				}
			case ExtraCommunityScout:
				if m == "psychology_social" || m == "medicine_clinical" || m == "public_policy" {
					devBoost += 0.25
				}
			case ExtraLanguageClub:
				if m == "humanities_history" || m == "business_management" || m == "public_policy" {
					devBoost += 0.25
				}
			case ExtraYouthSports:
				if m == "medicine_clinical" || m == "psychology_social" {
					devBoost += 0.25
				}
			}
		}
		switch pc.SecondaryTrack {
		case TrackSTEM:
			if m == "computer_science" || m == "engineering" || m == "natural_sciences" || m == "medicine_clinical" {
				devBoost += 0.25
			}
		case TrackEconomics:
			if m == "economics_finance" || m == "business_management" || m == "law_jurisprudence" {
				devBoost += 0.25
			}
		case TrackHumanities:
			if m == "arts_media" || m == "humanities_history" || m == "law_jurisprudence" || m == "public_policy" {
				devBoost += 0.25
			}
		case TrackTrades:
			if m == "applied_trades" || m == "engineering" {
				devBoost += 0.30
			}
		case TrackAthletics:
			if m == "medicine_clinical" || m == "psychology_social" {
				devBoost += 0.25
			}
		}
		score := aptNorm*0.55 + math.Min(1.0, devBoost)*0.30 + rng.Float64()*0.15
		if score > bestScore {
			bestScore = score
			bestID = m
		}
	}
	return bestID
}

// PickChildSecondaryTrack deterministically selects a secondary track when the child decides independently.
func PickChildSecondaryTrack(pc PersonComponent, seed uint64, childID kernel.EntityID, tick kernel.Tick) string {
	lat := EffectiveLatentAptitudes(pc, seed, childID)
	rng := kernel.SplitRNG(seed, "parenting.age12_track", childID, tick)
	tracks := []struct {
		id    string
		score float64
	}{
		{TrackSTEM, float64(lat.Analytical+lat.Practical)/40.0 + rng.Float64()*0.18},
		{TrackEconomics, float64(lat.Strategic+lat.Verbal)/40.0 + rng.Float64()*0.18},
		{TrackHumanities, float64(lat.Aesthetic+lat.Verbal+lat.Empathic)/60.0 + rng.Float64()*0.18},
		{TrackTrades, float64(lat.Practical+lat.Kinesthetic)/40.0 + rng.Float64()*0.18},
		{TrackAthletics, float64(lat.Kinesthetic*2)/40.0 + rng.Float64()*0.18},
	}
	if pc.ChildDev != nil {
		switch NormalizeChildFocus(pc.ChildDev.Focus) {
		case ChildFocusSTEMCraft, ChildFocusAcademics:
			tracks[0].score += 0.22
		case ChildFocusSocialLeadership:
			tracks[1].score += 0.22
		case ChildFocusArtsCulture:
			tracks[2].score += 0.22
		case ChildFocusPracticalTrade:
			tracks[3].score += 0.22
		case ChildFocusAthletics:
			tracks[4].score += 0.22
		}
	}
	slices.SortFunc(tracks, func(a, b struct {
		id    string
		score float64
	},
	) int {
		if c := cmp.Compare(b.score, a.score); c != 0 {
			return c
		}
		return cmp.Compare(a.id, b.id)
	})
	return tracks[0].id
}

// AdultChildCareerChoice represents a deterministic entry-level career selection for an adult child.
type AdultChildCareerChoice struct {
	CareerDefID string
	SectorID    string
	TrackID     string
	Rung        int
	WageMult    float64
}

// SelectAdultChildCareer deterministically picks a fitting non-fallback career from the child's
// LatentAptitudes, EarnedDegrees, SecondaryTrack, ChildDev focus, and Innate stats.
func SelectAdultChildCareer(
	pc PersonComponent,
	edu float64,
	seed uint64,
	childID kernel.EntityID,
	tick kernel.Tick,
) AdultChildCareerChoice {
	lat := EffectiveLatentAptitudes(pc, seed, childID)
	rng := kernel.SplitRNG(seed, "social.child_career_track", childID, tick)

	type candidate struct {
		choice     AdultChildCareerChoice
		trackID    string
		majorMatch []string
		secTrack   string
		reqDegree  bool
		minEdu     float64
	}
	pool := []candidate{
		{AdultChildCareerChoice{"junior_developer", "tech", "tech", 1, 1.10}, "tech", []string{"computer_science", "engineering"}, TrackSTEM, false, 42},
		{AdultChildCareerChoice{"junior_analyst", "finance", "finance", 1, 1.08}, "finance", []string{"economics_finance", "business_management"}, TrackEconomics, false, 44},
		{AdultChildCareerChoice{"clinical_nurse", "health", "allied_health", 1, 1.00}, "allied_health", []string{"medicine_clinical", "psychology_social"}, TrackSTEM, false, 45},
		{AdultChildCareerChoice{"medical_intern", "health", "medicine", 1, 1.18}, "medicine", []string{"medicine_clinical"}, TrackSTEM, true, 65},
		{AdultChildCareerChoice{"paralegal_specialist", "services", "law", 1, 1.00}, "law", []string{"law_jurisprudence", "public_policy"}, TrackHumanities, false, 45},
		{AdultChildCareerChoice{"junior_civil_engineer", "industrial", "engineering", 1, 1.08}, "engineering", []string{"engineering"}, TrackSTEM, false, 45},
		{AdultChildCareerChoice{"research_assistant", "science", "science", 1, 1.02}, "science", []string{"natural_sciences", "computer_science"}, TrackSTEM, true, 58},
		{AdultChildCareerChoice{"junior_designer", "media", "creative", 1, 0.96}, "creative", []string{"arts_media", "humanities_history"}, TrackHumanities, false, 35},
		{AdultChildCareerChoice{"school_teacher", "education", "education", 1, 0.94}, "education", []string{"humanities_history", "psychology_social"}, TrackHumanities, false, 48},
		{AdultChildCareerChoice{"policy_analyst", "public_admin", "civic", 1, 1.02}, "civic", []string{"public_policy", "law_jurisprudence", "economics_finance"}, TrackHumanities, false, 50},
		{AdultChildCareerChoice{"field_technician", "energy", "trades", 1, 0.98}, "trades", []string{"applied_trades", "engineering"}, TrackTrades, false, 25},
		{AdultChildCareerChoice{"property_manager", "real_estate", "real_estate", 1, 0.98}, "real_estate", []string{"business_management", "economics_finance"}, TrackEconomics, false, 32},
		{AdultChildCareerChoice{"junior_defense_analyst", "defense", "defense", 1, 1.05}, "defense", []string{"public_policy", "engineering", "computer_science"}, TrackSTEM, false, 48},
		{AdultChildCareerChoice{"retail_associate", "consumer", "consumer", 1, 0.85}, "consumer", nil, "", false, 0},
	}

	hasDegree := len(pc.Degrees) > 0 || len(pc.EarnedDegrees) > 0
	majors := make(map[string]bool, len(pc.EarnedDegrees)+1)
	for _, ed := range pc.EarnedDegrees {
		if ed.MajorID != "" {
			majors[ed.MajorID] = true
		}
	}
	if pc.EnrolledMajor != "" {
		majors[pc.EnrolledMajor] = true
	}

	type scored struct {
		choice AdultChildCareerChoice
		score  float64
	}
	scoredList := make([]scored, 0, len(pool))
	for _, c := range pool {
		if c.reqDegree && !hasDegree {
			continue
		}
		if edu < c.minEdu-10 {
			continue
		}
		sc := TrackAptitudeAffinity(lat, c.trackID) * 2.5
		if c.choice.CareerDefID == "retail_associate" {
			sc -= 18.0 // fallback only when no stronger vocational/educated match fits
		}
		for _, mm := range c.majorMatch {
			if majors[mm] {
				sc += 28.0
				break
			}
		}
		if c.secTrack != "" && pc.SecondaryTrack == c.secTrack {
			sc += 8.0
		}
		if pc.ChildDev != nil {
			switch NormalizeChildFocus(pc.ChildDev.Focus) {
			case ChildFocusSTEMCraft:
				if c.trackID == "tech" || c.trackID == "engineering" || c.trackID == "science" {
					sc += 10.0
				}
			case ChildFocusAcademics:
				if c.trackID == "science" || c.trackID == "medicine" || c.trackID == "law" || c.trackID == "education" {
					sc += 10.0
				}
			case ChildFocusArtsCulture:
				if c.trackID == "creative" || c.trackID == "education" {
					sc += 12.0
				}
			case ChildFocusSocialLeadership:
				if c.trackID == "civic" || c.trackID == "finance" || c.trackID == "law" || c.trackID == "real_estate" {
					sc += 10.0
				}
			case ChildFocusPracticalTrade:
				if c.trackID == "trades" || c.trackID == "engineering" {
					sc += 12.0
				}
			case ChildFocusAthletics:
				if c.trackID == "allied_health" || c.trackID == "defense" || c.trackID == "trades" {
					sc += 8.0
				}
			}
		}
		sc += rng.Float64() * 6.0
		ch := c.choice
		if hasDegree && (pc.EnrolledUniTier == UniTier1GlobalElite || pc.EnrolledUniTier == UniTier2NationalFlagship) {
			if next, ok := NextCareerRung(ch.CareerDefID); ok && next.NextRung == 2 {
				ch.CareerDefID = next.NextCareerID
				ch.Rung = next.NextRung
				ch.WageMult = next.NextWageMult
			}
		}
		scoredList = append(scoredList, scored{choice: ch, score: sc})
	}
	if len(scoredList) == 0 {
		return AdultChildCareerChoice{CareerDefID: "retail_associate", SectorID: "consumer", TrackID: "consumer", Rung: 1, WageMult: 0.85}
	}
	slices.SortFunc(scoredList, func(a, b scored) int {
		if c := cmp.Compare(b.score, a.score); c != 0 {
			return c
		}
		return cmp.Compare(a.choice.CareerDefID, b.choice.CareerDefID)
	})
	topN := min(3, len(scoredList))
	minTop := scoredList[topN-1].score
	totalW := 0.0
	weights := make([]float64, topN)
	for i := 0; i < topN; i++ {
		w := math.Exp((scoredList[i].score - minTop) / 10.0)
		weights[i] = w
		totalW += w
	}
	pick := rng.Float64() * totalW
	acc := 0.0
	for i := 0; i < topN; i++ {
		acc += weights[i]
		if pick <= acc {
			return scoredList[i].choice
		}
	}
	return scoredList[0].choice
}
