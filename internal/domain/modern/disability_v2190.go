package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// v2.19.0 I2: Consolidated Disability, Positive-Capability Neurodivergence,
// Assistive Tech Subsidies, Para-Sports, Disabled-Child Caregiving & Adult Hikikomori.

const (
	VisionTierNone      = ""
	VisionTierLowVision = "low_vision"
	VisionTierBlind     = "blind"

	HearingTierNone          = ""
	HearingTierHardOfHearing = "hard_of_hearing"
	HearingTierDeaf          = "deaf"

	CPSubtypeNone       = ""
	CPSubtypeSpastic    = "spastic"
	CPSubtypeDyskinetic = "dyskinetic"
	CPSubtypeAtaxic     = "ataxic"
)

const (
	DisabilityPresetRandom       = "random"
	DisabilityPresetNone         = "none"
	DisabilityPresetAutism       = "autism"
	DisabilityPresetADHD         = "adhd"
	DisabilityPresetDyslexia     = "dyslexia"
	DisabilityPresetLowVision    = "low_vision"
	DisabilityPresetBlind        = "blind"
	DisabilityPresetHardHearing  = "hard_of_hearing"
	DisabilityPresetDeaf         = "deaf"
	DisabilityPresetMobilityG2   = "mobility_gmfcs2"
	DisabilityPresetCPSpastic    = "mobility_cp_spastic"
	DisabilityPresetDownSyndrome = "down_syndrome"
	DisabilityPresetIntellectT1  = "intellectual_t1"
)

const (
	SpecialNeedsNone              = ""
	SpecialNeedsEarlyIntervention = "early_intervention"
	SpecialNeedsIEPAdvocacy       = "iep_advocacy"
	SpecialNeedsRespiteCare       = "respite_care"
	SpecialNeedsGuardianshipTrust = "guardianship_trust"
)

const (
	// Assistive item granted_tags aggregated into ItemAggregateEffects.
	TagAssistiveMobility = "assistive_mobility"
	TagAssistiveHearing  = "assistive_hearing"
	TagAssistiveVision   = "assistive_vision"
	TagAssistiveAAC      = "assistive_aac"
)

const (
	StoryletNeuroLateDiagnosis    = "v2190_neuro_late_diagnosis"
	StoryletHikikomoriOutreach    = "v2190_hikikomori_outreach"
	StoryletDisabledChildGuidance = "v2190_disabled_child_guidance"
)

// DisabilityProfile stores sensory, graded mobility/CP, developmental, positive-capability
// neurodivergence, accommodation, and adult Hikikomori state (omitempty for golden save compat).
type DisabilityProfile struct {
	VisionTier                 string      `json:"vision_tier,omitempty"`
	VisionCongenital           bool        `json:"vision_congenital,omitempty"`
	HearingTier                string      `json:"hearing_tier,omitempty"`
	HearingCongenital          bool        `json:"hearing_congenital,omitempty"`
	MobilityGMFCS              int         `json:"mobility_gmfcs,omitempty"` // 0..5
	CPSubtype                  string      `json:"cp_subtype,omitempty"`     // spastic|dyskinetic|ataxic
	DownSyndrome               bool        `json:"down_syndrome,omitempty"`
	IntellectualSupportTier    int         `json:"intellectual_support_tier,omitempty"` // 0..3
	Autism                     bool        `json:"autism,omitempty"`
	AutismDiagnosed            bool        `json:"autism_diagnosed,omitempty"`
	ADHD                       bool        `json:"adhd,omitempty"`
	ADHDDiagnosed              bool        `json:"adhd_diagnosed,omitempty"`
	Dyslexia                   bool        `json:"dyslexia,omitempty"`
	DyslexiaDiagnosed          bool        `json:"dyslexia_diagnosed,omitempty"`
	MaskingBurnout             float64     `json:"masking_burnout,omitempty"`
	AccommodationsGranted      bool        `json:"accommodations_granted,omitempty"`
	IEPActive                  bool        `json:"iep_active,omitempty"`
	AccommodationRequestedTick kernel.Tick `json:"accommodation_requested_tick,omitempty"`
	HikikomoriActive           bool        `json:"hikikomori_active,omitempty"`
	HikikomoriMonths           int         `json:"hikikomori_months,omitempty"`
	HikikomoriReentryStage     int         `json:"hikikomori_reentry_stage,omitempty"` // 0..3
}

