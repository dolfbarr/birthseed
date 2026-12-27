package modern

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Canonical international mobility bloc identifiers.
const (
	BlocEUEEA       = "eu_eea"
	BlocCTAUKIE     = "cta_uk_ie"
	BlocTransTasman = "trans_tasman"
	BlocMercosur    = "mercosur"
	BlocEAEU        = "eaeu"
	BlocGCC         = "gcc"
	BlocECOWAS      = "ecowas"
)

var mobilityBlocOrder = []string{
	BlocEUEEA,
	BlocCTAUKIE,
	BlocTransTasman,
	BlocMercosur,
	BlocEAEU,
	BlocGCC,
	BlocECOWAS,
}

var mobilityBlocMembers = map[string]map[string]bool{
	BlocEUEEA: {
		"AUT": true, "BEL": true, "BGR": true, "HRV": true, "CYP": true,
		"CZE": true, "DNK": true, "EST": true, "FIN": true, "FRA": true,
		"DEU": true, "GRC": true, "HUN": true, "IRL": true, "ITA": true,
		"LVA": true, "LTU": true, "LUX": true, "MLT": true, "NLD": true,
		"POL": true, "PRT": true, "ROU": true, "SVK": true, "SVN": true,
		"ESP": true, "SWE": true,
		"NOR": true, "ISL": true, "LIE": true, "CHE": true,
	},
	BlocCTAUKIE: {
		"GBR": true, "IRL": true,
	},
	BlocTransTasman: {
		"AUS": true, "NZL": true,
	},
	BlocMercosur: {
		"ARG": true, "BRA": true, "PRY": true, "URY": true, "BOL": true,
		"CHL": true, "COL": true, "PER": true, "ECU": true,
	},
	BlocEAEU: {
		"RUS": true, "KAZ": true, "BLR": true, "ARM": true, "KGZ": true,
	},
	BlocGCC: {
		"ARE": true, "SAU": true, "QAT": true, "KWT": true, "OMN": true, "BHR": true,
	},
	BlocECOWAS: {
		"NGA": true, "GHA": true, "SEN": true, "CIV": true, "BEN": true,
		"BFA": true, "CPV": true, "GMB": true, "GIN": true, "LBR": true,
		"MLI": true, "NER": true, "SLE": true, "TGO": true,
	},
}

// CountryMobilityProfile defines immigration, naturalization, Golden Visa, and sponsorship rules for a country.
type CountryMobilityProfile struct {
	ISO3                      string
	MobilityBlocs             []string
	PassportTier              int // 1 (highest global access) .. 4 (most constrained)
	PRYears                   int
	NaturalizationYears       int
	DualCitizenshipAllowed    bool
	GoldenVisaMinUSD          kernel.Amount // USD minor units; 0 = no Investor/Golden Visa program
	GoldenVisaFeeUSD          kernel.Amount
	GoldenVisaAllowRealEstate bool
	SkilledVisaFeeUSD         kernel.Amount
	PRFeeUSD                  kernel.Amount
	NaturalizationFeeUSD      kernel.Amount
	SkilledSalaryFloorMult    float64
	WorkVisaGraceMonths       int
	HasWorkVisaLottery        bool
}

var dualCitizenshipDisallowed = map[string]bool{
	"JPN": true, "SGP": true, "CHN": true, "IND": true, "AUT": true,
	"NLD": true, "IDN": true, "MYS": true, "KAZ": true, "UZB": true,
	"SAU": true, "ARE": true, "QAT": true, "KWT": true, "OMN": true,
	"BHR": true, "PRK": true,
}

var tier1Passports = map[string]bool{
	"USA": true, "GBR": true, "CAN": true, "AUS": true, "NZL": true,
	"JPN": true, "KOR": true, "SGP": true, "HKG": true, "TWN": true,
	"ARE": true, "CHL": true, "BRA": true, "ARG": true, "MEX": true,
	"ISR": true, "MYS": true, "BRN": true, "URY": true, "CRI": true,
	"AND": true, "MCO": true, "SMR": true,
}

var tier2Passports = map[string]bool{
	"RUS": true, "TUR": true, "CHN": true, "THA": true, "SRB": true,
	"UKR": true, "COL": true, "PER": true, "ZAF": true, "KAZ": true,
	"BLR": true, "SAU": true, "QAT": true, "KWT": true, "OMN": true,
	"BHR": true, "GEO": true, "MNE": true, "ALB": true, "MKD": true,
	"BIH": true, "MDA": true, "PAN": true, "DOM": true, "MUS": true,
	"SYC": true, "BWA": true, "NAM": true, "IDN": true, "PHL": true,
	"IND": true, "PRI": true, "MAC": true,
}

var tier4Passports = map[string]bool{
	"AFG": true, "SYR": true, "YEM": true, "SOM": true, "SDN": true,
	"SSD": true, "LBY": true, "PRK": true, "MMR": true, "HTI": true,
	"IRQ": true, "PAK": true, "BGD": true, "NPL": true, "ETH": true,
	"NGA": true, "COD": true, "TCD": true, "MLI": true, "BFA": true,
	"NER": true, "PSE": true,
}

