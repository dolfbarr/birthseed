package macro

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// tickGeopoliticsWithSafety runs quarterly deterministic diplomacy: data-driven bilateral sanctions imposition/escalation/lifting,
// cross-border asset freezes and SFC escrow release, evolving RelHistoricalScar memory, coalition-driven trade pacts,
// and non-graphic historical/regional kinetic wars (v1.4.0 + v2.15.0 E1/E5), gating kinetic wars under safety modes.
func tickGeopoliticsWithSafety(ctx *kernel.TickContext, suppressKineticWars bool) error {
	ws := ctx.State
	if ws.Clock.Tick <= 0 || !ws.Clock.IsQuarterBoundary(ws.Clock.Tick) {
		return nil
	}

	countryIDs := ws.Entities.ByKind(kernel.KindCountry)
	countries := make(map[kernel.EntityID]modern.CountryComponent, len(countryIDs))
	for _, cid := range countryIDs {
		ent := ws.Entities.Get(cid)
		if ent == nil || !ent.Alive {
			continue
		}
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, ctx.Components, modern.CompCountry); ok {
			countries[cid] = cc
		}
	}

	var capPoolID kernel.EntityID
	for _, pid := range ws.Entities.ByKind(kernel.KindPool) {
		if pEnt := ws.Entities.Get(pid); pEnt != nil && pEnt.DefID == "modern:pool:capital_markets" {
			capPoolID = pid
			break
		}
	}

	// 1. Data-driven bilateral sanctions imposition, escalation, and de-escalation (v2.15.0 E1).
	for _, fromID := range countryIDs {
		fromCC, okF := countries[fromID]
		if !okF || !modern.IsSanctionBlocInitiator(fromCC.ISO3) {
			continue
		}
		fromEnt := ws.Entities.Get(fromID)
		if fromEnt == nil || fromEnt.BaseStats[StatStability] < 55.0 {
			continue
		}
		for _, toID := range countryIDs {
			if fromID == toID {
				continue
			}
			toCC, okT := countries[toID]
			if !okT {
				continue
			}
			if !modern.CanInitiateSanctionsAgainst(fromCC.ISO3, toCC.ISO3, fromCC.RulingCoalition, fromEnt.BaseStats[StatStability]) {
				continue
			}
			toEnt := ws.Entities.Get(toID)
			if toEnt == nil {
				continue
			}
			toStab := toEnt.BaseStats[StatStability]
			existing := ws.Graph.FindBetween(fromID, toID, kernel.RelSanctions)
			var curEdge *kernel.Relation
			for _, rid := range existing {
				if e := ws.Graph.Edges[rid]; e != nil && e.From == fromID && e.To == toID {
					curEdge = e
					break
				}
			}

			pairKey := uint64(fromID)<<32 | uint64(toID)
			rng := kernel.SplitRNG(ws.Seed, "geopolitics", kernel.EntityID(pairKey), ws.Clock.Tick)

			// De-escalation & lifting when target stabilizes and SanctionRisk falls.
			if curEdge != nil {
				if toCC.SanctionRisk < 0.30 && toStab >= 60.0 {
					if curEdge.Strength <= 0.35 {
						ws.Graph.Remove(curEdge.ID)
						ctx.Bus.Emit(kernel.Event{
							Type:     modern.EventSanctionsLifted,
							Tick:     ws.Clock.Tick,
							Seq:      ws.NextEventSeq(),
							SourceID: fromID,
							Payload: modern.SanctionsLiftedPayload{
								FromCountryID: fromID,
								ToCountryID:   toID,
							},
						})
						unfreezeCrossBorderAssetsForPair(ctx, fromID, toID, capPoolID)
						ctx.RecordWorldChronicle("world", kernel.NewTextRef("modern.chron.sanctions_lifted", map[string]kernel.ParamValue{
							"From": kernel.EntityParam(fromID),
							"To":   kernel.EntityParam(toID),
						}), nil)
					} else {
						curEdge.Strength = math.Max(0.30, curEdge.Strength-0.30)
						curEdge.ExpiresAt = ws.Clock.Tick + 36
						if curEdge.Strength < 0.50 {
							unfreezeCrossBorderAssetsForPair(ctx, fromID, toID, capPoolID)
						}
					}
					continue
				}
			}

			// Imposition or escalation when SanctionRisk >= 0.45.
			if toCC.SanctionRisk >= 0.45 {
				pQtr := kernel.Clamp((toCC.SanctionRisk-0.40)*0.35+(55.0-toStab)*0.004, 0.02, 0.35)
				if rng.Float64() < pQtr {
					newStr := 0.30
					if curEdge != nil {
						if curEdge.Strength < 0.55 {
							newStr = 0.60
						} else {
							newStr = 0.90
						}
						curEdge.Strength = newStr
						curEdge.ExpiresAt = ws.Clock.Tick + 36
					} else {
						if toCC.SanctionRisk >= 0.72 {
							newStr = 0.60
						}
						ws.Graph.Add(kernel.Relation{
							From:      fromID,
							To:        toID,
							Kind:      kernel.RelSanctions,
							Strength:  newStr,
							CreatedAt: ws.Clock.Tick,
							ExpiresAt: ws.Clock.Tick + 36,
						})
					}
					ctx.Bus.Emit(kernel.Event{
						Type:     modern.EventSanctionsImposed,
						Tick:     ws.Clock.Tick,
						Seq:      ws.NextEventSeq(),
						SourceID: fromID,
						Payload: modern.SanctionsImposedPayload{
							FromCountryID: fromID,
							ToCountryID:   toID,
							Severity:      newStr,
						},
					})
					if newStr >= 0.50 {
						freezeCrossBorderAssetsForPair(ctx, fromID, toID, countries)
					}
					adjustHistoricalScar(ws, fromID, toID, -0.08)
					ctx.RecordWorldChronicle("world", kernel.NewTextRef("modern.chron.sanctions_imposed", map[string]kernel.ParamValue{
						"From": kernel.EntityParam(fromID),
						"To":   kernel.EntityParam(toID),
					}), nil)
				}
			}
		}
	}

	// 2. Quarterly audit: ensure active Tier 2+ sanctions keep cross-border assets frozen
	// and release any stale freezes where no Tier 2+ sanction remains.
	ApplySanctionsAssetFreezeAudit(ctx, countries, capPoolID)

	// 3. Dynamic coalition-driven trade pacts and bilateral tariffs.
	for i := 0; i < len(countryIDs); i++ {
		cA := countryIDs[i]
		ccA, okA := countries[cA]
		if !okA {
			continue
		}
		entA := ws.Entities.Get(cA)
		if entA == nil {
			continue
		}
		for j := i + 1; j < len(countryIDs); j++ {
			cB := countryIDs[j]
			ccB, okB := countries[cB]
			if !okB {
				continue
			}
			entB := ws.Entities.Get(cB)
			if entB == nil {
				continue
			}
			if len(ws.Graph.FindBetween(cA, cB, kernel.RelSanctions)) > 0 {
				continue
			}
			pairKey := uint64(cA)<<32 | uint64(cB)
			rng := kernel.SplitRNG(ws.Seed, "geopolitics_trade", kernel.EntityID(pairKey), ws.Clock.Tick)

			pacts := ws.Graph.FindBetween(cA, cB, kernel.RelTradePact)
			hasPact := len(pacts) > 0
			popA := ccA.RulingCoalition == modern.CoalitionPopulist || ccA.RulingCoalition == modern.CoalitionStateCap
			popB := ccB.RulingCoalition == modern.CoalitionPopulist || ccB.RulingCoalition == modern.CoalitionStateCap
			openA := ccA.RulingCoalition == modern.CoalitionProMarket || ccA.RulingCoalition == modern.CoalitionCentrist || ccA.RulingCoalition == ""
			openB := ccB.RulingCoalition == modern.CoalitionProMarket || ccB.RulingCoalition == modern.CoalitionCentrist || ccB.RulingCoalition == ""

			if (popA || popB) && rng.Float64() < 0.04 {
				if hasPact {
					if pe := ws.Graph.Edges[pacts[0]]; pe != nil {
						pe.Strength -= 0.25
						if pe.Strength <= 0 {
							ws.Graph.Remove(pe.ID)
						}
					}
				} else if len(ws.Graph.FindBetween(cA, cB, kernel.RelTariffs)) == 0 {
					str := 0.15 + rng.Float64()*0.25
					ws.Graph.Add(kernel.Relation{
						From:      cA,
						To:        cB,
						Kind:      kernel.RelTariffs,
						Strength:  str,
						CreatedAt: ws.Clock.Tick,
						ExpiresAt: ws.Clock.Tick + 48,
					})
					ws.Graph.Add(kernel.Relation{
						From:      cB,
						To:        cA,
						Kind:      kernel.RelTariffs,
						Strength:  str,
						CreatedAt: ws.Clock.Tick,
						ExpiresAt: ws.Clock.Tick + 48,
					})
				}
			} else if !hasPact && openA && openB && entA.BaseStats[StatStability] >= 65.0 && entB.BaseStats[StatStability] >= 65.0 && rng.Float64() < 0.03 {
				ws.Graph.Add(kernel.Relation{
					From:      cA,
					To:        cB,
					Kind:      kernel.RelTradePact,
					Strength:  0.55,
					Symmetric: true,
					CreatedAt: ws.Clock.Tick,
				})
				ctx.RecordWorldChronicle("world", kernel.NewTextRef("modern.chron.trade_pact_signed", map[string]kernel.ParamValue{
					"From": kernel.EntityParam(cA),
					"To":   kernel.EntityParam(cB),
				}), nil)
			}
		}
	}

	// 4. v2.15.0 E1: Evolving RelHistoricalScar decay during peace/trade (+0.02/yr = +0.005/qtr) & E5 Historical/Regional Wars (1960-2026).
	tickHistoricalScarsAndWars(ctx, countryIDs, countries, suppressKineticWars)

	return nil
}

