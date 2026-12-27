package modern

import (
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// v2.19.0 I3, I4 & V2230 §2.10:
// - Minor everyday offenses, income-indexed day-fines, upper-wealth realism guard, prison library/vocational routines
// - Wrongful convictions & exoneration compensation, non-citizen criminal deportation
// - Scams, MLM traps, overseas labor-trafficking traps, role-tailored workplace harassment
// - Persistent named local institutions on CityComponent
// - US EB-2/EB-3 per-country backlog, guest-worker/kafala visas, irregular border crossing & regularization
// - North Korea (PRK) defection arc -> KOR citizenship + Hanawon resettlement
// - Naturalization Oath milestone, Jury Duty, and Blood Donation civic duties

const (
	// Minor everyday offenses (T0).
	OffenseDUIReckless         = "dui_reckless_driving"
	OffenseTransitFareEvasion  = "transit_fare_evasion"
	OffenseNoiseTrespass       = "noise_trespass"
	OffenseModestTaxUnderreprt = "modest_tax_underreport"

	// Additional standing custodial routines.
	PrisonRoutineLibrary    = "prison_library"
	PrisonRoutineVocational = "prison_vocational"

	// New visa kind for low-skill / seasonal / kafala guest workers.
	VisaGuestWorker = "guest_worker"
)

const (
	// v2.19.0 I3/I4 Storylets.
	StoryletScamConsumerFraud       = "v2190_scam_consumer_fraud"
	StoryletScamMLMTrap             = "v2190_scam_mlm_trap"
	StoryletOverseasLaborTraffick   = "v2190_overseas_labor_trafficking"
	StoryletWorkplaceHarassment     = "v2190_workplace_harassment"
	StoryletWrongfulConvictionAlert = "v2190_wrongful_conviction_alert"
	StoryletDeportationOrderNotice  = "v2190_deportation_order_notice"
	StoryletPRKDefectionTransit     = "v2190_prk_defection_transit"
	StoryletNaturalizationOath      = "v2190_naturalization_oath"
	StoryletCivicJuryDuty           = "v2190_civic_jury_duty"
)

const (
	UpperWealthStreetCrimeGuardUSD kernel.Amount = 1_000_000_000 // $10M USD minor units
	HanawonStipendUSD              kernel.Amount = 1_500_000     // $15k USD equivalent Hanawon initial resettlement support
	BloodDonationCooldownTicks     kernel.Tick   = 3
)

// LocalInstitution represents a lightweight persistent named civic institution on CityComponent (V2230 §2.10).
type LocalInstitution struct {
	ID          string  `json:"id"`
	Kind        string  `json:"kind"` // "university" | "hospital" | "court"
	NameKey     string  `json:"name_key"`
	Quality     float64 `json:"quality"`  // 0..100
	Capacity    float64 `json:"capacity"` // 0..100
	FoundedYear int     `json:"founded_year,omitempty"`
}

// SeedCityInstitutions deterministically seeds 3 persistent local institutions (university, hospital, court).
func SeedCityInstitutions(cityDefID, iso3 string, eduMult, oopShare, ruleOfLaw float64) []LocalInstitution {
	baseID := strings.TrimSpace(cityDefID)
	if baseID == "" {
		baseID = strings.ToLower(strings.TrimSpace(iso3))
	}
	uniQ := clampApt(52.0+24.0*clampApt(eduMult, 0.5, 1.8), 25.0, 96.0)
	hospQ := clampApt(86.0-42.0*clampApt(oopShare, 0.05, 0.90), 25.0, 96.0)
	courtQ := clampApt(ruleOfLaw, 20.0, 96.0)
	return []LocalInstitution{
		{
			ID:          baseID + ":university",
			Kind:        "university",
			NameKey:     "modern.inst.local_university",
			Quality:     uniQ,
			Capacity:    clampApt(uniQ*0.95, 30.0, 98.0),
			FoundedYear: 1924,
		},
		{
			ID:          baseID + ":hospital",
			Kind:        "hospital",
			NameKey:     "modern.inst.local_hospital",
			Quality:     hospQ,
			Capacity:    clampApt(hospQ*0.92, 30.0, 98.0),
			FoundedYear: 1952,
		},
		{
			ID:          baseID + ":court",
			Kind:        "court",
			NameKey:     "modern.inst.local_court",
			Quality:     courtQ,
			Capacity:    clampApt(courtQ*0.90, 30.0, 98.0),
			FoundedYear: 1898,
		},
	}
}

// TickCityInstitutions drifts persistent city institutions smoothly toward national education, healthcare, and RoL metrics.
func TickCityInstitutions(insts []LocalInstitution, eduMult, oopShare, ruleOfLaw float64) []LocalInstitution {
	if len(insts) == 0 {
		return insts
	}
	out := make([]LocalInstitution, len(insts))
	copy(out, insts)
	targetUni := clampApt(52.0+24.0*clampApt(eduMult, 0.5, 1.8), 25.0, 96.0)
	targetHosp := clampApt(86.0-42.0*clampApt(oopShare, 0.05, 0.90), 25.0, 96.0)
	targetCourt := clampApt(ruleOfLaw, 20.0, 96.0)
	for i := range out {
		var tgt float64
		switch out[i].Kind {
		case "university":
			tgt = targetUni
		case "hospital":
			tgt = targetHosp
		default:
			tgt = targetCourt
		}
		out[i].Quality = clampApt(out[i].Quality+0.04*(tgt-out[i].Quality), 15.0, 99.0)
		out[i].Capacity = clampApt(out[i].Capacity+0.03*(tgt*0.95-out[i].Capacity), 15.0, 99.0)
	}
	return out
}

// FindCityInstitution returns the named local institution matching kind ("university"|"hospital"|"court").
func FindCityInstitution(city CityComponent, kind string) (LocalInstitution, bool) {
	for _, inst := range city.Institutions {
		if inst.Kind == kind {
			return inst, true
		}
	}
	return LocalInstitution{}, false
}

var dayFineJurisdictions = []string{
	"AUT", "CHE", "CZE", "DEU", "DNK", "EST", "FIN", "NOR", "SWE",
}

// UsesIncomeIndexedDayFines returns true for Nordic/Germanic day-fine jurisdictions.
func UsesIncomeIndexedDayFines(iso3 string) bool {
	return slices.Contains(dayFineJurisdictions, strings.ToUpper(strings.TrimSpace(iso3)))
}

// ComputeDayFineLocal computes income-indexed day-fines (using 128-bit MulDiv) in day-fine jurisdictions,
// falling back to flat local fine elsewhere.
func ComputeDayFineLocal(iso3 string, monthlyNetIncomeLocal kernel.Amount, fineDays int, fallbackFlatLocal kernel.Amount) kernel.Amount {
	if !UsesIncomeIndexedDayFines(iso3) || fineDays <= 0 || monthlyNetIncomeLocal <= 0 {
		return fallbackFlatLocal
	}
	// Daily disposable income ~= monthlyNet / 30 * 0.50 (statutory Nordic/German half-net daily unit).
	dayFine, err := kernel.MulDiv(monthlyNetIncomeLocal, int64(fineDays), 60)
	if err != nil || dayFine <= 0 {
		return fallbackFlatLocal
	}
	if dayFine < fallbackFlatLocal/2 && fallbackFlatLocal > 0 {
		return fallbackFlatLocal / 2
	}
	return dayFine
}

// IsBlockedByUpperWealthGuard prevents ultra-high-net-worth / billionaire actors from casually
// executing low-tier street robbery or petty shoplifting (redirecting to white-collar/regulatory pathways).
func IsBlockedByUpperWealthGuard(offenseID string, netWorthUSD kernel.Amount) bool {
	if netWorthUSD < UpperWealthStreetCrimeGuardUSD {
		return false
	}
	switch offenseID {
	case OffensePettyTheft, OffenseBurglary, OffenseAutoTheft, OffenseStreetRobbery:
		return true
	default:
		return false
	}
}

// WrongfulConvictionConditionalProb returns the empirical conditional probability P(Wrongful | Arrested/Indicted)
// calibrated via pure log-odds (~2-4% in high-RoL jurisdictions up to ~12-15% in weak-RoL jurisdictions; Gross et al. PNAS 2014).
func WrongfulConvictionConditionalProb(ruleOfLaw float64, hasPriorRecord, lowIncome bool) float64 {
	var factors []LogOddsFactor
	rolDelta := clampApt((70.0-ruleOfLaw)*0.028, -0.75, 1.35)
	if rolDelta != 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.rule_of_law", LogOddsDelta: rolDelta})
	}
	if hasPriorRecord {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.prior_convictions", LogOddsDelta: 0.45})
	}
	if lowIncome {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.indigent_defense", LogOddsDelta: 0.35})
	}
	return ComputeLogOddsProb(0.04, factors, 0.015, 0.18)
}