// strictTouristVisaRequiredISOs enumerates destinations requiring advance tourist visas / e-visas
// even for Tier-1/2 passports (unless the traveler holds local citizenship or shares a mobility bloc).
var strictTouristVisaRequiredISOs = map[string]bool{
	"AFG": true, "IRN": true, "RUS": true, "CHN": true, "NGA": true,
	"SYR": true, "YEM": true, "ERI": true, "TKM": true, "LBY": true,
	"SDN": true, "SSD": true, "COD": true, "CAF": true, "DZA": true,
	"CUB": true, "VEN": true, "PAK": true, "MMR": true, "BLR": true,
	"BGD": true, "TCD": true, "NER": true, "MLI": true, "BFA": true,
	"SOM": true, "COG": true, "GNQ": true, "CMR": true, "GAB": true,
	"AGO": true, "ETH": true, "LBR": true, "SLE": true, "GIN": true,
	"GHA": true, "CIV": true, "BEN": true, "TGO": true, "BDI": true,
	"RWA": true, "UGA": true, "TZA": true, "KEN": true, "MRT": true,
	"AZE": true, "UZB": true, "SAU": true, "KWT": true, "IRQ": true,
	"LBN": true,
}

type goldenVisaSpec struct {
	minUSD          kernel.Amount
	feeUSD          kernel.Amount
	allowRealEstate bool
	instantPR       bool
}

var goldenVisaSpecs = map[string]goldenVisaSpec{
	// ESP explicitly abolished its Golden Visa under Organic Law 1/2025 (April 2025).
	"ESP": {minUSD: 0, feeUSD: 0, allowRealEstate: false},
	"PRT": {minUSD: 55_000_000, feeUSD: 600_000, allowRealEstate: false},
	"GRC": {minUSD: 44_000_000, feeUSD: 250_000, allowRealEstate: true},
	"ARE": {minUSD: 54_500_000, feeUSD: 120_000, allowRealEstate: true},
	"MLT": {minUSD: 52_000_000, feeUSD: 1_000_000, allowRealEstate: true, instantPR: true},
	"USA": {minUSD: 80_000_000, feeUSD: 375_000, allowRealEstate: false, instantPR: true},
	"SGP": {minUSD: 750_000_000, feeUSD: 700_000, allowRealEstate: false, instantPR: true},
	"ITA": {minUSD: 27_500_000, feeUSD: 200_000, allowRealEstate: false},
	"HUN": {minUSD: 27_500_000, feeUSD: 180_000, allowRealEstate: true},
	"CYP": {minUSD: 33_000_000, feeUSD: 200_000, allowRealEstate: true, instantPR: true},
	"TUR": {minUSD: 40_000_000, feeUSD: 150_000, allowRealEstate: true},
	"PAN": {minUSD: 30_000_000, feeUSD: 150_000, allowRealEstate: true, instantPR: true},
	"CRI": {minUSD: 15_000_000, feeUSD: 100_000, allowRealEstate: true},
	"MYS": {minUSD: 25_000_000, feeUSD: 150_000, allowRealEstate: true},
	"THA": {minUSD: 30_000_000, feeUSD: 150_000, allowRealEstate: false},
	"NZL": {minUSD: 300_000_000, feeUSD: 500_000, allowRealEstate: false},
	"CHE": {minUSD: 100_000_000, feeUSD: 400_000, allowRealEstate: false},
}

