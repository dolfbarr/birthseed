package modern

import (
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Canonical v5.0.0 constants for work schedules, health coverage, student loan plans,
// hukou stratum, underground study channels, public housing queues, and national regimes.
const (
	StratumCHNHukouRural = "hukou_rural"
	StratumCHNHukouUrban = "hukou_urban"

	HealthCoverageEmployer       = "employer"
	HealthCoverageCOBRA          = "cobra"
	HealthCoverageACAMarketplace = "aca_marketplace"
	HealthCoverageUninsured      = "uninsured"

	StudentLoanPlanStandard = "standard"
	StudentLoanPlanIDR10Pct = "idr_10pct"
	StudentLoanPlanPSLF     = "pslf_public"
	PSLFMonthsRequired      = 120

	UndergroundChannelHomeCircle           = "home_circle"
	UndergroundChannelRadioOnline          = "radio_online"
	UndergroundChannelForeignCorrespondenc = "foreign_correspondence"

	PublicHousingSGPBTO    = "sgp_hdb_bto"
	PublicHousingEUSocial  = "eu_social_housing"
	PublicHousingStudentCo = "student_coop"

	RegimeSGPBTO        = "sgp_hdb_bto"
	RegimeKORJeonse     = "kor_jeonse"
	RegimeCHNPresale    = "chn_presale_escrow"
	RegimeLBNLollar     = "lbn_lollar_freeze"
	RegimeHRVSeasonal   = "hrv_str_seasonal_eviction"
	RegimeZAFEskom      = "zaf_eskom_loadshedding"
	RegimeINDHUFCoparc  = "ind_huf_coparcenary"
	FMLAMaxMonthsPerYr  = 3
	COBRAMaxWindowMonth = 18
)

// SupportedRetailFXCurrencies lists all 7 retail FX currencies supported in v5.0.0.
var SupportedRetailFXCurrencies = []kernel.ResourceID{
	"usd", "eur", "chf", "gbp", "jpy", "sgd", "cny",
}

// IsSupportedRetailFXCurrency reports whether ccy is one of the 7 v5.0.0 retail FX currencies.
func IsSupportedRetailFXCurrency(ccy kernel.ResourceID) bool {
	norm := kernel.ResourceID(strings.ToLower(strings.TrimSpace(string(ccy))))
	return slices.Contains(SupportedRetailFXCurrencies, norm)
}

// =============================================================================
// 1. 6-Axis Structural Bias Context Builder (ADR-0008)
// =============================================================================

// BuildBiasContext constructs a deterministic, read-only BiasContextInput from live entity state.
func BuildBiasContext(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	actor *kernel.Entity,
	pc PersonComponent,
	city CityComponent,
	cc CountryComponent,
	sectorID string,
	rung int,
	isMNC bool,
	contentFilter string,
	leaveOutFrightening bool,
) BiasContextInput {
	cosmo := 0.35
	switch strings.ToLower(strings.TrimSpace(city.SettlementTier)) {
	case SettlementMetro:
		cosmo = 0.80
	case SettlementUrban:
		cosmo = 0.55
	case SettlementPeriUrban:
		cosmo = 0.30
	case SettlementRural:
		cosmo = 0.12
	default:
		if city.Population >= 3_000_000 {
			cosmo = 0.80
		} else if city.Population >= 500_000 {
			cosmo = 0.55
		}
	}

	eraYear := 2026
	if ws != nil {
		eraYear = ws.Clock.Year(ws.Clock.Tick)
	}

	// Ethnic majority check: true if actor holds no marginalized stratum and shares primary country heritage/origin.
	isEthMaj := !IsMarginalizedStratum(pc.SocialStratum)
	citISO := ""
	if ws != nil && comps != nil && pc.CitizenshipCountryID != 0 {
		if citEnt := ws.Entities.Get(pc.CitizenshipCountryID); citEnt != nil {
			if citCC, okC, _ := kernel.BorrowComponent[CountryComponent](citEnt, comps, CompCountry); okC {
				citISO = citCC.ISO3
			}
		}
	}
	isForeign := cc.ISO3 != "" && !HasCitizenship(pc, citISO, cc.ISO3)

	// Host language CEFR fluency.
	cefr := "C2"
	if cc.ISO3 != "" {
		_, score := HostLanguageFluency(pc.LanguageFluencies, cc.ISO3)
		if len(pc.LanguageFluencies) > 0 {
			switch {
			case score >= 85:
				cefr = "C2"
			case score >= 70:
				cefr = "C1"
			case score >= 55:
				cefr = "B2"
			case score >= 40:
				cefr = "B1"
			case score >= 25:
				cefr = "A2"
			default:
				cefr = "A1"
			}
		} else if isForeign {
			cefr = "B1"
		}
	}

	// Majority religion match check (default true when unset so baseline calibration stays centered).
	relMatches := true
	if pc.ReligionID != "" && cc.ISO3 != "" {
		dom := CountryDominantReligion(cc.ISO3)
		if dom != "" && !strings.EqualFold(dom, pc.ReligionID) {
			// Group Christian / Islamic sub-denominations with dominant family unless distinct minority.
			pLow := strings.ToLower(pc.ReligionID)
			dLow := strings.ToLower(dom)
			sameChristian := strings.HasPrefix(pLow, "christian") && strings.HasPrefix(dLow, "christian")
			sameIslam := strings.HasPrefix(pLow, "islam") && strings.HasPrefix(dLow, "islam")
			if !sameChristian && !sameIslam {
				relMatches = false
			}
		}
	}

	// Disability severity & workplace accommodation status.
	disSev := 0.0
	hasAccom := false
	if pc.Disability != nil {
		d := pc.Disability
		if d.VisionTier == VisionTierBlind || d.HearingTier == HearingTierDeaf {
			disSev = math.Max(disSev, 0.75)
		} else if d.VisionTier == VisionTierLowVision || d.HearingTier == HearingTierHardOfHearing {
			disSev = math.Max(disSev, 0.45)
		}
		if d.MobilityGMFCS > 0 {
			disSev = math.Max(disSev, kernel.Clamp(float64(d.MobilityGMFCS)*0.18, 0.20, 0.90))
		}
		if d.DownSyndrome || d.IntellectualSupportTier > 0 {
			disSev = math.Max(disSev, kernel.Clamp(0.45+float64(d.IntellectualSupportTier)*0.15, 0.45, 0.90))
		}
		if d.HasAnyNeurodivergence() {
			disSev = math.Max(disSev, 0.30)
		}
		if d.AccommodationsGranted || d.IEPActive {
			hasAccom = true
		}
	}
	if actor != nil && comps != nil {
		if hc, okH, _ := kernel.BorrowComponent[HealthComponent](actor, comps, CompHealth); okH {
			if HasMobilityLimitation(pc.CongenitalTraits, hc) && disSev < 0.55 {
				disSev = 0.55
			}
		}
	}

	// Check for child under age 6 (OECD motherhood care gap).
	hasChildU6 := false
	if ws != nil && ws.Graph != nil && comps != nil && actor != nil {
		for _, e := range ws.Graph.Outgoing(actor.ID, kernel.RelChild) {
			if ch := ws.Entities.Get(e.To); ch != nil && ch.Alive {
				if cpc, okC, _ := kernel.BorrowComponent[PersonComponent](ch, comps, CompPerson); okC && cpc.AgeYears < 6 {
					hasChildU6 = true
					break
				}
			}
		}
	}

	return BiasContextInput{
		ISO3:                    cc.ISO3,
		CityCosmopolitanism:     cosmo,
		EraYear:                 eraYear,
		RuleOfLaw:               cc.RuleOfLaw,
		IncomeGini:              cc.IncomeGini,
		SectorID:                sectorID,
		CareerRung:              rung,
		FirmIsMNC:               isMNC,
		AgeYears:                pc.AgeYears,
		BiologicalSex:           pc.BiologicalSex,
		GenderIdentity:          pc.GenderIdentity,
		RomanticOrientation:     pc.RomanticOrientation,
		IsEthnicMajority:        isEthMaj,
		SocialStratum:           pc.SocialStratum,
		IsForeignCitizen:        isForeign,
		LanguageFluencyCEFR:     cefr,
		ReligionMatchesMajority: relMatches,
		ParentWealthTier:        pc.FamilyWealthClass,
		DisabilitySeverity:      disSev,
		HasAccommodation:        hasAccom,
		InUnion:                 pc.UnionActive,
		HasChildUnder6:          hasChildU6,
		ContentFilter:           contentFilter,
		LeaveOutFrightening:     leaveOutFrightening,
	}
}

// CountryDominantReligion returns the empirical plurality religion ID for iso3 (zero innate bias).
func CountryDominantReligion(iso3 string) string {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "IND", "NPL", "MUS":
		return string(ReligionHindu)
	case "CHN", "JPN", "KOR", "VNM", "CZE", "EST":
		return string(ReligionUnaffiliated)
	case "THA", "MMR", "KHM", "LAO", "LKA", "BTN", "MNG":
		return string(ReligionBuddhist)
	case "ISR":
		return string(ReligionJewish)
	case "IRN", "IRQ", "AZE", "BHR":
		return string(ReligionShiaIslam)
	case "SAU", "ARE", "QAT", "KWT", "OMN", "EGY", "TUR", "PAK", "BGD", "IDN", "MYS", "MAR", "DZA", "TUN", "JOR", "AFG", "YEM", "SDN", "SOM", "SEN", "MLI", "NER", "UZB", "KAZ":
		return string(ReligionSunniIslam)
	case "RUS", "UKR", "BLR", "GRC", "ROU", "BGR", "SRB", "GEO", "ARM", "MDA", "ETH":
		return string(ReligionOrthodox)
	case "USA", "GBR", "CAN", "AUS", "NZL", "DEU", "NOR", "SWE", "DNK", "FIN", "NLD", "CHE", "ZAF", "KEN", "GHA", "NGA":
		return string(ReligionProtestant)
	default:
		return string(ReligionCatholic)
	}
}

