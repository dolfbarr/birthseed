package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// Canonical garnishment obligation classes (v2.18.0 H3).
const (
	GarnishKindBankruptcy   = "bankruptcy"
	GarnishKindUnsecured    = "unsecured_debt"
	GarnishKindCivilJudg    = "civil_judgment"
	GarnishKindChildSupport = "child_support"
)

// ComputeCountryWageGarnishment calculates country-calibrated statutory wage garnishment with subsistence exemptions:
//   - USA (CCPA 15 USC 1673): max 25% disposable for consumer/bankruptcy/judgment; 55% (50–65%) for child support.
//   - DEU (ZPO §850c Pfändungsfreigrenze): strict subsistence floor (~0.62x median wage) + 50% of excess capped at 35% (55% support).
//   - JPN (Civil Execution Act Art. 152): strict 25% cap on disposable pay (50% child support) above subsistence floor.
//   - RUS (Federal Law 229-FZ Art. 99): 50% cap for debts/judgments; 70% cap for child support / harm judgments.
//   - GBR / FRA / BRA / IND / OECD fallback: balanced statutory protection with subsistence floor.
func ComputeCountryWageGarnishment(iso3, kind string, netSalary, scaledMedianWage kernel.Amount) kernel.Amount {
	if netSalary <= 0 {
		return 0
	}
	iso := strings.ToUpper(strings.TrimSpace(iso3))
	isSupport := kind == GarnishKindChildSupport

	var floorFrac float64
	var maxRate float64
	var excessRate float64

	switch iso {
	case "USA":
		floorFrac = 0.55 // CCPA subsistence exempt floor (30x federal min / living baseline)
		if isSupport {
			floorFrac = 0.40
			maxRate = 0.55
			excessRate = 0.60
		} else if kind == GarnishKindBankruptcy {
			maxRate = 0.25
			excessRate = 0.20
		} else {
			maxRate = 0.25
			excessRate = 0.25
		}
	case "DEU":
		// Pfändungsfreigrenze: high protected subsistence floor (~62% median wage)
		floorFrac = 0.62
		if isSupport {
			floorFrac = 0.48
			maxRate = 0.55
			excessRate = 0.65
		} else {
			maxRate = 0.35
			excessRate = 0.50
		}
	case "JPN":
		floorFrac = 0.45
		if isSupport {
			maxRate = 0.50
			excessRate = 0.50
		} else {
			maxRate = 0.25
			excessRate = 0.25
		}
	case "RUS":
		floorFrac = 0.35 // subsistence minimum (прожиточный минимум)
		if isSupport {
			floorFrac = 0.25
			maxRate = 0.70
			excessRate = 0.70
		} else {
			maxRate = 0.50
			excessRate = 0.50
		}
	case "FRA", "GBR", "CAN", "AUS", "SWE", "NOR", "NLD":
		floorFrac = 0.55
		if isSupport {
			floorFrac = 0.40
			maxRate = 0.50
			excessRate = 0.55
		} else {
			maxRate = 0.25
			excessRate = 0.35
		}
	case "BRA", "IND", "MEX", "TUR", "CHN", "PAK":
		floorFrac = 0.50
		if isSupport {
			floorFrac = 0.35
			maxRate = 0.45
			excessRate = 0.50
		} else {
			maxRate = 0.30
			excessRate = 0.30
		}
	default:
		// General international statutory baseline (preserving legacy 0.55 floor / 20% excess behavior for bankruptcy).
		floorFrac = 0.55
		if isSupport {
			floorFrac = 0.40
			maxRate = 0.50
			excessRate = 0.50
		} else {
			maxRate = 0.25
			excessRate = 0.20
		}
	}

	exemptFloor := kernel.Amount(math.Round(float64(scaledMedianWage) * floorFrac))
	if exemptFloor < 0 {
		exemptFloor = 0
	}
	disposable := netSalary - exemptFloor
	if disposable <= 0 {
		return 0
	}
	garnish := kernel.Amount(math.Round(float64(disposable) * excessRate))
	capAmt := kernel.Amount(math.Round(float64(netSalary) * maxRate))
	if garnish > capAmt {
		garnish = capAmt
	}
	if garnish < 0 {
		return 0
	}
	return garnish
}

