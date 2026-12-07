package household

import (
	"math"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func (s *System) v122ExpandedRelationshipBW(ws *kernel.WorldState, pid kernel.EntityID, pc modern.PersonComponent) int {
	extraBW := 0
	if aff := modern.FindActiveAffairEdge(ws, pid); aff != nil {
		isSpouseOrCohab := false
		for _, e := range ws.Graph.Outgoing(pid, kernel.RelSpouse) {
			st := modern.RelationStage(e)
			if st != modern.StageDivorced && st != modern.StageWidowed {
				isSpouseOrCohab = true
				break
			}
		}
		if !isSpouseOrCohab {
			for _, e := range ws.Graph.Outgoing(pid, kernel.RelPartner) {
				st := modern.RelationStage(e)
				if st == modern.StageCohabiting || st == modern.StageCohabitingCommon {
					isSpouseOrCohab = true
					break
				}
			}
		}
		if isSpouseOrCohab {
			extraBW += 12
		} else {
			extraBW += 10
		}
	}

	committed := modern.CountCommittedPartners(ws, pid)
	if committed > 1 {
		extraBW += (committed - 1) * 8
	}

	hasOpen := false
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
		for _, e := range ws.Graph.Outgoing(pid, kind) {
			if modern.RelationMode(e) == modern.RelModeOpen {
				hasOpen = true
				break
			}
		}
	}
	if hasOpen && modern.CountActiveFlings(ws, pid) > 0 {
		extraBW += 4
	}

	if pc.PregnancyMonthsLeft > 0 {
		pregBW, _ := modern.PregnancyTrimesterLoad(pc.PregnancyMonthsLeft, pc.PregnancyFetusCount > 1)
		extraBW += pregBW
	}
	return extraBW
}

func (s *System) v122ExpandedRelationshipStress(ws *kernel.WorldState, pc modern.PersonComponent, pid kernel.EntityID, cc modern.CountryComponent, hasGeo bool) float64 {
	offset := 0.0
	if modern.HasActiveAffairEdge(ws, pid) {
		if modern.HasTrait(pc.Traits, modern.TraitLoyal) || modern.HasTrait(pc.Traits, modern.TraitEmpathetic) {
			offset += 6.5
		} else {
			offset += 4.5
		}
	}
	if pc.PregnancyMonthsLeft > 0 {
		_, pregStress := modern.PregnancyTrimesterLoad(pc.PregnancyMonthsLeft, pc.PregnancyFetusCount > 1)
		offset += pregStress
	}
	band := 4
	if hasGeo && cc.ISO3 != "" {
		band = modern.SocialAcceptanceBandForISO(cc.ISO3)
	}
	isOpenOrPoly := false
	isNonMaritalCohab := false
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
		for _, e := range ws.Graph.Outgoing(pid, kind) {
			m := modern.RelationMode(e)
			if m == modern.RelModeOpen || m == modern.RelModePolyPrimary || m == modern.RelModePolyPartner {
				isOpenOrPoly = true
			}
			if modern.RelationStage(e) == modern.StageCohabitingCommon {
				isNonMaritalCohab = true
			}
		}
	}
	if isOpenOrPoly {
		switch band {
		case 1, 2:
			offset += 0.45
		case 3:
			offset += 0.35
		case 4:
			offset += 0.10
		}
	} else if isNonMaritalCohab && band <= 2 {
		offset += 0.35
	}
	return offset
}

func (s *System) applyActorV122ExpandedUpkeep(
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
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	if scaledWage <= 0 {
		return
	}
	if modern.HasActiveAffairEdge(ws, ent.ID) {
		if fee, err := kernel.MulDiv(scaledWage, 6, 100); err == nil && fee > 0 {
			_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, fee, depth, "social:affair_cover")
		}
	}
	committed := modern.CountCommittedPartners(ws, ent.ID)
	if committed > 1 {
		if fee, err := kernel.MulDiv(scaledWage, int64(committed-1)*4, 100); err == nil && fee > 0 {
			_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, fee, depth, "social:poly_upkeep")
		}
	}
	if pc.ContraceptionStance == modern.ContraceptionBarrierPill {
		if fee, err := kernel.MulDiv(scaledWage, 1, 100); err == nil && fee > 0 {
			hp := modern.HealthProfileForISO(cc.ISO3, cc.Region, cc.GDPPerCapitaUSD, cc.LifeExpectancy)
			switch hp.Regime {
			case modern.HealthRegimeUTF:
				fee = 0
			case modern.HealthRegimeUSI:
				fee = kernel.Amount(math.Round(float64(fee) * 0.5))
			}
			if fee > 0 {
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, fee, depth, "health:contraception")
			}
		}
	}
}