// =============================================================================
// 2. Sex-Split Mortality Multiplier & Maternal Mortality Ratio (MMR)
// =============================================================================

// SexSplitMortalityMultiplier returns an empirically calibrated sex-specific multiplicative hazard scalar
// grounded in UN WPP 2024 sex-disaggregated life tables (symmetric around 1.0 in 50/50 cohorts).
// Reproduces elevated working-age male excess mortality in RUS/UKR/BLR (~10-12y gap) and global female longevity.
func SexSplitMortalityMultiplier(iso3, bioSex string, ageYears int) float64 {
	s := strings.ToLower(strings.TrimSpace(bioSex))
	if s != BioSexMale && s != BioSexFemale {
		return 1.0
	}
	u := strings.ToUpper(strings.TrimSpace(iso3))
	// Asymmetric excess male mortality gap in post-Soviet Slavic corridor (UN WPP 2024).
	gap := 0.16 // global baseline: male ~1.16x, female ~0.84x (~4-5y LE gap)
	switch u {
	case "RUS", "UKR", "BLR", "LTU", "LVA", "MDA", "KAZ":
		if ageYears >= 20 && ageYears <= 75 {
			gap = 0.34 // reproduces ~10-12y male-female LE gap
		} else {
			gap = 0.22
		}
	case "EST", "POL", "HUN", "ROU", "GEO", "ARM", "ZAF", "BRA", "COL", "MEX", "SLV", "VEN":
		gap = 0.22
	case "JPN", "ITA", "ESP", "FRA", "KOR", "CHE", "SGP":
		gap = 0.18
	case "NGA", "TCD", "SSD", "SOM", "NER", "MLI", "AFG":
		gap = 0.08 // smaller sex gap due to maternal mortality offset
	}
	if ageYears < 15 {
		gap *= 0.50
	}
	if s == BioSexMale {
		return 1.0 + gap
	}
	return math.Max(0.55, 1.0-gap)
}

