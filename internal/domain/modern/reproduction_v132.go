package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// Prenatal preparation tiers and pregnancy origin constants (v0.13.2).
const (
	PrenatalPrepNone          = "none"
	PrenatalPrepStandard      = "standard"
	PrenatalPrepComprehensive = "comprehensive"

	PregnancyOriginNatural = "natural"
	PregnancyOriginCasual  = "casual"
	PregnancyOriginIVF     = "ivf"

	AdoptBracketInfant = "infant"
	AdoptBracketYoung  = "young"
	AdoptBracketOlder  = "older"

	StoryletPrenatalScreening35 = "repro_prenatal_screening_35"
	StoryletBirthParentalLeave  = "repro_birth_parental_leave"
	StoryletFamilyAdoptionMatch = "family_adoption_match"
)

// IVFCycleState tracks an in-progress 3-month IVF/ART cycle in SocialProfileComponent.
type IVFCycleState struct {
	MonthsLeft  int               `json:"months_left"`
	TotalMonths int               `json:"total_months"`
	PartnerID   kernel.EntityID   `json:"partner_id,omitempty"`
	DonorEgg    bool              `json:"donor_egg,omitempty"`
	DonorSperm  bool              `json:"donor_sperm,omitempty"`
	EggAgeYears int               `json:"egg_age_years"`
	CountryISO3 string            `json:"country_iso3,omitempty"`
	CostPaid    kernel.Amount     `json:"cost_paid,omitempty"`
	Currency    kernel.ResourceID `json:"currency,omitempty"`
}

// SurrogacyState tracks a 12-15 month gestational surrogacy matching and gestation pipeline.
type SurrogacyState struct {
	MonthsLeft           int               `json:"months_left"`
	TotalMonths          int               `json:"total_months"`
	PartnerID            kernel.EntityID   `json:"partner_id,omitempty"`
	CrossBorder          bool              `json:"cross_border,omitempty"`
	ExtraterritorialRisk bool              `json:"extraterritorial_risk,omitempty"`
	RetryCount           int               `json:"retry_count,omitempty"`
	CountryISO3          string            `json:"country_iso3,omitempty"`
	CostPaid             kernel.Amount     `json:"cost_paid,omitempty"`
	Currency             kernel.ResourceID `json:"currency,omitempty"`
}

// AdoptionState tracks an active domestic or international adoption waitlist and home-study approval.
type AdoptionState struct {
	Bracket         string            `json:"bracket"`
	International   bool              `json:"international,omitempty"`
	MonthsLeft      int               `json:"months_left"`
	TotalMonths     int               `json:"total_months"`
	HomeStudyPassed bool              `json:"home_study_passed,omitempty"`
	MatchPending    bool              `json:"match_pending,omitempty"`
	PartnerID       kernel.EntityID   `json:"partner_id,omitempty"`
	CountryISO3     string            `json:"country_iso3,omitempty"`
	CostPaid        kernel.Amount     `json:"cost_paid,omitempty"`
	Currency        kernel.ResourceID `json:"currency,omitempty"`
}

// MonthlyTTCConceptionProb computes monthly clinical fecundability for planned natural Trying-to-Conceive (age-calibrated curve).
func MonthlyTTCConceptionProb(ageYears int, health, stress float64) float64 {
	fAge := ageFecundabilityFactor(ageYears)
	if fAge <= 0 {
		return 0
	}
	p := 0.22 * fAge
	if ageYears >= 45 && ageYears <= 48 {
		p = 0.01
	}
	if health < 50 || stress >= 80 {
		p *= 0.65
	}
	return math.Max(0, math.Min(0.65, p))
}

// NormalizePrenatalPrepTier canonicalizes prenatal preparation tier strings safely.
func NormalizePrenatalPrepTier(tier string) string {
	switch strings.ToLower(strings.TrimSpace(tier)) {
	case PrenatalPrepStandard:
		return PrenatalPrepStandard
	case PrenatalPrepComprehensive:
		return PrenatalPrepComprehensive
	default:
		return PrenatalPrepNone
	}
}