// HasAnyNeurodivergence returns true when autism, ADHD, or dyslexia is present.
func (d *DisabilityProfile) HasAnyNeurodivergence() bool {
	return d != nil && (d.Autism || d.ADHD || d.Dyslexia)
}

// HasAnyCondition returns true if any sensory, mobility, developmental, or neurodivergent trait is present.
func (d *DisabilityProfile) HasAnyCondition() bool {
	if d == nil {
		return false
	}
	return d.VisionTier != "" || d.HearingTier != "" || d.MobilityGMFCS > 0 ||
		d.DownSyndrome || d.IntellectualSupportTier > 0 || d.HasAnyNeurodivergence()
}

// AllDisabilityStudioPresets returns deterministic Custom Birth Studio picker IDs.
func AllDisabilityStudioPresets() []string {
	return []string{
		DisabilityPresetRandom,
		DisabilityPresetNone,
		DisabilityPresetAutism,
		DisabilityPresetADHD,
		DisabilityPresetDyslexia,
		DisabilityPresetLowVision,
		DisabilityPresetBlind,
		DisabilityPresetHardHearing,
		DisabilityPresetDeaf,
		DisabilityPresetMobilityG2,
		DisabilityPresetCPSpastic,
		DisabilityPresetDownSyndrome,
		DisabilityPresetIntellectT1,
	}
}

// NormalizeDisabilityPreset canonicalizes a Custom Birth Studio disability/neurodivergence selection.
func NormalizeDisabilityPreset(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", DisabilityPresetRandom:
		return DisabilityPresetRandom
	case DisabilityPresetNone:
		return DisabilityPresetNone
	case DisabilityPresetAutism:
		return DisabilityPresetAutism
	case DisabilityPresetADHD:
		return DisabilityPresetADHD
	case DisabilityPresetDyslexia:
		return DisabilityPresetDyslexia
	case DisabilityPresetLowVision:
		return DisabilityPresetLowVision
	case DisabilityPresetBlind:
		return DisabilityPresetBlind
	case DisabilityPresetHardHearing:
		return DisabilityPresetHardHearing
	case DisabilityPresetDeaf:
		return DisabilityPresetDeaf
	case DisabilityPresetMobilityG2:
		return DisabilityPresetMobilityG2
	case DisabilityPresetCPSpastic:
		return DisabilityPresetCPSpastic
	case DisabilityPresetDownSyndrome:
		return DisabilityPresetDownSyndrome
	case DisabilityPresetIntellectT1:
		return DisabilityPresetIntellectT1
	default:
		return DisabilityPresetRandom
	}
}

// DownSyndromeBirthProb returns empirical maternal-age-calibrated Trisomy 21 live-birth probability.
func DownSyndromeBirthProb(maternalAge int) float64 {
	if maternalAge < 15 {
		maternalAge = 20
	}
	if maternalAge > 50 {
		maternalAge = 50
	}
	// Empirical Morris et al. exponential curve: ~0.0007 at 25, ~0.0028 at 35, ~0.010 at 40, ~0.032 at 45.
	p := 0.0006 + math.Exp(-16.2395+0.286*float64(maternalAge))
	return clampApt(p, 0.0006, 0.05)
}

// CountryEarlyDiagnosisProb returns childhood diagnosis rate calibrated by healthcare regime.
func CountryEarlyDiagnosisProb(regime string) float64 {
	switch strings.ToLower(strings.TrimSpace(regime)) {
	case HealthRegimeUTF, HealthRegimeUSI, HealthcareRegimeUniversal:
		return 0.78
	case HealthRegimeMEP, HealthcareRegimeMixedEmployer:
		return 0.62
	default:
		return 0.24
	}
}