// MaternalMortalityPer100KForISO3 returns WHO/WDI SH.STA.MMRT maternal deaths per 100,000 live births.
func MaternalMortalityPer100KForISO3(iso3, region string, gdpPerCapUSD float64) float64 {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "NOR", "POL", "BLR", "ISL", "FIN", "SWE", "DNK", "JPN", "SGP", "KOR", "AUS", "CHE", "DEU", "ITA", "ESP":
		return 4.0
	case "GBR", "FRA", "CAN", "NLD", "AUT", "BEL":
		return 8.0
	case "USA":
		return 21.0
	case "RUS", "UKR", "CHN", "TUR":
		return 16.0
	case "BRA", "MEX", "COL", "ARG":
		return 58.0
	case "IND", "IDN", "PHL", "ZAF", "EGY":
		return 110.0
	case "PAK", "BGD", "NPL", "ETH", "KEN", "TZA", "UGA", "GHA":
		return 240.0
	case "AFG", "YEM", "HTI", "COD", "CMR", "MLI", "NER", "BFA":
		return 520.0
	case "NGA", "TCD", "SSD", "SOM", "SLE", "LBR":
		return 820.0
	}
	switch strings.ToLower(strings.TrimSpace(region)) {
	case "sub_saharan_africa":
		return 460.0
	case "south_southeast_asia":
		return 130.0
	case "latin_america":
		return 65.0
	case "mena_central_asia":
		return 55.0
	default:
		if gdpPerCapUSD > 0 && gdpPerCapUSD < 5_000 {
			return 220.0
		}
		return 12.0
	}
}

