package modern

import (
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Identity, orientation, and transition enums (lightweight v0.12.0 landing, full transition UX v0.13.1).
const (
	BioSexFemale = "female"
	BioSexMale   = "male"

	GenderWoman     = "woman"
	GenderMan       = "man"
	GenderNonBinary = "non_binary"

	OrientHetero = "heteroromantic"
	OrientHomo   = "homoromantic"
	OrientBi     = "biromantic"
	OrientAro    = "aromantic"

	TransitionNone          = "none"
	TransitionSocial        = "social"
	TransitionMedical       = "medical"
	TransitionLegalComplete = "legal_complete"
)

// Online dating configuration enums (Locked R5 + v2.14.0 Matchmaking Agency tier).
const (
	DatingPlatformCasual     = "casual_app"
	DatingPlatformSerious    = "serious_site"
	DatingPlatformMatchmaker = "matchmaking_agency"

	// MatchmakingAgencyFeeUSD is the 2026 baseline upfront vetting retainer (minor units = $1,200).
	MatchmakingAgencyFeeUSD kernel.Amount = 120_000

	DatingIntentCasual   = "casual"
	DatingIntentLongTerm = "long_term"
	DatingIntentMarriage = "marriage_minded"

	DatingRadiusLocal       = "local_city"
	DatingRadiusCrossBorder = "cross_border"

	DatingBioAuthentic   = "authentic"
	DatingBioPolished    = "polished"
	DatingBioExaggerated = "exaggerated"

	DatingProfileBWCost = 4
	MaxDatingQueue      = 16
)

// Structured courtship and relationship stage tags (v0.12.0).
const (
	StageAppMatch     = "stage:app_match"
	StageAcquaintance = "stage:acquaintance"
	StageDating       = "stage:dating"
	StageExclusive    = "stage:exclusive"
	StageCohabiting   = "stage:cohabiting"
	StageEngaged      = "stage:engaged"
	StageMarried      = "stage:married"
	StageCivilUnion   = "stage:civil_union"
	StageSeparated    = "stage:separated"
	StageDivorced     = "stage:divorced"
	StageWidowed      = "stage:widowed"
	StageBrokenUp     = "stage:broken_up"
)

// Organic contact/partner discovery origins.
const (
	OriginWorkplace  = "workplace"
	OriginUniversity = "university"
	OriginMutual     = "mutual"
	OriginHobby      = "hobby"
	OriginApp        = "app"
	OriginNightlife  = "nightlife"
)

// Categorized Contacts Panel buckets.
const (
	ContactCatFamily        = "family"
	ContactCatPartnerDating = "partner_dating"
	ContactCatFriends       = "friends"
	ContactCatWorkBoss      = "work_boss"
	ContactCatUsefulHobby   = "useful_hobby"
	ContactCatMemorial      = "memorial"
)

// Canonical Relation.Meta keys for v0.12.0+ social & romantic state.
const (
	MetaRomance           = "romance"
	MetaChemistry         = "chemistry"
	MetaCompatibility     = "compatibility"
	MetaCompatUncertainty = "compat_uncertainty"
	MetaStrain            = "strain"
	MetaStageSince        = "stage_since"
	MetaRomanceSince      = "romance_since"
	MetaLDRMonths         = "ldr_months"
	MetaMaritalStartNWUSD = "marital_start_nw_usd"
	MetaLastInteractTick  = "last_interact_tick"
	MetaRevealedTraits    = "revealed_traits"
	MetaCatfishRisk       = "catfish_risk"
)

// DatingProfileConfig configures a character's Online Dating site/app profile.
type DatingProfileConfig struct {
	Active             bool   `json:"active,omitempty"`
	PlatformStyle      string `json:"platform_style,omitempty"`   // "casual_app" | "serious_site"
	Intent             string `json:"intent,omitempty"`           // "casual" | "long_term" | "marriage_minded"
	MinAge             int    `json:"min_age,omitempty"`          // >= 18
	MaxAge             int    `json:"max_age,omitempty"`          // >= MinAge
	SearchRadius       string `json:"search_radius,omitempty"`    // "local_city" | "cross_border"
	BioPresentation    string `json:"bio_presentation,omitempty"` // "authentic" | "polished" | "exaggerated"
	BoostActive        bool   `json:"boost_active,omitempty"`
	FilterSharedHobby  bool   `json:"filter_shared_hobby,omitempty"`
	FilterEducation    bool   `json:"filter_education,omitempty"`
	FilterFamilyPlans  bool   `json:"filter_family_plans,omitempty"`
	PausedForExclusive bool   `json:"paused_for_exclusive,omitempty"`
}

// SocialProfileComponent (`modern:social`) stores per-person dating config and forward-compatible social settings.
type SocialProfileComponent struct {
	DatingProfile          DatingProfileConfig        `json:"dating_profile,omitempty"`
	HouseholdFinanceMode   string                     `json:"household_finance_mode,omitempty"`
	FinanceSupporterID     kernel.EntityID            `json:"finance_supporter_id,omitempty"`
	DependentAllowanceFrac float64                    `json:"dependent_allowance_frac,omitempty"`
	ActiveDisputes         []DisputeState             `json:"active_disputes,omitempty"`
	NeglectStreakMonths    int                        `json:"neglect_streak_months,omitempty"`
	CounselingUntilTick    kernel.Tick                `json:"counseling_until_tick,omitempty"`
	CirclePriorities       map[string]string          `json:"circle_priorities,omitempty"`
	ContactPins            map[kernel.EntityID]string `json:"contact_pins,omitempty"`
	ActiveLetters          []RecommendationLetter     `json:"active_letters,omitempty"`
	ActiveInvestorOffer    *InvestorTermVoucher       `json:"active_investor_offer,omitempty"`
	Apprenticeship         *ApprenticeshipState       `json:"apprenticeship,omitempty"`
	ActiveIVF              *IVFCycleState             `json:"active_ivf,omitempty"`
	ActiveSurrogacy        *SurrogacyState            `json:"active_surrogacy,omitempty"`
	ActiveAdoption         *AdoptionState             `json:"active_adoption,omitempty"`
	IVFCyclesAttempted     int                        `json:"ivf_cycles_attempted,omitempty"`
	ActionCooldowns        map[string]kernel.Tick     `json:"action_cooldowns,omitempty"`

	// v0.13.3 Formal Wills & Term Life Policy state (omitempty for snapshot compat).
	Will               WillConfig        `json:"will,omitempty"`
	TermLifeTier       string            `json:"term_life_tier,omitempty"`
	TermLifeFaceLocal  kernel.Amount     `json:"term_life_face_local,omitempty"`
	TermLifeCurrency   kernel.ResourceID `json:"term_life_currency,omitempty"`
	TermLifeExpiresAge int               `json:"term_life_expires_age,omitempty"`
}

// NormalizeDatingProfile fills canonical defaults and clamps age brackets safely.
func NormalizeDatingProfile(cfg *DatingProfileConfig, actorAge int) {
	if cfg == nil {
		return
	}
	if cfg.PlatformStyle != DatingPlatformCasual && cfg.PlatformStyle != DatingPlatformSerious && cfg.PlatformStyle != DatingPlatformMatchmaker {
		cfg.PlatformStyle = DatingPlatformSerious
	}
	if cfg.PlatformStyle == DatingPlatformMatchmaker {
		cfg.Intent = DatingIntentMarriage
	}
	if cfg.Intent != DatingIntentCasual && cfg.Intent != DatingIntentLongTerm && cfg.Intent != DatingIntentMarriage {
		cfg.Intent = DatingIntentLongTerm
	}
	if cfg.SearchRadius != DatingRadiusLocal && cfg.SearchRadius != DatingRadiusCrossBorder {
		cfg.SearchRadius = DatingRadiusLocal
	}
	if cfg.BioPresentation != DatingBioAuthentic && cfg.BioPresentation != DatingBioPolished && cfg.BioPresentation != DatingBioExaggerated {
		cfg.BioPresentation = DatingBioAuthentic
	}
	baseAge := actorAge
	if baseAge < 18 {
		baseAge = 24
	}
	if cfg.MinAge < 18 && cfg.MaxAge <= 0 {
		cfg.MinAge = maxIntCompat(18, baseAge-6)
		cfg.MaxAge = minIntCompat(80, baseAge+6)
	}
	if cfg.MinAge < 18 {
		cfg.MinAge = 18
	}
	if cfg.MinAge > 80 {
		cfg.MinAge = 80
	}
	if cfg.MaxAge < cfg.MinAge {
		cfg.MaxAge = cfg.MinAge
	}
	if cfg.MaxAge > 85 {
		cfg.MaxAge = 85
	}
}

// SampleIdentity deterministically samples biological sex (51.2% M / 48.8% F), default matching
// gender identity, and romantic orientation (~88% hetero, ~7% bi, ~4% homo, ~1% aro).
func SampleIdentity(rng *kernel.RNG) (bioSex, gender, orient string) {
	if rng.Float64() < 0.512 {
		bioSex = BioSexMale
		gender = GenderMan
	} else {
		bioSex = BioSexFemale
		gender = GenderWoman
	}
	r := rng.Float64()
	switch {
	case r < 0.88:
		orient = OrientHetero
	case r < 0.95:
		orient = OrientBi
	case r < 0.99:
		orient = OrientHomo
	default:
		orient = OrientAro
	}
	return bioSex, gender, orient
}

// EnsurePersonIdentity lazily backfills BiologicalSex, GenderIdentity, and RomanticOrientation
// on pre-v0.12.0 snapshots without mutating any simulation state for initialized actors.
func EnsurePersonIdentity(seed uint64, pid kernel.EntityID, pc *PersonComponent) bool {
	if pc == nil {
		return false
	}
	if pc.BiologicalSex != "" && pc.GenderIdentity != "" && pc.RomanticOrientation != "" {
		return false
	}
	rng := kernel.SplitRNG(seed, "legacy_sex", pid, 0)
	s, g, o := SampleIdentity(rng)
	if pc.BiologicalSex == "" {
		pc.BiologicalSex = s
	}
	if pc.GenderIdentity == "" {
		switch pc.BiologicalSex {
		case BioSexFemale:
			pc.GenderIdentity = GenderWoman
		case BioSexMale:
			pc.GenderIdentity = GenderMan
		default:
			pc.GenderIdentity = g
		}
	}
	if pc.RomanticOrientation == "" {
		pc.RomanticOrientation = o
	}
	if pc.TransitionState == "" {
		pc.TransitionState = TransitionNone
	}
	return true
}

func attractedToGender(actorOrient, actorGender, targetGender string) bool {
	if actorOrient == "" {
		actorOrient = OrientHetero
	}
	if actorGender == "" {
		actorGender = GenderMan
	}
	if targetGender == "" {
		targetGender = GenderWoman
	}
	switch actorOrient {
	case OrientAro:
		return false
	case OrientBi:
		return true
	case OrientHomo:
		if actorGender == GenderNonBinary || targetGender == GenderNonBinary {
			return true
		}
		return actorGender == targetGender
	case OrientHetero:
		if actorGender == GenderNonBinary || targetGender == GenderNonBinary {
			return true
		}
		return actorGender != targetGender
	default:
		return true
	}
}

// AreRomanticallyCompatible reports whether both characters' romantic orientations and gender identities align.
func AreRomanticallyCompatible(a, b PersonComponent) bool {
	return attractedToGender(a.RomanticOrientation, a.GenderIdentity, b.GenderIdentity) &&
		attractedToGender(b.RomanticOrientation, b.GenderIdentity, a.GenderIdentity)
}

// PreferredTargetGender returns a compatible NPC gender identity for dating/romantic prospecting.
func PreferredTargetGender(rng *kernel.RNG, actor PersonComponent) string {
	g := actor.GenderIdentity
	if g == "" {
		if actor.BiologicalSex == BioSexFemale {
			g = GenderWoman
		} else {
			g = GenderMan
		}
	}
	switch actor.RomanticOrientation {
	case OrientHomo:
		if g == GenderNonBinary {
			if rng.IntN(2) == 0 {
				return GenderWoman
			}
			return GenderMan
		}
		return g
	case OrientBi:
		if rng.IntN(2) == 0 {
			return GenderWoman
		}
		return GenderMan
	default: // Hetero (or empty fallback)
		if g == GenderWoman {
			return GenderMan
		}
		if g == GenderMan {
			return GenderWoman
		}
		if rng.IntN(2) == 0 {
			return GenderWoman
		}
		return GenderMan
	}
}

// HasRelationTag reports whether rel carries tag in its sorted Tags slice.
func HasRelationTag(rel *kernel.Relation, tag string) bool {
	if rel == nil || tag == "" {
		return false
	}
	return slices.Contains(rel.Tags, tag)
}

// SetRelationTag adds tag cleanly and keeps rel.Tags sorted and deduplicated.
func SetRelationTag(rel *kernel.Relation, tag string) {
	if rel == nil || tag == "" {
		return
	}
	if !slices.Contains(rel.Tags, tag) {
		rel.Tags = append(rel.Tags, tag)
		slices.Sort(rel.Tags)
	}
}

// RemoveRelationTag removes tag from rel.Tags if present.
func RemoveRelationTag(rel *kernel.Relation, tag string) {
	if rel == nil || tag == "" || len(rel.Tags) == 0 {
		return
	}
	out := make([]string, 0, len(rel.Tags))
	for _, t := range rel.Tags {
		if t != tag {
			out = append(out, t)
		}
	}
	rel.Tags = out
}

// ReplaceTagPrefix replaces any tag starting with prefix with newTag (if non-empty).
func ReplaceTagPrefix(rel *kernel.Relation, prefix, newTag string) {
	if rel == nil {
		return
	}
	out := make([]string, 0, len(rel.Tags)+1)
	for _, t := range rel.Tags {
		if !strings.HasPrefix(t, prefix) {
			out = append(out, t)
		}
	}
	if newTag != "" {
		out = append(out, newTag)
	}
	slices.Sort(out)
	rel.Tags = slices.Compact(out)
}

// RelationStage extracts the explicit "stage:*" tag or derives a clean default from rel.Kind.
func RelationStage(rel *kernel.Relation) string {
	if rel == nil {
		return ""
	}
	for _, t := range rel.Tags {
		if strings.HasPrefix(t, "stage:") {
			return t
		}
	}
	switch rel.Kind {
	case kernel.RelSpouse:
		return StageMarried
	case kernel.RelCivilPartner:
		return StageCivilUnion
	case kernel.RelAppMatch:
		return StageAppMatch
	case kernel.RelPartner:
		return StageDating
	case kernel.RelFling:
		return StageCasual
	case kernel.RelExPartner:
		return StageBrokenUp
	case kernel.RelExSpouse:
		return StageDivorced
	default:
		return StageAcquaintance
	}
}

// SetRelationStage updates the "stage:*" tag and stamps MetaStageSince cleanly.
func SetRelationStage(rel *kernel.Relation, stage string, tick kernel.Tick) {
	if rel == nil || stage == "" {
		return
	}
	ReplaceTagPrefix(rel, "stage:", stage)
	if rel.Meta == nil {
		rel.Meta = make(map[string]float64)
	}
	rel.Meta[MetaStageSince] = float64(tick)
}

// RelationOrigin returns the origin channel suffix ("workplace", "app", etc.) if tagged on rel.
func RelationOrigin(rel *kernel.Relation) string {
	if rel == nil {
		return ""
	}
	for _, t := range rel.Tags {
		if after, ok := strings.CutPrefix(t, "origin:"); ok {
			return after
		}
	}
	for _, t := range rel.Tags {
		if strings.HasPrefix(t, "hobby_") {
			return OriginHobby
		}
	}
	return ""
}

// RelationIntent returns the stated dating intent suffix ("casual", "long_term", "marriage_minded") if tagged.
func RelationIntent(rel *kernel.Relation) string {
	if rel == nil {
		return ""
	}
	for _, t := range rel.Tags {
		if after, ok := strings.CutPrefix(t, "intent:"); ok {
			return after
		}
	}
	return ""
}

// IsBloodRelativeKind reports whether relKind represents a close family/birth relation forbidden from marriage.
func IsBloodRelativeKind(relKind string) bool {
	switch relKind {
	case kernel.RelParent, kernel.RelSibling, kernel.RelGrandparent, kernel.RelGrandchild, kernel.RelAuntUncle, kernel.RelNieceNephew, kernel.RelCousin, kernel.RelChild:
		return true
	default:
		return false
	}
}

// IsExclusiveOrMarriedStage reports whether a stage locks out opening new dating profiles or second exclusive partners.
func IsExclusiveOrMarriedStage(stage string) bool {
	switch stage {
	case StageExclusive, StageCohabiting, StageCohabitingCommon, StageSteadyNonMarital, StageEngaged, StageMarried, StageCivilUnion, StageSeparated:
		return true
	default:
		return false
	}
}

// ClassifyContactCategory maps a graph edge + living status into one of the 6 Categorized Contacts buckets.
func ClassifyContactCategory(rel *kernel.Relation, alive bool) string {
	if !alive {
		return ContactCatMemorial
	}
	if rel == nil {
		return ContactCatFriends
	}
	if IsBloodRelativeKind(rel.Kind) || rel.Kind == kernel.RelInLaw {
		return ContactCatFamily
	}
	stage := RelationStage(rel)
	if rel.Kind == kernel.RelSpouse || rel.Kind == kernel.RelCivilPartner || rel.Kind == kernel.RelPartner || rel.Kind == kernel.RelAppMatch ||
		rel.Kind == kernel.RelFling || rel.Kind == kernel.RelExPartner || rel.Kind == kernel.RelExSpouse ||
		stage == StageDating || stage == StageCasual || IsExclusiveOrMarriedStage(stage) || stage == StageAppMatch ||
		stage == StageDivorced || stage == StageWidowed || stage == StageBrokenUp {
		return ContactCatPartnerDating
	}
	if rel.Kind == kernel.RelColleague || rel.Kind == kernel.RelBoss ||
		rel.Kind == kernel.RelTeacher || rel.Kind == kernel.RelCoach ||
		rel.Kind == kernel.RelProfessor || rel.Kind == kernel.RelProtege || rel.Kind == kernel.RelRival {
		return ContactCatWorkBoss
	}
	if rel.Kind == kernel.RelMentor || rel.Kind == kernel.RelGuardian ||
		rel.Kind == kernel.RelInvestor || rel.Kind == kernel.RelClient || rel.Kind == kernel.RelServicePro ||
		rel.Kind == kernel.RelFixer || rel.Kind == kernel.RelSyndicateContact || rel.Kind == kernel.RelCorruptOfficial ||
		RelationOrigin(rel) == OriginHobby {
		return ContactCatUsefulHobby
	}
	for _, t := range rel.Tags {
		if strings.HasPrefix(t, "hobby_") {
			return ContactCatUsefulHobby
		}
	}
	return ContactCatFriends
}

// HasActiveExclusiveOrMarried checks whether personID has an active monogamous exclusive, cohabiting, engaged, or married partner.
// Consensually open or polyamorous unions do not block additional open flings / poly partners.
func HasActiveExclusiveOrMarried(ws *kernel.WorldState, pid kernel.EntityID) (bool, kernel.EntityID) {
	if ws == nil || pid == 0 {
		return false, 0
	}
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		for _, edge := range ws.Graph.Outgoing(pid, kind) {
			other := ws.Entities.Get(edge.OtherEnd(pid))
			if other == nil || !other.Alive {
				continue
			}
			st := RelationStage(edge)
			if st != StageDivorced && st != StageWidowed {
				mode := RelationMode(edge)
				if mode == RelModeOpen || mode == RelModePolyPrimary {
					continue
				}
				return true, other.ID
			}
		}
	}
	for _, edge := range ws.Graph.Outgoing(pid, kernel.RelPartner) {
		other := ws.Entities.Get(edge.OtherEnd(pid))
		if other == nil || !other.Alive {
			continue
		}
		if IsExclusiveOrMarriedStage(RelationStage(edge)) {
			mode := RelationMode(edge)
			if mode == RelModeOpen || mode == RelModePolyPrimary || mode == RelModePolyPartner {
				continue
			}
			return true, other.ID
		}
	}
	return false, 0
}

