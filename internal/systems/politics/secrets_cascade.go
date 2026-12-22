package politics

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
	if ent != nil && ent.Alive && ent.Kind == kernel.KindPerson {
		if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson); okP &&
			pc.CivicOffice != nil && (pc.CivicOffice.Rung >= 1 || pc.CivicOffice.CampaignActive) {
			heatMult := 0.65
			swing := 0.45 + (p.Severity/100.0)*0.50
			if p.Preemptive {
				heatMult = 0.35
				swing *= 0.55
			}
			pc.CivicOffice.ScandalHeat = kernel.Clamp(pc.CivicOffice.ScandalHeat+p.Severity*heatMult, 0, 100)
			pc.CivicOffice.ApprovalRating = kernel.Clamp(pc.CivicOffice.ApprovalRating-p.Severity*0.35*(heatMult/0.65), 0, 100)
			pc.CivicOffice.CampaignBoostLogOdds -= swing
			if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
				if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okC {
					cc.LobbyInfluence *= 0.5
					cc.RecentScandalCount++
					_ = kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc)
				}
			}
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc)
			if pc.CivicOffice.Rung >= 1 && pc.CivicOffice.ScandalHeat >= 55 && ent.ID == ws.ActiveActorID {
				civicTrack := modern.CivicTrackCPRES
				if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
					if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okC && cc.CivicTrack != "" {
						civicTrack = cc.CivicTrack
					}
				}
				survive := kernel.Clamp(0.65-pc.CivicOffice.ScandalHeat*0.005, 0.15, 0.85)
				ws.PendingInterrupts = append(ws.PendingInterrupts, modern.BuildPoliticalScandalInterrupt(ws.Clock.Tick, civicTrack, survive, "$15,000"))
			}
		}
	}

	// If subject is a rival NPC exposed while player has an active campaign, grant +0.35 campaign boost.
	if ws.ActiveActorID != 0 && p.SubjectID != ws.ActiveActorID {
		if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil && actor.Alive {
			if apc, okA, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okA &&
				apc.CivicOffice != nil && apc.CivicOffice.CampaignActive {
				apc.CivicOffice.CampaignBoostLogOdds += 0.35
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, apc)
			}
		}
	}
	return nil
}
