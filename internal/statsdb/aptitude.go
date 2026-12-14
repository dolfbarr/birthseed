package statsdb

import (
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// BirthAptitudeResult holds the deterministic birth roll for hidden RPG attributes and congenital traits.
type BirthAptitudeResult struct {
	Innate             modern.InnateAttributes
	CongenitalTraits   []string
	RevealedCongenital []string
}

// SampleBirthAptitude draws a zero-mean balanced 5-attribute RPG profile (mean 10, SD ~2.8, birth clamp [3, 18])
// plus 0..2 mutually exclusive congenital talents/conditions/fortunes, split into early-visible vs latent traits.
func SampleBirthAptitude(rng *kernel.RNG) BirthAptitudeResult {
	draw := func() int {
		v := int(math.Round(10.0 + rng.NormFloat64()*2.8))
		return clampIntApt(v, 3, 18)
	}
	a := modern.InnateAttributes{
		Intellect: draw(),
		Physique:  draw(),
		Charisma:  draw(),
		Willpower: draw(),
		Luck:      draw(),
	}

	var cong []string
	add := func(tr string) {
		if len(cong) < 2 && !modern.HasTrait(cong, tr) {
			cong = append(cong, tr)
		}
	}

	// Independent axis rolls calibrated so most characters have 0-2 distinct innate sparks or flaws.
	if r := rng.Float64(); r < 0.04 {
		add(modern.CongProdigy)
		a.Intellect = clampIntApt(a.Intellect+4, 1, 20)
	} else if r < 0.14 {
		add(modern.CongQuick)
		a.Intellect = clampIntApt(a.Intellect+2, 1, 20)
	} else if r > 0.91 {
		add(modern.CongSlowLearner)
		a.Intellect = clampIntApt(a.Intellect-3, 1, 20)
	}

	if r := rng.Float64(); r < 0.09 {
		add(modern.CongSportsTalent)
		a.Physique = clampIntApt(a.Physique+3, 1, 20)
	} else if r < 0.17 {
		add(modern.CongRobust)
		a.Physique = clampIntApt(a.Physique+2, 1, 20)
	} else if r > 0.96 {
		add(modern.CongLame)
		a.Physique = clampIntApt(a.Physique-3, 1, 20)
	} else if r > 0.89 {
		add(modern.CongFrail)
		a.Physique = clampIntApt(a.Physique-2, 1, 20)
	}

	if r := rng.Float64(); r < 0.10 {
		add(modern.CongCharming)
		a.Charisma = clampIntApt(a.Charisma+3, 1, 20)
	} else if r > 0.91 {
		add(modern.CongSociallyAwkward)
		a.Charisma = clampIntApt(a.Charisma-3, 1, 20)
	}

	if r := rng.Float64(); r < 0.08 {
		add(modern.CongCalm)
		a.Willpower = clampIntApt(a.Willpower+3, 1, 20)
	} else if r > 0.92 {
		add(modern.CongHighStrung)
		a.Willpower = clampIntApt(a.Willpower-3, 1, 20)
	}

	if r := rng.Float64(); r < 0.08 {
		add(modern.CongLucky)
		a.Luck = clampIntApt(a.Luck+4, 1, 20)
	} else if r > 0.92 {
		add(modern.CongUnlucky)
		a.Luck = clampIntApt(a.Luck-4, 1, 20)
	}

	return BirthAptitudeResult{
		Innate:             a.Normalized(),
		CongenitalTraits:   cong,
		RevealedCongenital: filterEarlyVisible(cong),
	}
}

// InheritBirthAptitude blends two parents' hidden RPG attributes with 25% regression to the mean
// (preventing unbounded dynastic stat runaway over 10+ generations) and hereditary trait transmission.
func InheritBirthAptitude(
	rng *kernel.RNG,
	pA, pB modern.InnateAttributes,
	pACong, pBCong []string,
) BirthAptitudeResult {
	aNorm := pA.Normalized()
	bNorm := pB.Normalized()
	blend := func(x, y int) int {
		mid := 0.5 * float64(x+y)
		val := 0.75*mid + 0.25*10.0 + rng.NormFloat64()*2.2
		return clampIntApt(int(math.Round(val)), 1, 20)
	}
	child := modern.InnateAttributes{
		Intellect: blend(aNorm.Intellect, bNorm.Intellect),
		Physique:  blend(aNorm.Physique, bNorm.Physique),
		Charisma:  blend(aNorm.Charisma, bNorm.Charisma),
		Willpower: blend(aNorm.Willpower, bNorm.Willpower),
		Luck:      blend(aNorm.Luck, bNorm.Luck),
	}

	// Hereditary congenital traits carry 35% transmission chance (65% if both parents carry it);
	// non-hereditary fortune/spark rolls remain independent.
	hereditary := []string{
		modern.CongProdigy, modern.CongQuick, modern.CongSlowLearner,
		modern.CongSportsTalent, modern.CongRobust, modern.CongFrail,
		modern.CongCharming, modern.CongCalm, modern.CongHighStrung,
	}
	var cong []string
	for _, tr := range hereditary {
		if len(cong) >= 2 {
			break
		}
		inA := modern.HasTrait(pACong, tr)
		inB := modern.HasTrait(pBCong, tr)
		if !inA && !inB {
			continue
		}
		prob := 0.35
		if inA && inB {
			prob = 0.65
		}
		if rng.Float64() < prob {
			cong = append(cong, tr)
		}
	}
	// Fresh independent fortune spark if child still has room.
	if len(cong) < 2 {
		if r := rng.Float64(); r < 0.07 {
			cong = append(cong, modern.CongLucky)
		} else if r > 0.93 {
			cong = append(cong, modern.CongUnlucky)
		}
	}

	return BirthAptitudeResult{
		Innate:             child,
		CongenitalTraits:   cong,
		RevealedCongenital: filterEarlyVisible(cong),
	}
}

func filterEarlyVisible(cong []string) []string {
	var vis []string
	for _, tr := range cong {
		if modern.IsEarlyVisibleCongenital(tr) {
			vis = append(vis, tr)
		}
	}
	return vis
}

func clampIntApt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
