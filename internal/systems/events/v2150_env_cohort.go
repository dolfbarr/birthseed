package events

import (
	"fmt"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// tickV2150EnvironmentalAndCohortEvents handles:
// 1) World Bank WDI PM2.5 seasonal haze & power-outage load-shedding episodes (mitigated by water_air_filtration & solar_backup),
// 2) Deterministic 3-peer Offline Cohort Check-ins at Ages 18, 35, and 60.
func tickV2150EnvironmentalAndCohortEvents(ctx *kernel.TickContext, actor *kernel.Entity, pc *modern.PersonComponent) bool {
	ws := ctx.State
	if ws == nil || actor == nil || !actor.Alive || pc == nil {
		return false
	}
	changed := false

	// 1. Deterministic Offline Cohort Peer check-in chronicles at Ages 18, 35, and 60.
	for _, milestoneAge := range []int{18, 35, 60} {
		if pc.AgeYears == milestoneAge && !slices.Contains(pc.CohortPeerCheckinAgesSeen, milestoneAge) {
			pc.CohortPeerCheckinAgesSeen = append(pc.CohortPeerCheckinAgesSeen, milestoneAge)
			changed = true
			peers := modern.GenerateCohortPeers(ws.Seed, actor.ID, milestoneAge, "en")
			if len(peers) >= 3 {
				peerParam := func(p modern.CohortPeerSummary) kernel.ParamValue {
					return kernel.RefParam(kernel.NewTextRef("modern.cohort_peer.entry", map[string]kernel.ParamValue{
						"Name":    kernel.RefParam(kernel.NewTextRef(p.NameKey, nil)),
						"Country": kernel.RefParam(kernel.NewTextRef(p.CountryKey, nil)),
					}))
				}
				ctx.RecordChronicle("world", kernel.NewTextRef("modern.chron.cohort_peers_checkin", map[string]kernel.ParamValue{
					"Age":   kernel.IntParam(int64(milestoneAge)),
					"Peer1": peerParam(peers[0]),
					"Peer2": peerParam(peers[1]),
					"Peer3": peerParam(peers[2]),
				}), nil)
			}
			break
		}
	}

	// 2. Quarterly WDI PM2.5 Haze & Power Outage load-shedding episodes for active protagonist's city.
	if ws.Clock.Tick > 0 && ws.Clock.Tick%3 == 0 && pc.ResidenceCityID != 0 {
		cityEnt := ws.Entities.Get(pc.ResidenceCityID)
		if cityEnt == nil {
			return changed
		}
		ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
		if !okCi {
			return changed
		}
		hasSolar := false
		hasFilter := false
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			if it := ws.Entities.Get(edge.To); it != nil && it.Alive && it.Kind == kernel.KindItem {
				if ic, okIC, _ := kernel.BorrowComponent[modern.ItemComponent](it, ctx.Components, modern.CompItem); okIC && ic.IsActivePaid() {
					if ic.DefID == "solar_backup" {
						hasSolar = true
					}
					if ic.DefID == "water_air_filtration" {
						hasFilter = true
					}
				}
			}
		}

		// A. Seasonal PM2.5 haze spike in high-PM2.5 cities (World Bank WDI EN.ATM.PM25.MC.M3).
		if ci.PM25AnnualUgM3 >= 35.0 && ws.StoryletCooldowns["env_pm25_haze"] <= ws.Clock.Tick {
			rng := kernel.SplitRNG(ws.Seed, "env_pm25_haze", actor.ID, ws.Clock.Tick)
			if rng.Float64() < 0.22 {
				ws.StoryletCooldowns["env_pm25_haze"] = ws.Clock.Tick + 12
				hpLoss := 1.8
				if hasFilter {
					hpLoss = 0.4
				}
				actor.BaseStats[statHealth] = kernel.Clamp(actor.BaseStats[statHealth]-hpLoss, 5, 100)
				ctx.RecordChronicle("world", kernel.NewTextRef("modern.chron.pm25_haze_episode", map[string]kernel.ParamValue{
					"City": kernel.EntityParam(pc.ResidenceCityID),
					"PM25": kernel.StrParam(fmt.Sprintf("%.0f", ci.PM25AnnualUgM3)),
				}), nil)
			}
		}

		// B. Grid Power Outages / Load-Shedding (mitigated by solar_backup).
		if pen := modern.PowerOutageProductivityPenalty(ci, hasSolar); pen > 0 && ws.StoryletCooldowns["env_power_outage"] <= ws.Clock.Tick {
			rng := kernel.SplitRNG(ws.Seed, "env_power_outage", actor.ID, ws.Clock.Tick)
			if rng.Float64() < 0.25 {
				ws.StoryletCooldowns["env_power_outage"] = ws.Clock.Tick + 9
				actor.BaseStats[statStress] = kernel.Clamp(actor.BaseStats[statStress]+2.0, 0, 100)
				ctx.RecordChronicle("world", kernel.NewTextRef("modern.chron.power_outage_wave", map[string]kernel.ParamValue{
					"City": kernel.EntityParam(pc.ResidenceCityID),
				}), nil)
			}
		}
	}

	return changed
}
