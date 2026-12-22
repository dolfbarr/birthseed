package modern

import (
	"math"

	"birthseed/internal/kernel"
)

// Canonical continuous latent predisposition axis identifiers (v1.2.0, zero profession labels).
const (
	AptAxisAnalytical  = "analytical"
	AptAxisVerbal      = "verbal"
	AptAxisAesthetic   = "aesthetic"
	AptAxisKinesthetic = "kinesthetic"
	AptAxisEmpathic    = "empathic"
	AptAxisStrategic   = "strategic"
	AptAxisPractical   = "practical"
)

// Fog-of-Discovery visibility stages for latent predispositions in Play mode.
const (
	AptDiscUndiscovered = ""
	AptDiscHinted       = "hinted"
	AptDiscObserved     = "observed"
)

// AllAptitudeAxes returns the 7 latent predisposition axes in canonical deterministic order.
func AllAptitudeAxes() []string {
	return []string{
		AptAxisAnalytical,
		AptAxisVerbal,
		AptAxisAesthetic,
		AptAxisKinesthetic,
		AptAxisEmpathic,
		AptAxisStrategic,
		AptAxisPractical,
	}
}

// LatentAptitudes stores 7 continuous heritable predispositions (1..20 scale, mean ~10.5).
// All fields use omitempty so pre-v1.2.0 snapshots load cleanly and backfill deterministically.
type LatentAptitudes struct {
	Analytical  int `json:"analytical,omitempty"`
	Verbal      int `json:"verbal,omitempty"`
	Aesthetic   int `json:"aesthetic,omitempty"`
	Kinesthetic int `json:"kinesthetic,omitempty"`
	Empathic    int `json:"empathic,omitempty"`
	Strategic   int `json:"strategic,omitempty"`
	Practical   int `json:"practical,omitempty"`
}

// DefaultLatentAptitudes returns a neutral (10 across all 7 axes) predisposition profile.
func DefaultLatentAptitudes() LatentAptitudes {
	return LatentAptitudes{
		Analytical:  10,
		Verbal:      10,
		Aesthetic:   10,
		Kinesthetic: 10,
		Empathic:    10,
		Strategic:   10,
		Practical:   10,
	}
}

// IsZero reports whether no latent predisposition axis has been populated yet.
func (l LatentAptitudes) IsZero() bool {
	return l.Analytical == 0 && l.Verbal == 0 && l.Aesthetic == 0 &&
		l.Kinesthetic == 0 && l.Empathic == 0 && l.Strategic == 0 && l.Practical == 0
}

// Normalized returns a copy with unset (<= 0) axes defaulted to 10 and all axes clamped to [1, 20].
func (l LatentAptitudes) Normalized() LatentAptitudes {
	norm := func(v int) int {
		if v <= 0 {
			return 10
		}
		if v > 20 {
			return 20
		}
		return v
	}
	return LatentAptitudes{
		Analytical:  norm(l.Analytical),
		Verbal:      norm(l.Verbal),
		Aesthetic:   norm(l.Aesthetic),
		Kinesthetic: norm(l.Kinesthetic),
		Empathic:    norm(l.Empathic),
		Strategic:   norm(l.Strategic),
		Practical:   norm(l.Practical),
	}
}

// Axis returns the normalized (1..20) score for axisID, or 10 if unknown.
func (l LatentAptitudes) Axis(axisID string) int {
	n := l.Normalized()
	switch axisID {
	case AptAxisAnalytical:
		return n.Analytical
	case AptAxisVerbal:
		return n.Verbal
	case AptAxisAesthetic:
		return n.Aesthetic
	case AptAxisKinesthetic:
		return n.Kinesthetic
	case AptAxisEmpathic:
		return n.Empathic
	case AptAxisStrategic:
		return n.Strategic
	case AptAxisPractical:
		return n.Practical
	default:
		return 10
	}
}

// SetAxis updates one axis value clamped to [1, 20].
func (l *LatentAptitudes) SetAxis(axisID string, v int) {
	if l == nil {
		return
	}
	v = kernel.ClampInt(v, 1, 20)
	switch axisID {
	case AptAxisAnalytical:
		l.Analytical = v
	case AptAxisVerbal:
		l.Verbal = v
	case AptAxisAesthetic:
		l.Aesthetic = v
	case AptAxisKinesthetic:
		l.Kinesthetic = v
	case AptAxisEmpathic:
		l.Empathic = v
	case AptAxisStrategic:
		l.Strategic = v
	case AptAxisPractical:
		l.Practical = v
	}
}

