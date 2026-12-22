package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// Biological milestone bounds (in months of age) anchored to Wang et al. (2024, JAMA Network Open),
// Leone & Brown (2020, BMJ Global Health), InterLACE (Mishra et al., 2017, Human Reproduction),
// India NFHS-5, and CDC/NCHS NHIS.
const (
	MinMenarcheAgeMonths   = 108 // 9.0y
	MaxMenarcheAgeMonths   = 210 // 17.5y
	MinVoiceBreakMonths    = 132 // 11.0y
	MaxVoiceBreakMonths    = 204 // 17.0y
	MinMenopauseAgeMonths  = 384 // 32.0y (POI tail)
	MaxMenopauseAgeMonths  = 696 // 58.0y
	DefaultMenopauseMonths = 588 // 49.0y legacy fallback
)

// SampleMenarcheAgeMonths deterministically samples female age at menarche (months) calibrated to
// Wang et al. (2024: 12.5y 1950-69 -> 11.9y 2000-05 HIC) and Leone & Brown (2020: 11.9-12.6y HIC,
// 12.0-13.5y South Asia, 13.5-14.5y SSA, +0.5-1.0y rural/undernutrition lag, -0.15y/decade drift).
func SampleMenarcheAgeMonths(
	iso3, region string,
	gdpPerCapitaUSD float64,
	settlementTier string,
	birthYear int,
	famWealthClass string,
	rng *kernel.RNG,
) int {
	if rng == nil {
		return 148
	}
	// Baseline 2020s urban median by region & income.
	var meanYears float64
	regLow := strings.ToLower(strings.TrimSpace(region))
	switch {
	case strings.Contains(regLow, "sub_saharan") || strings.Contains(regLow, "africa") && gdpPerCapitaUSD < 6000:
		meanYears = 13.9
	case strings.Contains(regLow, "south_asia") || strings.EqualFold(iso3, "IND") || strings.EqualFold(iso3, "PAK") || strings.EqualFold(iso3, "BGD"):
		meanYears = 12.8
	case gdpPerCapitaUSD >= 35_000:
		meanYears = 12.0
	case gdpPerCapitaUSD >= 15_000:
		meanYears = 12.3
	case gdpPerCapitaUSD >= 5_000:
		meanYears = 12.7
	default:
		meanYears = 13.4
	}

	// Secular trend: earlier cohorts (e.g. 1960s) experienced menarche ~0.15y/decade later.
	if birthYear > 0 && birthYear < 2020 {
		decadesBefore2020 := float64(2020-birthYear) / 10.0
		if decadesBefore2020 > 6.5 {
			decadesBefore2020 = 6.5
		}
		meanYears += decadesBefore2020 * 0.14
	}

	// Rural / peri-urban and household undernutrition/poverty offsets (+0.5..1.0y).
	if strings.EqualFold(settlementTier, SettlementRural) || strings.EqualFold(settlementTier, "rural") {
		meanYears += 0.55
	}
	switch famWealthClass {
	case FamilyClassExtremePoverty:
		meanYears += 0.55
	case FamilyClassWorkingClass:
		meanYears += 0.15
	case FamilyClassAffluent, FamilyClassUltraWealthy:
		meanYears -= 0.15
	}

	// Normal draw (SD ≈ 1.15 years).
	ageYears := meanYears + rng.NormFloat64()*1.15
	months := int(math.Round(ageYears * 12.0))
	if months < MinMenarcheAgeMonths {
		months = MinMenarcheAgeMonths
	}
	if months > MaxMenopauseAgeMonths && months > MaxMenarcheAgeMonths {
		months = MaxMenarcheAgeMonths
	}
	if months > MaxMenarcheAgeMonths {
		months = MaxMenarcheAgeMonths
	}
	return months
}

