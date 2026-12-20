package modern

import (
	"slices"

	"birthseed/internal/kernel"
)

// Canonical legal qualification profiles across global jurisdictions (v1.1.0).
const (
	LegalProfileNorthAmericaBar       = "north_america_bar"
	LegalProfileCommonwealthSplit     = "commonwealth_split"
	LegalProfileCivilLawReferendariat = "civil_law_referendariat"
	LegalProfileCISJuristAdvocate     = "cis_jurist_advocate"
)

// ClinicalTrainingProgress tracks structured post-graduation medical or surgical residency
// (e.g., US/EU Residency, CIS Ординатура) on PersonComponent.
type ClinicalTrainingProgress struct {
	Track             string      `json:"track,omitempty"`              // "general" | "surgery"
	CountryISO3       string      `json:"country_iso3,omitempty"`       // issuing/training jurisdiction
	CompletedMonths   int         `json:"completed_months,omitempty"`   // accumulated months across training
	RequiredMonths    int         `json:"required_months,omitempty"`    // statutory target months (24m CIS / 36m gen / 60m surg)
	Completed         bool        `json:"completed,omitempty"`          // true once CompletedMonths >= RequiredMonths
	SurgicalCompleted bool        `json:"surgical_completed,omitempty"` // true once surgical residency finished
	SeatTrack         SeatTrack   `json:"seat_track,omitempty"`         // CIS Budget vs Contract residency seat
	StartedTick       kernel.Tick `json:"started_tick,omitempty"`
	CompletedTick     kernel.Tick `json:"completed_tick,omitempty"`
}

// LegalTrainingProgress tracks structured post-degree legal clerkship / traineeship
// (e.g., DEU Referendariat, GBR Training Contract/Pupillage, CAN Articling, CIS Стажировка).
type LegalTrainingProgress struct {
	Profile         string      `json:"profile,omitempty"`          // LegalProfile*
	CountryISO3     string      `json:"country_iso3,omitempty"`     // training jurisdiction
	CompletedMonths int         `json:"completed_months,omitempty"` // accumulated clerkship / legal-practice months
	RequiredMonths  int         `json:"required_months,omitempty"`  // statutory target months
	Completed       bool        `json:"completed,omitempty"`
	StartedTick     kernel.Tick `json:"started_tick,omitempty"`
	CompletedTick   kernel.Tick `json:"completed_tick,omitempty"`
}

// LegalQualificationProfileForCountry maps an ISO3 code to its legal bar/clerkship regime.
func LegalQualificationProfileForCountry(iso3 string) string {
	switch iso3 {
	case "USA", "PRI":
		return LegalProfileNorthAmericaBar
	case "CAN":
		return LegalProfileCommonwealthSplit
	case "GBR", "AUS", "NZL", "IRL", "SGP", "IND", "MYS", "NGA", "ZAF", "KEN", "GHA", "PAK", "BGD":
		return LegalProfileCommonwealthSplit
	case "RUS", "BLR", "UKR", "KAZ", "UZB", "KGZ", "TJK", "TKM", "AZE", "ARM":
		return LegalProfileCISJuristAdvocate
	case "DEU", "AUT", "CHE", "FRA", "ITA", "ESP", "NLD", "BEL", "POL", "CZE", "SWE", "NOR", "DNK", "FIN", "JPN", "KOR", "TUR":
		return LegalProfileCivilLawReferendariat
	}
	switch CountryEducationRegion(iso3) {
	case EduRegionNorthAmerica:
		return LegalProfileNorthAmericaBar
	case EduRegionCommonwealth:
		return LegalProfileCommonwealthSplit
	case EduRegionCIS:
		return LegalProfileCISJuristAdvocate
	default:
		return LegalProfileCivilLawReferendariat
	}
}

// ResidencyDurationMonthsForCountry returns the statutory postgraduate residency duration
// (24m CIS general Ординатура, 36m CIS surgical / global general residency, 60m global surgical residency).
func ResidencyDurationMonthsForCountry(iso3, track string) int {
	isSurg := track == "surgery"
	if CountryEducationRegion(iso3) == EduRegionCIS {
		if isSurg {
			return 36
		}
		return 24
	}
	if isSurg {
		return 60
	}
	return 36
}

