package modern

import (
	"cmp"
	"math"
	"slices"

	"birthseed/internal/kernel"
)

// ResidentialTierSpec defines shelter cost, physical size, household capacity, and credit requirements per residential tier.
type ResidentialTierSpec struct {
	Tier          string
	RentMult      float64
	BaseAreaSqm   float64
	AdultCap      int
	ChildCap      int
	MinCredit     int
	DepositMonths float64
}

// CommercialSpec defines pricing, cap-rate yield, lease length, and headcount capacity for Commercial RE classes & grades.
type CommercialSpec struct {
	PropertyClass     string
	Grade             string
	PriceMultVs1BR    float64
	AnnualCapRate     float64
	LeaseMonths       int
	FloorAreaSqm      int
	CapacityHeadcount int
}

// MultifamilySpec defines pricing, cap-rate yield, unit count, lease term, and area for multifamily properties.
type MultifamilySpec struct {
	Grade             string
	Units             int
	PriceMultVs1BR    float64
	AnnualCapRate     float64
	LeaseMonths       int
	FloorAreaSqm      int
	CapacityHeadcount int
}

// LandAgriSpec defines pricing, lease yield, lease length, area, and biological accretion for agricultural/timber land.
type LandAgriSpec struct {
	Grade               string
	PriceMultVs1BR      float64
	AnnualCapRate       float64
	LeaseMonths         int
	FloorAreaSqm        int
	CapacityHeadcount   int
	MonthlyBioGrowthBps int64
}

// ForeignRealEstatePolicy defines cross-border buyer stamp duty, non-resident LTV limit, and rate surcharge.
type ForeignRealEstatePolicy struct {
	IsForeign     bool
	StampDutyBps  int64
	MaxLTVPct     int
	RateSpreadAdd float64
	FTAExempt     bool
}

var residentialTierTable = []ResidentialTierSpec{
	{Tier: TierStudio, RentMult: 0.78, BaseAreaSqm: 32, AdultCap: 2, ChildCap: 0, MinCredit: 520, DepositMonths: 1.0},
	{Tier: Tier1BR, RentMult: 1.00, BaseAreaSqm: 58, AdultCap: 2, ChildCap: 0, MinCredit: 560, DepositMonths: 1.0},
	{Tier: TierFamily, RentMult: 1.55, BaseAreaSqm: 105, AdultCap: 2, ChildCap: 4, MinCredit: 600, DepositMonths: 1.5},
	{Tier: TierSuburban, RentMult: 2.15, BaseAreaSqm: 155, AdultCap: 2, ChildCap: 5, MinCredit: 640, DepositMonths: 1.5},
	{Tier: TierPenthouse, RentMult: 2.80, BaseAreaSqm: 210, AdultCap: 2, ChildCap: 4, MinCredit: 680, DepositMonths: 2.0},
	{Tier: TierLuxuryVilla, RentMult: 6.50, BaseAreaSqm: 480, AdultCap: 4, ChildCap: 6, MinCredit: 720, DepositMonths: 3.0},
	{Tier: TierPrivateIsland, RentMult: 18.00, BaseAreaSqm: 1200, AdultCap: 6, ChildCap: 8, MinCredit: 760, DepositMonths: 3.0},
}

// AllResidentialTiers returns the canonical ordered 5 residential leasing tiers (PT-008).
func AllResidentialTiers() []string {
	return []string{TierStudio, Tier1BR, TierFamily, TierSuburban, TierPenthouse}
}

// AllResidentialPurchaseTiers returns all 7 residential purchase tiers including UHNW villa/estate & island compounds (v0.20.4).
func AllResidentialPurchaseTiers() []string {
	return []string{TierStudio, Tier1BR, TierFamily, TierSuburban, TierPenthouse, TierLuxuryVilla, TierPrivateIsland}
}

// LookupResidentialTier resolves tier metadata, defaulting unknown tiers cleanly to apartment_1br.
func LookupResidentialTier(tier string) ResidentialTierSpec {
	for _, spec := range residentialTierTable {
		if spec.Tier == tier {
			return spec
		}
	}
	return residentialTierTable[1] // apartment_1br
}

// AllPropertyClasses returns all 6 purchase property classes in canonical UI cycle order.
func AllPropertyClasses() []string {
	return []string{
		PropClassResidential,
		PropClassMultifamily,
		PropClassLandAgri,
		PropClassRetail,
		PropClassOffice,
		PropClassWarehouse,
	}
}

// AllCommercialClasses returns canonical ordered Commercial RE classes.
func AllCommercialClasses() []string {
	return []string{PropClassRetail, PropClassOffice, PropClassWarehouse}
}

// AllCommercialGrades returns canonical ordered Commercial RE grades.
func AllCommercialGrades() []string {
	return []string{CommGradeSmall, CommGradeMid, CommGradePrime}
}

// AllMultifamilyGrades returns canonical ordered multifamily building grades.
func AllMultifamilyGrades() []string {
	return []string{MFGrade4Plex, MFGrade12Unit, MFGrade40Unit}
}

// AllLandAgriGrades returns canonical ordered agricultural and timber land grades.
func AllLandAgriGrades() []string {
	return []string{LandGradeSmallPlot, LandGradeCropland, LandGradeTimberland}
}

// IsCommercialPropertyClass reports whether propClass represents commercial real estate.
func IsCommercialPropertyClass(propClass string) bool {
	return propClass == PropClassRetail || propClass == PropClassOffice || propClass == PropClassWarehouse
}

// IsMultifamilyPropertyClass reports whether propClass represents multi-unit residential income property.
func IsMultifamilyPropertyClass(propClass string) bool {
	return propClass == PropClassMultifamily
}

// IsLandAgriPropertyClass reports whether propClass represents agricultural or timber land.
func IsLandAgriPropertyClass(propClass string) bool {
	return propClass == PropClassLandAgri
}

// IsIncomeOnlyPropertyClass reports whether propClass is non-owner-occupied investment real estate.
func IsIncomeOnlyPropertyClass(propClass string) bool {
	return IsCommercialPropertyClass(propClass) || IsMultifamilyPropertyClass(propClass) || IsLandAgriPropertyClass(propClass)
}

