package politics

import (
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

const (
	// ElectionCycleTicks is the default 4-year (48-month) democratic election cadence.
	ElectionCycleTicks kernel.Tick = 48
)

// System simulates constitutional national election/congress cycles (Wikidata CC0 / CIA World Factbook / World Bank WGI) with 2D Downs/Enelow-Hinich
// spatial voting, D'Hondt PR & Cube Law seat allocation, Laver-Sergenti MWCC coalition stability,
// endogenous quarterly RuleOfLaw/CorruptionIndex dynamics, personal civic offices, and post-presidency loops.
type System struct{}

// New constructs the stateless politics system.
func New() *System { return &System{} }

func (*System) Name() string        { return "modern:politics" }
func (*System) Phase() kernel.Phase { return kernel.PhaseWorldMacro }

// Subscribe attaches currency redenomination and secret exposure listeners.
func (s *System) Subscribe(bus *kernel.EventBus) {
	if bus == nil {
		return
	}
	bus.Subscribe(modern.EventCurrencyRedenominated, s.onRedenominate)
	bus.Subscribe(modern.EventSecretExposed, s.onSecretExposed)
}

func (*System) onRedenominate(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.CurrencyRedenominatedPayload)
	if !ok || p.Factor <= 1 || ctx == nil || ctx.State == nil {
		return nil
	}
	ws := ctx.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil {
			continue
		}
		pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if !hasPC || pc.CivicOffice == nil || pc.CivicOffice.Currency != p.Currency {
			continue
		}
		changed := false
		if pc.CivicOffice.CampaignWarChestLocal > 0 {
			if scaled, err := kernel.MulDiv(pc.CivicOffice.CampaignWarChestLocal, 1, p.Factor); err == nil {
				if scaled < 100 {
					scaled = 100
				}
				pc.CivicOffice.CampaignWarChestLocal = scaled
				changed = true
			}
		}
		if po := pc.CivicOffice.PostOffice; po != nil {
			if po.MonthlyPensionLocal > 0 {
				if scaled, err := kernel.MulDiv(po.MonthlyPensionLocal, 1, p.Factor); err == nil {
					po.MonthlyPensionLocal = max(scaled, 100)
					changed = true
				}
			}
			if po.MemoirMonthlyRoyalty > 0 {
				if scaled, err := kernel.MulDiv(po.MemoirMonthlyRoyalty, 1, p.Factor); err == nil {
					po.MemoirMonthlyRoyalty = max(scaled, 100)
					changed = true
				}
			}
		}
		if changed {
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc)
		}
	}
	return nil
}

