package household

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func congregationBufferIfFit(pc *modern.PersonComponent, usedBW int) (congBW int, mainDrain, atten float64) {
	if pc.AgeYears < 18 || pc.ChronicBurnout {
		return 0, 0, 0
	}
	bw, main, att := modern.CongregationStressBuffer(modern.ReligionID(pc.ReligionID), modern.ReligiosityLevel(pc.Religiosity))
	if bw <= 0 || usedBW+bw > pc.BandwidthCap {
		return 0, 0, 0
	}
	return bw, main, att
}

func (s *System) payCongregationUpkeep(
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
	if modern.ReligiosityLevel(pc.Religiosity) != modern.ReligiosityDevout ||
		pc.ReligionID == "" || pc.ReligionID == string(modern.ReligionUnaffiliated) ||
		pc.LifestyleTier == modern.LifestyleFrugal || pc.UnemployedMonths > 0 {
		return
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	if scaledWage <= 0 {
		return
	}
	if fee, err := kernel.MulDiv(scaledWage, 150, 10_000); err == nil && fee > 0 {
		_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, fee, depth, "social:congregation_upkeep")
	}
}

func (s *System) v131IdentitySocialStress(
	ws *kernel.WorldState,
	ctx *kernel.TickContext,
	pid kernel.EntityID,
	pc *modern.PersonComponent,
	cc *modern.CountryComponent,
	hasGeo bool,
) float64 {
	if !hasGeo || cc == nil || cc.ISO3 == "" || pc.AgeYears < 18 {
		return 0
	}
	hasSameSexPartner := false
	discreetMode := true
	check := func(e *kernel.Relation) bool {
		st := modern.RelationStage(e)
		if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp {
			return true
		}
		other := ws.Entities.Get(e.OtherEnd(pid))
		if other == nil || !other.Alive {
			return true
		}
		if opc, ok, _ := kernel.BorrowComponent[modern.PersonComponent](other, ctx.Components, modern.CompPerson); ok {
			if modern.IsSameSexCouple(*pc, *opc) {
				hasSameSexPartner = true
				if !modern.HasRelationTag(e, "discreet_mode") {
					discreetMode = false
				}
			}
		}
		return true
	}
	ws.Graph.ForEachOutgoing(pid, kernel.RelSpouse, check)
	ws.Graph.ForEachOutgoing(pid, kernel.RelCivilPartner, check)
	ws.Graph.ForEachOutgoing(pid, kernel.RelPartner, check)
	transitioned := pc.TransitionState != "" && pc.TransitionState != modern.TransitionNone
	if !hasSameSexPartner && !transitioned {
		return 0
	}
	cityDefID := ""
	if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
		cityDefID = cEnt.DefID
	}
	return modern.IdentitySocialStressDelta(cc.ISO3, cityDefID, hasSameSexPartner, discreetMode, transitioned)
}

func v131BereavementCushionMult(pc modern.PersonComponent) float64 {
	if pc.ReligionID == "" || pc.ReligionID == string(modern.ReligionUnaffiliated) {
		return 1.0
	}
	switch modern.ReligiosityLevel(pc.Religiosity) {
	case modern.ReligiosityDevout:
		return 0.80
	case modern.ReligiosityObservant:
		return 0.88
	default:
		return 1.0
	}
}
