package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// v2.17.0 G4: Military Academies, Officer Promotion Boards & Up-or-Out Discharge,
// Military Aviator -> Commercial Airline (ATPL) Transition, 20-Year Defined-Benefit Military Pension,
// Veteran Education Stipend (GI-Bill), and Line-of-Duty Survivor Gratuity.

const (
	MilitaryPensionVestMonths   = 240 // 20 years active duty
	MilitaryGIBillServiceMonths = 36  // 3 years honorable service
	MilitaryAviatorATPLMonths   = 60  // 5 years active flight duty
	MilitaryAcademyMinAge       = 17
	MilitaryAcademyMaxAge       = 22
	MilitaryAcademyBWCost       = 42
	MilitaryMaxOfficerGrade     = 6 // O-1 .. O-6
	MilitaryBoardMinMonths      = 36
	MilitaryBoardMaxMonths      = 60
)

// MilitaryAcademyDef defines a country-authentic national service academy.
type MilitaryAcademyDef struct {
	ID               string
	LocaleKey        string
	CountryISO3      string
	DurationMonths   int
	ObligationMonths int     // 60..96m (5..8y) active duty officer commitment
	StipendWageFrac  float64 // SFC monthly cadet stipend paid by TreasuryID
	MinEducation     float64
	MinPhysique      int
	BaseOdds         float64
}

// MilitaryCareerState persists service academy enrollment, officer promotion board progress,
// aviator flight-duty months, GI-Bill eligibility, and vested 20-year military pension state.
type MilitaryCareerState struct {
	AcademyActive          bool              `json:"academy_active,omitempty"`
	AcademyID              string            `json:"academy_id,omitempty"`
	AcademyBranch          string            `json:"academy_branch,omitempty"` // "officer" | "aviator"
	AcademyCountryISO3     string            `json:"academy_country_iso3,omitempty"`
	AcademyMonthsLeft      int               `json:"academy_months_left,omitempty"`
	AcademyStipendMonthly  kernel.Amount     `json:"academy_stipend_monthly,omitempty"`
	AcademyCurrency        kernel.ResourceID `json:"academy_currency,omitempty"`
	ObligationMonthsLeft   int               `json:"obligation_months_left,omitempty"`
	OfficerGrade           int               `json:"officer_grade,omitempty"` // 1..6 (O-1..O-6)
	BoardMonthsUntilReview int               `json:"board_months_until_review,omitempty"`
	BoardNonSelections     int               `json:"board_non_selections,omitempty"`
	AviationDutyMonths     int               `json:"aviation_duty_months,omitempty"`
	GIBillEligible         bool              `json:"gi_bill_eligible,omitempty"`
	GIBillMonthsRemaining  int               `json:"gi_bill_months_remaining,omitempty"`
	PensionVested          bool              `json:"pension_vested,omitempty"`
	PensionCountryISO3     string            `json:"pension_country_iso3,omitempty"`
	PensionCountryID       kernel.EntityID   `json:"pension_country_id,omitempty"`
	PensionCurrency        kernel.ResourceID `json:"pension_currency,omitempty"`
	PensionBaseMonthlyReal kernel.Amount     `json:"pension_base_monthly_real,omitempty"`
	PensionReplacementPct  float64           `json:"pension_replacement_pct,omitempty"` // 0.40..0.50
	PensionStarted         bool              `json:"pension_started,omitempty"`
}

// SurvivorStipendState persists an SFC line-of-duty survivor monthly stipend for a surviving spouse or minor child.
type SurvivorStipendState struct {
	MonthlyReal kernel.Amount     `json:"monthly_real"`
	Currency    kernel.ResourceID `json:"currency"`
	CountryID   kernel.EntityID   `json:"country_id"`
	MonthsLeft  int               `json:"months_left"`
	DeceasedID  kernel.EntityID   `json:"deceased_id,omitempty"`
}

// MilitaryAcademyForISO returns the authentic service academy for iso3, or false if the state has no standing army.
func MilitaryAcademyForISO(iso3 string) (MilitaryAcademyDef, bool) {
	c := strings.ToUpper(strings.TrimSpace(iso3))
	if CountryConscriptionPolicyFor(c).NoStandingArmy {
		return MilitaryAcademyDef{}, false
	}
	switch c {
	case "USA":
		return MilitaryAcademyDef{
			ID: "usa_service_academy", LocaleKey: "modern.academy.usa", CountryISO3: c,
			DurationMonths: 48, ObligationMonths: 60, StipendWageFrac: 0.32, MinEducation: 44, MinPhysique: 10, BaseOdds: 0.38,
		}, true
	case "KOR":
		return MilitaryAcademyDef{
			ID: "kor_kma", LocaleKey: "modern.academy.kor", CountryISO3: c,
			DurationMonths: 48, ObligationMonths: 84, StipendWageFrac: 0.28, MinEducation: 46, MinPhysique: 10, BaseOdds: 0.36,
		}, true
	case "JPN":
		return MilitaryAcademyDef{
			ID: "jpn_nda", LocaleKey: "modern.academy.jpn", CountryISO3: c,
			DurationMonths: 48, ObligationMonths: 72, StipendWageFrac: 0.30, MinEducation: 45, MinPhysique: 10, BaseOdds: 0.40,
		}, true
	case "CHN":
		return MilitaryAcademyDef{
			ID: "chn_nudt", LocaleKey: "modern.academy.chn", CountryISO3: c,
			DurationMonths: 48, ObligationMonths: 96, StipendWageFrac: 0.26, MinEducation: 48, MinPhysique: 10, BaseOdds: 0.34,
		}, true
	case "RUS":
		return MilitaryAcademyDef{
			ID: "rus_mil_inst", LocaleKey: "modern.academy.rus", CountryISO3: c,
			DurationMonths: 48, ObligationMonths: 60, StipendWageFrac: 0.28, MinEducation: 40, MinPhysique: 10, BaseOdds: 0.44,
		}, true
	case "GBR":
		return MilitaryAcademyDef{
			ID: "gbr_sandhurst", LocaleKey: "modern.academy.gbr", CountryISO3: c,
			DurationMonths: 24, ObligationMonths: 60, StipendWageFrac: 0.38, MinEducation: 42, MinPhysique: 10, BaseOdds: 0.40,
		}, true
	case "FRA":
		return MilitaryAcademyDef{
			ID: "fra_saint_cyr", LocaleKey: "modern.academy.fra", CountryISO3: c,
			DurationMonths: 36, ObligationMonths: 72, StipendWageFrac: 0.36, MinEducation: 45, MinPhysique: 10, BaseOdds: 0.38,
		}, true
	default:
		return MilitaryAcademyDef{
			ID: "national_military_academy", LocaleKey: "modern.academy.generic", CountryISO3: c,
			DurationMonths: 36, ObligationMonths: 60, StipendWageFrac: 0.28, MinEducation: 40, MinPhysique: 10, BaseOdds: 0.42,
		}, true
	}
}

