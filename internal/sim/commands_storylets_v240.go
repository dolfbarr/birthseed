package sim

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (e *Engine) npcBidirectionalInterruptCostLocal(ws *kernel.WorldState, intr kernel.PendingInterrupt, choiceID string) (kernel.Amount, kernel.ResourceID, kernel.EntityID) {
	if ws == nil || ws.ActiveActorID == 0 || intr.Amount <= 0 {
		return 0, "", 0
	}
	ccy := intr.Resource
	if ccy == "" {
		ccy = ws.ReserveCurrency()
	}
	target := intr.TargetID
	if target == 0 {
		if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
			if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
				if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
					if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okC {
						target = cc.HouseholdPoolID
					}
				}
			}
		}
	}
	switch intr.StoryletID {
	case modern.StoryletNPCKinBailout:
		switch choiceID {
		case "send_bailout":
			return intr.Amount, ccy, target
		case "offer_partial":
			return max(kernel.Amount(100), intr.Amount/2), ccy, target
		}
	case modern.StoryletNPCVentureInvite:
		if choiceID == "coinvest_full" {
			return intr.Amount, ccy, target
		}
	case modern.StoryletNPCReconciliation:
		if choiceID == "host_dinner" {
			return intr.Amount, ccy, target
		}
	}
	return 0, "", 0
}

func (e *Engine) resolveNPCBidirectionalStoryletChoice(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	adjustRel := func(delta float64) {
		if intr.TargetID == 0 {
			return
		}
		for _, kind := range []string{kernel.RelSibling, kernel.RelParent, kernel.RelChild, kernel.RelFriend, kernel.RelColleague, kernel.RelCousin} {
			for _, rid := range ws.Graph.FindBetween(actor.ID, intr.TargetID, kind) {
				if r := ws.Graph.Get(rid); r != nil {
					r.Strength = kernel.Clamp(r.Strength+delta, 0, 100)
				}
			}
		}
	}
	ccy := intr.Resource
	if ccy == "" {
		ccy = ws.ReserveCurrency()
	}
	poolID := intr.TargetID
	if poolID == 0 {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
				if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okC {
					poolID = cc.HouseholdPoolID
				}
			}
		}
	}

	switch intr.StoryletID {
	case modern.StoryletNPCKinBailout:
		switch choiceID {
		case "send_bailout":
			if intr.Amount > 0 && poolID != 0 {
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, poolID, ccy, ccy, intr.Amount, 1_000_000_000, "social:npc_kin_bailout")
			}
			adjustRel(14)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+3, -100, 100)
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.npc_kin_bailout_sent", map[string]kernel.ParamValue{
				"Relative": kernel.EntityParam(intr.TargetID),
				"Amount":   kernel.MoneyValParam(intr.Amount, ccy),
			}), nil)
		case "offer_partial":
			half := max(kernel.Amount(100), intr.Amount/2)
			if half > 0 && poolID != 0 {
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, poolID, ccy, ccy, half, 1_000_000_000, "social:npc_kin_bailout_partial")
			}
			adjustRel(7)
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.npc_kin_bailout_sent", map[string]kernel.ParamValue{
				"Relative": kernel.EntityParam(intr.TargetID),
				"Amount":   kernel.MoneyValParam(half, ccy),
			}), nil)
		default:
			adjustRel(-5)
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.npc_kin_bailout_declined", map[string]kernel.ParamValue{
				"Relative": kernel.EntityParam(intr.TargetID),
			}), nil)
		}

	case modern.StoryletNPCVentureInvite:
		switch choiceID {
		case "coinvest_full":
			if intr.Amount > 0 && poolID != 0 {
				if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, poolID, ccy, ccy, intr.Amount, 1_000_000_000, "social:npc_venture_coinvest"); err == nil {
					rng := kernel.SplitRNG(ws.Seed, "npc_venture_outcome", intr.TargetID, ws.Clock.Tick)
					if rng.Float64() < 0.45 {
						payout, _ := kernel.MulDiv(intr.Amount, 185, 100)
						if capPool := modern.FindCapitalMarketsPoolID(ws); capPool != 0 {
							_ = ws.Ledger.Transfer(ws.Clock.Tick, capPool, actor.ID, ccy, payout, "social:npc_venture_return", true)
						}
						adjustRel(10)
						actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+4, -100, 100)
						ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.npc_venture_won", map[string]kernel.ParamValue{
							"Contact": kernel.EntityParam(intr.TargetID),
							"Amount":  kernel.MoneyValParam(payout, ccy),
						}), nil)
					} else {
						adjustRel(3)
						ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.npc_venture_backed", map[string]kernel.ParamValue{
							"Contact": kernel.EntityParam(intr.TargetID),
							"Amount":  kernel.MoneyValParam(intr.Amount, ccy),
						}), nil)
					}
				}
			}
		case "advise_only":
			adjustRel(6)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+2, -100, 100)
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.npc_venture_advised", map[string]kernel.ParamValue{
				"Contact": kernel.EntityParam(intr.TargetID),
			}), nil)
		default:
			adjustRel(-2)
		}

	case modern.StoryletNPCReconciliation:
		switch choiceID {
		case "host_dinner":
			if intr.Amount > 0 && poolID != 0 {
				if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
					if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
						if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okC && cc.HouseholdPoolID != 0 {
							_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, ccy, ccy, intr.Amount, 1_000_000_000, "social:npc_reconcile_dinner")
						}
					}
				}
			}
			adjustRel(20)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-6, 0, 100)
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.npc_reconciled", map[string]kernel.ParamValue{
				"Contact": kernel.EntityParam(intr.TargetID),
			}), nil)
		case "meet_coffee":
			adjustRel(12)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3, 0, 100)
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.npc_reconciled", map[string]kernel.ParamValue{
				"Contact": kernel.EntityParam(intr.TargetID),
			}), nil)
		default:
			adjustRel(-4)
		}
	}
}
