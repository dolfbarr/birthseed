package sim

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

// VisaMatrixFilter configures filtering and sorting for the read-only 186-country Visa & Mobility Matrix.
type VisaMatrixFilter struct {
	Region           string // "" | "europe" | "asia" | "africa" | "americas" | "mena" | "oceania"
	VisaMode         string // "all" | "free_movement" | "dnv" | "golden" | "zero_tax" | "dual_cit" | "eligible_now"
	MinSkilledOdds   float64
	MaxIncomeTaxRate float64
	SearchQuery      string
	SortBy           string // "odds" | "tax" | "col" | "upfront" | "nat_years" | "name"
}

// VisaMatrixRow summarizes one sovereign country's live mobility, visa odds, tax, and rights profile.
type VisaMatrixRow struct {
	ISO3                string
	CountryName         string
	Region              string
	PrimaryCityDefID    string
	PrimaryCityName     string
	VisaStatus          string
	VisaStatusText      string
	BlocName            string
	BestVisaKind        string
	SkilledOddsPct      int
	DNVEligible         bool
	DNVMinIncomeUSD     kernel.Amount
	DNVOddsPct          int
	GoldenVisaMinUSD    kernel.Amount
	GoldenAllowsRE      bool
	AsylumEligible      bool
	AsylumOddsPct       int
	IncomeTaxPct        float64
	CapGainsTaxPct      float64
	ExpatRegimeText     string
	IsTerritorialOrZero bool
	DualCitAllowed      bool
	NaturalizationYears int
	HostLangName        string
	HostLangFluency     int
	EnglishTier         string
	COLMult             float64
	UpfrontCostUSD      kernel.Amount
	UpfrontCostText     string
	CanAfford           bool
	EligibleNow         bool
	SameSexUnionTier    string
	GenderLGRTier       string
	CivicTrack          string
	ActiveSanctions     bool
	IsCurrentCountry    bool
}

// VisaMatrixView is the read-only output of QueryVisaMatrix.
type VisaMatrixView struct {
	TotalCountries   int
	MatchedCountries int
	PassportISO3s    []string
	CurrentISO3      string
	Rows             []VisaMatrixRow
}

// CityComparisonColumn summarizes one active or SimLOD city projected through live economy rules.
type CityComparisonColumn struct {
	CityDefID             string
	CityName              string
	CountryISO3           string
	CountryName           string
	IsCurrent             bool
	Currency              kernel.ResourceID
	CurrencySymbol        string
	MedianMonthlyWageUSD  kernel.Amount
	EstActorGrossUSD      kernel.Amount
	EstEffectiveTaxPct    float64
	EstUSResidualTaxUSD   kernel.Amount
	EstMonthlyRentUSD     kernel.Amount
	EstMonthlyLivingUSD   kernel.Amount
	EstNetMonthlySaveUSD  kernel.Amount
	COLDeltaPct           int
	RentIndex             float64
	StabilityScore        int
	RuleOfLaw             int
	InflationPct          float64
	HealthcareTier        string
	VisaStatusText        string
	UpfrontMoveCostUSD    kernel.Amount
	CanAffordMove         bool
	HostLangSummary       string
	TimezoneDeltaHours    int
	RemoteSyncPenaltyText string
	SeismicHazardPct      int
	FloodHazardPct        int
	WildfireHazardPct     int
	HomicidePer100K       float64
	DistanceText          string
}

// CityComparisonView is the read-only output of QueryCityComparison.
type CityComparisonView struct {
	ActiveCityDefID string
	Columns         []CityComparisonColumn
}

// TaxFIRESimParams configures the zero-mutation Tax & FIRE Retirement Simulator.
type TaxFIRESimParams struct {
	TargetAnnualSpendUSD kernel.Amount // 0 = default from live QueryCashflow * 12
	SafeWithdrawalPct    float64       // default 4.0 (clamped 2.5..6.0)
	ExpectedRealReturn   float64       // default 0.05 (clamped 0.01..0.12)
	WrapperStrategy      string        // "max_wrapper" | "taxable_only" | "balanced"
	IncludeStatePension  bool
	AssumeExpatRegime    bool
	CompareISO3s         []string // up to 2 comparison jurisdictions (default: ARE, PRT/SGP)
}

// FIREProjectionPoint is one 5-year compounding checkpoint in the FIRE trajectory.
type FIREProjectionPoint struct {
	AgeYears           int
	Year               int
	TaxableBalanceUSD  kernel.Amount
	WrapperBalanceUSD  kernel.Amount
	TotalPortfolioUSD  kernel.Amount
	SafeAnnualDrawUSD  kernel.Amount
	StatePensionAnnUSD kernel.Amount
	FIREDone           bool
}

// TaxJurisdictionCompareRow compares one jurisdiction's annual tax burden and relocation break-even.
type TaxJurisdictionCompareRow struct {
	ISO3                string
	CountryName         string
	IsCurrent           bool
	EffectivePITPct     float64
	EffectiveCGTPct     float64
	USCBTResidualAnnUSD kernel.Amount
	AnnualTaxTotalUSD   kernel.Amount
	AnnualTaxSavingsUSD kernel.Amount
	ExitAndMoveCostUSD  kernel.Amount
	BreakEvenYears      float64
	ExpatRegimeSummary  string
	ProjectedFIREAge    int
}

// TaxFIRESimView is the read-only output of QueryTaxFIRESimulation.
type TaxFIRESimView struct {
	CurrentAge             int
	CurrentNetWorthUSD     kernel.Amount
	CurrentInvestableUSD   kernel.Amount
	CurrentRetirementUSD   kernel.Amount
	AnnualGrossIncomeUSD   kernel.Amount
	AnnualSavingsUSD       kernel.Amount
	TargetAnnualSpendUSD   kernel.Amount
	SafeWithdrawalPct      float64
	ExpectedRealReturnPct  float64
	WrapperStrategy        string
	IncludeStatePension    bool
	AssumeExpatRegime      bool
	FINumberUSD            kernel.Amount
	FIProgressPct          int
	ProjectedFIREAge       int
	YearsToFIRE            int
	StatePensionStartAge   int
	ProjectedPensionAnnUSD kernel.Amount
	WrapperTaxAlphaUSD     kernel.Amount
	IsUSCitizen            bool
	USFEIEAnnualCapUSD     kernel.Amount
	Trajectory             []FIREProjectionPoint
	Jurisdictions          []TaxJurisdictionCompareRow
}

