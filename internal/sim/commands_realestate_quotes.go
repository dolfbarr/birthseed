package sim

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
)

type realEstateCityContext struct {
	CityID           kernel.EntityID
	CityDefID        string
	CityName         string
	CountryID        kernel.EntityID
	CountryISO3      string
	CountryName      string
	Currency         kernel.ResourceID
	HHPoolID         kernel.EntityID
	TreasuryID       kernel.EntityID
	LenderID         kernel.EntityID
	HHPoolUSD        bool
	MedianFormalWage kernel.Amount
	RentIndex        float64
	PropertyIndex    float64
	CPIIndex         float64
	PolicyRate       float64
	FXRate           float64
	MonthlyDepthUSD  kernel.Amount
	NeedsPromotion   bool
}

func (e *Engine) resolveRealEstateCityContext(ws *kernel.WorldState, lang string, cityID kernel.EntityID, cityDefID string) (realEstateCityContext, error) {
	if cityID == 0 && strings.TrimSpace(cityDefID) == "" {
		return realEstateCityContext{}, fmt.Errorf("%w: missing city", ErrInvalidCommand)
	}
	if cityID == 0 && strings.TrimSpace(cityDefID) != "" {
		trimmed := strings.TrimSpace(cityDefID)
		for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
			if cEnt := ws.Entities.Get(cid); cEnt != nil && cEnt.Alive && (cEnt.DefID == trimmed || cEnt.DefID == "modern:city:"+trimmed) {
				cityID = cid
				break
			}
		}
	}
	if cityID != 0 {
		cEnt := ws.Entities.Get(cityID)
		ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
		if !okCi {
			return realEstateCityContext{}, fmt.Errorf("%w: invalid city %d", ErrInvalidCommand, cityID)
		}
		ctryEnt := ws.Entities.Get(ci.CountryID)
		cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctryEnt, e.Components, modern.CompCountry)
		if !okCC {
			return realEstateCityContext{}, fmt.Errorf("%w: invalid country", ErrInvalidCommand)
		}
		fx := ws.Ledger.FXRates[cc.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		cpi := cc.CPIIndex
		if cpi <= 0 {
			cpi = 1.0
		}
		pIdx := ci.PropertyIndex
		if pIdx <= 0 {
			pIdx = 1.0
		}
		rIdx := ci.RentIndex
		if rIdx <= 0 {
			rIdx = 1.0
		}
		depth := ci.MonthlyDepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		return realEstateCityContext{
			CityID:           cityID,
			CityDefID:        cEnt.DefID,
			CityName:         e.RenderTextRef(lang, cEnt.NameRef),
			CountryID:        ci.CountryID,
			CountryISO3:      cc.ISO3,
			CountryName:      e.RenderTextRef(lang, ctryEnt.NameRef),
			Currency:         cc.Currency,
			HHPoolID:         cc.HouseholdPoolID,
			TreasuryID:       cc.TreasuryID,
			LenderID:         cc.CentralBankID,
			MedianFormalWage: ci.MedianFormalWage,
			RentIndex:        rIdx,
			PropertyIndex:    pIdx,
			CPIIndex:         cpi,
			PolicyRate:       ctryEnt.BaseStats["modern:stat:policy_rate"],
			FXRate:           fx,
			MonthlyDepthUSD:  depth,
		}, nil
	}

	// Fallback to unpromoted SimLOD statistical city cohort (read-only during Plan/Quote).
	poolEnt := e.findSimLODPool()
	if poolEnt == nil {
		return realEstateCityContext{}, fmt.Errorf("%w: invalid city %q", ErrInvalidCommand, cityDefID)
	}
	comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD)
	if !ok {
		return realEstateCityContext{}, fmt.Errorf("%w: invalid city %q", ErrInvalidCommand, cityDefID)
	}
	trimmed := strings.TrimSpace(cityDefID)
	var foundCity *modern.SimLODCity
	for i := range comp.Cities {
		if comp.Cities[i].ID == trimmed || comp.Cities[i].ID == "world:city:"+trimmed {
			foundCity = &comp.Cities[i]
			break
		}
	}
	if foundCity == nil {
		return realEstateCityContext{}, fmt.Errorf("%w: invalid city %q", ErrInvalidCommand, cityDefID)
	}
	if foundCity.Promoted && foundCity.EntityID != 0 {
		return e.resolveRealEstateCityContext(ws, lang, foundCity.EntityID, "")
	}
	var foundCtry *modern.SimLODCountry
	for i := range comp.Countries {
		if comp.Countries[i].ISO3 == foundCity.CountryISO3 {
			foundCtry = &comp.Countries[i]
			break
		}
	}
	if foundCtry == nil {
		return realEstateCityContext{}, fmt.Errorf("%w: invalid country %q", ErrInvalidCommand, foundCity.CountryISO3)
	}
	ccy := kernel.ResourceID(strings.ToLower(foundCtry.CurrencyCode))
	fx := ws.Ledger.FXRates[ccy]
	if fx <= 0 {
		fx = foundCtry.FXRate
	}
	if fx <= 0 {
		fx = 1.0
	}
	cpi := foundCtry.CPIIndex
	if cpi <= 0 {
		cpi = 1.0
	}
	pIdx := foundCity.PropertyIndex
	if pIdx <= 0 {
		pIdx = 1.0
	}
	rIdx := foundCity.RentIndex
	if rIdx <= 0 {
		rIdx = 1.0
	}
	depth := foundCity.MonthlyDepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	cityName := foundCity.NameEN
	ctryName := foundCtry.NameEN
	if lang == "ru" {
		if foundCity.NameRU != "" {
			cityName = foundCity.NameRU
		}
		if foundCtry.NameRU != "" {
			ctryName = foundCtry.NameRU
		}
	}
	return realEstateCityContext{
		CityDefID:        foundCity.ID,
		CityName:         cityName,
		CountryISO3:      foundCtry.ISO3,
		CountryName:      ctryName,
		Currency:         ccy,
		MedianFormalWage: foundCity.MedianFormalWage,
		RentIndex:        rIdx,
		PropertyIndex:    pIdx,
		CPIIndex:         cpi,
		PolicyRate:       foundCtry.PolicyRate,
		FXRate:           fx,
		MonthlyDepthUSD:  depth,
		NeedsPromotion:   true,
	}, nil
}