// WrongfulConvictionMonthlyHazard returns the low monthly conditional hazard (strictly gated on active arrest/indictment)
// scaled by RuleOfLaw, prior record, and indigent defense status.
func WrongfulConvictionMonthlyHazard(ruleOfLaw float64, hasPriorRecord, lowIncome bool) float64 {
	cond := WrongfulConvictionConditionalProb(ruleOfLaw, hasPriorRecord, lowIncome)
	return AnnualToTickHazard(cond, 12)
}

// OverstayDeportationMonthlyHazard computes empirical destination-stratified overstay removal hazard
// converted via AnnualToTickHazard (~2.5%/yr settled OECD/US baseline vs ~22%/yr strict GCC/SGP/JPN enforcement; DHS/Eurostat).
func OverstayDeportationMonthlyHazard(destISO3 string, complianceRisk float64, hasCriminalRecord bool) float64 {
	iso := strings.ToUpper(strings.TrimSpace(destISO3))
	baseAnn := 0.025 // US DHS / settled OECD non-criminal annual removal baseline (~1.5%-3.5%/yr)
	switch iso {
	case "ARE", "SAU", "QAT", "KWT", "OMN", "BHR", "SGP", "JPN", "KOR", "CHN":
		baseAnn = 0.22 // strict biometric/exit-control enforcement regimes
	case "DEU", "FRA", "NLD", "SWE", "GBR", "AUT", "CHE", "AUS", "NZL", "CAN":
		baseAnn = 0.035
	}
	var factors []LogOddsFactor
	if complianceRisk > 25 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.compliance_risk", LogOddsDelta: clampApt((complianceRisk-25.0)*0.068, 0, 5.10)})
	}
	if hasCriminalRecord {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.criminal_record", LogOddsDelta: 1.55})
	}
	pAnn := ComputeLogOddsProb(baseAnn, factors, 0.01, 0.85)
	return AnnualToTickHazard(pAnn, 12)
}