// projectCountryAndCityReadOnly synthesizes stack-allocated CountryComponent and CityComponent from
// active entities or SimLOD cohorts without mutating WorldState or promoting any entity.
func (e *Engine) projectCountryAndCityReadOnly(lang, cityDefID string) (modern.CityComponent, modern.CountryComponent, string, string, bool) {
	if e == nil || e.State == nil {
		return modern.CityComponent{}, modern.CountryComponent{}, "", "", false
	}
	ws := e.State
	// Fast path: live active city entity.
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive || cEnt.DefID != cityDefID {
			continue
		}
		ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
		if !okCi {
			continue
		}
		ctryEnt := ws.Entities.Get(ci.CountryID)
		if ctryEnt == nil {
			continue
		}
		cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctryEnt, e.Components, modern.CompCountry)
		if !okCC {
			continue
		}
		return ci, cc, e.RenderTextRef(lang, cEnt.NameRef), e.RenderTextRef(lang, ctryEnt.NameRef), true
	}

	// Fallback: SimLOD read-only projection (zero promotion).
	poolEnt := e.findSimLODPool()
	if poolEnt == nil {
		return modern.CityComponent{}, modern.CountryComponent{}, "", "", false
	}
	lod, okLOD, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD)
	if !okLOD {
		return modern.CityComponent{}, modern.CountryComponent{}, "", "", false
	}
	var matchCity *modern.SimLODCity
	for i := range lod.Cities {
		if lod.Cities[i].ID == cityDefID {
			matchCity = &lod.Cities[i]
			break
		}
	}
	if matchCity == nil {
		return modern.CityComponent{}, modern.CountryComponent{}, "", "", false
	}
	var matchCountry *modern.SimLODCountry
	for i := range lod.Countries {
		if strings.EqualFold(lod.Countries[i].ISO3, matchCity.CountryISO3) {
			matchCountry = &lod.Countries[i]
			break
		}
	}
	if matchCountry == nil {
		return modern.CityComponent{}, modern.CountryComponent{}, "", "", false
	}
	cc := simLODCountryToComponent(ws, e.Components, *matchCountry)
	ci := modern.CityComponent{
		CountryID:             matchCountry.EntityID,
		Population:            matchCity.Population,
		RentIndex:             max(matchCity.RentIndex, 0.2),
		PropertyIndex:         max(matchCity.PropertyIndex, 0.2),
		CostOfLivingMult:      max(matchCity.CostOfLivingMult, 0.2),
		MedianFormalWage:      max(matchCity.MedianFormalWage, 50_000),
		MonthlyDepthUSD:       matchCity.MonthlyDepthUSD,
		Latitude:              matchCity.Latitude,
		SeismicAnnualProb:     matchCity.SeismicAnnualProb,
		FloodAnnualProb:       matchCity.FloodAnnualProb,
		DroughtHeatAnnualProb: matchCity.DroughtHeatAnnualProb,
	}
	cityName := matchCity.NameEN
	ctryName := matchCountry.NameEN
	if lang == "ru" {
		if matchCity.NameRU != "" {
			cityName = matchCity.NameRU
		}
		if matchCountry.NameRU != "" {
			ctryName = matchCountry.NameRU
		}
	}
	return ci, cc, cityName, ctryName, true
}

func simLODCountryToComponent(ws *kernel.WorldState, reg *kernel.ComponentRegistry, lc modern.SimLODCountry) modern.CountryComponent {
	if lc.Promoted && lc.EntityID != 0 && ws != nil {
		if cEnt := ws.Entities.Get(lc.EntityID); cEnt != nil {
			if liveCC, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, reg, modern.CompCountry); ok {
				return liveCC
			}
		}
	}
	ccy := kernel.ResourceID(strings.ToLower(strings.TrimSpace(lc.CurrencyCode)))
	if ccy == "" {
		ccy = kernel.ReserveCurrency
	}
	cpi := lc.CPIIndex
	if cpi < 1.0 {
		cpi = 1.0
	}
	return modern.CountryComponent{
		ISO3:                strings.ToUpper(lc.ISO3),
		Currency:            ccy,
		Region:              lc.Region,
		TZOffset:            lc.TZOffset,
		GDPPerCapitaUSD:     lc.GDPPerCapitaUSD,
		IncomeTaxRate:       lc.IncomeTaxRate,
		CapGainsTaxRate:     lc.CapGainsTaxRate,
		InheritanceTaxRate:  lc.InheritanceTaxRate,
		ExitTaxThreshold:    lc.ExitTaxThreshold,
		PropCGTExemptMonths: lc.PropCGTExemptMonths,
		EqCGTExemptMonths:   lc.EqCGTExemptMonths,
		CPIIndex:            cpi,
		RuleOfLaw:           lc.RuleOfLaw,
		CivicTrack:          lc.CivicTrack,
		HealthcareRegime:    lc.HealthcareRegime,
		HomicideRatePer100K: lc.HomicideRatePer100K,
		LifeExpectancy:      lc.LifeExpectancy,
	}
}

