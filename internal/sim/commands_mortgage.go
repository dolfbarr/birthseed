package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// --- 9. TakeMortgage (Hardened policy_rate+spread underwriting, DTI/credit/lock checks, recourse collateral) ---

type TakeMortgagePayload struct {
	CityID          kernel.EntityID `json:"city_id"`
	TargetCityDefID string          `json:"target_city_def_id,omitempty"`
	PurchasePrice   kernel.Amount   `json:"purchase_price"`
	DownPayment     kernel.Amount   `json:"down_payment"`
	IsPrimary       bool            `json:"is_primary"`
	UseMode         string          `json:"use_mode,omitempty"`          // primary | rental | vacation
	PropertyClass   string          `json:"property_class,omitempty"`    // residential | residential_multifamily | land_agri_timber | commercial_retail | commercial_office | commercial_warehouse
	PropertyTier    string          `json:"property_tier,omitempty"`     // studio..private_compound_island | mf_* | land_* | small..prime
	RateType        string          `json:"rate_type,omitempty"`         // fixed | variable
	TermMonths      int             `json:"term_months,omitempty"`       // 180 | 240 | 360
	CashPurchase    bool            `json:"cash_purchase,omitempty"`     // 100% cash (zero LoanEntity)
	JointWithSpouse bool            `json:"joint_with_spouse,omitempty"` // 50/50 spousal co-ownership & joint DTI
	Distressed      bool            `json:"distressed,omitempty"`        // -25% distressed fixer-upper
	FXCurrency      string          `json:"fx_currency,omitempty"`       // optional v5.0.0 FX-denominated mortgage trap ("chf"|"eur"|"usd")
}

type takeMortgagePlan struct {
	ActorID          kernel.EntityID
	SpouseID         kernel.EntityID
	CityID           kernel.EntityID
	TargetCityDefID  string
	NeedsPromotion   bool
	CountryID        kernel.EntityID
	CountryISO3      string
	Currency         kernel.ResourceID
	ResCcy           kernel.ResourceID
	HHPoolID         kernel.EntityID
	TreasuryID       kernel.EntityID
	LenderID         kernel.EntityID
	PurchasePrice    kernel.Amount
	MarketValueBasis kernel.Amount
	DownPayment      kernel.Amount
	SpouseDownPay    kernel.Amount
	StampDuty        kernel.Amount
	SpouseStampPay   kernel.Amount
	MonthlyPayment   kernel.Amount
	AnnualRate       float64
	BaseSpread       float64
	PMISpread        float64
	RateType         string
	TermMonths       int
	IsPrimary        bool
	UseMode          string
	CashPurchase     bool
	JointWithSpouse  bool
	Distressed       bool
	PropertyClass    string
	PropertyTier     string
	EstMonthlyRent   kernel.Amount
	TotalUnits       int
	PropIndex        float64
	BaseCPIIndex     float64
	CapacityHC       int
	DepthUSD         kernel.Amount
	OldLeaseID       kernel.ContractID
	OldLeaseDeposit  kernel.Amount
	OldLeaseCcy      kernel.ResourceID
	OldLeaseHHPoolID kernel.EntityID
	ApprovalOdds     float64 // 1.0 for cash/prime; HMDA logistic odds for borderline credit/DTI/crisis
	FXDenomCurrency  kernel.ResourceID
	FXOrigRate       float64
}

type takeMortgageHandler struct{ eng *Engine }