// Tick runs national political cycles, spatial elections, endogenous governance drift,
// coalition stability hazards, and active actor civic-office / post-presidency loops.
func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	countryIDs := ws.Entities.ByKind(kernel.KindCountry)

	var actorResCountryID kernel.EntityID
	var actorHasCivic bool
	if ws.ActiveActorID != 0 {
		if aEnt := ws.Entities.Get(ws.ActiveActorID); aEnt != nil && aEnt.Alive {
			if apc, okA, _ := kernel.BorrowComponent[modern.PersonComponent](aEnt, ctx.Components, modern.CompPerson); okA {
				actorResCountryID = apc.ResidenceCountryID
				actorHasCivic = apc.CivicOffice != nil
			}
		}
	}

	for idx, cid := range countryIDs {
		ent := ws.Entities.Get(cid)
		if ent == nil || !ent.Alive {
			continue
		}
		cc, ok, err := kernel.GetComponent[modern.CountryComponent](ent, ctx.Components, modern.CompCountry)
		if err != nil || !ok {
			continue
		}
		dirty := false

		if cc.NextElectionTick <= 0 {
			stagger := kernel.Tick((idx % 4) * 12)
			cc.NextElectionTick = ws.Clock.Tick + 24 + stagger
			dirty = true
		}
		if cc.CivicTrack == "" || cc.ElectionCycleTicks <= 0 || cc.EducationFundingMult <= 0 {
			modern.HydrateCountryCivic(&cc)
			dirty = true
		}
		cyc := cc.ElectionCycleTicks
		if cyc <= 0 {
			cyc = ElectionCycleTicks
		}

		// Hydrate persistent national political parties (v2.20.0 J1).
		if len(cc.Parties) == 0 {
			cc.Parties = modern.SeedCountryParties(cc.ISO3, cc.CivicTrack, cc.SemiConstMonarchy, ws.Seed)
			dirty = true
		}
		if cid == actorResCountryID && actorHasCivic && ensurePartyLeaderNPCs(ws, ctx.Components, cid, &cc) {
			dirty = true
		}

		// Lazy initialization for legacy snapshots or freshly promoted countries.
		if cc.RulingCoalition == "" {
			if cc.CivicTrack == modern.CivicTrackOPB {
				cc.RulingCoalition = modern.CoalitionStateCap
			} else {
				cc.RulingCoalition = modern.CoalitionCentrist
			}
			dirty = true
		}
		if cc.NextElectionTick <= 0 {
			stagger := kernel.Tick((idx % 4) * 12)
			cc.NextElectionTick = ws.Clock.Tick + 24 + stagger
			dirty = true
		}

		// Quarterly lobbying influence decay & endogenous RuleOfLaw / CorruptionIndex drift (v2.20.0 J3).
		if ws.Clock.Tick > 0 && ws.Clock.Tick%3 == 0 {
			if cc.LobbyInfluence != 0 {
				cc.LobbyInfluence *= 0.92
				if cc.LobbyInfluence > -0.005 && cc.LobbyInfluence < 0.005 {
					cc.LobbyInfluence = 0
				}
				dirty = true
			}
			if cc.LastGovernanceDriftTick < ws.Clock.Tick {
				stabVal := ent.BaseStats["modern:stat:stability"]
				rolD, cpiD := modern.UpdateEndogenousGovernance(&cc, stabVal)
				cc.LastGovernanceDriftTick = ws.Clock.Tick
				if rolD != 0 || cpiD != 0 {
					dirty = true
				}
			}
		}

		inflation := ent.BaseStats["modern:stat:inflation"]
		unemp := ent.BaseStats["modern:stat:unemployment"]
		gdp := ent.BaseStats["modern:stat:gdp_growth"]
		stability := ent.BaseStats["modern:stat:stability"]

		// Emergency capital controls trigger on acute inflationary/currency pressure.
		if inflation > 0.18 && cc.CapitalControlRate < 0.10 && ws.Clock.Tick%6 == 0 {
			cc.CapitalControlRate = kernel.Clamp(cc.CapitalControlRate+0.05, 0.0, 0.25)
			ctx.RecordWorldChronicle("politics", kernel.NewTextRef("modern.chron.capital_controls", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(cid),
				"Rate":    kernel.IntParam(int64(cc.CapitalControlRate * 100.0)),
			}), &kernel.TextRef{Key: "modern.cause.currency_stress"})
			dirty = true
		}

		// Laver-Sergenti monthly no-confidence collapse hazard in CPARM systems scaling with D(C)^2 (v2.20.0 J3).
		if cc.CivicTrack == modern.CivicTrackCPARM && cc.CoalitionDiameter > 0.05 && ws.Clock.Tick > 0 && ws.Clock.Tick+3 < cc.NextElectionTick {
			haz := modern.MonthlyNoConfidenceHazard(cc.CoalitionDiameter, stability)
			if haz > 0 && kernel.SplitRNG(ws.Seed, "politics_noconfidence", cid, ws.Clock.Tick).Float64() < haz {
				cc.NextElectionTick = ws.Clock.Tick + 3
				ctx.RecordWorldChronicle("politics", kernel.NewTextRef("modern.chron.v2200_coalition_collapsed", map[string]kernel.ParamValue{
					"Country": kernel.EntityParam(cid),
				}), &kernel.TextRef{Key: "modern.cause.election_cycle"})
				dirty = true

				// Queue parliamentary no-confidence interrupt if active actor is PM/Cabinet in this country.
				if cid == actorResCountryID && ws.ActiveActorID != 0 &&
					ws.Clock.Tick >= ws.StoryletCooldowns[modern.StoryletVoteOfNoConfidence] &&
					!modern.HasPendingInterruptStorylet(ws, modern.StoryletVoteOfNoConfidence) {
					if aEnt := ws.Entities.Get(ws.ActiveActorID); aEnt != nil && aEnt.Alive {
						if apc, okA, _ := kernel.BorrowComponent[modern.PersonComponent](aEnt, ctx.Components, modern.CompPerson); okA &&
							apc.CivicOffice != nil && apc.CivicOffice.CountryID == cid && apc.CivicOffice.Rung >= 4 {
							ws.StoryletCooldowns[modern.StoryletVoteOfNoConfidence] = ws.Clock.Tick + 24
							survOdds := kernel.Clamp(0.55+(apc.CivicOffice.ApprovalRating-50.0)*0.008-cc.CoalitionDiameter*0.18, 0.12, 0.85)
							intr := modern.BuildVoteOfNoConfidenceInterrupt(ws.Clock.Tick, survOdds, cc.CoalitionDiameter)
							intr.EventSeq = ws.NextEventSeq()
							ws.EnqueueInterrupt(intr)
						}
					}
				}
			}
		}

		// Scheduled national election / congress / royal-reshuffle cycle respecting constitutional CivicTrack.
		if ws.Clock.Tick >= cc.NextElectionTick {
			rng := kernel.SplitRNG(ws.Seed, "politics_election", cid, ws.Clock.Tick)
			var nextCoalition string
			switch cc.CivicTrack {
			case modern.CivicTrackOPB:
				// One-party Party Congress / Plenum: zero multi-party coalition flips.
				nextCoalition = modern.CoalitionStateCap
			case modern.CivicTrackMDP:
				// Managed dominant-party ratification cycle unless severe instability (< 30).
				nextCoalition = cc.RulingCoalition
				if stability > 0 && stability < 30 {
					res := modern.RunSpatialElection(rng, cc, cc.Parties, gdp, inflation, unemp, stability)
					applySpatialElectionToParties(&cc, res)
					nextCoalition = res.CanonicalTag
				}
			case modern.CivicTrackMJA:
				// Royal cabinet reshuffle / junta alignment without western party elections.
				nextCoalition = cc.RulingCoalition
				if nextCoalition == "" {
					nextCoalition = modern.CoalitionCentrist
				}
			default: // CPARM / CPRES competitive 2D spatial voting elections
				res := modern.RunSpatialElection(rng, cc, cc.Parties, gdp, inflation, unemp, stability)
				applySpatialElectionToParties(&cc, res)
				nextCoalition = res.CanonicalTag
			}
			cc.RulingCoalition = nextCoalition
			cc.NextElectionTick = ws.Clock.Tick + cyc
			if cc.CivicTrack == "" || cc.CivicTrack == modern.CivicTrackCPARM || cc.CivicTrack == modern.CivicTrackCPRES {
				applyCoalitionPolicy(&cc, inflation)
			}
			ctx.RecordWorldChronicle("politics", kernel.NewTextRef("modern.chron.election", map[string]kernel.ParamValue{
				"Country":   kernel.EntityParam(cid),
				"Coalition": kernel.RefParam(kernel.NewTextRef("modern.coalition."+nextCoalition, nil)),
			}), &kernel.TextRef{Key: "modern.cause.election_cycle"})
			dirty = true
		}

		// V32-SIM-01: Resolve bills sitting on the Executive Desk via NPC Head of Government when active actor is not Head of Government.
		if cc.ActiveBill != nil && cc.ActiveBill.Stage == modern.BillStageExecutiveDesk && ws.Clock.Tick >= cc.ActiveBill.LastActionTick {
			actorIsExec := false
			if cid == actorResCountryID && ws.ActiveActorID != 0 {
				if aEnt := ws.Entities.Get(ws.ActiveActorID); aEnt != nil && aEnt.Alive {
					if apc, okA, _ := kernel.BorrowComponent[modern.PersonComponent](aEnt, ctx.Components, modern.CompPerson); okA &&
						apc.CivicOffice != nil && apc.CivicOffice.CountryID == cid &&
						modern.IsHeadOfGovernment(apc.CivicOffice, cc.CivicTrack) {
						actorIsExec = true
					}
				}
			}
			if !actorIsExec {
				resolveNPCExecutiveBill(ctx, cid, &cc)
				dirty = true
			}
		}

		if dirty {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompCountry, cc); err != nil {
				return err
			}
		}
	}

	return s.tickActorCivicOffice(ctx)
}