// LookupMultifamilySpec resolves pricing, CBRE-calibrated cap rate, unit count, and capacity for a multifamily grade.
func LookupMultifamilySpec(grade string) MultifamilySpec {
	switch grade {
	case MFGrade12Unit:
		return MultifamilySpec{
			Grade: MFGrade12Unit, Units: 12, PriceMultVs1BR: 9.2, AnnualCapRate: 0.059,
			LeaseMonths: 12, FloorAreaSqm: 960, CapacityHeadcount: 36,
		}
	case MFGrade40Unit:
		return MultifamilySpec{
			Grade: MFGrade40Unit, Units: 40, PriceMultVs1BR: 28.0, AnnualCapRate: 0.054,
			LeaseMonths: 12, FloorAreaSqm: 3200, CapacityHeadcount: 120,
		}
	default:
		return MultifamilySpec{
			Grade: MFGrade4Plex, Units: 4, PriceMultVs1BR: 3.4, AnnualCapRate: 0.064,
			LeaseMonths: 12, FloorAreaSqm: 320, CapacityHeadcount: 12,
		}
	}
}

// LookupLandAgriSpec resolves pricing, NCREIF-calibrated yield, acreage/sqm, and biological timber growth.
func LookupLandAgriSpec(grade string) LandAgriSpec {
	switch grade {
	case LandGradeCropland:
		return LandAgriSpec{
			Grade: LandGradeCropland, PriceMultVs1BR: 5.5, AnnualCapRate: 0.030,
			LeaseMonths: 36, FloorAreaSqm: 400_000, CapacityHeadcount: 12, MonthlyBioGrowthBps: 0,
		}
	case LandGradeTimberland:
		return LandAgriSpec{
			Grade: LandGradeTimberland, PriceMultVs1BR: 14.0, AnnualCapRate: 0.022,
			LeaseMonths: 60, FloorAreaSqm: 1_500_000, CapacityHeadcount: 20, MonthlyBioGrowthBps: 20,
		}
	default:
		return LandAgriSpec{
			Grade: LandGradeSmallPlot, PriceMultVs1BR: 1.4, AnnualCapRate: 0.028,
			LeaseMonths: 24, FloorAreaSqm: 50_000, CapacityHeadcount: 4, MonthlyBioGrowthBps: 0,
		}
	}
}

// LookupForeignRealEstatePolicy resolves foreign-buyer stamp duties, non-resident LTV ceilings, and rate spreads.
func LookupForeignRealEstatePolicy(citizenships []string, sharesBloc, isPR bool, targetISO3 string) ForeignRealEstatePolicy {
	if isPR || sharesBloc {
		return ForeignRealEstatePolicy{MaxLTVPct: 80}
	}
	for _, c := range citizenships {
		if c != "" && c == targetISO3 {
			return ForeignRealEstatePolicy{MaxLTVPct: 80}
		}
	}
	switch targetISO3 {
	case "SGP":
		// IRAS ABSD: 60% foreign stamp duty except US, CHE, NOR, ISL, LIE FTA nationals treated as local citizens.
		for _, c := range citizenships {
			if c == "USA" || c == "CHE" || c == "NOR" || c == "ISL" || c == "LIE" {
				return ForeignRealEstatePolicy{IsForeign: true, StampDutyBps: 0, MaxLTVPct: 75, RateSpreadAdd: 0.0050, FTAExempt: true}
			}
		}
		return ForeignRealEstatePolicy{IsForeign: true, StampDutyBps: 6000, MaxLTVPct: 65, RateSpreadAdd: 0.0075}
	case "CAN":
		return ForeignRealEstatePolicy{IsForeign: true, StampDutyBps: 2000, MaxLTVPct: 65, RateSpreadAdd: 0.0075}
	case "HKG":
		return ForeignRealEstatePolicy{IsForeign: true, StampDutyBps: 1500, MaxLTVPct: 60, RateSpreadAdd: 0.0075}
	case "NZL", "CHE":
		return ForeignRealEstatePolicy{IsForeign: true, StampDutyBps: 1000, MaxLTVPct: 60, RateSpreadAdd: 0.0085}
	case "AUS":
		return ForeignRealEstatePolicy{IsForeign: true, StampDutyBps: 800, MaxLTVPct: 70, RateSpreadAdd: 0.0075}
	case "THA", "IDN", "CHN":
		return ForeignRealEstatePolicy{IsForeign: true, StampDutyBps: 600, MaxLTVPct: 55, RateSpreadAdd: 0.0100}
	case "GBR":
		return ForeignRealEstatePolicy{IsForeign: true, StampDutyBps: 500, MaxLTVPct: 70, RateSpreadAdd: 0.0075}
	case "ARE", "GRC", "TUR", "CYP", "MLT", "HUN":
		return ForeignRealEstatePolicy{IsForeign: true, StampDutyBps: 400, MaxLTVPct: 65, RateSpreadAdd: 0.0075}
	default:
		return ForeignRealEstatePolicy{IsForeign: true, StampDutyBps: 300, MaxLTVPct: 65, RateSpreadAdd: 0.0075}
	}
}

// NormalizePropertyClass returns a valid PropertyClass, defaulting empty legacy strings to residential.
func NormalizePropertyClass(propClass string) string {
	if IsCommercialPropertyClass(propClass) || IsMultifamilyPropertyClass(propClass) || IsLandAgriPropertyClass(propClass) {
		return propClass
	}
	return PropClassResidential
}

// NormalizePropertyUseMode resolves the canonical UseMode, keeping legacy IsPrimary/OccupiedByBusinessID compatible.
func NormalizePropertyUseMode(prop PropertyComponent) string {
	cls := NormalizePropertyClass(prop.PropertyClass)
	if prop.PendingRenovationLevel > 0 && prop.UseMode == PropUseRenovating {
		return PropUseRenovating
	}
	switch prop.UseMode {
	case PropUsePrimary:
		if !IsIncomeOnlyPropertyClass(cls) && prop.OccupiedByBusinessID == 0 {
			return PropUsePrimary
		}
	case PropUseVacation:
		if !IsIncomeOnlyPropertyClass(cls) && prop.OccupiedByBusinessID == 0 {
			return PropUseVacation
		}
	case PropUseShortTermRental:
		if !IsIncomeOnlyPropertyClass(cls) && prop.OccupiedByBusinessID == 0 {
			return PropUseShortTermRental
		}
	case PropUseCommercialSelf:
		if IsCommercialPropertyClass(cls) && prop.OccupiedByBusinessID != 0 {
			return PropUseCommercialSelf
		}
	case PropUseCommercialRent:
		if IsCommercialPropertyClass(cls) && prop.OccupiedByBusinessID == 0 {
			return PropUseCommercialRent
		}
	case PropUseRental:
		if prop.OccupiedByBusinessID == 0 {
			if IsCommercialPropertyClass(cls) {
				return PropUseCommercialRent
			}
			return PropUseRental
		}
	}
	if prop.OccupiedByBusinessID != 0 || IsCommercialPropertyClass(cls) {
		if prop.OccupiedByBusinessID != 0 {
			return PropUseCommercialSelf
		}
		return PropUseCommercialRent
	}
	if IsIncomeOnlyPropertyClass(cls) {
		return PropUseRental
	}
	if prop.IsPrimary {
		return PropUsePrimary
	}
	return PropUseRental
}