// NamedBenefitSpec defines an empirically grounded national child or disability cash transfer program (v2.18.0 H3).
type NamedBenefitSpec struct {
	ProgramID       string
	NameKey         string
	ISO3            string
	Kind            string  // "child" | "disability"
	PerChildWagePct float64 // fraction of scaledMedianWage per minor child (for kind=="child")
	BaseWagePct     float64 // base monthly fraction of scaledMedianWage
	MeansTestMult   float64 // max monthly income as multiple of scaledMedianWage (0 = universal)
	MaxChildren     int     // cap on qualifying children (0 = uncapped up to 6)
}

// LookupNamedChildBenefit returns the country-authentic monthly child benefit program spec.
func LookupNamedChildBenefit(iso3, welfareTier string) NamedBenefitSpec {
	iso := strings.ToUpper(strings.TrimSpace(iso3))
	switch iso {
	case "BRA":
		return NamedBenefitSpec{ProgramID: "bra_bolsa_familia", NameKey: "modern.benefit.child.bra_bolsa_familia", ISO3: "BRA", Kind: "child", BaseWagePct: 0.08, PerChildWagePct: 0.06, MeansTestMult: 0.90, MaxChildren: 5}
	case "PAK":
		return NamedBenefitSpec{ProgramID: "pak_bisp", NameKey: "modern.benefit.child.pak_bisp", ISO3: "PAK", Kind: "child", BaseWagePct: 0.06, PerChildWagePct: 0.04, MeansTestMult: 0.75, MaxChildren: 4}
	case "GBR":
		return NamedBenefitSpec{ProgramID: "gbr_child_benefit", NameKey: "modern.benefit.child.gbr_child_benefit", ISO3: "GBR", Kind: "child", BaseWagePct: 0.015, PerChildWagePct: 0.045, MeansTestMult: 2.20, MaxChildren: 4}
	case "JPN":
		return NamedBenefitSpec{ProgramID: "jpn_jido_teate", NameKey: "modern.benefit.child.jpn_jido_teate", ISO3: "JPN", Kind: "child", PerChildWagePct: 0.05, MeansTestMult: 0, MaxChildren: 5}
	case "KOR":
		return NamedBenefitSpec{ProgramID: "kor_child_allowance", NameKey: "modern.benefit.child.kor_child_allowance", ISO3: "KOR", Kind: "child", PerChildWagePct: 0.045, MeansTestMult: 0, MaxChildren: 5}
	case "DEU":
		return NamedBenefitSpec{ProgramID: "deu_kindergeld", NameKey: "modern.benefit.child.deu_kindergeld", ISO3: "DEU", Kind: "child", PerChildWagePct: 0.075, MeansTestMult: 0, MaxChildren: 6}
	case "FRA":
		return NamedBenefitSpec{ProgramID: "fra_caf", NameKey: "modern.benefit.child.fra_caf", ISO3: "FRA", Kind: "child", PerChildWagePct: 0.070, MeansTestMult: 2.40, MaxChildren: 6}
	case "RUS":
		return NamedBenefitSpec{ProgramID: "rus_edinoe_posobie", NameKey: "modern.benefit.child.rus_edinoe_posobie", ISO3: "RUS", Kind: "child", PerChildWagePct: 0.095, MeansTestMult: 1.10, MaxChildren: 5}
	case "CAN":
		return NamedBenefitSpec{ProgramID: "can_ccb", NameKey: "modern.benefit.child.can_ccb", ISO3: "CAN", Kind: "child", PerChildWagePct: 0.085, MeansTestMult: 2.00, MaxChildren: 5}
	case "USA":
		return NamedBenefitSpec{ProgramID: "usa_ctc", NameKey: "modern.benefit.child.usa_ctc", ISO3: "USA", Kind: "child", PerChildWagePct: 0.038, MeansTestMult: 2.80, MaxChildren: 5}
	case "IND":
		return NamedBenefitSpec{ProgramID: "ind_pds_pm_kisan", NameKey: "modern.benefit.child.ind_pds_pm_kisan", ISO3: "IND", Kind: "child", BaseWagePct: 0.045, PerChildWagePct: 0.025, MeansTestMult: 0.85, MaxChildren: 4}
	}
	// Tier-scaled universal fallback for all other 175 countries, driven by WelfarePolicy.FamilyPovertyShield.
	pol := WelfarePolicyFor(welfareTier)
	if pol.FamilyPovertyShield <= 0.02 {
		return NamedBenefitSpec{}
	}
	perChild := clampFloat(0.02+pol.FamilyPovertyShield*0.09, 0.02, 0.085)
	means := 1.40
	if welfareTier == WelfareStrongNordicEU {
		means = 0 // universal child allowance
	}
	return NamedBenefitSpec{
		ProgramID:       "generic_child_allowance",
		NameKey:         "modern.benefit.child.generic",
		ISO3:            iso,
		Kind:            "child",
		PerChildWagePct: perChild,
		MeansTestMult:   means,
		MaxChildren:     5,
	}
}

