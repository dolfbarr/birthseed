package accounting

import (
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// resolveHostOffshoreYieldAndPayer anchors offshore private-bank yields to the host jurisdiction's
// live sovereign policy and 5y bond yields, drawing from the host treasury (or fallback if unpromoted).
func (*System) resolveHostOffshoreYieldAndPayer(
	ctx *kernel.TickContext,
	jurisdiction string,
	wealthBonusBps int64,
	fallbackTreasuryID kernel.EntityID,
) (annualRate float64, payerID kernel.EntityID) {
	ws := ctx.State
	iso := strings.ToUpper(strings.TrimSpace(jurisdiction))
	payerID = fallbackTreasuryID

	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		cc, ok, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
		if !ok || !strings.EqualFold(cc.ISO3, iso) {
			continue
		}
		if cc.TreasuryID != 0 {
			payerID = cc.TreasuryID
		}
		policyRate := cEnt.BaseStats["modern:stat:policy_rate"]
		bondYield := modern.LiveSovereignBondYield(ws, ctx.Components, cid, 60)
		return modern.OffshorePrivateBankYieldRateFromHost(policyRate, bondYield, wealthBonusBps), payerID
	}

	// Check unpromoted SimLOD countries for live host sovereign policy rate.
	for _, pid := range ws.Entities.ByKind(kernel.KindPool) {
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		sl, ok, _ := kernel.BorrowComponent[modern.SimLODComponent](pEnt, ctx.Components, modern.CompSimLOD)
		if !ok {
			continue
		}
		for _, lc := range sl.Countries {
			if strings.EqualFold(lc.ISO3, iso) {
				bondYield := lc.PolicyRate + 0.008
				return modern.OffshorePrivateBankYieldRateFromHost(lc.PolicyRate, bondYield, wealthBonusBps), payerID
			}
		}
	}

	return modern.OffshorePrivateBankYieldRate(jurisdiction, wealthBonusBps), payerID
}

// settleSavingsAccounts accrues monthly interest = max(0, PolicyRate - spread) on CompSavings (HYSA & mobile micro-savings).
// Unbanked owners earn zero HYSA interest until they open a mobile wallet or formal bank account (v2.18.0 H1/H2).
func (*System) settleSavingsAccounts(ctx *kernel.TickContext) error {
	ws := ctx.State
	tpyF := ws.Clock.TicksPerYearFloat()
	if tpyF <= 0 {
		tpyF = 12.0
	}
	for _, itemID := range ws.Entities.ByKind(kernel.KindItem) {
		ent := ws.Entities.Get(itemID)
		if ent == nil || !ent.Alive {
			continue
		}
		sav, ok, err := kernel.GetComponent[modern.SavingsAccountComponent](ent, ctx.Components, modern.CompSavings)
		if err != nil || !ok || sav.Balance <= 0 || sav.FrozenByCountryID != 0 {
			continue
		}
		var ownerID kernel.EntityID
		for _, ownEdge := range ws.Graph.Incoming(itemID, kernel.RelOwns) {
			ownerID = ownEdge.From
			break
		}
		if ownerID == 0 {
			continue
		}
		ownerEnt := ws.Entities.Get(ownerID)
		if ownerEnt == nil || !ownerEnt.Alive {
			continue
		}
		if pc, okP, _ := kernel.BorrowComponent[modern.PersonComponent](ownerEnt, ctx.Components, modern.CompPerson); okP {
			tier := modern.EffectiveBankingTier(*pc)
			if tier == modern.BankingTierUnbanked {
				continue
			}
			if !sav.IsMobileMicro && tier != modern.BankingTierFormalBank {
				continue
			}
		}

		cEnt := ws.Entities.Get(sav.CountryID)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		cc, hasCC, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
		if !hasCC || cc.TreasuryID == 0 {
			continue
		}
		policyRate := cEnt.BaseStats["modern:stat:policy_rate"]
		annualRate := modern.ComputeHYSAAccrualRate(policyRate, sav.IsMobileMicro, cc.AccountOwnershipRate)
		sav.AnnualRate = annualRate
		sav.Spread = modern.ComputeHYSASpread(sav.IsMobileMicro, cc.AccountOwnershipRate)
		if annualRate <= 0 {
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompSavings, sav)
			continue
		}
		monthlyBps := int64(math.Round((annualRate / tpyF) * 100_000.0))
		interest, mErr := kernel.MulDiv(sav.Balance, monthlyBps, 100_000)
		if mErr == nil && interest > 0 {
			// Pay interest from TreasuryID to ownerID (SFC conserved) and apply passive income tax.
			if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, ownerID, sav.Currency, interest, "savings:interest", true); err != nil {
				return err
			}
			sav.AccruedInterest += interest
			if ownerEnt.Kind == kernel.KindPerson {
				if opc, okP, _ := kernel.BorrowComponent[modern.PersonComponent](ownerEnt, ctx.Components, modern.CompPerson); okP {
					modern.WithholdIncomeTaxWithReason(ws, ctx.Components, ownerID, *opc, sav.Currency, interest, false, sav.CountryID, "tax:passive_income")
				}
			}
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompSavings, sav); err != nil {
			return err
		}
	}
	return nil
}

