package modern

import (
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// v2.17.0 G2: Lifelong Higher Education (StudyMode), Partial Credit Carryover,
// Erasmus/Bilateral Semester Exchange, Gap Year, Target-ISO3 Sabbaticals, and Named Research / H-Index.

// Canonical higher-education study modes.
const (
	StudyModeFullTime        = "full_time"
	StudyModePartTimeEvening = "part_time_evening"
	StudyModeOpenUniversity  = "open_university"
)

// SemesterExchangeState tracks an active 6m/12m Erasmus or bilateral semester exchange without resetting the home degree.
type SemesterExchangeState struct {
	HostISO3       string            `json:"host_iso3"`
	HostCountryID  kernel.EntityID   `json:"host_country_id,omitempty"`
	MonthsLeft     int               `json:"months_left"`
	TotalMonths    int               `json:"total_months"`
	MonthlyStipend kernel.Amount     `json:"monthly_stipend,omitempty"`
	Currency       kernel.ResourceID `json:"currency,omitempty"`
	ProgramKey     string            `json:"program_key,omitempty"` // "erasmus" | "bilateral"
	StartedTick    kernel.Tick       `json:"started_tick,omitempty"`
}

// ResearchRecord tracks one named peer-reviewed paper or defended Master's/PhD thesis (v2.17.0 G2).
type ResearchRecord struct {
	ID            string      `json:"id"`
	Title         string      `json:"title"`
	Field         string      `json:"field"`
	JournalTier   int         `json:"journal_tier"` // 1 (top) .. 3 (regional/specialty)
	PublishedTick kernel.Tick `json:"published_tick"`
	Citations     int         `json:"citations,omitempty"`
	IsThesis      bool        `json:"is_thesis,omitempty"`
	DegreeTier    string      `json:"degree_tier,omitempty"`
}

// NormalizeStudyMode normalizes empty or unknown modes to StudyModeFullTime.
func NormalizeStudyMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case StudyModePartTimeEvening:
		return StudyModePartTimeEvening
	case StudyModeOpenUniversity:
		return StudyModeOpenUniversity
	default:
		return StudyModeFullTime
	}
}

// IsValidStudyMode reports whether mode is empty or one of the 3 canonical study modes.
func IsValidStudyMode(mode string) bool {
	m := strings.ToLower(strings.TrimSpace(mode))
	return m == "" || m == StudyModeFullTime || m == StudyModePartTimeEvening || m == StudyModeOpenUniversity
}

// StudyModeDurationMult returns 1.5x duration for part-time evening or open university study.
func StudyModeDurationMult(mode string) float64 {
	switch NormalizeStudyMode(mode) {
	case StudyModePartTimeEvening, StudyModeOpenUniversity:
		return 1.5
	default:
		return 1.0
	}
}

// StudyModeBandwidthCost maps full-time degree bandwidth (14..22 BW) down to 8..12 BW for part-time/open modes.
func StudyModeBandwidthCost(baseBW int, mode string) int {
	if baseBW <= 0 {
		baseBW = 16
	}
	switch NormalizeStudyMode(mode) {
	case StudyModePartTimeEvening:
		bw := int(math.Round(float64(baseBW) * 0.58))
		if bw < 9 {
			bw = 9
		}
		if bw > 12 {
			bw = 12
		}
		return bw
	case StudyModeOpenUniversity:
		bw := int(math.Round(float64(baseBW) * 0.50))
		if bw < 8 {
			bw = 8
		}
		if bw > 11 {
			bw = 11
		}
		return bw
	default:
		return baseBW
	}
}

// StudyModeWorkingDropoutMult halves the working-student dropout penalty for part-time evening & open university modes.
func StudyModeWorkingDropoutMult(mode string) float64 {
	switch NormalizeStudyMode(mode) {
	case StudyModePartTimeEvening, StudyModeOpenUniversity:
		return 0.50
	default:
		return 1.0
	}
}

// SeniorAuditorTuitionWaiver reports whether statutory 65+ senior-auditor tuition waiver applies in iso3.
func SeniorAuditorTuitionWaiver(iso3 string, ageYears int, studyMode string) bool {
	if ageYears < 65 {
		return false
	}
	// Statutory waivers cover open university / part-time evening / public auditing for 65+ learners.
	_ = studyMode
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "USA", "CAN", "GBR", "DEU", "AUT", "CHE", "FRA", "NLD", "BEL", "ESP", "ITA",
		"SWE", "NOR", "FIN", "DNK", "POL", "CZE", "AUS", "NZL", "JPN", "KOR", "RUS", "SGP", "IRL":
		return true
	default:
		return false
	}
}