// LookupNamedDisabilityBenefit returns the country-authentic monthly disability benefit program spec.
func LookupNamedDisabilityBenefit(iso3, welfareTier string) NamedBenefitSpec {
	iso := strings.ToUpper(strings.TrimSpace(iso3))
	switch iso {
	case "BRA":
		return NamedBenefitSpec{ProgramID: "bra_bpc_loas", NameKey: "modern.benefit.disability.bra_bpc_loas", ISO3: "BRA", Kind: "disability", BaseWagePct: 0.34, MeansTestMult: 0.80}
	case "PAK":
		return NamedBenefitSpec{ProgramID: "pak_pbm_stipend", NameKey: "modern.benefit.disability.pak_pbm_stipend", ISO3: "PAK", Kind: "disability", BaseWagePct: 0.14, MeansTestMult: 0.70}
	case "GBR":
		return NamedBenefitSpec{ProgramID: "gbr_pip", NameKey: "modern.benefit.disability.gbr_pip", ISO3: "GBR", Kind: "disability", BaseWagePct: 0.24, MeansTestMult: 0}
	case "JPN":
		return NamedBenefitSpec{ProgramID: "jpn_shogai_nenkin", NameKey: "modern.benefit.disability.jpn_shogai_nenkin", ISO3: "JPN", Kind: "disability", BaseWagePct: 0.28, MeansTestMult: 1.80}
	case "KOR":
		return NamedBenefitSpec{ProgramID: "kor_disability_pension", NameKey: "modern.benefit.disability.kor_disability_pension", ISO3: "KOR", Kind: "disability", BaseWagePct: 0.22, MeansTestMult: 1.40}
	case "USA":
		return NamedBenefitSpec{ProgramID: "usa_ssdi_ssi", NameKey: "modern.benefit.disability.usa_ssdi_ssi", ISO3: "USA", Kind: "disability", BaseWagePct: 0.30, MeansTestMult: 1.25}
	case "IND":
		return NamedBenefitSpec{ProgramID: "ind_nsap_udid", NameKey: "modern.benefit.disability.ind_nsap_udid", ISO3: "IND", Kind: "disability", BaseWagePct: 0.12, MeansTestMult: 0.75}
	case "DEU":
		return NamedBenefitSpec{ProgramID: "deu_erwerbsminderungsrente", NameKey: "modern.benefit.disability.deu_erwerbsminderungsrente", ISO3: "DEU", Kind: "disability", BaseWagePct: 0.36, MeansTestMult: 1.50}
	}
	pol := WelfarePolicyFor(welfareTier)
	if pol.SocialAssistFloorPct <= 0.04 {
		return NamedBenefitSpec{}
	}
	return NamedBenefitSpec{
		ProgramID:     "generic_disability_benefit",
		NameKey:       "modern.benefit.disability.generic",
		ISO3:          iso,
		Kind:          "disability",
		BaseWagePct:   clampFloat(0.10+pol.SocialAssistFloorPct*0.75, 0.10, 0.34),
		MeansTestMult: 1.35,
	}
}