// ExonerationAppealOdds computes innocence-project appeal success odds in pure log-odds space.
func ExonerationAppealOdds(ruleOfLaw float64, hasRetainer bool, monthsServed int) float64 {
	var factors []LogOddsFactor
	factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.rule_of_law", LogOddsDelta: clampApt((ruleOfLaw-50.0)*0.022, -0.90, 1.00)})
	if hasRetainer {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.retainer", LogOddsDelta: 0.72})
	}
	if monthsServed > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.tenure", LogOddsDelta: clampApt(float64(min(monthsServed, 48))*0.014, 0, 0.68)})
	}
	return ComputeLogOddsProb(0.45, factors, 0.15, 0.88)
}

// StatutoryExonerationCompUSD computes statutory wrongful-imprisonment compensation in USD minor units.
func StatutoryExonerationCompUSD(monthsServed int, gdpPerCapita float64) kernel.Amount {
	if monthsServed < 1 {
		monthsServed = 1
	}
	annualBaseUSD := max(15_000.0, min(120_000.0, gdpPerCapita*1.15))
	minorPerMonth := kernel.Amount(math.Round((annualBaseUSD / 12.0) * 100.0))
	comp, err := kernel.MulDiv(minorPerMonth, int64(monthsServed), 1)
	if err != nil {
		return minorPerMonth * kernel.Amount(monthsServed)
	}
	return comp
}