func (e *Engine) EstimateCityHomeQuote(lang string) *HomeMortgageQuoteView {
	if e == nil || e.State == nil {
		return nil
	}
	ws := e.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return nil
	}
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	countryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cityEnt == nil || countryEnt == nil {
		return nil
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	propIdx := clampFloat(city.PropertyIndex, 0.45, 3.50)
	purchasePrice := kernel.Amount(math.Round(60.0 * float64(scaledWage) * propIdx))
	if purchasePrice < 100 {
		purchasePrice = 100
	}
	areaSqm := estimateCityUnitFloorAreaSqm(city.PropertyIndex)
	policyRate := countryEnt.BaseStats["modern:stat:policy_rate"]
	cs := actor.BaseStats["core:stat:credit_score"]
	defaultPrimary := !e.actorOwnsPrimaryHome(actor.ID, pc.ResidenceCityID)
	const termMonths = 240
	spreadAdd, _, _ := macroCreditHooks(ws, e.Components, city.CountryID)
	annualRate, _, _ := modern.ComputeMortgageAnnualRate(policyRate, cs, modern.PropClassResidential, defaultPrimary, modern.RateTypeFixed, termMonths, 0.80, spreadAdd)

	presets := make([]MortgagePresetRow, 0, 3)
	for _, pct := range []int{20, 30, 50} {
		downAmt, _ := kernel.MulDiv(purchasePrice, int64(pct), 100)
		if downAmt < 100 {
			downAmt = 100
		}
		loanAmt := purchasePrice - downAmt
		monthlyPmt := modern.AmortizedMonthlyPayment(loanAmt, annualRate, termMonths)
		raw, _ := MarshalPayload(TakeMortgagePayload{
			CityID:        pc.ResidenceCityID,
			PurchasePrice: purchasePrice,
			DownPayment:   downAmt,
			IsPrimary:     defaultPrimary,
		})
		prev := e.Preview(lang, kernel.CommandEnvelope{
			Type:    CmdTakeMortgage,
			Payload: raw,
		})
		presets = append(presets, MortgagePresetRow{
			DownPct:             pct,
			DownPaymentLocal:    downAmt,
			MonthlyPaymentLocal: monthlyPmt,
			DownPaymentText:     e.FormatDisplayMoney(downAmt, cc.Currency),
			MonthlyPaymentText:  e.FormatDisplayMoney(monthlyPmt, cc.Currency),
			Preview:             prev,
		})
	}

	return &HomeMortgageQuoteView{
		CityID:             pc.ResidenceCityID,
		CityName:           e.RenderTextRef(lang, cityEnt.NameRef),
		Currency:           cc.Currency,
		PurchasePriceLocal: purchasePrice,
		PurchasePriceText:  e.FormatDisplayMoney(purchasePrice, cc.Currency),
		FloorAreaSqm:       areaSqm,
		FloorAreaText:      i18n.FormatArea(areaSqm, e.MeasurementUnits(), lang),
		AnnualRate:         annualRate,
		TermMonths:         termMonths,
		DefaultIsPrimary:   defaultPrimary,
		CreditScore:        cs,
		PropertyClass:      modern.PropClassResidential,
		PropertyTier:       modern.Tier1BR,
		RateType:           modern.RateTypeFixed,
		CashPurchaseText:   e.FormatDisplayMoney(purchasePrice, cc.Currency),
		Presets:            presets,
	}
}