// PropertyOwnerShareBps returns the primary RelOwns owner's share in basis points (10,000 for sole ownership).
func PropertyOwnerShareBps(prop PropertyComponent) int64 {
	if prop.CoOwnerID == 0 || prop.CoOwnerShareBps <= 0 || prop.CoOwnerShareBps >= 10_000 {
		return 10_000
	}
	return 10_000 - prop.CoOwnerShareBps
}

// LoanPrimaryBorrowerShareBps returns the primary borrower's debt share in basis points (10,000 for sole loan).
func LoanPrimaryBorrowerShareBps(lc LoanComponent) int64 {
	if lc.CoBorrowerID == 0 || lc.CoBorrowerShareBps <= 0 || lc.CoBorrowerShareBps >= 10_000 {
		return 10_000
	}
	return 10_000 - lc.CoBorrowerShareBps
}

// ComputeRenovationDurationMonths returns timed construction duration (3-6 months) for property renovations.
func ComputeRenovationDurationMonths(fromLevel, targetLevel int, distressed bool) int {
	if targetLevel >= 2 || targetLevel-fromLevel >= 2 {
		return 6
	}
	if distressed {
		return 4
	}
	return 3
}

// DistressedDiscountedPrice returns a condition-derived fixer-upper acquisition price (defaulting to distressed condition 38.0).
func DistressedDiscountedPrice(marketPrice kernel.Amount) kernel.Amount {
	return DistressedDiscountedPriceForCondition(marketPrice, 38.0)
}

// NormalizeHousingMode returns a valid HousingMode, defaulting unknown strings to rent.
func NormalizeHousingMode(mode string) string {
	switch mode {
	case HousingParents, HousingRoommates, HousingRent, HousingOwnedPrimary, HousingEmergency,
		HousingCamperVan, HousingLiveaboardSailboat, HousingOffGridCabin, HousingIntentionalCohousing:
		return mode
	default:
		return HousingRent
	}
}

// LookupCommercialSpec resolves pricing multiplier, cap rate, lease term, floor area, and staff capacity for class+grade.
func LookupCommercialSpec(propClass, grade string) CommercialSpec {
	var baseMult, capRate float64
	var leaseMo, midArea, midCap int
	switch propClass {
	case PropClassOffice:
		baseMult = 3.2
		capRate = 0.070
		leaseMo = 36
		midArea = 380
		midCap = 60
	case PropClassWarehouse:
		baseMult = 4.5
		capRate = 0.082
		leaseMo = 36
		midArea = 950
		midCap = 120
	default:
		propClass = PropClassRetail
		baseMult = 1.8
		capRate = 0.075
		leaseMo = 24
		midArea = 160
		midCap = 20
	}

	gradeScale := 1.0
	switch grade {
	case CommGradeSmall:
		gradeScale = 0.55
	case CommGradePrime:
		gradeScale = 1.85
	default:
		grade = CommGradeMid
	}

	area := int(math.Round(float64(midArea) * gradeScale))
	capHC := int(math.Round(float64(midCap) * gradeScale))
	if area < 40 {
		area = 40
	}
	if capHC < 8 {
		capHC = 8
	}
	return CommercialSpec{
		PropertyClass:     propClass,
		Grade:             grade,
		PriceMultVs1BR:    baseMult * gradeScale,
		AnnualCapRate:     capRate,
		LeaseMonths:       leaseMo,
		FloorAreaSqm:      area,
		CapacityHeadcount: capHC,
	}
}

// IsSectorCompatibleWithCRE checks whether sectorID can operate out of propClass owned premises.
func IsSectorCompatibleWithCRE(sectorID, propClass string) bool {
	switch propClass {
	case PropClassRetail:
		return sectorID == "consumer" || sectorID == "real_estate" || sectorID == "healthcare"
	case PropClassOffice:
		return sectorID == "tech" || sectorID == "finance" || sectorID == "defense" || sectorID == "real_estate" || sectorID == "legal"
	case PropClassWarehouse:
		return sectorID == "energy" || sectorID == "consumer" || sectorID == "defense"
	default:
		return false
	}
}

// IsBusinessCompatibleWithCRE checks owned-premises compatibility taking archetype into account.
func IsBusinessCompatibleWithCRE(sectorID, archetype, propClass string) bool {
	switch NormalizeBusinessArchetype(archetype) {
	case BizArchetypePrivatePractice:
		return propClass == PropClassOffice || propClass == PropClassRetail
	case BizArchetypeHospitalityVenue, BizArchetypeSmallRetailShop, BizArchetypeConvenienceMiniMart, BizArchetypeSpecialtyCafeChain:
		return propClass == PropClassRetail
	case BizArchetypeTradesContractor:
		return propClass == PropClassWarehouse || propClass == PropClassRetail
	case BizArchetypeSaaSDigital, BizArchetypeAgencyConsultancy:
		return propClass == PropClassOffice
	case BizArchetypeFranchiseUnit:
		return propClass == PropClassRetail || IsSectorCompatibleWithCRE(sectorID, propClass)
	default:
		return IsSectorCompatibleWithCRE(sectorID, propClass)
	}
}

// LifestyleLivingMult returns food/clothing/leisure spending factor for consumption LifestyleTier.
func LifestyleLivingMult(tier string) float64 {
	switch tier {
	case LifestyleFrugal:
		return 0.55
	case LifestyleComfortable:
		return 1.55
	case LifestyleLuxury:
		return 2.65
	case LifestyleUltra:
		return 5.50
	default:
		return 1.00
	}
}

// OffshorePrivateBankMinUSD is the $500K USD threshold unlocking UHNW offshore private-banking yield.
const OffshorePrivateBankMinUSD kernel.Amount = 50_000_000

// ComputeCDAnnualRate returns annualized deposit yield for 3m/12m/36m fixed-term CDs.
func ComputeCDAnnualRate(policyRate float64, tenorMonths int, wealthBonusBps int64) float64 {
	spread := 0.0
	switch tenorMonths {
	case 3:
		spread = -0.004
	case 12:
		spread = 0.002
	case 36:
		spread = 0.008
	}
	rate := policyRate + spread + float64(wealthBonusBps)/30000.0
	return clampApt(rate, 0.005, 0.45)
}

// CDEarlyPenaltyBps returns principal early-break penalty in basis points for a CD tenor.
func CDEarlyPenaltyBps(tenorMonths int) int64 {
	switch tenorMonths {
	case 3:
		return 150
	case 12:
		return 250
	case 36:
		return 400
	default:
		return 200
	}
}