// DeliveryComplicationProb returns smooth age-calibrated maternal delivery complication risk (v2.19.0 I5).
func DeliveryComplicationProb(ageYears int, twins bool, prepTier string) float64 {
	// Smooth logistic age curve replacing discrete <35/39/44 step cliffs (~0.04 at 28, ~0.075 at 36, ~0.14 at 42, ~0.21 at 47).
	p := 0.032 + 0.21/(1.0+math.Exp(-0.24*(float64(ageYears)-40.0)))
	if twins {
		p += 0.06
	}
	switch NormalizePrenatalPrepTier(prepTier) {
	case PrenatalPrepStandard:
		p *= 0.78
	case PrenatalPrepComprehensive:
		p *= 0.55
	case PrenatalPrepNone:
	}
	return math.Max(0, math.Min(0.60, p))
}

// CanCarryIVF enforces strict gestational eligibility, max-1 active pregnancy lock, and 3m postpartum cooldown.
func CanCarryIVF(gestPC PersonComponent, gestAlive bool, currentTick kernel.Tick, useDonorEgg bool) (bool, string) {
	if !gestAlive {
		return false, "not_alive"
	}
	if gestPC.AgeYears < 20 {
		return false, "underage"
	}
	if gestPC.AgeYears > 48 {
		return false, "age_limit"
	}
	if gestPC.BiologicalSex != BioSexFemale {
		return false, "biological_sex"
	}
	if gestPC.SurgicalMenopause {
		return false, "surgical_menopause"
	}
	if gestPC.MenopauseOccurred || (gestPC.MenopauseAgeMonths > 0 && gestPC.AgeYears*12 >= gestPC.MenopauseAgeMonths) {
		return false, "menopause"
	}
	if (gestPC.TransitionState == TransitionMedical || gestPC.HadMedicalTransition) && !gestPC.FertilityPreserved && !useDonorEgg {
		return false, "medical_transition"
	}
	if gestPC.PregnancyMonthsLeft > 0 {
		return false, "already_pregnant"
	}
	if gestPC.PostpartumCooldownUntilTick > currentTick {
		return false, "postpartum_cooldown"
	}
	return true, ""
}

// IVFCycleSuccessProb returns smooth SART/ASRM 3-month IVF live-birth probability (v2.19.0 I5).
func IVFCycleSuccessProb(eggAgeYears int, useDonorEgg bool, health, stress float64) float64 {
	var p float64
	if useDonorEgg {
		p = 0.45
	} else {
		if eggAgeYears < 20 || eggAgeYears > 48 {
			return 0
		}
		// Smooth SART/ASRM logistic decline (~0.48 at 30, ~0.36 at 37, ~0.20 at 42, ~0.09 at 46).
		p = 0.04 + 0.47/(1.0+math.Exp(0.28*(float64(eggAgeYears)-39.2)))
	}
	// Smooth health & stress dampening rather than hard HP<50/stress>=80 cliffs.
	if health < 65 {
		p *= clampApt(1.0-0.008*(65.0-health), 0.70, 1.0)
	}
	if stress > 65 {
		p *= clampApt(1.0-0.008*(stress-65.0), 0.72, 1.0)
	}
	return math.Max(0, math.Min(0.75, p))
}

// IVFSubsidyOOPMult scales domestic IVF clinic out-of-pocket charges by sovereign public ART subsidy regimes.
func IVFSubsidyOOPMult(iso3 string) float64 {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "ISR", "DNK", "FRA", "GBR", "BEL", "SWE":
		return 0.40
	case "DEU", "AUS", "CAN", "JPN", "NOR", "FIN", "NLD", "ESP":
		return 0.60
	default:
		return 1.00
	}
}

func isStrictMarriedARTISO(iso3 string) bool {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "TUR", "SAU", "IRN", "CHN", "JPN", "KOR", "ARE", "QAT", "KWT", "OMN", "BHR", "EGY", "IDN", "MYS", "PAK", "BGD", "NGA", "SGP", "TWN", "THA":
		return true
	default:
		return false
	}
}

// CanAccessIVF checks v0.13.1 sovereign ART/parenting rules for same-sex couples, single women, and heterosexual couples.
func CanAccessIVF(iso3 string, isSameSexCouple, isSingleWoman, isMarried bool) (bool, string) {
	law, ok := IdentityFamilyLawFor(iso3)
	if isSameSexCouple {
		if !ok || (law.ParentingTier != ParentingJointAdoptionART && (law.ParentingTier != ParentingStepchildLimited || law.UnionTier != UnionMarriageEqual)) {
			return false, "modern.err.ivf_same_sex_barred"
		}
		return true, ""
	}
	if isStrictMarriedARTISO(iso3) && (isSingleWoman || !isMarried) {
		return false, "modern.err.ivf_married_required"
	}
	return true, ""
}