func adjustHistoricalScar(ws *kernel.WorldState, a, b kernel.EntityID, delta float64) {
	if ws == nil || ws.Graph == nil || a == 0 || b == 0 || a == b || delta == 0 {
		return
	}
	for _, rid := range ws.Graph.FindBetween(a, b, kernel.RelHistoricalScar) {
		if e := ws.Graph.Get(rid); e != nil {
			e.Strength = kernel.Clamp(e.Strength+delta, -1.0, 1.0)
			return
		}
	}
	ws.Graph.Add(kernel.Relation{
		From:      a,
		To:        b,
		Kind:      kernel.RelHistoricalScar,
		Symmetric: true,
		Strength:  kernel.Clamp(delta, -1.0, 1.0),
		CreatedAt: ws.Clock.Tick,
	})
}

func tickHistoricalScarsAndWars(ctx *kernel.TickContext, countryIDs []kernel.EntityID, countries map[kernel.EntityID]modern.CountryComponent, suppressKineticWars bool) {
	ws := ctx.State
	// A. Decay negative scars slowly with peace/trade (+0.02/yr -> +0.005 per quarter).
	for _, e := range ws.Graph.ByKind(kernel.RelHistoricalScar) {
		if e == nil || e.Strength >= 0 {
			continue
		}
		hasSanc := len(ws.Graph.FindBetween(e.From, e.To, kernel.RelSanctions)) > 0
		if hasSanc {
			e.Strength = kernel.Clamp(e.Strength-0.005, -1.0, 1.0)
			continue
		}
		heal := 0.005
		if len(ws.Graph.FindBetween(e.From, e.To, kernel.RelTradePact)) > 0 {
			heal = 0.0075
		}
		e.Strength = math.Min(0, e.Strength+heal)
	}

	// B. Non-graphic Historical & Regional Kinetic Wars (1960-2026).
	tpy := int(ws.Clock.Calendar.TicksPerYear)
	if tpy <= 0 {
		tpy = 12
	}
	calYear := ws.Clock.Calendar.StartYear + int(ws.Clock.Tick)/tpy
	for _, cid := range countryIDs {
		cc, ok := countries[cid]
		if !ok {
			continue
		}
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		war, active := modern.ActiveHistoricalWarFor(cc.ISO3, calYear)
		if suppressKineticWars {
			active = false
		}
		changed := false
		if active {
			if cc.ActiveWarKind != war.ID {
				cc.ActiveWarKind = war.ID
				cc.ActiveWarUntilTick = ws.Clock.Tick + 12
				cc.ActiveWarRivalISO3 = war.RivalISO3
				changed = true
				if ws.ActiveActorID != 0 {
					if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil && actor.Alive {
						if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okP && pc.ResidenceCountryID == cid {
							if war.TriggersAsylum && pc.ClimateTPSUntilTick < ws.Clock.Tick+12 {
								pc.ClimateTPSUntilTick = ws.Clock.Tick + 12
								pc.ClimateTPSOriginISO3 = cc.ISO3
								_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
							}
							ctx.RecordChronicle("world", kernel.NewTextRef("modern.chron.regional_war_shock", map[string]kernel.ParamValue{
								"Country": kernel.EntityParam(cid),
							}), nil)
						}
					}
				}
			} else if cc.ActiveWarUntilTick <= ws.Clock.Tick+3 {
				cc.ActiveWarUntilTick = ws.Clock.Tick + 12
				changed = true
			}
			// Non-graphic economic rationing/inflation pressure during active kinetic conflict.
			cEnt.BaseStats["modern:stat:inflation"] = kernel.Clamp(cEnt.BaseStats["modern:stat:inflation"]+war.InflationBump*0.12, -0.05, 0.45)
		} else if cc.ActiveWarKind != "" && (suppressKineticWars || ws.Clock.Tick >= cc.ActiveWarUntilTick) {
			cc.ActiveWarKind = ""
			cc.ActiveWarUntilTick = 0
			cc.ActiveWarRivalISO3 = ""
			changed = true
		}
		if changed {
			_ = kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc)
		}
	}
}

