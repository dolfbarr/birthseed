package sim

import (
	"fmt"
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (e *Engine) QueryLoans(lang string) []LoanRow {
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return nil
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return nil
	}
	cs := actor.BaseStats["core:stat:credit_score"]
	var out []LoanRow
	for _, lid := range modern.SortedLoanIDsForActor(ws, actor.ID) {
		lEnt := ws.Entities.Get(lid)
		if lEnt == nil || !lEnt.Alive {
			continue
		}
		lc, ok, _ := kernel.GetComponent[modern.LoanComponent](lEnt, e.Components, modern.CompLoan)
		if !ok {
			continue
		}
		var colName string
		var colVal kernel.Amount
		if lc.CollateralEntityID != 0 {
			if cEnt := ws.Entities.Get(lc.CollateralEntityID); cEnt != nil {
				colName = e.RenderTextRef(lang, cEnt.NameRef)
				if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](cEnt, e.Components, modern.CompProperty); okP {
					colVal = prop.CurrentValue
				}
			}
		}
		var mPay kernel.Amount
		if lc.ContractID != 0 {
			if mc := ws.Contracts.Get(lc.ContractID); mc != nil && mc.Active {
				mPay = mc.Amount
			}
		}
		canRefi := false
		refiReason := ""
		if lc.LoanKind == modern.LoanKindMortgage && lc.RemainingPrincipal > 0 {
			canRefi = true
			lastTouch := lEnt.CreatedAt
			if lc.LastRefiTick > lastTouch {
				lastTouch = lc.LastRefiTick
			}
			switch {
			case cs < 620:
				canRefi = false
				refiReason = pickLangLocal(lang, "Requires 620+ Credit Score", "Нужен рейтинг 620+")
			case ws.Clock.Tick < lastTouch+12:
				canRefi = false
				refiReason = pickLangLocal(lang, fmt.Sprintf("12m lock (%dm left)", (lastTouch+12)-ws.Clock.Tick), fmt.Sprintf("Ожидание (%d мес.)", (lastTouch+12)-ws.Clock.Tick))
			case colVal <= 0 || float64(lc.RemainingPrincipal)/float64(colVal) > 0.8501:
				canRefi = false
				refiReason = e.RenderTextRef(lang, kernel.NewTextRef("modern.err.refi_ltv_exceeded", nil))
			}
		}
		out = append(out, LoanRow{
			LoanID:              lid,
			ContractID:          lc.ContractID,
			LoanKind:            lc.LoanKind,
			LoanKindText:        loanKindLabel(lang, lc.LoanKind),
			RateType:            lc.RateType,
			RateTypeText:        rateTypeLabel(lang, lc.RateType),
			CollateralEntityID:  lc.CollateralEntityID,
			CollateralName:      colName,
			Currency:            lc.Currency,
			OriginalPrincipal:   lc.OriginalPrincipal,
			RemainingPrincipal:  lc.RemainingPrincipal,
			RemainingText:       e.FormatDisplayMoney(lc.RemainingPrincipal, lc.Currency),
			CreditLimit:         lc.CreditLimit,
			CreditLimitText:     e.FormatDisplayMoney(lc.CreditLimit, lc.Currency),
			MonthlyPaymentLocal: mPay,
			MonthlyPaymentText:  e.FormatDisplayMoney(mPay, lc.Currency),
			AnnualRate:          lc.AnnualRate,
			PMISpread:           lc.PMISpread,
			RemainingMonths:     lc.RemainingMonths,
			CanRefinance:        canRefi,
			RefiBlockReason:     refiReason,
			MarginCallCount:     lc.MarginCallCount,
		})
	}
	// Surface co-borrower loans, pending deferred student loans, overdrafts, and arrears so QueryLoans
	// reconciles 1:1 with ComputeTotalDebt (PT-19).
	if ws.Graph != nil {
		for _, lid := range ws.Entities.ByKind(kernel.KindLoan) {
			lEnt := ws.Entities.Get(lid)
			if lEnt == nil || !lEnt.Alive || len(ws.Graph.FindBetween(actor.ID, lid, kernel.RelOwes)) > 0 {
				continue
			}
			lc, ok, _ := kernel.GetComponent[modern.LoanComponent](lEnt, e.Components, modern.CompLoan)
			if !ok || lc.RemainingPrincipal <= 0 || lc.CoBorrowerID != actor.ID || lc.CoBorrowerShareBps <= 0 || lc.CoBorrowerShareBps >= 10_000 {
				continue
			}
			coDebt, mErr := kernel.MulDiv(lc.RemainingPrincipal, lc.CoBorrowerShareBps, 10_000)
			if mErr != nil || coDebt <= 0 {
				continue
			}
			out = append(out, LoanRow{
				LoanID:             lid,
				ContractID:         lc.ContractID,
				LoanKind:           "coborrower_" + lc.LoanKind,
				LoanKindText:       e.RenderTextRef(lang, kernel.NewTextRef("modern.loan.coborrower", nil)),
				RateType:           lc.RateType,
				RateTypeText:       rateTypeLabel(lang, lc.RateType),
				Currency:           lc.Currency,
				OriginalPrincipal:  coDebt,
				RemainingPrincipal: coDebt,
				RemainingText:      e.FormatDisplayMoney(coDebt, lc.Currency),
				AnnualRate:         lc.AnnualRate,
				RemainingMonths:    lc.RemainingMonths,
			})
		}
	}
	if ws.Ledger != nil {
		if acct, ok := ws.Ledger.Accounts[actor.ID]; ok && len(acct) > 0 {
			for ccy, bal := range acct {
				if bal < 0 {
					od := -bal
					out = append(out, LoanRow{
						LoanKind:           "overdraft",
						LoanKindText:       e.RenderTextRef(lang, kernel.NewTextRef("modern.loan.overdraft", nil)),
						Currency:           ccy,
						OriginalPrincipal:  od,
						RemainingPrincipal: od,
						RemainingText:      e.FormatDisplayMoney(od, ccy),
					})
				}
			}
		}
	}
	if ws.Contracts != nil {
		for _, c := range ws.Contracts.OutflowsForPayer(actor.ID) {
			if c.ArrearsAmount <= 0 {
				continue
			}
			kindKey := "modern.loan.household_arrears"
			if c.Kind == "medical_collections" {
				kindKey = "modern.loan.medical_collections"
			}
			out = append(out, LoanRow{
				ContractID:         c.ID,
				LoanKind:           "arrears_" + c.Kind,
				LoanKindText:       e.RenderTextRef(lang, kernel.NewTextRef(kindKey, nil)),
				Currency:           c.Resource,
				OriginalPrincipal:  c.ArrearsAmount,
				RemainingPrincipal: c.ArrearsAmount,
				RemainingText:      e.FormatDisplayMoney(c.ArrearsAmount, c.Resource),
			})
		}
	}
	// Surface Income-Contingent & Pending Deferred Student Loans stored on PersonComponent (v2.3.0 S7 / PT-19).
	if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okP {
		for _, sl := range pc.PendingStudentLoans {
			if sl.Principal <= 0 {
				continue
			}
			out = append(out, LoanRow{
				LoanKind:           "student_deferred",
				LoanKindText:       e.RenderTextRef(lang, kernel.NewTextRef("modern.loan.pending_student", nil)),
				RateType:           "fixed",
				RateTypeText:       rateTypeLabel(lang, "fixed"),
				Currency:           sl.Currency,
				OriginalPrincipal:  sl.Principal,
				RemainingPrincipal: sl.Principal,
				RemainingText:      e.FormatDisplayMoney(sl.Principal, sl.Currency),
				AnnualRate:         sl.AnnualRate,
				RemainingMonths:    sl.TermMonths,
			})
		}
		for _, icl := range pc.ActiveICLLoans {
			if icl.RemainingPrincipal <= 0 {
				continue
			}
			out = append(out, LoanRow{
				LoanKind:           "student_icl",
				LoanKindText:       e.RenderCatalogKey(lang, "ui.loan.student_icl", nil),
				RateType:           "income_contingent",
				RateTypeText:       fmt.Sprintf("%.0f%% > %s", icl.RepaymentRate*100, e.FormatDisplayMoney(icl.RepaymentThresholdLocal, icl.Currency)),
				Currency:           icl.Currency,
				OriginalPrincipal:  icl.RemainingPrincipal,
				RemainingPrincipal: icl.RemainingPrincipal,
				RemainingText:      e.FormatDisplayMoney(icl.RemainingPrincipal, icl.Currency),
				AnnualRate:         icl.AnnualRate,
				RemainingMonths:    icl.WriteOffMonthsLeft,
			})
		}
	}
	return out
}

