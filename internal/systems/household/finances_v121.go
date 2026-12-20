package household

import (
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (s *System) applyActorHouseholdFinanceUpkeep(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	city modern.CityComponent,
	cc modern.CountryComponent,
	upkeep kernel.Amount,
	depth kernel.Amount,
) error {
	ws := ctx.State
	if ent.ID != ws.ActiveActorID {
		return ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, upkeep, depth, "household:upkeep")
	}

	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](ent, ctx.Components, modern.CompSocial)
	mode := modern.NormalizeFinanceMode(soc.HouseholdFinanceMode)
	if mode == modern.FinanceModeSeparate {
		return ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, upkeep, depth, "household:upkeep")
	}

	partnerEnt, partnerRel, partnerPC := s.activeCohabitingOrSpousePartner(ws, ctx.Components, ent.ID)
	if partnerEnt == nil {
		return ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, upkeep, depth, "household:upkeep")
	}

	_, partnerCC, hasPGeo := s.personGeo(ctx, partnerPC.ResidenceCityID, partnerPC.ResidenceCountryID)
	partnerCcy := cc.Currency
	if hasPGeo && partnerCC.Currency != "" {
		partnerCcy = partnerCC.Currency
	}

	switch mode {
	case modern.FinanceModeProportional:
		actorInc := s.personMonthlyIncome(ws, ctx.Components, ent.ID)
		partInc := s.personMonthlyIncome(ws, ctx.Components, partnerEnt.ID)
		totInc := actorInc + partInc
		if totInc > 0 && partInc > 0 {
			frac := kernel.Clamp(float64(partInc)/float64(totInc), 0.15, 0.70)
			if contrib, err := kernel.MulDiv(upkeep, int64(math.Round(frac*1000)), 1000); err == nil && contrib > 0 {
				if partnerCcy != cc.Currency || ws.Ledger.Balance(partnerEnt.ID, partnerCcy) >= contrib {
					_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, partnerEnt.ID, ent.ID, cc.Currency, partnerCcy, contrib, depth, "household:proportional_split")
				}
			}
		}
		return ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, upkeep, depth, "household:upkeep")

	case modern.FinanceModeJointPool:
		bal := ws.Ledger.Balance(ent.ID, cc.Currency)
		if bal < upkeep {
			shortfall := upkeep - bal
			pBal := ws.Ledger.Balance(partnerEnt.ID, partnerCcy)
			if pBal > 0 {
				amt := shortfall
				if partnerCcy == cc.Currency {
					amt = minAmt(shortfall, pBal)
				}
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, partnerEnt.ID, ent.ID, cc.Currency, partnerCcy, amt, depth, "household:joint_pool")
			}
		}
		return ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, upkeep, depth, "household:upkeep")

	case modern.FinanceModePartnerSupported:
		supporterID := soc.FinanceSupporterID
		if supporterID == 0 || supporterID == ent.ID {
			errPay := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, upkeep, depth, "household:upkeep")
			if supporterID == ent.ID && partnerEnt != nil {
				frac := soc.DependentAllowanceFrac
				if frac <= 0 {
					frac = 0.10
				}
				if frac > 0.20 {
					frac = 0.20
				}
				actInc := s.personMonthlyIncome(ws, ctx.Components, ent.ID)
				scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
				maxAllow, _ := kernel.MulDiv(scaledWage, 50, 100)
				if actInc > 0 {
					if allow, aErr := kernel.MulDiv(actInc, int64(math.Round(frac*10_000)), 10_000); aErr == nil && allow > 0 {
						if maxAllow > 0 && allow > maxAllow {
							allow = maxAllow
						}
						if ws.Ledger.Balance(ent.ID, cc.Currency) > allow {
							_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, partnerEnt.ID, partnerCcy, cc.Currency, allow, depth, "household:dependent_allowance")
						}
					}
				}
			}
			return errPay
		}
		supEnt := ws.Entities.Get(supporterID)
		if supEnt == nil || !supEnt.Alive {
			return ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, upkeep, depth, "household:upkeep")
		}
		supPC, _, _ := kernel.GetComponent[modern.PersonComponent](supEnt, ctx.Components, modern.CompPerson)
		_, supCC, hasSupGeo := s.personGeo(ctx, supPC.ResidenceCityID, supPC.ResidenceCountryID)
		supCcy := cc.Currency
		if hasSupGeo && supCC.Currency != "" {
			supCcy = supCC.Currency
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, supporterID, cc.HouseholdPoolID, cc.Currency, supCcy, upkeep, depth, "household:partner_support"); err == nil {
			frac := soc.DependentAllowanceFrac
			if frac <= 0 {
				frac = 0.10
			}
			if frac > 0.20 {
				frac = 0.20
			}
			supInc := s.personMonthlyIncome(ws, ctx.Components, supporterID)
			scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
			maxAllow, _ := kernel.MulDiv(scaledWage, 50, 100)
			if supInc > 0 {
				if allow, aErr := kernel.MulDiv(supInc, int64(math.Round(frac*10_000)), 10_000); aErr == nil && allow > 0 {
					if maxAllow > 0 && allow > maxAllow {
						allow = maxAllow
					}
					if ws.Ledger.Balance(supporterID, supCcy) > allow {
						_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, supporterID, ent.ID, cc.Currency, supCcy, allow, depth, "household:dependent_allowance")
					}
				}
			}
			return nil
		}

		// Insolvency / shortfall guardrail: revert to Separate, bump Strain, open finances dispute!
		soc.HouseholdFinanceMode = modern.FinanceModeSeparate
		soc.FinanceSupporterID = 0
		soc.ActiveDisputes = modern.UpsertDispute(soc.ActiveDisputes, modern.DisputeState{
			ID:          fmt.Sprintf("disp_fin_%d_%d", supporterID, ws.Clock.Tick),
			PartnerID:   supporterID,
			Topic:       modern.DisputeTopicFinances,
			Severity:    1,
			CreatedTick: ws.Clock.Tick,
		})
		_ = kernel.SetComponent(ent, ctx.Components, modern.CompSocial, soc)
		if partnerRel != nil {
			if partnerRel.Meta == nil {
				partnerRel.Meta = make(map[string]float64)
			}
			partnerRel.Meta[modern.MetaStrain] = kernel.Clamp(partnerRel.Meta[modern.MetaStrain]+14.0, 0, 100)
		}
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.partner_support_shortfall", nil), nil)
		return ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, upkeep, depth, "household:upkeep")
	}

	return ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, upkeep, depth, "household:upkeep")
}

