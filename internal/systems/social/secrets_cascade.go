package social

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (*System) onSecretExposed(ctx *kernel.TickContext, ev kernel.Event) error {
	p, ok := ev.Payload.(modern.SecretExposedPayload)
	if !ok || ctx == nil || ctx.State == nil || p.SubjectID == 0 {
		return nil
	}
	ws := ctx.State
	ent := ws.Entities.Get(p.SubjectID)
	if ent == nil || !ent.Alive || ent.Kind != kernel.KindPerson {
		return nil
	}
	now := ws.Clock.Tick

	switch p.Kind {
	case modern.SecretKindHiddenAffair:
		drop := 35.0 + (p.Severity/100.0)*20.0
		if p.Preemptive {
			drop = 22.0
		}
		for _, rk := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
			for _, edge := range ws.Graph.Outgoing(ent.ID, rk) {
				if edge.To == p.RelatedEntityID {
					continue
				}
				if edge.Meta == nil {
					edge.Meta = make(map[string]float64)
				}
				edge.Strength = kernel.Clamp(edge.Strength-drop, 0, 100)
				edge.Meta[modern.MetaStrain] = kernel.Clamp(edge.Meta[modern.MetaStrain]+40, 0, 100)
				edge.Meta[modern.MetaTrustCap] = 65
				edge.Meta[modern.MetaBetrayalScarUntil] = float64(now + 24)
				if edge.Strength < 20 {
					modern.SetRelationStage(edge, modern.StageSeparated, now)
				}
			}
		}

	case modern.SecretKindHiddenPaternity:
		for _, rk := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
			for _, edge := range ws.Graph.Outgoing(ent.ID, rk) {
				if edge.Meta == nil {
					edge.Meta = make(map[string]float64)
				}
				edge.Strength = kernel.Clamp(edge.Strength-45, 0, 100)
				edge.Meta[modern.MetaStrain] = kernel.Clamp(edge.Meta[modern.MetaStrain]+50, 0, 100)
			}
		}
		if p.RelatedEntityID != 0 && len(ws.Graph.FindBetween(ent.ID, p.RelatedEntityID, kernel.RelChild)) == 0 {
			ws.Graph.Add(kernel.Relation{From: ent.ID, To: p.RelatedEntityID, Kind: kernel.RelChild, Strength: 40, CreatedAt: now})
		}

	case modern.SecretKindUndisclosedAddiction:
		drop := 15.0 + (p.Severity/100.0)*10.0
		if p.Preemptive {
			drop = 8.0
		}
		for _, rk := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelParent} {
			for _, edge := range ws.Graph.Outgoing(ent.ID, rk) {
				edge.Strength = kernel.Clamp(edge.Strength-drop, 0, 100)
			}
		}
		ent.BaseStats["core:stat:reputation"] = kernel.Clamp(ent.BaseStats["core:stat:reputation"]-10, -100, 100)

	default:
		if p.Severity >= 70 && (p.Category == modern.SecretCatCriminal || p.Category == modern.SecretCatCivic) {
			repDrop := 20.0 + (p.Severity-70.0)*0.5
			if p.Preemptive {
				repDrop *= 0.55
			}
			ent.BaseStats["core:stat:reputation"] = kernel.Clamp(ent.BaseStats["core:stat:reputation"]-repDrop, -100, 100)
			for _, rk := range []string{kernel.RelFriend, kernel.RelColleague, kernel.RelMentor} {
				for _, edge := range ws.Graph.Outgoing(ent.ID, rk) {
					edge.Strength = kernel.Clamp(edge.Strength-15, 0, 100)
				}
			}
		}
	}
	return nil
}