func resolveNPCExecutiveBill(ctx *kernel.TickContext, cid kernel.EntityID, cc *modern.CountryComponent) {
	ws := ctx.State
	bill := cc.ActiveBill
	if bill == nil || bill.Stage != modern.BillStageExecutiveDesk {
		return
	}
	aligned := false
	for _, pt := range cc.Parties {
		if pt.ID == bill.SponsorPartyID && (pt.IsRuling || pt.InCoalition) {
			aligned = true
			break
		}
	}
	signOdds := 0.55 + float64(bill.SupportBps-5000)/10000.0
	if aligned {
		signOdds += 0.22
	} else {
		signOdds -= 0.12
	}
	signOdds = kernel.Clamp(signOdds, 0.15, 0.94)
	rngExec := kernel.SplitRNG(ws.Seed, "npc_exec_bill:"+bill.ID, cid, ws.Clock.Tick)
	bill.LastActionTick = ws.Clock.Tick
	if rngExec.Float64() < signOdds {
		bill.Stage = modern.BillStagePassed
		var sponsorEnt *kernel.Entity
		var sponsorPC modern.PersonComponent
		var hasSponsor bool
		var cityEnt *kernel.Entity
		var cityComp modern.CityComponent
		var hasCity bool
		if bill.SponsorID != 0 {
			if se := ws.Entities.Get(bill.SponsorID); se != nil && se.Alive {
				if spc, okS, _ := kernel.GetComponent[modern.PersonComponent](se, ctx.Components, modern.CompPerson); okS {
					sponsorEnt = se
					sponsorPC = spc
					hasSponsor = true
					if ce := ws.Entities.Get(spc.ResidenceCityID); ce != nil {
						if ccomp, okCi, _ := kernel.GetComponent[modern.CityComponent](ce, ctx.Components, modern.CompCity); okCi {
							cityEnt = ce
							cityComp = ccomp
							hasCity = true
						}
					}
				}
			}
		}
		if !hasCity {
			for _, ciID := range ws.Entities.ByKind(kernel.KindCity) {
				ce := ws.Entities.Get(ciID)
				if ce == nil || !ce.Alive {
					continue
				}
				if ccomp, okCi, _ := kernel.GetComponent[modern.CityComponent](ce, ctx.Components, modern.CompCity); okCi && ccomp.CountryID == cid {
					cityEnt = ce
					cityComp = ccomp
					hasCity = true
					break
				}
			}
		}
		var pcPtr *modern.PersonComponent
		if hasSponsor {
			pcPtr = &sponsorPC
		}
		var cityPtr *modern.CityComponent
		if hasCity {
			cityPtr = &cityComp
		}
		modern.ApplyCivicPolicyEffects(ws, cid, sponsorEnt, pcPtr, cc, cityPtr, bill.PolicyID, 4)
		if hasSponsor && sponsorEnt != nil {
			_ = kernel.SetComponent(sponsorEnt, ctx.Components, modern.CompPerson, sponsorPC)
		}
		if hasCity && cityEnt != nil {
			_ = kernel.SetComponent(cityEnt, ctx.Components, modern.CompCity, cityComp)
		}
		ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_bill_signed", map[string]kernel.ParamValue{
			"Policy": kernel.RefParam(kernel.NewTextRef("modern.civic.policy."+bill.PolicyID, nil)),
		}), nil)
	} else {
		bill.Stage = modern.BillStageVetoed
		bill.VetoedByExec = true
		ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.v2200_bill_vetoed", map[string]kernel.ParamValue{
			"Policy": kernel.RefParam(kernel.NewTextRef("modern.civic.policy."+bill.PolicyID, nil)),
		}), nil)
	}
	cc.ActiveBill = bill
}

