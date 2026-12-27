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

// CashflowHorizonSummary holds consistently scaled headline KPIs and itemized flows for one reporting horizon (UP-22, UP-23).
type CashflowHorizonSummary struct {
	Horizon          string         `json:"horizon"`
	Months           int            `json:"months"`
	GrossInflow      kernel.Amount  `json:"gross_inflow"`
	PassiveInflow    kernel.Amount  `json:"passive_inflow"`
	TotalOutflow     kernel.Amount  `json:"total_outflow"`
	TotalTax         kernel.Amount  `json:"total_tax"`
	TotalHousing     kernel.Amount  `json:"total_housing"`
	TotalLiving      kernel.Amount  `json:"total_living"`
	TotalDebtService kernel.Amount  `json:"total_debt_service"`
	NetSurplus       kernel.Amount  `json:"net_surplus"`
	SavingsRatePct   float64        `json:"savings_rate_pct"`
	ActiveIncome     []CashflowLine `json:"active_income,omitempty"`
	PassiveIncome    []CashflowLine `json:"passive_income,omitempty"`
	TaxAndStatutory  []CashflowLine `json:"tax_and_statutory,omitempty"`
	HousingLines     []CashflowLine `json:"housing_lines,omitempty"`
	LivingLines      []CashflowLine `json:"living_lines,omitempty"`
	HousingAndLiving []CashflowLine `json:"housing_and_living,omitempty"`
	DebtService      []CashflowLine `json:"debt_service,omitempty"`
}

// CashflowBreakdownView projects full monthly cashflow & passive financial-independence KPIs (v0.15.0 + UP-17/22/23/80/81).
type CashflowBreakdownView struct {
	Currency                   kernel.ResourceID                 `json:"currency"`
	Symbol                     string                            `json:"symbol"`
	ActiveIncome               []CashflowLine                    `json:"active_income"`
	PassiveIncome              []CashflowLine                    `json:"passive_income"`
	TotalGrossInflow           kernel.Amount                     `json:"total_gross_inflow"`
	TotalPassiveInflow         kernel.Amount                     `json:"total_passive_inflow"`
	TaxAndStatutory            []CashflowLine                    `json:"tax_and_statutory"`
	HousingLines               []CashflowLine                    `json:"housing_lines,omitempty"`
	LivingLines                []CashflowLine                    `json:"living_lines,omitempty"`
	HousingAndLiving           []CashflowLine                    `json:"housing_and_living"`
	HousingAndLivingLabel      string                            `json:"housing_and_living_label,omitempty"`
	TotalTax                   kernel.Amount                     `json:"total_tax,omitempty"`
	TotalHousing               kernel.Amount                     `json:"total_housing,omitempty"`
	TotalLiving                kernel.Amount                     `json:"total_living,omitempty"`
	DebtService                []CashflowLine                    `json:"debt_service"`
	TotalOutflow               kernel.Amount                     `json:"total_outflow"`
	TotalDebtService           kernel.Amount                     `json:"total_debt_service"`
	TotalDebtLocal             kernel.Amount                     `json:"total_debt_local,omitempty"`
	TotalDebtMinor             int64                             `json:"total_debt_minor,omitempty"`
	HasDebt                    bool                              `json:"has_debt"`
	NetMonthlySurplus          kernel.Amount                     `json:"net_monthly_surplus"`
	AnnualGrossInflow          kernel.Amount                     `json:"annual_gross_inflow"`
	AnnualOutflow              kernel.Amount                     `json:"annual_outflow"`
	AnnualNetSurplus           kernel.Amount                     `json:"annual_net_surplus"`
	YTDRealizedInflow          kernel.Amount                     `json:"ytd_realized_inflow"`
	YTDRealizedOutflow         kernel.Amount                     `json:"ytd_realized_outflow"`
	SavingsRatePct             float64                           `json:"savings_rate_pct"`
	PassiveCoveragePct         float64                           `json:"passive_coverage_pct"`
	DTIPct                     float64                           `json:"dti_pct"`
	CashRunwayMonths           int                               `json:"cash_runway_months"`
	BankingTier                string                            `json:"banking_tier,omitempty"`
	PaymentRailTag             string                            `json:"payment_rail_tag,omitempty"`
	PriceBasis                 string                            `json:"price_basis,omitempty"`
	HYSAInterestMonthly        kernel.Amount                     `json:"hysa_interest_monthly,omitempty"`
	ActiveChildBenefitKey      string                            `json:"active_child_benefit_key,omitempty"`
	ActiveDisabilityBenefitKey string                            `json:"active_disability_benefit_key,omitempty"`
	Horizon                    string                            `json:"horizon,omitempty"`
	HorizonMonths              int                               `json:"horizon_months,omitempty"`
	IsHeir                     bool                              `json:"is_heir,omitempty"`
	BirthTick                  kernel.Tick                       `json:"birth_tick,omitempty"`
	InheritedTick              kernel.Tick                       `json:"inherited_tick,omitempty"`
	Horizons                   map[string]CashflowHorizonSummary `json:"horizons,omitempty"`
}

