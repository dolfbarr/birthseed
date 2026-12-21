package events

import (
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// capturePassiveMemoryAnchors deterministically records pivotal lifecycle anchors onto pc
// without touching ws.RNG (preserving 100% determinism and zero golden-frame RNG drift).
func capturePassiveMemoryAnchors(ws *kernel.WorldState, reg *kernel.ComponentRegistry, actor *kernel.Entity, pc *modern.PersonComponent) bool {
	if ws == nil || actor == nil || pc == nil {
		return false
	}
	before := len(pc.MemoryAnchors)
	curTick := ws.Clock.Tick

	if pc.AgeYears >= 8 && pc.BirthCityID != 0 {
		modern.RecordMemoryAnchor(pc, modern.MemoryAnchor{
			ID:       "anchor:childhood:hometown",
			Kind:     modern.AnchorKindChildhood,
			Tick:     curTick,
			AgeYears: pc.AgeYears,
			CityID:   pc.BirthCityID,
			Tag:      "hometown",
			Weight:   7,
		})
	}
	if pc.EnrolledDegree != "" || len(pc.Degrees) > 0 || len(pc.EarnedDegrees) > 0 {
		modern.RecordMemoryAnchor(pc, modern.MemoryAnchor{
			ID:       "anchor:university:alma_mater",
			Kind:     modern.AnchorKindUniversity,
			Tick:     curTick,
			AgeYears: pc.AgeYears,
			CityID:   pc.ResidenceCityID,
			Tag:      pc.EnrolledMajor,
			Weight:   7,
		})
	}
	if pc.BirthCityID != 0 && pc.ResidenceCityID != 0 && pc.ResidenceCityID != pc.BirthCityID {
		modern.RecordMemoryAnchor(pc, modern.MemoryAnchor{
			ID:       fmt.Sprintf("anchor:migration:%d", pc.ResidenceCityID),
			Kind:     modern.AnchorKindMigration,
			Tick:     curTick,
			AgeYears: pc.AgeYears,
			CityID:   pc.ResidenceCityID,
			Tag:      "relocated",
			Weight:   8,
		})
	}
	if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, reg, modern.CompCareer); okC && car.EmployerID != 0 {
		modern.RecordMemoryAnchor(pc, modern.MemoryAnchor{
			ID:       "anchor:career:first_post",
			Kind:     modern.AnchorKindCareer,
			Tick:     curTick,
			AgeYears: pc.AgeYears,
			TargetID: car.EmployerID,
			CityID:   pc.ResidenceCityID,
			Tag:      car.CareerDefID,
			Weight:   7,
		})
	}
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelMentor) {
		if mEnt := ws.Entities.Get(edge.OtherEnd(actor.ID)); mEnt != nil {
			modern.RecordMemoryAnchor(pc, modern.MemoryAnchor{
				ID:       fmt.Sprintf("anchor:mentor:%d", mEnt.ID),
				Kind:     modern.AnchorKindMentor,
				Tick:     curTick,
				AgeYears: pc.AgeYears,
				TargetID: mEnt.ID,
				CityID:   pc.ResidenceCityID,
				Tag:      "mentor",
				Weight:   8,
			})
			break
		}
	}
	for _, rk := range []string{kernel.RelSpouse, kernel.RelChild} {
		if edges := ws.Graph.Outgoing(actor.ID, rk); len(edges) > 0 {
			other := edges[0].OtherEnd(actor.ID)
			modern.RecordMemoryAnchor(pc, modern.MemoryAnchor{
				ID:       fmt.Sprintf("anchor:family:%s:%d", rk, other),
				Kind:     modern.AnchorKindFamily,
				Tick:     curTick,
				AgeYears: pc.AgeYears,
				TargetID: other,
				CityID:   pc.ResidenceCityID,
				Tag:      rk,
				Weight:   9,
			})
			break
		}
	}
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if ent := ws.Entities.Get(edge.To); ent != nil && ent.Kind == kernel.KindBusiness {
			modern.RecordMemoryAnchor(pc, modern.MemoryAnchor{
				ID:       fmt.Sprintf("anchor:business:%d", ent.ID),
				Kind:     modern.AnchorKindBusiness,
				Tick:     curTick,
				AgeYears: pc.AgeYears,
				TargetID: ent.ID,
				CityID:   pc.ResidenceCityID,
				Tag:      "founder",
				Weight:   8,
			})
			break
		}
	}
	if cs, okCS, _ := kernel.GetComponent[modern.CreativeStudioComponent](actor, reg, modern.CompCreative); okCS && len(cs.Catalog) > 0 {
		modern.RecordMemoryAnchor(pc, modern.MemoryAnchor{
			ID:       "anchor:creative:" + cs.Catalog[0].ID,
			Kind:     modern.AnchorKindCreative,
			Tick:     curTick,
			AgeYears: pc.AgeYears,
			CityID:   pc.ResidenceCityID,
			Tag:      cs.Catalog[0].Medium,
			Weight:   8,
		})
	}
	if pc.BankruptcyCount > 0 || len(pc.CriminalRecord) > 0 {
		modern.RecordMemoryAnchor(pc, modern.MemoryAnchor{
			ID:       "anchor:crisis:hardship",
			Kind:     modern.AnchorKindCrisis,
			Tick:     curTick,
			AgeYears: pc.AgeYears,
			CityID:   pc.ResidenceCityID,
			Tag:      "hardship",
			Weight:   8,
		})
	}
	if pc.CivicOffice != nil && pc.CivicOffice.Rung > 0 {
		tag := pc.CivicOffice.Track
		if tag == "" {
			tag = "office"
		}
		modern.RecordMemoryAnchor(pc, modern.MemoryAnchor{
			ID:       "anchor:civic:" + tag,
			Kind:     modern.AnchorKindCivic,
			Tick:     curTick,
			AgeYears: pc.AgeYears,
			CityID:   pc.ResidenceCityID,
			Tag:      tag,
			Weight:   9,
		})
	}
	return len(pc.MemoryAnchors) != before
}

// consumeMatchedAnchor marks the qualifying mature MemoryAnchor as echoed and returns
// its safe live target ID (0 if the original NPC is deceased, preventing zombie dialogues).
func consumeMatchedAnchor(ws *kernel.WorldState, pc *modern.PersonComponent, st modern.StoryletDef) (kernel.EntityID, bool) {
	if st.RequireAnchorKind == "" || pc == nil || ws == nil {
		return 0, false
	}
	minYears := st.MinAnchorAgeYears
	if minYears <= 0 {
		minYears = 15
	}
	anc, ok := modern.FindMatureAnchor(*pc, st.RequireAnchorKind, ws.Clock.Tick, minYears)
	if !ok || anc == nil {
		return 0, false
	}
	modern.MarkMemoryAnchorEchoed(pc, anc.ID)
	var liveTarget kernel.EntityID
	if anc.TargetID != 0 {
		if ent := ws.Entities.Get(anc.TargetID); ent != nil && ent.Alive {
			liveTarget = anc.TargetID
		}
	}
	return liveTarget, true
}