// HasSharedHousingPartner reports whether personID lives in the same city with a spouse or cohabiting partner.
func HasSharedHousingPartner(ws *kernel.WorldState, comps *kernel.ComponentRegistry, pid, cityID kernel.EntityID) bool {
	if ws == nil || comps == nil || pid == 0 || cityID == 0 {
		return false
	}
	found := false
	for _, kind := range [2]string{kernel.RelSpouse, kernel.RelCivilPartner} {
		ws.Graph.ForEachOutgoing(pid, kind, func(edge *kernel.Relation) bool {
			other := ws.Entities.Get(edge.OtherEnd(pid))
			if other == nil || !other.Alive {
				return true
			}
			st := RelationStage(edge)
			if st == StageSeparated || st == StageDivorced || st == StageWidowed {
				return true
			}
			if opc, ok, _ := kernel.BorrowComponent[PersonComponent](other, comps, CompPerson); ok && opc.ResidenceCityID == cityID {
				found = true
				return false
			}
			return true
		})
		if found {
			return true
		}
	}
	ws.Graph.ForEachOutgoing(pid, kernel.RelPartner, func(edge *kernel.Relation) bool {
		other := ws.Entities.Get(edge.OtherEnd(pid))
		if other == nil || !other.Alive {
			return true
		}
		st := RelationStage(edge)
		if st != StageCohabiting && st != StageCohabitingCommon && !HasRelationTag(edge, "cohabiting_home") {
			return true
		}
		if opc, ok, _ := kernel.BorrowComponent[PersonComponent](other, comps, CompPerson); ok && opc.ResidenceCityID == cityID {
			found = true
			return false
		}
		return true
	})
	return found
}

