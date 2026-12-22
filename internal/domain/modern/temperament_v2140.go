package modern

import (
	"slices"

	"birthseed/internal/kernel"
)

// Canonical hidden childhood gift IDs (v2.14.0 D3).
const (
	ChildhoodGiftMusicalEar       = "musical_ear"
	ChildhoodGiftSpatialEye       = "spatial_eye"
	ChildhoodGiftNumberSense      = "number_sense"
	ChildhoodGiftStoryteller      = "storyteller"
	ChildhoodGiftKinestheticGrace = "kinesthetic_grace"
	ChildhoodGiftSocialMagnet     = "social_magnet"
)

// AllChildhoodGifts returns all 6 canonical childhood gift IDs in deterministic order.
func AllChildhoodGifts() []string {
	return []string{
		ChildhoodGiftMusicalEar,
		ChildhoodGiftSpatialEye,
		ChildhoodGiftNumberSense,
		ChildhoodGiftStoryteller,
		ChildhoodGiftKinestheticGrace,
		ChildhoodGiftSocialMagnet,
	}
}

// SampleChildhoodGifts rolls 0..2 latent childhood gifts weighted by the child's top LatentAptitudes.
func SampleChildhoodGifts(lat LatentAptitudes, rng *kernel.RNG) []string {
	if rng == nil {
		return nil
	}
	countRoll := rng.IntN(100)
	targetCount := 1
	if countRoll < 22 {
		targetCount = 0
	} else if countRoll >= 74 {
		targetCount = 2
	}
	if targetCount == 0 {
		return nil
	}
	type scoredGift struct {
		id    string
		score float64
	}
	candidates := []scoredGift{
		{id: ChildhoodGiftMusicalEar, score: float64(lat.Aesthetic) + 0.35*float64(lat.Verbal) + rng.Float64()*4.0},
		{id: ChildhoodGiftSpatialEye, score: float64(lat.Practical) + 0.45*float64(lat.Aesthetic) + rng.Float64()*4.0},
		{id: ChildhoodGiftNumberSense, score: float64(lat.Analytical) + 0.35*float64(lat.Strategic) + rng.Float64()*4.0},
		{id: ChildhoodGiftStoryteller, score: float64(lat.Verbal) + 0.35*float64(lat.Empathic) + rng.Float64()*4.0},
		{id: ChildhoodGiftKinestheticGrace, score: float64(lat.Kinesthetic) + 0.30*float64(lat.Practical) + rng.Float64()*4.0},
		{id: ChildhoodGiftSocialMagnet, score: float64(lat.Empathic) + 0.35*float64(lat.Strategic) + rng.Float64()*4.0},
	}
	slices.SortFunc(candidates, func(a, b scoredGift) int {
		if a.score > b.score {
			return -1
		}
		if a.score < b.score {
			return 1
		}
		if a.id < b.id {
			return -1
		}
		if a.id > b.id {
			return 1
		}
		return 0
	})
	out := make([]string, 0, targetCount)
	for i := 0; i < targetCount && i < len(candidates); i++ {
		out = append(out, candidates[i].id)
	}
	slices.Sort(out)
	return out
}