func sampleBellAxis(rng *kernel.RNG) int {
	if rng == nil {
		return 10
	}
	// Sum of 3 discrete draws in [1..7] shifted -> symmetric bell-shaped distribution in [1..20], mean 10.5.
	s := rng.IntN(7) + rng.IntN(7) + rng.IntN(7) + 2 // [2..20], mean 11
	if rng.Float64() < 0.5 {
		s--
	}
	return kernel.ClampInt(s, 1, 20)
}

// SampleLatentAptitudes generates a fresh deterministic 7-axis predisposition profile.
func SampleLatentAptitudes(rng *kernel.RNG) LatentAptitudes {
	if rng == nil {
		return DefaultLatentAptitudes()
	}
	return LatentAptitudes{
		Analytical:  sampleBellAxis(rng),
		Verbal:      sampleBellAxis(rng),
		Aesthetic:   sampleBellAxis(rng),
		Kinesthetic: sampleBellAxis(rng),
		Empathic:    sampleBellAxis(rng),
		Strategic:   sampleBellAxis(rng),
		Practical:   sampleBellAxis(rng),
	}
}

// InheritLatentAptitudes blends two parents' predispositions (65% parental midpoint)
// with bounded Mendelian/environmental variance (35% fresh draw) via rng.
func InheritLatentAptitudes(parentA, parentB LatentAptitudes, rng *kernel.RNG) LatentAptitudes {
	a := parentA.Normalized()
	b := parentB.Normalized()
	out := DefaultLatentAptitudes()
	for _, ax := range AllAptitudeAxes() {
		mid := 0.5 * float64(a.Axis(ax)+b.Axis(ax))
		noise := float64(sampleBellAxis(rng))
		val := int(math.Round(0.65*mid + 0.35*noise))
		out.SetAxis(ax, val)
	}
	return out
}

// EffectiveLatentAptitudes returns pc.LatentAptitudes when set, or deterministically backfills
// from (worldSeed, entityID) for pre-v1.2.0 snapshots and legacy fixtures.
func EffectiveLatentAptitudes(pc PersonComponent, worldSeed uint64, entityID kernel.EntityID) LatentAptitudes {
	if !pc.LatentAptitudes.IsZero() {
		return pc.LatentAptitudes.Normalized()
	}
	rng := kernel.SplitRNG(worldSeed, "latent_apt_backfill", entityID, 0)
	return SampleLatentAptitudes(rng)
}

// AdvanceAptitudeDiscovery advances Fog-of-Discovery for one axis ("" -> "hinted" -> "observed").
// Returns the updated map, new discovery state, and whether the state changed.
func AdvanceAptitudeDiscovery(disc map[string]string, axis string) (map[string]string, string, bool) {
	if axis == "" {
		return disc, "", false
	}
	if disc == nil {
		disc = make(map[string]string)
	}
	cur := disc[axis]
	switch cur {
	case AptDiscUndiscovered:
		disc[axis] = AptDiscHinted
		return disc, AptDiscHinted, true
	case AptDiscHinted:
		disc[axis] = AptDiscObserved
		return disc, AptDiscObserved, true
	default:
		return disc, AptDiscObserved, false
	}
}

// AptitudeClueLocaleKey returns the qualitative EN/RU TextRef key for a discovered axis
// (never emitting explicit profession labels). Returns "" for undiscovered or neutral axes.
func AptitudeClueLocaleKey(axis string, value int, state string) string {
	if state == AptDiscUndiscovered {
		return ""
	}
	switch {
	case value >= 15:
		return "modern.apt_clue." + axis + ".high"
	case value <= 6:
		return "modern.apt_clue." + axis + ".low"
	case state == AptDiscObserved:
		return "modern.apt_clue." + axis + ".mid"
	default:
		return ""
	}
}

type aptWeight struct {
	axis string
	w    float64
}

func weightedAffinity(lat LatentAptitudes, weights []aptWeight) float64 {
	if len(weights) == 0 {
		return 0
	}
	n := lat.Normalized()
	var num, den float64
	for _, aw := range weights {
		// Normalize 1..20 around 10.5 into [-1.0, +1.0].
		z := (float64(n.Axis(aw.axis)) - 10.5) / 9.5
		num += z * aw.w
		den += aw.w
	}
	if den <= 0 {
		return 0
	}
	return kernel.Clamp(num/den, -1.0, 1.0)
}