// CountryMobilityProfileForISO returns deterministic international mobility, visa, PR, and naturalization parameters.
func CountryMobilityProfileForISO(iso3 string, gdpPerCapitaUSD float64) CountryMobilityProfile {
	upper := strings.ToUpper(strings.TrimSpace(iso3))
	var blocs []string
	for _, b := range mobilityBlocOrder {
		if mobilityBlocMembers[b][upper] {
			blocs = append(blocs, b)
		}
	}

	passportTier := 3
	switch {
	case slices.Contains(blocs, BlocEUEEA) || tier1Passports[upper]:
		passportTier = 1
	case tier2Passports[upper]:
		passportTier = 2
	case tier4Passports[upper]:
		passportTier = 4
	case gdpPerCapitaUSD >= 22_000:
		passportTier = 1
	case gdpPerCapitaUSD >= 8_000:
		passportTier = 2
	case gdpPerCapitaUSD > 0 && gdpPerCapitaUSD < 2_500:
		passportTier = 4
	}

	prYears := 5
	natYears := 5
	skilledFeeUSD := kernel.Amount(15_000)
	if gdpPerCapitaUSD > 0 && gdpPerCapitaUSD < 8_000 {
		skilledFeeUSD = 7_500
	}
	prFeeUSD := kernel.Amount(45_000)
	natFeeUSD := kernel.Amount(50_000)
	if gdpPerCapitaUSD > 0 && gdpPerCapitaUSD < 10_000 {
		prFeeUSD = 15_000
		natFeeUSD = 20_000
	}
	graceMo := 3

	// Top-60 curated statutory mobility profiles (v2.4.0 D5): exact empirical PR/naturalization residency
	// years, statutory filing fees (USD cents), and job-loss grace periods.
	if rule, ok := curatedMobilityTop60[upper]; ok {
		if rule.prYears > 0 {
			prYears = rule.prYears
		}
		if rule.natYears > 0 {
			natYears = rule.natYears
		}
		if rule.skilledFeeUSD > 0 {
			skilledFeeUSD = rule.skilledFeeUSD
		}
		if rule.prFeeUSD > 0 {
			prFeeUSD = rule.prFeeUSD
		}
		if rule.natFeeUSD > 0 {
			natFeeUSD = rule.natFeeUSD
		}
		if rule.graceMo > 0 {
			graceMo = rule.graceMo
		}
	}

	floorMult := 1.15
	switch {
	case slices.Contains(blocs, BlocEUEEA):
		floorMult = 1.40
	case upper == "USA" || upper == "CHE":
		floorMult = 1.35
	case upper == "GBR" || upper == "SGP" || upper == "AUS":
		floorMult = 1.25
	}

	gv := goldenVisaSpecs[upper]
	return CountryMobilityProfile{
		ISO3:                      upper,
		MobilityBlocs:             blocs,
		PassportTier:              passportTier,
		PRYears:                   prYears,
		NaturalizationYears:       natYears,
		DualCitizenshipAllowed:    !dualCitizenshipDisallowed[upper],
		GoldenVisaMinUSD:          gv.minUSD,
		GoldenVisaFeeUSD:          gv.feeUSD,
		GoldenVisaAllowRealEstate: gv.allowRealEstate,
		SkilledVisaFeeUSD:         skilledFeeUSD,
		PRFeeUSD:                  prFeeUSD,
		NaturalizationFeeUSD:      natFeeUSD,
		SkilledSalaryFloorMult:    floorMult,
		WorkVisaGraceMonths:       graceMo,
		HasWorkVisaLottery:        upper == "USA",
	}
}

// GoldenVisaGrantsInstantPR reports whether an investor visa grants immediate Permanent Residency (e.g., MLT, USA EB-5, SGP GIP).
func GoldenVisaGrantsInstantPR(iso3 string) bool {
	upper := strings.ToUpper(strings.TrimSpace(iso3))
	return goldenVisaSpecs[upper].instantPR
}

// EffectiveCitizenships returns a deduplicated deterministic list of ISO3 citizenships for pc.
func EffectiveCitizenships(pc PersonComponent, primaryISO3 string) []string {
	seen := make(map[string]bool, len(pc.CitizenshipISO3s)+1)
	var out []string
	add := func(iso string) {
		u := strings.ToUpper(strings.TrimSpace(iso))
		if u != "" && !seen[u] {
			seen[u] = true
			out = append(out, u)
		}
	}
	for _, c := range pc.CitizenshipISO3s {
		add(c)
	}
	add(primaryISO3)
	if len(out) > 1 {
		rest := out[1:]
		slices.Sort(rest)
	}
	return out
}

// HasCitizenship reports whether the person holds citizenship in targetISO3.
func HasCitizenship(pc PersonComponent, primaryISO3, targetISO3 string) bool {
	target := strings.TrimSpace(targetISO3)
	if target == "" {
		return false
	}
	if p := strings.TrimSpace(primaryISO3); p != "" && strings.EqualFold(p, target) {
		return true
	}
	for _, c := range pc.CitizenshipISO3s {
		if strings.EqualFold(strings.TrimSpace(c), target) {
			return true
		}
	}
	return false
}

// SharesMobilityBloc checks whether any of the actor's citizenships shares a bilateral/regional mobility bloc with targetISO3.
func SharesMobilityBloc(citizenships []string, targetISO3 string) (bool, string) {
	target := strings.ToUpper(strings.TrimSpace(targetISO3))
	if target == "" || len(citizenships) == 0 {
		return false, ""
	}
	for _, b := range mobilityBlocOrder {
		members := mobilityBlocMembers[b]
		if !members[target] {
			continue
		}
		for _, cit := range citizenships {
			if members[cit] || members[strings.ToUpper(strings.TrimSpace(cit))] {
				return true, b
			}
		}
	}
	return false, ""
}

// schengenAreaISOs lists the 29 Schengen Area countries granting 90-day visa-free entry
// to EU Regulation 2018/1806 Annex II passports (SA-58: e.g. Ukraine -> Germany).
var schengenAreaISOs = map[string]bool{
	"AUT": true, "BEL": true, "BGR": true, "CHE": true, "CZE": true,
	"DEU": true, "DNK": true, "ESP": true, "EST": true, "FIN": true,
	"FRA": true, "GRC": true, "HRV": true, "HUN": true, "ISL": true,
	"ITA": true, "LIE": true, "LTU": true, "LUX": true, "LVA": true,
	"MLT": true, "NLD": true, "NOR": true, "POL": true, "PRT": true,
	"ROU": true, "SVK": true, "SVN": true, "SWE": true,
}