// CompatibilityInput holds pure snapshots needed to score 6-factor pair compatibility & chemistry.
type CompatibilityInput struct {
	Seed          uint64
	ActorID       kernel.EntityID
	TargetID      kernel.EntityID
	Actor         PersonComponent
	Target        PersonComponent
	ActorCareer   CareerComponent
	TargetCareer  CareerComponent
	ActorHobbies  HobbiesComponent
	TargetHobbies HobbiesComponent
	ActorIntent   string
	TargetIntent  string
	CurrentTick   kernel.Tick
}

// CompatibilityFactor records one itemized contribution in the compatibility breakdown.
type CompatibilityFactor struct {
	Key   string  `json:"key"`
	Delta float64 `json:"delta"`
}

// CompatibilityResult summarizes pair romantic eligibility, 0..100 score, tier key, and itemized factors.
type CompatibilityResult struct {
	Eligible    bool                  `json:"eligible"`
	Score       float64               `json:"score"`
	BaseSpark   float64               `json:"base_spark"`
	IntentDelta float64               `json:"intent_delta"`
	Tier        string                `json:"tier"` // "low", "moderate", "strong", "magnetic"
	Factors     []CompatibilityFactor `json:"factors,omitempty"`
}

func lifestyleTierIndex(tier string) int {
	switch tier {
	case LifestyleFrugal:
		return 0
	case LifestyleComfortable:
		return 2
	case LifestyleLuxury:
		return 3
	case LifestyleUltra:
		return 4
	default:
		return 1
	}
}