// AdjacentFaculties returns the symmetric list of academically adjacent faculty IDs eligible for 50% credit transfer.
func AdjacentFaculties(facultyID string) []string {
	switch facultyID {
	case "cs_ict":
		return []string{"elec_energy_eng", "natural_sciences", "economics_finance"}
	case "elec_energy_eng":
		return []string{"cs_ict", "civil_mech_eng", "natural_sciences", "aviation_maritime"}
	case "civil_mech_eng":
		return []string{"architecture_design", "elec_energy_eng", "applied_trades"}
	case "natural_sciences":
		return []string{"cs_ict", "elec_energy_eng", "medicine_clinical", "agri_biotech_vet", "pharmacy_nursing"}
	case "medicine_clinical":
		return []string{"pharmacy_nursing", "natural_sciences", "psychology_social"}
	case "pharmacy_nursing":
		return []string{"medicine_clinical", "natural_sciences", "agri_biotech_vet"}
	case "agri_biotech_vet":
		return []string{"natural_sciences", "pharmacy_nursing", "applied_trades"}
	case "economics_finance":
		return []string{"business_management", "public_policy_diplomacy", "cs_ict", "law_jurisprudence"}
	case "business_management":
		return []string{"economics_finance", "hospitality_culinary", "public_policy_diplomacy"}
	case "law_jurisprudence":
		return []string{"public_policy_diplomacy", "economics_finance", "humanities_languages"}
	case "public_policy_diplomacy":
		return []string{"law_jurisprudence", "economics_finance", "business_management", "humanities_languages"}
	case "humanities_languages":
		return []string{"education_pedagogy", "arts_media_journalism", "law_jurisprudence", "public_policy_diplomacy", "psychology_social"}
	case "education_pedagogy":
		return []string{"humanities_languages", "psychology_social", "arts_media_journalism"}
	case "psychology_social":
		return []string{"education_pedagogy", "medicine_clinical", "humanities_languages"}
	case "arts_media_journalism":
		return []string{"architecture_design", "humanities_languages", "education_pedagogy"}
	case "architecture_design":
		return []string{"civil_mech_eng", "arts_media_journalism"}
	case "hospitality_culinary":
		return []string{"business_management", "applied_trades"}
	case "applied_trades":
		return []string{"civil_mech_eng", "aviation_maritime", "agri_biotech_vet", "hospitality_culinary"}
	case "aviation_maritime":
		return []string{"elec_energy_eng", "applied_trades"}
	default:
		return nil
	}
}

// RecordDroppedDegreeCredits stores completed months into CompletedCreditsByFaculty so dropouts
// or major-switchers retain 50-75% transferable progress on re-enrollment.
func RecordDroppedDegreeCredits(credits map[string]int, majorID string, completedMonths int) map[string]int {
	if majorID == "" || completedMonths <= 0 {
		return credits
	}
	if credits == nil {
		credits = make(map[string]int)
	}
	if completedMonths > credits[majorID] {
		credits[majorID] = completedMonths
	}
	return credits
}

// ComputeCreditCarryoverMonths returns how many months of targetDuration can be credited from prior
// unfinished study (75% for exact same faculty, 50% for adjacent faculty), leaving at least 6 months.
func ComputeCreditCarryoverMonths(credits map[string]int, targetMajorID string, targetDuration int) (savedMonths int, sourceFaculty string) {
	if len(credits) == 0 || targetMajorID == "" || targetDuration <= 6 {
		return 0, ""
	}
	maxSave := targetDuration - 6
	if exact := credits[targetMajorID]; exact > 0 {
		save := int(math.Round(float64(exact) * 0.75))
		if save > maxSave {
			save = maxSave
		}
		if save > 0 {
			return save, targetMajorID
		}
	}
	bestSave := 0
	bestFac := ""
	adj := AdjacentFaculties(targetMajorID)
	slices.Sort(adj)
	for _, fac := range adj {
		if m := credits[fac]; m > 0 {
			save := int(math.Round(float64(m) * 0.50))
			if save > maxSave {
				save = maxSave
			}
			if save > bestSave {
				bestSave = save
				bestFac = fac
			}
		}
	}
	return bestSave, bestFac
}