// settleNamedBenefitsAndDividends pays real 100% SFC-conserved monthly TreasuryID transfers for:
//   - Country-authentic Child Benefits (Bolsa Familia, BISP, UK Child Benefit, Jido Teate, Kindergeld, CAF, Edinoe posobie, CCB, CTC, PDS/PM-KISAN)
//   - Country-authentic Disability Benefits (BPC/LOAS, PBM Stipend, PIP, Shogai Nenkin, SSDI/SSI, NSAP/UDID, Erwerbsminderungsrente)
//   - Annual October Alaska Permanent Fund Dividend (PFD) and NOR/ARE/QAT sovereign citizen dividends (v2.18.0 H3).
func (*System) settleNamedBenefitsAndDividends(ctx *kernel.TickContext) error {
	ws := ctx.State
	if ws.Clock.Tick == 0 {
		return nil
	}
	_, mr, _ := modern.FindMacroRegime(ws, ctx.Components)
	calYear := ws.Clock.Year(ws.Clock.Tick)
	calMonth := ws.Clock.SubUnit(ws.Clock.Tick) // 1..12; 10 = October

	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		// Only settle for active player to keep NPC cohort budgets strictly neutral and deterministic.
		if pid != ws.ActiveActorID {
			continue
		}
		pc, ok, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if err != nil || !ok || pc.AgeYears < 18 || pc.PrisonState != nil {
			continue
		}
		cEnt := ws.Entities.Get(pc.ResidenceCountryID)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		cc, hasCC, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
		if !hasCC || cc.TreasuryID == 0 {
			continue
		}
		cityEnt := ws.Entities.Get(pc.ResidenceCityID)
		if cityEnt == nil || !cityEnt.Alive {
			continue
		}
		city, hasCity, _ := kernel.BorrowComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
		if !hasCity {
			continue
		}

		redenom := float64(ws.RedenomFactor[cc.Currency])
		if redenom <= 0 {
			redenom = 1.0
		}
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, redenom)
		if scaledWage <= 0 {
			continue
		}
		var monthlyIncome kernel.Amount
		if car, okCar, _ := kernel.BorrowComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
			monthlyIncome = modern.ConvertCurrencyFX(ws, car.MonthlySalary, car.Currency, cc.Currency)
		}
		welfareTier := modern.EffectiveWelfareTier(*cc)
		pol := modern.WelfarePolicyFor(welfareTier)
		dirty := false

		// 1. Named Country Child Benefit (monthly for custodial minor children)
		minorChildren := 0
		ws.Graph.ForEachOutgoing(pid, kernel.RelChild, func(edge *kernel.Relation) bool {
			chEnt := ws.Entities.Get(edge.To)
			if chEnt == nil || !chEnt.Alive {
				return true
			}
			if chPC, okCh, _ := kernel.BorrowComponent[modern.PersonComponent](chEnt, ctx.Components, modern.CompPerson); okCh && chPC.AgeYears < 18 {
				minorChildren++
			}
			return true
		})
		if minorChildren > 0 && pc.IsBirthRegistered() {
			cSpec := modern.LookupNamedChildBenefit(cc.ISO3, welfareTier)
			childAmt := modern.ComputeNamedChildBenefitMonthly(cSpec, minorChildren, monthlyIncome, scaledWage, pol.FamilyPovertyShield)
			if childAmt > 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, pid, cc.Currency, childAmt, "benefit:child:"+cSpec.ProgramID, true); err != nil {
					return err
				}
				if pc.ActiveChildBenefitKey != cSpec.NameKey {
					pc.ActiveChildBenefitKey = cSpec.NameKey
					ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.named_child_benefit", map[string]kernel.ParamValue{
						"Program": kernel.RefParam(kernel.NewTextRef(cSpec.NameKey, nil)),
						"Amount":  kernel.MoneyValParam(childAmt, cc.Currency),
					}), nil)
				}
				pc.LastNamedBenefitTick = ws.Clock.Tick
				dirty = true
			} else if pc.ActiveChildBenefitKey != "" {
				pc.ActiveChildBenefitKey = ""
				dirty = true
			}
		} else if pc.ActiveChildBenefitKey != "" {
			pc.ActiveChildBenefitKey = ""
			dirty = true
		}

		// 2. Named Country Disability Benefit (monthly when HealthComponent meets chronic/mobility criteria)
		var hcPtr *modern.HealthComponent
		if hc, okH, _ := kernel.BorrowComponent[modern.HealthComponent](ent, ctx.Components, modern.CompHealth); okH {
			hcPtr = hc
		}
		if modern.IsEligibleForDisabilityBenefit(pc.CongenitalTraits, hcPtr) && pc.IsBirthRegistered() {
			dSpec := modern.LookupNamedDisabilityBenefit(cc.ISO3, welfareTier)
			disAmt := modern.ComputeNamedDisabilityBenefitMonthly(dSpec, monthlyIncome, scaledWage)
			if disAmt > 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, pid, cc.Currency, disAmt, "benefit:disability:"+dSpec.ProgramID, true); err != nil {
					return err
				}
				if pc.ActiveDisabilityBenefitKey != dSpec.NameKey {
					pc.ActiveDisabilityBenefitKey = dSpec.NameKey
					ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.named_disability_benefit", map[string]kernel.ParamValue{
						"Program": kernel.RefParam(kernel.NewTextRef(dSpec.NameKey, nil)),
						"Amount":  kernel.MoneyValParam(disAmt, cc.Currency),
					}), nil)
				}
				pc.LastNamedBenefitTick = ws.Clock.Tick
				dirty = true
			}
		} else if pc.ActiveDisabilityBenefitKey != "" {
			pc.ActiveDisabilityBenefitKey = ""
			dirty = true
		}

		// 3. Annual October Alaska PFD & NOR/ARE/QAT Sovereign Resource Dividends
		if calMonth == 10 && pc.LastPFDPayoutYear < calYear {
			_, hasEnergy := modern.HasActiveShock(mr, modern.ShockEnergy, pc.ResidenceCountryID)
			gdp := cEnt.BaseStats["modern:stat:gdp_growth"]
			if modern.IsAlaskaPFDResident(cityEnt.DefID, *city, cc.ISO3) {
				pfdAmt := modern.ComputeAlaskaPFDAnnualAmount(cc.CPIIndex, redenom, hasEnergy, gdp)
				if pfdAmt > 0 {
					if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, pid, cc.Currency, pfdAmt, "benefit:alaska_pfd", true); err != nil {
						return err
					}
					pc.LastPFDPayoutYear = calYear
					dirty = true
					ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.alaska_pfd_paid", map[string]kernel.ParamValue{
						"Amount": kernel.MoneyValParam(pfdAmt, cc.Currency),
					}), nil)
				}
			} else {
				isCit := pc.CitizenshipCountryID == pc.ResidenceCountryID
				if !isCit {
					for _, iso := range pc.CitizenshipISO3s {
						if strings.EqualFold(iso, cc.ISO3) {
							isCit = true
							break
						}
					}
				}
				if sovAmt, sovKey := modern.ComputeSovereignCitizenDividendAnnual(cc.ISO3, isCit, scaledWage, hasEnergy); sovAmt > 0 {
					if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, pid, cc.Currency, sovAmt, "benefit:sovereign_dividend", true); err != nil {
						return err
					}
					pc.LastPFDPayoutYear = calYear
					dirty = true
					ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.sovereign_dividend_paid", map[string]kernel.ParamValue{
						"Program": kernel.RefParam(kernel.NewTextRef(sovKey, nil)),
						"Amount":  kernel.MoneyValParam(sovAmt, cc.Currency),
					}), nil)
				}
			}
		}

		if dirty {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
				return err
			}
		}
	}
	return nil
}