// QueryVisaMatrix evaluates all 186 sovereign countries in read-only mode (zero RNG, zero mutation).
func (e *Engine) QueryVisaMatrix(lang string, f VisaMatrixFilter) VisaMatrixView {
	out := VisaMatrixView{}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return out
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return out
	}
	pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !okP {
		return out
	}
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	nwUSD := modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)

	curISO := ""
	curStab := 60.0
	curSanc := 0.0
	if curEnt := ws.Entities.Get(pc.ResidenceCountryID); curEnt != nil {
		if curCC, okC, _ := kernel.GetComponent[modern.CountryComponent](curEnt, e.Components, modern.CompCountry); okC {
			curISO = curCC.ISO3
			curSanc = curCC.SanctionRisk
		}
		if s := curEnt.BaseStats["modern:stat:stability"]; s > 0 {
			curStab = s
		}
	}
	out.CurrentISO3 = curISO
	out.PassportISO3s = slices.Clone(pc.CitizenshipISO3s)
	if len(out.PassportISO3s) == 0 && curISO != "" {
		out.PassportISO3s = []string{curISO}
	}

	// Monthly income in USD for DNV income ratio check.
	monthlyIncUSD := kernel.Amount(0)
	if hasCar && car.MonthlySalary > 0 {
		monthlyIncUSD = modern.ConvertCurrencyFX(ws, car.MonthlySalary, car.Currency, kernel.ReserveCurrency)
	}
	bestPassportTier := 2
	for _, iso := range out.PassportISO3s {
		t := modern.CountryMobilityProfileForISO(iso, 20_000).PassportTier
		if t > bestPassportTier {
			bestPassportTier = t
		}
	}

	// Build unified 186-country list from SimLOD (overlaying live entities where promoted).
	poolEnt := e.findSimLODPool()
	var lod modern.SimLODComponent
	if poolEnt != nil {
		lod, _, _ = kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD)
	}
	// Index representative city per ISO3 (active promoted > capital > highest population).
	bestCityByISO := make(map[string]modern.SimLODCity, len(lod.Countries))
	for _, ci := range lod.Cities {
		iso := strings.ToUpper(ci.CountryISO3)
		prev, exists := bestCityByISO[iso]
		if !exists || (!prev.Promoted && ci.Promoted) ||
			(prev.Promoted == ci.Promoted && !prev.IsCapital && ci.IsCapital) ||
			(prev.Promoted == ci.Promoted && prev.IsCapital == ci.IsCapital && ci.Population > prev.Population) {
			bestCityByISO[iso] = ci
		}
	}

	searchQ := strings.ToLower(strings.TrimSpace(f.SearchQuery))
	regionF := strings.ToLower(strings.TrimSpace(f.Region))
	modeF := strings.ToLower(strings.TrimSpace(f.VisaMode))
	if modeF == "" {
		modeF = "all"
	}

	out.TotalCountries = len(lod.Countries)
	rows := make([]VisaMatrixRow, 0, len(lod.Countries))
	for _, lc := range lod.Countries {
		iso := strings.ToUpper(lc.ISO3)
		if regionF != "" && regionF != "all" && !strings.Contains(strings.ToLower(lc.Region), regionF) {
			continue
		}
		cc := simLODCountryToComponent(ws, e.Components, lc)
		if f.MaxIncomeTaxRate > 0 && cc.IncomeTaxRate > f.MaxIncomeTaxRate {
			continue
		}
		repCity, hasRep := bestCityByISO[iso]
		if !hasRep {
			continue
		}

		cName := lc.NameEN
		cityName := repCity.NameEN
		if lang == "ru" {
			if lc.NameRU != "" {
				cName = lc.NameRU
			}
			if repCity.NameRU != "" {
				cityName = repCity.NameRU
			}
		}
		if searchQ != "" {
			if !strings.Contains(strings.ToLower(cName), searchQ) &&
				!strings.Contains(strings.ToLower(cityName), searchQ) &&
				!strings.Contains(strings.ToLower(iso), searchQ) {
				continue
			}
		}

		var tgt MobilityQuoteTarget
		var okTgt bool
		if repCity.Promoted && repCity.EntityID != 0 {
			tgt, okTgt = mobilityTargetFromEntity(ws, e.Components, repCity.EntityID)
		}
		if !okTgt {
			tgt = mobilityTargetFromSimLOD(ws, e.Components, repCity, lc)
		}
		q := e.EstimateCityMobilityQuote(ws, actor.ID, tgt)
		mobProf := modern.CountryMobilityProfileForISO(iso, cc.GDPPerCapitaUSD)
		dnvPol := modern.DigitalNomadPolicyForISO(iso, modern.ConvertCurrencyFX(ws, tgt.MedianFormalWage, tgt.Currency, kernel.ReserveCurrency))

		// Compute zero-RNG odds for skilled work, DNV, and asylum.
		qualTier := 1
		if slices.Contains(pc.Degrees, modern.DegreeMasters) || slices.Contains(pc.Degrees, modern.DegreePhD) {
			qualTier = 3
		} else if slices.Contains(pc.Degrees, modern.DegreeBachelors) {
			qualTier = 2
		}
		langProf := modern.CountryLanguageProfileForISO(iso)
		skilledRes := modern.ComputeSkilledWorkVisaOdds(modern.SkilledVisaOddsInput{
			PassportTier:    bestPassportTier,
			QualTier:        qualTier,
			HostLangFluency: q.HostLangFluency,
			EnglishFluency:  pc.LanguageFluencies["en"],
			Rep:             actor.BaseStats["core:stat:reputation"],
			PeakRung:        car.Rung,
			LegalStatus:     pc.LegalStatus,
			ComplianceRisk:  pc.ComplianceRisk,
			SanctionRisk:    max(cc.SanctionRisk, curSanc),
			VisaCrimStrict:  langProf.VisaCriminalStrictness,
			CriminalRecord:  pc.CriminalRecord,
			NowTick:         ws.Clock.Tick,
			SectorID:        car.SectorID,
			TrackID:         car.TrackID,
		})
		skilledPct := int(math.Round(skilledRes.FinalOdds * 100))
		if q.VisaStatus == modern.VisaStatusDomestic || q.VisaStatus == modern.VisaStatusFreeMove || q.VisaStatus == modern.VisaStatusActiveVisa {
			skilledPct = 100
		}
		if f.MinSkilledOdds > 0 && float64(skilledPct)/100.0 < f.MinSkilledOdds {
			continue
		}

		dnvOddsPct := 0
		if dnvPol.Eligible && dnvPol.MinMonthlyIncomeUSD > 0 {
			ratio := float64(monthlyIncUSD) / float64(dnvPol.MinMonthlyIncomeUSD)
			dnvOddsPct = int(math.Round(modern.ComputeDNVVisaOdds(bestPassportTier, pc.LegalStatus, pc.ComplianceRisk, max(cc.SanctionRisk, curSanc), ratio).FinalOdds * 100))
		}
		asylumOddsPct := 0
		asylumElig := curStab < 45 || curSanc >= 0.35 || pc.DocumentedStatePersecution
		if asylumElig {
			asylumOddsPct = int(math.Round(modern.ComputeAsylumRecognitionOddsWithTPS(curStab, curSanc, pc.DocumentedStatePersecution, false, 0.25).FinalOdds * 100))
		}

		expatRegime, expatFlat, expatDur, _ := modern.AutoExpatTaxRegimeForArrival(iso, car.SectorID, actor.BaseStats["core:stat:education"], modern.VisaSkilledWork)
		expatSummary := "-"
		if modern.IsZeroPITISO(iso) {
			expatSummary = e.lookupLocaleFirst(lang, "ui.mob.tax_regime.zero_pit")
			if expatSummary == "" {
				expatSummary = "0% PIT"
			}
		} else if modern.IsTerritorialTaxISO(iso) {
			expatSummary = e.lookupLocaleFirst(lang, "ui.mob.tax_regime.territorial")
			if expatSummary == "" {
				expatSummary = "Territorial"
			}
		} else if expatDur > 0 && expatRegime != "" {
			regLbl := e.lookupLocaleFirst(lang, "ui.mob.expat_regime."+expatRegime, "ui.mob.tax_regime."+expatRegime)
			if regLbl != "" {
				expatSummary = regLbl
			} else {
				expatSummary = fmt.Sprintf("%.0f%% (%s)", expatFlat*100, expatRegime)
			}
		}
		isZeroOrTerr := modern.IsZeroPITISO(iso) || modern.IsTerritorialTaxISO(iso) || cc.IncomeTaxRate <= 0.12

		switch modeF {
		case "free_movement":
			if q.VisaStatus != modern.VisaStatusDomestic && q.VisaStatus != modern.VisaStatusFreeMove {
				continue
			}
		case "dnv":
			if !dnvPol.Eligible {
				continue
			}
		case "golden":
			if mobProf.GoldenVisaMinUSD <= 0 {
				continue
			}
		case "zero_tax":
			if !isZeroOrTerr && expatDur == 0 {
				continue
			}
		case "dual_cit":
			if !mobProf.DualCitizenshipAllowed {
				continue
			}
		case "eligible_now":
			if !q.EligibleNow && nwUSD < mobProf.GoldenVisaMinUSD {
				continue
			}
		}

		upfrontUSD := modern.ConvertCurrencyFX(ws, q.TotalUpfrontLocal, q.TotalUpfrontCcy, kernel.ReserveCurrency)
		law, _ := modern.IdentityFamilyLawFor(iso)
		civic := modern.EffectiveCountryCivic(cc)
		av := modern.FindActiveVisa(pc.ActiveVisas, iso, ws.Clock.Tick)
		rows = append(rows, VisaMatrixRow{
			ISO3:                iso,
			CountryName:         cName,
			Region:              lc.Region,
			PrimaryCityDefID:    repCity.ID,
			PrimaryCityName:     cityName,
			VisaStatus:          q.VisaStatus,
			VisaStatusText:      e.formatVisaStatusText(lang, q.VisaStatus, q.BlocName, av),
			BlocName:            q.BlocName,
			BestVisaKind:        q.BestVisaKind,
			SkilledOddsPct:      skilledPct,
			DNVEligible:         dnvPol.Eligible,
			DNVMinIncomeUSD:     dnvPol.MinMonthlyIncomeUSD,
			DNVOddsPct:          dnvOddsPct,
			GoldenVisaMinUSD:    mobProf.GoldenVisaMinUSD,
			GoldenAllowsRE:      mobProf.GoldenVisaAllowRealEstate,
			AsylumEligible:      asylumElig,
			AsylumOddsPct:       asylumOddsPct,
			IncomeTaxPct:        cc.IncomeTaxRate * 100,
			CapGainsTaxPct:      cc.CapGainsTaxRate * 100,
			ExpatRegimeText:     expatSummary,
			IsTerritorialOrZero: isZeroOrTerr,
			DualCitAllowed:      mobProf.DualCitizenshipAllowed,
			NaturalizationYears: mobProf.NaturalizationYears,
			HostLangName:        e.formatLanguageName(lang, q.HostLangID),
			HostLangFluency:     int(math.Round(q.HostLangFluency)),
			EnglishTier:         langProf.EnglishTier,
			COLMult:             q.COLMult,
			UpfrontCostUSD:      upfrontUSD,
			UpfrontCostText:     e.FormatDisplayMoney(upfrontUSD, kernel.ReserveCurrency),
			CanAfford:           q.CanAffordUpfront,
			EligibleNow:         q.EligibleNow,
			SameSexUnionTier:    string(law.UnionTier),
			GenderLGRTier:       string(law.GenderLGR),
			CivicTrack:          civic.CivicTrack,
			ActiveSanctions:     cc.SanctionRisk >= 0.35,
			IsCurrentCountry:    strings.EqualFold(iso, curISO),
		})
	}

	sortBy := strings.ToLower(strings.TrimSpace(f.SortBy))
	slices.SortFunc(rows, func(a, b VisaMatrixRow) int {
		switch sortBy {
		case "tax":
			if c := cmp.Compare(a.IncomeTaxPct, b.IncomeTaxPct); c != 0 {
				return c
			}
		case "col":
			if c := cmp.Compare(a.COLMult, b.COLMult); c != 0 {
				return c
			}
		case "upfront":
			if c := cmp.Compare(a.UpfrontCostUSD, b.UpfrontCostUSD); c != 0 {
				return c
			}
		case "nat_years":
			if c := cmp.Compare(a.NaturalizationYears, b.NaturalizationYears); c != 0 {
				return c
			}
		case "name":
			if c := strings.Compare(a.CountryName, b.CountryName); c != 0 {
				return c
			}
		default: // "odds"
			if c := cmp.Compare(b.SkilledOddsPct, a.SkilledOddsPct); c != 0 {
				return c
			}
		}
		return strings.Compare(a.ISO3, b.ISO3)
	})

	out.MatchedCountries = len(rows)
	out.Rows = rows
	return out
}