// QueryHousingSummary returns current primary housing configuration, lease lock details, and 5 rental tiers.
func (e *Engine) QueryHousingSummary(lang string) HousingSummaryView {
	v := HousingSummaryView{Currency: kernel.ReserveCurrency}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return v
	}
	ws := e.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return v
	}
	v.Currency = cc.Currency
	v.Mode = pc.HousingMode
	if v.Mode == "" {
		v.Mode = modern.HousingRoommates
	}
	v.Tier = pc.HousingTier
	if v.Tier == "" {
		v.Tier = modern.Tier1BR
	}
	v.ModeText = housingModeLabel(lang, v.Mode)
	v.TierText = housingTierLabel(lang, v.Tier)
	v.HasLivingLocalParent = actorHasLivingLocalParent(ws, e.Components, actor.ID, pc.ResidenceCityID)
	for _, eid := range e.sortedOwnedPropertyIDs(actor.ID) {
		if pEnt := ws.Entities.Get(eid); pEnt != nil && pEnt.Alive {
			if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, e.Components, modern.CompProperty); okP &&
				prop.CityID == pc.ResidenceCityID && !modern.IsIncomeOnlyPropertyClass(prop.PropertyClass) && prop.OccupiedByBusinessID == 0 {
				v.HasOwnedLocalHome = true
				break
			}
		}
	}
	v.OvercrowdedSlots = modern.ComputeOvercrowdedSlots(pc.HousingMode, pc.HousingTier, countMinorChildrenInCity(ws, e.Components, actor.ID, pc.ResidenceCityID))

	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	shortStay := modern.IsShortStayNomadRent(pc, ws.Clock.Tick)
	curRent := modern.ComputeHousingMonthlyRent(scaledWage, city.RentIndex, pc.HousingMode, pc.HousingTier, false, false)
	if shortStay && (pc.HousingMode == modern.HousingRent || pc.HousingMode == modern.HousingRoommates) && curRent > 0 {
		if adj, errAdj := kernel.MulDiv(curRent, 118, 100); errAdj == nil && adj > 0 {
			curRent = adj
		}
	}
	if pc.PrimaryLeaseContractID != 0 {
		if lc := ws.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil && lc.Active && lc.Kind == "rent" {
			v.ActiveLease = true
			curRent = modern.ConvertCurrencyFX(ws, lc.Amount, lc.Resource, cc.Currency)
			if ws.Clock.Tick < pc.LeaseLockUntilTick {
				v.LeaseLockMonthsLeft = int(pc.LeaseLockUntilTick - ws.Clock.Tick)
				v.EarlyBreakFeeText = e.FormatDisplayMoney(lc.Amount*2, lc.Resource)
			}
		}
	}
	v.DepositHeldText = e.FormatDisplayMoney(pc.LeaseDepositHeld, cc.Currency)
	v.CurrentRentText = e.FormatDisplayMoney(curRent, cc.Currency)
	st := e.computeSurvivalStatus(lang, ws, actor, pc, city, cc)
	v.EmergencyHousingMonths = pc.EmergencyHousingMonths
	v.WelfareTierText = st.WelfareTierText
	v.WelfareProgramText = st.WelfareProgramText
	v.WelfareMonthsLeft = pc.WelfareMonthsLeft
	v.CanApplyBasicAid = st.CanApplyBasicAid
	v.CanFamilyShelter = st.CanFamilyShelter

	for _, t := range modern.AllResidentialTiers() {
		spec := modern.LookupResidentialTier(t)
		r := modern.ComputeHousingMonthlyRent(scaledWage, city.RentIndex, modern.HousingRent, t, false, false)
		if shortStay && r > 0 {
			if adj, errAdj := kernel.MulDiv(r, 118, 100); errAdj == nil && adj > 0 {
				r = adj
			}
		}
		dep, _ := kernel.MulDiv(r, 15, 10)
		v.Options = append(v.Options, HousingTierOption{
			Tier:             t,
			TierText:         housingTierLabel(lang, t),
			MonthlyRentLocal: r,
			MonthlyRentText:  e.FormatDisplayMoney(r, cc.Currency),
			DepositLocal:     dep,
			DepositText:      e.FormatDisplayMoney(dep, cc.Currency),
			AdultCap:         spec.AdultCap,
			ChildCap:         spec.ChildCap,
			AreaSqm:          int(math.Round(spec.BaseAreaSqm)),
		})
	}
	return v
}