func isComplementaryTraitPair(a, b string) bool {
	if a > b {
		a, b = b, a
	}
	return (a == "ambitious" && b == "empathetic") || (a == "curious" && b == "practical")
}

// ComputeIntentDelta returns the compatibility shift between two stated dating intents.
func ComputeIntentDelta(intentA, intentB string) float64 {
	if intentA == "" || intentB == "" {
		return 0
	}
	if intentA == intentB {
		return 10
	}
	if (intentA == DatingIntentCasual && intentB == DatingIntentMarriage) ||
		(intentB == DatingIntentCasual && intentA == DatingIntentMarriage) {
		return -14
	}
	return 0
}

// ComputeCompatibility evaluates the deterministic 6-factor Chemistry & Compatibility engine.
func ComputeCompatibility(in CompatibilityInput) CompatibilityResult {
	aPC := in.Actor
	bPC := in.Target
	EnsurePersonIdentity(in.Seed, in.ActorID, &aPC)
	EnsurePersonIdentity(in.Seed, in.TargetID, &bPC)

	if !AreRomanticallyCompatible(aPC, bPC) {
		return CompatibilityResult{
			Eligible: false,
			Score:    0,
			Tier:     "low",
		}
	}

	var factors []CompatibilityFactor
	score := 50.0

	// 1. Personality trait axes (clamped [-28, +28]).
	traitDelta := 0.0
	for _, ta := range aPC.Traits {
		for _, tb := range bPC.Traits {
			switch {
			case ta == tb:
				traitDelta += 10
			case OpposingTrait(ta) == tb:
				traitDelta -= 12
			case isComplementaryTraitPair(ta, tb):
				traitDelta += 6
			}
		}
	}
	traitDelta = clampApt(traitDelta, -28, 28)
	if traitDelta != 0 {
		score += traitDelta
		factors = append(factors, CompatibilityFactor{Key: "traits", Delta: traitDelta})
	}

	// 2. Shared v0.11.2 Hobbies (+12 / +20) or shared Career Sector / Academic track (+8 fallback).
	sharedHobbies := 0
	for _, ha := range in.ActorHobbies.Hobbies {
		if !ha.Active && ha.MonthsActive == 0 {
			continue
		}
		for _, hb := range in.TargetHobbies.Hobbies {
			if !hb.Active && hb.MonthsActive == 0 {
				continue
			}
			if ha.Domain == hb.Domain || ha.Discipline == hb.Discipline {
				sharedHobbies++
				break
			}
		}
	}
	if sharedHobbies >= 2 {
		score += 20
		factors = append(factors, CompatibilityFactor{Key: "hobbies", Delta: 20})
	} else if sharedHobbies == 1 {
		score += 12
		factors = append(factors, CompatibilityFactor{Key: "hobbies", Delta: 12})
	} else if (in.ActorCareer.SectorID != "" && in.ActorCareer.SectorID == in.TargetCareer.SectorID) ||
		(aPC.EnrolledMajor != "" && aPC.EnrolledMajor == bPC.EnrolledMajor) ||
		(aPC.SecondaryTrack != "" && aPC.SecondaryTrack == bPC.SecondaryTrack) {
		score += 8
		factors = append(factors, CompatibilityFactor{Key: "sector_major", Delta: 8})
	}

	// 3. Age gap alignment (clamped [-25, +4]).
	ageA := maxIntCompat(18, aPC.AgeYears)
	ageB := maxIntCompat(18, bPC.AgeYears)
	minAge := minIntCompat(ageA, ageB)
	gap := math.Abs(float64(ageA - ageB))
	tol := math.Max(4.0, 0.15*float64(minAge))
	var ageDelta float64
	if gap <= tol {
		ageDelta = 4
	} else {
		ageDelta = -2.0 * (gap - tol)
		if minAge < 24 {
			ageDelta *= 1.5
		}
		ageDelta = clampApt(ageDelta, -25, 0)
	}
	if ageDelta != 0 {
		score += ageDelta
		factors = append(factors, CompatibilityFactor{Key: "age_gap", Delta: ageDelta})
	}

	// 4. Lifestyle & financial alignment.
	tierGap := lifestyleTierIndex(aPC.LifestyleTier) - lifestyleTierIndex(bPC.LifestyleTier)
	if tierGap < 0 {
		tierGap = -tierGap
	}
	var lifeDelta float64
	switch {
	case tierGap == 0:
		lifeDelta = 6
	case tierGap == 2:
		lifeDelta = -8
	case tierGap >= 3:
		lifeDelta = -16
	}
	aBankrupt := in.CurrentTick < aPC.BankruptUntilTick
	bBankrupt := in.CurrentTick < bPC.BankruptUntilTick
	aLuxuryOrUltra := aPC.LifestyleTier == LifestyleLuxury || aPC.LifestyleTier == LifestyleUltra
	bLuxuryOrUltra := bPC.LifestyleTier == LifestyleLuxury || bPC.LifestyleTier == LifestyleUltra
	if (HasTrait(aPC.Traits, "frugal") && (bLuxuryOrUltra || bBankrupt)) ||
		(HasTrait(bPC.Traits, "frugal") && (aLuxuryOrUltra || aBankrupt)) {
		lifeDelta -= 8
	}
	if lifeDelta != 0 {
		score += lifeDelta
		factors = append(factors, CompatibilityFactor{Key: "lifestyle", Delta: lifeDelta})
	}

	// 5. Innate Charisma & Irreducible deterministic pair spark.
	loID, hiID := in.ActorID, in.TargetID
	if loID > hiID {
		loID, hiID = hiID, loID
	}
	var hiTick kernel.Tick
	if hiID <= math.MaxInt64 {
		hiTick = kernel.Tick(hiID)
	}
	sparkRNG := kernel.SplitRNG(in.Seed, "pair_spark", loID, hiTick)
	pairSpark := (sparkRNG.Float64() * 20.0) - 10.0 // U(-10, +10)
	charismaBiasA := CharismaOddsBias(aPC.Innate, aPC.CongenitalTraits)
	charismaBiasB := CharismaOddsBias(bPC.Innate, bPC.CongenitalTraits)
	sparkDelta := math.Round((charismaBiasA*60.0+charismaBiasB*40.0+pairSpark)*10) / 10
	if sparkDelta != 0 {
		score += sparkDelta
		factors = append(factors, CompatibilityFactor{Key: "charisma_spark", Delta: sparkDelta})
	}

	// 6. Optional Online Dating intent alignment.
	intentDelta := ComputeIntentDelta(in.ActorIntent, in.TargetIntent)
	if intentDelta != 0 {
		score += intentDelta
		factors = append(factors, CompatibilityFactor{Key: "intent", Delta: intentDelta})
	}

	// 7. Belief & Values alignment (v0.13.1 — zero shift when both secular/cultural across neutral profiles).
	beliefDelta := float64(EvaluateBeliefCompatibility(
		ReligionID(aPC.ReligionID), ReligionID(bPC.ReligionID),
		ReligiosityLevel(aPC.Religiosity), ReligiosityLevel(bPC.Religiosity),
	))
	if beliefDelta != 0 {
		score += beliefDelta
		fKey := "shared_faith"
		if beliefDelta < 0 {
			fKey = "interfaith_gap"
		}
		factors = append(factors, CompatibilityFactor{Key: fKey, Delta: beliefDelta})
	}

	// 8. Behavioral Typology alignment & Venture complementarity (v2.22.0 L4, bounded [-12, +12]).
	EnsurePersonTypology(&aPC)
	EnsurePersonTypology(&bPC)
	typDelta := TypologyCompatibilityDelta(aPC.Typology, bPC.Typology)
	if typDelta != 0 {
		score += typDelta
		fKey := "typology_alignment"
		if typDelta < 0 {
			fKey = "typology_friction"
		}
		factors = append(factors, CompatibilityFactor{Key: fKey, Delta: typDelta})
	}

	score = math.Round(clampApt(score, 0, 100)*10) / 10
	tier := CompatTierForScore(score)

	return CompatibilityResult{
		Eligible:    true,
		Score:       score,
		BaseSpark:   math.Round((50.0+pairSpark)*10) / 10,
		IntentDelta: intentDelta,
		Tier:        tier,
		Factors:     factors,
	}
}