// schengenVisaExemptPassports lists non-EEA Tier-2/3 passports exempt from short-stay
// Schengen visas under EU Regulation 2018/1806 Annex II (biometric passports).
var schengenVisaExemptPassports = map[string]bool{
	"ALB": true, "ARE": true, "ARG": true, "BHS": true, "BIH": true,
	"BRA": true, "BRB": true, "CHL": true, "COL": true, "CRI": true,
	"GEO": true, "GTM": true, "HKG": true, "HND": true, "ISR": true,
	"MAC": true, "MDA": true, "MEX": true, "MKD": true, "MNE": true,
	"MUS": true, "MYS": true, "NIC": true, "PAN": true, "PER": true,
	"PRY": true, "SLV": true, "SRB": true, "SYC": true, "TWN": true,
	"UKR": true, "URY": true, "VEN": true,
}

// RequiresTouristVisa reports whether any passport held by the traveler grants short-stay
// visa-free entry into targetISO3 (returning e-visa/tourist fee USD when a visa is needed,
// or blocked=true for sanctioned/empty destinations like PRK).
func RequiresTouristVisa(passports []string, targetISO3 string, targetGDP float64) (needsVisa bool, feeUSD kernel.Amount, blocked bool) {
	target := strings.ToUpper(strings.TrimSpace(targetISO3))
	if target == "" || target == "PRK" {
		return false, 0, true
	}
	for _, p := range passports {
		if strings.EqualFold(strings.TrimSpace(p), target) {
			return false, 0, false
		}
	}
	if sameBloc, _ := SharesMobilityBloc(passports, target); sameBloc {
		return false, 0, false
	}
	if schengenAreaISOs[target] {
		for _, p := range passports {
			if schengenVisaExemptPassports[strings.ToUpper(strings.TrimSpace(p))] {
				return false, 0, false
			}
		}
	}

	bestTier := 4
	if len(passports) == 0 {
		bestTier = 3
	}
	for _, p := range passports {
		u := strings.ToUpper(strings.TrimSpace(p))
		if u == "" {
			continue
		}
		// Use high GDP baseline only as neutral tiebreaker; explicit tier maps govern most ISO3s.
		tier := CountryMobilityProfileForISO(u, 25_000).PassportTier
		if tier < bestTier {
			bestTier = tier
		}
	}

	tgtTier := CountryMobilityProfileForISO(target, targetGDP).PassportTier
	switch {
	case bestTier <= 1:
		if strictTouristVisaRequiredISOs[target] {
			return true, 6_000, false
		}
		return false, 0, false
	case bestTier == 2:
		if tgtTier <= 1 {
			return true, 8_000, false
		}
		if strictTouristVisaRequiredISOs[target] {
			return true, 6_000, false
		}
		return false, 0, false
	default:
		if tgtTier <= 2 {
			return true, 14_000, false
		}
		return true, 4_000, false
	}
}

// FindActiveVisa returns the highest-privilege non-expired active VisaRecord for targetISO3, or nil.
func FindActiveVisa(visas []VisaRecord, targetISO3 string, curTick kernel.Tick) *VisaRecord {
	target := strings.ToUpper(strings.TrimSpace(targetISO3))
	if target == "" {
		return nil
	}
	rank := func(kind string) int {
		switch kind {
		case VisaCitizen:
			return 100
		case VisaPermanentRes, VisaAncestryRepatriation:
			return 90
		case VisaSpouseFamily:
			return 80
		case VisaInvestor:
			return 75
		case VisaAsylum:
			return 70
		case VisaSkilledWork, VisaICT:
			return 65
		case VisaPostStudyWork:
			return 60
		case VisaDigitalNomad:
			return 50
		case VisaWorkingHoliday:
			return 45
		case VisaStudent:
			return 40
		case VisaShortStay:
			return 20
		default:
			return 10
		}
	}
	var best *VisaRecord
	bestRank := -1
	for i := range visas {
		v := visas[i]
		if !strings.EqualFold(v.CountryISO3, target) {
			continue
		}
		if v.ExpiresAtTick > 0 && curTick >= v.ExpiresAtTick {
			continue
		}
		r := rank(v.Kind)
		if r > bestRank {
			cp := v
			best = &cp
			bestRank = r
		}
	}
	return best
}