// EvaluateMaternalMortalityTickHazard computes per-delivery maternal mortality probability from WHO/WDI MMR,
// rural obstetric transfer delay (1.6x), and prenatal care adherence.
func EvaluateMaternalMortalityTickHazard(iso3, region string, gdpPerCapUSD float64, settlementTier, prepTier string) float64 {
	mmr := MaternalMortalityPer100KForISO3(iso3, region, gdpPerCapUSD)
	prob := mmr / 100_000.0
	if strings.EqualFold(strings.TrimSpace(settlementTier), SettlementRural) {
		prob *= 1.60
	}
	switch NormalizePrenatalPrepTier(prepTier) {
	case PrenatalPrepComprehensive:
		prob *= 0.45
	case PrenatalPrepStandard:
		prob *= 0.70
	}
	return kernel.Clamp(prob, 0.00001, 0.025)
}

// =============================================================================
// 3. Fertility Preservation Clinical Age-Curve Upgrade
// =============================================================================

// FertilityPreservationCostMult scales elective oocyte/gamete cryopreservation clinical cost by age
// (older candidates 35-42 often require multiple stimulation cycles).
func FertilityPreservationCostMult(ageYears int, iso3 string) float64 {
	var mult float64
	switch {
	case ageYears <= 30:
		mult = 0.90
	case ageYears <= 35:
		mult = 1.05
	case ageYears <= 39:
		mult = 1.35
	default:
		mult = 1.65
	}
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "USA":
		mult *= 1.35
	case "ISR", "DNK", "SWE", "NOR", "BEL", "ESP":
		mult *= 0.65
	}
	return kernel.Clamp(mult, 0.50, 2.40)
}

// EffectiveEggAgeForIVF returns the effective oocyte age for IVF success curves, using cryopreserved egg age if saved.
func EffectiveEggAgeForIVF(pc PersonComponent, useDonorEgg bool) int {
	if useDonorEgg {
		return 25
	}
	if pc.FertilityPreserved && pc.FertilityCryoAge >= 18 && pc.FertilityCryoAge < pc.AgeYears {
		return pc.FertilityCryoAge
	}
	return pc.AgeYears
}

// =============================================================================
// 4. Conscription Reserve ICT Recall & Wartime Male Exit Ban
// =============================================================================

// HasReserveICTRecallPolicy reports whether iso3 runs mandatory post-service reservist In-Camp Training (ICT),
// returning (enabled, maxReserveAge, cadenceMonths).
func HasReserveICTRecallPolicy(iso3 string) (bool, int, int) {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "SGP":
		return true, 40, 12 // ORNSman 10-year annual ICT cycle
	case "ISR":
		return true, 40, 12 // Miluim annual reserve recall
	case "CHE":
		return true, 34, 12 // Wiederholungskurs (WK)
	case "KOR":
		return true, 32, 12 // Reserve Forces annual training
	case "FIN":
		return true, 40, 24 // Kertausharjoitus biennial refresher
	default:
		return false, 0, 0
	}
}

// IsBlockedByWartimeExitBan reports whether martial-law wartime exit restrictions block outbound emigration
// for conscription-age male citizens (e.g. UKR males 18-60 during rus_ukr_war unless exempt by 3+ minor children).
func IsBlockedByWartimeExitBan(iso3 string, calendarYear int, pc PersonComponent, minorChildCount int) (bool, string) {
	u := strings.ToUpper(strings.TrimSpace(iso3))
	war, active := ActiveHistoricalWarFor(u, calendarYear)
	if !active || war.DraftSurgeMult < 1.5 {
		return false, ""
	}
	if pc.BiologicalSex != BioSexMale {
		return false, ""
	}
	if u == "UKR" && pc.AgeYears >= 18 && pc.AgeYears <= 60 {
		if minorChildCount >= 3 || pc.Conscription.Status == ConscriptionStatusExemptMedical {
			return false, ""
		}
		return true, "modern.err.wartime_exit_ban"
	}
	return false, ""
}