// BuildDisabilityProfileFromPreset applies an explicit Studio preset or samples empirical birth incidence.
func BuildDisabilityProfileFromPreset(preset string, maternalAge int, regime string, rng *kernel.RNG) *DisabilityProfile {
	norm := NormalizeDisabilityPreset(preset)
	if norm == DisabilityPresetNone {
		return nil
	}
	diagProb := CountryEarlyDiagnosisProb(regime)
	if norm != DisabilityPresetRandom {
		dp := &DisabilityProfile{}
		switch norm {
		case DisabilityPresetAutism:
			dp.Autism = true
			dp.AutismDiagnosed = true
		case DisabilityPresetADHD:
			dp.ADHD = true
			dp.ADHDDiagnosed = true
		case DisabilityPresetDyslexia:
			dp.Dyslexia = true
			dp.DyslexiaDiagnosed = true
		case DisabilityPresetLowVision:
			dp.VisionTier = VisionTierLowVision
			dp.VisionCongenital = true
		case DisabilityPresetBlind:
			dp.VisionTier = VisionTierBlind
			dp.VisionCongenital = true
		case DisabilityPresetHardHearing:
			dp.HearingTier = HearingTierHardOfHearing
			dp.HearingCongenital = true
		case DisabilityPresetDeaf:
			dp.HearingTier = HearingTierDeaf
			dp.HearingCongenital = true
		case DisabilityPresetMobilityG2:
			dp.MobilityGMFCS = 2
		case DisabilityPresetCPSpastic:
			dp.MobilityGMFCS = 3
			dp.CPSubtype = CPSubtypeSpastic
		case DisabilityPresetDownSyndrome:
			dp.DownSyndrome = true
			dp.IntellectualSupportTier = 1
		case DisabilityPresetIntellectT1:
			dp.IntellectualSupportTier = 1
		}
		return dp
	}
	if rng == nil {
		return nil
	}
	dp := &DisabilityProfile{}
	// Positive-capability neurodivergence empirical global prevalence:
	// Autism ~1/127 (~0.79%), ADHD ~5.0%, Dyslexia ~7.0%.
	if rng.Float64() < 1.0/127.0 {
		dp.Autism = true
		dp.AutismDiagnosed = rng.Float64() < diagProb
	}
	if rng.Float64() < 0.05 {
		dp.ADHD = true
		dp.ADHDDiagnosed = rng.Float64() < diagProb
	}
	if rng.Float64() < 0.07 {
		dp.Dyslexia = true
		dp.DyslexiaDiagnosed = rng.Float64() < diagProb
	}
	// Congenital sensory & mobility/CP rates.
	if r := rng.Float64(); r < 0.0012 {
		dp.VisionTier = VisionTierBlind
		dp.VisionCongenital = true
	} else if r < 0.0055 {
		dp.VisionTier = VisionTierLowVision
		dp.VisionCongenital = true
	}
	if r := rng.Float64(); r < 0.0018 {
		dp.HearingTier = HearingTierDeaf
		dp.HearingCongenital = true
	} else if r < 0.0058 {
		dp.HearingTier = HearingTierHardOfHearing
		dp.HearingCongenital = true
	}
	if rng.Float64() < 0.0022 {
		dp.MobilityGMFCS = 1 + rng.IntN(4) // GMFCS 1..4
		subtypes := []string{CPSubtypeSpastic, CPSubtypeDyskinetic, CPSubtypeAtaxic}
		dp.CPSubtype = subtypes[rng.IntN(len(subtypes))]
	}
	if rng.Float64() < DownSyndromeBirthProb(maternalAge) {
		dp.DownSyndrome = true
		dp.IntellectualSupportTier = 1
		if rng.Float64() < 0.30 {
			dp.IntellectualSupportTier = 2
		}
	} else if rng.Float64() < 0.018 {
		// Intellectual disability (~2% total including DS), split across 3 support tiers (85%/11%/4%).
		tRoll := rng.Float64()
		switch {
		case tRoll < 0.85:
			dp.IntellectualSupportTier = 1
		case tRoll < 0.96:
			dp.IntellectualSupportTier = 2
		default:
			dp.IntellectualSupportTier = 3
		}
	}
	if !dp.HasAnyCondition() {
		return nil
	}
	return dp
}

// NeurodivergenceAptitudeUpsides returns strictly POSITIVE-CAPABILITY aptitude bonuses (+3..+4)
// across cognitive/creative/spatial axes (never flat debuffs).
type NeurodivergenceAptitudeUpsides struct {
	AnalyticalSystemsBonus float64
	CreativeAgilityBonus   float64
	SpatialNarrativeBonus  float64
}

// ComputeNeurodivergenceUpsides maps neurodivergent profiles to balanced +3..+4 aptitude ceiling upsides.
func ComputeNeurodivergenceUpsides(dp *DisabilityProfile) NeurodivergenceAptitudeUpsides {
	var out NeurodivergenceAptitudeUpsides
	if dp == nil {
		return out
	}
	if dp.Autism {
		out.AnalyticalSystemsBonus += 4.0 // deep systems & pattern synthesis
	}
	if dp.ADHD {
		out.CreativeAgilityBonus += 3.5 // divergent ideation & rapid crisis agility
	}
	if dp.Dyslexia {
		out.SpatialNarrativeBonus += 4.0 // big-picture spatial & narrative reasoning
	}
	return out
}