// ApplySanctionsAssetFreezeAudit freezes cross-border assets for active Tier-2+ sanctions
// and releases freezes/escrow where sanctions are no longer active.
func ApplySanctionsAssetFreezeAudit(ctx *kernel.TickContext, countries map[kernel.EntityID]modern.CountryComponent, capPoolID kernel.EntityID) {
	ws := ctx.State
	type sancPair struct {
		from, to kernel.EntityID
	}
	activeTier2 := make(map[sancPair]bool)
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		for _, edge := range ws.Graph.Outgoing(cid, kernel.RelSanctions) {
			if edge.Strength >= 0.50 {
				activeTier2[sancPair{from: edge.From, to: edge.To}] = true
			}
		}
	}
	pairs := make([]sancPair, 0, len(activeTier2))
	for p := range activeTier2 {
		pairs = append(pairs, p)
	}
	slices.SortFunc(pairs, func(a, b sancPair) int {
		if a.from != b.from {
			if a.from < b.from {
				return -1
			}
			return 1
		}
		if a.to < b.to {
			return -1
		}
		if a.to > b.to {
			return 1
		}
		return 0
	})
	for _, p := range pairs {
		freezeCrossBorderAssetsForPair(ctx, p.from, p.to, countries)
	}
}

func freezeCrossBorderAssetsForPair(ctx *kernel.TickContext, sanctionerID, targetID kernel.EntityID, countries map[kernel.EntityID]modern.CountryComponent) {
	ws := ctx.State
	sancCC := countries[sanctionerID]

	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		pc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson)
		if !okP {
			continue
		}
		// Does actor have target nexus without sanctioner citizenship?
		primaryISO := countries[pc.CitizenshipCountryID].ISO3
		hasSancCit := pc.CitizenshipCountryID == sanctionerID || modern.HasCitizenship(pc, primaryISO, sancCC.ISO3)
		targetNexus := (pc.CitizenshipCountryID == targetID || pc.ResidenceCountryID == targetID) && !hasSancCit
		sancNexus := (pc.CitizenshipCountryID == sanctionerID || pc.ResidenceCountryID == sanctionerID) && pc.CitizenshipCountryID != targetID

		if !targetNexus && !sancNexus {
			continue
		}
		freezeHostCountry := sanctionerID
		freezerID := sanctionerID
		if sancNexus && !targetNexus {
			// Retaliatory counter-freeze on sanctioner nationals holding assets in targetID.
			freezeHostCountry = targetID
			freezerID = targetID
		}

		changedPC := false
		if targetNexus && modern.IsSanctionBlocInitiator(sancCC.ISO3) && pc.OffshoreBalanceUSD > pc.FrozenOffshoreUSD {
			pc.FrozenOffshoreUSD = pc.OffshoreBalanceUSD
			changedPC = true
		}

		for _, edge := range ws.Graph.Outgoing(pid, kernel.RelOwns) {
			t := ws.Entities.Get(edge.To)
			if t == nil || !t.Alive {
				continue
			}
			switch t.Kind {
			case kernel.KindMarket:
				if mc, ok, _ := kernel.GetComponent[modern.MarketComponent](t, ctx.Components, modern.CompMarket); ok && mc.CountryID == freezeHostCountry {
					if edge.Meta == nil {
						edge.Meta = make(map[string]float64)
					}
					edge.Meta["frozen_by"] = float64(freezerID)
				}
			case kernel.KindProperty:
				if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](t, ctx.Components, modern.CompProperty); ok {
					if ciEnt := ws.Entities.Get(prop.CityID); ciEnt != nil {
						if ci, okC, _ := kernel.GetComponent[modern.CityComponent](ciEnt, ctx.Components, modern.CompCity); okC && ci.CountryID == freezeHostCountry && prop.FrozenByCountryID == 0 {
							prop.FrozenByCountryID = freezerID
							_ = kernel.SetComponent(t, ctx.Components, modern.CompProperty, prop)
						}
					}
				}
			case kernel.KindItem:
				if bc, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](t, ctx.Components, modern.CompBond); ok && bc.CountryID == freezeHostCountry && bc.FrozenByCountryID == 0 {
					bc.FrozenByCountryID = freezerID
					_ = kernel.SetComponent(t, ctx.Components, modern.CompBond, bc)
				} else if dc, ok, _ := kernel.GetComponent[modern.DepositComponent](t, ctx.Components, modern.CompDeposit); ok && dc.CountryID == freezeHostCountry && dc.FrozenByCountryID == 0 {
					dc.FrozenByCountryID = freezerID
					_ = kernel.SetComponent(t, ctx.Components, modern.CompDeposit, dc)
				}
			case kernel.KindBusiness:
				if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](t, ctx.Components, modern.CompFirm); ok {
					if ciEnt := ws.Entities.Get(fc.CityID); ciEnt != nil {
						if ci, okC, _ := kernel.GetComponent[modern.CityComponent](ciEnt, ctx.Components, modern.CompCity); okC && ci.CountryID == freezeHostCountry && fc.FrozenByCountryID == 0 {
							fc.FrozenByCountryID = freezerID
							_ = kernel.SetComponent(t, ctx.Components, modern.CompFirm, fc)
						}
					}
				}
			default:
			}
		}
		if changedPC {
			_ = kernel.SetComponent(pEnt, ctx.Components, modern.CompPerson, pc)
		}
	}
}