// QueryCashflow aggregates all active monthly inflows, passive asset/business streams, statutory taxes,
// housing/living/item carry, and scheduled debt service normalized into the actor's residence currency.
func (e *Engine) QueryCashflow(lang string) CashflowBreakdownView {
	return e.QueryCashflowForHorizon(lang, modern.HorizonMonth)
}

// QueryCashflowForHorizon aggregates cashflow and consistently scales headline KPIs + itemized lines for horizon
// ("month" | "ytd" | "year" | "5y" | "birth" | "inheritance").
func (e *Engine) QueryCashflowForHorizon(lang, horizon string) CashflowBreakdownView {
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
	v.HousingAndLivingLabel = e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.group_living_housing", nil))
	v.Horizon = modern.NormalizeCashflowHorizon(horizon)
	v.HorizonMonths = 1
	v.BirthTick = pc.BirthTick
	v.InheritedTick = pc.InheritedTick
	v.IsHeir = pc.InheritedTick > 0 || pc.DynastyGeneration >= 2

	addTax := func(key, label string, amt kernel.Amount) {
		if amt <= 0 {
			return
		}
		v.TaxAndStatutory = append(v.TaxAndStatutory, CashflowLine{
			Key: key, Label: label, AmountLocal: amt, Category: "tax",
		})
		v.TotalTax += amt
		v.TotalOutflow += amt
	}
	addHousing := func(key, label string, amt kernel.Amount) {
		if amt <= 0 {
			return
		}
		ln := CashflowLine{Key: key, Label: label, AmountLocal: amt, Category: "housing"}
		v.HousingLines = append(v.HousingLines, ln)
		v.HousingAndLiving = append(v.HousingAndLiving, CashflowLine{Key: key, Label: label, AmountLocal: amt, Category: "living"})
		v.TotalHousing += amt
		v.TotalOutflow += amt
	}
	addLiving := func(key, label string, amt kernel.Amount) {
		if amt <= 0 {
			return
		}
		ln := CashflowLine{Key: key, Label: label, AmountLocal: amt, Category: "living"}
		v.LivingLines = append(v.LivingLines, ln)
		v.HousingAndLiving = append(v.HousingAndLiving, ln)
		v.TotalLiving += amt
		v.TotalOutflow += amt
	}

	// 1. Active Income & Progressive Payroll Tax (+ Church Tax)
	var grossSalary, incomeTax, churchTax kernel.Amount
	if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
		grossSal := modern.ConvertCurrencyFX(ws, car.MonthlySalary, car.Currency, cc.Currency)
		grossSalary, incomeTax, churchTax = e.monthlyIncomeAndTaxBreakdownLocal(ws, actor.ID, pc, car, cc)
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
			addTax("income_tax", pick("Income & Payroll Tax", "Подоходный налог и взносы"), incomeTax)
		}
		if churchTax > 0 {
			addTax("church_tax", e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.church_tax", nil)), churchTax)
		}
		if pensionContrib := e.monthlyPayrollPensionLocal(ws, pc, car, cc); pensionContrib > 0 {
			addTax("pension_contrib", e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.pension_contrib", nil)), pensionContrib)
		}
		if ws.Clock.Tick < pc.BankruptUntilTick {
			netSal := grossSalary - incomeTax - churchTax
			scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
			if garnish := modern.ComputeCountryWageGarnishment(cc.ISO3, modern.GarnishKindBankruptcy, netSal, scaledWage); garnish > 0 {
				addTax("bankruptcy_garnishment", pick("Bankruptcy Wage Garnishment", "Удержание по банкротству"), garnish)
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
	// Youth pocket money (6-17, age-banded + pocket spend) & enrolled university student living allowance (18-24, capToBudget)
	// mirrors household/wealth_family.go ProcessYouthAndStudentAllowances 1:1.
	var youthPocketSpend kernel.Amount
	if scaledWageAllow := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency]); scaledWageAllow > 0 {
		if pc.AgeYears >= 6 && pc.AgeYears <= 17 {
			target := modern.ComputeYouthAllowanceTarget(scaledWageAllow, pc.FamilyWealthClass, pc.AgeYears)
			if avail := household.EstimateParentAllowanceAvailable(ws, e.Components, actor.ID, cc.Currency, 40.0, scaledWageAllow*2, target, false); avail > 0 {
				v.ActiveIncome = append(v.ActiveIncome, CashflowLine{
					Key:         "youth_allowance",
					Label:       e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.youth_allowance", nil)),
					AmountLocal: avail,
					Category:    "active_inflow",
				})
				v.TotalGrossInflow += avail
				youthPocketSpend = modern.ComputeYouthPocketSpend(avail, pc.YouthAllowancePolicy)
			}
		} else if pc.AgeYears >= 18 && pc.AgeYears <= 24 && pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0 && !pc.StudentAllowancePaused {
			if grossSalary < (scaledWageAllow*70)/100 {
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
						if avail := household.EstimateParentAllowanceAvailable(ws, e.Components, actor.ID, cc.Currency, 50.0, resMin+target, target, true); avail > 0 {
							v.ActiveIncome = append(v.ActiveIncome, CashflowLine{
								Key:         "student_allowance",
								Label:       e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.student_allowance", nil)),
								AmountLocal: avail,
								Category:    "active_inflow",
							})
							v.TotalGrossInflow += avail
						}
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
			cISO3 := cc.ISO3
			cRegion := cc.Region
			rentIdx := 1.0
			if cEnt := ws.Entities.Get(prop.CityID); cEnt != nil {
				if pCi, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); hasC {
					if pCi.RentIndex > 0 {
						rentIdx = pCi.RentIndex
					}
					if pCt := ws.Entities.Get(pCi.CountryID); pCt != nil {
						if pCC, hasCC, _ := kernel.GetComponent[modern.CountryComponent](pCt, e.Components, modern.CompCountry); hasCC {
							cTaxRate = pCC.IncomeTaxRate
							cISO3 = pCC.ISO3
							cRegion = pCC.Region
						}
					}
				}
			}
			pt, ins := modern.ComputeMonthlyPropertyCarryForCountry(prop.CurrentValue, cISO3, cRegion, cTaxRate, prop.PropertyClass)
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
		addTax("property_tax", pick("Property Taxes", "Налог на недвижимость"), propTaxSum)
	}

	// 3. Housing vs Living Outflows (UP-17, UP-80: separate Rent/Housing from Food & Daily Living + all live monthly outflows)
	ownsPrimary := e.actorOwnsPrimaryHome(actor.ID, pc.ResidenceCityID)
	sharedHousing := modern.HasSharedHousingPartner(ws, e.Components, actor.ID, pc.ResidenceCityID)
	agg := e.itemAggregateEffects(ws, actor.ID)
	rentEst, livingEst, _ := household.EstimateMonthlyLivingCostWithHousehold(ws, city, cc, pc, ownsPrimary, sharedHousing, agg)
	livingEst = household.ApplyGardeningLivingDiscount(livingEst, e.actorHobbies(ws, actor))
	if hcDiet, okHCDiet, _ := kernel.BorrowComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth); okHCDiet && hcDiet.RoutineHabits != nil {
		if dietDelta := modern.DietRoutineLivingDeltaLocal(livingEst, hcDiet.RoutineHabits); dietDelta != 0 {
			livingEst += dietDelta
			if livingEst < 50 {
				livingEst = 50
			}
		}
	}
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
		addHousing("housing_rent", pick("Primary Housing & Rent", "Основное жильё и аренда"), housingLineAmt)
	}
	if livingEst > 0 {
		addLiving("food_living", pick("Living, Utilities & Lifestyle", "Питание, быт и образ жизни"), livingEst)
	}
	if youthPocketSpend > 0 {
		addLiving("youth_pocket_spend", e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.youth_pocket_spend", nil)), youthPocketSpend)
	}
	if propInsSum > 0 {
		addHousing("property_ins", pick("Building & Hazard Insurance", "Страхование недвижимости"), propInsSum)
	}

	nwUSD := modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)
	var carPtr *modern.CareerComponent
	if car, hasC, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); hasC {
		carPtr = &car
	}
	scaledWageCF := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	if pc.AgeYears >= 18 && scaledWageCF > 0 {
		// 3a. Childcare & child upkeep (mirrors payMonthlyUpkeep).
		var minorAges, nonCustAges []int
		ws.Graph.ForEachOutgoing(actor.ID, kernel.RelChild, func(edge *kernel.Relation) bool {
			cEnt := ws.Entities.Get(edge.To)
			if cEnt == nil || !cEnt.Alive {
				return true
			}
			if cpc, okC, _ := kernel.BorrowComponent[modern.PersonComponent](cEnt, e.Components, modern.CompPerson); okC && cpc.AgeYears < 18 {
				ageMo := cpc.AgeYears*12 + int(ws.Clock.Tick%12)
				if modern.RelationCustody(edge) == modern.CustodyPrimaryOther {
					nonCustAges = append(nonCustAges, ageMo)
				} else {
					minorAges = append(minorAges, ageMo)
				}
			}
			return true
		})
		if len(minorAges) > 0 || len(nonCustAges) > 0 {
			childCost := modern.ComputeChildUpkeepMonthlyWithLifestyle(scaledWageCF, minorAges, cc.ISO3, pc.ChildCareTier, pc.LifestyleTier, city.CostOfLivingMult) +
				modern.ComputeChildUpkeepMonthlyWithLifestyle(scaledWageCF, nonCustAges, cc.ISO3, pc.ChildCareTier, pc.LifestyleTier, city.CostOfLivingMult)/2
			addLiving("childcare_upkeep", e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.childcare_upkeep", nil)), childCost)
		}

		// 3b. Daily commute (employed non-retired adults only; deduped when owning a vehicle).
		if pc.CommuteMode != "" && grossSalary > 0 && !pc.Retired {
			cEff := modern.ComputeCommuteEffects(pc.CommuteMode, pc.CommuteZone, false)
			costFrac := cEff.CostWageFrac
			if pc.CommuteMode == modern.CommuteCar && agg.HasVehicle {
				costFrac *= 0.40
			}
			commuteAmt := kernel.Amount(math.Round(float64(scaledWageCF) * costFrac))
			addLiving("commute_cost", e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.commute_cost", nil)), commuteAmt)
		}

		// 3c. Therapy, psych meds, HRT, gambling therapy, and special-needs child care.
		var careMedCost kernel.Amount
		if hc, okH, _ := kernel.BorrowComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth); okH && hc != nil {
			prof := modern.HealthProfileFor(cc)
			oopFrac := prof.OOPShare
			if agg.MedicalCostDiscount > 0 {
				oopFrac *= (1.0 - clampFloat(agg.MedicalCostDiscount, 0, 0.85))
			}
			if hc.TherapyActive {
				careMedCost += modern.ComputeHealthServiceCostLocal(ws, e.Components, &city, &cc, 14_000, oopFrac)
			}
			if hc.PsychMedActive {
				careMedCost += modern.ComputeHealthServiceCostLocal(ws, e.Components, &city, &cc, 6_000, oopFrac)
			}
			if hc.Gambling != nil && hc.Gambling.InTherapy && !hc.TherapyActive {
				careMedCost += modern.ComputeHealthServiceCostLocal(ws, e.Components, &city, &cc, 14_000, oopFrac)
			}
			// 3d. Pets upkeep.
			var petCost kernel.Amount
			for _, pet := range hc.Pets {
				if spec := modern.PetSpeciesSpec(pet.Species); spec.UpkeepUSD > 0 {
					petCost += modern.ScaleUSD2026LocalPPP(ws, e.Components, &city, &cc, spec.UpkeepUSD)
				}
			}
			addLiving("pet_upkeep", e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.pet_upkeep", nil)), petCost)
		}
		if pc.HRTActive {
			prof := modern.HealthProfileFor(cc)
			oopFrac := prof.OOPShare
			if agg.MedicalCostDiscount > 0 {
				oopFrac *= (1.0 - clampFloat(agg.MedicalCostDiscount, 0, 0.85))
			}
			careMedCost += modern.ComputeHealthServiceCostLocal(ws, e.Components, &city, &cc, 6_500, oopFrac)
		}
		snOOP := modern.AssistiveDeviceOOPMultiplier(cc.HealthcareRegime, pc.BankingTier != "unbanked")
		ws.Graph.ForEachOutgoing(actor.ID, kernel.RelChild, func(edge *kernel.Relation) bool {
			if cEnt := ws.Entities.Get(edge.OtherEnd(actor.ID)); cEnt != nil && cEnt.Alive {
				if cpc, okC, _ := kernel.BorrowComponent[modern.PersonComponent](cEnt, e.Components, modern.CompPerson); okC && cpc.ChildDev != nil && cpc.ChildDev.SpecialNeedsCarePlan != "" {
					if baseUSD := modern.SpecialNeedsCareMonthlyUSD(cpc.ChildDev.SpecialNeedsCarePlan); baseUSD > 0 {
						careMedCost += modern.ComputeHealthServiceCostLocal(ws, e.Components, &city, &cc, baseUSD, snOOP)
					}
				}
			}
			return true
		})
		addLiving("therapy_meds", e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.therapy_meds", nil)), careMedCost)

		// 3e. Active hobbies upkeep (robotics + club/gear upkeep).
		if hob := e.actorHobbies(ws, actor); hob != nil {
			var hobbyCost kernel.Amount
			for _, r := range hob.Hobbies {
				if !r.Active || r.InjuryPaused {
					continue
				}
				if r.Discipline == modern.HobbyRobotics {
					if fee, errH := kernel.MulDiv(scaledWageCF, 4, 100); errH == nil && fee > 0 {
						hobbyCost += fee
					}
				} else if !pc.HasAnyEnrolledDegree() {
					if bps := modern.HobbyMonthlyUpkeepBps(r.Discipline); bps > 0 {
						if fee, errH := kernel.MulDiv(scaledWageCF, bps, 10_000); errH == nil && fee > 0 {
							hobbyCost += fee
						}
					}
				}
			}
			addLiving("hobby_upkeep", e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.hobby_upkeep", nil)), hobbyCost)
		}

		// 3f. Social circles, congregation & expanded relationship upkeep.
		var socialCost kernel.Amount
		if soc, okS, _ := kernel.BorrowComponent[modern.SocialProfileComponent](actor, e.Components, modern.CompSocial); okS {
			hasPartner := modern.HasSharedHousingPartner(ws, e.Components, actor.ID, pc.ResidenceCityID)
			prios := modern.NormalizeCirclePriorities(soc.CirclePriorities, hasPartner)
			highCount := 0
			for _, c := range modern.AllCircles {
				if prios[c] == modern.PrioHigh {
					highCount++
				}
			}
			_, _, vipCount := modern.ComputeSocialCirclesBW(*soc, pc.AgeYears, hasPartner)
			if highCount > 0 || vipCount > 0 {
				pct := int64(3)
				if highCount > 1 {
					pct += int64(highCount - 1)
				}
				if vipCount >= 2 {
					pct++
				}
				if pct > 6 {
					pct = 6
				}
				if fee, errS := kernel.MulDiv(scaledWageCF, pct, 100); errS == nil && fee > 0 {
					socialCost += fee
				}
			}
		}
		if modern.ReligiosityLevel(pc.Religiosity) == modern.ReligiosityDevout &&
			pc.ReligionID != "" && pc.ReligionID != string(modern.ReligionUnaffiliated) &&
			pc.LifestyleTier != modern.LifestyleFrugal && pc.UnemployedMonths == 0 {
			if fee, errC := kernel.MulDiv(scaledWageCF, 150, 10_000); errC == nil && fee > 0 {
				socialCost += fee
			}
		}
		if modern.HasActiveAffairEdge(ws, actor.ID) {
			if fee, errA := kernel.MulDiv(scaledWageCF, 6, 100); errA == nil && fee > 0 {
				socialCost += fee
			}
		}
		if committed := modern.CountCommittedPartners(ws, actor.ID); committed > 1 {
			if fee, errP := kernel.MulDiv(scaledWageCF, int64(committed-1)*4, 100); errP == nil && fee > 0 {
				socialCost += fee
			}
		}
		if pc.ContraceptionStance == modern.ContraceptionBarrierPill {
			if fee, errB := kernel.MulDiv(scaledWageCF, 1, 100); errB == nil && fee > 0 {
				hp := modern.HealthProfileForISO(cc.ISO3, cc.Region, cc.GDPPerCapitaUSD, cc.LifeExpectancy)
				switch hp.Regime {
				case modern.HealthRegimeUTF:
					fee = 0
				case modern.HealthRegimeUSI:
					fee = kernel.Amount(math.Round(float64(fee) * 0.5))
				}
				socialCost += fee
			}
		}
		addLiving("social_circles", e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.social_circles", nil)), socialCost)

		// 3g. Elder care (parents + self 65+).
		var elderCost kernel.Amount
		ws.Graph.ForEachOutgoing(actor.ID, kernel.RelParent, func(edge *kernel.Relation) bool {
			if modern.IsEstrangedEdge(edge) {
				return true
			}
			pEnt := ws.Entities.Get(edge.OtherEnd(actor.ID))
			if pEnt == nil || !pEnt.Alive {
				return true
			}
			mode := modern.GetParentCareMode(pc, pEnt.ID)
			if mode == modern.ParentCareNone {
				return true
			}
			var phc *modern.HealthComponent
			if hcP, okP, _ := kernel.BorrowComponent[modern.HealthComponent](pEnt, e.Components, modern.CompHealth); okP {
				phc = hcP
			}
			var ea *modern.ElderAutonomyState
			if phc != nil {
				ea = phc.ElderAutonomy
			}
			elderCost += modern.ParentCareMonthlyCostForNeed(mode, ea, scaledWageCF)
			return true
		})
		if pc.AgeYears >= 65 {
			var ea *modern.ElderAutonomyState
			if hc, okH, _ := kernel.BorrowComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth); okH && hc != nil {
				ea = hc.ElderAutonomy
			}
			selfMode := modern.NormalizeSelfElderCareMode(pc.SelfElderCareMode)
			elderCost += modern.SelfElderCareMonthlyCostLocal(selfMode, ea, scaledWageCF)
		}
		addLiving("elder_care", e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.elder_care", nil)), elderCost)
	}

	// 3h. Personal Rituals (PPP/CPI scaled, any eligible age).
	if len(pc.Rituals) > 0 && e.Bundle != nil {
		var ritualCost kernel.Amount
		for _, rid := range pc.Rituals {
			if rdef, okR := e.Bundle.Rituals[rid]; okR && rdef.MonthlyCostUSD > 0 {
				ritualCost += modern.ScaleUSD2026LocalPPP(ws, e.Components, &city, &cc, rdef.MonthlyCostUSD)
			}
		}
		addLiving("ritual_upkeep", e.RenderTextRef(lang, kernel.NewTextRef("ui.cashflow.ritual_upkeep", nil)), ritualCost)
	}

	itemUpkeep := modern.EstimateMonthlyItemUpkeep(ws, e.Components, e.Bundle, actor.ID, &city, &cc, carPtr, nwUSD)
	if itemUpkeep > 0 {
		addLiving("item_upkeep", pick("Subscriptions & Gear Upkeep", "Подписки и обслуживание вещей"), itemUpkeep)
	}
	if pc.UnionActive && pc.AgeYears >= 18 {
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		var empSalLocal kernel.Amount
		if carPtr != nil && carPtr.EmployerID != 0 && carPtr.MonthlySalary > 0 {
			empSalLocal = modern.ConvertCurrencyFX(ws, carPtr.MonthlySalary, carPtr.Currency, cc.Currency)
		}
		if dues := modern.ComputeUnionMonthlyDues(empSalLocal, scaledWage); dues > 0 {
			addLiving("union_dues", pick("Trade Union Dues", "Профсоюзный взнос"), dues)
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
				addHousing("other_rent", pick("Secondary Lease", "Прочая аренда"), amt)
			}
		default:
			if c.Priority == kernel.PrioritySecuredDebt || c.Priority == kernel.PriorityUnsecuredDebt {
				otherDebtAmt += amt
			}
		}
	}
	if taxOutContractAmt > 0 {
		addTax("other_tax", pick("Statutory Tax Contracts", "Налоговые обязательства"), taxOutContractAmt)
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

	// UP-81: Total debt exposure & HasDebt flag so UI hides $0 debt cleanly.
	totalDebtRes := modern.EstimateTotalDebtReserve(ws, e.Components, actor.ID)
	v.TotalDebtLocal = modern.ConvertCurrencyFX(ws, totalDebtRes, ws.ReserveCurrency(), cc.Currency)
	v.TotalDebtMinor = int64(v.TotalDebtLocal)
	v.HasDebt = v.TotalDebtLocal > 0 || v.TotalDebtService > 0

	// 5. KPIs & Standardized Horizons (1M / YTD / 1Y / 5Y / Since Birth / Since Inheritance, UP-22 & UP-23)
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

	// Build all canonical horizons scaling BOTH headline KPIs AND itemized category groups consistently.
	livedMonths := max(1, int(ws.Clock.Tick-pc.BirthTick)+1)
	if pc.BirthTick < 0 && livedMonths < pc.AgeYears*12 {
		livedMonths = max(1, pc.AgeYears*12)
	}
	resCcy := ws.ReserveCurrency()
	lifeInLocal := modern.ConvertCurrencyFX(ws, pc.LifetimeInflowUSD, resCcy, cc.Currency)
	lifeOutLocal := modern.ConvertCurrencyFX(ws, pc.LifetimeOutflowUSD, resCcy, cc.Currency)
	postInhInLocal := modern.ConvertCurrencyFX(ws, pc.PostInheritInflowUSD, resCcy, cc.Currency)
	postInhOutLocal := modern.ConvertCurrencyFX(ws, pc.PostInheritOutflowUSD, resCcy, cc.Currency)

	fiveYMonths := min(60, livedMonths)
	v.Horizons = map[string]CashflowHorizonSummary{
		modern.HorizonMonth: buildCashflowHorizonSummary(v, modern.HorizonMonth, 1, v.TotalGrossInflow, v.TotalOutflow),
		modern.HorizonYTD:   buildCashflowHorizonSummary(v, modern.HorizonYTD, int(monthsInYear), v.YTDRealizedInflow, v.YTDRealizedOutflow),
		modern.HorizonYear:  buildCashflowHorizonSummary(v, modern.HorizonYear, 12, v.AnnualGrossInflow, v.AnnualOutflow),
		modern.Horizon5Y:    buildCashflowHorizonSummary(v, modern.Horizon5Y, fiveYMonths, v.TotalGrossInflow*kernel.Amount(fiveYMonths), v.TotalOutflow*kernel.Amount(fiveYMonths)),
		modern.HorizonBirth: buildCashflowHorizonSummary(v, modern.HorizonBirth, livedMonths,
			preferRealizedOrScaled(lifeInLocal, v.TotalGrossInflow, livedMonths),
			preferRealizedOrScaled(lifeOutLocal, v.TotalOutflow, livedMonths)),
	}
	if v.IsHeir {
		inhMonths := max(1, int(ws.Clock.Tick-pc.InheritedTick)+1)
		v.Horizons[modern.HorizonInheritance] = buildCashflowHorizonSummary(v, modern.HorizonInheritance, inhMonths,
			preferRealizedOrScaled(postInhInLocal, v.TotalGrossInflow, inhMonths),
			preferRealizedOrScaled(postInhOutLocal, v.TotalOutflow, inhMonths))
	}

	// If caller requested a non-month horizon, apply its consistently scaled KPIs & itemized lines onto top-level fields.
	if v.Horizon != modern.HorizonMonth {
		sel, okSel := v.Horizons[v.Horizon]
		if !okSel {
			sel = v.Horizons[modern.HorizonMonth]
			v.Horizon = modern.HorizonMonth
		}
		v.HorizonMonths = sel.Months
		v.ActiveIncome = sel.ActiveIncome
		v.PassiveIncome = sel.PassiveIncome
		v.TaxAndStatutory = sel.TaxAndStatutory
		v.HousingLines = sel.HousingLines
		v.LivingLines = sel.LivingLines
		v.HousingAndLiving = sel.HousingAndLiving
		v.DebtService = sel.DebtService
		v.TotalGrossInflow = sel.GrossInflow
		v.TotalPassiveInflow = sel.PassiveInflow
		v.TotalOutflow = sel.TotalOutflow
		v.TotalTax = sel.TotalTax
		v.TotalHousing = sel.TotalHousing
		v.TotalLiving = sel.TotalLiving
		v.TotalDebtService = sel.TotalDebtService
		v.NetMonthlySurplus = sel.NetSurplus
		v.SavingsRatePct = sel.SavingsRatePct
	}
	return v
}

func preferRealizedOrScaled(realized, monthly kernel.Amount, months int) kernel.Amount {
	if realized > 0 {
		return realized
	}
	return monthly * kernel.Amount(max(1, months))
}

func scaleCashflowLines(lines []CashflowLine, baseTotal, targetTotal kernel.Amount, months int) []CashflowLine {
	if len(lines) == 0 {
		return nil
	}
	out := make([]CashflowLine, len(lines))
	for i, ln := range lines {
		cp := ln
		if ln.Category == "info" {
			cp.AmountLocal = ln.AmountLocal * kernel.Amount(max(1, months))
		} else if baseTotal > 0 && targetTotal >= 0 {
			if scaled, err := kernel.MulDiv(ln.AmountLocal, int64(targetTotal), int64(baseTotal)); err == nil {
				cp.AmountLocal = scaled
			} else {
				cp.AmountLocal = ln.AmountLocal * kernel.Amount(max(1, months))
			}
		} else {
			cp.AmountLocal = ln.AmountLocal * kernel.Amount(max(1, months))
		}
		out[i] = cp
	}
	return out
}

func sumCashflowLines(lines []CashflowLine) kernel.Amount {
	var sum kernel.Amount
	for _, ln := range lines {
		if ln.Category != "info" {
			sum += ln.AmountLocal
		}
	}
	return sum
}

func buildCashflowHorizonSummary(base CashflowBreakdownView, horizon string, months int, targetIn, targetOut kernel.Amount) CashflowHorizonSummary {
	if months < 1 {
		months = 1
	}
	act := scaleCashflowLines(base.ActiveIncome, base.TotalGrossInflow, targetIn, months)
	pas := scaleCashflowLines(base.PassiveIncome, base.TotalGrossInflow, targetIn, months)
	tax := scaleCashflowLines(base.TaxAndStatutory, base.TotalOutflow, targetOut, months)
	hou := scaleCashflowLines(base.HousingLines, base.TotalOutflow, targetOut, months)
	liv := scaleCashflowLines(base.LivingLines, base.TotalOutflow, targetOut, months)
	hl := scaleCashflowLines(base.HousingAndLiving, base.TotalOutflow, targetOut, months)
	dbt := scaleCashflowLines(base.DebtService, base.TotalOutflow, targetOut, months)

	gross := targetIn
	if s := sumCashflowLines(act) + sumCashflowLines(pas); s > 0 && base.TotalGrossInflow > 0 {
		gross = s
	}
	passive := sumCashflowLines(pas)
	totalTax := sumCashflowLines(tax)
	totalHousing := sumCashflowLines(hou)
	totalLiving := sumCashflowLines(liv)
	totalDebt := sumCashflowLines(dbt)
	outflow := targetOut
	if s := totalTax + totalHousing + totalLiving + totalDebt; s > 0 && base.TotalOutflow > 0 {
		outflow = s
	}
	net := gross - outflow
	savPct := 0.0
	if netInc := gross - totalTax; netInc > 0 {
		savPct = (float64(net) / float64(netInc)) * 100.0
	}
	return CashflowHorizonSummary{
		Horizon:          horizon,
		Months:           months,
		GrossInflow:      gross,
		PassiveInflow:    passive,
		TotalOutflow:     outflow,
		TotalTax:         totalTax,
		TotalHousing:     totalHousing,
		TotalLiving:      totalLiving,
		TotalDebtService: totalDebt,
		NetSurplus:       net,
		SavingsRatePct:   savPct,
		ActiveIncome:     act,
		PassiveIncome:    pas,
		TaxAndStatutory:  tax,
		HousingLines:     hou,
		LivingLines:      liv,
		HousingAndLiving: hl,
		DebtService:      dbt,
	}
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