// CompatTierForScore classifies a 0..100 compatibility score into its compact tier key.
func CompatTierForScore(score float64) string {
	switch {
	case score >= 80:
		return "magnetic"
	case score >= 60:
		return "strong"
	case score >= 35:
		return "moderate"
	default:
		return "low"
	}
}

// ComputeAskOutOdds evaluates logistic acceptance odds for CmdRomanceAction{kind:"ask_out"}.
func ComputeAskOutOdds(compat, trust, charismaBias, intentDelta float64, bioPresentation string, isApp bool) LogOddsResult {
	base := 0.42
	if isApp {
		base = 0.50
	}
	factors := []LogOddsFactor{
		{LabelKey: "modern.odds.compat", LogOddsDelta: (compat - 50.0) * 0.032},
		{LabelKey: "modern.odds.trust", LogOddsDelta: (trust - 40.0) * 0.025},
		{LabelKey: "modern.odds.charisma", LogOddsDelta: charismaBias * 5.0},
	}
	if intentDelta != 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.intent", LogOddsDelta: intentDelta * 0.05})
	}
	if isApp && bioPresentation == DatingBioExaggerated {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.bio_exaggerated", LogOddsDelta: -0.45})
	}
	return ComputeLogOdds(base, factors, 0.12, 0.94)
}

