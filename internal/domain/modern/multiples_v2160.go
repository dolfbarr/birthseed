package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// Canonical multiple-birth zygosity identifiers & custom birth modes.
const (
	ZygosityMZ = "mz" // Monozygotic (identical)
	ZygosityDZ = "dz" // Dizygotic (fraternal)
	ZygosityTZ = "tz" // Trizygotic (fraternal triplets)

	MultipleModeAuto    = ""
	MultipleModeSingle  = "single"
	MultipleModeMZTwin  = "mz_twin"
	MultipleModeDZTwin  = "dz_twin"
	MultipleModeTriplet = "triplet"

	FamilyStructAuto         = ""
	FamilyStructTwoParents   = "two_parents"
	FamilyStructSingleParent = "single_parent"
	FamilyStructOrphanKin    = "orphan_kin"
	FamilyStructOrphanFoster = "orphan_foster"

	StudioModePointBuy = "point_buy"
	StudioModeSandbox  = "sandbox"
	PointBuyTotalMax   = 55 // 5 innate stats on 1..20 scale (neutral 50 + 5 point-buy budget)
	PointBuyStatMin    = 5
	PointBuyStatMax    = 16
)

// NormalizeMultipleBirthMode canonicalizes Custom Birth Studio multiple-birth modes.
func NormalizeMultipleBirthMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case MultipleModeSingle:
		return MultipleModeSingle
	case MultipleModeMZTwin:
		return MultipleModeMZTwin
	case MultipleModeDZTwin:
		return MultipleModeDZTwin
	case MultipleModeTriplet:
		return MultipleModeTriplet
	default:
		return MultipleModeAuto
	}
}

// NormalizeFamilyStructure canonicalizes Custom Birth Studio family structure overrides.
func NormalizeFamilyStructure(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case FamilyStructTwoParents:
		return FamilyStructTwoParents
	case FamilyStructSingleParent:
		return FamilyStructSingleParent
	case FamilyStructOrphanKin:
		return FamilyStructOrphanKin
	case FamilyStructOrphanFoster:
		return FamilyStructOrphanFoster
	default:
		return FamilyStructAuto
	}
}

// MultipleBirthRates returns delivery-level probabilities (per delivery, strictly separated from
// individuals per 1,000 live births) grounded in Monden, Pison & Smits (2021, Human Reproduction,
// 165 countries) and CDC/NCHS Vital Statistics:
//   - Monozygotic (MZ): globally constant 4.0 / 1,000 deliveries across all eras and regions.
//   - Dizygotic (DZ): country + maternal-age + ART driven (Benin ~27/1,000, Nigeria ~21/1,000,
//     SSA 17-18/1,000, Europe/NA 14-16/1,000, East Asia 6-9/1,000; maternal peak ages 35-39).
//   - Triplets: spontaneous ~0.11 / 1,000 deliveries; ART ~0.74 / 1,000 under modern SET rules.
func MultipleBirthRates(iso3, region string, maternalAge int, isART bool) (mzProb, dzProb, tripletProb float64) {
	mzProb = 0.0040 // 4.0 / 1,000 constant globally

	// Baseline spontaneous DZ rate at reference maternal age 28-31.
	code := strings.ToUpper(strings.TrimSpace(iso3))
	regLow := strings.ToLower(strings.TrimSpace(region))
	var baseDZ float64
	switch code {
	case "BEN":
		baseDZ = 0.0230 // total twinning ~27/1,000 (23 DZ + 4 MZ)
	case "NGA", "GHA", "TGO", "CMR":
		baseDZ = 0.0175 // total twinning ~21.5/1,000
	case "JPN", "KOR", "CHN", "TWN", "VNM", "THA", "PHL", "IDN", "MYS":
		baseDZ = 0.0038 // East/SE Asia total ~7.8/1,000
	case "IND", "PAK", "BGD", "LKA", "NPL":
		baseDZ = 0.0055 // South Asia total ~9.5/1,000
	default:
		switch {
		case strings.Contains(regLow, "sub_saharan") || (strings.Contains(regLow, "africa") && code != "EGY" && code != "MAR" && code != "TUN" && code != "DZA" && code != "LBY"):
			baseDZ = 0.0138 // SSA total ~17.8/1,000
		case strings.Contains(regLow, "east_asia") || strings.Contains(regLow, "southeast_asia"):
			baseDZ = 0.0042
		case strings.Contains(regLow, "europe") || strings.Contains(regLow, "north_america") || code == "USA" || code == "CAN" || code == "AUS" || code == "NZL":
			baseDZ = 0.0108 // Europe/NA total ~14.8/1,000
		default:
			baseDZ = 0.0080 // LatAm / MENA / Global mid ~12.0/1,000
		}
	}

	// Maternal age FSH-driven DZ curve (peaking ages 35-39).
	var ageMult float64
	switch {
	case maternalAge <= 0:
		ageMult = 1.0
	case maternalAge < 20:
		ageMult = 0.55
	case maternalAge < 25:
		ageMult = 0.78
	case maternalAge < 30:
		ageMult = 1.00
	case maternalAge < 35:
		ageMult = 1.28
	case maternalAge <= 39:
		ageMult = 1.55
	default:
		ageMult = 1.25
	}
	dzProb = baseDZ * ageMult
	tripletProb = 0.00011 // ~0.11 / 1,000 spontaneous

	if isART {
		// Modern single-embryo transfer (SET) rules still elevate DZ twins & triplets modestly.
		dzProb = math.Max(dzProb*2.5, 0.052)
		mzProb = 0.0080 // slight zona pellucida splitting bump under ART
		tripletProb = 0.00074
	}
	return mzProb, dzProb, tripletProb
}