// DisabilityEffectiveBandwidthFriction computes accessibility friction offset by assistive tech and accommodations.
func DisabilityEffectiveBandwidthFriction(dp *DisabilityProfile, agg ItemAggregateEffects) int {
	if dp == nil {
		return 0
	}
	friction := 0
	if dp.MobilityGMFCS >= 2 {
		base := dp.MobilityGMFCS + 1
		if agg.HasAssistiveMobility {
			base = max(0, base-4)
		}
		friction += base
	}
	if dp.VisionTier == VisionTierBlind {
		if !agg.HasAssistiveVision {
			friction += 5
		} else {
			friction += 1
		}
	} else if dp.VisionTier == VisionTierLowVision && !agg.HasAssistiveVision {
		friction += 2
	}
	if dp.HearingTier == HearingTierDeaf {
		if !agg.HasAssistiveHearing && !agg.HasAssistiveAAC {
			friction += 4
		} else {
			friction += 1
		}
	} else if dp.HearingTier == HearingTierHardOfHearing && !agg.HasAssistiveHearing {
		friction += 2
	}
	// Sensory/masking friction for unaccommodated neurodivergence (cleared when accommodated!).
	if dp.HasAnyNeurodivergence() && !dp.AccommodationsGranted && !dp.IEPActive {
		if dp.MaskingBurnout >= 45 {
			friction += 3
		} else {
			friction += 1
		}
	}
	if dp.AccommodationsGranted || dp.IEPActive {
		friction = max(0, friction-3)
	}
	return min(friction, 10)
}

// AssistiveDeviceOOPMultiplier returns out-of-pocket price fraction after health-system subsidy.
func AssistiveDeviceOOPMultiplier(regime string, hasInsurance bool) float64 {
	switch strings.ToLower(strings.TrimSpace(regime)) {
	case HealthRegimeUTF, HealthRegimeUSI, HealthcareRegimeUniversal:
		return 0.15 // 85% subsidized
	case HealthRegimeMEP, HealthcareRegimeMixedEmployer:
		if hasInsurance {
			return 0.30
		}
		return 0.65
	default:
		if hasInsurance {
			return 0.55
		}
		return 0.85
	}
}

// IsAssistiveItemDef returns true if the ItemDef carries any assistive device tag.
func IsAssistiveItemDef(def kernel.ItemDef) bool {
	for _, tag := range def.GrantedTags {
		switch tag {
		case TagAssistiveMobility, TagAssistiveHearing, TagAssistiveVision, TagAssistiveAAC:
			return true
		}
	}
	return false
}

// HikikomoriOnsetHazard computes monthly onset probability of adult prolonged social withdrawal
// (KR eundun-hyeong oetori / JP hikikomori elevated empirical baselines + global tail).
func HikikomoriOnsetHazard(iso3 string, ageYears, isolationMonths int, stress float64, unemployed, hasMH bool) float64 {
	if ageYears < 18 || ageYears > 55 || isolationMonths < 6 {
		return 0
	}
	iso := strings.ToUpper(strings.TrimSpace(iso3))
	base := 0.0035 // global tail
	switch iso {
	case "KOR", "JPN":
		base = 0.016 // elevated empirical East Asian baseline (~2-5% young adult prevalence)
	case "ITA", "ESP", "FRA", "USA", "GBR":
		base = 0.006
	}
	if unemployed {
		base *= 1.80
	}
	if hasMH {
		base *= 1.65
	}
	if stress >= 75 {
		base *= 1.35
	}
	if isolationMonths >= 12 {
		base *= 1.45
	}
	return clampApt(base, 0, 0.14)
}

// SpecialNeedsCareMonthlyUSD returns unsubsidized monthly therapy/respite USD minor cost for a disabled child.
func SpecialNeedsCareMonthlyUSD(plan string) kernel.Amount {
	switch plan {
	case SpecialNeedsEarlyIntervention:
		return 45_000
	case SpecialNeedsIEPAdvocacy:
		return 18_000
	case SpecialNeedsRespiteCare:
		return 32_000
	case SpecialNeedsGuardianshipTrust:
		return 25_000
	default:
		return 0
	}
}