// ComputeExclusiveOdds evaluates logistic acceptance odds for CmdRomanceAction{kind:"become_exclusive"}.
func ComputeExclusiveOdds(compat, trust, romance, charismaBias, intentDelta float64) LogOddsResult {
	factors := []LogOddsFactor{
		{LabelKey: "modern.odds.compat", LogOddsDelta: (compat - 50.0) * 0.028},
		{LabelKey: "modern.odds.trust", LogOddsDelta: (trust - 55.0) * 0.030},
		{LabelKey: "modern.odds.romance", LogOddsDelta: (romance - 50.0) * 0.030},
		{LabelKey: "modern.odds.charisma", LogOddsDelta: charismaBias * 4.0},
	}
	if intentDelta != 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.intent", LogOddsDelta: intentDelta * 0.045})
	}
	return ComputeLogOdds(0.58, factors, 0.15, 0.95)
}

// ComputeProposeOdds evaluates logistic acceptance odds for CmdRomanceAction{kind:"propose"}.
func ComputeProposeOdds(compat, trust, romance, charismaBias float64, cohabiting bool) LogOddsResult {
	factors := []LogOddsFactor{
		{LabelKey: "modern.odds.compat", LogOddsDelta: (compat - 52.0) * 0.026},
		{LabelKey: "modern.odds.trust", LogOddsDelta: (trust - 72.0) * 0.045},
		{LabelKey: "modern.odds.romance", LogOddsDelta: (romance - 68.0) * 0.038},
		{LabelKey: "modern.odds.charisma", LogOddsDelta: charismaBias * 4.0},
	}
	if cohabiting {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.cohabiting", LogOddsDelta: 0.35})
	}
	return ComputeLogOdds(0.62, factors, 0.20, 0.96)
}