// =============================================================================
// 5. Hukou Rural / Caste / Statelessness Helpers
// =============================================================================

// IsHukouRuralStratum reports whether the actor holds a rural hukou registration in China.
func IsHukouRuralStratum(iso3, stratum string) bool {
	return strings.EqualFold(strings.TrimSpace(iso3), "CHN") &&
		strings.EqualFold(strings.TrimSpace(stratum), StratumCHNHukouRural)
}

// HukouPointsRequired returns the municipal points threshold for converting rural hukou to urban registration.
func HukouPointsRequired(settlementTier string) int {
	switch strings.ToLower(strings.TrimSpace(settlementTier)) {
	case SettlementMetro:
		return 100
	case SettlementUrban:
		return 70
	default:
		return 45
	}
}

// ComputeHukouPoints calculates deterministic municipal hukou conversion points from education, tenure, and homeownership.
func ComputeHukouPoints(pc PersonComponent, edu float64, tenureMonths int, ownsLocalHome bool) int {
	pts := int(math.Round(kernel.Clamp(edu, 0, 100) * 0.45))
	for _, d := range pc.EarnedDegrees {
		switch d.Tier {
		case DegreePhD:
			pts += 35
		case DegreeMasters, DegreeMBA, DegreeProfessional:
			pts += 25
		case DegreeBachelors:
			pts += 15
		case DegreeVocational:
			pts += 8
		}
	}
	pts += min(36, tenureMonths/2)
	if ownsLocalHome {
		pts += 25
	}
	pts += pc.HukouPoints
	return pts
}

// HukouNonLocalSchoolSurchargeMult returns the non-local tuition surcharge multiplier for rural-hukou families in cities.
func HukouNonLocalSchoolSurchargeMult(iso3, stratum, settlementTier string) float64 {
	if !IsHukouRuralStratum(iso3, stratum) {
		return 1.0
	}
	switch strings.ToLower(strings.TrimSpace(settlementTier)) {
	case SettlementMetro:
		return 3.5
	case SettlementUrban:
		return 2.2
	default:
		return 1.0
	}
}

// HukouPensionAccrualMult returns the rural-tier pension accrual scalar for CHN rural hukou holders.
func HukouPensionAccrualMult(iso3, stratum string) float64 {
	if IsHukouRuralStratum(iso3, stratum) {
		return 0.35
	}
	return 1.0
}

// =============================================================================
// 6. WorkFTEBps, COBRA / FMLA, and Student Loan IDR / PSLF
// =============================================================================

// EffectiveWorkFTEBps returns the person's active work fraction in basis points (defaults 0 -> 10000 = 100% FTE).
func EffectiveWorkFTEBps(pc PersonComponent) int {
	if pc.WorkFTEBps <= 0 || pc.WorkFTEBps > 10_000 {
		return 10_000
	}
	if pc.WorkFTEBps < 5_000 {
		return 5_000
	}
	return pc.WorkFTEBps
}

// WorkFTEPromotionLogDelta returns the executive/partner-track promotion log-odds penalty for part-time schedules.
func WorkFTEPromotionLogDelta(fteBps int) float64 {
	switch {
	case fteBps <= 5_000:
		return -0.85
	case fteBps <= 6_000:
		return -0.65
	case fteBps <= 8_000:
		return -0.25
	default:
		return 0.0
	}
}

// WorkFTEBandwidthMult returns the job bandwidth consumption multiplier for an active FTE fraction.
func WorkFTEBandwidthMult(fteBps int) float64 {
	if fteBps <= 0 || fteBps >= 10_000 {
		return 1.0
	}
	return kernel.Clamp(float64(fteBps)/10_000.0, 0.50, 1.0)
}

// COBRAMonthlyPremiumLocal computes unsubsidized COBRA continuation coverage (~36% of local median wage, ~$2,100 in USA).
func COBRAMonthlyPremiumLocal(scaledMedianWage kernel.Amount) kernel.Amount {
	if scaledMedianWage <= 0 {
		return 210_000
	}
	amt, err := kernel.MulDiv(scaledMedianWage, 3_600, 10_000)
	if err != nil || amt < 25_000 {
		return 25_000
	}
	return amt
}