// OffshorePrivateBankYieldRate computes annualized private-banking yield on qualified offshore balances (legacy signature).
func OffshorePrivateBankYieldRate(jurisdiction string, wealthBonusBps int64) float64 {
	base := 0.040
	switch jurisdiction {
	case "CHE":
		base = 0.042
	case "SGP":
		base = 0.046
	case "CYM":
		base = 0.052
	}
	rate := base + float64(wealthBonusBps)/10000.0
	return clampApt(rate, 0.01, 0.085)
}

// OffshorePrivateBankYieldRateFromHost anchors offshore private-bank yields to live host sovereign
// policy and bond yields instead of hardcoded spreads (v2.18.0 V2230 §2.5).
func OffshorePrivateBankYieldRateFromHost(hostPolicyRate, hostBondYield float64, wealthBonusBps int64) float64 {
	base := 0.55*hostPolicyRate + 0.45*hostBondYield
	if base <= 0 {
		base = 0.032
	}
	rate := base + float64(wealthBonusBps)/10000.0
	return clampApt(rate, 0.005, 0.095)
}

// EngelBaseLivingShare computes the empirical non-shelter living share of median formal wage
// obeying Engel's Law (higher food/essentials share in low-GDP economies, lower in high-GDP).
func EngelBaseLivingShare(gdpPerCapitaUSD float64) float64 {
	if gdpPerCapitaUSD <= 0 {
		return 0.23
	}
	logRatio := clampApt(math.Log10(math.Max(gdpPerCapitaUSD, 1000.0)/1000.0), 0.0, 2.0)
	return clampApt(0.41-0.12*logRatio, 0.19, 0.42)
}

// ComputeBaseLivingCostForCountry computes non-shelter consumption cost using Engel's Law
// and dampened local CoL elasticity (avoiding double-counting global price level on top of MedianFormalWage).
func ComputeBaseLivingCostForCountry(scaledMedianWage kernel.Amount, colMult, gdpPerCapitaUSD float64, lifestyleTier string) kernel.Amount {
	if scaledMedianWage <= 0 {
		return 0
	}
	col := clampApt(colMult, 0.50, 2.20)
	colElast := clampApt(1.0+0.18*(col-1.0), 0.90, 1.20)
	share := EngelBaseLivingShare(gdpPerCapitaUSD)
	base := float64(scaledMedianWage) * share * colElast
	amt := kernel.Amount(math.Round(base * LifestyleLivingMult(lifestyleTier)))
	if amt < 0 {
		return 0
	}
	return amt
}

// ComputeBaseLivingCost computes non-shelter consumption cost (BaseLiving * LifestyleMult)
// using dampened local CoL elasticity so global price level is not double-counted.
func ComputeBaseLivingCost(scaledMedianWage kernel.Amount, colMult float64, lifestyleTier string) kernel.Amount {
	if scaledMedianWage <= 0 {
		return 0
	}
	col := clampApt(colMult, 0.50, 2.20)
	colElast := clampApt(1.0+0.18*(col-1.0), 0.90, 1.20)
	base := float64(scaledMedianWage) * 0.23 * colElast
	amt := kernel.Amount(math.Round(base * LifestyleLivingMult(lifestyleTier)))
	if amt < 0 {
		return 0
	}
	return amt
}

// ComputeBase1BRRent computes the benchmark monthly 1BR market rent for a city
// using dampened local rent elasticity so high-income cities aren't double-counted.
func ComputeBase1BRRent(scaledMedianWage kernel.Amount, rentIndex float64) kernel.Amount {
	if scaledMedianWage <= 0 {
		return 0
	}
	ri := clampApt(rentIndex, 0.50, 2.50)
	rentElast := clampApt(math.Pow(ri, 0.38), 0.78, 1.35)
	amt := kernel.Amount(math.Round(float64(scaledMedianWage) * 0.29 * rentElast))
	if amt < 100 {
		amt = 100
	}
	return amt
}

// ComputeHousingMonthlyRent computes monthly shelter rent or utility share for mode/tier (0 for owned primary).
func ComputeHousingMonthlyRent(scaledMedianWage kernel.Amount, rentIndex float64, mode, tier string, employed, isLowIncome bool) kernel.Amount {
	base1BR := ComputeBase1BRRent(scaledMedianWage, rentIndex)
	switch mode {
	case HousingOwnedPrimary, HousingEmergency:
		return 0
	case HousingParents:
		if employed && isLowIncome {
			r, _ := kernel.MulDiv(base1BR, 8, 100)
			return r
		}
		return 0
	case HousingRoommates:
		multBps := int64(50)
		if rentIndex > 1.40 {
			multBps = 55
		}
		r, _ := kernel.MulDiv(base1BR, multBps, 100)
		return r
	case HousingCamperVan, HousingLiveaboardSailboat, HousingOffGridCabin, HousingIntentionalCohousing:
		if spec, ok := LookupAlternativeDwellingSpec(mode); ok {
			return kernel.Amount(math.Round(float64(base1BR) * spec.RentFactorOf1BR))
		}
		return base1BR
	default: // HousingRent
		spec := LookupResidentialTier(tier)
		return kernel.Amount(math.Round(float64(base1BR) * spec.RentMult))
	}
}

// ComputeOvercrowdedSlots returns how many dependent minors exceed the shelter's child capacity.
func ComputeOvercrowdedSlots(mode, tier string, minorChildCount int) int {
	if minorChildCount <= 0 {
		return 0
	}
	var childCap int
	switch mode {
	case HousingParents, HousingRoommates, HousingEmergency, HousingCamperVan, HousingLiveaboardSailboat:
		childCap = 0
	case HousingOffGridCabin:
		childCap = 1
	case HousingIntentionalCohousing:
		childCap = 2
	default:
		childCap = LookupResidentialTier(tier).ChildCap
	}
	if minorChildCount > childCap {
		return minorChildCount - childCap
	}
	return 0
}

