package accounting

import (
	"fmt"
	"math"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

const (
	statPolicyRate  kernel.StatID = "modern:stat:policy_rate"
	statCreditScore kernel.StatID = "core:stat:credit_score"
)

// System pays Sovereign Bond yields, executes Inflow-First / Priority-Outflow contract settlement
// with atomic PayWithAutoFX, handles non-crashing defaults & foreclosure, and verifies ledger conservation.
type System struct{}

func New() *System { return &System{} }

func (*System) Name() string        { return "accounting" }
func (*System) Phase() kernel.Phase { return kernel.PhaseAccounting }

func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State

	// 1. Sovereign Bond monthly coupons (4th asset class yielding local policy_rate).
	if err := s.settleSovereignBonds(ctx); err != nil {
		return err
	}

	// 2. Scheduled Inflows FIRST (payroll, dividends, IP royalties, transfers) in ascending ContractID order.
	for _, c := range ws.Contracts.ActiveInflows() {
		if c.Amount <= 0 {
			continue
		}
		if payeeEnt := ws.Entities.Get(c.Payee); payeeEnt != nil && !payeeEnt.Alive {
			c.Active = false
			continue
		}
		// Sovereign/firm scheduled inflows settle if payer has balance (firms use overdraft=false; pools allow overdraft).
		payerEnt := ws.Entities.Get(c.Payer)
		allowOD := payerEnt != nil && (payerEnt.Kind == kernel.KindPool || payerEnt.Kind == kernel.KindTreasury || payerEnt.Kind == kernel.KindBank)
		reason := "contract:" + c.Kind
		if c.Kind == "ip_royalty" {
			reason = "ip:royalty"
		}
		if err := ws.Ledger.Transfer(ws.Clock.Tick, c.Payer, c.Payee, c.Resource, c.Amount, reason, allowOD); err != nil {
			// Inflow shortfall is non-fatal (e.g., distressed firm); record missed streak cleanly.
			c.MissedStreak++
		} else {
			c.MissedStreak = 0
		}
	}

	// 3. Priority Outflows in strict (Priority ASC, CreatedAt ASC, ContractID ASC) order with atomic PayWithAutoFX.
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Amount <= 0 {
			continue
		}
		resCcy, depthUSD := s.payerFXContext(ctx, c.Payer, c.Resource)
		err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, c.Payer, c.Payee, c.Resource, resCcy, c.Amount, depthUSD, "contract:"+c.Kind)
		if err == nil {
			c.MissedStreak = 0
			if c.ArrearsAmount > 0 {
				if arrErr := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, c.Payer, c.Payee, c.Resource, resCcy, c.ArrearsAmount, depthUSD, "contract:"+c.Kind+":arrears"); arrErr == nil {
					c.ArrearsAmount = 0
				} else {
					step := c.Amount
					if c.ArrearsAmount < step {
						step = c.ArrearsAmount
					}
					if step > 0 {
						if partErr := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, c.Payer, c.Payee, c.Resource, resCcy, step, depthUSD, "contract:"+c.Kind+":arrears"); partErr == nil {
							c.ArrearsAmount -= step
						}
					}
				}
			}
			continue
		}
		if defErr := s.handleDefault(ctx, c); defErr != nil {
			return defErr
		}
	}

	return ws.Ledger.VerifyConservation()
}

func (*System) settleSovereignBonds(ctx *kernel.TickContext) error {
	ws := ctx.State
	for _, itemID := range ws.Entities.ByKind(kernel.KindItem) {
		ent := ws.Entities.Get(itemID)
		if ent == nil || !ent.Alive {
			continue
		}
		bond, ok, err := kernel.GetComponent[modern.BondHoldingComponent](ent, ctx.Components, modern.CompBond)
		if err != nil || !ok || bond.Principal <= 0 {
			continue
		}
		countryEnt := ws.Entities.Get(bond.CountryID)
		if countryEnt == nil {
			continue
		}
		cc, hasCC, err := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry)
		if err != nil || !hasCC || cc.TreasuryID == 0 {
			continue
		}
		rate := countryEnt.BaseStats[statPolicyRate]
		if rate < 0 {
			rate = 0
		}
		bond.YieldRate = rate
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompBond, bond); err != nil {
			return err
		}
		// Monthly yield = Principal * rate / 12 via 128-bit MulDiv.
		monthlyBps := int64(math.Round((rate / 12.0) * 100_000.0))
		coupon, mErr := kernel.MulDiv(bond.Principal, monthlyBps, 100_000)
		if mErr != nil || coupon <= 0 {
			continue
		}
		for _, ownEdge := range ws.Graph.Incoming(itemID, kernel.RelOwns) {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, ownEdge.From, bond.Currency, coupon, "bond:coupon", true); err != nil {
				return err
			}
			break
		}
	}
	return nil
}