// ACAMarketplaceMonthlyLocal computes income-sliding ACA exchange premium (~8%-14% of local median wage).
func ACAMarketplaceMonthlyLocal(scaledMedianWage, monthlyIncomeLocal kernel.Amount) kernel.Amount {
	if scaledMedianWage <= 0 {
		return 55_000
	}
	bps := int64(850)
	if monthlyIncomeLocal > scaledMedianWage {
		bps = 1_350
	}
	amt, err := kernel.MulDiv(scaledMedianWage, bps, 10_000)
	if err != nil || amt < 10_000 {
		return 10_000
	}
	return amt
}

// ComputeIDRMonthlyPayment computes US/OECD Income-Driven Repayment (10% of discretionary income above 150% poverty line).
func ComputeIDRMonthlyPayment(monthlyGrossLocal, scaledMedianWage kernel.Amount) kernel.Amount {
	if monthlyGrossLocal <= 0 {
		return 0
	}
	povertyFloor := (scaledMedianWage * 42) / 100 // ~150% US federal poverty guideline relative to median wage
	if monthlyGrossLocal <= povertyFloor {
		return 0
	}
	discretionary := monthlyGrossLocal - povertyFloor
	pmt := discretionary / 10
	if pmt < 0 {
		return 0
	}
	return pmt
}

// IsPSLFQualifyingSector reports whether employment in (sectorID, trackID) qualifies for 10-year PSLF forgiveness.
func IsPSLFQualifyingSector(sectorID, trackID string) bool {
	s := strings.ToLower(strings.TrimSpace(sectorID))
	t := strings.ToLower(strings.TrimSpace(trackID))
	switch t {
	case "policy", "education", "public_safety", "military", "medicine", "science":
		return true
	}
	switch s {
	case "healthcare", "defense":
		return true
	}
	return false
}

// =============================================================================
// 7. Seven National Housing & Banking Regimes + FX Mortgage Revaluation
// =============================================================================

// CountryNationalRegimeFlags returns the active v5.0.0 national housing/banking institutional flags for iso3.
func CountryNationalRegimeFlags(iso3 string) []string {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "SGP":
		return []string{RegimeSGPBTO}
	case "KOR":
		return []string{RegimeKORJeonse}
	case "CHN":
		return []string{RegimeCHNPresale}
	case "LBN":
		return []string{RegimeLBNLollar}
	case "HRV":
		return []string{RegimeHRVSeasonal}
	case "ZAF":
		return []string{RegimeZAFEskom}
	case "IND":
		return []string{RegimeINDHUFCoparc}
	default:
		return nil
	}
}

// EvaluateHDBBTOEligibility enforces Singapore HDB BTO flat eligibility (married OR single age >= 35).
func EvaluateHDBBTOEligibility(iso3 string, ageYears int, isMarried bool) (bool, string) {
	if !strings.EqualFold(strings.TrimSpace(iso3), "SGP") {
		return false, "modern.err.public_housing_scheme_unavailable"
	}
	if !isMarried && ageYears < 35 {
		return false, "modern.err.sgp_bto_age35_or_married"
	}
	return true, ""
}

// LollarHaircutPayout returns the cash-out payout on frozen bank deposits under a Lebanon-style 85% haircut (15% realized).
func LollarHaircutPayout(withdrawAmount kernel.Amount) kernel.Amount {
	if withdrawAmount <= 0 {
		return 0
	}
	out, err := kernel.MulDiv(withdrawAmount, 1_500, 10_000)
	if err != nil || out < 1 {
		return 1
	}
	return out
}

// JeonseDepositAmount returns the lump-sum Korea Jeonse lease deposit (~50% of property market value).
func JeonseDepositAmount(propertyMarketValue kernel.Amount) kernel.Amount {
	if propertyMarketValue <= 0 {
		return 0
	}
	return propertyMarketValue / 2
}

// EskomLoadSheddingEfficiencyMult returns monthly business/work output multiplier under ZAF grid load-shedding.
func EskomLoadSheddingEfficiencyMult(iso3 string, hasSolarBackup bool) float64 {
	if !strings.EqualFold(strings.TrimSpace(iso3), "ZAF") {
		return 1.0
	}
	if hasSolarBackup {
		return 1.0
	}
	return 0.92 // 8% grid load-shedding uptime drag mitigated by solar backup
}