func (*System) activeCohabitingOrSpousePartner(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	pid kernel.EntityID,
) (*kernel.Entity, *kernel.Relation, modern.PersonComponent) {
	for _, edge := range ws.Graph.Outgoing(pid, kernel.RelSpouse) {
		rel := ws.Graph.Get(edge.ID)
		if rel == nil {
			continue
		}
		st := modern.RelationStage(rel)
		if st == modern.StageSeparated || st == modern.StageDivorced || st == modern.StageWidowed {
			continue
		}
		other := ws.Entities.Get(rel.OtherEnd(pid))
		if other == nil || !other.Alive {
			continue
		}
		pc, ok, _ := kernel.GetComponent[modern.PersonComponent](other, comps, modern.CompPerson)
		if ok {
			return other, rel, pc
		}
	}
	for _, edge := range ws.Graph.Outgoing(pid, kernel.RelPartner) {
		rel := ws.Graph.Get(edge.ID)
		if rel == nil {
			continue
		}
		st := modern.RelationStage(rel)
		if st != modern.StageCohabiting && !modern.HasRelationTag(rel, "cohabiting_home") && st != modern.StageEngaged {
			continue
		}
		other := ws.Entities.Get(rel.OtherEnd(pid))
		if other == nil || !other.Alive {
			continue
		}
		pc, ok, _ := kernel.GetComponent[modern.PersonComponent](other, comps, modern.CompPerson)
		if ok {
			return other, rel, pc
		}
	}
	return nil, nil, modern.PersonComponent{}
}

func (*System) personMonthlyIncome(ws *kernel.WorldState, comps *kernel.ComponentRegistry, pid kernel.EntityID) kernel.Amount {
	ent := ws.Entities.Get(pid)
	if ent == nil || !ent.Alive {
		return 0
	}
	if car, ok, _ := kernel.GetComponent[modern.CareerComponent](ent, comps, modern.CompCareer); ok && car.EmployerID != 0 && car.MonthlySalary > 0 {
		return car.MonthlySalary
	}
	return 0
}

func minAmt(a, b kernel.Amount) kernel.Amount {
	if a < b {
		return a
	}
	return b
}