// EvaluateEntryAuthorization evaluates whether an actor may legally enter and reside in targetISO3 on curTick.
func EvaluateEntryAuthorization(
	pc PersonComponent,
	primaryCitISO3 string,
	curResISO3 string,
	targetISO3 string,
	targetSanctionRisk float64,
	curTick kernel.Tick,
) (status string, activeVisa *VisaRecord, blocName string) {
	target := strings.ToUpper(strings.TrimSpace(targetISO3))
	curRes := strings.ToUpper(strings.TrimSpace(curResISO3))
	if target != "" && target == curRes {
		return VisaStatusDomestic, FindActiveVisa(pc.ActiveVisas, target, curTick), ""
	}
	if HasCitizenship(pc, primaryCitISO3, target) {
		return VisaStatusFreeMove, nil, VisaCitizen
	}
	if target == "PRK" || (pc.VisaBanUntil != nil && pc.VisaBanUntil[target] > curTick) {
		return VisaStatusSanctioned, nil, ""
	}
	av := FindActiveVisa(pc.ActiveVisas, target, curTick)
	if av != nil && (av.Kind == VisaPermanentRes || av.Kind == VisaAncestryRepatriation) {
		return VisaStatusFreeMove, av, av.Kind
	}
	cits := EffectiveCitizenships(pc, primaryCitISO3)
	if okBloc, bName := SharesMobilityBloc(cits, target); okBloc {
		return VisaStatusFreeMove, av, bName
	}
	if av != nil {
		return VisaStatusActiveVisa, av, ""
	}
	if targetSanctionRisk >= 0.85 {
		return VisaStatusSanctioned, nil, ""
	}
	return VisaStatusVisaRequired, nil, ""
}

// CanWorkLocally checks whether the actor has legal work authorization for a domestic/onsite firm in targetISO3.
func CanWorkLocally(
	pc PersonComponent,
	primaryCitISO3 string,
	targetISO3 string,
	firmID kernel.EntityID,
	firmSponsorshipTier int,
	curTick kernel.Tick,
) (bool, string) {
	target := strings.ToUpper(strings.TrimSpace(targetISO3))
	if pc.IrregularOverstayISO3 != "" && strings.EqualFold(pc.IrregularOverstayISO3, target) {
		return false, "irregular overstay status prohibits formal local employment"
	}
	if HasCitizenship(pc, primaryCitISO3, target) {
		return true, ""
	}
	cits := EffectiveCitizenships(pc, primaryCitISO3)
	if okBloc, _ := SharesMobilityBloc(cits, target); okBloc {
		return true, ""
	}
	av := FindActiveVisa(pc.ActiveVisas, target, curTick)
	if av == nil {
		return false, "requires local work authorization or visa"
	}
	if av.PendingAdjudication {
		return false, "employment blocked while asylum claim is under adjudication"
	}
	switch av.WorkRight {
	case WorkRightFull, WorkRightPartTime, WorkRightSeasonal:
		return true, ""
	case WorkRightEmployerBound:
		if firmID != 0 && (av.SponsorFirmID == firmID || firmSponsorshipTier >= 1) {
			return true, ""
		}
		if av.SponsorFirmID == 0 && firmSponsorshipTier >= 1 {
			return true, ""
		}
		return false, "visa is employer-bound and firm does not sponsor visa transfers"
	case WorkRightRemoteOnly:
		return false, "digital nomad / remote-only permit prohibits local domestic employment"
	default:
		return false, "active permit does not grant local work authorization"
	}
}

// IsSponsorshipEligibleFirm determines VisaSponsorshipTier (0=domestic only, 1=skilled sponsorship eligible).
func IsSponsorshipEligibleFirm(sectorID string, headcount int, playerOwned bool) int {
	if playerOwned {
		if headcount >= 25 {
			return 1
		}
		return 0
	}
	switch sectorID {
	case "tech", "finance", "energy", "healthcare":
		return 1
	default:
		if headcount >= 120 {
			return 1
		}
		return 0
	}
}

// SkilledVisaOddsInput parameterizes skilled work sponsorship approval odds calculation.
type SkilledVisaOddsInput struct {
	TargetISO3       string
	PassportTier     int
	QualTier         int     // 0=unqualified, 1=Rung 2+ or Voc/BS, 2=Masters/Prof, 3=PhD or Rung 4+
	HostLangFluency  float64 // 0..100
	EnglishFluency   float64
	HasLocalDegree   bool
	Rep              float64
	PeakRung         int
	LegalStatus      string
	ComplianceRisk   float64
	SanctionRisk     float64
	VisaCrimStrict   string
	CriminalRecord   []ConvictionRecord
	NowTick          kernel.Tick
	SectorID         string
	TrackID          string
	PassportBoost    bool
	HasPostStudyWork bool
}

