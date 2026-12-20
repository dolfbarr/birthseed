package markets

import (
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (s *System) onSecretExposed(ctx *kernel.TickContext, ev kernel.Event) error {
	p, ok := ev.Payload.(modern.SecretExposedPayload)
	if !ok || ctx == nil || ctx.State == nil || p.Category != modern.SecretCatFinancial {
		return nil
	}
	ws := ctx.State
	// Collect target public IPO market IDs (either direct RelatedEntityID KindMarket or owned IPO business).
	var targetMarkets []kernel.EntityID
	if p.RelatedEntityID != 0 {
		if relEnt := ws.Entities.Get(p.RelatedEntityID); relEnt != nil && relEnt.Alive {
			switch relEnt.Kind {
			case kernel.KindMarket:
				targetMarkets = append(targetMarkets, relEnt.ID)
			case kernel.KindBusiness, kernel.KindFirm:
				if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](relEnt, ctx.Components, modern.CompFirm); okF && fc.PublicMarketID != 0 {
					targetMarkets = append(targetMarkets, fc.PublicMarketID)
				}
			default:
			}
		}
	}
	if len(targetMarkets) == 0 && p.SubjectID != 0 {
		if subj := ws.Entities.Get(p.SubjectID); subj != nil && subj.Alive {
			switch subj.Kind {
			case kernel.KindBusiness, kernel.KindFirm:
				if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](subj, ctx.Components, modern.CompFirm); okF && fc.PublicMarketID != 0 {
					targetMarkets = append(targetMarkets, fc.PublicMarketID)
				}
			case kernel.KindPerson:
				for _, edge := range ws.Graph.Outgoing(subj.ID, kernel.RelOwns) {
					if bEnt := ws.Entities.Get(edge.To); bEnt != nil && bEnt.Alive && bEnt.Kind == kernel.KindBusiness {
						if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, ctx.Components, modern.CompFirm); okF && fc.PublicMarketID != 0 {
							targetMarkets = append(targetMarkets, fc.PublicMarketID)
						}
					}
				}
			default:
			}
		}
	}

	if len(targetMarkets) > 0 {
		dropFrac := 0.15 + (kernel.Clamp(p.Severity, 0, 100)/100.0)*0.23 // 15%..38%
		if p.Preemptive {
			dropFrac = 0.08 + (kernel.Clamp(p.Severity, 0, 100)/100.0)*0.12 // 8%..20%
		}
		keepBps := int64(math.Round((1.0 - dropFrac) * 10_000.0))
		for _, mid := range targetMarkets {
			mEnt := ws.Entities.Get(mid)
			if mEnt == nil || !mEnt.Alive {
				continue
			}
			mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket)
			if !okM || mc.Price <= 0 {
				continue
			}
			mc.PrevPrice = mc.Price
			if nextP, err := kernel.MulDiv(mc.Price, keepBps, 10_000); err == nil {
				mc.Price = maxAmount(nextP, minEquityPrice)
			}
			mc.History = append(mc.History, mc.Price)
			if len(mc.History) > 36 {
				mc.History = mc.History[len(mc.History)-36:]
			}
			_ = kernel.SetComponent(mEnt, ctx.Components, modern.CompMarket, mc)
			ctx.RecordChronicle("market", kernel.NewTextRef("modern.chron.secret_stock_crash", map[string]kernel.ParamValue{
				"Market": kernel.EntityParam(mid),
				"Drop":   kernel.FloatParam(math.Round(dropFrac * 100)),
			}), nil)
		}
		return nil
	}

	// Non-IPO accounting_fraud applies a mild -4%..-8% local sector market dip.
	if p.Kind == modern.SecretKindAccountingFraud && p.CountryISO3 != "" {
		dipFrac := 0.04 + (kernel.Clamp(p.Severity, 0, 100)/100.0)*0.04
		if p.Preemptive {
			dipFrac *= 0.55
		}
		keepBps := int64(math.Round((1.0 - dipFrac) * 10_000.0))
		for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
			mEnt := ws.Entities.Get(mid)
			if mEnt == nil || !mEnt.Alive {
				continue
			}
			mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket)
			if !okM || mc.IsCompanyListing || mc.Price <= 0 {
				continue
			}
			cEnt := ws.Entities.Get(mc.CountryID)
			if cEnt == nil {
				continue
			}
			if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okC && cc.ISO3 == p.CountryISO3 {
				mc.PrevPrice = mc.Price
				if nextP, err := kernel.MulDiv(mc.Price, keepBps, 10_000); err == nil {
					mc.Price = maxAmount(nextP, minEquityPrice)
				}
				mc.History = append(mc.History, mc.Price)
				if len(mc.History) > 36 {
					mc.History = mc.History[len(mc.History)-36:]
				}
				_ = kernel.SetComponent(mEnt, ctx.Components, modern.CompMarket, mc)
				break
			}
		}
	}
	return nil
}