// IsCommissionedOfficerRole reports whether careerDefID is a commissioned officer role subject to Promotion Boards.
func IsCommissionedOfficerRole(careerDefID string) bool {
	switch careerDefID {
	case "commissioned_officer", "military_aviator", "senior_command_officer":
		return true
	default:
		return false
	}
}

// OfficerBoardWindowMonths returns the review window (36..60m) for the next officer promotion board at grade O-1..O-6.
func OfficerBoardWindowMonths(grade int) int {
	switch {
	case grade <= 2:
		return 36
	case grade <= 4:
		return 48
	default:
		return 60
	}
}

// OfficerBoardPromotionOdds computes the selection probability at an officer promotion board.
func OfficerBoardPromotionOdds(grade int, perf, edu, rep float64, inn InnateAttributes, hasGradDegree bool) float64 {
	n := inn.Normalized()
	base := 0.78 - float64(max(grade-1, 0))*0.10
	base += clampApt((perf-60.0)*0.006, -0.22, 0.20)
	base += clampApt((edu-50.0)*0.004, -0.10, 0.14)
	base += clampApt(rep*0.002, -0.08, 0.10)
	base += clampApt(float64(n.Willpower-10)*0.015, -0.06, 0.09)
	if hasGradDegree && grade >= 3 {
		base += 0.08
	}
	return kernel.Clamp(base, 0.12, 0.94)
}

// HasMilitaryAviatorATPLCredit reports whether >= 60m active military flight duty qualifies for ATPL credit.
func HasMilitaryAviatorATPLCredit(ms *MilitaryCareerState) bool {
	return ms != nil && ms.AviationDutyMonths >= MilitaryAviatorATPLMonths
}

// ComputeMilitaryPensionReplacement returns 0.40 at 240m scaling linearly to 0.50 at 360m (capped at 0.50).
func ComputeMilitaryPensionReplacement(serviceMonths int) float64 {
	if serviceMonths < MilitaryPensionVestMonths {
		return 0
	}
	extraYears := float64(serviceMonths-MilitaryPensionVestMonths) / 12.0
	return kernel.Clamp(0.40+extraYears*0.01, 0.40, 0.50)
}

// MilitaryPensionMonthlyNominal returns the CPI/redenom-indexed monthly military defined-benefit pension.
func MilitaryPensionMonthlyNominal(ms *MilitaryCareerState, cpi, redenom float64) kernel.Amount {
	if ms == nil || !ms.PensionVested || ms.PensionBaseMonthlyReal <= 0 || ms.PensionReplacementPct <= 0 {
		return 0
	}
	scaledBase := ScaledNominalAmount(ms.PensionBaseMonthlyReal, cpi, redenom)
	bps := int64(math.Round(kernel.Clamp(ms.PensionReplacementPct, 0.40, 0.50) * 10_000.0))
	amt, err := kernel.MulDiv(scaledBase, bps, 10_000)
	if err != nil || amt < 0 {
		return 0
	}
	return amt
}

// MilitaryAcademyBuyoutLocal computes the early-resignation buyout penalty for breaking an active academy obligation.
func MilitaryAcademyBuyoutLocal(obligationMonthsLeft int, scaledMedianWage kernel.Amount) kernel.Amount {
	if obligationMonthsLeft <= 0 || scaledMedianWage <= 0 {
		return 0
	}
	// 0.30x monthly median wage per remaining obligation month, capped at 18x median wage.
	raw, err := kernel.MulDiv(scaledMedianWage, int64(obligationMonthsLeft)*30, 100)
	if err != nil || raw <= 0 {
		return 0
	}
	capAmt := scaledMedianWage * 18
	if raw > capAmt {
		raw = capAmt
	}
	return raw
}

// LineOfDutySurvivorGratuityLocal computes the SFC lump-sum death gratuity and monthly surviving-family stipend
// when an active-duty service member dies in service.
func LineOfDutySurvivorGratuityLocal(monthlySalary, scaledMedianWage kernel.Amount) (lumpSum, monthlyStipend kernel.Amount) {
	base := monthlySalary
	if base < scaledMedianWage {
		base = scaledMedianWage
	}
	if base <= 0 {
		return 0, 0
	}
	// 12 months base pay lump-sum gratuity + 40% monthly survivor stipend for 120m (10y).
	lumpSum = base * 12
	if st, err := kernel.MulDiv(base, 40, 100); err == nil && st > 0 {
		monthlyStipend = st
	}
	return lumpSum, monthlyStipend
}
