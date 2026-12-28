package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// Six canonical structural discrimination axes (ADR-0008 §1 & §4.1).
// Zero innate biological/demographic stat penalties; strictly external institutional/sociological barriers.
const (
	BiasAxisSexism               = "sexism"
	BiasAxisAgeism               = "ageism"
	BiasAxisRacismCasteForeigner = "racism_caste_foreigner"
	BiasAxisClassism             = "classism"
	BiasAxisAbleism              = "ableism"
	BiasAxisReligion             = "religion"
)

// Statutory hard-gate error codes (ADR-0008 §4.2 #4).
const (
	ErrCodeFemaleEduBanned      = "modern.err.female_edu_banned"
	ErrCodeGuardianshipRequired = "modern.err.guardianship_required"
)

// Content filter modes for PEGI/Steam/classroom compliance (ADR-0008 §4.4).
const (
	ContentFilterStandard  = "standard"
	ContentFilterClassroom = "classroom"

	ClassroomDocumentaryFramingKey = "modern.bias.classroom_documentary_note"
)

// MaxMajorityPositiveLogOdds caps positive majority-group zero-centering offset (ADR-0008 §5).
const MaxMajorityPositiveLogOdds = 0.15

// OddsFactor records one transparent structural bias contribution for OddsBreakdownDTO / Vital Causality panels.
type OddsFactor struct {
	Key   string  `json:"key"`
	Delta float64 `json:"delta"`
	Axis  string  `json:"axis"`
}

// BiasContextInput captures strictly read-only institutional, demographic, and workplace context
// for evaluating 6-axis structural friction (ADR-0008 §4.1).
type BiasContextInput struct {
	ISO3                    string  `json:"iso3"`
	CityCosmopolitanism     float64 `json:"city_cosmopolitanism"`      // [0.0, 1.0]
	EraYear                 int     `json:"era_year"`                  // 1960..2026+
	RuleOfLaw               float64 `json:"rule_of_law"`               // [0.0, 100.0] (<=0 defaults to 55)
	IncomeGini              float64 `json:"income_gini"`               // [0.20, 0.70] (<=0 defaults to 0.36)
	SectorID                string  `json:"sector_id"`
	CareerRung              int     `json:"career_rung"` // 1..6
	FirmIsMNC               bool    `json:"firm_is_mnc"`
	AgeYears                int     `json:"age_years"`
	BiologicalSex           string  `json:"biological_sex"`            // BioSexMale | BioSexFemale
	GenderIdentity          string  `json:"gender_identity"`           // GenderMan | GenderWoman | GenderNonBinary
	RomanticOrientation     string  `json:"romantic_orientation"`      // OrientHetero | OrientHomo | OrientBi | OrientAro
	IsEthnicMajority        bool    `json:"is_ethnic_majority"`
	SocialStratum           string  `json:"social_stratum"`            // canonical stratum constant
	IsForeignCitizen        bool    `json:"is_foreign_citizen"`
	LanguageFluencyCEFR     string  `json:"language_fluency_cefr"`     // "", "A1", "A2", "B1", "B2", "C1", "C2"
	ReligionMatchesMajority bool    `json:"religion_matches_majority"`
	ParentWealthTier        string  `json:"parent_wealth_tier"`        // FamilyClass* constant
	DisabilitySeverity      float64 `json:"disability_severity"`       // [0.0, 1.0]
	HasAccommodation        bool    `json:"has_accommodation"`
	InUnion                 bool    `json:"in_union"`
	HasChildUnder6          bool    `json:"has_child_under_6"`
	ContentFilter           string  `json:"content_filter"`            // "" | "standard" | "classroom"
	LeaveOutFrightening     bool    `json:"leave_out_frightening"`
}

// BiasFrictionOutput contains bounded zero-centered log-odds deltas, wage/policing scalars,
// statutory hard-gate codes, compliance framing flags, and full causal provenance factors.
type BiasFrictionOutput struct {
	HiringLogOdds            float64      `json:"hiring_log_odds"`
	PromotionLogOdds         float64      `json:"promotion_log_odds"`
	LayoffLogOdds            float64      `json:"layoff_log_odds"` // >0 = higher layoff vulnerability
	HousingCreditLogOdds     float64      `json:"housing_credit_log_odds"`
	WageMult                 float64      `json:"wage_mult"`          // [0.55, 1.05]
	PolicingStopMult         float64      `json:"policing_stop_mult"` // [0.88, 2.50]
	MedicalRationingLogOdds  float64      `json:"medical_rationing_log_odds"`
	EndogamyLogOdds          float64      `json:"endogamy_log_odds"`
	BlockedReasonCode        string       `json:"blocked_reason_code,omitempty"`
	SuppressHarassmentScenes bool         `json:"suppress_harassment_scenes,omitempty"`
	DocumentaryFramingNote   string       `json:"documentary_framing_note,omitempty"`
	Factors                  []OddsFactor `json:"factors,omitempty"`
}