// ComputeSkilledWorkVisaOdds computes calibrated consular + lottery odds using ComputeLogOdds.
func ComputeSkilledWorkVisaOdds(in SkilledVisaOddsInput) LogOddsResult {
	baseRate := 0.85
	var factors []LogOddsFactor

	switch in.PassportTier {
	case 1:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.passport_tier", LogOddsDelta: 0.45})
	case 2:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.passport_tier", LogOddsDelta: 0.05})
	case 3:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.passport_tier", LogOddsDelta: -0.35})
	case 4:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.passport_tier", LogOddsDelta: -0.80})
	}

	if in.QualTier >= 3 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.residency_tenure", LogOddsDelta: 0.40})
	} else if in.QualTier == 2 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.residency_tenure", LogOddsDelta: 0.20})
	}

	if in.HasLocalDegree {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.local_degree", LogOddsDelta: 0.35})
	}

	if in.HostLangFluency >= 60 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lang_fluency", LogOddsDelta: 0.25})
	} else if CountryLanguageProfileForISO(in.TargetISO3).EnglishTier == EnglishTierHigh && in.EnglishFluency >= 70 &&
		(in.SectorID == "tech" || in.SectorID == "finance") {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lang_fluency", LogOddsDelta: 0.10})
	} else if in.HostLangFluency < 40 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lang_barrier", LogOddsDelta: -0.45})
	}

	// US H-1B cap-subject lottery vs O-1 / cap-exempt research exception.
	if strings.EqualFold(in.TargetISO3, "USA") {
		if in.Rep >= 65 && in.PeakRung >= 4 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.o1_extraordinary", LogOddsDelta: 0.35})
		} else if in.TrackID != "science" && in.SectorID != "science" {
			lotteryDelta := -2.10
			if in.HasLocalDegree {
				lotteryDelta = -1.65 // US Master's/PhD cap boost
			}
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.us_h1b_lottery", LogOddsDelta: lotteryDelta})
		}
	}

	if in.LegalStatus != "" && in.LegalStatus != LegalStatusClean {
		pen := -0.90
		if in.VisaCrimStrict == VisaCrimStrict {
			pen = -1.80
		}
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.criminal_strict", LogOddsDelta: pen})
	} else if in.ComplianceRisk >= 50 && in.VisaCrimStrict == VisaCrimStrict {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.criminal_strict", LogOddsDelta: -0.60})
	}
	if len(in.CriminalRecord) > 0 {
		if _, recDelta := EvaluateCriminalVisaImpact(in.CriminalRecord, in.VisaCrimStrict, in.NowTick); recDelta < 0 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.criminal_record", LogOddsDelta: recDelta})
		}
	}

	if in.SanctionRisk > 0.20 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.origin_crisis", LogOddsDelta: -in.SanctionRisk * 1.4})
	}
	if in.PassportBoost {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.earned_traits", LogOddsDelta: 0.20})
	}
	if in.HasPostStudyWork {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.psw_bridge", LogOddsDelta: 0.25})
	}

	return ComputeLogOdds(baseRate, factors, 0.08, 0.97)
}

// ComputeInvestorVisaOdds computes Golden / Investor Visa approval odds.
func ComputeInvestorVisaOdds(legalStatus string, complianceRisk float64, visaCrimStrict string) LogOddsResult {
	var factors []LogOddsFactor
	if legalStatus != "" && legalStatus != LegalStatusClean {
		pen := -1.20
		if visaCrimStrict == VisaCrimStrict {
			pen = -2.20
		}
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.criminal_strict", LogOddsDelta: pen})
	} else if complianceRisk >= 35 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.criminal_strict", LogOddsDelta: -0.75})
	}
	return ComputeLogOdds(0.96, factors, 0.15, 0.99)
}

// ComputePermanentResidencyOdds computes Permanent Residency grant probability after statutory residency tenure.
func ComputePermanentResidencyOdds(stayMonths, reqMonths int, hostLangFluency float64, employed bool, legalStatus string) LogOddsResult {
	var factors []LogOddsFactor
	if reqMonths > 0 && stayMonths > reqMonths {
		extraYrs := float64(stayMonths-reqMonths) / 12.0
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.residency_tenure", LogOddsDelta: clampApt(extraYrs*0.25, 0, 0.80)})
	}
	if hostLangFluency >= 60 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lang_fluency", LogOddsDelta: 0.45})
	} else if hostLangFluency < 40 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lang_barrier", LogOddsDelta: -0.45})
	}
	if employed {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.experience", LogOddsDelta: 0.35})
	}
	if legalStatus != "" && legalStatus != LegalStatusClean {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.criminal_strict", LogOddsDelta: -1.60})
	}
	return ComputeLogOdds(0.88, factors, 0.25, 0.98)
}

// ComputeNaturalizationOdds computes citizenship naturalization probability (B1 >= 50 gate enforced in Plan).
func ComputeNaturalizationOdds(stayMonths, reqMonths int, hostLangFluency float64, legalStatus string) LogOddsResult {
	return ComputeNaturalizationOddsForISO("", stayMonths, reqMonths, hostLangFluency, legalStatus)
}