// LegalClerkshipDurationMonthsForCountry returns the statutory postgraduate legal clerkship/practice
// months required before full bar/advocate admission in a jurisdiction (0 when direct exam entry).
func LegalClerkshipDurationMonthsForCountry(iso3 string) int {
	switch LegalQualificationProfileForCountry(iso3) {
	case LegalProfileNorthAmericaBar:
		return 0
	case LegalProfileCISJuristAdvocate:
		return 24
	case LegalProfileCivilLawReferendariat:
		if iso3 == "DEU" || iso3 == "AUT" || iso3 == "CHE" || iso3 == "JPN" || iso3 == "KOR" {
			return 24
		}
		return 18
	case LegalProfileCommonwealthSplit:
		if iso3 == "CAN" {
			return 12
		}
		return 24
	default:
		return 18
	}
}

// JudicialMinExperienceMonthsForCountry returns the legal practice experience (months)
// required to qualify for judicial appointment/examination in iso3.
func JudicialMinExperienceMonthsForCountry(iso3 string) int {
	switch LegalQualificationProfileForCountry(iso3) {
	case LegalProfileCISJuristAdvocate:
		return 60 // RF Federal Law on Status of Judges: 5 years legal practice + age 25
	case LegalProfileCivilLawReferendariat:
		return 24 // Career judiciary (2nd Staatsexamen / ENM / Shihō Shūshū)
	case LegalProfileCommonwealthSplit:
		return 60 // Senior solicitor/barrister appointment threshold
	default:
		return 48 // US state/federal bench experience floor
	}
}

// JudicialMinAgeForCountry returns the statutory minimum age to sit on the bench.
func JudicialMinAgeForCountry(iso3 string) int {
	switch iso3 {
	case "RUS", "BLR", "UKR", "KAZ":
		return 25
	case "USA", "CAN":
		return 28
	default:
		return 25
	}
}

// IsJudicialRole reports whether careerDefID is an active sitting judicial bench role.
func IsJudicialRole(defID string) bool {
	switch defID {
	case "trial_judge", "appellate_judge", "supreme_court_justice":
		return true
	default:
		return false
	}
}

// IsResidencyRole reports whether careerDefID is a clinical or surgical residency stage.
func IsResidencyRole(defID string) bool {
	return defID == "medical_resident" || defID == "surgical_resident"
}

// IsSurgicalRole reports whether careerDefID is part of the surgical clinical track (including surgical residency).
func IsSurgicalRole(defID string) bool {
	switch defID {
	case "surgical_resident", "attending_surgeon", "senior_surgeon", "chief_of_surgery":
		return true
	default:
		return false
	}
}

// IsPracticingSurgeonRole reports whether careerDefID is a post-residency practicing surgical role.
func IsPracticingSurgeonRole(defID string) bool {
	switch defID {
	case "attending_surgeon", "senior_surgeon", "chief_of_surgery":
		return true
	default:
		return false
	}
}

// IsLegalClerkshipRole reports whether careerDefID is a structured legal traineeship/clerkship role.
func IsLegalClerkshipRole(defID string) bool {
	return defID == "legal_trainee_clerk" || defID == "judicial_clerk" || defID == "junior_legal_associate"
}

// IsMedicalHealthSciencesMajor reports whether majorID qualifies as a biomedical/health-sciences
// background for MPH/MSc Clinical Sciences or Graduate-Entry Medicine (GEM) credit.
func IsMedicalHealthSciencesMajor(majorID string) bool {
	switch majorID {
	case "medicine_clinical", "pharmacy_nursing", "natural_sciences", "psychology_social", "agri_biotech_vet":
		return true
	default:
		return false
	}
}