// IsMarginalizedStratum reports whether socialStratum is a canonical structurally disadvantaged stratum.
func IsMarginalizedStratum(socialStratum string) bool {
	switch strings.ToLower(strings.TrimSpace(socialStratum)) {
	case StratumINDSC, StratumINDST, StratumNPLDalit,
		StratumBRAPreta, StratumBRAIndigena, StratumBRAQuilombola,
		StratumZAFBlackAfrican, "muslim_minority", "indigenous", DiasporaRoma,
		"scheduled_marginalized":
		return true
	default:
		return false
	}
}

// cefrRank converts a CEFR string ("A1".."C2") to an ordinal 1..6 (0 if empty/unknown).
func cefrRank(cefr string) int {
	switch strings.ToUpper(strings.TrimSpace(cefr)) {
	case "A1":
		return 1
	case "A2":
		return 2
	case "B1":
		return 3
	case "B2":
		return 4
	case "C1":
		return 5
	case "C2":
		return 6
	default:
		return 0
	}
}

// zeroCenteredDelta computes a population-zero-centered log-odds contrast for a group of share popShare.
// Disadvantaged actors receive -beta*(1-p); majority actors receive +min(MaxMajorityPositiveLogOdds, beta*p).
func zeroCenteredDelta(isDisadvantaged bool, popShare, beta float64) float64 {
	if beta <= 0 {
		return 0
	}
	p := kernel.Clamp(popShare, 0.02, 0.95)
	if isDisadvantaged {
		return -beta * (1.0 - p)
	}
	return math.Min(MaxMajorityPositiveLogOdds, beta*p)
}

func eraBiasMultiplier(eraYear int) float64 {
	if eraYear <= 0 || eraYear >= 2026 {
		return 1.0
	}
	if eraYear <= 1960 {
		return 1.35
	}
	// Smooth linear taper from 1.35 (1960) to 1.00 (2026).
	return 1.35 - 0.35*(float64(eraYear-1960)/66.0)
}

func isFemaleOrFeminine(bioSex, genderID string) bool {
	g := strings.ToLower(strings.TrimSpace(genderID))
	if g == GenderWoman {
		return true
	}
	if g == GenderMan {
		return false
	}
	return strings.ToLower(strings.TrimSpace(bioSex)) == BioSexFemale
}

func isGenderOrOrientMinority(bioSex, genderID, orient string) bool {
	g := strings.ToLower(strings.TrimSpace(genderID))
	s := strings.ToLower(strings.TrimSpace(bioSex))
	if g == GenderNonBinary ||
		(g == GenderWoman && s == BioSexMale) ||
		(g == GenderMan && s == BioSexFemale) {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(orient)) {
	case OrientHomo, OrientBi:
		return true
	default:
		return false
	}
}

func appendBiasFactor(factors *[]OddsFactor, key, axis string, delta float64) {
	if math.IsNaN(delta) || math.IsInf(delta, 0) || math.Abs(delta) < 1e-4 {
		return
	}
	*factors = append(*factors, OddsFactor{
		Key:   key,
		Delta: math.Round(delta*10000.0) / 10000.0,
		Axis:  axis,
	})
}

