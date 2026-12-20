package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

const (
	CmdApplySanctionsLicense = "modern:cmd:apply_sanctions_license"
)

func (e *Engine) registerGeopoliticsV140Commands() {
	e.RegisterCommand(CmdApplySanctionsLicense, &applySanctionsLicenseHandler{eng: e})
}

type ApplySanctionsLicensePayload struct{}

type applySanctionsLicensePlan struct {
	ActorID   kernel.EntityID
	Currency  kernel.ResourceID
	HHPoolID  kernel.EntityID
	FeeLocal  kernel.Amount
	FinalOdds float64
}

type applySanctionsLicenseHandler struct{ eng *Engine }

func (h *applySanctionsLicenseHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LastSanctionsLicTick > 0 && state.Clock.Tick < pc.LastSanctionsLicTick+12 {
		left := int(pc.LastSanctionsLicTick + 12 - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: left, Detail: "sanctions_license_cooldown"}
	}
	if !h.eng.actorHasFrozenAssets(state, actor.ID, pc) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "No frozen assets", PrereqTextRU: "Нет замороженных активов", Detail: "no_frozen_assets"}
	}
	// Eligibility: secondary citizenship/PR OR resided outside sanctioned home country >= 12m.
	hasSecondary := len(pc.CitizenshipISO3s) >= 2
	for _, v := range pc.ActiveVisas {
		if v.Kind == modern.VisaPermanentRes && v.ExpiresAtTick > state.Clock.Tick {
			hasSecondary = true
		}
	}
	relocatedOut := pc.ResidenceCountryID != pc.CitizenshipCountryID && pc.ResidencyMonths >= 12
	if !hasSecondary && !relocatedOut {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Requires secondary citizenship/PR or >=12m non-sanctioned residency",
			PrereqTextRU: "Нужно второе гражданство/ВНЖ или >=12 мес. проживания вне санкций",
			Detail:       "sanctions_license_prereq",
		}
	}
	cpi := cc.CPIIndex
	if cpi <= 0 {
		cpi = 1.0
	}
	feeUSD := kernel.Amount(math.Round(2_500_000.0 * cpi)) // $25,000 real 2026 USD
	feeLocal := modern.ConvertCurrencyFX(state, feeUSD, kernel.ReserveCurrency, cc.Currency)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, feeLocal) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: feeLocal, RequiredCcy: cc.Currency, Detail: "insufficient_funds"}
	}
	odds := 0.45
	if relocatedOut {
		odds += 0.15
	}
	if hasSecondary {
		odds += 0.15
	}
	for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if it := state.Entities.Get(edge.To); it != nil && it.Alive && it.Kind == kernel.KindItem {
			if ic, okI, _ := kernel.GetComponent[modern.ItemComponent](it, h.eng.Components, modern.CompItem); okI && (ic.DefID == "legal_retainer" || ic.Slot == "legal") {
				odds += 0.20
				break
			}
		}
	}
	odds -= actor.BaseStats["core:stat:compliance_risk"] * 0.005
	odds = kernel.Clamp(odds, 0.10, 0.92)
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdApplySanctionsLicense,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(bal-feeLocal, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(feeLocal, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 0.45, FinalOdds: odds, Deterministic: false},
		InternalData: applySanctionsLicensePlan{
			ActorID:   actor.ID,
			Currency:  cc.Currency,
			HHPoolID:  cc.HouseholdPoolID,
			FeeLocal:  feeLocal,
			FinalOdds: odds,
		},
	}, nil
}