// QueryCityComparison compares 2 to 3 cities side-by-side (current city + target slots) using
// exact live living-cost, tax, mobility, and hazard formulas with zero state mutation.
func (e *Engine) QueryCityComparison(lang string, cityDefIDs []string) CityComparisonView {
	out := CityComparisonView{}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return out
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return out
	}
	pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !okP {
		return out
	}
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	var curCityPtr *modern.CityComponent
	var curCCPtr *modern.CountryComponent
	if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
		if cVal, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); okC {
			curCityPtr = &cVal
		}
	}
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cVal, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okC {
			curCCPtr = &cVal
		}
	}
	var carPtr *modern.CareerComponent
	if hasCar {
		carPtr = &car
	}
	agg := modern.AggregateActorItemEffects(ws, e.Components, e.Bundle, actor.ID, curCityPtr, curCCPtr, &pc, carPtr)

	curCityDefID := ""
	curCOL := 1.0
	curTZ := 0
	if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
		curCityDefID = cEnt.DefID
		if curCi, okCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); okCi && curCi.CostOfLivingMult > 0 {
			curCOL = curCi.CostOfLivingMult
		}
	}
	if curCtry := ws.Entities.Get(pc.ResidenceCountryID); curCtry != nil {
		if curCC, okCC, _ := kernel.GetComponent[modern.CountryComponent](curCtry, e.Components, modern.CompCountry); okCC {
			curTZ = curCC.TZOffset
		}
	}
	out.ActiveCityDefID = curCityDefID

	// Build deduplicated ordered list of up to 3 city DefIDs (always starting with current city).
	slots := make([]string, 0, 3)
	if curCityDefID != "" {
		slots = append(slots, curCityDefID)
	}
	for _, id := range cityDefIDs {
		id = strings.TrimSpace(id)
		if id == "" || slices.Contains(slots, id) {
			continue
		}
		slots = append(slots, id)
		if len(slots) >= 3 {
			break
		}
	}
	// Fill defaults if caller passed fewer than 2 cities.
	for _, fallback := range []string{"modern:city:berlin", "modern:city:singapore", "modern:city:nyc", "modern:city:tokyo"} {
		if len(slots) >= 3 {
			break
		}
		if !slices.Contains(slots, fallback) {
			slots = append(slots, fallback)
		}
	}

	// Determine whether actor has a living co-resident spouse/partner for shared housing cost parity.
	sharedHousing := false
	for _, rel := range ws.Graph.Outgoing(actor.ID, kernel.RelSpouse) {
		if sp := ws.Entities.Get(rel.To); sp != nil && sp.Alive {
			sharedHousing = true
			break
		}
	}
	ownsPrimaryInCity := func(cityDef string) bool {
		if cityDef != curCityDefID {
			return false
		}
		return pc.HousingMode == modern.HousingOwnedPrimary
	}

	// Actor's current baseline monthly gross income in USD.
	curWageRatio := 1.0
	if hasCar && car.MonthlySalary > 0 && pc.ResidenceCityID != 0 {
		if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			if curCi, okCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); okCi && curCi.MedianFormalWage > 0 {
				if curCtry := ws.Entities.Get(pc.ResidenceCountryID); curCtry != nil {
					if curCC, okCC, _ := kernel.GetComponent[modern.CountryComponent](curCtry, e.Components, modern.CompCountry); okCC {
						scaledCur := modern.ScaledNominalAmount(curCi.MedianFormalWage, curCC.CPIIndex, ws.RedenomFactor[curCC.Currency])
						if scaledCur > 0 {
							curWageRatio = kernel.Clamp(float64(car.MonthlySalary)/float64(scaledCur), 0.5, 8.0)
						}
					}
				}
			}
		}
	}

	for _, cid := range slots {
		ci, cc, cName, ctryName, ok := e.projectCountryAndCityReadOnly(lang, cid)
		if !ok {
			continue
		}
		isCurrent := cid == curCityDefID
		// Prefer localized names from SimLOD / live entities.
		if lang == "ru" {
			if poolEnt := e.findSimLODPool(); poolEnt != nil {
				if lod, okL, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD); okL {
					for _, lci := range lod.Cities {
						if lci.ID == cid && lci.NameRU != "" {
							cName = lci.NameRU
							break
						}
					}
					for _, lco := range lod.Countries {
						if strings.EqualFold(lco.ISO3, cc.ISO3) && lco.NameRU != "" {
							ctryName = lco.NameRU
							break
						}
					}
				}
			}
		}

		// Scaled median formal wage in local currency & USD.
		scaledMedLocal := modern.ScaledNominalAmount(ci.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		medWageUSD := modern.ConvertCurrencyFX(ws, scaledMedLocal, cc.Currency, kernel.ReserveCurrency)

		// Projected actor gross income in target city (keep exact current salary if current city or globally/regionally remote).
		isRemoteWork := hasCar && (car.RemoteTier == modern.RemoteGlobal || car.RemoteTier == modern.RemoteRegional)
		var estGrossLocal kernel.Amount
		if isCurrent && hasCar && car.MonthlySalary > 0 {
			estGrossLocal = car.MonthlySalary
		} else if isRemoteWork && car.MonthlySalary > 0 {
			estGrossLocal = modern.ConvertCurrencyFX(ws, car.MonthlySalary, car.Currency, cc.Currency)
		} else {
			estGrossLocal = kernel.Amount(math.Round(float64(scaledMedLocal) * curWageRatio))
		}
		estGrossUSD := modern.ConvertCurrencyFX(ws, estGrossLocal, cc.Currency, kernel.ReserveCurrency)

		// Single-source-of-truth tax breakdown.
		expatActive := false
		expatFlat := 0.0
		if av := modern.FindActiveVisa(pc.ActiveVisas, cc.ISO3, ws.Clock.Tick); av != nil && av.ExpatTaxActiveUntil > ws.Clock.Tick {
			expatActive = true
			expatFlat = av.ExpatFlatTaxRate
		} else if !isCurrent {
			regName, flat, durMo, _ := modern.AutoExpatTaxRegimeForArrival(cc.ISO3, car.SectorID, actor.BaseStats["core:stat:education"], modern.VisaSkilledWork)
			if durMo > 0 && regName != "" {
				expatActive = true
				expatFlat = flat
			}
		}
		isForeignEmp := isRemoteWork && !isCurrent
		taxBD := modern.EstimateIncomeTaxBreakdownForCountry(ws, e.Components, pc, cc, cid, cc.Currency, estGrossLocal, true, isForeignEmp, expatActive, expatFlat)
		usResUSD := modern.ConvertCurrencyFX(ws, taxBD.USResidualLocal, cc.Currency, kernel.ReserveCurrency)

		// Single-source-of-truth rent & living cost via household.EstimateMonthlyLivingCostWithHousehold.
		projPC := pc
		if !isCurrent && projPC.HousingMode == modern.HousingOwnedPrimary {
			projPC.HousingMode = modern.HousingRent
		}
		rentLocal, livingLocal, _ := household.EstimateMonthlyLivingCostWithHousehold(ws, ci, cc, projPC, ownsPrimaryInCity(cid), sharedHousing, agg)
		rentUSD := modern.ConvertCurrencyFX(ws, rentLocal, cc.Currency, kernel.ReserveCurrency)
		livingUSD := modern.ConvertCurrencyFX(ws, livingLocal, cc.Currency, kernel.ReserveCurrency)
		netLocal := taxBD.NetLocal - rentLocal - livingLocal
		netSaveUSD := modern.ConvertCurrencyFX(ws, netLocal, cc.Currency, kernel.ReserveCurrency)

		// Mobility quote for upfront cost & visa text.
		tgt := MobilityQuoteTarget{
			TargetCityDefID:  cid,
			TargetISO3:       cc.ISO3,
			Currency:         cc.Currency,
			FXRate:           ws.Ledger.FXRates[cc.Currency],
			CPIIndex:         cc.CPIIndex,
			GDPPerCapitaUSD:  cc.GDPPerCapitaUSD,
			MedianFormalWage: ci.MedianFormalWage,
			CostOfLivingMult: ci.CostOfLivingMult,
			RentIndex:        ci.RentIndex,
		}
		if tgt.FXRate <= 0 {
			tgt.FXRate = 1.0
		}
		q := e.EstimateCityMobilityQuote(ws, actor.ID, tgt)
		upfrontUSD := modern.ConvertCurrencyFX(ws, q.TotalUpfrontLocal, q.TotalUpfrontCcy, kernel.ReserveCurrency)

		tzDelta := cc.TZOffset - curTZ
		absTZ := tzDelta
		if absTZ < 0 {
			absTZ = -absTZ
		}
		stressPen, _, _, _ := modern.TimezoneDesyncPenalty(absTZ)
		tzPenText := "0"
		if stressPen > 0 {
			tzPenText = fmt.Sprintf("+%.1f stress", stressPen)
			if lang == "ru" {
				tzPenText = fmt.Sprintf("+%.1f стресс", stressPen)
			}
		}

		// Live stability & inflation if country is active.
		stab := 65
		infl := 2.5
		if cEntID, _, okAct := modern.ResolveCountryByISO(ws, e.Components, cc.ISO3); okAct {
			if cEnt := ws.Entities.Get(cEntID); cEnt != nil {
				if s := cEnt.BaseStats["modern:stat:stability"]; s > 0 {
					stab = int(math.Round(s))
				}
				infl = cEnt.BaseStats["modern:stat:inflation"] * 100
			}
		}

		colDeltaPct := 0
		if curCOL > 0 {
			colDeltaPct = int(math.Round((ci.CostOfLivingMult/curCOL - 1.0) * 100))
		}
		sym := "$"
		if e.Bundle != nil {
			if rdef, okR := e.Bundle.Resources[cc.Currency]; okR && rdef.Symbol != "" {
				sym = rdef.Symbol
			}
		}
		hostLang := e.formatLanguageName(lang, q.HostLangID)
		cefr := modern.CEFRBand(q.HostLangFluency)
		lat, lon, hasLatLon := e.cityLatLonByDefID(cid)
		_, distText := e.formatDistanceFromActor(lang, cid, lat, lon, hasLatLon)
		avCol := modern.FindActiveVisa(pc.ActiveVisas, cc.ISO3, ws.Clock.Tick)
		out.Columns = append(out.Columns, CityComparisonColumn{
			CityDefID:             cid,
			CityName:              cName,
			CountryISO3:           cc.ISO3,
			CountryName:           ctryName,
			IsCurrent:             isCurrent,
			Currency:              cc.Currency,
			CurrencySymbol:        sym,
			MedianMonthlyWageUSD:  medWageUSD,
			EstActorGrossUSD:      estGrossUSD,
			EstEffectiveTaxPct:    taxBD.EffectiveTotalRate * 100,
			EstUSResidualTaxUSD:   usResUSD,
			EstMonthlyRentUSD:     rentUSD,
			EstMonthlyLivingUSD:   livingUSD,
			EstNetMonthlySaveUSD:  netSaveUSD,
			COLDeltaPct:           colDeltaPct,
			RentIndex:             ci.RentIndex,
			StabilityScore:        stab,
			RuleOfLaw:             int(math.Round(cc.RuleOfLaw)),
			InflationPct:          infl,
			HealthcareTier:        cc.HealthcareRegime,
			VisaStatusText:        e.formatVisaStatusText(lang, q.VisaStatus, q.BlocName, avCol),
			UpfrontMoveCostUSD:    upfrontUSD,
			CanAffordMove:         q.CanAffordUpfront,
			HostLangSummary:       fmt.Sprintf("%s %d%% (%s)", hostLang, int(math.Round(q.HostLangFluency)), cefr),
			TimezoneDeltaHours:    tzDelta,
			RemoteSyncPenaltyText: tzPenText,
			SeismicHazardPct:      int(math.Round(ci.SeismicAnnualProb * 100)),
			FloodHazardPct:        int(math.Round(ci.FloodAnnualProb * 100)),
			WildfireHazardPct: func() int {
				p := ci.WildfireAnnualProb
				if p <= 0 {
					p = ci.DroughtHeatAnnualProb * 0.45
				}
				return int(math.Round(p * 100))
			}(),
			HomicidePer100K: cc.HomicideRatePer100K,
			DistanceText:    distText,
		})
	}
	return out
}