// ShouldTriggerCriminalDeportation evaluates whether a non-citizen criminal conviction triggers
// visa/PR revocation and post-sentence removal + re-entry ban.
func ShouldTriggerCriminalDeportation(pc PersonComponent, primaryCitISO3, resISO3, offenseClass string, sentenceMonths int) (bool, int) {
	if resISO3 == "" || HasCitizenship(pc, primaryCitISO3, resISO3) {
		return false, 0
	}
	switch offenseClass {
	case OffenseClassFelViolent, OffenseClassFelOrganized:
		return true, 10
	case OffenseClassFelProperty, OffenseClassFelWhiteCol:
		if sentenceMonths >= 6 {
			return true, 5
		}
		return false, 0
	default:
		if sentenceMonths >= 12 {
			return true, 5
		}
		return false, 0
	}
}

// DeportationHardshipAppealOdds returns immigration hardship relief odds against removal in pure log-odds space.
func DeportationHardshipAppealOdds(stayMonths int, hasCitizenFamily bool, ruleOfLaw float64) float64 {
	var factors []LogOddsFactor
	if stayMonths > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.residency_tenure", LogOddsDelta: clampApt(float64(min(stayMonths, 120))*0.010, 0, 1.20)})
	}
	factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.rule_of_law", LogOddsDelta: clampApt((ruleOfLaw-50.0)*0.015, -0.65, 0.70)})
	if hasCitizenFamily {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.family_ties", LogOddsDelta: 0.95})
	}
	return ComputeLogOddsProb(0.22, factors, 0.06, 0.75)
}

// WorkplaceHarassmentVariantForSector maps active sector/track to a role-tailored harassment variant key.
func WorkplaceHarassmentVariantForSector(sectorID, trackID string) string {
	sec := strings.ToLower(strings.TrimSpace(sectorID))
	trk := strings.ToLower(strings.TrimSpace(trackID))
	switch {
	case strings.Contains(trk, "military") || strings.Contains(sec, "defense"):
		return "military"
	case strings.Contains(sec, "health") || strings.Contains(trk, "doctor") || strings.Contains(trk, "nurse"):
		return "clinical"
	case strings.Contains(sec, "edu") || strings.Contains(trk, "academic") || strings.Contains(trk, "research"):
		return "academic"
	case strings.Contains(sec, "hosp") || strings.Contains(trk, "chef") || strings.Contains(trk, "service"):
		return "hospitality"
	case strings.Contains(sec, "constr") || strings.Contains(sec, "manuf") || strings.Contains(trk, "trade"):
		return "trades"
	default:
		return "corporate"
	}
}

// --- I4: Deep Migration Edge Cases & Civic Duties ---

// USEmploymentPRWaitYears computes US employment-based Green Card priority-date wait in years
// modeling IND/CHN EB-2/EB-3 per-country backlogs vs EB-1 / L-1A / spousal bypasses.
func USEmploymentPRWaitYears(birthCountryISO3, category string, hasPhDCitations, isMNCExec, hasUSCitizenSpouse bool) int {
	if hasUSCitizenSpouse {
		return 2
	}
	cat := strings.ToLower(strings.TrimSpace(category))
	if cat == "eb1" || hasPhDCitations || isMNCExec {
		return 2
	}
	iso := strings.ToUpper(strings.TrimSpace(birthCountryISO3))
	switch iso {
	case "IND":
		if cat == "eb3" {
			return 16
		}
		return 13 // EB-2 India backlog
	case "CHN":
		if cat == "eb3" {
			return 6
		}
		return 5 // EB-2 China backlog
	default:
		return 3 // Rest of World
	}
}