// IsEligibleForDisabilityBenefit checks HealthComponent chronic/mobility disability states (v2.18.0 H3).
func IsEligibleForDisabilityBenefit(congenital []string, hc *HealthComponent) bool {
	if HasMobilityLimitation(congenital, hc) {
		return true
	}
	if hc == nil {
		return false
	}
	if hc.Injury != nil && (hc.Injury.Severity == "severe" || hc.Injury.Severity == "critical" || hc.Injury.EfficiencyPen >= 0.35) {
		return true
	}
	severeChronic := 0
	for _, ch := range hc.Chronics {
		if ch.Severity >= 0.55 || ch.Stage == "uncontrolled" {
			severeChronic++
		}
	}
	if severeChronic >= 1 {
		return true
	}
	if hc.ElderAutonomy != nil && (hc.ElderAutonomy.MobilityTier >= MobilityAssisted || hc.ElderAutonomy.CognitiveTier >= CognitiveMild) {
		return true
	}
	return false
}

// ComputeNamedChildBenefitMonthly calculates smooth means-tested monthly child benefit in local currency.
func ComputeNamedChildBenefitMonthly(
	spec NamedBenefitSpec,
	minorChildren int,
	monthlyIncomeLocal, scaledMedianWage kernel.Amount,
	familyPovertyShield float64,
) kernel.Amount {
	if spec.ProgramID == "" || minorChildren <= 0 || scaledMedianWage <= 0 {
		return 0
	}
	n := minorChildren
	maxC := spec.MaxChildren
	if maxC <= 0 {
		maxC = 5
	}
	if n > maxC {
		n = maxC
	}
	// Smooth taper over [MeansTestMult*0.75, MeansTestMult*1.25] when means-tested (no cliff!).
	taper := 1.0
	if spec.MeansTestMult > 0 {
		incRatio := float64(monthlyIncomeLocal) / float64(scaledMedianWage)
		lo := spec.MeansTestMult * 0.75
		hi := spec.MeansTestMult * 1.25
		if incRatio >= hi {
			return 0
		}
		if incRatio > lo {
			taper = (hi - incRatio) / (hi - lo)
		}
	}
	shieldBoost := 1.0 + clampFloat(familyPovertyShield, 0, 0.60)*0.25
	frac := (spec.BaseWagePct + spec.PerChildWagePct*float64(n)) * taper * shieldBoost
	if frac > 0.55 {
		frac = 0.55
	}
	amt := kernel.Amount(math.Round(float64(scaledMedianWage) * frac))
	if amt < 0 {
		return 0
	}
	return amt
}

// ComputeNamedDisabilityBenefitMonthly calculates smooth means-tested monthly disability stipend in local currency.
func ComputeNamedDisabilityBenefitMonthly(
	spec NamedBenefitSpec,
	monthlyIncomeLocal, scaledMedianWage kernel.Amount,
) kernel.Amount {
	if spec.ProgramID == "" || scaledMedianWage <= 0 {
		return 0
	}
	taper := 1.0
	if spec.MeansTestMult > 0 {
		incRatio := float64(monthlyIncomeLocal) / float64(scaledMedianWage)
		lo := spec.MeansTestMult * 0.65
		hi := spec.MeansTestMult * 1.35
		if incRatio >= hi {
			return 0
		}
		if incRatio > lo {
			taper = (hi - incRatio) / (hi - lo)
		}
	}
	amt := kernel.Amount(math.Round(float64(scaledMedianWage) * spec.BaseWagePct * taper))
	if amt < 0 {
		return 0
	}
	return amt
}