func countMinorChildrenInCity(ws *kernel.WorldState, reg *kernel.ComponentRegistry, pid, cityID kernel.EntityID) int {
	n := 0
	for _, edge := range ws.Graph.Outgoing(pid, kernel.RelChild) {
		ch := ws.Entities.Get(edge.To)
		if ch == nil || !ch.Alive {
			continue
		}
		if cpc, ok, _ := kernel.GetComponent[modern.PersonComponent](ch, reg, modern.CompPerson); ok && cpc.AgeYears < 18 && cpc.ResidenceCityID == cityID {
			n++
		}
	}
	return n
}

func housingModeLabel(lang, mode string) string {
	switch mode {
	case modern.HousingParents:
		return pickLangLocal(lang, "With Parents", "С родителями")
	case modern.HousingRoommates:
		return pickLangLocal(lang, "Roommates", "Соседи (комната)")
	case modern.HousingRent:
		return pickLangLocal(lang, "Renting", "Аренда")
	case modern.HousingOwnedPrimary:
		return pickLangLocal(lang, "Owned Home", "Своё жильё")
	case modern.HousingEmergency:
		return pickLangLocal(lang, "Emergency Housing", "Экстренное жильё")
	case modern.HousingCamperVan, modern.HousingLiveaboardSailboat, modern.HousingOffGridCabin, modern.HousingIntentionalCohousing:
		if lbl := LookupPackLocaleText(lang, "modern.housing_mode."+mode); lbl != "" {
			return lbl
		}
		return mode
	default:
		return pickLangLocal(lang, "Standard", "Стандарт")
	}
}