// TrackAptitudeAffinity computes normalized organic alignment in [-1.0, +1.0] for any canonical career track.
func TrackAptitudeAffinity(lat LatentAptitudes, trackID string) float64 {
	switch trackID {
	case "tech", "science":
		return weightedAffinity(lat, []aptWeight{{AptAxisAnalytical, 0.65}, {AptAxisPractical, 0.25}, {AptAxisStrategic, 0.10}})
	case "finance":
		return weightedAffinity(lat, []aptWeight{{AptAxisAnalytical, 0.55}, {AptAxisStrategic, 0.45}})
	case "medicine":
		return weightedAffinity(lat, []aptWeight{{AptAxisAnalytical, 0.40}, {AptAxisKinesthetic, 0.30}, {AptAxisEmpathic, 0.30}})
	case "allied_health":
		return weightedAffinity(lat, []aptWeight{{AptAxisEmpathic, 0.45}, {AptAxisPractical, 0.30}, {AptAxisAnalytical, 0.25}})
	case "law":
		return weightedAffinity(lat, []aptWeight{{AptAxisVerbal, 0.50}, {AptAxisAnalytical, 0.25}, {AptAxisStrategic, 0.25}})
	case "policy":
		return weightedAffinity(lat, []aptWeight{{AptAxisStrategic, 0.50}, {AptAxisVerbal, 0.35}, {AptAxisEmpathic, 0.15}})
	case "energy", "defense", "agritech", "mining":
		return weightedAffinity(lat, []aptWeight{{AptAxisAnalytical, 0.45}, {AptAxisPractical, 0.40}, {AptAxisStrategic, 0.15}})
	case "trades", "transport":
		return weightedAffinity(lat, []aptWeight{{AptAxisPractical, 0.60}, {AptAxisKinesthetic, 0.40}})
	case "creative", "media":
		return weightedAffinity(lat, []aptWeight{{AptAxisAesthetic, 0.55}, {AptAxisVerbal, 0.45}})
	case "sports":
		return weightedAffinity(lat, []aptWeight{{AptAxisKinesthetic, 0.75}, {AptAxisStrategic, 0.25}})
	case "coaching", "education":
		return weightedAffinity(lat, []aptWeight{{AptAxisEmpathic, 0.45}, {AptAxisVerbal, 0.35}, {AptAxisStrategic, 0.20}})
	case "strategy", "esports":
		return weightedAffinity(lat, []aptWeight{{AptAxisStrategic, 0.55}, {AptAxisAnalytical, 0.30}, {AptAxisKinesthetic, 0.15}})
	case "hospitality", "consumer":
		return weightedAffinity(lat, []aptWeight{{AptAxisEmpathic, 0.40}, {AptAxisVerbal, 0.30}, {AptAxisPractical, 0.30}})
	case "real_estate":
		return weightedAffinity(lat, []aptWeight{{AptAxisStrategic, 0.45}, {AptAxisVerbal, 0.30}, {AptAxisPractical, 0.25}})
	case "public_safety", "military":
		return weightedAffinity(lat, []aptWeight{{AptAxisKinesthetic, 0.45}, {AptAxisStrategic, 0.30}, {AptAxisPractical, 0.25}})
	default:
		return 0
	}
}

// FacultyAptitudeAffinity computes normalized organic alignment in [-1.0, +1.0] for an academic faculty.
func FacultyAptitudeAffinity(lat LatentAptitudes, majorID string) float64 {
	switch majorID {
	case "cs_ict", "natural_sciences":
		return weightedAffinity(lat, []aptWeight{{AptAxisAnalytical, 0.75}, {AptAxisPractical, 0.25}})
	case "elec_energy_eng", "civil_mech_eng":
		return weightedAffinity(lat, []aptWeight{{AptAxisAnalytical, 0.50}, {AptAxisPractical, 0.50}})
	case "medicine_clinical":
		return weightedAffinity(lat, []aptWeight{{AptAxisAnalytical, 0.40}, {AptAxisKinesthetic, 0.30}, {AptAxisEmpathic, 0.30}})
	case "pharmacy_nursing", "agri_biotech_vet":
		return weightedAffinity(lat, []aptWeight{{AptAxisEmpathic, 0.40}, {AptAxisAnalytical, 0.35}, {AptAxisPractical, 0.25}})
	case "law_jurisprudence":
		return weightedAffinity(lat, []aptWeight{{AptAxisVerbal, 0.55}, {AptAxisAnalytical, 0.25}, {AptAxisStrategic, 0.20}})
	case "economics_finance", "business_management":
		return weightedAffinity(lat, []aptWeight{{AptAxisStrategic, 0.50}, {AptAxisAnalytical, 0.50}})
	case "arts_media_journalism":
		return weightedAffinity(lat, []aptWeight{{AptAxisAesthetic, 0.55}, {AptAxisVerbal, 0.45}})
	case "architecture_design":
		return weightedAffinity(lat, []aptWeight{{AptAxisAesthetic, 0.55}, {AptAxisPractical, 0.25}, {AptAxisAnalytical, 0.20}})
	case "applied_trades", "aviation_maritime":
		return weightedAffinity(lat, []aptWeight{{AptAxisPractical, 0.55}, {AptAxisKinesthetic, 0.45}})
	case "psychology_social", "education_pedagogy":
		return weightedAffinity(lat, []aptWeight{{AptAxisEmpathic, 0.55}, {AptAxisVerbal, 0.45}})
	case "public_policy_diplomacy":
		return weightedAffinity(lat, []aptWeight{{AptAxisStrategic, 0.50}, {AptAxisVerbal, 0.50}})
	case "humanities_languages":
		return weightedAffinity(lat, []aptWeight{{AptAxisVerbal, 0.65}, {AptAxisAesthetic, 0.35}})
	case "hospitality_culinary":
		return weightedAffinity(lat, []aptWeight{{AptAxisPractical, 0.40}, {AptAxisAesthetic, 0.30}, {AptAxisEmpathic, 0.30}})
	default:
		return 0
	}
}