// ComputeRekindleOdds evaluates logistic acceptance odds for CmdRomanceAction{kind:"rekindle"}.
func ComputeRekindleOdds(compat, trust, charismaBias float64) LogOddsResult {
	factors := []LogOddsFactor{
		{LabelKey: "modern.odds.compat", LogOddsDelta: (compat - 55.0) * 0.025},
		{LabelKey: "modern.odds.trust", LogOddsDelta: (trust - 45.0) * 0.030},
		{LabelKey: "modern.odds.charisma", LogOddsDelta: charismaBias * 4.0},
	}
	return ComputeLogOdds(0.32, factors, 0.08, 0.80)
}

// ComputeDatingGhostOdds evaluates monthly ghosting risk on RelAppMatch or early stage:dating app connections.
func ComputeDatingGhostOdds(platformStyle string, compat float64, intentAligned bool, bioPresentation string, boostActive bool) LogOddsResult {
	base := 0.13
	switch platformStyle {
	case DatingPlatformCasual:
		base = 0.28
	case DatingPlatformMatchmaker:
		base = 0.05
	}
	var factors []LogOddsFactor
	if compat >= 70 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.compat", LogOddsDelta: -0.75})
	} else if compat < 40 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.compat", LogOddsDelta: 0.45})
	}
	if intentAligned {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.intent", LogOddsDelta: -0.60})
	}
	if bioPresentation == DatingBioExaggerated {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.bio_exaggerated", LogOddsDelta: 0.40})
	}
	if boostActive {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.delta.dating_boost", LogOddsDelta: -0.75})
	}
	return ComputeLogOdds(base, factors, 0.03, 0.65)
}

// RomanticPassiveStressContribution returns the bounded passive attenuation and main-effect relief
// for a romantic stage, consumed strictly by household.System's PassiveStressBuffer.
func RomanticPassiveStressContribution(stage string, strain float64) (atten, mainEffect float64) {
	switch stage {
	case StageDating:
		return 0.03, 0.15
	case StageExclusive:
		return 0.05, 0.30
	case StageCohabiting:
		return 0.08, 0.45
	case StageEngaged:
		return 0.09, 0.50
	case StageMarried, StageCivilUnion:
		if strain < 35 {
			return 0.10, 0.60
		}
		return 0.0, 0.0
	default:
		return 0.0, 0.0
	}
}

func maxIntCompat(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minIntCompat(a, b int) int {
	if a < b {
		return a
	}
	return b
}