// SampleMultipleDelivery draws (fetusCount 1..3, zygosity ""|"mz"|"dz"|"tz") deterministically.
func SampleMultipleDelivery(iso3, region string, maternalAge int, isART bool, rng *kernel.RNG) (int, string) {
	if rng == nil {
		return 1, ""
	}
	mzP, dzP, tripP := MultipleBirthRates(iso3, region, maternalAge, isART)
	u := rng.Float64()
	if u < tripP {
		zRoll := rng.Float64()
		switch {
		case zRoll < 0.08:
			return 3, ZygosityMZ
		case zRoll < 0.35:
			return 3, ZygosityDZ
		default:
			return 3, ZygosityTZ
		}
	}
	if u < tripP+mzP {
		return 2, ZygosityMZ
	}
	if u < tripP+mzP+dzP {
		return 2, ZygosityDZ
	}
	return 1, ""
}

// CorrelatedMZInnate produces an identical-twin InnateAttributes draw (1..20 scale) with r ≈ 0.85 correlation
// (capturing identical genetics + ~15% shared/non-shared prenatal epigenetic variance).
func CorrelatedMZInnate(base InnateAttributes, rng *kernel.RNG) InnateAttributes {
	n := base.Normalized()
	if rng == nil {
		return n
	}
	// On 1..20 scale (mean 10.5, SD ~3.2): Y = 10.5 + 0.85*(X-10.5) + sqrt(1-0.85^2)*3.2*Z (noiseSD ~1.68).
	const r = 0.85
	const noiseSD = 1.68
	corr := func(v int) int {
		y := 10.5 + r*(float64(v)-10.5) + rng.NormFloat64()*noiseSD
		iv := int(math.Round(y))
		if iv < 1 {
			iv = 1
		}
		if iv > 20 {
			iv = 20
		}
		return iv
	}
	return InnateAttributes{
		Intellect: corr(n.Intellect),
		Physique:  corr(n.Physique),
		Charisma:  corr(n.Charisma),
		Willpower: corr(n.Willpower),
		Luck:      corr(n.Luck),
	}
}

// CorrelatedMZLatent produces an identical-twin LatentAptitudes draw (1..20 scale) with r ≈ 0.85 correlation.
func CorrelatedMZLatent(base LatentAptitudes, rng *kernel.RNG) LatentAptitudes {
	n := base.Normalized()
	if rng == nil {
		return n
	}
	const r = 0.85
	const noiseSD = 1.68
	corr := func(v int) int {
		y := 10.5 + r*(float64(v)-10.5) + rng.NormFloat64()*noiseSD
		iv := int(math.Round(y))
		if iv < 1 {
			iv = 1
		}
		if iv > 20 {
			iv = 20
		}
		return iv
	}
	return LatentAptitudes{
		Analytical:  corr(n.Analytical),
		Verbal:      corr(n.Verbal),
		Aesthetic:   corr(n.Aesthetic),
		Kinesthetic: corr(n.Kinesthetic),
		Empathic:    corr(n.Empathic),
		Strategic:   corr(n.Strategic),
		Practical:   corr(n.Practical),
	}
}

// ValidatePointBuyAttributes checks that 5 innate attributes (1..20 scale) satisfy balanced Point-Buy constraints.
func ValidatePointBuyAttributes(a InnateAttributes) bool {
	vals := []int{a.Intellect, a.Physique, a.Charisma, a.Willpower, a.Luck}
	sum := 0
	for _, v := range vals {
		if v < PointBuyStatMin || v > PointBuyStatMax {
			return false
		}
		sum += v
	}
	return sum <= PointBuyTotalMax
}
