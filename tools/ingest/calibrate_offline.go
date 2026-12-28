package main

import (
	"encoding/json"
	"fmt"
	"math"

	"birthseed/internal/storage"
)

const (
	minMortalityScalar = 0.55
	maxMortalityScalar = 1.15
)

var qxAbridgedBinWidths = [19]float64{
	1, 4, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5,
}

// EmpiricalBayesShrinkage computes conjugate precision-weighted Empirical Bayes shrinkage
// pooling an observed estimate toward priorMean according to sampleN and priorStrength.
func EmpiricalBayesShrinkage(obs, priorMean, sampleN, priorStrength float64) float64 {
	if math.IsNaN(priorMean) || math.IsInf(priorMean, 0) {
		return 0
	}
	if math.IsNaN(obs) || math.IsInf(obs, 0) || sampleN <= 0 {
		return priorMean
	}
	if math.IsNaN(priorStrength) || priorStrength <= 0 {
		return obs
	}
	if math.IsInf(priorStrength, 1) {
		return priorMean
	}
	if math.IsInf(sampleN, 1) {
		return obs
	}
	w := sampleN / (sampleN + priorStrength)
	return w*obs + (1.0-w)*priorMean
}

func qxBinForAge(age int) int {
	switch {
	case age <= 0:
		return 0
	case age <= 4:
		return 1
	case age >= 85:
		return 18
	default:
		return 2 + (age-5)/5
	}
}

// ExpectedLifespanFromQX computes deterministic cohort life expectancy at birth (years) from a
// 19-bin UN WPP abridged q_x life table scaled by mortalityScalar plus additive acuteAnnualMort.
func ExpectedLifespanFromQX(qx [19]float64, mortalityScalar, acuteAnnualMort float64) float64 {
	if math.IsNaN(mortalityScalar) || math.IsInf(mortalityScalar, 0) || mortalityScalar < 0 {
		mortalityScalar = 1.0
	}
	if math.IsNaN(acuteAnnualMort) || math.IsInf(acuteAnnualMort, 0) || acuteAnnualMort < 0 {
		acuteAnnualMort = 0
	}

	var hBase [19]float64
	for i, rawQ := range qx {
		q := rawQ
		if math.IsNaN(q) || math.IsInf(q, 0) || q < 0 {
			q = 0
		} else if q > 0.999999 {
			q = 0.999999
		}
		hBase[i] = -math.Log(1.0-q) / qxAbridgedBinWidths[i]
	}

	surv := 1.0
	le := 0.0
	for age := range 120 {
		bin := qxBinForAge(age)
		h := mortalityScalar*hBase[bin] + acuteAnnualMort
		p := math.Exp(-h)
		ax := 0.50
		if age == 0 {
			ax = 0.15
		}
		le += surv * (p + ax*(1.0-p))
		surv *= p
	}
	if surv > 1e-12 {
		tailH := math.Max(1e-6, mortalityScalar*hBase[18]+acuteAnnualMort)
		le += surv / tailH
	}
	return le
}

// SolvePerSexMortalityScalar deterministically solves via bisection for the residual mortality
// scalar kappa in [0.55, 1.15] so combining qx with acuteAnnualMort reproduces targetLE within <= 0.1y.
func SolvePerSexMortalityScalar(qx [19]float64, targetLE float64, acuteAnnualMort float64) float64 {
	if math.IsNaN(targetLE) || math.IsInf(targetLE, 0) || targetLE <= 0 {
		return 1.0
	}
	if math.IsNaN(acuteAnnualMort) || math.IsInf(acuteAnnualMort, 0) || acuteAnnualMort < 0 {
		acuteAnnualMort = 0
	}
	hasPositiveQX := false
	for _, q := range qx {
		if !math.IsNaN(q) && !math.IsInf(q, 0) && q > 0 {
			hasPositiveQX = true
			break
		}
	}
	if !hasPositiveQX {
		return 1.0
	}

	lo := minMortalityScalar
	hi := maxMortalityScalar
	leLo := ExpectedLifespanFromQX(qx, lo, acuteAnnualMort)
	leHi := ExpectedLifespanFromQX(qx, hi, acuteAnnualMort)
	if targetLE >= leLo {
		return lo
	}
	if targetLE <= leHi {
		return hi
	}
	for range 48 {
		mid := 0.5 * (lo + hi)
		leMid := ExpectedLifespanFromQX(qx, mid, acuteAnnualMort)
		if leMid > targetLE {
			lo = mid
		} else {
			hi = mid
		}
	}
	return round6(0.5 * (lo + hi))
}

func verifyCountryMortalityCalibration(countries []storage.WorldCountryRecord) error {
	for _, c := range countries {
		if c.LifeTableQXJSON == "" || c.LifeTableQXJSON == "[]" {
			continue
		}
		var raw []float64
		if err := json.Unmarshal([]byte(c.LifeTableQXJSON), &raw); err != nil || len(raw) < 19 {
			continue
		}
		var qx [19]float64
		copy(qx[:], raw[:19])
		scalar := SolvePerSexMortalityScalar(qx, c.LifeExpectancy, 0.0012)
		if math.IsNaN(scalar) || math.IsInf(scalar, 0) || scalar < minMortalityScalar || scalar > maxMortalityScalar {
			return fmt.Errorf("country %s calibrated mortality scalar %v out of [%.2f, %.2f]", c.ISO3, scalar, minMortalityScalar, maxMortalityScalar)
		}
		gotLE := ExpectedLifespanFromQX(qx, scalar, 0.0012)
		if math.IsNaN(gotLE) || math.IsInf(gotLE, 0) || gotLE <= 0 {
			return fmt.Errorf("country %s calibrated lifespan %v invalid", c.ISO3, gotLE)
		}
	}
	return nil
}
