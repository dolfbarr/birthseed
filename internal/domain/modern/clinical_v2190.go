package modern

import (
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// v2.19.0 I1: Symptom-first diagnostic cues, Acute MI + Cardiac Rehab, Endometriosis/PCOS/Sickle Cell,
// age-/sex-gated cancer screening & oncology survivorship, organ donation/transplants,
// terminal hospice/palliative care + DNR, and routine dental/vision/sleep/diet habits.

const (
	SymptomFatigue               = "fatigue"
	SymptomChestTightness        = "chest_tightness"
	SymptomPelvicPain            = "pelvic_pain"
	SymptomVisualBlur            = "visual_blur"
	SymptomUnexplainedWeightLoss = "unexplained_weight_loss"
)

const (
	AcuteMyocardialInfarction = "myocardial_infarction"
)

const (
	ChronicEndometriosis = "endometriosis"
	ChronicPCOS          = "pcos"
	ChronicSickleCell    = "sickle_cell"
)

const (
	ScreenMammography = "mammography"
	ScreenCervicalPap = "cervical_pap"
	ScreenColonoscopy = "colonoscopy"
	ScreenPSA         = "psa"
	ScreenLDCT        = "ldct"
)

const (
	OncologyStage1 = "stage_1"
	OncologyStage2 = "stage_2"
	OncologyStage3 = "stage_3"
	OncologyStage4 = "stage_4"
)

const (
	OncologyModalitySurgery   = "surgery"
	OncologyModalityChemo     = "chemotherapy"
	OncologyModalityRadiation = "radiation"
	OncologyModalityTargeted  = "targeted"
)

const (
	OrganDonorUnset    = "unset"
	OrganDonorOptIn    = "opt_in"
	OrganDonorOptOut   = "opt_out"
	OrganDonorDeclined = "declined"
)

const (
	OrganKindKidney = "kidney"
	OrganKindLiver  = "liver"
	OrganKindHeart  = "heart"
)

const (
	VisionRefractionNone       = "none"
	VisionRefractionMyopia     = "myopia"
	VisionRefractionPresbyopia = "presbyopia"
)

const (
	VisionCorrectionNone    = "none"
	VisionCorrectionGlasses = "glasses"
	VisionCorrectionLASIK   = "lasik"
)

const (
	StoryletClinicalSymptomTriage   = "v2190_clinical_symptom_triage"
	StoryletClinicalAcuteMI         = "v2190_clinical_acute_mi"
	StoryletClinicalCancerDiagnosis = "v2190_clinical_cancer_diagnosis"
	StoryletClinicalTransplantOffer = "v2190_clinical_transplant_offer"
	StoryletClinicalDentalEmergency = "v2190_clinical_dental_emergency"
)

const (
	ClinicWorkupUSD         kernel.Amount = 12_000
	CancerScreeningUSD      kernel.Amount = 16_000
	CardiacRehabMonthlyUSD  kernel.Amount = 8_500
	PCIStentProcedureUSD    kernel.Amount = 320_000
	OncologyTxMonthlyUSD    kernel.Amount = 38_000
	DialysisMonthlyUSD      kernel.Amount = 22_000
	ImmunosuppressMonthUSD  kernel.Amount = 6_500
	DentalCheckupUSD        kernel.Amount = 9_000
	DentalEmergencyUSD      kernel.Amount = 55_000
	GlassesPurchaseUSD      kernel.Amount = 18_000
	LASIKSurgeryUSD         kernel.Amount = 280_000
	HospiceMonthlyUSD       kernel.Amount = 18_000
	HydroxyureaMonthlyUSD   kernel.Amount = 4_000
	EndoHormonalMonthlyUSD  kernel.Amount = 4_500
	EndoSurgeryProcedureUSD kernel.Amount = 190_000
)

// SymptomCue models a pre-diagnostic physical cue prompting clinic workup or neglect.
type SymptomCue struct {
	Kind           string      `json:"kind"`
	OnsetTick      kernel.Tick `json:"onset_tick"`
	Severity       float64     `json:"severity"`
	WorkedUp       bool        `json:"worked_up,omitempty"`
	UnderlyingKind string      `json:"underlying_kind,omitempty"`
}

// CardiacRehabState tracks post-MI emergency PCI stent, 6m cardiac rehab, and secondary meds.
type CardiacRehabState struct {
	Active              bool        `json:"active,omitempty"`
	MonthsLeft          int         `json:"months_left,omitempty"`
	StentPlaced         bool        `json:"stent_placed,omitempty"`
	SecondaryMedsActive bool        `json:"secondary_meds_active,omitempty"`
	EventsCount         int         `json:"events_count,omitempty"`
	LastEventTick       kernel.Tick `json:"last_event_tick,omitempty"`
}

// OncologyState tracks active cancer stage, treatment modality, remission, and 5-year surveillance.
type OncologyState struct {
	Active            bool        `json:"active,omitempty"`
	Site              string      `json:"site,omitempty"`
	Stage             string      `json:"stage,omitempty"`
	Modality          string      `json:"modality,omitempty"`
	MonthsInTreatment int         `json:"months_in_treatment,omitempty"`
	InRemission       bool        `json:"in_remission,omitempty"`
	RemissionMonths   int         `json:"remission_months,omitempty"`
	RelapseRisk       float64     `json:"relapse_risk,omitempty"`
	DiagnosedTick     kernel.Tick `json:"diagnosed_tick,omitempty"`
}

// OrganFailureState tracks end-stage organ failure, dialysis, transplant waitlist, and immunosuppression.
type OrganFailureState struct {
	Organ                string          `json:"organ,omitempty"`
	OnDialysis           bool            `json:"on_dialysis,omitempty"`
	OnWaitlist           bool            `json:"on_waitlist,omitempty"`
	WaitlistMonths       int             `json:"waitlist_months,omitempty"`
	Transplanted         bool            `json:"transplanted,omitempty"`
	TransplantTick       kernel.Tick     `json:"transplant_tick,omitempty"`
	ImmunosuppressActive bool            `json:"immunosuppress_active,omitempty"`
	LivingDonorID        kernel.EntityID `json:"living_donor_id,omitempty"`
}

// PalliativeCareState tracks terminal prognosis, hospice election, and advance directive/DNR.
type PalliativeCareState struct {
	TerminalPrognosis   bool        `json:"terminal_prognosis,omitempty"`
	ElectedHospice      bool        `json:"elected_hospice,omitempty"`
	AdvanceDirectiveDNR bool        `json:"advance_directive_dnr,omitempty"`
	ElectedTick         kernel.Tick `json:"elected_tick,omitempty"`
	ComfortBonus        float64     `json:"comfort_bonus,omitempty"`
}

// RoutineHealthHabits tracks everyday dental, refractive vision, sleep, and diet patterns.
type RoutineHealthHabits struct {
	LastDentalCheckupTick kernel.Tick `json:"last_dental_checkup_tick,omitempty"`
	DentalCheckupCount    int         `json:"dental_checkup_count,omitempty"`
	LastSymptomWorkupTick kernel.Tick `json:"last_symptom_workup_tick,omitempty"`
	SymptomWorkupCount    int         `json:"symptom_workup_count,omitempty"`
	DentalNeglectMonths   int         `json:"dental_neglect_months,omitempty"`
	VisionKind            string      `json:"vision_kind,omitempty"`
	VisionCorrected       string      `json:"vision_corrected,omitempty"`
	SleepQuality          float64     `json:"sleep_quality,omitempty"` // 0..100 (0 => default 72)
	DietQuality           float64     `json:"diet_quality,omitempty"`  // 0..100 (0 => default 68)
}

// EffectiveSleepQuality returns sleep quality clamped to [20, 100], defaulting to 72 when unset.
func (r *RoutineHealthHabits) EffectiveSleepQuality() float64 {
	if r == nil || r.SleepQuality <= 0 {
		return 72.0
	}
	return clampApt(r.SleepQuality, 20.0, 100.0)
}

// EffectiveDietQuality returns diet quality clamped to [20, 100], defaulting to 68 when unset.
func (r *RoutineHealthHabits) EffectiveDietQuality() float64 {
	if r == nil || r.DietQuality <= 0 {
		return 68.0
	}
	return clampApt(r.DietQuality, 20.0, 100.0)
}

// AllSymptomKinds returns canonical pre-diagnostic symptom identifiers in deterministic order.
func AllSymptomKinds() []string {
	return []string{
		SymptomFatigue,
		SymptomChestTightness,
		SymptomPelvicPain,
		SymptomVisualBlur,
		SymptomUnexplainedWeightLoss,
	}
}

// HealthcareTierScore maps healthcare regime into an emergency/clinical capability tier in [0.45, 1.0].
func HealthcareTierScore(regime string) float64 {
	switch strings.ToLower(strings.TrimSpace(regime)) {
	case HealthRegimeUTF, HealthRegimeUSI, HealthcareRegimeUniversal:
		return 0.94
	case HealthRegimeMEP, HealthcareRegimeMixedEmployer:
		return 0.84
	default:
		return 0.56
	}
}

// AcuteMISurvivalProb computes survival odds for acute myocardial infarction calibrated by
// country emergency-care tier, age, and emergency PCI/stent intervention.
func AcuteMISurvivalProb(regime string, ageYears int, emergencyPCI bool) float64 {
	tier := HealthcareTierScore(regime)
	base := 0.52 + 0.34*tier // ~0.71 HOP -> ~0.84 UTF/USI before PCI
	if emergencyPCI {
		base += 0.10
	}
	if ageYears > 60 {
		base -= 0.0065 * float64(ageYears-60)
	}
	return clampApt(base, 0.25, 0.96)
}

// CardiacRecurrenceMult returns relative MI recurrence multiplier given cardiac rehab & secondary meds.
func CardiacRecurrenceMult(cr *CardiacRehabState) float64 {
	if cr == nil || cr.EventsCount <= 0 {
		return 1.0
	}
	mult := 1.85
	if cr.StentPlaced {
		mult *= 0.80
	}
	if cr.SecondaryMedsActive {
		mult *= 0.62
	}
	if cr.Active {
		mult *= 0.78
	}
	return clampApt(mult, 0.75, 2.20)
}

// SickleCellBirthPrevalence returns heritage/region-calibrated congenital sickle cell disease incidence.
func SickleCellBirthPrevalence(region, iso3 string) float64 {
	iso := strings.ToUpper(strings.TrimSpace(iso3))
	switch iso {
	case "NGA", "GHA", "COD", "CMR", "SEN", "BEN", "TGO", "SLE":
		return 0.015 // ~1.5% empirical West/Central Africa homozygous SCD upper band
	case "KEN", "TZA", "UGA", "ZMB", "AGO", "ETH":
		return 0.006
	case "IND", "SAU", "OMN", "BHR", "BRA", "JAM", "HTI":
		return 0.0025
	case "USA", "GBR", "FRA":
		return 0.0005
	}
	switch strings.ToLower(strings.TrimSpace(region)) {
	case "sub_saharan_africa", "ssa", "west_africa":
		return 0.009
	case "mena", "south_asia":
		return 0.0018
	default:
		return 0.0002
	}
}

// EndoPCOSFertilityMult returns monthly fecundability multiplier when endometriosis or PCOS is active.
func EndoPCOSFertilityMult(hc *HealthComponent) float64 {
	if hc == nil {
		return 1.0
	}
	mult := 1.0
	if c, ok := HasChronic(hc, ChronicEndometriosis); ok {
		if c.Stage == "managed" {
			mult *= 0.82
		} else {
			mult *= 0.58
		}
	}
	if c, ok := HasChronic(hc, ChronicPCOS); ok {
		if c.Stage == "managed" {
			mult *= 0.85
		} else {
			mult *= 0.52
		}
	}
	return clampApt(mult, 0.30, 1.0)
}

// EndoPCOSBandwidthPenalty returns monthly bandwidth friction from unmanaged endometriosis/PCOS pain/fatigue.
func EndoPCOSBandwidthPenalty(hc *HealthComponent) int {
	if hc == nil {
		return 0
	}
	pen := 0
	if c, ok := HasChronic(hc, ChronicEndometriosis); ok {
		if c.Stage == "managed" {
			pen += 2
		} else {
			pen += 6
		}
	}
	if c, ok := HasChronic(hc, ChronicPCOS); ok {
		if c.Stage == "managed" {
			pen += 1
		} else {
			pen += 3
		}
	}
	return pen
}

// SickleCellCrisisMonthlyProb returns monthly probability of a vaso-occlusive pain crisis.
func SickleCellCrisisMonthlyProb(hc *HealthComponent, regime string) float64 {
	if hc == nil {
		return 0
	}
	c, ok := HasChronic(hc, ChronicSickleCell)
	if !ok {
		return 0
	}
	base := 0.055
	if c.Stage == "managed" {
		base = 0.018 // hydroxyurea + hydration care
	}
	tier := HealthcareTierScore(regime)
	return clampApt(base*(1.35-0.45*tier), 0.008, 0.12)
}

// EligibleCancerScreenings returns USPSTF/WHO age- and sex-gated screening programs in deterministic order.
func EligibleCancerScreenings(ageYears int, bioSex string, heavySmoker bool) []string {
	var out []string
	if bioSex == BioSexFemale {
		if ageYears >= 21 && ageYears <= 65 {
			out = append(out, ScreenCervicalPap)
		}
		if ageYears >= 40 && ageYears <= 74 {
			out = append(out, ScreenMammography)
		}
	}
	if bioSex == BioSexMale && ageYears >= 50 && ageYears <= 72 {
		out = append(out, ScreenPSA)
	}
	if ageYears >= 45 && ageYears <= 75 {
		out = append(out, ScreenColonoscopy)
	}
	if heavySmoker && ageYears >= 50 && ageYears <= 80 {
		out = append(out, ScreenLDCT)
	}
	return out
}

// OncologyMonthlyMortalityMult returns relative mortality hazard multiplier for active oncology tracks.
func OncologyMonthlyMortalityMult(onc *OncologyState) float64 {
	if onc == nil || !onc.Active || onc.InRemission {
		return 1.0
	}
	switch onc.Stage {
	case OncologyStage1:
		return 1.22
	case OncologyStage2:
		return 1.65
	case OncologyStage3:
		return 2.60
	case OncologyStage4:
		return 5.40
	default:
		return 1.50
	}
}

// OncologyMonthlyRemissionProb returns monthly probability of achieving clinical remission during treatment.
func OncologyMonthlyRemissionProb(onc *OncologyState, regime string) float64 {
	if onc == nil || !onc.Active || onc.InRemission || onc.MonthsInTreatment < 3 {
		return 0
	}
	tier := HealthcareTierScore(regime)
	var base float64
	switch onc.Stage {
	case OncologyStage1:
		base = 0.18
	case OncologyStage2:
		base = 0.11
	case OncologyStage3:
		base = 0.055
	case OncologyStage4:
		base = 0.015
	default:
		base = 0.08
	}
	return clampApt(base*(0.65+0.45*tier), 0.005, 0.30)
}

// OncologyRelapseMonthlyProb returns monthly relapse probability during 5-year post-remission surveillance.
func OncologyRelapseMonthlyProb(onc *OncologyState) float64 {
	if onc == nil || !onc.InRemission || onc.RemissionMonths >= 60 {
		return 0
	}
	decay := math.Exp(-float64(onc.RemissionMonths) / 36.0)
	base := onc.RelapseRisk
	if base <= 0 {
		base = 0.006
	}
	return clampApt(base*decay, 0.0005, 0.03)
}

var optOutOrganDonorISOs = []string{
	"ARG", "AUT", "BEL", "CHL", "COL", "CZE", "ESP", "FIN", "FRA",
	"GBR", "HRV", "HUN", "ITA", "NLD", "NOR", "POL", "PRT", "RUS", "SGP", "SWE",
}

// CountryOrganOptOut returns true for jurisdictions operating presumed-consent (opt-out) organ registries.
func CountryOrganOptOut(iso3 string) bool {
	return slices.Contains(optOutOrganDonorISOs, strings.ToUpper(strings.TrimSpace(iso3)))
}

// EffectiveOrganDonorStatus resolves unset organ donor status against country opt-in vs opt-out law.
func EffectiveOrganDonorStatus(status, iso3 string) string {
	switch status {
	case OrganDonorOptIn, OrganDonorOptOut, OrganDonorDeclined:
		return status
	default:
		if CountryOrganOptOut(iso3) {
			return OrganDonorOptOut
		}
		return OrganDonorUnset
	}
}

// TransplantMatchMonthlyProb returns monthly probability of an organ transplant match on waitlist.
func TransplantMatchMonthlyProb(of *OrganFailureState, optOutCountry, hasLivingKin bool) float64 {
	if of == nil || !of.OnWaitlist || of.Transplanted {
		return 0
	}
	base := 0.022 + 0.0008*float64(min(of.WaitlistMonths, 60))
	if optOutCountry {
		base *= 1.35
	}
	if hasLivingKin && (of.Organ == OrganKindKidney || of.Organ == OrganKindLiver) {
		base += 0.045
	}
	return clampApt(base, 0.01, 0.14)
}

// IsTerminalPrognosis evaluates whether a character qualifies for terminal hospice / palliative election.
func IsTerminalPrognosis(hc *HealthComponent, hp float64, ageYears int) bool {
	if hc == nil {
		return false
	}
	if hc.Palliative != nil && hc.Palliative.TerminalPrognosis {
		return true
	}
	if hc.Oncology != nil && hc.Oncology.Active && !hc.Oncology.InRemission && hc.Oncology.Stage == OncologyStage4 {
		return true
	}
	if hc.OrganFailure != nil && !hc.OrganFailure.Transplanted && !hc.OrganFailure.OnDialysis {
		return true
	}
	return hp <= 22 && ageYears >= 70
}

// SleepDietNCDRiskMult maps routine sleep & diet quality into chronic NCD hazard multiplier in [0.76, 1.38].
func SleepDietNCDRiskMult(rh *RoutineHealthHabits) float64 {
	sleep := rh.EffectiveSleepQuality()
	diet := rh.EffectiveDietQuality()
	// Neutral baseline at sleep=72, diet=68 => mult ~ 1.00.
	delta := (72.0-sleep)*0.005 + (68.0-diet)*0.0055
	return clampApt(1.0+delta, 0.76, 1.38)
}

// SleepRoutineBandwidthTradeoff models the real waking-hours trade-off of sleep hygiene (v4.0.0 Tier 1):
// neutral baseline (60..75) = 0 BW; optimal sleep (e.g. 95/100) reserves dedicated sleep/wind-down hours
// (+8 BW at 95/100), reducing effective waking load headroom; sleep deprivation (<60) frees 2..4 waking BW
// at the cost of higher allostatic load and NCD wear.
func SleepRoutineBandwidthTradeoff(rh *RoutineHealthHabits) int {
	if rh == nil || rh.SleepQuality <= 0 {
		return 0
	}
	sleep := rh.EffectiveSleepQuality()
	if sleep > 75.0 {
		return int(clampApt(math.Round((sleep-75.0)*0.40), 1, 10))
	}
	if sleep < 60.0 {
		return -int(clampApt(math.Round((60.0-sleep)*0.12), 1, 4))
	}
	return 0
}

// SleepRoutineStrictRhythmStress returns circadian rhythm conflict stress when maintaining optimal sleep (>=88)
// while simultaneously running high-intensity career grind or extreme work schedules.
func SleepRoutineStrictRhythmStress(rh *RoutineHealthHabits, focus kernel.FocusMode, routineAlloc *[6]uint8) float64 {
	if rh == nil || rh.SleepQuality <= 0 {
		return 0
	}
	sleep := rh.EffectiveSleepQuality()
	if sleep < 88.0 {
		return 0
	}
	if routineAlloc != nil && ValidateRoutineAlloc(*routineAlloc) {
		if routineAlloc[0] >= 18 && routineAlloc[4] < 8 {
			return 3.5
		}
		return 0
	}
	if focus == kernel.FocusGrindCareer {
		return 3.5
	}
	return 0
}

// DietRoutinePrepBandwidth models meal-planning/whole-food cooking time trade-off (v4.0.0 Tier 1):
// neutral baseline (50..72) = 0 BW; strict healthy diet (>72) requires prep bandwidth (+6 BW at 95/100);
// fast/convenience diet (<50) saves 1..2 BW at the cost of elevated NCD risk.
func DietRoutinePrepBandwidth(rh *RoutineHealthHabits) int {
	if rh == nil || rh.DietQuality <= 0 {
		return 0
	}
	diet := rh.EffectiveDietQuality()
	if diet > 72.0 {
		return int(clampApt(math.Round((diet-72.0)*0.25), 1, 7))
	}
	if diet < 50.0 {
		return -int(clampApt(math.Round((50.0-diet)*0.08), 1, 2))
	}
	return 0
}

// DietRoutineMonthlyCostMult returns the food-basket cost multiplier for routine diet quality:
// neutral 1.00 at 68; strict whole-food diet up to 1.32x (+27% at 95/100); cheap/basic diet down to 0.78x.
func DietRoutineMonthlyCostMult(rh *RoutineHealthHabits) float64 {
	if rh == nil || rh.DietQuality <= 0 {
		return 1.0
	}
	diet := rh.EffectiveDietQuality()
	if diet > 68.0 {
		return clampApt(1.0+(diet-68.0)*0.010, 1.0, 1.32)
	}
	if diet < 68.0 {
		return clampApt(1.0-(68.0-diet)*0.0045, 0.78, 1.0)
	}
	return 1.0
}

// DietRoutineLivingDeltaLocal computes the signed monthly living-cost delta (applied to the ~45% food share
// of base living expenses) arising from strict healthy vs fast/basic diet choices.
func DietRoutineLivingDeltaLocal(livingLocal kernel.Amount, rh *RoutineHealthHabits) kernel.Amount {
	if livingLocal <= 50 || rh == nil || rh.DietQuality <= 0 {
		return 0
	}
	mult := DietRoutineMonthlyCostMult(rh)
	if math.Abs(mult-1.0) < 0.001 {
		return 0
	}
	deltaBps := int64(math.Round((mult - 1.0) * 4_500.0)) // 45% food share of living basket
	if deltaBps == 0 {
		return 0
	}
	if deltaBps > 0 {
		add, err := kernel.MulDiv(livingLocal, deltaBps, 10_000)
		if err != nil {
			return 0
		}
		return add
	}
	save, err := kernel.MulDiv(livingLocal, -deltaBps, 10_000)
	if err != nil {
		return 0
	}
	if livingLocal-save < 50 {
		save = livingLocal - 50
	}
	return -save
}

// OrganicOncologyMonthlyHazard returns age/smoking/allostatic/NCD-calibrated organic cancer onset probability
// via pure log-odds + AnnualToTickHazard (SEER/WHO invasive cancer age-incidence: rare <45, median diagnosis ~66).
func OrganicOncologyMonthlyHazard(ageYears int, heavySmoker bool, allostaticLoad, ncdHazardMult float64) float64 {
	if ageYears < 30 {
		return 0
	}
	var baseAnn float64
	switch {
	case ageYears < 45:
		baseAnn = 0.0004
	case ageYears < 60:
		baseAnn = 0.0018
	case ageYears < 75:
		baseAnn = 0.0055
	default:
		baseAnn = 0.0090
	}
	var factors []LogOddsFactor
	if heavySmoker {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.smoking", LogOddsDelta: 0.75})
	}
	if allostaticLoad >= 45 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.allostatic", LogOddsDelta: clampApt((allostaticLoad-45)*0.010, 0, 0.45)})
	}
	if ncdHazardMult > 0 && math.Abs(ncdHazardMult-1.0) > 0.01 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.ncd_profile", LogOddsDelta: clampApt(math.Log(ncdHazardMult), -0.45, 0.50)})
	}
	pAnn := ComputeLogOddsProb(baseAnn, factors, 0.0002, 0.025)
	return AnnualToTickHazard(pAnn, 12)
}