func (h *takeMortgageHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p TakeMortgagePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			Detail: "available from age 18",
		}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeIncarcerated,
			Status: wire.ActionStatusBlocked,
			Detail: "cannot take mortgage while incarcerated",
		}
	}
	if !p.CashPurchase && !modern.CanAccessFormalBanking(pc) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.formal_bank_required",
			Status: wire.ActionStatusPrereq,
			Detail: "formal bank account required for mortgage financing (unbanked characters may buy cash or self-build)",
		}
	}
	propClass := modern.NormalizePropertyClass(p.PropertyClass)
	isCRE := modern.IsCommercialPropertyClass(propClass)
	isIncomeOnly := modern.IsIncomeOnlyPropertyClass(propClass)
	if isIncomeOnly && (p.IsPrimary || p.UseMode == modern.PropUsePrimary) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Residential home",
			PrereqTextRU: "Жилая недвижимость",
			Detail:       "commercial real estate cannot be primary residence",
		}
	}
	if p.UseMode == modern.PropUseVacation && isIncomeOnly {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Residential home",
			PrereqTextRU: "Жилая недвижимость",
			Detail:       "vacation home requires residential property",
		}
	}
	propTier := p.PropertyTier
	if propTier == "" {
		switch {
		case isCRE:
			propTier = modern.CommGradeMid
		case modern.IsMultifamilyPropertyClass(propClass):
			propTier = modern.MFGrade4Plex
		case modern.IsLandAgriPropertyClass(propClass):
			propTier = modern.LandGradeSmallPlot
		default:
			propTier = modern.Tier1BR
		}
	}

	useMode := p.UseMode
	if useMode == "" {
		if p.IsPrimary {
			useMode = modern.PropUsePrimary
		} else if isCRE {
			useMode = modern.PropUseCommercialRent
		} else {
			useMode = modern.PropUseRental
		}
	}
	if isCRE {
		useMode = modern.PropUseCommercialRent
		p.IsPrimary = false
	} else if isIncomeOnly {
		useMode = modern.PropUseRental
		p.IsPrimary = false
	} else if useMode == modern.PropUseVacation {
		p.IsPrimary = false
	} else if useMode == modern.PropUsePrimary {
		p.IsPrimary = true
	} else {
		useMode = modern.PropUseRental
		p.IsPrimary = false
	}

	if p.Distressed {
		if modern.IsLandAgriPropertyClass(propClass) || propTier == modern.TierPrivateIsland ||
			propTier == modern.MFGrade40Unit || isCRE {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqTextEN: "Eligible Tier",
				PrereqTextRU: "Подходящий тип",
				Detail:       "distressed fixer-upper not available",
			}
		}
	}

	var spouseID kernel.EntityID
	var spouseEnt *kernel.Entity
	if p.JointWithSpouse {
		spouseID, spouseEnt = findLivingSpouseOrCivilPartner(state, actor.ID)
		if spouseID == 0 || spouseEnt == nil {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Spouse / Partner",
				PrereqTextRU: "Супруг / Партнёр",
				Detail:       "joint_mortgage_requires_spouse",
			}
		}
	}

	cs := actor.BaseStats["core:stat:credit_score"]
	if spouseEnt != nil {
		sc := spouseEnt.BaseStats["core:stat:credit_score"]
		if blend := 0.6*cs + 0.4*sc; blend > cs {
			cs = blend
		}
	}
	if !p.CashPurchase {
		if state.Clock.Tick < pc.MortgageLockUntilTick || state.Clock.Tick < pc.BankruptUntilTick {
			lockUntil := pc.MortgageLockUntilTick
			if pc.BankruptUntilTick > lockUntil {
				lockUntil = pc.BankruptUntilTick
			}
			rem := int(lockUntil - state.Clock.Tick)
			if rem < 1 {
				rem = 1
			}
			return ActionPlan{}, &ActionBlockedError{
				Status:         wire.ActionStatusCooldown,
				CooldownMonths: rem,
				Detail:         "mortgage locked due to prior foreclosure or bankruptcy",
			}
		}
		if cs < 580 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Credit 580+",
				PrereqTextRU: "Рейтинг 580+",
				Detail:       "credit score below minimum 580",
			}
		}
	}

	cityID := p.CityID
	targetDefID := strings.TrimSpace(p.TargetCityDefID)
	if cityID == 0 && targetDefID == "" {
		cityID = pc.ResidenceCityID
	}
	tgtCtx, err := h.eng.resolveRealEstateCityContext(state, "en", cityID, targetDefID)
	if err != nil {
		return ActionPlan{}, err
	}
	if p.IsPrimary && tgtCtx.CityID != pc.ResidenceCityID {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Local city",
			PrereqTextRU: "Текущий город",
			Detail:       "primary residence must be in current residence city",
		}
	}

	citISO := resolveCountryISO3(state, h.eng.Components, pc.CitizenshipCountryID)
	cits := modern.EffectiveCitizenships(pc, citISO)
	hasBloc, _ := modern.SharesMobilityBloc(cits, tgtCtx.CountryISO3)
	av := modern.FindActiveVisa(pc.ActiveVisas, tgtCtx.CountryISO3, state.Clock.Tick)
	if !modern.HasCitizenship(pc, citISO, tgtCtx.CountryISO3) && !hasBloc {
		if !p.CashPurchase && av != nil && (av.Kind == modern.VisaDigitalNomad || av.Kind == modern.VisaShortStay) {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqTextEN: "Long-Term Residency",
				PrereqTextRU: "Долгосрочный ВНЖ",
				Detail:       "nomad_visa_forbids_mortgage",
			}
		}
	}
	isPR := av != nil && (av.Kind == modern.VisaPermanentRes || av.Kind == modern.VisaInvestor)
	foreignPol := modern.LookupForeignRealEstatePolicy(cits, hasBloc, isPR, tgtCtx.CountryISO3)

	if p.CashPurchase {
		p.DownPayment = p.PurchasePrice
	}
	if p.PurchasePrice <= 0 || p.DownPayment <= 0 || p.DownPayment > p.PurchasePrice {
		return ActionPlan{}, fmt.Errorf("%w: invalid mortgage price/down payment", ErrInvalidCommand)
	}
	if !p.CashPurchase && p.DownPayment >= p.PurchasePrice {
		return ActionPlan{}, fmt.Errorf("%w: invalid mortgage price/down payment", ErrInvalidCommand)
	}

	marketBasis := p.PurchasePrice
	if p.Distressed {
		if mb, mErr := kernel.MulDiv(p.PurchasePrice, 100, 75); mErr == nil && mb > marketBasis {
			marketBasis = mb
		}
	}
	stampDuty := kernel.Amount(0)
	if foreignPol.StampDutyBps > 0 {
		if sd, mErr := kernel.MulDiv(p.PurchasePrice, foreignPol.StampDutyBps, 10_000); mErr == nil && sd > 0 {
			stampDuty = sd
		}
	}

	rateType := p.RateType
	if rateType != modern.RateTypeVariable {
		rateType = modern.RateTypeFixed
	}
	termMonths := p.TermMonths
	if termMonths != 180 && termMonths != 240 && termMonths != 360 {
		termMonths = 240
	}

	var spreadAdd float64
	var creditCrisis bool
	var inclDownAdd int64
	if tgtCtx.CountryID != 0 {
		spreadAdd, creditCrisis, _ = macroCreditHooks(state, h.eng.Components, tgtCtx.CountryID)
		if cEnt := state.Entities.Get(tgtCtx.CountryID); cEnt != nil {
			if cCC, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry); okCC {
				var inclSpread float64
				inclDownAdd, inclSpread, _ = modern.FinancialInclusionCreditAdjustment(cCC.AccountOwnershipRate)
				spreadAdd += inclSpread
			}
		}
	}
	spreadAdd += foreignPol.RateSpreadAdd

	var monthlyPayment kernel.Amount
	var annualRate, baseSpread, pmiSpread float64
	if !p.CashPurchase {
		minPct := int64(20)
		if isIncomeOnly {
			minPct = 25
			if creditCrisis {
				minPct = 35
			}
		} else if p.PropertyTier != "" && p.IsPrimary && cs >= 700 && !foreignPol.IsForeign {
			minPct = 10
		}
		minPct += inclDownAdd
		if minPct > 60 {
			minPct = 60
		}
		if foreignPol.IsForeign {
			if fMin := int64(100 - foreignPol.MaxLTVPct); fMin > minPct {
				minPct = fMin
			}
		}
		if p.Distressed && minPct < 25 {
			minPct = 25
		}
		minDown, _ := kernel.MulDiv(p.PurchasePrice, minPct, 100)
		if p.DownPayment < minDown {
			return ActionPlan{}, &ActionBlockedError{
				Status:        wire.ActionStatusNeedCash,
				Code:          "modern.err.cmd.down_payment_pct",
				Params:        map[string]kernel.ParamValue{"Pct": kernel.StrParam(fmt.Sprintf("%d", minPct))},
				RequiredMinor: minDown,
				RequiredCcy:   tgtCtx.Currency,
				Detail:        fmt.Sprintf("minimum %d%% down payment required", minPct),
			}
		}
	}

	var spouseDownPay, spouseStampPay kernel.Amount
	if spouseID != 0 {
		halfDown := p.DownPayment / 2
		halfStamp := stampDuty / 2
		spouseAvailTarget := maxAffordableInTargetCcy(state, spouseID, tgtCtx.Currency, halfDown+halfStamp, tgtCtx.FXRate)
		spouseDownPay = min(spouseAvailTarget, halfDown)
		remSpouse := max(spouseAvailTarget-spouseDownPay, 0)
		spouseStampPay = min(remSpouse, halfStamp)
	}
	actorCashReq := (p.DownPayment - spouseDownPay) + (stampDuty - spouseStampPay)
	if !canAffordWithAutoFX(state, actor.ID, tgtCtx.Currency, resCC.Currency, actorCashReq, tgtCtx.FXRate) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: actorCashReq,
			RequiredCcy:   tgtCtx.Currency,
			Detail:        "insufficient funds for down payment",
		}
	}

	// Compute income & existing debt safely in residence currency, then convert to target currency via tgtCtx.FXRate/resFX.
	resFX := state.Ledger.FXRates[resCC.Currency]
	if resFX <= 0 {
		resFX = 1.0
	}
	convertResToTarget := func(amt kernel.Amount) kernel.Amount {
		if amt == 0 || resCC.Currency == tgtCtx.Currency {
			return amt
		}
		return kernel.Amount(math.Round(float64(amt) * (tgtCtx.FXRate / resFX)))
	}
	existingDebtLocal := convertResToTarget(h.eng.activeMonthlyDebtLocal(state, actor.ID, resCC.Currency))

	approvalOdds := 1.0
	var underwritingFactors []wire.OddsFactorDTO
	if !p.CashPurchase {
		loanPrincipal := p.PurchasePrice - p.DownPayment
		ltv := float64(loanPrincipal) / float64(p.PurchasePrice)
		annualRate, baseSpread, pmiSpread = modern.ComputeMortgageAnnualRate(tgtCtx.PolicyRate, cs, propClass, p.IsPrimary, rateType, termMonths, ltv, spreadAdd)
		monthlyPayment = modern.AmortizedMonthlyPayment(loanPrincipal, annualRate, termMonths)

		actorIncRes := h.eng.qualifyingMonthlyIncomeLocal(state, actor, pc, resCC)
		if careerComp, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); hasCar && careerComp.MonthlySalary > 0 {
			grossRes := modern.ConvertCurrencyFX(state, careerComp.MonthlySalary, careerComp.Currency, resCC.Currency)
			if passiveRes := h.eng.monthlyPassiveIncomeLocal(state, actor, resCC); grossRes+passiveRes > actorIncRes {
				actorIncRes = grossRes + passiveRes
			}
		}
		monthlyIncomeLocal := convertResToTarget(actorIncRes)
		if spouseEnt != nil {
			if spPC, hasSPC, _ := kernel.GetComponent[modern.PersonComponent](spouseEnt, h.eng.Components, modern.CompPerson); hasSPC {
				spIncRes := h.eng.qualifyingMonthlyIncomeLocal(state, spouseEnt, spPC, resCC)
				if spCar, hasSC, _ := kernel.GetComponent[modern.CareerComponent](spouseEnt, h.eng.Components, modern.CompCareer); hasSC && spCar.MonthlySalary > 0 {
					grossSp := modern.ConvertCurrencyFX(state, spCar.MonthlySalary, spCar.Currency, resCC.Currency)
					if passiveSp := h.eng.monthlyPassiveIncomeLocal(state, spouseEnt, resCC); grossSp+passiveSp > spIncRes {
						spIncRes = grossSp + passiveSp
					}
				}
				monthlyIncomeLocal += convertResToTarget(spIncRes)
			}
		}
		dtiCapPct := int64(45)
		if creditCrisis {
			dtiCapPct = 36
		}
		maxAllowedDebt, _ := kernel.MulDiv(monthlyIncomeLocal, dtiCapPct, 100)
		if monthlyPayment+existingDebtLocal > maxAllowedDebt {
			return ActionPlan{}, &ActionBlockedError{
				Status:    wire.ActionStatusPrereq,
				PrereqKey: "modern.prereq.income_dti",
				Detail: fmt.Sprintf("mortgage fails %d%% DTI underwriting (payment %s > allowed %s)",
					dtiCapPct,
					h.eng.FormatDisplayMoney(monthlyPayment+existingDebtLocal, tgtCtx.Currency),
					h.eng.FormatDisplayMoney(maxAllowedDebt, tgtCtx.Currency)),
			}
		}
		dtiRatio := 0.0
		if monthlyIncomeLocal > 0 {
			dtiRatio = float64(monthlyPayment+existingDebtLocal) / float64(monthlyIncomeLocal)
		}
		// v5.0.0: 6-axis structural housing/credit bias (ageism 60+, sexism WBLAssets, racism/caste, classism, ableism).
		var resCityBias modern.CityComponent
		if rcEnt := state.Entities.Get(pc.ResidenceCityID); rcEnt != nil {
			resCityBias, _, _ = kernel.GetComponent[modern.CityComponent](rcEnt, h.eng.Components, modern.CompCity)
		}
		creditBias := modern.EvaluateStructuralBias(modern.BuildBiasContext(state, h.eng.Components, actor, pc, resCityBias, resCC, "real_estate", 2, false, h.eng.contentFilter, h.eng.leaveOutFrightening))
		if cs < 700 || dtiRatio > 0.36 || creditCrisis || creditBias.HousingCreditLogOdds < -0.15 {
			uw := modern.ComputeMortgageUnderwritingOdds(cs, dtiRatio, ltv, creditCrisis)
			approvalOdds = uw.FinalOdds
			for _, f := range uw.Factors {
				underwritingFactors = append(underwritingFactors, wire.OddsFactorDTO{
					Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
					Delta:  f.Delta,
				})
			}
			if math.Abs(creditBias.HousingCreditLogOdds) > 1e-4 {
				approvalOdds = modern.ComputeLogOddsProb(approvalOdds, []modern.LogOddsFactor{{LogOddsDelta: creditBias.HousingCreditLogOdds}}, 0.10, 0.99)
				for _, bf := range creditBias.Factors {
					underwritingFactors = append(underwritingFactors, wire.OddsFactorDTO{
						Source: wire.LocalizedText{Key: bf.Key, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(bf.Key, nil))},
						Delta:  bf.Delta,
					})
				}
			}
		}
	}

	var fxDenomCcy kernel.ResourceID
	var fxOrigRate float64
	if !p.CashPurchase && strings.TrimSpace(p.FXCurrency) != "" {
		candFX := kernel.ResourceID(strings.ToLower(strings.TrimSpace(p.FXCurrency)))
		if !modern.IsSupportedRetailFXCurrency(candFX) {
			return ActionPlan{}, fmt.Errorf("%w: unsupported fx_currency %q", ErrInvalidCommand, p.FXCurrency)
		}
		if candFX != tgtCtx.Currency {
			fxDenomCcy = candFX
			lFX := state.Ledger.FXRates[tgtCtx.Currency]
			dFX := state.Ledger.FXRates[candFX]
			if lFX > 0 && dFX > 0 {
				fxOrigRate = lFX / dFX
			} else {
				fxOrigRate = 1.0
			}
		}
	}

	scaledTargetWage := modern.ScaledNominalAmount(tgtCtx.MedianFormalWage, tgtCtx.CPIIndex, state.RedenomFactor[tgtCtx.Currency])
	_, estMonthlyRent, _, capHC := modern.EstimatePropertyMarketQuote(scaledTargetWage, tgtCtx.RentIndex, tgtCtx.PropertyIndex, propClass, propTier)
	totalUnits := 0
	if modern.IsMultifamilyPropertyClass(propClass) {
		totalUnits = modern.LookupMultifamilySpec(propTier).Units
	}

	var oldLeaseID kernel.ContractID
	var oldLeaseDeposit kernel.Amount
	var oldLeaseCcy kernel.ResourceID
	var oldLeaseHHPoolID kernel.EntityID
	if p.IsPrimary && pc.PrimaryLeaseContractID != 0 {
		if oldC := state.Contracts.Get(pc.PrimaryLeaseContractID); oldC != nil && oldC.Active && oldC.Kind == "rent" {
			oldLeaseID = oldC.ID
			oldLeaseDeposit = pc.LeaseDepositHeld
			oldLeaseCcy = resCC.Currency
			oldLeaseHHPoolID = resCC.HouseholdPoolID
		}
	}

	mortDeltaEN := "100% Cash"
	mortDeltaRef := textRefPtr("modern.preview.full_cash", nil)
	if !p.CashPurchase {
		amtStr := h.eng.FormatDisplayMoney(monthlyPayment, tgtCtx.Currency)
		mortDeltaEN = "+" + amtStr + "/mo"
		mortDeltaRef = textRefPtr("modern.preview.plus_money_mo", map[string]kernel.ParamValue{
			"Amount": kernel.StrParam(amtStr),
		})
	}

	deltas := []PlanDelta{
		{
			Label:  kernel.NewTextRef("modern.delta.property", nil),
			Before: h.eng.FormatDisplayMoney(0, tgtCtx.Currency),
			After:  h.eng.FormatDisplayMoney(marketBasis, tgtCtx.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(p.DownPayment-spouseDownPay, tgtCtx.Currency),
		},
		{
			Label:    kernel.NewTextRef("modern.delta.mortgage", nil),
			Before:   h.eng.FormatDisplayMoney(existingDebtLocal, tgtCtx.Currency),
			After:    h.eng.FormatDisplayMoney(existingDebtLocal+monthlyPayment, tgtCtx.Currency),
			Delta:    mortDeltaEN,
			DeltaRef: mortDeltaRef,
		},
	}
	if stampDuty > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.stamp_duty", nil),
			Before: fmt.Sprintf("%.1f%%", float64(foreignPol.StampDutyBps)/100.0),
			After:  h.eng.FormatDisplayMoney(stampDuty, tgtCtx.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(stampDuty-spouseStampPay, tgtCtx.Currency),
		})
	}
	if p.JointWithSpouse {
		deltas = append(deltas, PlanDelta{
			Label:    kernel.NewTextRef("modern.delta.co_owner", nil),
			Before:   "100%",
			After:    "50% / 50%",
			Delta:    fmt.Sprintf("-%s", h.eng.FormatDisplayMoney(spouseDownPay+spouseStampPay, tgtCtx.Currency)),
			DeltaRef: textRefPtr("modern.preview.spouse_share", nil),
		})
	}

	oddsDTO := &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true}
	var guaranteed, onSuccess []PlanDelta
	if approvalOdds < 1.0 {
		oddsDTO = &wire.OddsBreakdownDTO{
			BaseRate:      0.84,
			Factors:       underwritingFactors,
			FinalOdds:     approvalOdds,
			Deterministic: false,
		}
		onSuccess = deltas
	} else {
		guaranteed = deltas
	}

	return ActionPlan{
		CommandType:      CmdTakeMortgage,
		GuaranteedDeltas: guaranteed,
		OnSuccess:        onSuccess,
		Odds:             oddsDTO,
		InternalData: takeMortgagePlan{
			ActorID:          actor.ID,
			SpouseID:         spouseID,
			CityID:           tgtCtx.CityID,
			TargetCityDefID:  tgtCtx.CityDefID,
			NeedsPromotion:   tgtCtx.NeedsPromotion,
			CountryID:        tgtCtx.CountryID,
			CountryISO3:      tgtCtx.CountryISO3,
			Currency:         tgtCtx.Currency,
			ResCcy:           resCC.Currency,
			HHPoolID:         tgtCtx.HHPoolID,
			TreasuryID:       tgtCtx.TreasuryID,
			LenderID:         tgtCtx.LenderID,
			PurchasePrice:    p.PurchasePrice,
			MarketValueBasis: marketBasis,
			DownPayment:      p.DownPayment,
			SpouseDownPay:    spouseDownPay,
			StampDuty:        stampDuty,
			SpouseStampPay:   spouseStampPay,
			MonthlyPayment:   monthlyPayment,
			AnnualRate:       annualRate,
			BaseSpread:       baseSpread,
			PMISpread:        pmiSpread,
			RateType:         rateType,
			TermMonths:       termMonths,
			IsPrimary:        p.IsPrimary,
			UseMode:          useMode,
			CashPurchase:     p.CashPurchase,
			JointWithSpouse:  p.JointWithSpouse,
			Distressed:       p.Distressed,
			PropertyClass:    propClass,
			PropertyTier:     propTier,
			EstMonthlyRent:   estMonthlyRent,
			TotalUnits:       totalUnits,
			PropIndex:        tgtCtx.PropertyIndex,
			BaseCPIIndex:     tgtCtx.CPIIndex,
			CapacityHC:       capHC,
			DepthUSD:         tgtCtx.MonthlyDepthUSD,
			OldLeaseID:       oldLeaseID,
			OldLeaseDeposit:  oldLeaseDeposit,
			OldLeaseCcy:      oldLeaseCcy,
			OldLeaseHHPoolID: oldLeaseHHPoolID,
			ApprovalOdds:     approvalOdds,
			FXDenomCurrency:  fxDenomCcy,
			FXOrigRate:       fxOrigRate,
		},
	}, nil
}

