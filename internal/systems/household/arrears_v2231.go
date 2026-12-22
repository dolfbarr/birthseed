package household

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// HouseholdArrearsContractKind identifies the unsecured collections obligation that accrues when an
// adult cannot cover monthly living/housing upkeep. Unpaid upkeep is never silently forgiven: the
// remainder becomes a dischargeable unsecured debt (PriorityUnsecuredDebt) that reduces net worth,
// feeds ComputeInsolvencyMetrics, and is repaid first from future liquidity.
const HouseholdArrearsContractKind = "household_arrears"

// householdArrearsCreditHit is the monthly credit score penalty applied while upkeep goes unpaid.
const householdArrearsCreditHit = 15.0

// householdArrearsStress is the additional monthly financial-strain stress while upkeep goes unpaid.
const householdArrearsStress = 2.5

// findHouseholdArrearsContract returns the payer's active household arrears contract, if any.
func findHouseholdArrearsContract(ws *kernel.WorldState, payer kernel.EntityID) *kernel.Contract {
	if ws == nil || ws.Contracts == nil {
		return nil
	}
	for _, c := range ws.Contracts.OutflowsForPayer(payer) {
		if c.Payer == payer && c.Active && c.Kind == HouseholdArrearsContractKind {
			return c
		}
	}
	return nil
}

// settleHouseholdUpkeepShortfall drains all available local cash toward upkeep and accrues the unpaid
// remainder into the payer's household arrears contract. It returns the amount actually paid and the
// unpaid remainder that was added to arrears.
func settleHouseholdUpkeepShortfall(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	cc modern.CountryComponent,
	upkeep kernel.Amount,
	depth kernel.Amount,
) (paid, unpaid kernel.Amount) {
	ws := ctx.State
	if ws == nil || ent == nil || upkeep <= 0 || cc.HouseholdPoolID == 0 || cc.Currency == "" {
		return 0, 0
	}
	if bal := ws.Ledger.Balance(ent.ID, cc.Currency); bal > 0 {
		pay := minAmt(bal, upkeep)
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, pay, depth, "household:upkeep_partial"); err == nil {
			paid = pay
		}
	}
	unpaid = upkeep - paid
	if unpaid <= 0 {
		return paid, 0
	}
	if c := findHouseholdArrearsContract(ws, ent.ID); c != nil {
		if next, err := kernel.SafeAdd(c.ArrearsAmount, unpaid); err == nil {
			c.ArrearsAmount = next
		}
		c.MissedStreak++
	} else {
		ws.Contracts.Add(kernel.Contract{
			Kind:          HouseholdArrearsContractKind,
			Direction:     kernel.DirectionOutflow,
			Priority:      kernel.PriorityUnsecuredDebt,
			Payer:         ent.ID,
			Payee:         cc.HouseholdPoolID,
			Resource:      cc.Currency,
			Amount:        0,
			ArrearsAmount: unpaid,
			MissedStreak:  1,
			OnDefault:     kernel.DefaultAccrueArrears,
			Source:        kernel.NewTextRef("modern.cause.insufficient_funds", nil),
			CreatedAt:     ws.Clock.Tick,
			Active:        true,
		})
	}
	ent.BaseStats[statCreditScore] = kernel.Clamp(ent.BaseStats[statCreditScore]-householdArrearsCreditHit, 300, 850)
	ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+householdArrearsStress, 0, 100)
	if ent.ID == ws.ActiveActorID {
		var total kernel.Amount
		var streak int
		if c := findHouseholdArrearsContract(ws, ent.ID); c != nil {
			total, streak = c.ArrearsAmount, c.MissedStreak
		}
		if streak == 1 || streak%6 == 0 {
			cause := kernel.NewTextRef("modern.cause.insufficient_funds", nil)
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.household_arrears", map[string]kernel.ParamValue{
				"Unpaid": kernel.MoneyValParam(unpaid, cc.Currency),
				"Total":  kernel.MoneyValParam(total, cc.Currency),
			}), &cause)
		}
	}
	return paid, unpaid
}

// repayHouseholdArrears pays down outstanding household arrears from available local cash after the
// current month's upkeep was covered, closing the contract once fully repaid.
func repayHouseholdArrears(ctx *kernel.TickContext, ent *kernel.Entity, cc modern.CountryComponent, depth kernel.Amount) {
	ws := ctx.State
	if ws == nil || ent == nil || cc.Currency == "" {
		return
	}
	c := findHouseholdArrearsContract(ws, ent.ID)
	if c == nil {
		return
	}
	if c.ArrearsAmount > 0 {
		if bal := ws.Ledger.Balance(ent.ID, c.Resource); bal > 0 {
			pay := minAmt(bal, c.ArrearsAmount)
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, c.Payee, c.Resource, c.Resource, pay, depth, "household:arrears_repay"); err == nil {
				c.ArrearsAmount -= pay
			}
		}
	}
	if c.ArrearsAmount <= 0 {
		c.ArrearsAmount = 0
		c.MissedStreak = 0
		c.Active = false
		ws.Contracts.RebuildIndexes()
	}
}