func applySpatialElectionToParties(cc *modern.CountryComponent, res modern.SpatialElectionResult) {
	if cc == nil {
		return
	}
	cc.CoalitionDiameter = res.CoalitionDiameter
	for i := range cc.Parties {
		p := &cc.Parties[i]
		if p.Banned {
			p.VoteShareBps = 0
			p.SeatShareBps = 0
			p.InCoalition = false
			p.IsRuling = false
			continue
		}
		p.VoteShareBps = res.VoteSharesBps[p.ID]
		p.SeatShareBps = res.SeatSharesBps[p.ID]
		p.InCoalition = slices.Contains(res.CoalitionIDs, p.ID)
		p.IsRuling = p.ID == res.LeadPartyID
		targetApp := kernel.Clamp(float64(p.VoteShareBps)/100.0+12.0, 10.0, 82.0)
		p.ApprovalPct = kernel.Clamp(p.ApprovalPct*0.55+targetApp*0.45, 8.0, 85.0)
	}
}

// ensurePartyLeaderNPCs populates persistent real KindPerson party leader entities for non-banned parties
// in the player's residence country without creating throwaway string-only stubs (J1/J2).
func ensurePartyLeaderNPCs(ws *kernel.WorldState, comps *kernel.ComponentRegistry, cid kernel.EntityID, cc *modern.CountryComponent) bool {
	if ws == nil || comps == nil || cc == nil || len(cc.Parties) == 0 {
		return false
	}
	// Resolve one alive city in this country for NPC placement.
	var cityID kernel.EntityID
	for _, cityEntID := range ws.Entities.ByKind(kernel.KindCity) {
		cityEnt := ws.Entities.Get(cityEntID)
		if cityEnt == nil || !cityEnt.Alive {
			continue
		}
		if cityC, okCi, _ := kernel.BorrowComponent[modern.CityComponent](cityEnt, comps, modern.CompCity); okCi && cityC.CountryID == cid {
			cityID = cityEntID
			break
		}
	}

	changed := false
	for i := range cc.Parties {
		p := &cc.Parties[i]
		if p.FoundedByActor && ws.ActiveActorID != 0 {
			if p.LeaderID == 0 {
				p.LeaderID = ws.ActiveActorID
				changed = true
			}
			continue
		}
		if p.LeaderID != 0 {
			if lEnt := ws.Entities.Get(p.LeaderID); lEnt != nil && lEnt.Alive {
				continue
			}
		}
		rng := kernel.SplitRNG(ws.Seed, "party_leader_npc:"+p.ID, cid, ws.Clock.Tick)
		age := 42 + rng.IntN(22)
		npc := ws.Entities.Add(kernel.Entity{
			Kind:    kernel.KindPerson,
			DefID:   "modern:person:party_leader:" + p.ID,
			NameRef: kernel.NewTextRef("modern.npc.party_leader", map[string]kernel.ParamValue{"Party": kernel.RefParam(p.NameRef)}),
			Alive:   true,
			BaseStats: map[kernel.StatID]float64{
				"core:stat:health":     78,
				"core:stat:stress":     28,
				"core:stat:education":  82,
				"core:stat:reputation": 62 + float64(rng.IntN(20)),
			},
		})
		_ = kernel.SetComponent(npc, comps, modern.CompPerson, modern.PersonComponent{
			AgeYears:             age,
			CitizenshipCountryID: cid,
			CitizenshipISO3s:     []string{cc.ISO3},
			ResidenceCountryID:   cid,
			ResidenceCityID:      cityID,
			LegalStatus:          modern.LegalStatusClean,
			Innate:               modern.InnateAttributes{Charisma: 12 + rng.IntN(5), Intellect: 11 + rng.IntN(5)},
		})
		p.LeaderID = npc.ID
		changed = true
	}
	return changed
}