// SampleVoiceBreakAgeMonths deterministically samples male pubertal voice-breaking age (months)
// around 13.1-13.6y HIC baseline with nutrition/rural/income lag shift and secular trend.
func SampleVoiceBreakAgeMonths(
	iso3, region string,
	gdpPerCapitaUSD float64,
	settlementTier string,
	birthYear int,
	famWealthClass string,
	rng *kernel.RNG,
) int {
	if rng == nil {
		return 161
	}
	var meanYears float64
	regLow := strings.ToLower(strings.TrimSpace(region))
	switch {
	case strings.Contains(regLow, "sub_saharan") || (strings.Contains(regLow, "africa") && gdpPerCapitaUSD < 6000):
		meanYears = 14.25
	case strings.Contains(regLow, "south_asia") || strings.EqualFold(iso3, "IND") || strings.EqualFold(iso3, "PAK") || strings.EqualFold(iso3, "BGD"):
		meanYears = 13.75
	case gdpPerCapitaUSD >= 35_000:
		meanYears = 13.25
	case gdpPerCapitaUSD >= 15_000:
		meanYears = 13.45
	default:
		meanYears = 13.85
	}
	if birthYear > 0 && birthYear < 2020 {
		decades := math.Min(float64(2020-birthYear)/10.0, 6.5)
		meanYears += decades * 0.10
	}
	if strings.EqualFold(settlementTier, SettlementRural) || strings.EqualFold(settlementTier, "rural") {
		meanYears += 0.35
	}
	if famWealthClass == FamilyClassExtremePoverty {
		meanYears += 0.45
	}
	ageYears := meanYears + rng.NormFloat64()*0.95
	months := int(math.Round(ageYears * 12.0))
	if months < MinVoiceBreakMonths {
		months = MinVoiceBreakMonths
	}
	if months > MaxVoiceBreakMonths {
		months = MaxVoiceBreakMonths
	}
	return months
}

// SampleMenopauseAgeMonths samples individualized natural menopause age (months) anchored to
// InterLACE (Mishra et al., 2017: 50.5-51.4y HIC, 2.0% POI <40, 7.6% early 40-44; 2.0x smoking/underweight risk)
// and India NFHS-5 (46-47y LMIC median).
func SampleMenopauseAgeMonths(
	iso3, region string,
	gdpPerCapitaUSD float64,
	smoker, underweight bool,
	rng *kernel.RNG,
) int {
	if rng == nil {
		return 606
	}
	// Baseline median by income/region.
	var medianYears float64
	regLow := strings.ToLower(strings.TrimSpace(region))
	switch {
	case strings.EqualFold(iso3, "IND") || strings.EqualFold(iso3, "BGD") || strings.EqualFold(iso3, "PAK") || strings.Contains(regLow, "south_asia"):
		medianYears = 46.8
	case strings.Contains(regLow, "sub_saharan") || gdpPerCapitaUSD < 4_000:
		medianYears = 47.4
	case gdpPerCapitaUSD < 12_000:
		medianYears = 48.6
	case gdpPerCapitaUSD < 28_000:
		medianYears = 49.8
	default:
		medianYears = 51.0
	}

	// Risk multiplier for POI (<40y) and early menopause (40-44y): 2.0x for current smoking or underweight BMI.
	riskMult := 1.0
	if smoker {
		riskMult *= 1.95
		medianYears -= 1.4
	}
	if underweight {
		riskMult *= 1.65
		medianYears -= 0.9
	}

	// Mixture draw: explicit InterLACE POI (<40) and Early (40-44) tails + Normal main mode (SD ≈ 3.4y).
	poiProb := math.Min(0.08, 0.020*riskMult)
	earlyProb := math.Min(0.22, 0.076*riskMult)
	u := rng.Float64()
	var ageYears float64
	switch {
	case u < poiProb:
		// Primary Ovarian Insufficiency (<40y, typically 33..39.8y).
		ageYears = 34.0 + rng.Float64()*5.8
	case u < poiProb+earlyProb:
		// Early natural menopause (40.0..44.9y).
		ageYears = 40.0 + rng.Float64()*4.9
	default:
		ageYears = medianYears + rng.NormFloat64()*3.2
		if ageYears < 45.0 {
			ageYears = 45.0 + rng.Float64()*2.5
		}
	}
	months := int(math.Round(ageYears * 12.0))
	if months < MinMenopauseAgeMonths {
		months = MinMenopauseAgeMonths
	}
	if months > MaxMenopauseAgeMonths {
		months = MaxMenopauseAgeMonths
	}
	return months
}