// ComputeNaturalizationOddsForISO computes destination-stratified naturalization odds in pure log-odds space
// (GLOBALCIT / OECD: civic open regimes ~90%, CHE municipal ~78%, closed Gulf/CHN <1%).
func ComputeNaturalizationOddsForISO(destISO3 string, stayMonths, reqMonths int, hostLangFluency float64, legalStatus string) LogOddsResult {
	base := 0.90
	minP, maxP := 0.30, 0.99
	switch strings.ToUpper(strings.TrimSpace(destISO3)) {
	case "ARE", "SAU", "QAT", "KWT", "OMN", "BHR":
		base = 0.008
		minP, maxP = 0.002, 0.08
	case "CHN":
		base = 0.005
		minP, maxP = 0.001, 0.05
	case "CHE":
		base = 0.78
		minP, maxP = 0.20, 0.95
	case "JPN", "KOR", "SGP":
		base = 0.85
		minP, maxP = 0.20, 0.97
	}
	var factors []LogOddsFactor
	if reqMonths > 0 && stayMonths > reqMonths {
		extraYrs := float64(stayMonths-reqMonths) / 12.0
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.residency_tenure", LogOddsDelta: clampApt(extraYrs*0.30, 0, 0.90)})
	}
	if hostLangFluency >= 75 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lang_fluency", LogOddsDelta: 0.65})
	} else if hostLangFluency >= 50 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lang_fluency", LogOddsDelta: 0.25})
	}
	if legalStatus != "" && legalStatus != LegalStatusClean {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.criminal_strict", LogOddsDelta: -1.80})
	}
	return ComputeLogOdds(base, factors, minP, maxP)
}

// ComputeAsylumRecognitionOdds computes UNHCR/EUAA-calibrated humanitarian recognition odds strictly independent of wealth/edu.
func ComputeAsylumRecognitionOdds(originStability, originSanctionRisk float64, sogiescEligible bool, sogiescBoost float64) LogOddsResult {
	return ComputeAsylumRecognitionOddsWithTPS(originStability, originSanctionRisk, sogiescEligible, false, sogiescBoost)
}

// ComputeAsylumRecognitionOddsWithTPS extends humanitarian asylum odds with an additive Climate TPS factor.
func ComputeAsylumRecognitionOddsWithTPS(originStability, originSanctionRisk float64, sogiescEligible, climateTPS bool, sogiescBoost float64) LogOddsResult {
	return ComputeAsylumRecognitionOddsForDest("", originStability, originSanctionRisk, sogiescEligible, climateTPS, sogiescBoost)
}

// ComputeAsylumRecognitionOddsForDest computes origin × destination asylum recognition odds (UNHCR/EUAA:
// JPN <2%, HUN/CYP low, DEU/CAN/USA/SWE ~45-58%).
func ComputeAsylumRecognitionOddsForDest(destISO3 string, originStability, originSanctionRisk float64, sogiescEligible, climateTPS bool, sogiescBoost float64) LogOddsResult {
	base := 0.28
	minP, maxP := 0.03, 0.90
	var factors []LogOddsFactor
	switch strings.ToUpper(strings.TrimSpace(destISO3)) {
	case "JPN", "KOR":
		base = 0.025
		minP, maxP = 0.005, 0.35
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.asylum_dest_tier", LogOddsDelta: -0.60})
	case "HUN", "CYP", "POL":
		base = 0.12
		minP, maxP = 0.015, 0.65
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.asylum_dest_tier", LogOddsDelta: -0.40})
	case "CAN", "DEU", "SWE", "NOR", "CHE", "USA", "FRA", "GBR", "AUS":
		base = 0.42
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.asylum_dest_tier", LogOddsDelta: 0.35})
	}
	crisisDelta := 0.0
	if originStability < 35 {
		crisisDelta = (35.0 - originStability) * 0.14
	}
	if originSanctionRisk >= 0.70 {
		crisisDelta += (originSanctionRisk - 0.50) * 2.40
	}
	if crisisDelta > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.origin_crisis", LogOddsDelta: crisisDelta})
	}
	if sogiescEligible && sogiescBoost > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.sogiesc_persecution", LogOddsDelta: sogiescBoost})
	}
	if climateTPS {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.climate_tps", LogOddsDelta: 1.05})
	}
	return ComputeLogOdds(base, factors, minP, maxP)
}

// ComputeAsylumAppealOdds computes counsel- and destination-conditioned asylum appeal overturn odds (TRAC/EUAA).
func ComputeAsylumAppealOdds(destISO3 string, hasLegalCounsel bool) float64 {
	base := 0.16
	switch strings.ToUpper(strings.TrimSpace(destISO3)) {
	case "JPN", "KOR":
		base = 0.03
	case "CAN", "DEU", "USA", "GBR", "FRA", "SWE":
		base = 0.22
	}
	var factors []LogOddsFactor
	if hasLegalCounsel {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.retainer", LogOddsDelta: 0.95})
	}
	return ComputeLogOddsProb(base, factors, 0.01, 0.65)
}

// EligibleForAsylumPathway determines whether origin crisis or v0.13.1 SOGIESC persecution unlocks humanitarian asylum.
func EligibleForAsylumPathway(
	originISO3, originCityDefID string,
	originStability, originSanctionRisk float64,
	pc PersonComponent,
) (eligible bool, sogiescEligible bool, sogiescBoost float64) {
	el, sog, _, boost := EligibleForAsylumPathwayAtTick(originISO3, originCityDefID, originStability, originSanctionRisk, pc, 0)
	return el, sog, boost
}