// GuestWorkerCorridorProfile describes sponsor-tied seasonal/kafala guest-worker terms.
type GuestWorkerCorridorProfile struct {
	Eligible              bool
	IsKafala              bool
	SponsorTransferReform bool
	DurationMonths        int
	RecruitmentDebtUSD    kernel.Amount
	FeeUSD                kernel.Amount
}

// GuestWorkerProfileForISO returns sponsor-tied guest-worker parameters for GCC kafala and seasonal ag corridors.
func GuestWorkerProfileForISO(iso3 string) GuestWorkerCorridorProfile {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "ARE", "QAT", "BHR":
		return GuestWorkerCorridorProfile{
			Eligible: true, IsKafala: true, SponsorTransferReform: true,
			DurationMonths: 24, RecruitmentDebtUSD: 280_000, FeeUSD: 45_000,
		}
	case "SAU", "KWT", "OMN":
		return GuestWorkerCorridorProfile{
			Eligible: true, IsKafala: true, SponsorTransferReform: false,
			DurationMonths: 24, RecruitmentDebtUSD: 320_000, FeeUSD: 40_000,
		}
	case "USA", "CAN", "AUS", "GBR", "DEU", "ESP", "ITA", "JPN", "KOR", "SGP":
		return GuestWorkerCorridorProfile{
			Eligible: true, IsKafala: false, SponsorTransferReform: true,
			DurationMonths: 12, RecruitmentDebtUSD: 95_000, FeeUSD: 25_000,
		}
	default:
		return GuestWorkerCorridorProfile{}
	}
}

// ComputeIrregularCrossingOdds evaluates undocumented border crossing success odds.
func ComputeIrregularCrossingOdds(targetRuleOfLaw float64, physique, willpower float64) LogOddsResult {
	base := 0.42
	factors := []LogOddsFactor{
		{LabelKey: "border_enforcement", LogOddsDelta: -0.014 * clampApt(targetRuleOfLaw-50, -25, 45)},
		{LabelKey: "physique", LogOddsDelta: 0.05 * (physique - 10)},
		{LabelKey: "willpower", LogOddsDelta: 0.04 * (willpower - 10)},
	}
	return ComputeLogOdds(base, factors, 0.12, 0.78)
}

// RegularizationEligibility evaluates country-specific amnesty / long-term residence / family-ties regularization.
func RegularizationEligibility(stayMonths int, hasCitizenFamily, hasCleanRecord bool, targetISO3 string) (bool, string, float64) {
	if !hasCleanRecord {
		return false, "criminal_bar", 0
	}
	iso := strings.ToUpper(strings.TrimSpace(targetISO3))
	if hasCitizenFamily && stayMonths >= 24 {
		return true, "family_ties", 0.78
	}
	// Arraigo / long-term residence amnesty pathways (ESP, PRT, ITA, FRA, GBR, USA registry, etc.)
	minMonths := 60
	switch iso {
	case "ESP", "PRT":
		minMonths = 36
	case "ITA", "FRA", "BRA", "ARG":
		minMonths = 48
	}
	if stayMonths >= minMonths {
		return true, "long_term_amnesty", 0.68
	}
	return false, "insufficient_stay", 0
}

// PRKDefectionSuccessOdds computes stage-by-stage North Korea (PRK) defection crossing odds in pure log-odds space.
func PRKDefectionSuccessOdds(stage int, willpower, physique, luck float64, hasBrokerFunds bool) float64 {
	var base float64
	switch stage {
	case 0: // Border crossing
		base = 0.56
	case 1: // Third-country transit
		base = 0.68
	default: // Consulate / arrival in KOR
		base = 0.84
	}
	var factors []LogOddsFactor
	if hasBrokerFunds {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.broker", LogOddsDelta: 0.55})
	}
	attrDelta := 0.05*(willpower-10) + 0.042*(physique-10) + 0.035*(luck-10)
	if attrDelta != 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.aptitude", LogOddsDelta: attrDelta})
	}
	return ComputeLogOddsProb(base, factors, 0.18, 0.94)
}