// IsAlaskaPFDResident reports whether the city is Anchorage / Alaska, USA.
func IsAlaskaPFDResident(cityDefID string, city CityComponent, iso3 string) bool {
	if !strings.EqualFold(iso3, "USA") {
		return false
	}
	reg := strings.ToLower(strings.TrimSpace(city.AdminRegion))
	def := strings.ToLower(strings.TrimSpace(cityDefID))
	return strings.Contains(reg, "alaska") || strings.Contains(def, "anchorage") || strings.Contains(def, "alaska")
}

// ComputeAlaskaPFDAnnualAmount calculates the annual October Alaska Permanent Fund Dividend
// scaled by CPI/redenomination and energy/commodity regime performance (2026 baseline ~$1,600 = 160,000 cents).
func ComputeAlaskaPFDAnnualAmount(cpiIndex, redenomFactor float64, energyShockActive bool, gdpGrowth float64) kernel.Amount {
	baseUSD := kernel.Amount(160_000)
	mult := 1.0 + clampFloat(gdpGrowth*2.0, -0.25, 0.35)
	if energyShockActive {
		mult += 0.30
	}
	scaled := ScaledNominalAmount(baseUSD, cpiIndex, redenomFactor)
	return kernel.Amount(math.Round(float64(scaled) * mult))
}

// ComputeSovereignCitizenDividendMonthly returns verifiable sovereign resource/citizen dividends for NOR, ARE, QAT.
// Paid annually in October for citizens (0 for non-citizens or other countries).
func ComputeSovereignCitizenDividendAnnual(iso3 string, isCitizen bool, scaledMedianWage kernel.Amount, energyShockActive bool) (kernel.Amount, string) {
	if !isCitizen || scaledMedianWage <= 0 {
		return 0, ""
	}
	mult := 1.0
	if energyShockActive {
		mult = 1.25
	}
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "ARE":
		return kernel.Amount(math.Round(float64(scaledMedianWage) * 0.45 * mult)), "modern.benefit.sovereign.are_citizen_dividend"
	case "QAT":
		return kernel.Amount(math.Round(float64(scaledMedianWage) * 0.55 * mult)), "modern.benefit.sovereign.qat_citizen_dividend"
	case "NOR":
		// Sovereign Oil Fund citizen fiscal buffer / rebate
		return kernel.Amount(math.Round(float64(scaledMedianWage) * 0.12 * mult)), "modern.benefit.sovereign.nor_sovereign_rebate"
	default:
		return 0, ""
	}
}

// Canonical Private Foundation directed grant targets (v2.18.0 H3 / V2230 §3).
const (
	FoundationGrantScholarship = "scholarship"
	FoundationGrantClinic      = "clinic"
	FoundationGrantCivic       = "civic"
)

// NormalizeFoundationGrantKind canonicalizes a directed grant category.
func NormalizeFoundationGrantKind(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case FoundationGrantScholarship, "education":
		return FoundationGrantScholarship
	case FoundationGrantClinic, "health":
		return FoundationGrantClinic
	case FoundationGrantCivic, "arts", "climate":
		return FoundationGrantCivic
	default:
		return FoundationGrantScholarship
	}
}

// FoundationGrantRecord records a player-directed charitable grant from a Private Foundation.
type FoundationGrantRecord struct {
	Tick       kernel.Tick       `json:"tick"`
	CityID     kernel.EntityID   `json:"city_id"`
	Kind       string            `json:"kind"` // scholarship|clinic|civic
	Amount     kernel.Amount     `json:"amount"`
	Currency   kernel.ResourceID `json:"currency"`
	DirectorID kernel.EntityID   `json:"director_id,omitempty"`
}