// EmergeAge5Temperament computes Rothbart CBQ continuous temperament axes (1..100) from parental trait heritability
// and early household stability [0..1], and maps them into 2 starting personality Traits at Age 5.
func EmergeAge5Temperament(parentATraits, parentBTraits []string, householdStability float64, rng *kernel.RNG) (ChildhoodTemperament, []string) {
	stab := kernel.Clamp(householdStability, 0.0, 1.0)
	surgency := 50.0
	negAff := 45.0
	effCtrl := 50.0

	applyParent := func(traits []string) {
		for _, tr := range traits {
			switch tr {
			case TraitGregarious, TraitCurious, "ambitious", "risk_taker":
				surgency += 7.5
			case TraitCautious, TraitHighStrung, "frugal":
				surgency -= 4.5
				negAff += 5.0
			case "diligent", "loyal", "resilient":
				effCtrl += 8.0
				negAff -= 3.5
			case "empathetic", TraitContent, "creative":
				surgency += 3.0
				effCtrl += 3.5
			}
		}
	}
	applyParent(parentATraits)
	applyParent(parentBTraits)

	// Household stability & parenting goodness-of-fit shapes Effortful Control & Negative Affectivity.
	effCtrl += (stab - 0.5) * 24.0
	negAff -= (stab - 0.5) * 22.0
	surgency += (stab - 0.5) * 8.0

	if rng != nil {
		surgency += (rng.Float64() - 0.5) * 32.0
		negAff += (rng.Float64() - 0.5) * 30.0
		effCtrl += (rng.Float64() - 0.5) * 32.0
	}

	temp := ChildhoodTemperament{
		Surgency:            clampTemperamentScore(surgency),
		NegativeAffectivity: clampTemperamentScore(negAff),
		EffortfulControl:    clampTemperamentScore(effCtrl),
		Emerged:             true,
	}

	// Map dominant CBQ dimensions to 2 starting personality traits.
	var traits []string
	switch {
	case temp.Surgency >= 64:
		traits = append(traits, TraitGregarious)
	case temp.Surgency <= 38:
		traits = append(traits, TraitCautious)
	default:
		traits = append(traits, TraitCurious)
	}
	switch {
	case temp.EffortfulControl >= 62:
		traits = append(traits, "diligent")
	case temp.NegativeAffectivity >= 62:
		traits = append(traits, TraitCautious)
	case temp.NegativeAffectivity <= 36 && temp.Surgency >= 52:
		traits = append(traits, "ambitious")
	default:
		traits = append(traits, "empathetic")
	}
	if len(traits) == 2 && traits[0] == traits[1] {
		traits[1] = TraitCurious
	}
	slices.Sort(traits)
	return temp, traits
}

// SampleChildhoodDreamTrack chooses an aspirational formative career track ID at age 6..10.
func SampleChildhoodDreamTrack(lat LatentAptitudes, gifts []string, rng *kernel.RNG) string {
	for _, g := range gifts {
		switch g {
		case ChildhoodGiftMusicalEar, ChildhoodGiftStoryteller:
			return "creative"
		case ChildhoodGiftNumberSense:
			if lat.Analytical >= 13 {
				return "tech"
			}
			return "finance"
		case ChildhoodGiftSpatialEye:
			return "engineering"
		case ChildhoodGiftKinestheticGrace:
			return "sports"
		case ChildhoodGiftSocialMagnet:
			return "medicine"
		}
	}
	tracks := []string{"tech", "medicine", "engineering", "creative", "science", "law", "finance", "education"}
	if rng == nil {
		return tracks[0]
	}
	return tracks[rng.IntN(len(tracks))]
}

// GiftHobbyVelocityBonus returns the early skill/hobby velocity bonus granted by a discovered childhood gift.
func GiftHobbyVelocityBonus(discoveredGifts []string, discipline string) float64 {
	for _, g := range discoveredGifts {
		switch g {
		case ChildhoodGiftMusicalEar:
			if discipline == "music" || discipline == "audio" || discipline == "singing" {
				return 0.25
			}
		case ChildhoodGiftSpatialEye:
			if discipline == "visual_art" || discipline == "photography" || discipline == "design" || discipline == "woodworking" {
				return 0.25
			}
		case ChildhoodGiftNumberSense:
			if discipline == "chess" || discipline == "coding" || discipline == "robotics" {
				return 0.25
			}
		case ChildhoodGiftStoryteller:
			if discipline == "writing" || discipline == "theater" || discipline == "debate" {
				return 0.25
			}
		case ChildhoodGiftKinestheticGrace:
			if discipline == "running" || discipline == "martial_arts" || discipline == "cycling" || discipline == "swimming" || discipline == "dance" {
				return 0.25
			}
		case ChildhoodGiftSocialMagnet:
			if discipline == "volunteering" || discipline == "cooking" || discipline == "debate" {
				return 0.20
			}
		}
	}
	return 0
}

func clampTemperamentScore(v float64) int {
	n := int(v + 0.5)
	if n < 1 {
		return 1
	}
	if n > 100 {
		return 100
	}
	return n
}