// EvaluateStructuralBias computes the unified 6-axis structural discrimination friction envelope
// per ADR-0008. Pure function: zero RNG, zero side effects, zero innate attribute mutation.
func EvaluateStructuralBias(in BiasContextInput) BiasFrictionOutput {
	out := BiasFrictionOutput{
		WageMult:         1.0,
		PolicingStopMult: 1.0,
	}
	factors := make([]OddsFactor, 0, 12)

	cosmo := kernel.Clamp(in.CityCosmopolitanism, 0.0, 1.0)
	rol := in.RuleOfLaw
	if rol <= 0 {
		rol = 55.0
	}
	rol = kernel.Clamp(rol, 0.0, 100.0)
	rolNorm := rol / 100.0

	gini := in.IncomeGini
	if gini <= 0 {
		gini = 0.36
	}
	gini = kernel.Clamp(gini, 0.20, 0.70)

	eraMult := eraBiasMultiplier(in.EraYear)
	mncAtten := 1.0
	if in.FirmIsMNC {
		mncAtten = 0.68 // 32% MNC compliance attenuation
	}
	cosmoAtten := 1.0 - 0.45*cosmo // up to 45% attenuation in cosmopolitan hubs
	rolAtten := 1.0 - 0.35*rolNorm // up to 35% attenuation under strong rule of law
	unionDamper := 1.0
	if in.InUnion {
		unionDamper = 0.65 // 35% trade-union damper on layoffs and wage-gap friction
	}

	sector := strings.ToLower(strings.TrimSpace(in.SectorID))
	prof := GenderInstitutionProfileForISO3(in.ISO3, in.EraYear)

	// --- Axis 1: Sexism & Gender Institutions ---
	isFemale := isFemaleOrFeminine(in.BiologicalSex, in.GenderIdentity)
	if isFemale && prof.FemaleEduBanLevel == FemaleEduBanSecondaryPlus {
		out.BlockedReasonCode = ErrCodeFemaleEduBanned
	} else if isFemale && prof.MaleGuardianshipRequired && prof.WBLMobility < 50.0 {
		out.BlockedReasonCode = ErrCodeGuardianshipRequired
	}

	wblDeficit := kernel.Clamp((100.0-prof.WBLScore)/100.0, 0.0, 1.0)
	sigiNorm := kernel.Clamp(prof.SIGIScore/100.0, 0.0, 1.0)
	sexBeta := (0.12 + 0.55*wblDeficit + 0.35*sigiNorm) * mncAtten * cosmoAtten
	sexHireDelta := zeroCenteredDelta(isFemale, 0.50, sexBeta*0.70)
	out.HiringLogOdds += sexHireDelta
	appendBiasFactor(&factors, "modern.bias.sexism.hiring", BiasAxisSexism, sexHireDelta)

	promoScale := 0.55
	if in.CareerRung >= 3 {
		promoScale = 0.95 // senior glass-ceiling intensity
	}
	sexPromoDelta := zeroCenteredDelta(isFemale, 0.50, sexBeta*promoScale)
	out.PromotionLogOdds += sexPromoDelta
	appendBiasFactor(&factors, "modern.bias.sexism.promotion", BiasAxisSexism, sexPromoDelta)

	// Credit/asset barrier from WBLAssets + SIGI.
	assetDeficit := kernel.Clamp((100.0-prof.WBLAssets)/100.0, 0.0, 1.0)
	if assetDeficit > 0.05 || sigiNorm > 0.30 {
		sexCreditDelta := zeroCenteredDelta(isFemale, 0.50, (assetDeficit*0.65+sigiNorm*0.25)*cosmoAtten)
		out.HousingCreditLogOdds += sexCreditDelta
		appendBiasFactor(&factors, "modern.bias.sexism.credit_assets", BiasAxisSexism, sexCreditDelta)
	}

	// ILOSTAT/OECD gender wage gap (damped 35% by union membership; slightly attenuated by MNC compliance).
	gapFrac := kernel.Clamp(prof.GenderWageGapPct/100.0, 0.0, 0.50) * unionDamper
	if in.FirmIsMNC {
		gapFrac *= 0.85
	}
	if isFemale {
		out.WageMult *= 1.0 - 0.60*gapFrac
	} else {
		out.WageMult *= 1.0 + math.Min(0.03, 0.20*gapFrac)
	}

	// OECD Family DB motherhood penalty when caring for child under 6.
	if isFemale && in.HasChildUnder6 {
		parenthoodProtection := kernel.Clamp(prof.WBLParenthood/100.0, 0.0, 1.0)
		momPenalty := (0.12 - 0.07*parenthoodProtection) * unionDamper
		if momPenalty > 0 {
			out.WageMult *= 1.0 - momPenalty
			momPromo := -momPenalty * 2.0
			out.PromotionLogOdds += momPromo
			appendBiasFactor(&factors, "modern.bias.sexism.motherhood_care", BiasAxisSexism, momPromo)
		}
	}

	// Gender identity / orientation minority institutional exposure (clean-room identity_family_law.go band).
	if isGenderOrOrientMinority(in.BiologicalSex, in.GenderIdentity, in.RomanticOrientation) {
		if idLaw, ok := IdentityFamilyLawFor(in.ISO3); ok && idLaw.SocialAcceptanceBand <= 3 {
			bandFactor := float64(4-idLaw.SocialAcceptanceBand) * 0.16 * cosmoAtten * mncAtten
			out.HiringLogOdds -= bandFactor
			out.HousingCreditLogOdds -= bandFactor * 0.85
			if idLaw.SocialAcceptanceBand == 1 {
				out.PolicingStopMult += 0.35 * cosmoAtten
			}
			appendBiasFactor(&factors, "modern.bias.sexism.gender_orientation_law", BiasAxisSexism, -bandFactor)
		}
	}

	// --- Axis 2: Ageism (45+, 50+, 55+, 60+, 70+) ---
	if in.AgeYears >= 45 {
		sectorAgeMult := 1.0
		if sector == "tech" || sector == "media" || sector == "consumer" {
			sectorAgeMult = 1.25
		}
		hireRamp := kernel.Clamp(float64(in.AgeYears-44)/20.0, 0.0, 1.0)
		ageHire := -0.42 * hireRamp * sectorAgeMult * rolAtten
		out.HiringLogOdds += ageHire
		appendBiasFactor(&factors, "modern.bias.ageism.hiring_45plus", BiasAxisAgeism, ageHire)

		if in.AgeYears >= 50 {
			layoffRamp := kernel.Clamp(float64(in.AgeYears-49)/18.0, 0.0, 1.0)
			ageLayoff := 0.45 * layoffRamp * rolAtten * unionDamper
			out.LayoffLogOdds += ageLayoff
			appendBiasFactor(&factors, "modern.bias.ageism.layoff_50plus", BiasAxisAgeism, ageLayoff)
		}
		if in.AgeYears >= 55 {
			promoRamp := kernel.Clamp(float64(in.AgeYears-54)/15.0, 0.0, 1.0)
			agePromo := -0.48 * promoRamp * rolAtten
			out.PromotionLogOdds += agePromo
			appendBiasFactor(&factors, "modern.bias.ageism.promotion_55plus", BiasAxisAgeism, agePromo)
		}
		if in.AgeYears >= 60 {
			creditRamp := kernel.Clamp(float64(in.AgeYears-59)/20.0, 0.0, 1.0)
			ageCredit := -0.62 * creditRamp
			out.HousingCreditLogOdds += ageCredit
			appendBiasFactor(&factors, "modern.bias.ageism.credit_60plus", BiasAxisAgeism, ageCredit)
		}
		if in.AgeYears >= 70 {
			medRamp := kernel.Clamp(float64(in.AgeYears-69)/20.0, 0.0, 1.0)
			ageMed := 0.55 * medRamp * (1.0 - 0.30*rolNorm)
			out.MedicalRationingLogOdds += ageMed
			appendBiasFactor(&factors, "modern.bias.ageism.medical_70plus", BiasAxisAgeism, ageMed)
		}
	} else if in.AgeYears >= 25 && in.AgeYears < 45 {
		// Small zero-centered prime-age baseline offset (well inside +0.15 cap).
		primeOffset := 0.03 * rolAtten
		out.HiringLogOdds += primeOffset
		out.LayoffLogOdds -= 0.02 * rolAtten
	}

	// --- Axis 3: Racism, Caste & Foreigner / Resume-Name & Accent Bias ---
	isMinorityEthnic := !in.IsEthnicMajority
	isMargStratum := IsMarginalizedStratum(in.SocialStratum)
	cefr := cefrRank(in.LanguageFluencyCEFR)
	hasAccentBarrier := (in.LanguageFluencyCEFR != "" && cefr < 5) || (in.IsForeignCitizen && cefr > 0 && cefr < 5)
	if in.IsForeignCitizen && in.LanguageFluencyCEFR == "" {
		// Foreign citizen with unspecified fluency still experiences mild resume/credential friction.
		hasAccentBarrier = true
	}

	rcIntensity := eraMult * cosmoAtten * mncAtten * rolAtten
	if isMinorityEthnic || isMargStratum {
		baseBeta := 0.36
		if isMinorityEthnic && isMargStratum {
			baseBeta = 0.52
		}
		effBeta := baseBeta * rcIntensity
		rcHire := zeroCenteredDelta(true, 0.22, effBeta)
		rcPromo := zeroCenteredDelta(true, 0.22, effBeta*0.80)
		rcCredit := zeroCenteredDelta(true, 0.22, effBeta*0.90)
		rcLayoff := -zeroCenteredDelta(true, 0.22, effBeta*0.75) * unionDamper
		out.HiringLogOdds += rcHire
		out.PromotionLogOdds += rcPromo
		out.HousingCreditLogOdds += rcCredit
		out.LayoffLogOdds += rcLayoff
		out.WageMult *= 1.0 - kernel.Clamp(effBeta*0.14*unionDamper, 0.0, 0.14)
		out.PolicingStopMult += kernel.Clamp(0.75*cosmoAtten*(1.0-0.40*rolNorm)*eraMult, 0.08, 1.15)
		endog := -0.45 * cosmoAtten * eraMult
		out.EndogamyLogOdds += endog
		appendBiasFactor(&factors, "modern.bias.racism_caste.structural", BiasAxisRacismCasteForeigner, rcHire)
	} else {
		// Zero-centered majority offset (strictly bounded).
		majOff := zeroCenteredDelta(false, 0.22, 0.36*rcIntensity)
		out.HiringLogOdds += majOff * 0.50
		out.PromotionLogOdds += majOff * 0.40
		out.HousingCreditLogOdds += majOff * 0.45
		out.LayoffLogOdds -= majOff * 0.35
	}

	if in.IsForeignCitizen || hasAccentBarrier {
		foreignBeta := 0.18 * rcIntensity
		if hasAccentBarrier {
			// Doc 21 resume-name & accent callback gap when CEFR < C1.
			gapSteps := float64(5 - max(cefr, 1))
			if cefr == 0 {
				gapSteps = 1.5
			}
			foreignBeta += (0.08 + 0.06*gapSteps) * cosmoAtten * mncAtten
		}
		fHire := -kernel.Clamp(foreignBeta, 0.0, 0.55)
		out.HiringLogOdds += fHire
		out.HousingCreditLogOdds += fHire * 0.65
		out.WageMult *= 1.0 - kernel.Clamp(foreignBeta*0.12*unionDamper, 0.0, 0.10)
		if in.IsForeignCitizen {
			out.PolicingStopMult += 0.22 * cosmoAtten * (1.0 - 0.35*rolNorm)
		}
		appendBiasFactor(&factors, "modern.bias.foreigner.resume_accent", BiasAxisRacismCasteForeigner, fHire)
	}

	// --- Axis 4: Religious Bias ---
	if !in.ReligionMatchesMajority {
		relClusterWeight := 0.30
		switch prof.Cluster {
		case GenderClusterC6, GenderClusterC7:
			relClusterWeight = 0.55
		case GenderClusterC8, GenderClusterC3:
			relClusterWeight = 0.38
		case GenderClusterC1, GenderClusterC2:
			relClusterWeight = 0.20
		}
		relBeta := relClusterWeight * eraMult * cosmoAtten * mncAtten * rolAtten
		relHire := zeroCenteredDelta(true, 0.18, relBeta)
		out.HiringLogOdds += relHire
		out.HousingCreditLogOdds += relHire * 0.70
		out.EndogamyLogOdds -= 0.35 * cosmoAtten * eraMult
		out.PolicingStopMult += 0.15 * relClusterWeight * cosmoAtten
		appendBiasFactor(&factors, "modern.bias.religion.minority", BiasAxisReligion, relHire)
	} else {
		relMaj := zeroCenteredDelta(false, 0.18, 0.25*cosmoAtten*rolAtten)
		out.HiringLogOdds += relMaj * 0.35
	}

	// --- Axis 5: Classism (Gini + ParentWealthTier, elite rung >= 3 & credit spreads) ---
	giniScale := kernel.Clamp((gini-0.22)/0.30, 0.25, 1.50)
	tier := strings.ToLower(strings.TrimSpace(in.ParentWealthTier))
	switch tier {
	case FamilyClassExtremePoverty, FamilyClassWorkingClass, "poor", "working_poor", "destitute":
		tierWeight := 0.22
		if tier == FamilyClassExtremePoverty || tier == "destitute" {
			tierWeight = 0.34
		}
		classBeta := tierWeight * giniScale * mncAtten
		if in.CareerRung >= 3 {
			cHire := -classBeta * 0.90
			cPromo := -classBeta * 0.75
			out.HiringLogOdds += cHire
			out.PromotionLogOdds += cPromo
			appendBiasFactor(&factors, "modern.bias.classism.elite_gate", BiasAxisClassism, cHire)
		}
		cCredit := -classBeta * 0.85
		out.HousingCreditLogOdds += cCredit
		out.WageMult *= 1.0 - kernel.Clamp(classBeta*0.08*unionDamper, 0.0, 0.08)
		out.EndogamyLogOdds -= 0.25 * giniScale
		if in.CareerRung < 3 {
			appendBiasFactor(&factors, "modern.bias.classism.credit_origin", BiasAxisClassism, cCredit)
		}
	case FamilyClassAffluent, FamilyClassUltraWealthy, "elite", "upper":
		adv := math.Min(0.08, 0.05*giniScale)
		if in.CareerRung >= 3 {
			out.HiringLogOdds += adv
			out.PromotionLogOdds += adv * 0.80
		}
		out.HousingCreditLogOdds += adv
		appendBiasFactor(&factors, "modern.bias.classism.affluent_network", BiasAxisClassism, adv)
	}

	// --- Axis 6: Ableism (mitigated >= 75% with accommodation under high RuleOfLaw) ---
	sev := kernel.Clamp(in.DisabilitySeverity, 0.0, 1.0)
	if sev > 0 {
		mitigation := 0.0
		if in.HasAccommodation {
			if rol >= 70.0 {
				// 75% at RoL 70 up to 85% at RoL 100 (ADR-0008 §4.2: 70-90% reduction).
				mitigation = 0.75 + kernel.Clamp((rol-70.0)/30.0, 0.0, 1.0)*0.10
			} else {
				mitigation = 0.40 + (rol/70.0)*0.35
			}
		}
		residual := 1.0 - mitigation
		abBase := (0.20 + 0.65*sev) * residual * mncAtten
		abHire := -abBase
		abPromo := -abBase * 0.75
		abLayoff := abBase * 0.60 * unionDamper
		abCredit := -abBase * 0.55
		abMed := (0.12 + 0.40*sev) * (1.0 - 0.40*rolNorm) * (1.0 - 0.50*mitigation)

		out.HiringLogOdds += abHire
		out.PromotionLogOdds += abPromo
		out.LayoffLogOdds += abLayoff
		out.HousingCreditLogOdds += abCredit
		out.MedicalRationingLogOdds += abMed
		out.WageMult *= 1.0 - kernel.Clamp(abBase*0.18*unionDamper, 0.0, 0.18)
		appendBiasFactor(&factors, "modern.bias.ableism.accessibility", BiasAxisAbleism, abHire)
	}

	// --- Content Safety & Classroom / PEGI Framing (ADR-0008 §4.4) ---
	if in.LeaveOutFrightening {
		out.SuppressHarassmentScenes = true
	}
	if strings.EqualFold(strings.TrimSpace(in.ContentFilter), ContentFilterClassroom) {
		out.SuppressHarassmentScenes = true
		out.DocumentaryFramingNote = ClassroomDocumentaryFramingKey
	}

	// --- Enforce Bounded Zero-Centered Calibration Envelopes ---
	out.HiringLogOdds = kernel.Clamp(out.HiringLogOdds, -1.80, MaxMajorityPositiveLogOdds)
	out.PromotionLogOdds = kernel.Clamp(out.PromotionLogOdds, -1.60, MaxMajorityPositiveLogOdds)
	out.LayoffLogOdds = kernel.Clamp(out.LayoffLogOdds, -MaxMajorityPositiveLogOdds, 1.20)
	out.HousingCreditLogOdds = kernel.Clamp(out.HousingCreditLogOdds, -1.50, MaxMajorityPositiveLogOdds)
	out.WageMult = kernel.Clamp(out.WageMult, 0.55, 1.05)
	out.PolicingStopMult = kernel.Clamp(out.PolicingStopMult, 0.88, 2.50)
	out.MedicalRationingLogOdds = kernel.Clamp(out.MedicalRationingLogOdds, -MaxMajorityPositiveLogOdds, 1.00)
	out.EndogamyLogOdds = kernel.Clamp(out.EndogamyLogOdds, -1.50, MaxMajorityPositiveLogOdds)
	out.Factors = factors
	return out
}