// CanAdoptChild validates sovereign domestic/agency adoption eligibility against v0.13.1 parenting law.
func CanAdoptChild(iso3 string, isSameSexCouple, isSingleAdult bool) (bool, string) {
	law, ok := IdentityFamilyLawFor(iso3)
	if isSameSexCouple {
		if !ok || law.ParentingTier != ParentingJointAdoptionART {
			return false, "modern.err.adoption_same_sex_barred"
		}
		return true, ""
	}
	if isSingleAdult && isStrictMarriedARTISO(iso3) {
		return false, "modern.err.adoption_married_required"
	}
	return true, ""
}

// NormalizeAdoptBracket canonicalizes adoption age brackets ("infant" | "young" | "older").
func NormalizeAdoptBracket(bracket string) string {
	switch strings.ToLower(strings.TrimSpace(bracket)) {
	case AdoptBracketYoung:
		return AdoptBracketYoung
	case AdoptBracketOlder:
		return AdoptBracketOlder
	default:
		return AdoptBracketInfant
	}
}

// AdoptionWaitlistRange returns waitlist month bounds and scaled median-wage cost multiplier (bps).
func AdoptionWaitlistRange(bracket string, international bool) (minMonths, maxMonths int, wageMultBps int64) {
	b := NormalizeAdoptBracket(bracket)
	if international {
		switch b {
		case AdoptBracketYoung:
			return 12, 18, 45_000 // 4.5x wage
		case AdoptBracketOlder:
			return 8, 12, 35_000 // 3.5x wage
		default:
			return 18, 24, 55_000 // 5.5x wage
		}
	}
	switch b {
	case AdoptBracketYoung:
		return 8, 14, 14_000 // 1.4x wage
	case AdoptBracketOlder:
		return 4, 8, 8_000 // 0.8x wage
	default:
		return 14, 22, 22_000 // 2.2x wage
	}
}

// SurrogacyTerms returns matching+gestation timeline (months) and city median-wage fee multiplier (bps).
func SurrogacyTerms(iso3 string, crossBorder bool) (months int, wageMultBps int64) {
	if crossBorder {
		return 15, 180_000 // 18.0x city median monthly wage
	}
	law, ok := IdentityFamilyLawFor(iso3)
	if !ok {
		return 15, 180_000
	}
	switch law.Surrogacy {
	case SurrogacyCommercialPermitted:
		return 12, 140_000 // 14.0x
	case SurrogacyAltruisticOnly:
		return 15, 85_000 // 8.5x (expenses/legal only)
	case SurrogacyHeteroOnly:
		return 13, 120_000 // 12.0x
	case SurrogacyBanned:
		return 15, 180_000
	}
	return 15, 180_000
}

// ParentalLeavePolicyFor returns statutory paid/short job-protected parental leave terms by sovereign OECD/ILO regime.
func ParentalLeavePolicyFor(iso3 string, isGestational bool, formalRung int) (fullMonths, shortMonths int, payRatio float64) {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	switch code {
	case "SWE", "NOR", "FIN", "DNK", "ISL", "DEU", "AUT", "FRA", "ESP", "PRT", "BEL", "NLD", "RUS", "BLR", "EST", "LTU", "LVA", "CAN", "JPN", "KOR":
		if isGestational {
			return 6, 2, 0.80
		}
		return 2, 1, 0.80
	case "USA":
		if formalRung >= 3 {
			if isGestational {
				return 3, 1, 0.40
			}
			return 1, 1, 0.40
		}
		if isGestational {
			return 3, 1, 0.0
		}
		return 1, 1, 0.0
	default:
		prof := HealthProfileForISO(code, "", 15_000, 74)
		if prof.PaidSickTier == PaidSickComprehensive {
			if isGestational {
				return 6, 2, 0.78
			}
			return 2, 1, 0.78
		}
		if prof.Regime == HealthRegimeUTF || prof.Regime == HealthRegimeUSI || prof.PaidSickTier == PaidSickModerate {
			if isGestational {
				return 4, 2, 0.70
			}
			return 1, 1, 0.70
		}
		if isGestational {
			return 3, 1, 0.35
		}
		return 1, 1, 0.25
	}
}