type survivalStatusSummary struct {
	BankruptMonthsLeft int
	CanFileBankruptcy  bool
	WelfareTier        string
	WelfareTierText    string
	WelfareProgramText string
	WelfareMonthlyText string
	CanApplyUI         bool
	CanApplyBasicAid   bool
	CanDayLabor        bool
	CanFamilyShelter   bool
}

func (e *Engine) computeSurvivalStatus(
	lang string,
	ws *kernel.WorldState,
	actor *kernel.Entity,
	pc modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
) survivalStatusSummary {
	var out survivalStatusSummary
	if ws.Clock.Tick < pc.BankruptUntilTick {
		out.BankruptMonthsLeft = int(pc.BankruptUntilTick - ws.Clock.Tick)
	}
	tier := modern.EffectiveWelfareTier(cc)
	out.WelfareTier = tier
	out.WelfareTierText = e.RenderTextRef(lang, kernel.NewTextRef("modern.welfare.tier."+tier, nil))
	if pc.WelfareProgram != "" && pc.WelfareMonthsLeft > 0 {
		out.WelfareProgramText = e.RenderTextRef(lang, kernel.NewTextRef("modern.welfare.program."+pc.WelfareProgram, nil))
		payCcy := pc.WelfareCurrency
		if payCcy == "" {
			payCcy = cc.Currency
		}
		out.WelfareMonthlyText = e.FormatDisplayMoney(pc.WelfareMonthlyLocal, payCcy)
	}
	if pc.AgeYears < 18 || pc.LegalStatus == modern.LegalStatusIncarcerated {
		return out
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	cash := ws.Ledger.Balance(actor.ID, cc.Currency)
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	employed := hasCar && car.EmployerID != 0
	pol := modern.WelfarePolicyFor(tier)
	citOrPR := modern.IsCitizenOrPermanentResident(pc, cc.ISO3, ws.Clock.Tick)

	if ws.Clock.Tick >= pc.BankruptUntilTick {
		ins := modern.ComputeInsolvencyMetrics(ws, e.Components, actor.ID, scaledWage, cc.Currency)
		out.CanFileBankruptcy = ins.CanFileVoluntary || ins.MeetsInvoluntary
	}
	if !employed && pc.WelfareProgram != modern.WelfareProgramUnemployment && pol.UIMaxMonths > 0 &&
		pc.LastLayoffInvoluntary && pc.LastLayoffSalaryLocal > 0 && ws.Clock.Tick <= pc.LastLayoffTick+3 {
		if mAmt, mLen := modern.ComputeUIBenefitMonthly(pol, pc.LastLayoffSalaryLocal, scaledWage, citOrPR); mAmt > 0 && mLen > 0 {
			out.CanApplyUI = true
		}
	}
	if pc.WelfareProgram != modern.WelfareProgramBasicAid {
		if mAmt := modern.ComputeSocialAssistMonthly(pol, scaledWage, citOrPR); mAmt > 0 {
			phaseOut, _ := kernel.MulDiv(scaledWage, 250, 100)
			salCap, _ := kernel.MulDiv(scaledWage, 85, 100)
			if (scaledWage <= 0 || cash < phaseOut) && (!employed || scaledWage <= 0 || car.MonthlySalary < salCap) {
				out.CanApplyBasicAid = true
			}
		}
	}
	if ws.StoryletCooldowns == nil || ws.StoryletCooldowns["day_labor"] <= ws.Clock.Tick {
		lowCashCap, _ := kernel.MulDiv(scaledWage, 150, 100)
		if !employed || pc.HousingMode == modern.HousingEmergency || (scaledWage > 0 && cash < lowCashCap) {
			out.CanDayLabor = true
		}
	}
	if pc.HousingMode != modern.HousingParents &&
		(pc.HousingMode == modern.HousingEmergency || (pc.HousingMode == modern.HousingRoommates && (scaledWage <= 0 || cash < scaledWage))) &&
		modern.HasLivingLocalParent(ws, e.Components, actor.ID, pc.ResidenceCityID, 30) {
		out.CanFamilyShelter = true
	}
	return out
}

// QueryRealEstateCities returns ordered domestic, promoted, and flagship global/Golden-Visa RE destination cities.
func (e *Engine) QueryRealEstateCities(lang string) []RealEstateCityOption {
	if e == nil || e.State == nil {
		return nil
	}
	ws := e.State
	actor, pc, _, _, err := e.activeActorContext(ws)
	if err != nil {
		_ = actor
		return nil
	}
	citISO := resolveCountryISO3(ws, e.Components, pc.CitizenshipCountryID)
	cits := modern.EffectiveCitizenships(pc, citISO)
	polFor := func(iso string) modern.ForeignRealEstatePolicy {
		hasBloc, _ := modern.SharesMobilityBloc(cits, iso)
		av := modern.FindActiveVisa(pc.ActiveVisas, iso, ws.Clock.Tick)
		isPR := av != nil && (av.Kind == modern.VisaPermanentRes || av.Kind == modern.VisaInvestor)
		return modern.LookupForeignRealEstatePolicy(cits, hasBloc, isPR, iso)
	}

	seen := make(map[string]bool)
	var out []RealEstateCityOption
	appendPromotedCity := func(cityID kernel.EntityID) {
		cEnt := ws.Entities.Get(cityID)
		if cEnt == nil || !cEnt.Alive {
			return
		}
		ci, hasCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
		if !hasCi {
			return
		}
		if cEnt.DefID != "" && seen[cEnt.DefID] {
			return
		}
		ctryEnt := ws.Entities.Get(ci.CountryID)
		cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ctryEnt, e.Components, modern.CompCountry)
		if !hasCC {
			return
		}
		if cEnt.DefID != "" {
			seen[cEnt.DefID] = true
		}
		pol := polFor(cc.ISO3)
		out = append(out, RealEstateCityOption{
			CityID:        cityID,
			CityDefID:     cEnt.DefID,
			CityName:      e.RenderTextRef(lang, cEnt.NameRef),
			CountryISO3:   cc.ISO3,
			CountryName:   e.RenderTextRef(lang, ctryEnt.NameRef),
			Currency:      cc.Currency,
			IsLocal:       cityID == pc.ResidenceCityID,
			IsForeign:     pol.IsForeign,
			StampDutyPct:  float64(pol.StampDutyBps) / 100.0,
			MaxLTVPct:     pol.MaxLTVPct,
			GoldenVisaRE:  modern.CountryMobilityProfileForISO(cc.ISO3, 45_000).GoldenVisaAllowRealEstate,
			PropertyIndex: ci.PropertyIndex,
		})
	}
	appendPromotedCity(pc.ResidenceCityID)
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		appendPromotedCity(cid)
	}

	if poolEnt := e.findSimLODPool(); poolEnt != nil {
		if comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD); ok {
			ctryByISO := make(map[string]modern.SimLODCountry, len(comp.Countries))
			for _, c := range comp.Countries {
				ctryByISO[c.ISO3] = c
			}
			curatedTargets := []struct {
				iso string
				id  string
			}{
				{"GRC", "world:city:grc_athens"},
				{"ARE", "world:city:are_dubai"},
				{"PRT", "world:city:prt_lisbon"},
				{"GBR", "world:city:gbr_london"},
				{"CHE", "world:city:che_zurich"},
				{"CYP", "world:city:cyp_nicosia"},
				{"MLT", "world:city:mlt_valletta"},
				{"HUN", "world:city:hun_budapest"},
				{"PAN", "world:city:pan_panama_city"},
				{"MYS", "world:city:mys_kuala_lumpur"},
				{"AUS", "world:city:aus_sydney"},
				{"CAN", "world:city:can_toronto"},
			}
			for _, tgt := range curatedTargets {
				var pick *modern.SimLODCity
				for i := range comp.Cities {
					c := &comp.Cities[i]
					if c.ID == tgt.id {
						pick = c
						break
					}
				}
				if pick == nil {
					for i := range comp.Cities {
						c := &comp.Cities[i]
						if c.CountryISO3 == tgt.iso && c.IsCapital {
							pick = c
							break
						}
					}
				}
				if pick == nil || seen[pick.ID] {
					continue
				}
				seen[pick.ID] = true
				ctry := ctryByISO[pick.CountryISO3]
				cityName := pick.NameEN
				ctryName := ctry.NameEN
				if lang == "ru" {
					if pick.NameRU != "" {
						cityName = pick.NameRU
					}
					if ctry.NameRU != "" {
						ctryName = ctry.NameRU
					}
				}
				pol := polFor(pick.CountryISO3)
				out = append(out, RealEstateCityOption{
					CityID:        pick.EntityID,
					CityDefID:     pick.ID,
					CityName:      cityName,
					CountryISO3:   pick.CountryISO3,
					CountryName:   ctryName,
					Currency:      kernel.ResourceID(strings.ToLower(ctry.CurrencyCode)),
					IsForeign:     pol.IsForeign,
					StampDutyPct:  float64(pol.StampDutyBps) / 100.0,
					MaxLTVPct:     pol.MaxLTVPct,
					GoldenVisaRE:  modern.CountryMobilityProfileForISO(pick.CountryISO3, 45_000).GoldenVisaAllowRealEstate,
					PropertyIndex: pick.PropertyIndex,
				})
			}
		}
	}
	return out
}