func unfreezeCrossBorderAssetsForPair(ctx *kernel.TickContext, sanctionerID, targetID, capPoolID kernel.EntityID) {
	ws := ctx.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		pc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson)
		if !okP {
			continue
		}
		changedPC := false
		unfrozeAny := false
		for _, edge := range ws.Graph.Outgoing(pid, kernel.RelOwns) {
			t := ws.Entities.Get(edge.To)
			if t == nil || !t.Alive {
				continue
			}
			switch t.Kind {
			case kernel.KindMarket:
				if fb := kernel.EntityID(edge.Meta["frozen_by"]); fb == sanctionerID || fb == targetID {
					edge.Meta["frozen_by"] = 0
					unfrozeAny = true
				}
			case kernel.KindProperty:
				if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](t, ctx.Components, modern.CompProperty); ok && (prop.FrozenByCountryID == sanctionerID || prop.FrozenByCountryID == targetID) {
					prop.FrozenByCountryID = 0
					_ = kernel.SetComponent(t, ctx.Components, modern.CompProperty, prop)
					unfrozeAny = true
				}
			case kernel.KindItem:
				if bc, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](t, ctx.Components, modern.CompBond); ok && (bc.FrozenByCountryID == sanctionerID || bc.FrozenByCountryID == targetID) {
					bc.FrozenByCountryID = 0
					_ = kernel.SetComponent(t, ctx.Components, modern.CompBond, bc)
					unfrozeAny = true
				} else if dc, ok, _ := kernel.GetComponent[modern.DepositComponent](t, ctx.Components, modern.CompDeposit); ok && (dc.FrozenByCountryID == sanctionerID || dc.FrozenByCountryID == targetID) {
					dc.FrozenByCountryID = 0
					_ = kernel.SetComponent(t, ctx.Components, modern.CompDeposit, dc)
					unfrozeAny = true
				}
			case kernel.KindBusiness:
				if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](t, ctx.Components, modern.CompFirm); ok && (fc.FrozenByCountryID == sanctionerID || fc.FrozenByCountryID == targetID) {
					fc.FrozenByCountryID = 0
					_ = kernel.SetComponent(t, ctx.Components, modern.CompFirm, fc)
					unfrozeAny = true
				}
			default:
			}
		}
		if (pc.CitizenshipCountryID == targetID || pc.ResidenceCountryID == targetID) && pc.FrozenOffshoreUSD > 0 {
			pc.FrozenOffshoreUSD = 0
			changedPC = true
			unfrozeAny = true
		}
		if unfrozeAny && len(pc.FrozenEscrowByCcy) > 0 && capPoolID != 0 {
			ccys := make([]kernel.ResourceID, 0, len(pc.FrozenEscrowByCcy))
			for ccy := range pc.FrozenEscrowByCcy {
				ccys = append(ccys, ccy)
			}
			slices.Sort(ccys)
			for _, ccy := range ccys {
				amt := pc.FrozenEscrowByCcy[ccy]
				if amt > 0 {
					if err := ws.Ledger.Transfer(ws.Clock.Tick, capPoolID, pid, ccy, amt, "sanctions:escrow_release", true); err == nil {
						delete(pc.FrozenEscrowByCcy, ccy)
						changedPC = true
					}
				}
			}
		}
		if changedPC {
			_ = kernel.SetComponent(pEnt, ctx.Components, modern.CompPerson, pc)
		}
	}
}

// SanctionModifierID returns a non-colliding per-pair modifier ID for bilateral sanctions.
func SanctionModifierID(fromID, toID kernel.EntityID) string {
	return fmt.Sprintf("sanction_gdp_%d_%d", fromID, toID)
}