// EstimatePropertyQuote computes deterministic purchase quotes for any local residential tier or commercial class/grade.
func (e *Engine) EstimatePropertyQuote(lang, propClass, propTier, rateType string, termMonths int, isPrimary bool) *HomeMortgageQuoteView {
	useMode := modern.PropUseRental
	if isPrimary {
		useMode = modern.PropUsePrimary
	}
	return e.EstimatePropertyQuoteForCity(lang, 0, "", propClass, propTier, rateType, termMonths, useMode, false, false)
}

// EstimatePropertyQuoteForCity computes deterministic purchase quotes across local/global/unpromoted cities,
// vacation/income classes, foreign stamp duty/LTV limits, spousal co-ownership, and distressed fixer-uppers.
func (e *Engine) EstimatePropertyQuoteForCity(
	lang string,
	cityID kernel.EntityID,
	cityDefID string,
	propClass, propTier, rateType string,
	termMonths int,
	useMode string,
	jointSpouse, distressed bool,
) *HomeMortgageQuoteView {
	if e == nil || e.State == nil {
		return nil
	}
	ws := e.State
	actor, pc, _, _, err := e.activeActorContext(ws)
	if err != nil {
		return nil
	}
	if cityID == 0 && strings.TrimSpace(cityDefID) == "" {
		cityID = pc.ResidenceCityID
	}
	tgtCtx, err := e.resolveRealEstateCityContext(ws, lang, cityID, cityDefID)
	if err != nil {
		return nil
	}
	cls := modern.NormalizePropertyClass(propClass)
	isCRE := modern.IsCommercialPropertyClass(cls)
	isIncomeOnly := modern.IsIncomeOnlyPropertyClass(cls)
	if propTier == "" {
		switch {
		case isCRE:
			propTier = modern.CommGradeMid
		case modern.IsMultifamilyPropertyClass(cls):
			propTier = modern.MFGrade4Plex
		case modern.IsLandAgriPropertyClass(cls):
			propTier = modern.LandGradeSmallPlot
		default:
			propTier = modern.Tier1BR
		}
	}
	isPrimary := false
	var effUseMode string
	switch {
	case isCRE:
		effUseMode = modern.PropUseCommercialRent
	case isIncomeOnly:
		effUseMode = modern.PropUseRental
	case useMode == modern.PropUseVacation:
		effUseMode = modern.PropUseVacation
	case useMode == modern.PropUsePrimary && tgtCtx.CityID == pc.ResidenceCityID:
		effUseMode = modern.PropUsePrimary
		isPrimary = true
	default:
		effUseMode = modern.PropUseRental
	}

	distressedAllowed := !modern.IsLandAgriPropertyClass(cls) && !isCRE &&
		propTier != modern.TierPrivateIsland && propTier != modern.MFGrade40Unit
	if !distressedAllowed {
		distressed = false
	}

	if rateType != modern.RateTypeVariable {
		rateType = modern.RateTypeFixed
	}
	if termMonths != 180 && termMonths != 240 && termMonths != 360 {
		termMonths = 240
	}

	scaledWage := modern.ScaledNominalAmount(tgtCtx.MedianFormalWage, tgtCtx.CPIIndex, ws.RedenomFactor[tgtCtx.Currency])
	marketPrice, estMonthlyRent, floorSqm, _ := modern.EstimatePropertyMarketQuote(scaledWage, tgtCtx.RentIndex, tgtCtx.PropertyIndex, cls, propTier)
	purchasePrice := marketPrice
	if distressed {
		purchasePrice = modern.DistressedDiscountedPrice(marketPrice)
	}
	areaSqm := float64(floorSqm)

	citISO := resolveCountryISO3(ws, e.Components, pc.CitizenshipCountryID)
	cits := modern.EffectiveCitizenships(pc, citISO)
	hasBloc, _ := modern.SharesMobilityBloc(cits, tgtCtx.CountryISO3)
	av := modern.FindActiveVisa(pc.ActiveVisas, tgtCtx.CountryISO3, ws.Clock.Tick)
	isPR := av != nil && (av.Kind == modern.VisaPermanentRes || av.Kind == modern.VisaInvestor)
	foreignPol := modern.LookupForeignRealEstatePolicy(cits, hasBloc, isPR, tgtCtx.CountryISO3)

	stampDutyLocal := kernel.Amount(0)
	if foreignPol.StampDutyBps > 0 {
		stampDutyLocal, _ = kernel.MulDiv(purchasePrice, foreignPol.StampDutyBps, 10_000)
	}

	var gvMinText string
	var gvEligible bool
	mobProf := modern.CountryMobilityProfileForISO(tgtCtx.CountryISO3, 45_000)
	if mobProf.GoldenVisaAllowRealEstate && mobProf.GoldenVisaMinUSD > 0 {
		gvMinLocal := modern.ScaleUSDReal2026ToLocal(mobProf.GoldenVisaMinUSD, 1.0, tgtCtx.FXRate)
		gvMinText = e.FormatDisplayMoney(gvMinLocal, tgtCtx.Currency)
		gvEligible = purchasePrice >= gvMinLocal
	}

	spouseID, spouseEnt := findLivingSpouseOrCivilPartner(ws, actor.ID)
	spouseEligible := spouseID != 0 && spouseEnt != nil
	if !spouseEligible {
		jointSpouse = false
	}

	cs := actor.BaseStats["core:stat:credit_score"]
	if jointSpouse && spouseEnt != nil {
		if blend := 0.6*cs + 0.4*spouseEnt.BaseStats["core:stat:credit_score"]; blend > cs {
			cs = blend
		}
	}
	var spreadAdd float64
	var creditCrisis bool
	var inclDownAdd int64
	if tgtCtx.CountryID != 0 {
		spreadAdd, creditCrisis, _ = macroCreditHooks(ws, e.Components, tgtCtx.CountryID)
		if cEnt := ws.Entities.Get(tgtCtx.CountryID); cEnt != nil {
			if cCC, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okCC {
				var inclSpread float64
				inclDownAdd, inclSpread, _ = modern.FinancialInclusionCreditAdjustment(cCC.AccountOwnershipRate)
				spreadAdd += inclSpread
			}
		}
	}
	spreadAdd += foreignPol.RateSpreadAdd
	annualRate, _, pmiSpread := modern.ComputeMortgageAnnualRate(tgtCtx.PolicyRate, cs, cls, isPrimary, rateType, termMonths, 0.80, spreadAdd)

	minDownPct := 20
	if isIncomeOnly {
		if creditCrisis {
			minDownPct = 35
		} else {
			minDownPct = 25
		}
	} else if isPrimary && cs >= 700 && !foreignPol.IsForeign {
		minDownPct = 10
	}
	minDownPct += int(inclDownAdd)
	if minDownPct > 60 {
		minDownPct = 60
	}
	if foreignPol.IsForeign {
		if fDown := 100 - foreignPol.MaxLTVPct; fDown > minDownPct {
			minDownPct = fDown
		}
	}
	if distressed && minDownPct < 25 {
		minDownPct = 25
	}
	var pcts []int
	for _, cPct := range []int{minDownPct, minDownPct + 10, 50, 100} {
		if cPct > 100 {
			cPct = 100
		}
		if !slices.Contains(pcts, cPct) {
			pcts = append(pcts, cPct)
		}
	}

	presets := make([]MortgagePresetRow, 0, len(pcts))
	for _, pct := range pcts {
		cashPurchase := pct == 100
		downAmt := purchasePrice
		var monthlyPmt kernel.Amount
		if !cashPurchase {
			downAmt, _ = kernel.MulDiv(purchasePrice, int64(pct), 100)
			loanAmt := purchasePrice - downAmt
			ltv := float64(loanAmt) / float64(purchasePrice)
			tierRate, _, _ := modern.ComputeMortgageAnnualRate(tgtCtx.PolicyRate, cs, cls, isPrimary, rateType, termMonths, ltv, spreadAdd)
			monthlyPmt = modern.AmortizedMonthlyPayment(loanAmt, tierRate, termMonths)
		}
		raw, _ := MarshalPayload(TakeMortgagePayload{
			CityID:          tgtCtx.CityID,
			TargetCityDefID: tgtCtx.CityDefID,
			PurchasePrice:   purchasePrice,
			DownPayment:     downAmt,
			IsPrimary:       isPrimary,
			UseMode:         effUseMode,
			PropertyClass:   cls,
			PropertyTier:    propTier,
			RateType:        rateType,
			TermMonths:      termMonths,
			CashPurchase:    cashPurchase,
			JointWithSpouse: jointSpouse,
			Distressed:      distressed,
		})
		prev := e.Preview(lang, kernel.CommandEnvelope{Type: CmdTakeMortgage, Payload: raw})
		pmtTxt := e.FormatDisplayMoney(monthlyPmt, tgtCtx.Currency)
		if cashPurchase {
			pmtTxt = pickLangLocal(lang, "100% Cash", "100% Нал.")
		}
		presets = append(presets, MortgagePresetRow{
			DownPct:             pct,
			DownPaymentLocal:    downAmt,
			MonthlyPaymentLocal: monthlyPmt,
			DownPaymentText:     e.FormatDisplayMoney(downAmt, tgtCtx.Currency),
			MonthlyPaymentText:  pmtTxt,
			Preview:             prev,
		})
	}
	unitsCnt := 0
	if modern.IsMultifamilyPropertyClass(cls) {
		unitsCnt = modern.LookupMultifamilySpec(propTier).Units
	}
	return &HomeMortgageQuoteView{
		CityID:               tgtCtx.CityID,
		TargetCityDefID:      tgtCtx.CityDefID,
		CityName:             tgtCtx.CityName,
		TargetISO3:           tgtCtx.CountryISO3,
		CountryName:          tgtCtx.CountryName,
		Currency:             tgtCtx.Currency,
		PurchasePriceLocal:   purchasePrice,
		PurchasePriceText:    e.FormatDisplayMoney(purchasePrice, tgtCtx.Currency),
		EstMonthlyRentLocal:  estMonthlyRent,
		EstMonthlyRentText:   e.FormatDisplayMoney(estMonthlyRent, tgtCtx.Currency),
		FloorAreaSqm:         areaSqm,
		FloorAreaText:        i18n.FormatArea(areaSqm, e.MeasurementUnits(), lang),
		UnitsCount:           unitsCnt,
		AnnualRate:           annualRate,
		TermMonths:           termMonths,
		DefaultIsPrimary:     isPrimary,
		UseMode:              effUseMode,
		UseModeText:          propertyUseModeLabel(lang, effUseMode),
		CreditScore:          cs,
		PropertyClass:        cls,
		PropertyTier:         propTier,
		RateType:             rateType,
		PMISpread:            pmiSpread,
		CashPurchaseText:     e.FormatDisplayMoney(purchasePrice, tgtCtx.Currency),
		IsForeignBuyer:       foreignPol.IsForeign,
		StampDutyBps:         foreignPol.StampDutyBps,
		StampDutyLocal:       stampDutyLocal,
		StampDutyText:        e.FormatDisplayMoney(stampDutyLocal, tgtCtx.Currency),
		NonResidentMaxLTVPct: foreignPol.MaxLTVPct,
		GoldenVisaREEligible: gvEligible,
		GoldenVisaMinText:    gvMinText,
		JointWithSpouse:      jointSpouse,
		SpouseEligible:       spouseEligible,
		Distressed:           distressed,
		DistressedAllowed:    distressedAllowed,
		Presets:              presets,
	}
}