func (e *Engine) cityForeignStampPct(ws *kernel.WorldState, iso string) float64 {
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			citISO := resolveCountryISO3(ws, e.Components, pc.CitizenshipCountryID)
			cits := modern.EffectiveCitizenships(pc, citISO)
			hasBloc, _ := modern.SharesMobilityBloc(cits, iso)
			av := modern.FindActiveVisa(pc.ActiveVisas, iso, ws.Clock.Tick)
			isPR := av != nil && (av.Kind == modern.VisaPermanentRes || av.Kind == modern.VisaInvestor)
			return float64(modern.LookupForeignRealEstatePolicy(cits, hasBloc, isPR, iso).StampDutyBps) / 100.0
		}
	}
	return 0
}

func (e *Engine) cityForeignMaxLTV(ws *kernel.WorldState, iso string) int {
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			citISO := resolveCountryISO3(ws, e.Components, pc.CitizenshipCountryID)
			cits := modern.EffectiveCitizenships(pc, citISO)
			hasBloc, _ := modern.SharesMobilityBloc(cits, iso)
			av := modern.FindActiveVisa(pc.ActiveVisas, iso, ws.Clock.Tick)
			isPR := av != nil && (av.Kind == modern.VisaPermanentRes || av.Kind == modern.VisaInvestor)
			return modern.LookupForeignRealEstatePolicy(cits, hasBloc, isPR, iso).MaxLTVPct
		}
	}
	return 80
}