// CanEnrollMedicalMasters reports whether an actor holds a qualifying biomedical/health-sciences
// Bachelor's+ degree eligible for a Master's (MPH / MSc Clinical Sciences) in medicine_clinical.
func CanEnrollMedicalMasters(earned []EarnedDegree, legacy []string) bool {
	degs := EffectiveEarnedDegrees(earned, legacy)
	for _, d := range degs {
		if !slices.Contains([]string{DegreeBachelors, DegreeMasters, DegreeProfessional, DegreePhD}, d.Tier) {
			continue
		}
		if IsMedicalHealthSciencesMajor(d.MajorID) {
			return true
		}
	}
	return false
}

// GraduateEntryMedicineEligible reports whether an actor holds a prior biomedical/health-sciences
// Bachelor's+ degree qualifying for 48-month Graduate-Entry Medicine (GEM) acceleration.
func GraduateEntryMedicineEligible(earned []EarnedDegree, legacy []string) bool {
	degs := EffectiveEarnedDegrees(earned, legacy)
	for _, d := range degs {
		if !slices.Contains([]string{DegreeBachelors, DegreeMasters, DegreePhD}, d.Tier) {
			continue
		}
		if IsMedicalHealthSciencesMajor(d.MajorID) {
			return true
		}
	}
	return false
}

// EffectiveDegreeDurationMonths returns the national degree duration adjusted for
// 48-month Graduate-Entry Medicine (GEM) credit when holding a qualifying STEM/healthcare degree.
func EffectiveDegreeDurationMonths(iso3, tier, majorID string, earned []EarnedDegree, legacy []string) int {
	dur := CountryDegreeDurationMonths(iso3, tier, majorID)
	if tier == DegreeProfessional && majorID == "medicine_clinical" && dur > 48 && GraduateEntryMedicineEligible(earned, legacy) {
		return 48
	}
	return dur
}

// PrimaryMajorForTrack returns the canonical faculty ID for a career track to localize
// national degree hints (e.g. JD for law in USA, MD for medicine in USA).
func PrimaryMajorForTrack(trackID string) string {
	switch trackID {
	case "medicine":
		return "medicine_clinical"
	case "allied_health":
		return "pharmacy_nursing"
	case "law":
		return "law_jurisprudence"
	case "finance":
		return "economics_finance"
	case "tech":
		return "cs_ict"
	case "science":
		return "natural_sciences"
	case "energy":
		return "elec_energy_eng"
	case "policy":
		return "public_policy_diplomacy"
	case "education":
		return "education_pedagogy"
	default:
		return ""
	}
}

// ProfessionalStep1Subtitle returns a concise localized disambiguation note for the Step-1
// Professional Degree row explaining Medicine vs Law entry rules in iso3.
func ProfessionalStep1Subtitle(iso3, lang string) string {
	ru := lang == "ru"
	switch iso3 {
	case "USA", "CAN", "PRI":
		if ru {
			return "MD (4 г.) / JD (3 г.) · после Бакалавра"
		}
		return "MD (4y) / JD (3y) · post-Bachelor's"
	case "JPN", "KOR":
		if ru {
			return "Мед. 6л (сразу) / Право JD 3г (после Бакалавра)"
		}
		return "Med 6y direct / Law JD 3y post-BA"
	case "DEU", "AUT", "CHE":
		if ru {
			return "Госэкзамен: Мед. 6л / Право 5л (без Бакалавра)"
		}
		return "Staatsexamen: Med 6y / Law 5y (direct)"
	case "RUS", "BLR", "UKR", "KAZ":
		if ru {
			return "Специалитет: Мед. 6л / Право 5л (Магистр права эквив.)"
		}
		return "Specialist: Med 6y / Law 5y (Law MA equiv.)"
	default:
		if CountryEducationRegion(iso3) == EduRegionCommonwealth {
			if ru {
				return "MBBS Мед. 5л / LL.B. Право 4г (сразу)"
			}
			return "MBBS Med 5y / LL.B. Law 4y (direct)"
		}
		if ru {
			return "Мед. 6л / Право 5л · прямой набор"
		}
		return "Med 6y / Law 5y · direct entry"
	}
}