// EstimatePropertyMarketQuote computes market price, estimated gross monthly rent, floor area (sqm), and staff capacity.
func EstimatePropertyMarketQuote(scaledMedianWage kernel.Amount, rentIndex, propIndex float64, propClass, tierOrGrade string) (price, estMonthlyRent kernel.Amount, floorSqm, capHeadcount int) {
	propClass = NormalizePropertyClass(propClass)
	base1BRRent := ComputeBase1BRRent(scaledMedianWage, rentIndex)
	ri := math.Max(clampApt(rentIndex, 0.50, 2.50), 0.25)
	pi := clampApt(propIndex, 0.45, 3.50)

	base1BRPrice := float64(base1BRRent) * 12.0 * 18.5 * (pi / ri)
	if IsCommercialPropertyClass(propClass) {
		cs := LookupCommercialSpec(propClass, tierOrGrade)
		price = kernel.Amount(math.Round(base1BRPrice * cs.PriceMultVs1BR))
		if price < 100 {
			price = 100
		}
		grossAnnual := float64(price) * cs.AnnualCapRate
		estMonthlyRent = kernel.Amount(math.Round(grossAnnual / 12.0))
		if estMonthlyRent < 100 {
			estMonthlyRent = 100
		}
		return price, estMonthlyRent, cs.FloorAreaSqm, cs.CapacityHeadcount
	}
	if IsMultifamilyPropertyClass(propClass) {
		ms := LookupMultifamilySpec(tierOrGrade)
		price = kernel.Amount(math.Round(base1BRPrice * ms.PriceMultVs1BR))
		if price < 100 {
			price = 100
		}
		grossAnnual := float64(price) * ms.AnnualCapRate
		estMonthlyRent = kernel.Amount(math.Round(grossAnnual / 12.0))
		if estMonthlyRent < 100 {
			estMonthlyRent = 100
		}
		return price, estMonthlyRent, ms.FloorAreaSqm, ms.CapacityHeadcount
	}
	if IsLandAgriPropertyClass(propClass) {
		ls := LookupLandAgriSpec(tierOrGrade)
		price = kernel.Amount(math.Round(base1BRPrice * ls.PriceMultVs1BR))
		if price < 100 {
			price = 100
		}
		grossAnnual := float64(price) * ls.AnnualCapRate
		estMonthlyRent = kernel.Amount(math.Round(grossAnnual / 12.0))
		if estMonthlyRent < 100 {
			estMonthlyRent = 100
		}
		return price, estMonthlyRent, ls.FloorAreaSqm, ls.CapacityHeadcount
	}

	rs := LookupResidentialTier(tierOrGrade)
	estMonthlyRent = kernel.Amount(math.Round(float64(base1BRRent) * rs.RentMult))
	price = kernel.Amount(math.Round(float64(estMonthlyRent) * 12.0 * 18.5 * (pi / ri)))
	if price < 100 {
		price = 100
	}
	areaMult := clampApt(1.30-0.12*pi, 0.85, 1.30)
	floorSqm = int(math.Round(rs.BaseAreaSqm * areaMult))
	if floorSqm < 24 {
		floorSqm = 24
	}
	return price, estMonthlyRent, floorSqm, rs.AdultCap + rs.ChildCap
}

// ComputePropertyCurrentValue computes live Condition- and Renovation-adjusted value from BaselinePropertyIndex -> cityPropIndex.
func ComputePropertyCurrentValue(prop PropertyComponent, cityPropIndex float64) kernel.Amount {
	return ComputePropertyCurrentValueWithCPI(prop, cityPropIndex, 1.0)
}

// ComputePropertyCurrentValueWithCPI computes live Condition-, Renovation-, PropertyIndex-, and CPI-adjusted property value.
func ComputePropertyCurrentValueWithCPI(prop PropertyComponent, cityPropIndex, countryCPIIndex float64) kernel.Amount {
	baseVal := prop.MarketValueBasis
	if baseVal <= 0 {
		baseVal = prop.PurchasePrice
	}
	if baseVal <= 0 {
		return prop.CurrentValue
	}
	baseIdx := prop.BaselinePropertyIndex
	if baseIdx <= 0 {
		baseIdx = cityPropIndex
	}
	if baseIdx <= 0 {
		baseIdx = 1.0
	}
	curIdx := cityPropIndex
	if curIdx <= 0 {
		curIdx = baseIdx
	}
	ratio := clampApt(curIdx/baseIdx, 0.35, 4.0)

	baseCPI := prop.BaselineCPIIndex
	if baseCPI <= 0 {
		baseCPI = 1.0
	}
	curCPI := countryCPIIndex
	if curCPI <= 0 || math.IsNaN(curCPI) || math.IsInf(curCPI, 0) {
		curCPI = baseCPI
	}
	cpiRatio := curCPI / baseCPI
	if cpiRatio <= 0 || math.IsNaN(cpiRatio) || math.IsInf(cpiRatio, 0) {
		cpiRatio = 1.0
	}
	cpiRatio = clampApt(cpiRatio, 0.25, 1000.0)

	cond := prop.Condition
	if cond <= 0 {
		cond = 100.0
	}
	condMult := 0.70 + 0.30*(clampApt(cond, 0, 100)/100.0)

	renoBonus := 0.0
	switch prop.RenovationLevel {
	case 1:
		renoBonus = 0.11
	case 2:
		renoBonus = 0.20
	}
	if renoBonus > 0 && prop.RenovationAgeMonths > 0 {
		fade := clampApt(1.0-float64(prop.RenovationAgeMonths)/180.0, 0.0, 1.0)
		renoBonus *= fade
	}
	distressMult := 1.0
	if prop.DistressedPurchase && prop.RenovationLevel == 0 {
		// Unrehabilitated fixer-upper carries structural discount until renovation completes.
		distressMult = 0.90
	}
	rezoneMult := 1.0 + clampApt(float64(prop.RezonedBonusBps)/10_000.0, 0.0, 0.60)
	bioMult := 1.0 + clampApt(float64(prop.BiologicalGrowthBps)/10_000.0, 0.0, 1.20)
	roomLiftMult := 1.0 + PropertyRoomsAppraisalLift(prop.Rooms)

	val := kernel.Amount(math.Round(float64(baseVal) * ratio * cpiRatio * condMult * (1.0 + renoBonus) * distressMult * rezoneMult * bioMult * roomLiftMult))
	if val < 100 {
		val = 100
	}
	return val
}

// PropertyRenovationRentMult returns rental yield factor combining Condition penalty (<50) and Renovation premium.
func PropertyRenovationRentMult(condition float64, renoLevel, renoAgeMonths int) float64 {
	cond := condition
	if cond <= 0 {
		cond = 100.0
	}
	condFactor := 1.0
	if cond < 50 {
		// Linearly 0.85 at Cond=50 down to 0.65 at Cond=0.
		condFactor = 0.65 + 0.20*(clampApt(cond, 0, 50)/50.0)
	}
	renoMult := 0.0
	switch renoLevel {
	case 1:
		renoMult = 0.12
	case 2:
		renoMult = 0.22
	}
	if renoMult > 0 && renoAgeMonths > 0 {
		renoMult *= clampApt(1.0-float64(renoAgeMonths)/180.0, 0.0, 1.0)
	}
	return condFactor * (1.0 + renoMult)
}

