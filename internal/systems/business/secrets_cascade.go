package business

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (*System) onTradeSecretStolen(ctx *kernel.TickContext, ev kernel.Event) error {
	p, ok := ev.Payload.(modern.TradeSecretStolenPayload)
	if !ok || ctx == nil || ctx.State == nil {
		return nil
	}
	ws := ctx.State
	if p.ThiefBusinessID != 0 {
		if tEnt := ws.Entities.Get(p.ThiefBusinessID); tEnt != nil && tEnt.Alive {
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](tEnt, ctx.Components, modern.CompFirm); okF {
				delta := p.ProductivityDelta
				if delta <= 0 {
					delta = 0.18
				}
				fc.Productivity = kernel.Clamp(fc.Productivity+delta, 0.25, 3.0)
				_ = kernel.SetComponent(tEnt, ctx.Components, modern.CompFirm, fc)
			}
		}
	}
	if p.VictimFirmID != 0 {
		if vEnt := ws.Entities.Get(p.VictimFirmID); vEnt != nil && vEnt.Alive {
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](vEnt, ctx.Components, modern.CompFirm); okF {
				fc.MarketShare = kernel.Clamp(fc.MarketShare*0.88, 0.01, 1.0)
				_ = kernel.SetComponent(vEnt, ctx.Components, modern.CompFirm, fc)
			}
		}
	}
	return nil
}

func (*System) onSecretExposed(ctx *kernel.TickContext, ev kernel.Event) error {
	p, ok := ev.Payload.(modern.SecretExposedPayload)
	if !ok || ctx == nil || ctx.State == nil {
		return nil
	}
	if p.Kind != modern.SecretKindAccountingFraud && p.Kind != modern.SecretKindTradeSecretTheft {
		return nil
	}
	ws := ctx.State
	applyHit := func(id kernel.EntityID) {
		if id == 0 {
			return
		}
		bEnt := ws.Entities.Get(id)
		if bEnt == nil || !bEnt.Alive || (bEnt.Kind != kernel.KindBusiness && bEnt.Kind != kernel.KindFirm) {
			return
		}
		fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, ctx.Components, modern.CompFirm)
		if !okF {
			return
		}
		press := 35.0
		shareKeep := 0.80
		if p.Preemptive {
			press = 20.0
			shareKeep = 0.90
		}
		fc.BoardPressure = kernel.Clamp(fc.BoardPressure+press, 0, 100)
		fc.MarketShare = kernel.Clamp(fc.MarketShare*shareKeep, 0.01, 1.0)
		_ = kernel.SetComponent(bEnt, ctx.Components, modern.CompFirm, fc)
	}
	applyHit(p.RelatedEntityID)
	applyHit(p.SubjectID)
	if p.SubjectID != 0 {
		for _, edge := range ws.Graph.Outgoing(p.SubjectID, kernel.RelOwns) {
			if edge.To != p.RelatedEntityID {
				applyHit(edge.To)
			}
		}
	}
	return nil
}