// processMoneylenderStress applies escalating collector pressure/stress when informal LoanKindMoneylender debt is active (v2.18.0 H3).
func (*System) processMoneylenderStress(ctx *kernel.TickContext) error {
	ws := ctx.State
	for _, loanID := range ws.Entities.ByKind(kernel.KindLoan) {
		ent := ws.Entities.Get(loanID)
		if ent == nil || !ent.Alive {
			continue
		}
		lc, has, err := kernel.BorrowComponent[modern.LoanComponent](ent, ctx.Components, modern.CompLoan)
		if err != nil || !has || lc.LoanKind != modern.LoanKindMoneylender || lc.RemainingPrincipal <= 0 {
			continue
		}
		borrowerID := loanBorrowerID(ws, loanID)
		if borrowerID == 0 {
			continue
		}
		bEnt := ws.Entities.Get(borrowerID)
		if bEnt == nil || !bEnt.Alive {
			continue
		}
		stressAdd := 1.8
		if c := ws.Contracts.Get(lc.ContractID); c != nil && c.MissedStreak > 0 {
			stressAdd += float64(c.MissedStreak) * 3.5
		}
		bEnt.BaseStats["core:stat:stress"] = kernel.Clamp(bEnt.BaseStats["core:stat:stress"]+stressAdd, 0, 100)
	}
	return nil
}