// EligibleForAsylumPathwayAtTick determines humanitarian asylum eligibility including active Climate TPS windows.
func EligibleForAsylumPathwayAtTick(
	originISO3, originCityDefID string,
	originStability, originSanctionRisk float64,
	pc PersonComponent,
	curTick kernel.Tick,
) (eligible bool, sogiescEligible bool, climateTPS bool, sogiescBoost float64) {
	crisis := originStability < 35.0 || originSanctionRisk >= 0.70
	sogiescEligible, sogiescBoost = EligibleForSOGIESCAsylum(
		originISO3, originCityDefID, pc.BiologicalSex, pc.GenderIdentity, pc.RomanticOrientation, pc.DocumentedStatePersecution,
	)
	if curTick > 0 && pc.ClimateTPSUntilTick > curTick && (pc.ClimateTPSOriginISO3 == "" || strings.EqualFold(pc.ClimateTPSOriginISO3, originISO3)) {
		climateTPS = true
	}
	return crisis || sogiescEligible || climateTPS, sogiescEligible, climateTPS, sogiescBoost
}

// SortVisaRecords deterministically orders active visas by CountryISO3 then Kind.
func SortVisaRecords(visas []VisaRecord) {
	slices.SortFunc(visas, func(a, b VisaRecord) int {
		if n := cmp.Compare(a.CountryISO3, b.CountryISO3); n != 0 {
			return n
		}
		return cmp.Compare(a.Kind, b.Kind)
	})
}

// UpsertVisaRecord inserts or updates a matching (CountryISO3, Kind) visa record cleanly in sorted order.
func UpsertVisaRecord(pc *PersonComponent, v VisaRecord) {
	if pc == nil {
		return
	}
	v.CountryISO3 = strings.ToUpper(strings.TrimSpace(v.CountryISO3))
	for i := range pc.ActiveVisas {
		if pc.ActiveVisas[i].CountryISO3 == v.CountryISO3 && pc.ActiveVisas[i].Kind == v.Kind {
			pc.ActiveVisas[i] = v
			SortVisaRecords(pc.ActiveVisas)
			return
		}
	}
	pc.ActiveVisas = append(pc.ActiveVisas, v)
	SortVisaRecords(pc.ActiveVisas)
}

// RemoveVisaRecord removes the matching (CountryISO3, Kind) visa record (or all visas for iso3 if kind == "").
func RemoveVisaRecord(pc *PersonComponent, iso3, kind string) {
	if pc == nil {
		return
	}
	target := strings.ToUpper(strings.TrimSpace(iso3))
	kept := pc.ActiveVisas[:0]
	for _, v := range pc.ActiveVisas {
		if v.CountryISO3 == target && (kind == "" || v.Kind == kind) {
			continue
		}
		kept = append(kept, v)
	}
	pc.ActiveVisas = kept
}

// UpsertPresenceWindow pushes iso3 into the trailing 12-tick PresenceWindow ring buffer.
func UpsertPresenceWindow(pc *PersonComponent, iso3 string) {
	if pc == nil || iso3 == "" {
		return
	}
	norm := iso3
	if len(iso3) != 3 || iso3[0] < 'A' || iso3[0] > 'Z' || iso3[1] < 'A' || iso3[1] > 'Z' || iso3[2] < 'A' || iso3[2] > 'Z' {
		norm = strings.ToUpper(strings.TrimSpace(iso3))
		if norm == "" {
			return
		}
	}
	n := len(pc.PresenceWindow)
	if n < 12 {
		pc.PresenceWindow = append(pc.PresenceWindow, norm)
		return
	}
	if n == 12 {
		copy(pc.PresenceWindow, pc.PresenceWindow[1:])
		pc.PresenceWindow[11] = norm
		return
	}
	copy(pc.PresenceWindow, pc.PresenceWindow[n-11:])
	pc.PresenceWindow[11] = norm
	pc.PresenceWindow = pc.PresenceWindow[:12]
}

// RecordRecentMove appends tick and prunes move records older than 24 ticks.
func RecordRecentMove(pc *PersonComponent, tick kernel.Tick) {
	if pc == nil {
		return
	}
	var kept []kernel.Tick
	for _, t := range pc.RecentMoveTicks {
		if tick <= t+24 {
			kept = append(kept, t)
		}
	}
	kept = append(kept, tick)
	pc.RecentMoveTicks = kept
}

// USDToLocalRounded converts USD minor units to local minor units using FX rate >= 0.0001.
func USDToLocalRounded(usdMinor kernel.Amount, fxRate float64) kernel.Amount {
	if usdMinor <= 0 {
		return 0
	}
	if fxRate <= 0 {
		fxRate = 1.0
	}
	v := kernel.Amount(math.Round(float64(usdMinor) * fxRate))
	if v < 100 {
		v = 100
	}
	return v
}