// PrimaryAxisForFaculty returns the primary predisposition axis exercised by studying majorID.
func PrimaryAxisForFaculty(majorID string) string {
	switch majorID {
	case "cs_ict", "natural_sciences", "elec_energy_eng":
		return AptAxisAnalytical
	case "law_jurisprudence", "humanities_languages":
		return AptAxisVerbal
	case "arts_media_journalism", "architecture_design":
		return AptAxisAesthetic
	case "aviation_maritime":
		return AptAxisKinesthetic
	case "psychology_social", "education_pedagogy", "pharmacy_nursing", "medicine_clinical":
		return AptAxisEmpathic
	case "economics_finance", "business_management", "public_policy_diplomacy":
		return AptAxisStrategic
	case "applied_trades", "civil_mech_eng", "hospitality_culinary", "agri_biotech_vet":
		return AptAxisPractical
	default:
		return AptAxisAnalytical
	}
}

// PrimaryAxisForTrack returns the dominant latent predisposition axis exercised by trackID.
func PrimaryAxisForTrack(trackID string) string {
	switch trackID {
	case "tech", "science", "finance", "energy", "defense", "agritech":
		return AptAxisAnalytical
	case "law":
		return AptAxisVerbal
	case "creative", "media":
		return AptAxisAesthetic
	case "sports", "public_safety", "military":
		return AptAxisKinesthetic
	case "medicine", "allied_health", "coaching", "education", "hospitality", "consumer":
		return AptAxisEmpathic
	case "policy", "strategy", "esports", "real_estate":
		return AptAxisStrategic
	case "trades", "transport", "mining":
		return AptAxisPractical
	default:
		return AptAxisAnalytical
	}
}

// PrimaryAxisForHobby returns the dominant latent predisposition axis exercised by a hobby discipline.
func PrimaryAxisForHobby(discipline string) string {
	switch discipline {
	case HobbySwimming, HobbyTennis, HobbyMartialArts, HobbyFootball, HobbyBasketball, HobbySailing, HobbyHikingOutdoors,
		HobbyParaAthletics, HobbyWheelchairBasketball, HobbyParaSwimming, HobbyGoalball, HobbyGolf, HobbyBowling, HobbyWalking, HobbyCamping:
		return AptAxisKinesthetic
	case HobbyDesign, HobbyPhotography, HobbyMusic, HobbyFilmmaking, HobbyCalligraphy, HobbyTeaCeremony, HobbyMangaComics:
		return AptAxisAesthetic
	case HobbyWriting:
		return AptAxisVerbal
	case HobbyChess, HobbyGoBaduk, HobbyEsports:
		return AptAxisStrategic
	case HobbyCoding, HobbyRobotics, HobbyStargazing:
		return AptAxisAnalytical
	case HobbyCulinary, HobbyGardening, HobbyDIYWoodworking, HobbyBirdwatching, HobbySauna:
		return AptAxisPractical
	case HobbyVolunteering:
		return AptAxisEmpathic
	default:
		return AptAxisPractical
	}
}