// AnnualSurgicalMenopauseProb returns annual probability of surgical menopause (hysterectomy /
// bilateral oophorectomy) calibrated to CDC/NCHS NHIS (HIC) & India NFHS-5 age profiles.
func AnnualSurgicalMenopauseProb(ageYears int, iso3 string, gdpPerCapitaUSD float64) float64 {
	if ageYears < 30 || ageYears >= 54 {
		return 0
	}
	var base float64
	switch {
	case ageYears < 35:
		base = 0.0018
	case ageYears < 40:
		base = 0.0042
	case ageYears < 45:
		base = 0.0072
	case ageYears < 50:
		base = 0.0085
	default:
		base = 0.0055
	}
	code := strings.ToUpper(strings.TrimSpace(iso3))
	switch {
	case code == "USA":
		base *= 1.18
	case code == "IND":
		base *= 1.10 // NFHS-5 elevated surgical hysterectomy prevalence in ages 35-49
	case gdpPerCapitaUSD < 3_500:
		base *= 0.45 // Lower surgical access in low-income settings
	}
	return base
}

// EarlyMenopauseNCDMultiplier returns the documented CVD/osteoporosis health hazard multiplier
// when natural or surgical menopause occurs before age 45 (+35% baseline; mitigated to +8% with HRT).
func EarlyMenopauseNCDMultiplier(pc PersonComponent) float64 {
	if pc.BiologicalSex != BioSexFemale || (!pc.MenopauseOccurred && !pc.SurgicalMenopause) {
		return 1.0
	}
	if pc.MenopauseAgeMonths <= 0 || pc.MenopauseAgeMonths >= 45*12 {
		return 1.0
	}
	if pc.HRTActive {
		return 1.08
	}
	return 1.35
}

// EffectiveMenopauseAgeMonths returns pc.MenopauseAgeMonths or legacy 49y (588m) fallback.
func EffectiveMenopauseAgeMonths(pc PersonComponent) int {
	if pc.MenopauseAgeMonths > 0 {
		return pc.MenopauseAgeMonths
	}
	return DefaultMenopauseMonths
}

// FecundabilityFactorForPerson smoothly tapers natural fecundability to zero approaching
// individualized MenopauseAgeMonths (replacing the legacy hard age-49 step function).
func FecundabilityFactorForPerson(pc PersonComponent) float64 {
	if pc.MenopauseOccurred || pc.SurgicalMenopause {
		return 0
	}
	if pc.AgeYears < 18 {
		return 0
	}
	menoMonths := EffectiveMenopauseAgeMonths(pc)
	ageMonths := pc.AgeYears * 12
	if ageMonths >= menoMonths {
		return 0
	}
	// Legacy curve anchored at 49y shifted smoothly to the person's individualized menopause threshold.
	monthsUntilMeno := menoMonths - ageMonths
	base := ageFecundabilityFactor(pc.AgeYears)
	if pc.MenopauseAgeMonths == 0 {
		return base
	}
	// When individualized menopause extends past 49 (e.g. 52-55y), allow low residual perimenopausal fecundability.
	if base == 0 && monthsUntilMeno > 0 {
		base = 0.035
	}
	// Smooth linear perimenopause taper across the final 60 months before menopause.
	if monthsUntilMeno < 60 {
		taper := float64(monthsUntilMeno) / 60.0
		if taper < 0 {
			taper = 0
		}
		if base > taper*0.45 {
			base = taper * 0.45
		}
	}
	return math.Max(0, math.Min(1.0, base))
}

// MonthlyTTCConceptionProbForPerson computes individualized TTC conception probability using FecundabilityFactorForPerson.
func MonthlyTTCConceptionProbForPerson(gestPC PersonComponent, health, stress float64) float64 {
	fAge := FecundabilityFactorForPerson(gestPC)
	if fAge <= 0 {
		return 0
	}
	p := 0.22 * fAge
	if gestPC.MenopauseAgeMonths == 0 && gestPC.AgeYears >= 45 && gestPC.AgeYears <= 48 {
		p = 0.01
	}
	if health < 50 || stress >= 80 {
		p *= 0.65
	}
	return math.Max(0, math.Min(0.65, p))
}

// MonthlyUnplannedConceptionProbForPerson computes individualized monthly unplanned conception probability.
func MonthlyUnplannedConceptionProbForPerson(gestPC PersonComponent, stance string, health, stress float64) float64 {
	fAge := FecundabilityFactorForPerson(gestPC)
	if fAge <= 0 {
		return 0
	}
	var base float64
	switch NormalizeContraceptionStance(stance) {
	case ContraceptionBarrierPill:
		base = 0.0106
	case ContraceptionLARC:
		base = 0.00067
	default:
		base = 0.2200
	}
	p := base * fAge
	if health < 50 || stress >= 80 {
		p *= 0.65
	}
	return math.Max(0, math.Min(0.65, p))
}