func (*System) payerFXContext(ctx *kernel.TickContext, payerID kernel.EntityID, fallback kernel.ResourceID) (kernel.ResourceID, kernel.Amount) {
	ws := ctx.State
	ent := ws.Entities.Get(payerID)
	if ent != nil && ent.Kind == kernel.KindPerson {
		if pc, ok, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson); err == nil && ok {
			if countryEnt := ws.Entities.Get(pc.ResidenceCountryID); countryEnt != nil {
				if cc, hasCC, cErr := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry); cErr == nil && hasCC {
					var depth kernel.Amount = 1_000_000_000
					if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
						if ci, hasCi, ciErr := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity); ciErr == nil && hasCi && ci.MonthlyDepthUSD > 0 {
							depth = ci.MonthlyDepthUSD
						}
					}
					return cc.Currency, depth
				}
			}
		}
	}
	return fallback, 1_000_000_000
}

func (*System) handleDefault(ctx *kernel.TickContext, c *kernel.Contract) error {
	ws := ctx.State
	c.MissedStreak++
	foreclosed := false

	switch c.OnDefault {
	case kernel.DefaultCancel:
		c.Active = false
		ws.Modifiers.RemoveBySourceTag(fmt.Sprintf("contract:%d", c.ID))
	case kernel.DefaultGracePeriod:
		if nextArr, err := kernel.SafeAdd(c.ArrearsAmount, c.Amount); err == nil {
			c.ArrearsAmount = nextArr
		}
		limit := c.GraceLimit
		if limit <= 0 {
			limit = 3
		}
		if c.MissedStreak >= limit {
			foreclosed = true
			c.Active = false
			if payer := ws.Entities.Get(c.Payer); payer != nil {
				cs := payer.BaseStats[statCreditScore] - 80
				if cs < 300 {
					cs = 300
				}
				payer.BaseStats[statCreditScore] = cs
				if pc, ok, err := kernel.GetComponent[modern.PersonComponent](payer, ctx.Components, modern.CompPerson); err == nil && ok {
					pc.MortgageLockUntilTick = ws.Clock.Tick + 36
					_ = kernel.SetComponent(payer, ctx.Components, modern.CompPerson, pc)
				}
			}
			// Seize collateral entity if attached and convert remaining unpaid arrears to recourse Priority-4 debt.
			if c.CollateralEntityID != 0 {
				for _, own := range ws.Graph.FindBetween(c.Payer, c.CollateralEntityID, kernel.RelOwns) {
					ws.Graph.Remove(own)
				}
				ws.Graph.Add(kernel.Relation{
					From:      c.Payee,
					To:        c.CollateralEntityID,
					Kind:      kernel.RelOwns,
					CreatedAt: ws.Clock.Tick,
				})
			}
			if c.ArrearsAmount > 0 {
				installment := c.ArrearsAmount / 24
				if installment < 100 {
					installment = c.ArrearsAmount
				}
				ws.Contracts.Add(kernel.Contract{
					Kind:          "recourse_deficiency",
					Direction:     kernel.DirectionOutflow,
					Priority:      kernel.PriorityUnsecuredDebt,
					Payer:         c.Payer,
					Payee:         c.Payee,
					Resource:      c.Resource,
					Amount:        installment,
					ArrearsAmount: c.ArrearsAmount,
					OnDefault:     kernel.DefaultAccrueArrears,
					Source:        c.Source,
					CreatedAt:     ws.Clock.Tick,
					ExpiresAt:     ws.Clock.Tick + 24,
					Active:        true,
				})
			}
		}
	case kernel.DefaultAccrueArrears:
		if nextArr, err := kernel.SafeAdd(c.ArrearsAmount, c.Amount); err == nil {
			c.ArrearsAmount = nextArr
		}
	}

	ws.Contracts.RebuildIndexes()
	if c.Payer == ws.ActiveActorID {
		cause := kernel.NewTextRef("modern.cause.insufficient_funds", nil)
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.contract_default", map[string]kernel.ParamValue{
			"Kind":   kernel.StrParam(c.Kind),
			"Streak": kernel.IntParam(int64(c.MissedStreak)),
		}), &cause)
	}
	ctx.Bus.Emit(kernel.Event{
		Type:     modern.EventContractDefault,
		Tick:     ws.Clock.Tick,
		Seq:      ws.NextEventSeq(),
		SourceID: c.Payer,
		Payload: modern.ContractDefaultPayload{
			ContractID:   c.ID,
			PayerID:      c.Payer,
			PayeeID:      c.Payee,
			Kind:         c.Kind,
			MissedStreak: c.MissedStreak,
			Foreclosed:   foreclosed,
		},
	})
	return nil
}