func housingTierLabel(lang, tier string) string {
	switch tier {
	case modern.TierStudio:
		return pickLangLocal(lang, "Studio", "Студия")
	case modern.Tier1BR:
		return pickLangLocal(lang, "1-BR Apartment", "1-комн. квартира")
	case modern.TierFamily:
		return pickLangLocal(lang, "Family Home", "Семейный дом")
	case modern.TierSuburban:
		return pickLangLocal(lang, "Suburban House", "Загородный дом")
	case modern.TierPenthouse:
		return pickLangLocal(lang, "Luxury Penthouse", "Пентхаус")
	case modern.TierLuxuryVilla:
		return pickLangLocal(lang, "Luxury Villa Estate", "Загородная вилла")
	case modern.TierPrivateIsland:
		return pickLangLocal(lang, "Private Compound / Island", "Частный остров / поместье")
	default:
		return pickLangLocal(lang, "1-BR Apartment", "1-комн. квартира")
	}
}

func propertyTierLabel(lang, cls, tier string) string {
	switch modern.NormalizePropertyClass(cls) {
	case modern.PropClassRetail, modern.PropClassOffice, modern.PropClassWarehouse:
		return commGradeLabel(lang, tier)
	case modern.PropClassMultifamily:
		switch tier {
		case modern.MFGrade12Unit:
			return pickLangLocal(lang, "12-Unit Building", "Доходный дом (12 кв.)")
		case modern.MFGrade40Unit:
			return pickLangLocal(lang, "40-Unit Complex", "Жилой комплекс (40 кв.)")
		default:
			return pickLangLocal(lang, "4-Plex Apartment", "Таунхаус на 4 квартиры")
		}
	case modern.PropClassLandAgri:
		switch tier {
		case modern.LandGradeCropland:
			return pickLangLocal(lang, "Commercial Cropland", "Пахотные земли")
		case modern.LandGradeTimberland:
			return pickLangLocal(lang, "Managed Timberland", "Лесное угодье")
		default:
			return pickLangLocal(lang, "Small Acreage Plot", "Загородный участок")
		}
	default:
		return housingTierLabel(lang, tier)
	}
}