// OrganicOrganFailureMonthlyHazard evaluates end-stage kidney/liver/heart organ failure onset
// conditional on severe unmanaged chronic NCDs or long-duration dependent alcohol exposure (USRDS/ESRD calibrated).
func OrganicOrganFailureMonthlyHazard(ageYears int, hc *HealthComponent, ncdHazardMult float64) (string, float64) {
	if hc == nil || ageYears < 45 || hc.OrganFailure != nil {
		return "", 0
	}
	var organ string
	baseAnn := 0.0
	if c, ok := HasChronic(hc, "diabetes"); ok && c.Stage != "managed" {
		organ = OrganKindKidney
		baseAnn = 0.0035
	} else if c, ok := HasChronic(hc, "hypertension"); ok && c.Stage != "managed" && ageYears >= 55 {
		organ = OrganKindKidney
		baseAnn = 0.0025
	}
	if h, ok := GetHabit(hc, HabitAlcohol); ok && h.Stage == HabitStageDependent && h.ExposureMonths >= 72 {
		if baseAnn < 0.0045 {
			organ = OrganKindLiver
			baseAnn = 0.0045
		}
	}
	if c, ok := HasChronic(hc, "cardiovascular"); ok && c.Stage != "managed" && ageYears >= 60 {
		if baseAnn < 0.0035 {
			organ = OrganKindHeart
			baseAnn = 0.0035
		}
	}
	if organ == "" || baseAnn <= 0 {
		return "", 0
	}
	var factors []LogOddsFactor
	if ageYears >= 65 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.age", LogOddsDelta: 0.40})
	}
	if ncdHazardMult > 0 && math.Abs(ncdHazardMult-1.0) > 0.01 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.ncd_profile", LogOddsDelta: clampApt(math.Log(ncdHazardMult), -0.40, 0.40)})
	}
	pAnn := ComputeLogOddsProb(baseAnn, factors, 0.0005, 0.020)
	return organ, AnnualToTickHazard(pAnn, 12)
}

