package household

import (
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

const (
	taxAuditRetainerFeeUSD = 325_000.0 // $3,250 settlement fee (-35% vs unretained $5,000 fee)
	tier1WealthMinUSD      = kernel.Amount(100_000_000)
	tier2WealthMinUSD      = kernel.Amount(500_000_000)
	tier3WealthMinUSD      = kernel.Amount(1_000_000_000)
)

// AnnualAuditHazardForNetWorth returns the IRS TY2021 tiered annual wealth-audit probability.
func AnnualAuditHazardForNetWorth(nwUSD kernel.Amount) float64 {
	switch {
	case nwUSD >= tier3WealthMinUSD:
		return 0.066
	case nwUSD >= tier2WealthMinUSD:
		return 0.039
	case nwUSD >= tier1WealthMinUSD:
		return 0.009
	default:
		return 0.0
	}
}

// AnnualAuditHazardForTaxProfile returns the full IRS TY2021/2022 U-shaped annual tax-audit hazard
// spanning <$1M filers (EITC low-income ~0.75%, W-2 middle ~0.22%, Schedule C self-employed/business +1.1%)
// as well as $1M+ wealth brackets (0.9% / 3.9% / 6.6%), scaled by country tax-administration capacity.
func AnnualAuditHazardForTaxProfile(nwUSD, annualIncomeUSD kernel.Amount, selfEmployed bool, ruleOfLaw float64) float64 {
	base := AnnualAuditHazardForNetWorth(nwUSD)
	if base <= 0 {
		switch {
		case annualIncomeUSD > 0 && annualIncomeUSD < 2_500_000: // <$25k EITC tier
			base = 0.0075
		case annualIncomeUSD >= 2_500_000 && annualIncomeUSD < 50_000_000: // $25k-$500k W-2 middle
			base = 0.0022
		case annualIncomeUSD >= 50_000_000: // $500k-$1M upper income
			base = 0.0055
		}
		if selfEmployed {
			base += 0.011
		}
	} else if selfEmployed {
		base += 0.006
	}
	if base <= 0 {
		return 0
	}
	// Country tax-administration capacity factor (~0.35 in low-RoL informal states -> ~1.00 in OECD; unset RoL defaults to 75).
	if ruleOfLaw <= 0 {
		ruleOfLaw = 75.0
	}
	capMult := kernel.Clamp(0.45+(ruleOfLaw/100.0)*0.73, 0.45, 1.15)
	if nwUSD >= tier1WealthMinUSD && capMult < 1.0 {
		capMult = 1.0
	}
	return kernel.Clamp(base*capMult, 0, 0.12)
}

// MonthlyAuditHazardForNetWorth converts the annual tiered audit hazard into an exact monthly probability.
func MonthlyAuditHazardForNetWorth(nwUSD kernel.Amount) float64 {
	annual := AnnualAuditHazardForNetWorth(nwUSD)
	if annual <= 0 {
		return 0.0
	}
	return 1.0 - math.Pow(1.0-annual, 1.0/12.0)
}

func actorHasTaxRetainerItem(ws *kernel.WorldState, comps *kernel.ComponentRegistry, pid kernel.EntityID) bool {
	for _, edge := range ws.Graph.Outgoing(pid, kernel.RelOwns) {
		itEnt := ws.Entities.Get(edge.To)
		if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem {
			continue
		}
		if ic, ok, _ := kernel.GetComponent[modern.ItemComponent](itEnt, comps, modern.CompItem); ok && ic.DefID == "tax_legal_retainer" && ic.IsActivePaid() {
			return true
		}
	}
	return false
}

// CheckCapitalVisibilityV0102 runs the active-actor-only tiered IRS TY2021 audit roll,
// automatically settling audits in the background when a tax legal retainer is held.
func CheckCapitalVisibilityV0102(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, cc modern.CountryComponent) {
	ws := ctx.State
	if ent == nil || !ent.Alive || ent.ID != ws.ActiveActorID || pc.AgeYears < 18 || pc.LegalStatus == modern.LegalStatusIncarcerated || cc.TreasuryID == 0 {
		return
	}
	if ws.StoryletCooldowns != nil && ws.StoryletCooldowns["tax_audit_notice"] > ws.Clock.Tick {
		return
	}

	totalUSD := modern.EstimateNetWorthUSD(ws, ctx.Components, ent.ID)
	var annualIncUSD kernel.Amount
	if car, okCar, _ := kernel.BorrowComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okCar && car.EmployerID != 0 && car.MonthlySalary > 0 {
		salUSD := modern.ConvertCurrencyFX(ws, car.MonthlySalary, car.Currency, ws.ReserveCurrency())
		annualIncUSD = salUSD * 12
	}
	selfEmp := pc.ActiveSideHustle != ""
	if !selfEmp {
		for _, edge := range ws.Graph.Outgoing(ent.ID, kernel.RelOwns) {
			if bEnt := ws.Entities.Get(edge.To); bEnt != nil && bEnt.Alive && (bEnt.Kind == kernel.KindBusiness || bEnt.Kind == kernel.KindFirm) {
				selfEmp = true
				break
			}
		}
	}
	annProb := AnnualAuditHazardForTaxProfile(totalUSD, annualIncUSD, selfEmp, cc.RuleOfLaw)
	prob := modern.AnnualToTickHazard(annProb, 12)
	if prob <= 0 {
		return
	}
	rng := kernel.SplitRNG(ws.Seed, "tax_audit_v0102", ent.ID, ws.Clock.Tick)
	if rng.Float64() >= prob {
		return
	}

	fx := ws.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	hasRetainer := pc.TaxRetainerActive || actorHasTaxRetainerItem(ws, ctx.Components, ent.ID)
	var feeLocal kernel.Amount
	if hasRetainer {
		cpi := math.Max(cc.CPIIndex, 1.0)
		feeLocal = kernel.Amount(math.Round(taxAuditRetainerFeeUSD * fx * cpi))
		if feeLocal <= 0 {
			return
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.TreasuryID, cc.Currency, cc.Currency, feeLocal, 1_000_000_000, "household:tax_retainer_audit"); err != nil {
			return
		}
		pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk-10.0, 0, 100)
		ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+1.0, 0, 100)
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.tax_retainer_resolved", map[string]kernel.ParamValue{
			"Fee": kernel.MoneyValParam(feeLocal, cc.Currency),
		}), nil)
	} else {
		feeBps := int64(25)
		compBump := 8.0
		baseShock := 8.0
		if totalUSD < tier1WealthMinUSD {
			// Automated correspondence audit (<$1M EITC/W-2/Sched-C) carries lighter fee & stress than HNW field exams.
			feeBps = 10
			compBump = 3.0
			baseShock = 4.0
		}
		feeUSD, err := kernel.MulDiv(totalUSD, feeBps, 10_000)
		if err != nil || feeUSD <= 0 {
			return
		}
		feeLocal = kernel.Amount(math.Round(float64(feeUSD) * fx))
		paidFee := kernel.Amount(0)
		if feeLocal > 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.TreasuryID, cc.Currency, cc.Currency, feeLocal, 1_000_000_000, "household:audit_fee"); err == nil {
				paidFee = feeLocal
			} else {
				// Asset-rich cash-poor actor cannot pay in cash: escalate compliance risk instead of skipping audit.
				pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk+compBump, 0, 100)
			}
		}
		feeLocal = paidFee
		shock := modern.StressEventShockWithEarned(baseShock, pc.Innate, pc.CongenitalTraits, pc.EarnedTraits, pc.CrisisAdaptation)
		ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+shock, 0, 100)
		cause := kernel.NewTextRef("modern.cause.wealth_visibility", nil)
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.tax_audit", map[string]kernel.ParamValue{
			"Currency": kernel.StrParam(string(cc.Currency)),
		}), &cause)
	}

	pc.AuditCount++
	if ws.StoryletCooldowns != nil {
		ws.StoryletCooldowns["tax_audit_notice"] = ws.Clock.Tick + 24
	}
	ctx.Bus.Emit(kernel.Event{
		Type:     modern.EventTaxAudit,
		Tick:     ws.Clock.Tick,
		Seq:      ws.NextEventSeq(),
		SourceID: ent.ID,
		Payload: modern.TaxAuditPayload{
			PersonID:   ent.ID,
			CountryID:  pc.ResidenceCountryID,
			Currency:   cc.Currency,
			PenaltyAmt: feeLocal,
		},
	})
}
