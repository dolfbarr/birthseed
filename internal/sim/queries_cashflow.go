package sim

import (
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

// CashflowLine projects one normalized itemized monthly inflow/outflow row in residence currency.
type CashflowLine struct {
	Key         string        `json:"key"`
	Label       string        `json:"label"`
	AmountLocal kernel.Amount `json:"amount_local"`
	Category    string        `json:"category"` // active_inflow, passive_inflow, tax, living, debt
}

// CashflowBreakdownView projects full monthly cashflow & passive financial-independence KPIs (v0.15.0).
type CashflowBreakdownView struct {
	Currency                   kernel.ResourceID `json:"currency"`
	Symbol                     string            `json:"symbol"`
	ActiveIncome               []CashflowLine    `json:"active_income"`
	PassiveIncome              []CashflowLine    `json:"passive_income"`
	TotalGrossInflow           kernel.Amount     `json:"total_gross_inflow"`
	TotalPassiveInflow         kernel.Amount     `json:"total_passive_inflow"`
	TaxAndStatutory            []CashflowLine    `json:"tax_and_statutory"`
	HousingAndLiving           []CashflowLine    `json:"housing_and_living"`
	DebtService                []CashflowLine    `json:"debt_service"`
	TotalOutflow               kernel.Amount     `json:"total_outflow"`
	TotalDebtService           kernel.Amount     `json:"total_debt_service"`
	NetMonthlySurplus          kernel.Amount     `json:"net_monthly_surplus"`
	AnnualGrossInflow          kernel.Amount     `json:"annual_gross_inflow"`
	AnnualOutflow              kernel.Amount     `json:"annual_outflow"`
	AnnualNetSurplus           kernel.Amount     `json:"annual_net_surplus"`
	YTDRealizedInflow          kernel.Amount     `json:"ytd_realized_inflow"`
	YTDRealizedOutflow         kernel.Amount     `json:"ytd_realized_outflow"`
	SavingsRatePct             float64           `json:"savings_rate_pct"`
	PassiveCoveragePct         float64           `json:"passive_coverage_pct"`
	DTIPct                     float64           `json:"dti_pct"`
	CashRunwayMonths           int               `json:"cash_runway_months"`
	BankingTier                string            `json:"banking_tier,omitempty"`
	PaymentRailTag             string            `json:"payment_rail_tag,omitempty"`
	PriceBasis                 string            `json:"price_basis,omitempty"`
	HYSAInterestMonthly        kernel.Amount     `json:"hysa_interest_monthly,omitempty"`
	ActiveChildBenefitKey      string            `json:"active_child_benefit_key,omitempty"`
	ActiveDisabilityBenefitKey string            `json:"active_disability_benefit_key,omitempty"`
}

// QueryCashflow aggregates all active monthly inflows, passive asset/business streams, statutory taxes,
// housing/living/item carry, and scheduled debt service normalized into the actor's residence currency.
func (e *Engine) QueryCashflow(lang string) CashflowBreakdownView {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	v := CashflowBreakdownView{
		Currency:         kernel.ReserveCurrency,
		Symbol:           "$",
		CashRunwayMonths: -1,
	}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return v
	}
	ws := e.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return v
	}
	v.Currency = cc.Currency
	v.Symbol = e.currencySymbol(cc.Currency)
	v.BankingTier = modern.EffectiveBankingTier(pc)
	v.PaymentRailTag = cc.PaymentRailTag
	v.PriceBasis = e.DisplayPriceBasis()
	v.ActiveChildBenefitKey = pc.ActiveChildBenefitKey
	v.ActiveDisabilityBenefitKey = pc.ActiveDisabilityBenefitKey

	// 1. Active Income & Payroll Tax
	var grossSalary, incomeTax kernel.Amount
	if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
		grossSal := modern.ConvertCurrencyFX(ws, car.MonthlySalary, car.Currency, cc.Currency)
		grossSalary, incomeTax = e.monthlyIncomeAndTaxLocal(ws, pc, car, cc)
		if grossSal > 0 {
			v.ActiveIncome = append(v.ActiveIncome, CashflowLine{
				Key:         "salary",
				Label:       pick("Primary Salary (Gross)", "Основная зарплата (до налогов)"),
				AmountLocal: grossSal,
				Category:    "active_inflow",
			})
			v.TotalGrossInflow += grossSal
		}
		if incomeTax > 0 {
			v.TaxAndStatutory = append(v.TaxAndStatutory, CashflowLine{
				Key:         "income_tax",
				Label:       pick("Income & Payroll Tax", "Подоходный налог и взносы"),
				AmountLocal: incomeTax,
				Category:    "tax",
			})
			v.TotalOutflow += incomeTax
		}
		if pensionContrib := e.monthlyPayrollPensionLocal(ws, pc, car, cc); pensionContrib > 0 {
			v.TaxAndStatutory = append(v.TaxAndStatutory, CashflowLine{
				Key:         "pension_contrib",
				Label:       e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.pension_contrib", nil)),
				AmountLocal: pensionContrib,
				Category:    "tax",
			})
			v.TotalOutflow += pensionContrib
		}
		if ws.Clock.Tick < pc.BankruptUntilTick {
			netSal := grossSalary - incomeTax
			scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
			if garnish := modern.ComputeCountryWageGarnishment(cc.ISO3, modern.GarnishKindBankruptcy, netSal, scaledWage); garnish > 0 {
				v.TaxAndStatutory = append(v.TaxAndStatutory, CashflowLine{
					Key:         "bankruptcy_garnishment",
					Label:       pick("Bankruptcy Wage Garnishment", "Удержание по банкротству"),
					AmountLocal: garnish,
					Category:    "tax",
				})
				v.TotalOutflow += garnish
			}
		}
	}
	if _, _, civicSal, _, _ := e.actorCivicSalaryLocal(ws, actor, pc, cc); civicSal > 0 {
		v.ActiveIncome = append(v.ActiveIncome, CashflowLine{
			Key:         "civic_salary",
			Label:       pick("Public Office Salary", "Государственный оклад"),
			AmountLocal: civicSal,
			Category:    "active_inflow",
		})
		v.TotalGrossInflow += civicSal
	}
	if pc.SeveranceMonthsLeft > 0 && pc.SeveranceMonthlyAmt > 0 {
		sevLocal := modern.ConvertCurrencyFX(ws, pc.SeveranceMonthlyAmt, pc.SeveranceCurrency, cc.Currency)
		if sevLocal > 0 {
			v.ActiveIncome = append(v.ActiveIncome, CashflowLine{
				Key:         "severance",
				Label:       pick("Severance / Garden Leave", "Выходное пособие"),
				AmountLocal: sevLocal,
				Category:    "active_inflow",
			})
			v.TotalGrossInflow += sevLocal
		}
	}
	if pc.WelfareMonthsLeft > 0 && pc.WelfareMonthlyLocal > 0 {
		wCcy := pc.WelfareCurrency
		if wCcy == "" {
			wCcy = cc.Currency
		}
		welLocal := modern.ConvertCurrencyFX(ws, pc.WelfareMonthlyLocal, wCcy, cc.Currency)
		if welLocal > 0 {
			v.ActiveIncome = append(v.ActiveIncome, CashflowLine{
				Key:         "welfare_benefit",
				Label:       pick("Welfare & Safety Net", "Социальное пособие"),
				AmountLocal: welLocal,
				Category:    "active_inflow",
			})
			v.TotalGrossInflow += welLocal
		}
	}
	// Named national Child & Disability benefits (must match accounting/v2180_savings_benefits.go 1:1 so zero ghost income exists!)
	if pc.AgeYears >= 18 && pc.PrisonState == nil && pc.IsBirthRegistered() {
		redenom := float64(ws.RedenomFactor[cc.Currency])
		if redenom <= 0 {
			redenom = 1.0
		}
		scaledWageBen := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, redenom)
		if scaledWageBen > 0 {
			welfareTier := modern.EffectiveWelfareTier(cc)
			pol := modern.WelfarePolicyFor(welfareTier)
			minorChildren := 0
			ws.Graph.ForEachOutgoing(actor.ID, kernel.RelChild, func(edge *kernel.Relation) bool {
				chEnt := ws.Entities.Get(edge.To)
				if chEnt == nil || !chEnt.Alive {
					return true
				}
				if chPC, okCh, _ := kernel.BorrowComponent[modern.PersonComponent](chEnt, e.Components, modern.CompPerson); okCh && chPC.AgeYears < 18 {
					minorChildren++
				}
				return true
			})
			if minorChildren > 0 {
				cSpec := modern.LookupNamedChildBenefit(cc.ISO3, welfareTier)
				if childAmt := modern.ComputeNamedChildBenefitMonthly(cSpec, minorChildren, grossSalary, scaledWageBen, pol.FamilyPovertyShield); childAmt > 0 {
					lbl := e.RenderTextRef(lang, kernel.NewTextRef(cSpec.NameKey, nil))
					if lbl == "" || lbl[0] == '[' {
						lbl = e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.child_benefit", nil))
					}
					v.ActiveIncome = append(v.ActiveIncome, CashflowLine{
						Key:         "named_child_benefit",
						Label:       lbl,
						AmountLocal: childAmt,
						Category:    "active_inflow",
					})
					v.TotalGrossInflow += childAmt
				}
			}
			var hcPtr *modern.HealthComponent
			if hc, okH, _ := kernel.BorrowComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth); okH {
				hcPtr = hc
			}
			if modern.IsEligibleForDisabilityBenefit(pc.CongenitalTraits, hcPtr) {
				dSpec := modern.LookupNamedDisabilityBenefit(cc.ISO3, welfareTier)
				if disAmt := modern.ComputeNamedDisabilityBenefitMonthly(dSpec, grossSalary, scaledWageBen); disAmt > 0 {
					lbl := e.RenderTextRef(lang, kernel.NewTextRef(dSpec.NameKey, nil))
					if lbl == "" || lbl[0] == '[' {
						lbl = e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.disability_benefit", nil))
					}
					v.ActiveIncome = append(v.ActiveIncome, CashflowLine{
						Key:         "named_disability_benefit",
						Label:       lbl,
						AmountLocal: disAmt,
						Category:    "active_inflow",
					})
					v.TotalGrossInflow += disAmt
				}
			}
		}
	}
	// Active university/PhD stipend (must match household/system.go edu:stipend)
	for _, deg := range pc.EffectiveEnrolledDegrees() {
		if deg.StipendMonthly > 0 && pc.LifetimeStipendMonthsUsed < 72 && (deg.Tier == modern.DegreePhD || pc.AgeYears <= 30) {
			scaledWageSt := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
			fullTimeEmp := scaledWageSt > 0 && grossSalary >= (scaledWageSt*55)/100
			if !fullTimeEmp {
				v.ActiveIncome = append(v.ActiveIncome, CashflowLine{
					Key:         "edu_stipend",
					Label:       e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.edu_stipend", nil)),
					AmountLocal: deg.StipendMonthly,
					Category:    "active_inflow",
				})
				v.TotalGrossInflow += deg.StipendMonthly
			}
		}
	}
	// Youth pocket money (12-17) & enrolled university student living allowance (18-24) from living parents
	// (mirrors household/wealth_family.go ProcessYouthAndStudentAllowances so teens/students never see ghost cash).
	if scaledWageAllow := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency]); scaledWageAllow > 0 {
		hasQualifyingParent := func(minStrength float64, minBal kernel.Amount) bool {
			found := false
			ws.Graph.ForEachOutgoing(actor.ID, kernel.RelParent, func(edge *kernel.Relation) bool {
				pEnt := ws.Entities.Get(edge.To)
				if pEnt == nil || !pEnt.Alive || edge.Strength < minStrength {
					return true
				}
				if ws.Ledger.Balance(pEnt.ID, cc.Currency) >= minBal {
					found = true
					return false
				}
				return true
			})
			return found
		}
		if pc.AgeYears >= 12 && pc.AgeYears <= 17 {
			var frac float64
			switch pc.FamilyWealthClass {
			case modern.FamilyClassWorkingClass:
				frac = 0.005
			case modern.FamilyClassMiddleClass:
				frac = 0.015
			case modern.FamilyClassAffluent:
				frac = 0.035
			case modern.FamilyClassUltraWealthy:
				frac = 0.060
			}
			if frac > 0 {
				if target, errA := kernel.MulDiv(scaledWageAllow, int64(math.Round(frac*10_000)), 10_000); errA == nil && target >= 50 && hasQualifyingParent(40.0, scaledWageAllow*2) {
					v.ActiveIncome = append(v.ActiveIncome, CashflowLine{
						Key:         "youth_allowance",
						Label:       e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.youth_allowance", nil)),
						AmountLocal: target,
						Category:    "active_inflow",
					})
					v.TotalGrossInflow += target
				}
			}
		} else if pc.AgeYears >= 18 && pc.AgeYears <= 24 && pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0 && !pc.StudentAllowancePaused {
			var tierForCost string
			var share float64
			switch pc.FamilyWealthClass {
			case modern.FamilyClassWorkingClass:
				tierForCost, share = modern.LifestyleFrugal, 0.25
			case modern.FamilyClassMiddleClass:
				tierForCost, share = modern.LifestyleFrugal, 0.45
			case modern.FamilyClassAffluent:
				tierForCost, share = modern.LifestyleModest, 0.85
			case modern.FamilyClassUltraWealthy:
				tierForCost, share = modern.LifestyleComfortable, 1.15
			}
			if share > 0 {
				probePC := pc
				probePC.LifestyleTier = tierForCost
				_, _, baseLiving := household.EstimateMonthlyLivingCost(ws, city, cc, probePC, false)
				if target, errA := kernel.MulDiv(baseLiving, int64(math.Round(share*10_000)), 10_000); errA == nil && target >= 100 {
					resMin := scaledWageAllow * 3
					if pc.FamilyWealthClass == modern.FamilyClassWorkingClass {
						resMin = scaledWageAllow * 6
					}
					if hasQualifyingParent(50.0, resMin+target) {
						v.ActiveIncome = append(v.ActiveIncome, CashflowLine{
							Key:         "student_allowance",
							Label:       e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.student_allowance", nil)),
							AmountLocal: target,
							Category:    "active_inflow",
						})
						v.TotalGrossInflow += target
					}
				}
			}
		}
	}
	if pc.ActiveSideHustle != "" && !pc.Retired {
		if shSpec, okSH := modern.LookupSideHustle(pc.ActiveSideHustle); okSH {
			scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
			shGross := modern.ComputeSideHustleMonthlyGross(shSpec, scaledWage, actor.BaseStats["core:stat:education"])
			if shGross > 0 {
				hustleName := e.RenderTextRef(lang, kernel.NewTextRef("modern.hustle."+pc.ActiveSideHustle, nil))
				v.ActiveIncome = append(v.ActiveIncome, CashflowLine{
					Key:         "side_hustle",
					Label:       hustleName,
					AmountLocal: shGross,
					Category:    "active_inflow",
				})
				v.TotalGrossInflow += shGross
			}
		}
	}

	// Scheduled monthly inflows (IP royalties, allowances, severance, transfers).
	var royaltyInflow, otherInflow kernel.Amount
	for _, c := range ws.Contracts.ActiveInflows() {
		if c.Payee != actor.ID || c.Amount <= 0 || c.Kind == "payroll" {
			continue
		}
		amt := modern.ConvertCurrencyFX(ws, c.Amount, c.Resource, cc.Currency)
		if c.Kind == "ip_royalty" {
			royaltyInflow += amt
		} else {
			otherInflow += amt
		}
	}
	if otherInflow > 0 {
		v.ActiveIncome = append(v.ActiveIncome, CashflowLine{
			Key:         "scheduled_inflows",
			Label:       pick("Stipends & Transfers", "Стипендии и переводы"),
			AmountLocal: otherInflow,
			Category:    "active_inflow",
		})
		v.TotalGrossInflow += otherInflow
	}

	// 2. Passive Income (Residential Rent, Commercial Rent, Business Dividends, Equities, Bonds, CDs, Offshore, IP Royalties)
	var resRentIn, creRentIn, bizDivIn, eqDivIn, bondIn, cdIn, offshoreIn kernel.Amount
	var propTaxSum, propInsSum, bizPremisesSavings kernel.Amount

	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive {
			continue
		}
		switch ent.Kind {
		case kernel.KindProperty:
			prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](ent, e.Components, modern.CompProperty)
			if !okP {
				continue
			}
			cTaxRate := cc.IncomeTaxRate
			rentIdx := 1.0
			if cEnt := ws.Entities.Get(prop.CityID); cEnt != nil {
				if pCi, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); hasC {
					if pCi.RentIndex > 0 {
						rentIdx = pCi.RentIndex
					}
					if pCt := ws.Entities.Get(pCi.CountryID); pCt != nil {
						if pCC, hasCC, _ := kernel.GetComponent[modern.CountryComponent](pCt, e.Components, modern.CompCountry); hasCC {
							cTaxRate = pCC.IncomeTaxRate
						}
					}
				}
			}
			pt, ins := modern.ComputeMonthlyPropertyCarry(prop.CurrentValue, cTaxRate, prop.PropertyClass)
			propTaxSum += modern.ConvertCurrencyFX(ws, pt, prop.Currency, cc.Currency)
			propInsSum += modern.ConvertCurrencyFX(ws, ins, prop.Currency, cc.Currency)

			useMode := modern.NormalizePropertyUseMode(prop)
			canCollect := useMode != modern.PropUsePrimary && prop.OccupiedByBusinessID == 0 && prop.VacantMonths == 0 &&
				!prop.TenantEvictionActive && useMode != modern.PropUseRenovating &&
				(useMode != modern.PropUseVacation || prop.ManagedByAgency)
			if canCollect {
				eff := e.estimatePropertyNetRentLocal(ws, prop, rentIdx, cc.Currency)
				if modern.IsCommercialPropertyClass(prop.PropertyClass) {
					creRentIn += eff
				} else {
					resRentIn += eff
				}
			}
		case kernel.KindBusiness:
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](ent, e.Components, modern.CompFirm); okF {
				if len(fc.TrailingEBITDA) > 0 {
					last := fc.TrailingEBITDA[len(fc.TrailingEBITDA)-1]
					if last > 0 {
						taxable := last - kernel.Amount(math.Round(float64(last)*clampFloat(fc.ReinvestLever, 0, 0.50)))
						div := taxable - kernel.Amount(math.Round(float64(taxable)*clampFloat(cc.IncomeTaxRate*0.60, 0, 0.45)))
						founderBps := modern.FounderEquityBps(fc, ws.ActiveActorID)
						if divShare, mErr := kernel.MulDiv(div, founderBps, 10_000); mErr == nil {
							div = divShare
						}
						if div > 0 {
							bizDivIn += modern.ConvertCurrencyFX(ws, div, fc.Currency, cc.Currency)
						}
					}
				}
				if fc.PremisesPropertyID != 0 && fc.MonthlyPremisesCost > 0 {
					carryPct := int64(35)
					if archSpec, okArch := modern.LookupBusinessArchetype(fc.Archetype); okArch && archSpec.OwnedCRECarryPct > 0 {
						carryPct = archSpec.OwnedCRECarryPct
					}
					sav, _ := kernel.MulDiv(fc.MonthlyPremisesCost, 100-carryPct, carryPct)
					bizPremisesSavings += modern.ConvertCurrencyFX(ws, sav, fc.Currency, cc.Currency)
				}
			}
		case kernel.KindMarket:
			millis := int64(math.Round(edge.Meta["qty_millis"]))
			if millis <= 0 {
				millis = int64(math.Round(edge.Meta["qty"])) * 1000
			}
			if millis <= 0 {
				continue
			}
			if mc, okM, _ := kernel.GetComponent[modern.MarketComponent](ent, e.Components, modern.CompMarket); okM &&
				mc.QuarterlyDividend > 0 && !modern.IsNonDividendAssetClass(modern.NormalizeMarketAssetClass(mc)) {
				div := mc.QuarterlyDividend
				if mc.Price > 0 && div > mc.Price/10 {
					div = mc.Price / 10
				}
				if qPay, mErr := kernel.MulDiv(div, millis, 3000); mErr == nil && qPay > 0 {
					eqDivIn += modern.ConvertCurrencyFX(ws, qPay, mc.Currency, cc.Currency)
				}
			}
		case kernel.KindItem:
			if sav, okS, _ := kernel.GetComponent[modern.SavingsAccountComponent](ent, e.Components, modern.CompSavings); okS && sav.Balance > 0 && sav.AnnualRate > 0 {
				bps := int64(math.Round((sav.AnnualRate / 12.0) * 100_000.0))
				if interest, mErr := kernel.MulDiv(sav.Balance, bps, 100_000); mErr == nil && interest > 0 {
					convInt := modern.ConvertCurrencyFX(ws, interest, sav.Currency, cc.Currency)
					v.HYSAInterestMonthly += convInt
					v.PassiveIncome = append(v.PassiveIncome, CashflowLine{
						Key:         "hysa_interest",
						Label:       e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.hysa_interest", nil)),
						AmountLocal: convInt,
						Category:    "passive_inflow",
					})
					v.TotalPassiveInflow += convInt
					v.TotalGrossInflow += convInt
				}
			} else if dep, okD, _ := kernel.GetComponent[modern.DepositComponent](ent, e.Components, modern.CompDeposit); okD && dep.Principal > 0 && dep.AnnualRate > 0 {
				bps := int64(math.Round((dep.AnnualRate / 12.0) * 100_000.0))
				if interest, mErr := kernel.MulDiv(dep.Principal, bps, 100_000); mErr == nil && interest > 0 {
					cdIn += modern.ConvertCurrencyFX(ws, interest, dep.Currency, cc.Currency)
				}
			} else if bond, okB, _ := kernel.GetComponent[modern.BondHoldingComponent](ent, e.Components, modern.CompBond); okB && bond.Principal > 0 {
				if bond.MoratoriumUntilTick > ws.Clock.Tick {
					continue
				}
				rate := bond.CouponRate
				if rate <= 0 {
					rate = bond.YieldRate
				}
				if rate <= 0 {
					if cEnt := ws.Entities.Get(bond.CountryID); cEnt != nil {
						if r := cEnt.BaseStats["modern:stat:policy_rate"]; r > 0 {
							rate = r
						}
					}
				}
				if rate > 0 {
					bps := int64(math.Round((rate / 12.0) * 100_000.0))
					if cpn, mErr := kernel.MulDiv(bond.Principal, bps, 100_000); mErr == nil && cpn > 0 {
						bondIn += modern.ConvertCurrencyFX(ws, cpn, bond.Currency, cc.Currency)
					}
				}
			}
		default: // non-property/business/market/bond entities have no recurring cashflow here
		}
	}

	addPassive := func(key, en, r string, amt kernel.Amount) {
		if amt <= 0 {
			return
		}
		v.PassiveIncome = append(v.PassiveIncome, CashflowLine{Key: key, Label: pick(en, r), AmountLocal: amt, Category: "passive_inflow"})
		v.TotalPassiveInflow += amt
		v.TotalGrossInflow += amt
	}
	if pc.OffshoreBalanceUSD >= modern.OffshorePrivateBankMinUSD {
		agg := modern.AggregateActorItemEffects(ws, e.Components, e.Bundle, actor.ID, &city, &cc, &pc, nil)
		offRate := modern.OffshorePrivateBankYieldRate(pc.OffshoreJurisdiction, agg.WealthYieldBonusBps)
		monthlyBps := int64(math.Round((offRate / 12.0) * 100_000.0))
		if offUSD, mErr := kernel.MulDiv(pc.OffshoreBalanceUSD, monthlyBps, 100_000); mErr == nil && offUSD > 0 {
			offshoreIn = modern.ConvertCurrencyFX(ws, offUSD, kernel.ReserveCurrency, cc.Currency)
		}
	}
	addPassive("res_rent", "Net Residential Rent", "Аренда жилой недвижимости", resRentIn)
	addPassive("cre_rent", "Net Commercial Rent (CRE)", "Аренда коммерческой недвижимости", creRentIn)
	addPassive("biz_dividends", "Business Dividends", "Дивиденды бизнеса", bizDivIn)
	addPassive("equity_dividends", "Equity Dividends (Monthly)", "Дивиденды акций (в мес.)", eqDivIn)
	addPassive("bond_coupons", "Sovereign Bond Coupons", "Купоны гособлигаций", bondIn)
	addPassive("cd_interest", "Fixed Deposit Interest", "Проценты по вкладам", cdIn)
	addPassive("offshore_yield", "Offshore Private Banking", "Доход офшорного счёта", offshoreIn)
	addPassive("ip_royalty", "IP Royalties", "Роялти по патентам", royaltyInflow)
	var statePensionIn kernel.Amount
	if pc.Retired {
		_, _, _, statePensionIn = modern.EstimateMonthlyStatePensionBreakdown(ws, e.Components, actor.ID, pc, pc.PensionClaimAge)
	}
	addPassive("state_pension", "State Pension & Annuity", "Госпенсия и аннуитет", statePensionIn)

	if propTaxSum > 0 {
		v.TaxAndStatutory = append(v.TaxAndStatutory, CashflowLine{
			Key: "property_tax", Label: pick("Property Taxes", "Налог на недвижимость"), AmountLocal: propTaxSum, Category: "tax",
		})
		v.TotalOutflow += propTaxSum
	}

	// 3. Housing & Living Outflows
	ownsPrimary := e.actorOwnsPrimaryHome(actor.ID, pc.ResidenceCityID)
	sharedHousing := modern.HasSharedHousingPartner(ws, e.Components, actor.ID, pc.ResidenceCityID)
	agg := e.itemAggregateEffects(ws, actor.ID)
	rentEst, livingEst, _ := household.EstimateMonthlyLivingCostWithHousehold(ws, city, cc, pc, ownsPrimary, sharedHousing, agg)
	livingEst = household.ApplyGardeningLivingDiscount(livingEst, e.actorHobbies(ws, actor))
	var leaseContractRent kernel.Amount
	if pc.PrimaryLeaseContractID != 0 {
		if lc := ws.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil && lc.Active && lc.Kind == "rent" {
			leaseContractRent = modern.ConvertCurrencyFX(ws, lc.Amount, lc.Resource, cc.Currency)
		}
	}
	housingLineAmt := rentEst
	if leaseContractRent > 0 {
		housingLineAmt = leaseContractRent
	}
	if housingLineAmt > 0 {
		v.HousingAndLiving = append(v.HousingAndLiving, CashflowLine{
			Key: "housing_rent", Label: pick("Primary Housing & Rent", "Основное жильё и аренда"), AmountLocal: housingLineAmt, Category: "living",
		})
		v.TotalOutflow += housingLineAmt
	}
	if livingEst > 0 {
		v.HousingAndLiving = append(v.HousingAndLiving, CashflowLine{
			Key: "food_living", Label: pick("Living, Utilities & Lifestyle", "Питание, быт и образ жизни"), AmountLocal: livingEst, Category: "living",
		})
		v.TotalOutflow += livingEst
	}
	if propInsSum > 0 {
		v.HousingAndLiving = append(v.HousingAndLiving, CashflowLine{
			Key: "property_ins", Label: pick("Building & Hazard Insurance", "Страхование недвижимости"), AmountLocal: propInsSum, Category: "living",
		})
		v.TotalOutflow += propInsSum
	}

	nwUSD := modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)
	var carPtr *modern.CareerComponent
	if car, hasC, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); hasC {
		carPtr = &car
	}
	itemUpkeep := modern.EstimateMonthlyItemUpkeep(ws, e.Components, e.Bundle, actor.ID, &city, &cc, carPtr, nwUSD)
	if itemUpkeep > 0 {
		v.HousingAndLiving = append(v.HousingAndLiving, CashflowLine{
			Key: "item_upkeep", Label: pick("Subscriptions & Gear Upkeep", "Подписки и обслуживание вещей"), AmountLocal: itemUpkeep, Category: "living",
		})
		v.TotalOutflow += itemUpkeep
	}
	if pc.UnionActive && pc.AgeYears >= 18 {
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		var empSalLocal kernel.Amount
		if carPtr != nil && carPtr.EmployerID != 0 && carPtr.MonthlySalary > 0 {
			empSalLocal = modern.ConvertCurrencyFX(ws, carPtr.MonthlySalary, carPtr.Currency, cc.Currency)
		}
		if dues := modern.ComputeUnionMonthlyDues(empSalLocal, scaledWage); dues > 0 {
			v.HousingAndLiving = append(v.HousingAndLiving, CashflowLine{
				Key: "union_dues", Label: pick("Trade Union Dues", "Профсоюзный взнос"), AmountLocal: dues, Category: "living",
			})
			v.TotalOutflow += dues
		}
	}
	if bizPremisesSavings > 0 {
		v.HousingAndLiving = append(v.HousingAndLiving, CashflowLine{
			Key:         "cre_synergy_info",
			Label:       pick("CRE Own-Premises Rent Saved", "Экономия на аренде (свой офис/склад)"),
			AmountLocal: bizPremisesSavings,
			Category:    "info",
		})
	}

	// 4. Scheduled Debt Service
	var mortAmt, autoAmt, clAmt, otherDebtAmt, taxOutContractAmt kernel.Amount
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer != actor.ID {
			continue
		}
		amt := modern.ConvertCurrencyFX(ws, c.Amount, c.Resource, cc.Currency)
		switch c.Kind {
		case "mortgage":
			mortAmt += amt
		case "auto_loan":
			autoAmt += amt
		case "credit_line":
			clAmt += amt
		case "tax":
			taxOutContractAmt += amt
		case "rent":
			if pc.PrimaryLeaseContractID != c.ID {
				v.HousingAndLiving = append(v.HousingAndLiving, CashflowLine{
					Key: "other_rent", Label: pick("Secondary Lease", "Прочая аренда"), AmountLocal: amt, Category: "living",
				})
				v.TotalOutflow += amt
			}
		default:
			if c.Priority == kernel.PrioritySecuredDebt || c.Priority == kernel.PriorityUnsecuredDebt {
				otherDebtAmt += amt
			}
		}
	}
	if taxOutContractAmt > 0 {
		v.TaxAndStatutory = append(v.TaxAndStatutory, CashflowLine{
			Key: "other_tax", Label: pick("Statutory Tax Contracts", "Налоговые обязательства"), AmountLocal: taxOutContractAmt, Category: "tax",
		})
		v.TotalOutflow += taxOutContractAmt
	}
	addDebt := func(key, en, r string, amt kernel.Amount) {
		if amt <= 0 {
			return
		}
		v.DebtService = append(v.DebtService, CashflowLine{Key: key, Label: pick(en, r), AmountLocal: amt, Category: "debt"})
		v.TotalDebtService += amt
		v.TotalOutflow += amt
	}
	addDebt("mortgage", "Mortgage Service", "Выплаты по ипотеке", mortAmt)
	addDebt("auto_loan", "Auto Loans", "Автокредиты", autoAmt)
	addDebt("credit_line", "Credit Line Min Payment", "Кредитная линия (мин. платёж)", clAmt)
	addDebt("other_debt", "Student & Unsecured Debt", "Образовательный и прочие кредиты", otherDebtAmt)

	// 5. KPIs & Annual (x12) + YTD realized rollups (v2.18.0 H2)
	v.NetMonthlySurplus = v.TotalGrossInflow - v.TotalOutflow
	v.AnnualGrossInflow = v.TotalGrossInflow * 12
	v.AnnualOutflow = v.TotalOutflow * 12
	v.AnnualNetSurplus = v.NetMonthlySurplus * 12
	monthsInYear := int64(ws.Clock.SubUnit(ws.Clock.Tick))
	if monthsInYear < 1 {
		monthsInYear = 1
	}
	if pc.YTDInflowLocal > 0 || pc.YTDOutflowLocal > 0 {
		v.YTDRealizedInflow = pc.YTDInflowLocal
		v.YTDRealizedOutflow = pc.YTDOutflowLocal
	} else {
		v.YTDRealizedInflow = v.TotalGrossInflow * kernel.Amount(monthsInYear)
		v.YTDRealizedOutflow = v.TotalOutflow * kernel.Amount(monthsInYear)
	}
	netIncome := v.TotalGrossInflow - incomeTax
	if netIncome > 0 {
		v.SavingsRatePct = (float64(v.NetMonthlySurplus) / float64(netIncome)) * 100.0
	}
	essentialOutflow := v.TotalOutflow - incomeTax
	if essentialOutflow > 0 {
		v.PassiveCoveragePct = (float64(v.TotalPassiveInflow) / float64(essentialOutflow)) * 100.0
	} else if v.TotalPassiveInflow > 0 {
		v.PassiveCoveragePct = 100.0
	}
	qualIncome := grossSalary - incomeTax + v.TotalPassiveInflow
	if qualIncome > 0 {
		v.DTIPct = (float64(v.TotalDebtService) / float64(qualIncome)) * 100.0
	}
	if v.NetMonthlySurplus < 0 {
		liqLocal := ws.Ledger.Balance(actor.ID, cc.Currency)
		burn := -v.NetMonthlySurplus
		v.CashRunwayMonths = int(liqLocal / burn)
	}
	return v
}