// ComputePropertyRepairCost returns restoration fee to bring Condition from prop.Condition -> 100.
func ComputePropertyRepairCost(currentValue kernel.Amount, condition float64) kernel.Amount {
	if currentValue <= 0 {
		return 0
	}
	cond := clampApt(condition, 0, 100)
	if cond >= 100 {
		return 0
	}
	frac := ((100.0 - cond) / 100.0) * 0.06
	cost := kernel.Amount(math.Round(float64(currentValue) * frac))
	if cost < 100 {
		cost = 100
	}
	return cost
}

// ComputePropertyRenovationCost returns capital cost to upgrade RenovationLevel (0->1: 8%, 1->2: 15%).
func ComputePropertyRenovationCost(currentValue kernel.Amount, currentLevel int) kernel.Amount {
	if currentValue <= 0 || currentLevel >= 2 {
		return 0
	}
	bps := int64(8)
	if currentLevel == 1 {
		bps = 15
	}
	amt, _ := kernel.MulDiv(currentValue, bps, 100)
	return amt
}

// CountryAnnualPropertyTaxRate returns the empirical effective annual residential property tax rate
// localized by ISO3 / region (OECD Revenue Statistics / Tax Foundation), avoiding US-rate overcharges in EU/Asia.
func CountryAnnualPropertyTaxRate(iso3, region string) float64 {
	switch iso3 {
	case "USA":
		return 0.0110 // ~1.10%/yr US effective residential rate
	case "CAN":
		return 0.0095
	case "GBR", "JPN", "KOR", "ISR":
		return 0.0055
	case "DEU", "AUT":
		return 0.0020 // German Grundsteuer ~0.15-0.25%/yr (fixes 10x Berlin overcharge)
	case "CHE", "SGP", "HKG", "ARE", "SAU", "QAT", "KWT", "BHR", "OMN":
		return 0.0015
	case "FRA", "ESP", "ITA", "NLD", "BEL", "SWE", "NOR", "DNK", "FIN", "POL", "CZE", "PRT", "IRL", "GRC":
		return 0.0035
	case "IND", "NGA", "BRA", "MEX", "TUR", "RUS", "CHN", "IDN", "VNM", "THA", "PHL", "EGY", "PAK", "BGD":
		return 0.0025
	}
	switch region {
	case "north_america":
		return 0.0095
	case "europe", "western_europe", "northern_europe", "southern_europe", "eastern_europe":
		return 0.0030
	case "mena", "middle_east":
		return 0.0015
	case "south_asia", "sub_saharan_africa", "southeast_asia", "latin_america":
		return 0.0025
	default:
		return 0.0045
	}
}

// ComputeMonthlyPropertyCarryForCountry returns localized monthly PropertyTax + BuildingInsurance outflow.
func ComputeMonthlyPropertyCarryForCountry(currentValue kernel.Amount, iso3, region string, taxRate float64, propClass string) (propTax, insCost kernel.Amount) {
	if currentValue <= 0 {
		return 0, 0
	}
	if iso3 == "" && region == "" {
		return ComputeMonthlyPropertyCarry(currentValue, taxRate, propClass)
	}
	annRate := CountryAnnualPropertyTaxRate(iso3, region)
	var insBps int64 = 4
	switch {
	case IsLandAgriPropertyClass(propClass):
		annRate *= 0.45
		insBps = 1
	case IsMultifamilyPropertyClass(propClass):
		annRate *= 1.15
		insBps = 5
	case IsCommercialPropertyClass(propClass):
		annRate *= 1.35
		insBps = 4
	}
	monthlyRate := annRate / 12.0
	taxBps100k := int64(math.Round(monthlyRate * 100_000.0))
	if taxBps100k < 1 {
		taxBps100k = 1
	}
	propTax, _ = kernel.MulDiv(currentValue, taxBps100k, 100_000)
	insCost, _ = kernel.MulDiv(currentValue, insBps, 10_000)
	return propTax, insCost
}

// ComputeMonthlyPropertyCarry returns monthly PropertyTax + BuildingInsurance outflow for a property.
func ComputeMonthlyPropertyCarry(currentValue kernel.Amount, taxRate float64, propClass string) (propTax, insCost kernel.Amount) {
	if currentValue <= 0 {
		return 0, 0
	}
	var taxBps, insBps int64
	switch {
	case IsLandAgriPropertyClass(propClass):
		taxBps = 5 // ~0.60%/yr agricultural assessment
		insBps = 1
	case IsMultifamilyPropertyClass(propClass):
		taxBps = 13
		if taxRate > 0.25 {
			taxBps = 16
		}
		insBps = 5
	default:
		taxBps = 11 // ~0.11%/mo (~1.32%/yr)
		if taxRate > 0.25 {
			taxBps = 14
		}
		if IsCommercialPropertyClass(propClass) {
			taxBps += 4
		}
		insBps = 4
	}
	propTax, _ = kernel.MulDiv(currentValue, taxBps, 10_000)
	insCost, _ = kernel.MulDiv(currentValue, insBps, 10_000)
	return propTax, insCost
}

// ComputeBusinessPremisesRent computes market commercial premises rent for a business entity.
func ComputeBusinessPremisesRent(scaledMedianWage kernel.Amount, rentIndex float64, headcount int, sectorID string) kernel.Amount {
	if scaledMedianWage <= 0 {
		return 0
	}
	base1BR := ComputeBase1BRRent(scaledMedianWage, rentIndex)
	hc := headcount
	if hc < 1 {
		hc = 1
	}
	sectorMult := 1.00
	switch sectorID {
	case "consumer", "real_estate":
		sectorMult = 1.15
	case "energy", "defense":
		sectorMult = 0.90
	}
	// Calibrated so solo founder pays ~0.145x Base1BR and scales linearly without bankrupting early micro-firms.
	rent := float64(base1BR) * (0.12 + 0.025*float64(hc)) * sectorMult
	amt := kernel.Amount(math.Round(rent))
	if amt < 100 {
		amt = 100
	}
	return amt
}

// FinancialInclusionCreditAdjustment translates World Bank Global Findex AccountOwnershipRate (0..1)
// into formal banking underwriting friction: neutral for high-inclusion markets (>= 0.80 or unset legacy 0),
// tighter down-payment requirements (+0..+15pp), higher risk spreads (+0..+3.5%), and lower credit limits (0.50..1.00)
// in underbanked economies (v2.2.0 Schema v3 D2).
func FinancialInclusionCreditAdjustment(accountOwnershipRate float64) (minDownPctAdd int64, rateSpreadAdd float64, limitMult float64) {
	if accountOwnershipRate <= 0 || accountOwnershipRate >= 0.80 {
		return 0, 0.0, 1.0
	}
	gap := clampApt((0.80-accountOwnershipRate)/0.65, 0.0, 1.0)
	minDownPctAdd = int64(math.Round(gap * 15.0))
	rateSpreadAdd = gap * 0.035
	limitMult = clampApt(1.0-gap*0.50, 0.50, 1.0)
	return minDownPctAdd, rateSpreadAdd, limitMult
}

