package crime

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (*System) onSecretExposed(ctx *kernel.TickContext, ev kernel.Event) error {
	p, ok := ev.Payload.(modern.SecretExposedPayload)
	if !ok || ctx == nil || ctx.State == nil || p.SubjectID == 0 {
		return nil
	}
	if p.Kind != modern.SecretKindBribery && p.Kind != modern.SecretKindInformantIdentity {
		return nil
	}
	ws := ctx.State
	ent := ws.Entities.Get(p.SubjectID)
	if ent == nil || !ent.Alive || ent.Kind != kernel.KindPerson {
		return nil
	}
	syn, okS, _ := kernel.GetComponent[modern.SyndicateProfileComponent](ent, ctx.Components, modern.CompSyndicate)
	if !okS {
		return nil
	}
	syn.Investigation.WiretapEvidence = kernel.Clamp(syn.Investigation.WiretapEvidence+25, 0, 100)
	syn.Investigation.PredicateCount++
	if p.Kind == modern.SecretKindBribery {
		syn.Bribes = nil
		var drop []kernel.RelationID
		for _, edge := range ws.Graph.Outgoing(ent.ID, kernel.RelCorruptOfficial) {
			drop = append(drop, edge.ID)
		}
		for _, rid := range drop {
			ws.Graph.Remove(rid)
		}
	}
	return kernel.SetComponent(ent, ctx.Components, modern.CompSyndicate, syn)
}