func (h *takeMortgageHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(takeMortgagePlan)
	if !ok {
		return fmt.Errorf("%w: invalid take_mortgage plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if !p.CashPurchase && p.ApprovalOdds > 0 && p.ApprovalOdds < 1.0 {
		if ws.RNG.Float64() >= p.ApprovalOdds {
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.v400_mortgage_underwriting_denied", nil), nil)
			return nil
		}
	}
	if p.NeedsPromotion && p.TargetCityDefID != "" {
		promotedCtryID, promotedCityID, err := h.eng.PromoteCityToActive(p.TargetCityDefID)
		if err != nil {
			return err
		}
		p.CountryID = promotedCtryID
		p.CityID = promotedCityID
		if ctEnt := ws.Entities.Get(promotedCtryID); ctEnt != nil {
			if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, ctx.Components, modern.CompCountry); hasCC {
				p.Currency = cc.Currency
				p.HHPoolID = cc.HouseholdPoolID
				p.TreasuryID = cc.TreasuryID
				p.LenderID = cc.CentralBankID
			}
		}
	}

	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	payReason := "mortgage:down_payment"
	if p.CashPurchase {
		payReason = "property:cash_purchase"
	}
	actorDown := p.DownPayment - p.SpouseDownPay
	if actorDown > 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.ResCcy, actorDown, depth, payReason); err != nil {
			return err
		}
	}
	if p.SpouseDownPay > 0 && p.SpouseID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.SpouseID, p.HHPoolID, p.Currency, p.ResCcy, p.SpouseDownPay, depth, payReason+":co_owner"); err != nil {
			return err
		}
	}
	if p.StampDuty > 0 && p.TreasuryID != 0 {
		actorStamp := p.StampDuty - p.SpouseStampPay
		if actorStamp > 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.ResCcy, actorStamp, depth, "property:foreign_stamp_duty"); err != nil {
				return err
			}
		}
		if p.SpouseStampPay > 0 && p.SpouseID != 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.SpouseID, p.TreasuryID, p.Currency, p.ResCcy, p.SpouseStampPay, depth, "property:foreign_stamp_duty:co_owner"); err != nil {
				return err
			}
		}
	}

	defID := "modern:property:residential"
	nameKey := "modern.property.name"
	if modern.IsCommercialPropertyClass(p.PropertyClass) {
		defID = "modern:property:" + p.PropertyClass
		nameKey = "modern.property.cre_name"
	} else if modern.IsMultifamilyPropertyClass(p.PropertyClass) {
		defID = "modern:property:" + p.PropertyClass
	} else if modern.IsLandAgriPropertyClass(p.PropertyClass) {
		defID = "modern:property:" + p.PropertyClass
	}
	propEnt := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindProperty,
		DefID:     defID,
		NameRef:   kernel.NewTextRef(nameKey, map[string]kernel.ParamValue{"City": kernel.EntityParam(p.CityID)}),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	cond := 100.0
	vacMo := 0
	var monthlyRent kernel.Amount
	if modern.IsMultifamilyPropertyClass(p.PropertyClass) || modern.IsLandAgriPropertyClass(p.PropertyClass) {
		monthlyRent = p.EstMonthlyRent
	}
	if p.Distressed {
		cond = 38.0
		vacMo = 3
	}
	var coOwnerID kernel.EntityID
	var coShareBps int64
	if p.JointWithSpouse && p.SpouseID != 0 {
		coOwnerID = p.SpouseID
		coShareBps = 5000
	}
	propComp := modern.PropertyComponent{
		CityID:                p.CityID,
		Currency:              p.Currency,
		PurchasePrice:         p.PurchasePrice,
		MarketValueBasis:      p.MarketValueBasis,
		PurchaseStampDuty:     p.StampDuty,
		CurrentValue:          p.PurchasePrice,
		MonthlyRent:           monthlyRent,
		IsPrimary:             p.IsPrimary,
		UseMode:               p.UseMode,
		OccupancyLockUntil:    ws.Clock.Tick + 12,
		VacantMonths:          vacMo,
		PropertyClass:         p.PropertyClass,
		PropertyTier:          p.PropertyTier,
		BaselinePropertyIndex: p.PropIndex,
		BaselineCPIIndex:      p.BaseCPIIndex,
		Condition:             cond,
		RentAskMult:           1.0,
		CapacityHeadcount:     p.CapacityHC,
		AcquiredTick:          ws.Clock.Tick,
		CoOwnerID:             coOwnerID,
		CoOwnerShareBps:       coShareBps,
		JointMortgage:         p.JointWithSpouse && !p.CashPurchase,
		DistressedPurchase:    p.Distressed,
		TotalUnits:            p.TotalUnits,
		OccupiedUnits:         p.TotalUnits,
	}
	propComp.CurrentValue = modern.ComputePropertyCurrentValueWithCPI(propComp, p.PropIndex, p.BaseCPIIndex)

	ws.Graph.Add(kernel.Relation{From: p.ActorID, To: propEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	if !p.CashPurchase && p.PurchasePrice > p.DownPayment {
		loanPrincipal := p.PurchasePrice - p.DownPayment
		lender := p.LenderID
		if lender == 0 {
			lender = p.HHPoolID
		}
		loanEnt := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindLoan,
			DefID:     "modern:loan:mortgage",
			NameRef:   kernel.NewTextRef("modern.loan_kind.mortgage", nil),
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		contract := ws.Contracts.Add(kernel.Contract{
			Kind:               "mortgage",
			Direction:          kernel.DirectionOutflow,
			Priority:           kernel.PrioritySecuredDebt,
			Payer:              p.ActorID,
			Payee:              lender,
			Resource:           p.Currency,
			Amount:             p.MonthlyPayment,
			CollateralEntityID: propEnt.ID,
			OnDefault:          kernel.DefaultGracePeriod,
			GraceLimit:         3,
			Source:             kernel.NewTextRef(nameKey, map[string]kernel.ParamValue{"City": kernel.EntityParam(p.CityID)}),
			CreatedAt:          ws.Clock.Tick,
			ExpiresAt:          ws.Clock.Tick + kernel.Tick(p.TermMonths),
			Active:             true,
		})
		resetCadence := 0
		var nextReset kernel.Tick
		if p.RateType == modern.RateTypeVariable {
			resetCadence = 12
			nextReset = ws.Clock.Tick + 12
		}
		var coBorrowID kernel.EntityID
		var coBorrowBps int64
		if p.JointWithSpouse && p.SpouseID != 0 {
			coBorrowID = p.SpouseID
			coBorrowBps = 5000
		}
		_ = kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, modern.LoanComponent{
			LoanKind:              modern.LoanKindMortgage,
			RateType:              p.RateType,
			CountryID:             p.CountryID,
			Currency:              p.Currency,
			LenderID:              lender,
			CollateralEntityID:    propEnt.ID,
			ContractID:            contract.ID,
			OriginalPrincipal:     loanPrincipal,
			RemainingPrincipal:    loanPrincipal,
			AnnualRate:            p.AnnualRate,
			BaseSpread:            p.BaseSpread,
			InitialRate:           p.AnnualRate,
			TermMonths:            p.TermMonths,
			RemainingMonths:       p.TermMonths,
			ResetCadenceTicks:     resetCadence,
			NextResetTick:         nextReset,
			PMISpread:             p.PMISpread,
			CoBorrowerID:          coBorrowID,
			CoBorrowerShareBps:    coBorrowBps,
			FXDenominatedCurrency: p.FXDenomCurrency,
			FXOriginationRate:     p.FXOrigRate,
		})
		ws.Graph.Add(kernel.Relation{From: p.ActorID, To: loanEnt.ID, Kind: kernel.RelOwes, CreatedAt: ws.Clock.Tick})
		propComp.LoanEntityID = loanEnt.ID
	}

	if err := kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, propComp); err != nil {
		return err
	}
	if p.IsPrimary {
		clearOtherPrimaryResidences(ws, ctx.Components, p.ActorID, propEnt.ID, p.CityID)
		if p.OldLeaseID != 0 {
			if c := ws.Contracts.Get(p.OldLeaseID); c != nil {
				c.Active = false
				c.ArrearsAmount = 0
			}
			ws.Contracts.RebuildIndexes()
		}
		if p.OldLeaseDeposit > 0 && p.OldLeaseHHPoolID != 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, p.OldLeaseHHPoolID, p.ActorID, p.OldLeaseCcy, p.OldLeaseDeposit, "housing:deposit_refund_on_purchase", true); err != nil {
				return err
			}
		}
		if actor := ws.Entities.Get(p.ActorID); actor != nil {
			if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okP {
				pc.PrimaryLeaseContractID = 0
				pc.LeaseDepositHeld = 0
				pc.LeaseLockUntilTick = 0
				pc.HousingMode = modern.HousingOwnedPrimary
				pc.HousingTier = p.PropertyTier
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			}
		}
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.mortgage", map[string]kernel.ParamValue{
		"City": kernel.EntityParam(p.CityID),
	}), nil)
	return nil
}