// CreditScoreRateSpread maps credit score 300..850 to a smooth continuous borrower risk spread (v2.18.0 H5).
func CreditScoreRateSpread(creditScore float64) float64 {
	return SmoothCreditScoreRateSpread(creditScore)
}

// ComputeMortgageAnnualRate calculates initial AnnualRate, BaseSpread above PolicyRate, and PMISpread.
func ComputeMortgageAnnualRate(policyRate, creditScore float64, propClass string, isPrimary bool, rateType string, termMonths int, ltv, macroCreditSpread float64) (annualRate, baseSpread, pmiSpread float64) {
	productSpread := 0.024 // 20y fixed
	if rateType == RateTypeVariable {
		productSpread = 0.013
	} else {
		switch termMonths {
		case 180:
			productSpread = 0.021
		case 360:
			productSpread = 0.027
		}
	}
	purposePremium := 0.0
	if IsCommercialPropertyClass(propClass) {
		purposePremium = 0.0125
	} else if IsIncomeOnlyPropertyClass(propClass) {
		purposePremium = 0.0095
	} else if !isPrimary {
		purposePremium = 0.0075
	}
	if isPrimary && !IsIncomeOnlyPropertyClass(propClass) && ltv > 0.8001 {
		pmiSpread = 0.005
	}
	baseSpread = productSpread + CreditScoreRateSpread(creditScore) + purposePremium + macroCreditSpread
	annualRate = clampApt(policyRate+baseSpread+pmiSpread, 0.02, 0.48)
	return annualRate, baseSpread, pmiSpread
}

// ComputeAutoLoanAnnualRate computes APR for secured auto loans.
func ComputeAutoLoanAnnualRate(policyRate, creditScore, macroCreditSpread float64) (annualRate, baseSpread float64) {
	baseSpread = 0.030 + CreditScoreRateSpread(creditScore) + macroCreditSpread
	annualRate = clampApt(policyRate+baseSpread, 0.03, 0.52)
	return annualRate, baseSpread
}

// ComputeCreditLineAnnualRate computes APR for revolving unsecured personal credit lines.
func ComputeCreditLineAnnualRate(policyRate, creditScore, macroCreditSpread float64) (annualRate, baseSpread float64) {
	baseSpread = 0.095 + CreditScoreRateSpread(creditScore) + macroCreditSpread
	annualRate = clampApt(policyRate+baseSpread, 0.06, 0.58)
	return annualRate, baseSpread
}

// Securities-Backed Line of Credit (SBLOC) collateral LTV and pricing parameters (v0.20.5).
const (
	SBLOCMaxDrawLTV    = 0.50
	SBLOCMarginCallLTV = 0.70
	SBLOCBaseSpread    = 0.015
	// SBLOCMinCollateralUSD is $10,000 in USD minor units required to open an SBLOC facility.
	SBLOCMinCollateralUSD kernel.Amount = 1_000_000
)

// ComputeSBLOCAnnualRate calculates variable SBLOC APR (policy rate + 1.5% prime wealth spread + macro credit spread).
func ComputeSBLOCAnnualRate(policyRate, macroCreditSpread float64) (annualRate, baseSpread float64) {
	baseSpread = SBLOCBaseSpread + math.Max(0, macroCreditSpread)
	annualRate = clampApt(policyRate+baseSpread, 0.025, 0.30)
	return annualRate, baseSpread
}

// ComputeSBLOCMonthlyPayment computes the interest-only monthly servicing obligation on an active SBLOC draw.
func ComputeSBLOCMonthlyPayment(balance kernel.Amount, annualRate float64) kernel.Amount {
	if balance <= 0 {
		return 0
	}
	interest := MonthlyLoanInterest(balance, annualRate)
	if interest < 1 {
		return 1
	}
	return interest
}

// ComputeSBLOCMaxLimit returns the 50% LTV borrowing capacity on eligible unlocked portfolio collateral.
func ComputeSBLOCMaxLimit(eligibleCollateralLocal kernel.Amount) kernel.Amount {
	if eligibleCollateralLocal <= 0 {
		return 0
	}
	lim, err := kernel.MulDiv(eligibleCollateralLocal, 5_000, 10_000)
	if err != nil || lim < 0 {
		return 0
	}
	return lim
}

// ComputeSBLOCLTV returns current principal / eligible collateral LTV ratio in [0, +Inf).
func ComputeSBLOCLTV(remainingPrincipal, eligibleCollateralLocal kernel.Amount) float64 {
	if remainingPrincipal <= 0 {
		return 0
	}
	if eligibleCollateralLocal <= 0 {
		return 1.0
	}
	return float64(remainingPrincipal) / float64(eligibleCollateralLocal)
}

// ComputeCreditLineLimit computes revolving credit limit from qualifying income and credit tier.
func ComputeCreditLineLimit(scaledMedianWage kernel.Amount, creditScore float64, monthlyQualifyingIncome kernel.Amount) kernel.Amount {
	if creditScore < 560 {
		return 0
	}
	tierMult := 2.0
	switch {
	case creditScore >= 760:
		tierMult = 6.0
	case creditScore >= 700:
		tierMult = 4.5
	case creditScore >= 640:
		tierMult = 3.0
	}
	capByCS := kernel.Amount(math.Round(float64(scaledMedianWage) * tierMult))
	capByInc := kernel.Amount(math.Round(float64(monthlyQualifyingIncome) * 4.0))
	limit := min(capByCS, capByInc)
	if limit < 0 {
		return 0
	}
	return limit
}

// ComputeCreditLineMinPayment computes minimum monthly payment on balance (max(interest + 3% balance, minFloor)).
func ComputeCreditLineMinPayment(balance kernel.Amount, annualRate float64, scaledMedianWage kernel.Amount) kernel.Amount {
	if balance <= 0 {
		return 0
	}
	interest := MonthlyLoanInterest(balance, annualRate)
	principalPay, _ := kernel.MulDiv(balance, 3, 100)
	if principalPay < 100 && balance >= 100 {
		principalPay = 100
	}
	minFloor := kernel.Amount(2500)
	if scaledMedianWage > 0 {
		if fl := scaledMedianWage / 160; fl > 0 && fl < minFloor {
			minFloor = fl
		}
	}
	pmt := interest + principalPay
	if pmt < minFloor {
		pmt = minFloor
	}
	if pmt > balance+interest {
		pmt = balance + interest
	}
	return pmt
}