func (e *Engine) realEstateInterruptCostLocal(ws *kernel.WorldState, intr kernel.PendingInterrupt, choiceID string) (kernel.Amount, kernel.ResourceID, kernel.EntityID) {
	if e == nil || ws == nil || intr.TargetID == 0 {
		return 0, "", 0
	}
	propEnt := ws.Entities.Get(intr.TargetID)
	if propEnt == nil || !propEnt.Alive || propEnt.Kind != kernel.KindProperty {
		return 0, "", 0
	}
	prop, hasP, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, e.Components, modern.CompProperty)
	if !hasP {
		return 0, "", 0
	}
	cEnt := ws.Entities.Get(prop.CityID)
	if cEnt == nil {
		return 0, "", 0
	}
	ci, hasCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
	if !hasCi {
		return 0, "", 0
	}
	ctryEnt := ws.Entities.Get(ci.CountryID)
	if ctryEnt == nil {
		return 0, "", 0
	}
	cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ctryEnt, e.Components, modern.CompCountry)
	if !hasCC {
		return 0, "", 0
	}
	fx := ws.Ledger.FXRates[prop.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	scaleUSD := func(usdMinor kernel.Amount) kernel.Amount {
		return maxAmount(modern.ScaleUSDReal2026ToLocal(usdMinor, cc.CPIIndex, fx), 100)
	}
	destPool := cc.HouseholdPoolID
	switch intr.StoryletID {
	case modern.StoryletRERenoPermitOverrun:
		if choiceID == "pay_expedite" {
			cost, _ := kernel.MulDiv(maxAmount(prop.CurrentValue, prop.PurchasePrice), 5, 100)
			return maxAmount(cost, 100), prop.Currency, destPool
		}
	case modern.StoryletREVocationSTRReg:
		if choiceID == "register_str_license" {
			if cc.TreasuryID != 0 {
				destPool = cc.TreasuryID
			}
			return scaleUSD(200_000), prop.Currency, destPool
		}
	case modern.StoryletRENonpayingEviction:
		switch choiceID {
		case "file_formal_eviction":
			return scaleUSD(150_000), prop.Currency, destPool
		case "cash_for_keys":
			return scaleUSD(250_000), prop.Currency, destPool
		}
	case modern.StoryletREMunicipalRezoning:
		if choiceID == "hire_zoning_counsel" {
			return scaleUSD(400_000), prop.Currency, destPool
		}
	}
	return 0, "", 0
}