// AdvanceDirectiveDNRICUCostMult returns the hospital/ICU acute billing multiplier when a valid
// Advance Directive / DNR is on file (avoids invasive ICU resuscitation costs -> 0.25x).
func AdvanceDirectiveDNRICUCostMult(p *PalliativeCareState) float64 {
	if p != nil && p.AdvanceDirectiveDNR {
		return 0.25
	}
	return 1.0
}

// AdvanceDirectiveDNRStressRelief returns monthly comfort stress mitigation when DNR is elected
// alongside terminal prognosis or hospice care.
func AdvanceDirectiveDNRStressRelief(p *PalliativeCareState) float64 {
	if p != nil && p.AdvanceDirectiveDNR && (p.TerminalPrognosis || p.ElectedHospice) {
		return -2.0
	}
	return 0
}

// DentalEmergencyMonthlyProb returns monthly surprise acute dental emergency hazard based on neglect months.
func DentalEmergencyMonthlyProb(rh *RoutineHealthHabits) float64 {
	if rh == nil || rh.DentalNeglectMonths < 18 {
		return AnnualToTickHazard(0.024, 12)
	}
	over := float64(rh.DentalNeglectMonths - 18)
	pAnn := clampApt(0.048+0.010*over, 0.024, 0.40)
	return AnnualToTickHazard(pAnn, 12)
}