func (e *Engine) estimatePropertyNetRentLocal(ws *kernel.WorldState, prop modern.PropertyComponent, rentIdx float64, targetCcy kernel.ResourceID) kernel.Amount {
	useMode := modern.NormalizePropertyUseMode(prop)
	if useMode == modern.PropUsePrimary || useMode == modern.PropUseRenovating || prop.OccupiedByBusinessID != 0 || prop.TenantEvictionActive {
		return 0
	}
	if useMode == modern.PropUseVacation && !prop.ManagedByAgency {
		return 0
	}
	if prop.DistressedPurchase && prop.RenovationLevel == 0 && prop.Condition < 45.0 {
		return 0
	}
	baseRent := prop.MonthlyRent
	if baseRent <= 0 {
		bps := int64(math.Round(45.0 * clampFloat(rentIdx, 0.4, 5.0)))
		baseRent, _ = kernel.MulDiv(prop.PurchasePrice, bps, 10_000)
	}
	askMult := prop.RentAskMult
	if askMult <= 0 {
		askMult = 1.0
	}
	adjMult := clampFloat(askMult, 0.85, 1.15) * modern.PropertyRenovationRentMult(prop.Condition, prop.RenovationLevel, prop.RenovationAgeMonths)
	effRent, _ := kernel.MulDiv(baseRent, int64(math.Round(adjMult*10_000)), 10_000)
	if prop.ManagedByAgency && effRent > 0 {
		effRent, _ = kernel.MulDiv(effRent, 90, 100)
	}
	if useMode == modern.PropUseVacation && prop.ManagedByAgency && effRent > 0 {
		effRent, _ = kernel.MulDiv(effRent, 45*85, 10_000)
	}
	if modern.IsMultifamilyPropertyClass(prop.PropertyClass) && prop.TotalUnits > 0 && prop.OccupiedUnits > 0 && prop.OccupiedUnits < prop.TotalUnits {
		effRent, _ = kernel.MulDiv(effRent, int64(prop.OccupiedUnits), int64(prop.TotalUnits))
	}
	if ownerShare := modern.PropertyOwnerShareBps(prop); ownerShare < 10_000 && effRent > 0 {
		effRent, _ = kernel.MulDiv(effRent, ownerShare, 10_000)
	}
	if effRent <= 0 {
		return 0
	}
	return modern.ConvertCurrencyFX(ws, effRent, prop.Currency, targetCcy)
}