// SemesterExchangeProgramKey returns "erasmus" when both home and host participate in the European EHEA/Erasmus zone,
// or "bilateral" for global university exchange partnerships.
func SemesterExchangeProgramKey(homeISO, hostISO string) string {
	maskH := ReciprocityBlocsMaskForISO(homeISO)
	maskT := ReciprocityBlocsMaskForISO(hostISO)
	if (maskH&ReciprocityBlocEU_EEA_CH) != 0 && (maskT&ReciprocityBlocEU_EEA_CH) != 0 {
		return "erasmus"
	}
	return "bilateral"
}

// SemesterExchangeStipendUSD returns the modest real-2026 monthly exchange grant in USD minor units.
func SemesterExchangeStipendUSD(homeISO, hostISO string) kernel.Amount {
	if SemesterExchangeProgramKey(homeISO, hostISO) == "erasmus" {
		return 60_000 // $600/mo Erasmus+ grant
	}
	return 45_000 // $450/mo bilateral exchange grant
}

// DefaultResearchTopicForFaculty returns a clean deterministic default field/topic slug for a faculty ID.
func DefaultResearchTopicForFaculty(facultyID string) string {
	switch facultyID {
	case "cs_ict":
		return "distributed_systems_ai"
	case "medicine_clinical":
		return "clinical_outcomes"
	case "pharmacy_nursing":
		return "pharmacology_care"
	case "natural_sciences":
		return "applied_physics_bio"
	case "economics_finance":
		return "macro_empirical_finance"
	case "law_jurisprudence":
		return "comparative_jurisprudence"
	case "elec_energy_eng":
		return "grid_clean_energy"
	case "civil_mech_eng":
		return "structural_robotics"
	case "public_policy_diplomacy":
		return "governance_policy"
	case "agri_biotech_vet":
		return "sustainable_agritech"
	case "psychology_social":
		return "cognitive_behavioral_study"
	case "education_pedagogy":
		return "curriculum_pedagogy"
	case "humanities_languages":
		return "comparative_linguistics"
	case "business_management":
		return "organizational_strategy"
	default:
		return "interdisciplinary_research"
	}
}

// ComputeHIndex computes the exact Hirsch h-index from a slice of ResearchRecords.
func ComputeHIndex(records []ResearchRecord) int {
	if len(records) == 0 {
		return 0
	}
	cites := make([]int, len(records))
	for i, r := range records {
		cites[i] = r.Citations
	}
	slices.SortFunc(cites, func(a, b int) int { return b - a })
	h := 0
	for i, c := range cites {
		if c >= i+1 {
			h = i + 1
		} else {
			break
		}
	}
	return h
}

// JournalTierForRoll determines JournalTier (1=top, 2=strong, 3=specialty) based on education, intellect, and advisor support.
func JournalTierForRoll(edu float64, intellect int, hasAdvisor bool, roll float64) int {
	t1Cutoff := 0.14
	if edu >= 80 {
		t1Cutoff += 0.12
	}
	if intellect >= 15 {
		t1Cutoff += 0.08
	}
	if hasAdvisor {
		t1Cutoff += 0.08
	}
	if roll < t1Cutoff {
		return 1
	}
	if roll < t1Cutoff+0.42 {
		return 2
	}
	return 3
}

// TickResearchCitations updates annual citation accruals across published records and recomputes h-index.
func TickResearchCitations(records []ResearchRecord, rep float64, rng *kernel.RNG) (added int, hIndex int) {
	if len(records) == 0 || rng == nil {
		return 0, ComputeHIndex(records)
	}
	repMult := 1.0 + kernel.Clamp(rep/100.0, 0, 0.8)
	for i := range records {
		var base float64
		switch records[i].JournalTier {
		case 1:
			base = 4.5
		case 2:
			base = 2.0
		default:
			base = 0.8
		}
		if records[i].IsThesis {
			base *= 0.8
		}
		expected := base * repMult
		gain := int(math.Floor(expected))
		if rng.Float64() < expected-float64(gain) {
			gain++
		}
		if gain > 0 {
			records[i].Citations += gain
			added += gain
		}
	}
	return added, ComputeHIndex(records)
}

// ResearchAcademicHiringBonus returns the interview/grant odds uplift from named publications & h-index.
func ResearchAcademicHiringBonus(records []ResearchRecord, hIndex int) float64 {
	if len(records) == 0 && hIndex <= 0 {
		return 0
	}
	bonus := float64(hIndex) * 0.015
	for _, r := range records {
		if r.JournalTier == 1 {
			bonus += 0.02
		}
		if r.IsThesis {
			bonus += 0.015
		}
	}
	return kernel.Clamp(bonus, 0, 0.14)
}