func propertyUseModeLabel(lang, useMode string) string {
	switch useMode {
	case modern.PropUsePrimary:
		return pickLangLocal(lang, "Primary Home", "Основное жильё")
	case modern.PropUseVacation:
		return pickLangLocal(lang, "Vacation Retreat", "Для отдыха / дача")
	case modern.PropUseCommercialSelf:
		return pickLangLocal(lang, "Own Business Premises", "Помещение бизнеса")
	case modern.PropUseCommercialRent:
		return pickLangLocal(lang, "Commercial Lease", "Коммерческая аренда")
	case modern.PropUseRenovating:
		return pickLangLocal(lang, "Under Renovation", "Идёт капремонт")
	default:
		return pickLangLocal(lang, "Rented Out", "Сдаётся в аренду")
	}
}

func propertyClassLabel(lang, cls string) string {
	switch modern.NormalizePropertyClass(cls) {
	case modern.PropClassMultifamily:
		return pickLangLocal(lang, "Multifamily Building", "Доходный дом (многокв.)")
	case modern.PropClassLandAgri:
		return pickLangLocal(lang, "Agri / Timber Land", "Земля (агро и лес)")
	case modern.PropClassRetail:
		return pickLangLocal(lang, "Commercial Retail", "Торговая площадь")
	case modern.PropClassOffice:
		return pickLangLocal(lang, "Commercial Office", "Офисный блок")
	case modern.PropClassWarehouse:
		return pickLangLocal(lang, "Commercial Warehouse", "Складской терминал")
	default:
		return pickLangLocal(lang, "Residential", "Жилая недвижимость")
	}
}

func commGradeLabel(lang, grade string) string {
	switch grade {
	case modern.CommGradeSmall:
		return pickLangLocal(lang, "Small Suite", "Малый блок")
	case modern.CommGradePrime:
		return pickLangLocal(lang, "Prime Flagship", "Премиум-блок")
	default:
		return pickLangLocal(lang, "Mid-Size Floor", "Средний блок")
	}
}

func loanKindLabel(lang, kind string) string {
	switch kind {
	case modern.LoanKindAuto:
		return pickLangLocal(lang, "Auto Loan", "Автокредит")
	case modern.LoanKindCreditLine:
		return pickLangLocal(lang, "Credit Line", "Кредитная линия")
	case modern.LoanKindSBLOC:
		return pickLangLocal(lang, "SBLOC", "Кредит под портфель")
	default:
		return pickLangLocal(lang, "Mortgage", "Ипотека")
	}
}

func rateTypeLabel(lang, rt string) string {
	if rt == modern.RateTypeVariable {
		return pickLangLocal(lang, "ARM (Variable)", "Плавающая (ARM)")
	}
	return pickLangLocal(lang, "Fixed Rate", "Фиксированная")
}