func (h *applySanctionsLicenseHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(applySanctionsLicensePlan)
	if !ok {
		return fmt.Errorf("%w: invalid sanctions license plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.FeeLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.FeeLocal, 10_000_000_000, "legal:sanctions_license"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.LastSanctionsLicTick = ws.Clock.Tick

	rng := kernel.SplitRNG(ws.Seed, "sanctions_license", p.ActorID, ws.Clock.Tick)
	if rng.Float64() < p.FinalOdds {
		// Granted: unfreeze all actor assets and release FrozenEscrowByCcy from CapitalMarketsPoolID.
		for _, edge := range ws.Graph.Outgoing(p.ActorID, kernel.RelOwns) {
			t := ws.Entities.Get(edge.To)
			if t == nil || !t.Alive {
				continue
			}
			switch t.Kind {
			case kernel.KindMarket:
				if edge.Meta != nil {
					edge.Meta["frozen_by"] = 0
				}
			case kernel.KindProperty:
				if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](t, ctx.Components, modern.CompProperty); okP && prop.FrozenByCountryID != 0 {
					prop.FrozenByCountryID = 0
					_ = kernel.SetComponent(t, ctx.Components, modern.CompProperty, prop)
				}
			case kernel.KindItem:
				if bc, okB, _ := kernel.GetComponent[modern.BondHoldingComponent](t, ctx.Components, modern.CompBond); okB && bc.FrozenByCountryID != 0 {
					bc.FrozenByCountryID = 0
					_ = kernel.SetComponent(t, ctx.Components, modern.CompBond, bc)
				} else if dc, okD, _ := kernel.GetComponent[modern.DepositComponent](t, ctx.Components, modern.CompDeposit); okD && dc.FrozenByCountryID != 0 {
					dc.FrozenByCountryID = 0
					_ = kernel.SetComponent(t, ctx.Components, modern.CompDeposit, dc)
				}
			case kernel.KindBusiness:
				if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](t, ctx.Components, modern.CompFirm); okF && fc.FrozenByCountryID != 0 {
					fc.FrozenByCountryID = 0
					_ = kernel.SetComponent(t, ctx.Components, modern.CompFirm, fc)
				}
			default:
			}
		}
		pc.FrozenOffshoreUSD = 0
		capPool := h.eng.CapPoolID
		if capPool == 0 {
			capPool = modern.FindCapitalMarketsPoolID(ws)
		}
		if len(pc.FrozenEscrowByCcy) > 0 && capPool != 0 {
			ccys := make([]kernel.ResourceID, 0, len(pc.FrozenEscrowByCcy))
			for ccy := range pc.FrozenEscrowByCcy {
				ccys = append(ccys, ccy)
			}
			slices.Sort(ccys)
			for _, ccy := range ccys {
				amt := pc.FrozenEscrowByCcy[ccy]
				if amt > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, capPool, p.ActorID, ccy, amt, "sanctions:escrow_release", true)
				}
				delete(pc.FrozenEscrowByCcy, ccy)
			}
		}
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.sanctions_license_granted", nil), nil)
	} else {
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.sanctions_license_denied", nil), nil)
	}
	return nil
}

func (e *Engine) actorHasFrozenAssets(ws *kernel.WorldState, actorID kernel.EntityID, pc modern.PersonComponent) bool {
	if pc.FrozenOffshoreUSD > 0 || len(pc.FrozenEscrowByCcy) > 0 {
		return true
	}
	for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
		t := ws.Entities.Get(edge.To)
		if t == nil || !t.Alive {
			continue
		}
		switch t.Kind {
		case kernel.KindMarket:
			if edge.Meta["frozen_by"] > 0 {
				return true
			}
		case kernel.KindProperty:
			if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](t, e.Components, modern.CompProperty); ok && prop.FrozenByCountryID != 0 {
				return true
			}
		case kernel.KindItem:
			if bc, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](t, e.Components, modern.CompBond); ok && bc.FrozenByCountryID != 0 {
				return true
			}
			if dc, ok, _ := kernel.GetComponent[modern.DepositComponent](t, e.Components, modern.CompDeposit); ok && dc.FrozenByCountryID != 0 {
				return true
			}
		case kernel.KindBusiness:
			if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](t, e.Components, modern.CompFirm); ok && fc.FrozenByCountryID != 0 {
				return true
			}
		default:
		}
	}
	return false
}