// AmortizedMonthlyPayment computes exact deterministic level monthly payment over termMonths at annualRate.
func AmortizedMonthlyPayment(principal kernel.Amount, annualRate float64, termMonths int) kernel.Amount {
	if principal <= 0 || termMonths <= 0 {
		return 0
	}
	r := clampApt(annualRate, 0.0, 0.80) / 12.0
	if r <= 1e-7 {
		return (principal + kernel.Amount(termMonths-1)) / kernel.Amount(termMonths)
	}
	pow := math.Pow(1.0+r, float64(termMonths))
	if pow <= 1.0 || math.IsInf(pow, 0) || math.IsNaN(pow) {
		return principal / kernel.Amount(termMonths)
	}
	pmt := kernel.Amount(math.Round(float64(principal) * (r * pow) / (pow - 1.0)))
	if pmt < 1 {
		pmt = 1
	}
	return pmt
}

// MonthlyLoanInterest computes single-month accrued interest using 128-bit MulDiv.
func MonthlyLoanInterest(remainingPrincipal kernel.Amount, annualRate float64) kernel.Amount {
	if remainingPrincipal <= 0 || annualRate <= 0 {
		return 0
	}
	rateMicros := int64(math.Round(clampApt(annualRate, 0, 1.0) / 12.0 * 1_000_000.0))
	interest, err := kernel.MulDiv(remainingPrincipal, rateMicros, 1_000_000)
	if err != nil {
		return 0
	}
	return interest
}

// NormalizePropertyDefaults fills v0.15.0 / v0.20.4 zero-values safely for legacy or newly initialized PropertyComponents.
func NormalizePropertyDefaults(prop *PropertyComponent, cityPropIndex float64) {
	if prop == nil {
		return
	}
	prop.PropertyClass = NormalizePropertyClass(prop.PropertyClass)
	if prop.PropertyTier == "" {
		switch {
		case IsCommercialPropertyClass(prop.PropertyClass):
			prop.PropertyTier = CommGradeMid
		case IsMultifamilyPropertyClass(prop.PropertyClass):
			prop.PropertyTier = MFGrade4Plex
		case IsLandAgriPropertyClass(prop.PropertyClass):
			prop.PropertyTier = LandGradeSmallPlot
		default:
			prop.PropertyTier = Tier1BR
		}
	}
	if prop.MarketValueBasis <= 0 && prop.PurchasePrice > 0 {
		if prop.DistressedPurchase {
			prop.MarketValueBasis, _ = kernel.MulDiv(prop.PurchasePrice, 100, 75)
		} else {
			prop.MarketValueBasis = prop.PurchasePrice
		}
	}
	if IsMultifamilyPropertyClass(prop.PropertyClass) {
		ms := LookupMultifamilySpec(prop.PropertyTier)
		if prop.TotalUnits <= 0 {
			prop.TotalUnits = ms.Units
		}
		if prop.OccupiedUnits <= 0 {
			prop.OccupiedUnits = prop.TotalUnits
		}
		if prop.OccupiedUnits > prop.TotalUnits {
			prop.OccupiedUnits = prop.TotalUnits
		}
	}
	prop.UseMode = NormalizePropertyUseMode(*prop)
	prop.IsPrimary = prop.UseMode == PropUsePrimary
	if prop.BaselinePropertyIndex <= 0 {
		if cityPropIndex > 0 {
			prop.BaselinePropertyIndex = cityPropIndex
		} else {
			prop.BaselinePropertyIndex = 1.0
		}
	}
	if prop.Condition <= 0 {
		prop.Condition = 100.0
	}
	if prop.RentAskMult <= 0 {
		prop.RentAskMult = 1.0
	}
	if prop.CapacityHeadcount <= 0 {
		switch {
		case IsCommercialPropertyClass(prop.PropertyClass):
			prop.CapacityHeadcount = LookupCommercialSpec(prop.PropertyClass, prop.PropertyTier).CapacityHeadcount
		case IsMultifamilyPropertyClass(prop.PropertyClass):
			prop.CapacityHeadcount = LookupMultifamilySpec(prop.PropertyTier).CapacityHeadcount
		case IsLandAgriPropertyClass(prop.PropertyClass):
			prop.CapacityHeadcount = LookupLandAgriSpec(prop.PropertyTier).CapacityHeadcount
		default:
			rs := LookupResidentialTier(prop.PropertyTier)
			prop.CapacityHeadcount = rs.AdultCap + rs.ChildCap
		}
	}
}

// ComputeMortgageUnderwritingOdds returns CFPB HMDA-calibrated smooth logistic underwriting approval odds
// (FICO >= 740 ~96%, 620-659 ~70%, 580-619 ~48%, depressed by high DTI, high LTV, and credit crises).
func ComputeMortgageUnderwritingOdds(creditScore, dtiRatio, ltv float64, creditCrisis bool) LogOddsResult {
	var factors []LogOddsFactor
	factors = append(factors, LogOddsFactor{
		LabelKey:     "modern.odds.credit_score",
		LogOddsDelta: clampApt((creditScore-660.0)*0.024, -2.10, 2.40),
	})
	if dtiRatio > 0.30 {
		factors = append(factors, LogOddsFactor{
			LabelKey:     "modern.odds.dti_ratio",
			LogOddsDelta: -clampApt((dtiRatio-0.30)*7.5, 0, 1.50),
		})
	}
	if ltv > 0.80 {
		factors = append(factors, LogOddsFactor{
			LabelKey:     "modern.odds.ltv_ratio",
			LogOddsDelta: -clampApt((ltv-0.80)*3.5, 0, 0.70),
		})
	}
	if creditCrisis {
		factors = append(factors, LogOddsFactor{
			LabelKey:     "modern.odds.credit_shock",
			LogOddsDelta: -0.85,
		})
	}
	return ComputeLogOdds(0.84, factors, 0.20, 0.99)
}

// SortedLoanIDsForActor returns canonically sorted alive KindLoan EntityIDs owed by actorID.
func SortedLoanIDsForActor(ws *kernel.WorldState, actorID kernel.EntityID) []kernel.EntityID {
	if ws == nil || ws.Graph == nil || actorID == 0 {
		return nil
	}
	var ids []kernel.EntityID
	for _, e := range ws.Graph.Outgoing(actorID, kernel.RelOwes) {
		ent := ws.Entities.Get(e.To)
		if ent != nil && ent.Alive && ent.Kind == kernel.KindLoan {
			ids = append(ids, ent.ID)
		}
	}
	slices.SortFunc(ids, cmp.Compare)
	return ids
}