// RevalueFXMortgagePayment revalues a foreign-currency-denominated mortgage payment in local currency
// when the local currency moves against the FX denomination (e.g. CHF/EUR mortgage traps in CEE/EM).
func RevalueFXMortgagePayment(origPaymentLocal kernel.Amount, origFXRate, curFXRate float64) (kernel.Amount, float64) {
	if origPaymentLocal <= 0 || origFXRate <= 0 || curFXRate <= 0 {
		return origPaymentLocal, 1.0
	}
	// FXRates stores local units per 1 USD (or cross rate); higher curFXRate means local currency depreciated.
	ratio := kernel.Clamp(curFXRate/origFXRate, 0.50, 3.50)
	revalued := kernel.Amount(math.Round(float64(origPaymentLocal) * ratio))
	if revalued < 100 {
		revalued = 100
	}
	return revalued, ratio
}

// =============================================================================
// 8. Trailing-Spouse EAD, Hague Child Relocation Consent & RelCousin Legality
// =============================================================================

// CanTrailingSpouseWork checks whether a trailing spouse on a dependent visa has host-country work authorization.
// In USA (H-4 dependent of skilled_work), explicit EAD petition is required; L-2/ICT, EU Blue Card/FreeMovement, and PR auto-authorize.
func CanTrailingSpouseWork(hostISO3, sponsorVisaKind string, hasEAD bool) (bool, string) {
	if hasEAD {
		return true, ""
	}
	u := strings.ToUpper(strings.TrimSpace(hostISO3))
	switch sponsorVisaKind {
	case VisaCitizen, VisaFreeMovement, VisaPermanentRes, VisaICT, VisaInvestor:
		return true, ""
	case VisaSkilledWork:
		if u == "USA" {
			return false, "modern.err.trailing_spouse_ead_required"
		}
		return true, ""
	case VisaStudent:
		if u == "USA" || u == "JPN" || u == "KOR" {
			return false, "modern.err.trailing_spouse_ead_required"
		}
		return true, ""
	default:
		return false, "modern.err.trailing_spouse_ead_required"
	}
}

var hague1980SignatoryISOs = map[string]bool{
	"USA": true, "CAN": true, "GBR": true, "DEU": true, "FRA": true, "ITA": true,
	"ESP": true, "NLD": true, "BEL": true, "CHE": true, "AUT": true, "SWE": true,
	"NOR": true, "DNK": true, "FIN": true, "IRL": true, "PRT": true, "POL": true,
	"CZE": true, "AUS": true, "NZL": true, "JPN": true, "KOR": true, "SGP": true,
	"ISR": true, "BRA": true, "ARG": true, "MEX": true, "CHL": true, "COL": true,
	"ZAF": true, "TUR": true, "UKR": true, "RUS": true, "ROU": true, "HUN": true,
	"GRC": true, "HRV": true, "EST": true, "LVA": true, "LTU": true, "SVK": true,
	"SVN": true, "BGR": true, "CYP": true, "MLT": true, "LUX": true, "ISL": true,
}

// RequiresHagueChildConsent reports whether cross-border relocation with minor children requires
// explicit Hague Convention (1980) consent from a non-accompanying living co-parent.
func RequiresHagueChildConsent(fromISO3, toISO3 string, hasMinorChildren, hasNonAccompanyingCoParent, consentObtained bool) bool {
	if consentObtained || !hasMinorChildren || !hasNonAccompanyingCoParent {
		return false
	}
	fromU := strings.ToUpper(strings.TrimSpace(fromISO3))
	toU := strings.ToUpper(strings.TrimSpace(toISO3))
	if fromU == "" || toU == "" || fromU == toU {
		return false
	}
	return hague1980SignatoryISOs[fromU] && hague1980SignatoryISOs[toU]
}

var firstCousinMarriageProhibitedISOs = map[string]bool{
	"USA": true, // prohibited in majority of US states
	"CHN": true, "KOR": true, "PRK": true, "PHL": true, "TWN": true,
	"UKR": true, "ROU": true, "BGR": true, "HRV": true, "SRB": true,
	"BIH": true, "MKD": true, "MNE": true, "SVN": true,
}

// IsFirstCousinMarriageLegal reports whether first-cousin (RelCousin) marriage/romance is legally permitted in iso3.
func IsFirstCousinMarriageLegal(iso3 string) bool {
	u := strings.ToUpper(strings.TrimSpace(iso3))
	if u == "" {
		return false
	}
	return !firstCousinMarriageProhibitedISOs[u]
}