// QueryTaxFIRESimulation runs a deterministic, zero-mutation compounding, wrapper-alpha, and
// cross-border tax break-even projection using the live economy's exact tax and pension formulas.
func (e *Engine) QueryTaxFIRESimulation(lang string, params TaxFIRESimParams) TaxFIRESimView {
	out := TaxFIRESimView{}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return out
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return out
	}
	pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !okP {
		return out
	}
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)

	swr := params.SafeWithdrawalPct
	if swr <= 0 {
		swr = 4.0
	}
	swr = kernel.Clamp(swr, 2.5, 6.0)

	realRet := params.ExpectedRealReturn
	if realRet <= 0 {
		realRet = 0.05
	}
	realRet = kernel.Clamp(realRet, 0.01, 0.12)

	strat := strings.ToLower(strings.TrimSpace(params.WrapperStrategy))
	switch strat {
	case "taxable_only", "balanced":
	default:
		strat = "max_wrapper"
	}

	cf := e.QueryCashflow(lang)
	curNWUSD := modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)
	curRetUSD := modern.EstimateTotalRetirementBalanceUSD(ws, pc)
	curTaxableUSD := max(curNWUSD-curRetUSD, 0)

	monthlyOutUSD := modern.ConvertCurrencyFX(ws, cf.TotalOutflow, cf.Currency, kernel.ReserveCurrency)
	if monthlyOutUSD < 100_000 {
		monthlyOutUSD = 150_000
	}
	targetAnnSpend := params.TargetAnnualSpendUSD
	if targetAnnSpend <= 0 {
		targetAnnSpend = monthlyOutUSD * 12
	}
	if targetAnnSpend < 600_000 {
		targetAnnSpend = 600_000
	}

	monthlyGrossUSD := kernel.Amount(0)
	if hasCar && car.MonthlySalary > 0 {
		monthlyGrossUSD = modern.ConvertCurrencyFX(ws, car.MonthlySalary, car.Currency, kernel.ReserveCurrency)
	}
	annGrossUSD := monthlyGrossUSD * 12
	monthlySurplusUSD := modern.ConvertCurrencyFX(ws, cf.NetMonthlySurplus, cf.Currency, kernel.ReserveCurrency)
	annSavingsUSD := max(monthlySurplusUSD*12, 0)

	var curCC modern.CountryComponent
	if cEnt := ws.Entities.Get(pc.TaxResidencyCountryID); cEnt != nil {
		curCC, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
	}
	usCPI := modern.USCPIIndex(ws, e.Components)
	if usCPI <= 0 {
		usCPI = 1.0
	}

	citISO := ""
	if pc.CitizenshipCountryID != 0 {
		if citEnt := ws.Entities.Get(pc.CitizenshipCountryID); citEnt != nil {
			if citCC, okC, _ := kernel.GetComponent[modern.CountryComponent](citEnt, e.Components, modern.CompCountry); okC {
				citISO = citCC.ISO3
			}
		}
	}
	isUSCit := modern.HasCitizenship(pc, citISO, "USA")

	pol := modern.EffectiveCountryPensionPolicy(curCC)
	statRetAge := pol.StatRetireAge
	if statRetAge <= 0 {
		statRetAge = 65
	}
	_, _, _, penMonthlyLocal := modern.EstimateMonthlyStatePensionBreakdown(ws, e.Components, actor.ID, pc, statRetAge)
	penAnnUSD := modern.ConvertCurrencyFX(ws, penMonthlyLocal*12, curCC.Currency, kernel.ReserveCurrency)

	capLocal := modern.AnnualWrapperCapLocalWithCPI(ws, curCC, pol, usCPI)
	capUSD := modern.ConvertCurrencyFX(ws, capLocal, curCC.Currency, kernel.ReserveCurrency)
	matchRate := pol.WrapperMatchRate
	isTEE := pol.TaxTreatment == modern.RetirementTaxTEE

	curTaxBD := modern.EstimateIncomeTaxBreakdownForCountry(ws, e.Components, pc, curCC, "", curCC.Currency, modern.ConvertCurrencyFX(ws, monthlyGrossUSD, kernel.ReserveCurrency, curCC.Currency), true, false, params.AssumeExpatRegime, curCC.IncomeTaxRate)
	curCGTBD := modern.EstimateCapitalGainsTaxBreakdown(ws, e.Components, pc, curCC, 1_000_000, 24, false, params.AssumeExpatRegime)

	runSim := func(ccTarget modern.CountryComponent, effPIT, effCGT float64, wrapStrat string, withPen bool) (fireAge int, traj []FIREProjectionPoint, nwAtTarget kernel.Amount) {
		taxable := float64(curTaxableUSD)
		wrapper := float64(curRetUSD)
		startAge := max(pc.AgeYears, 18)
		curYear := ws.Clock.Year(ws.Clock.Tick)
		fireAge = 99
		targetCheckAge := min(max(startAge+15, 50), 65)
		polT := modern.EffectiveCountryPensionPolicy(ccTarget)
		retAgeT := polT.StatRetireAge
		if retAgeT <= 0 {
			retAgeT = 65
		}
		capT := float64(modern.ConvertCurrencyFX(ws, modern.AnnualWrapperCapLocalWithCPI(ws, ccTarget, polT, usCPI), ccTarget.Currency, kernel.ReserveCurrency))
		matchT := polT.WrapperMatchRate
		isTEET := polT.TaxTreatment == modern.RetirementTaxTEE
		divDrag := 0.25 * realRet * effCGT
		if ccTarget.EqCGTExemptMonths > 0 && ccTarget.EqCGTExemptMonths <= 12 {
			divDrag = 0
		}

		for age := startAge; age <= 90; age++ {
			year := curYear + (age - startAge)
			total := taxable + wrapper
			drawTaxDrag := effCGT * 0.40
			if !isTEET && total > 0 {
				wShare := wrapper / total
				drawTaxDrag = wShare*(effPIT*0.80) + (1-wShare)*(effCGT*0.40)
			}
			safeDraw := total * (swr / 100.0) * (1.0 - kernel.Clamp(drawTaxDrag, 0, 0.50))
			penActive := 0.0
			if withPen && age >= retAgeT {
				penActive = float64(penAnnUSD)
			}
			fiHit := safeDraw+penActive >= float64(targetAnnSpend)
			if fiHit && fireAge == 99 {
				fireAge = age
			}
			if age == targetCheckAge {
				nwAtTarget = kernel.Amount(math.Round(total))
			}
			if age == startAge || age%5 == 0 || age == fireAge {
				traj = append(traj, FIREProjectionPoint{
					AgeYears:           age,
					Year:               year,
					TaxableBalanceUSD:  kernel.Amount(math.Round(taxable)),
					WrapperBalanceUSD:  kernel.Amount(math.Round(wrapper)),
					TotalPortfolioUSD:  kernel.Amount(math.Round(total)),
					SafeAnnualDrawUSD:  kernel.Amount(math.Round(safeDraw)),
					StatePensionAnnUSD: kernel.Amount(math.Round(penActive)),
					FIREDone:           fiHit,
				})
			}

			// Accumulate savings until age 65 (or FIRE).
			if age < 65 && !fiHit {
				save := float64(annSavingsUSD)
				var toWrap float64
				switch wrapStrat {
				case "max_wrapper":
					toWrap = min(save, capT)
				case "balanced":
					toWrap = min(save*0.5, capT)
				default: // taxable_only
					toWrap = 0
				}
				toTax := save - toWrap
				if toWrap > 0 {
					grossUp := 1.0
					if !isTEET && effPIT < 0.70 {
						grossUp = 1.0 / (1.0 - effPIT*0.5)
					}
					wrapper += toWrap*grossUp + toWrap*matchT
				}
				taxable += toTax
			}
			wrapper *= 1.0 + realRet
			taxable *= 1.0 + max(realRet-divDrag, 0.005)
		}
		return fireAge, traj, nwAtTarget
	}

	fireAge, traj, nwSelected := runSim(curCC, curTaxBD.EffectiveTotalRate, curCGTBD.EffectiveRate, strat, params.IncludeStatePension)
	_, _, nwTaxOnly := runSim(curCC, curTaxBD.EffectiveTotalRate, curCGTBD.EffectiveRate, "taxable_only", params.IncludeStatePension)
	_ = capUSD
	_ = matchRate
	_ = isTEE

	effSpendForFI := float64(targetAnnSpend)
	if params.IncludeStatePension && penAnnUSD > 0 {
		effSpendForFI = max(effSpendForFI-float64(penAnnUSD)*0.5, float64(targetAnnSpend)*0.4)
	}
	fiNum := kernel.Amount(math.Round(effSpendForFI / (swr / 100.0)))
	fiPct := 0
	if fiNum > 0 {
		fiPct = int(math.Round(kernel.Clamp(float64(curNWUSD)/float64(fiNum)*100.0, 0, 100)))
	}

	out = TaxFIRESimView{
		CurrentAge:             pc.AgeYears,
		CurrentNetWorthUSD:     curNWUSD,
		CurrentInvestableUSD:   curTaxableUSD,
		CurrentRetirementUSD:   curRetUSD,
		AnnualGrossIncomeUSD:   annGrossUSD,
		AnnualSavingsUSD:       annSavingsUSD,
		TargetAnnualSpendUSD:   targetAnnSpend,
		SafeWithdrawalPct:      swr,
		ExpectedRealReturnPct:  realRet * 100,
		WrapperStrategy:        strat,
		IncludeStatePension:    params.IncludeStatePension,
		AssumeExpatRegime:      params.AssumeExpatRegime,
		FINumberUSD:            fiNum,
		FIProgressPct:          fiPct,
		ProjectedFIREAge:       fireAge,
		YearsToFIRE:            max(fireAge-pc.AgeYears, 0),
		StatePensionStartAge:   statRetAge,
		ProjectedPensionAnnUSD: penAnnUSD,
		WrapperTaxAlphaUSD:     max(nwSelected-nwTaxOnly, 0),
		IsUSCitizen:            isUSCit,
		USFEIEAnnualCapUSD:     modern.FEIEAnnualCapUSD(usCPI),
		Trajectory:             traj,
	}

	// Cross-border tax residency comparison (current + up to 2 targets, default ARE & SGP/PRT).
	compareISOs := make([]string, 0, 3)
	if curCC.ISO3 != "" {
		compareISOs = append(compareISOs, curCC.ISO3)
	}
	for _, iso := range params.CompareISO3s {
		iso = strings.ToUpper(strings.TrimSpace(iso))
		if iso != "" && !slices.Contains(compareISOs, iso) {
			compareISOs = append(compareISOs, iso)
		}
		if len(compareISOs) >= 3 {
			break
		}
	}
	for _, defISO := range []string{"ARE", "SGP", "PRT"} {
		if len(compareISOs) >= 3 {
			break
		}
		if !slices.Contains(compareISOs, defISO) {
			compareISOs = append(compareISOs, defISO)
		}
	}

	// Look up each comparison ISO from SimLOD/active countries.
	poolEnt := e.findSimLODPool()
	var lod modern.SimLODComponent
	if poolEnt != nil {
		lod, _, _ = kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD)
	}
	findCountryByISO := func(iso string) (modern.CountryComponent, string, modern.SimLODCity, bool) {
		for _, lc := range lod.Countries {
			if strings.EqualFold(lc.ISO3, iso) {
				cc := simLODCountryToComponent(ws, e.Components, lc)
				name := lc.NameEN
				if lang == "ru" && lc.NameRU != "" {
					name = lc.NameRU
				}
				var capCity modern.SimLODCity
				for _, lci := range lod.Cities {
					if strings.EqualFold(lci.CountryISO3, iso) {
						if capCity.ID == "" || (!capCity.IsCapital && lci.IsCapital) {
							capCity = lci
						}
					}
				}
				return cc, name, capCity, true
			}
		}
		return modern.CountryComponent{}, "", modern.SimLODCity{}, false
	}

	// Compute baseline current annual tax total (PIT + US residual + realized 5% portfolio turnover CGT).
	assumedAnnGainUSD := kernel.Amount(math.Round(float64(curTaxableUSD) * 0.05))
	var baseAnnTaxUSD kernel.Amount
	for idx, iso := range compareISOs {
		ccT, cName, capCity, okC := findCountryByISO(iso)
		if !okC {
			continue
		}
		isCur := strings.EqualFold(iso, curCC.ISO3)
		expatAct := false
		expatFlat := 0.0
		expatForeignPassive := false
		expatSummary := "-"
		if modern.IsZeroPITISO(iso) {
			expatSummary = e.lookupLocaleFirst(lang, "ui.mob.tax_regime.zero_pit")
			if expatSummary == "" {
				expatSummary = "0% PIT"
			}
		} else if modern.IsTerritorialTaxISO(iso) {
			expatSummary = e.lookupLocaleFirst(lang, "ui.mob.tax_regime.territorial")
			if expatSummary == "" {
				expatSummary = "Territorial"
			}
			expatForeignPassive = true
		} else if params.AssumeExpatRegime && !isCur {
			regName, flat, durMo, fpe := modern.AutoExpatTaxRegimeForArrival(iso, car.SectorID, actor.BaseStats["core:stat:education"], modern.VisaSkilledWork)
			if durMo > 0 && regName != "" {
				expatAct = true
				expatFlat = flat
				expatForeignPassive = fpe
				regLbl := e.lookupLocaleFirst(lang, "ui.mob.expat_regime."+regName, "ui.mob.tax_regime."+regName)
				if regLbl != "" {
					expatSummary = regLbl
				} else {
					expatSummary = fmt.Sprintf("%.0f%% (%s)", flat*100, regName)
				}
			}
		}
		monthlyLocal := modern.ConvertCurrencyFX(ws, monthlyGrossUSD, kernel.ReserveCurrency, ccT.Currency)
		tbd := modern.EstimateIncomeTaxBreakdownForCountry(ws, e.Components, pc, ccT, capCity.ID, ccT.Currency, monthlyLocal, true, false, expatAct, expatFlat)
		cgtLocal := modern.ConvertCurrencyFX(ws, assumedAnnGainUSD, kernel.ReserveCurrency, ccT.Currency)
		cgtBD := modern.EstimateCapitalGainsTaxBreakdown(ws, e.Components, pc, ccT, cgtLocal, 24, false, expatForeignPassive)

		annIncomeTaxUSD := modern.ConvertCurrencyFX(ws, (tbd.HostPITLocal+tbd.USResidualLocal+tbd.ChurchTaxLocal)*12, ccT.Currency, kernel.ReserveCurrency)
		annCGTTaxUSD := modern.ConvertCurrencyFX(ws, cgtBD.TotalTaxLocal, ccT.Currency, kernel.ReserveCurrency)
		annUSResUSD := modern.ConvertCurrencyFX(ws, tbd.USResidualLocal*12+cgtBD.USResidualLocal, ccT.Currency, kernel.ReserveCurrency)
		annTotalTaxUSD := annIncomeTaxUSD + annCGTTaxUSD
		if idx == 0 {
			baseAnnTaxUSD = annTotalTaxUSD
		}
		savingsUSD := baseAnnTaxUSD - annTotalTaxUSD

		exitMoveUSD := kernel.Amount(0)
		breakEven := 0.0
		if !isCur && capCity.ID != "" {
			var lc modern.SimLODCountry
			for _, x := range lod.Countries {
				if strings.EqualFold(x.ISO3, iso) {
					lc = x
					break
				}
			}
			q := e.EstimateCityMobilityQuote(ws, actor.ID, mobilityTargetFromSimLOD(ws, e.Components, capCity, lc))
			exitMoveUSD = modern.ConvertCurrencyFX(ws, q.TotalUpfrontLocal, q.TotalUpfrontCcy, kernel.ReserveCurrency)
			if savingsUSD > 0 {
				breakEven = float64(exitMoveUSD) / float64(savingsUSD)
			}
		}
		jFireAge, _, _ := runSim(ccT, tbd.EffectiveTotalRate, cgtBD.EffectiveRate, strat, params.IncludeStatePension)
		out.Jurisdictions = append(out.Jurisdictions, TaxJurisdictionCompareRow{
			ISO3:                iso,
			CountryName:         cName,
			IsCurrent:           isCur,
			EffectivePITPct:     tbd.EffectiveTotalRate * 100,
			EffectiveCGTPct:     cgtBD.EffectiveRate * 100,
			USCBTResidualAnnUSD: annUSResUSD,
			AnnualTaxTotalUSD:   annTotalTaxUSD,
			AnnualTaxSavingsUSD: savingsUSD,
			ExitAndMoveCostUSD:  exitMoveUSD,
			BreakEvenYears:      breakEven,
			ExpatRegimeSummary:  expatSummary,
			ProjectedFIREAge:    jFireAge,
		})
	}
	return out
}