func applyCoalitionPolicy(cc *modern.CountryComponent, inflation float64) {
	isZeroPIT := cc.IncomeTaxRate <= 0 || modern.IsZeroPITISO(cc.ISO3)
	minPIT := 0.05
	if isZeroPIT {
		minPIT = 0.00
	}
	switch cc.RulingCoalition {
	case modern.CoalitionProMarket:
		cc.IncomeTaxRate = kernel.Clamp(cc.IncomeTaxRate-0.02, minPIT, 0.48)
		cc.CapGainsTaxRate = kernel.Clamp(cc.CapGainsTaxRate-0.02, 0.00, 0.35)
		cc.CapitalControlRate = kernel.Clamp(cc.CapitalControlRate-0.04, 0.00, 0.25)
		cc.SanctionRisk = kernel.Clamp(cc.SanctionRisk-0.05, 0.00, 1.00)
	case modern.CoalitionPopulist:
		if !isZeroPIT {
			cc.IncomeTaxRate = kernel.Clamp(cc.IncomeTaxRate+0.025, 0.05, 0.48)
			cc.CapGainsTaxRate = kernel.Clamp(cc.CapGainsTaxRate+0.03, 0.00, 0.35)
		}
		if cc.InheritanceTaxRate > 0 {
			cc.InheritanceTaxRate = kernel.Clamp(cc.InheritanceTaxRate+0.02, 0.00, 0.35)
		}
		if inflation > 0.08 {
			cc.CapitalControlRate = kernel.Clamp(cc.CapitalControlRate+0.04, 0.00, 0.25)
		}
	case modern.CoalitionStateCap:
		if !isZeroPIT {
			cc.CapGainsTaxRate = kernel.Clamp(cc.CapGainsTaxRate+0.02, 0.00, 0.35)
		}
		cc.CapitalControlRate = kernel.Clamp(cc.CapitalControlRate+0.05, 0.00, 0.25)
		cc.SanctionRisk = kernel.Clamp(cc.SanctionRisk+0.08, 0.00, 1.00)
	default: // Centrist moderates extremes gently.
		if cc.CapitalControlRate > 0.04 {
			cc.CapitalControlRate = kernel.Clamp(cc.CapitalControlRate-0.02, 0.00, 0.25)
		}
	}
}
