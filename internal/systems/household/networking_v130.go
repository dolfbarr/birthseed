package household

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func hasLivingPartnerForCircles(ws *kernel.WorldState, pid kernel.EntityID) bool {
	found := false
	check := func(e *kernel.Relation) bool {
		st := modern.RelationStage(e)
		if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp {
			return true
		}
		if other := ws.Entities.Get(e.OtherEnd(pid)); other != nil && other.Alive {
			found = true
			return false
		}
		return true
	}
	ws.Graph.ForEachOutgoing(pid, kernel.RelSpouse, check)
	if found {
		return true
	}
	ws.Graph.ForEachOutgoing(pid, kernel.RelCivilPartner, check)
	if found {
		return true
	}
	ws.Graph.ForEachOutgoing(pid, kernel.RelPartner, check)
	return found
}

func (s *System) v130SocialCirclesAndApprenticeBW(ws *kernel.WorldState, pid kernel.EntityID, pc *modern.PersonComponent, soc *modern.SocialProfileComponent, hasSoc bool) int {
	bw := 0
	if hasSoc && soc != nil && soc.Apprenticeship != nil && soc.Apprenticeship.MonthsRemaining > 0 && soc.Apprenticeship.BandwidthCost > 0 {
		bw += soc.Apprenticeship.BandwidthCost
	}
	if pc.AgeYears >= 18 {
		hasPartner := hasLivingPartnerForCircles(ws, pid)
		var socVal modern.SocialProfileComponent
		if hasSoc && soc != nil {
			socVal = *soc
		}
		circleBW, vipBW, _ := modern.ComputeSocialCirclesBW(socVal, pc.AgeYears, hasPartner)
		bw += circleBW + vipBW
	}
	return bw
}

func (s *System) v130RivalStress(ws *kernel.WorldState, pid kernel.EntityID) float64 {
	stress := 0.0
	ws.Graph.ForEachOutgoing(pid, kernel.RelRival, func(e *kernel.Relation) bool {
		other := ws.Entities.Get(e.OtherEnd(pid))
		if other == nil || !other.Alive {
			return true
		}
		if modern.RelationStage(e) == "reconciled" {
			return true
		}
		stress += 0.5
		if stress >= 1.5 {
			stress = 1.5
			return false
		}
		return true
	})
	return stress
}

func (s *System) payHighCircleUpkeep(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
	depth kernel.Amount,
) {
	ws := ctx.State
	if ent.ID != ws.ActiveActorID || cc.HouseholdPoolID == 0 || pc.AgeYears < 18 {
		return
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](ent, ctx.Components, modern.CompSocial)
	hasPartner := hasLivingPartnerForCircles(ws, ent.ID)
	prios := modern.NormalizeCirclePriorities(soc.CirclePriorities, hasPartner)
	highCount := 0
	for _, c := range modern.AllCircles {
		if prios[c] == modern.PrioHigh {
			highCount++
		}
	}
	_, _, vipCount := modern.ComputeSocialCirclesBW(soc, pc.AgeYears, hasPartner)
	if highCount == 0 && vipCount == 0 {
		return
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	if scaledWage <= 0 {
		return
	}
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
	if fee, err := kernel.MulDiv(scaledWage, pct, 100); err == nil && fee > 0 {
		_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, fee, depth, "social:circle_upkeep")
	}
}