// HobbyAptitudeAffinity computes normalized organic alignment in [-1.0, +1.0] for a hobby discipline.
func HobbyAptitudeAffinity(lat LatentAptitudes, discipline string) float64 {
	switch discipline {
	case HobbySwimming, HobbyTennis, HobbyMartialArts, HobbyFootball, HobbyBasketball, HobbySailing, HobbyHikingOutdoors,
		HobbyParaAthletics, HobbyWheelchairBasketball, HobbyParaSwimming, HobbyGoalball, HobbyGolf, HobbyBowling, HobbyWalking, HobbyCamping:
		return weightedAffinity(lat, []aptWeight{{AptAxisKinesthetic, 0.80}, {AptAxisStrategic, 0.20}})
	case HobbyDesign, HobbyPhotography, HobbyMusic, HobbyFilmmaking, HobbyCalligraphy, HobbyTeaCeremony, HobbyMangaComics:
		return weightedAffinity(lat, []aptWeight{{AptAxisAesthetic, 0.80}, {AptAxisPractical, 0.20}})
	case HobbyWriting:
		return weightedAffinity(lat, []aptWeight{{AptAxisVerbal, 0.65}, {AptAxisAesthetic, 0.35}})
	case HobbyChess, HobbyGoBaduk, HobbyEsports:
		return weightedAffinity(lat, []aptWeight{{AptAxisStrategic, 0.60}, {AptAxisAnalytical, 0.40}})
	case HobbyCoding, HobbyRobotics, HobbyStargazing:
		return weightedAffinity(lat, []aptWeight{{AptAxisAnalytical, 0.65}, {AptAxisPractical, 0.35}})
	case HobbyCulinary, HobbyGardening, HobbyDIYWoodworking, HobbyBirdwatching, HobbySauna:
		return weightedAffinity(lat, []aptWeight{{AptAxisPractical, 0.70}, {AptAxisAesthetic, 0.30}})
	case HobbyVolunteering:
		return weightedAffinity(lat, []aptWeight{{AptAxisEmpathic, 0.75}, {AptAxisVerbal, 0.25}})
	default:
		return 0
	}
}

// SoftCapBonusFromAptitude returns the smooth +0..+8 soft-cap ceiling expansion when aligned
// with a domain's latent predisposition profile (+4..+8 for strong alignment >= 0.40).
func SoftCapBonusFromAptitude(affinity float64) float64 {
	if affinity <= 0.10 {
		return 0
	}
	return kernel.Clamp((affinity-0.10)/0.90*8.0, 0, 8.0)
}

// StudyVelocityMultFromAptitude returns an organic study XP speed multiplier in [0.88, 1.18].
func StudyVelocityMultFromAptitude(lat LatentAptitudes, majorID string) float64 {
	aff := FacultyAptitudeAffinity(lat, majorID)
	return kernel.Clamp(1.0+aff*0.18, 0.88, 1.18)
}

// HobbyVelocityMultFromAptitude returns an organic hobby skill gain multiplier in [0.85, 1.25].
func HobbyVelocityMultFromAptitude(lat LatentAptitudes, discipline string) float64 {
	aff := HobbyAptitudeAffinity(lat, discipline)
	return kernel.Clamp(1.0+aff*0.25, 0.85, 1.25)
}

// VocationAlignmentStressDelta returns monthly stress relief (Flow, negative) or chronic strain
// (Misaligned Vocation Drag, +2.0..+3.5) without ever imposing a hard career lock.
func VocationAlignmentStressDelta(lat LatentAptitudes, trackID string) float64 {
	if trackID == "" {
		return 0
	}
	aff := TrackAptitudeAffinity(lat, trackID)
	switch {
	case aff >= 0.40:
		return -kernel.Clamp((aff-0.40)/0.60*1.8+0.5, 0.5, 2.3)
	case aff <= -0.35:
		return kernel.Clamp((-aff-0.35)/0.65*1.5+2.0, 2.0, 3.5)
	default:
		return 0
	}
}

// UniCrossroadsAnnualProb returns the OECD/UNESCO-calibrated socioeconomic probability
// that a post-secondary university prompt fires for a household wealth class.
// Youth band (ages 17..22): Affluent ~88-92%, Middle ~68%, Working ~42%, Extreme Poverty ~20%.
// Adult second-chance band (ages 23..35): lower proportional upskilling gradient.
func UniCrossroadsAnnualProb(wealthClass string, isAdult bool) float64 {
	var p float64
	switch wealthClass {
	case FamilyClassUltraWealthy:
		p = 0.92
	case FamilyClassAffluent:
		p = 0.88
	case FamilyClassMiddleClass:
		p = 0.68
	case FamilyClassWorkingClass:
		p = 0.42
	case FamilyClassExtremePoverty:
		p = 0.20
	default:
		p = 0.60
	}
	if isAdult {
		return kernel.Clamp(p*0.30, 0.06, 0.30)
	}
	return p
}