func (e *Engine) resolveRealEstateStoryletChoice(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	if e == nil || ctx == nil || ctx.State == nil {
		return
	}
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC {
		return
	}
	propEnt := ws.Entities.Get(intr.TargetID)
	if propEnt == nil || !propEnt.Alive || propEnt.Kind != kernel.KindProperty {
		return
	}
	prop, hasP, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, ctx.Components, modern.CompProperty)
	if !hasP {
		return
	}

	propIdx := prop.BaselinePropertyIndex
	cpiIdx := prop.BaselineCPIIndex
	depth := kernel.Amount(1_000_000_000)
	if cEnt := ws.Entities.Get(prop.CityID); cEnt != nil {
		if ci, hasCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity); hasCi {
			if ci.PropertyIndex > 0 {
				propIdx = ci.PropertyIndex
			}
			if ci.MonthlyDepthUSD > 0 {
				depth = ci.MonthlyDepthUSD
			}
			if ctEnt := ws.Entities.Get(ci.CountryID); ctEnt != nil {
				if pCC, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, ctx.Components, modern.CompCountry); hasCC && pCC.CPIIndex > 0 {
					cpiIdx = pCC.CPIIndex
				}
			}
		}
	}
	resCcy := prop.Currency
	if resEnt := ws.Entities.Get(pc.ResidenceCountryID); resEnt != nil {
		if rCC, hasRCC, _ := kernel.GetComponent[modern.CountryComponent](resEnt, ctx.Components, modern.CompCountry); hasRCC {
			resCcy = rCC.Currency
		}
	}

	cost, costCcy, poolID := e.realEstateInterruptCostLocal(ws, intr, choiceID)
	if cost > 0 && poolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, poolID, costCcy, resCcy, cost, depth, "property:storylet_"+choiceID); err != nil {
			return
		}
	}

	switch intr.StoryletID {
	case modern.StoryletRERenoPermitOverrun:
		prop.RenovationOverrunFired = true
		switch choiceID {
		case "pay_expedite":
			prop.RenovationCostBasis += cost
			prop.Condition = clampFloat(prop.Condition+5.0, 20.0, 100.0)
		case "delay_permits":
			prop.RenovationLockUntil += 2
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4.0, 0, 100)
		case "cut_corners":
			prop.Condition = clampFloat(prop.Condition-8.0, 20.0, 100.0)
			pc.ComplianceRisk = clampFloat(pc.ComplianceRisk+3.0, 0, 100)
		}
	case modern.StoryletREVocationSTRReg:
		switch choiceID {
		case "register_str_license":
			if prop.RentAskMult < 1.0 {
				prop.RentAskMult = 1.0
			}
			prop.RentAskMult = math.Min(1.15, prop.RentAskMult+0.05)
		case "convert_long_term":
			prop.UseMode = modern.PropUseRental
		case "private_retreat_only":
			prop.ManagedByAgency = false
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3.0, 0, 100)
		}
	case modern.StoryletRENonpayingEviction:
		prop.TenantEvictionActive = false
		prop.TenantArrearsMonths = 0
		switch choiceID {
		case "file_formal_eviction":
			prop.VacantMonths = 2
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4.0, 0, 100)
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.property_eviction", map[string]kernel.ParamValue{
				"Property": kernel.EntityParam(propEnt.ID),
				"City":     kernel.EntityParam(prop.CityID),
			}), nil)
		case "cash_for_keys":
			prop.VacantMonths = 1
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2.0, 0, 100)
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.property_eviction", map[string]kernel.ParamValue{
				"Property": kernel.EntityParam(propEnt.ID),
				"City":     kernel.EntityParam(prop.CityID),
			}), nil)
		case "negotiate_payment_plan":
			if kernel.SplitRNG(ws.Seed, "re_evict_neg", propEnt.ID, ws.Clock.Tick).Float64() < 0.55 {
				prop.VacantMonths = 0
				prop.LeaseMonthsLeft = 6
			} else {
				prop.VacantMonths = 2
				prop.Condition = clampFloat(prop.Condition-8.0, 20.0, 100.0)
				ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.property_eviction", map[string]kernel.ParamValue{
					"Property": kernel.EntityParam(propEnt.ID),
					"City":     kernel.EntityParam(prop.CityID),
				}), nil)
			}
		}
	case modern.StoryletREMunicipalRezoning:
		switch choiceID {
		case "hire_zoning_counsel", "attend_public_hearing":
			prob := 0.40
			bonusBps := int64(2000)
			if choiceID == "hire_zoning_counsel" {
				prob = 0.70
				bonusBps = 2500
			} else {
				actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+5.0, 0, 100)
			}
			if kernel.SplitRNG(ws.Seed, "re_rezone", propEnt.ID, ws.Clock.Tick).Float64() < prob {
				prop.RezonedBonusBps = bonusBps
				ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.property_rezoned", map[string]kernel.ParamValue{
					"Property": kernel.EntityParam(propEnt.ID),
					"City":     kernel.EntityParam(prop.CityID),
					"Pct":      kernel.IntParam(bonusBps / 100),
				}), nil)
			}
		case "decline_rezoning":
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2.0, 0, 100)
		}
	}
	prop.CurrentValue = modern.ComputePropertyCurrentValueWithCPI(prop, propIdx, cpiIdx)
	_ = kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, prop)
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}
