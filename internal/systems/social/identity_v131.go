package social

import (
	"fmt"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
)

func cityDefIDForEntity(ws *kernel.WorldState, cityID kernel.EntityID) string {
	if ws == nil || cityID == 0 {
		return ""
	}
	if ent := ws.Entities.Get(cityID); ent != nil {
		return ent.DefID
	}
	return ""
}

func primaryEthIDOf(heritage []modern.HeritageShare) string {
	if len(heritage) == 0 {
		return ""
	}
	return heritage[0].EthnicityID
}

func sampleContactHeritageAndBelief(
	rng *kernel.RNG,
	iso3, cityDefID, bioSex string,
	actorPC modern.PersonComponent,
	applyHomophily bool,
) (statsdb.GeneratedIdentity, []modern.HeritageShare, string, modern.ReligionID, modern.ReligiosityLevel) {
	ethID := statsdb.SampleNonMixedBirthEthnicity(iso3, cityDefID, "", rng)
	var heritage []modern.HeritageShare
	poolID := ""
	declClass := ""
	if ethID != "" {
		heritage = modern.NormalizeHeritage([]modern.HeritageShare{{EthnicityID: ethID, WeightBPS: 10_000}})
		if spec, ok := statsdb.LookupEthnicity(ethID); ok {
			poolID = spec.NamingPoolID
			declClass = spec.DeclensionClass
		}
	}
	var ident statsdb.GeneratedIdentity
	if poolID != "" {
		ident = statsdb.GenerateIdentityForPool(rng, iso3, poolID, bioSex, declClass)
	} else {
		ident = statsdb.GenerateIdentityForSex(rng, iso3, bioSex)
	}

	rel, obs := modern.SampleBirthReligion(rng, iso3, cityDefID, ethID)
	if applyHomophily &&
		actorPC.ReligionID != "" &&
		actorPC.ReligionID != string(modern.ReligionUnaffiliated) &&
		(actorPC.Religiosity == string(modern.ReligiosityObservant) || actorPC.Religiosity == string(modern.ReligiosityDevout)) &&
		string(rel) != actorPC.ReligionID {
		pRedraw := 0.50 // ~2.0x homophily for observant actors
		if actorPC.Religiosity == string(modern.ReligiosityDevout) {
			pRedraw = 0.714 // ~3.5x homophily for devout actors
		}
		if rng.Float64() < pRedraw {
			matched := false
			for attempt := 0; attempt < 3; attempt++ {
				r2, o2 := modern.SampleBirthReligion(rng, iso3, cityDefID, ethID)
				if string(r2) == actorPC.ReligionID {
					rel, obs = r2, o2
					matched = true
					break
				}
			}
			if !matched {
				rel = modern.ReligionID(actorPC.ReligionID)
				if actorPC.Religiosity == string(modern.ReligiosityDevout) {
					obs = modern.ReligiosityObservant
					if rng.Float64() < 0.45 {
						obs = modern.ReligiosityDevout
					}
				} else {
					obs = modern.ReligiosityCultural
					if rng.Float64() < 0.60 {
						obs = modern.ReligiosityObservant
					}
				}
			}
		}
	}
	return ident, heritage, poolID, rel, obs
}

func (s *System) tickIdentityBeliefAndDiscreetV131(ctx *kernel.TickContext) error {
	ws := ctx.State
	if ws == nil || ws.ActiveActorID == 0 {
		return nil
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return nil
	}
	actorPC, hasPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !hasPC {
		return nil
	}
	_, cc, hasGeo := s.personCountryCity(ctx, actorPC)
	iso := "USA"
	if hasGeo && cc.ISO3 != "" {
		iso = cc.ISO3
	}
	cityDefID := cityDefIDForEntity(ws, actorPC.ResidenceCityID)

	pcModified := modern.EnsurePersonReligion(ws.Seed, actor.ID, &actorPC, iso, cityDefID)

	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}

	// 1. Protagonist one-time worldview crossroads on Age 18..22 birthday tick (never tick 0 startup).
	if ws.Clock.Tick > 0 &&
		actorPC.AgeYears >= 18 && actorPC.AgeYears <= 22 &&
		len(ws.PendingInterrupts) == 0 &&
		!slices.Contains(actorPC.FiredOneShotStorylets, modern.StoryletBeliefWorldviewCrossroads) &&
		ws.StoryletCooldowns[modern.StoryletBeliefWorldviewCrossroads] <= ws.Clock.Tick {
		birthdayTick := ws.Clock.Tick > actorPC.BirthTick && (ws.Clock.Tick-actorPC.BirthTick)%kernel.Tick(tpy) == 0
		if birthdayTick {
			actorPC.FiredOneShotStorylets = append(actorPC.FiredOneShotStorylets, modern.StoryletBeliefWorldviewCrossroads)
			ws.StoryletCooldowns[modern.StoryletBeliefWorldviewCrossroads] = ws.Clock.Tick + 1_000_000
			pcModified = true
			ws.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletBeliefWorldviewCrossroads, ws.Clock.Tick),
				StoryletID: modern.StoryletBeliefWorldviewCrossroads,
				Tick:       ws.Clock.Tick,
				PhaseOrder: int(kernel.PhasePlayer),
				EventSeq:   ws.NextEventSeq(),
				TargetID:   actor.ID,
				Title:      kernel.NewTextRef("modern.story.belief_crossroads.title", nil),
				Body:       kernel.NewTextRef("modern.story.belief_crossroads.body", nil),
				Choices: []kernel.InterruptChoice{
					{ID: "affirm_upbringing", Label: kernel.NewTextRef("modern.story.belief_crossroads.choice_affirm", nil)},
					{ID: "reflect_cultural", Label: kernel.NewTextRef("modern.story.belief_crossroads.choice_cultural", nil)},
					{ID: "step_back_secular", Label: kernel.NewTextRef("modern.story.belief_crossroads.choice_secular", nil)},
				},
			})
		}
	}

	if pcModified {
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, actorPC); err != nil {
			return err
		}
	}

	// 2. Discreet mode auto-tagging & exposure risk evaluation (0.00% passive arrest risk while discreet).
	if actorPC.AgeYears >= 18 {
		law, _ := modern.IdentityFamilyLawFor(iso)
		effUnion := modern.EffectiveUnionTierForCity(iso, cityDefID)
		requiresDiscreet := effUnion == modern.UnionCriminalizedPrison ||
			effUnion == modern.UnionCriminalizedCapital ||
			law.PublicExpressionRestricted
		repMult := 1.0
		if actor.BaseStats["core:stat:reputation"] >= 55 || strings.Contains(strings.ToLower(cityDefID), "nga_kano") {
			repMult = 1.5
		}
		for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
			for _, e := range ws.Graph.Outgoing(actor.ID, kind) {
				rel := ws.Graph.Get(e.ID)
				if rel == nil {
					continue
				}
				st := modern.RelationStage(rel)
				if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp {
					continue
				}
				other := ws.Entities.Get(rel.OtherEnd(actor.ID))
				if other == nil || !other.Alive {
					continue
				}
				opc, hasOPC, _ := kernel.GetComponent[modern.PersonComponent](other, ctx.Components, modern.CompPerson)
				if !hasOPC || !modern.IsSameSexCouple(actorPC, opc) {
					continue
				}
				if requiresDiscreet && !slices.Contains(rel.Tags, "discreet_mode") && !slices.Contains(rel.Tags, "discreet_opt_out") {
					rel.Tags = append(rel.Tags, "discreet_mode")
				}
				if slices.Contains(rel.Tags, "discreet_mode") {
					continue
				}
				annRate := 0.0
				switch {
				case effUnion == modern.UnionCriminalizedCapital:
					annRate = 0.18
				case effUnion == modern.UnionCriminalizedPrison:
					annRate = 0.12
				case law.PublicExpressionRestricted:
					annRate = 0.04
				}
				if annRate <= 0 {
					continue
				}
				effRate := minFloat(0.85, annRate*repMult)
				pTick := statsdb.AnnualToTickHazard(effRate, tpy)
				expRNG := kernel.SplitRNG(ws.Seed, "identity_exposure_v131", other.ID, ws.Clock.Tick)
				if expRNG.Float64() < pTick && len(ws.PendingInterrupts) == 0 &&
					ws.StoryletCooldowns[modern.StoryletPublicExpressionCitation] <= ws.Clock.Tick &&
					!modern.HasPendingInterruptStorylet(ws, modern.StoryletPublicExpressionCitation) {
					if effUnion == modern.UnionCriminalizedPrison || effUnion == modern.UnionCriminalizedCapital {
						if ws.StoryletCooldowns[modern.StoryletIdentityPoliceInvestigationWarn] <= ws.Clock.Tick {
							ws.StoryletCooldowns[modern.StoryletIdentityPoliceInvestigationWarn] = ws.Clock.Tick + 24
							ws.StoryletCooldowns[modern.StoryletPublicExpressionCitation] = ws.Clock.Tick + 24
							ws.EnqueueInterrupt(kernel.PendingInterrupt{
								ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletIdentityPoliceInvestigationWarn, ws.Clock.Tick),
								StoryletID: modern.StoryletIdentityPoliceInvestigationWarn,
								Tick:       ws.Clock.Tick,
								PhaseOrder: int(kernel.PhasePlayer),
								EventSeq:   ws.NextEventSeq(),
								TargetID:   other.ID,
								Title:      kernel.NewTextRef("modern.story.police_warning.title", nil),
								Body:       kernel.NewTextRef("modern.story.police_warning.body", nil),
								Choices: []kernel.InterruptChoice{
									{ID: "emergency_flight_asylum", Label: kernel.NewTextRef("modern.story.police_warning.choice_flight", nil)},
									{ID: "settle_return_discreet", Label: kernel.NewTextRef("modern.story.police_warning.choice_discreet", nil)},
									{ID: "contest_inquiry", Label: kernel.NewTextRef("modern.story.police_warning.choice_contest", nil)},
								},
							})
						}
					} else if ws.StoryletCooldowns[modern.StoryletIdentityExpressionCitation] <= ws.Clock.Tick {
						ws.StoryletCooldowns[modern.StoryletIdentityExpressionCitation] = ws.Clock.Tick + 18
						ws.StoryletCooldowns[modern.StoryletPublicExpressionCitation] = ws.Clock.Tick + 18
						ws.EnqueueInterrupt(kernel.PendingInterrupt{
							ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletIdentityExpressionCitation, ws.Clock.Tick),
							StoryletID: modern.StoryletIdentityExpressionCitation,
							Tick:       ws.Clock.Tick,
							PhaseOrder: int(kernel.PhasePlayer),
							EventSeq:   ws.NextEventSeq(),
							TargetID:   other.ID,
							Title:      kernel.NewTextRef("modern.story.expr_citation.title", nil),
							Body:       kernel.NewTextRef("modern.story.expr_citation.body", nil),
							Choices: []kernel.InterruptChoice{
								{ID: "deescalate_discreet", Label: kernel.NewTextRef("modern.story.expr_citation.choice_discreet", nil)},
								{ID: "pay_fine_quietly", Label: kernel.NewTextRef("modern.story.expr_citation.choice_pay", nil)},
								{ID: "record_citation", Label: kernel.NewTextRef("modern.story.expr_citation.choice_record", nil)},
							},
						})
					}
				}
			}
		}
	}

	// 3. Deterministic NPC Age 18 & Age 25 generational religious switching.
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		if pid == ws.ActiveActorID {
			continue
		}
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		npcPC, okNPC, _ := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if !okNPC || (npcPC.AgeYears != 18 && npcPC.AgeYears != 25) {
			continue
		}
		if ws.Clock.Tick <= 0 || ws.Clock.Tick <= npcPC.BirthTick || (ws.Clock.Tick-npcPC.BirthTick)%kernel.Tick(tpy) != 0 {
			continue
		}
		_, npcCC, hasNPCGeo := s.personCountryCity(ctx, npcPC)
		npcISO := iso
		if hasNPCGeo && npcCC.ISO3 != "" {
			npcISO = npcCC.ISO3
		}
		npcCityDefID := cityDefIDForEntity(ws, npcPC.ResidenceCityID)
		_ = modern.EnsurePersonReligion(ws.Seed, pid, &npcPC, npcISO, npcCityDefID)

		prof, okProf := modern.CountryReligionProfileFor(npcISO)
		baseSwitch := 0.08
		youthBps := uint16(800)
		if okProf {
			baseSwitch = float64(prof.YouthSwitchBps) / 10_000.0
			youthBps = prof.YouthSwitchBps
		}
		splitScale := 0.55
		if npcPC.AgeYears == 25 {
			splitScale = 0.45
		}
		baseRate := kernel.Clamp(baseSwitch*splitScale, 0.002, 0.70)

		var factors []statsdb.LogOddsFactor
		switch modern.ReligiosityLevel(npcPC.Religiosity) {
		case modern.ReligiositySecular, modern.ReligiosityObservant:
			// Neutral baseline observability; no log-odds modifier.
		case modern.ReligiosityCultural:
			factors = append(factors, statsdb.LogOddsFactor{LabelKey: "modern.factor.cultural_obs", LogOddsDelta: 0.75})
		case modern.ReligiosityDevout:
			factors = append(factors, statsdb.LogOddsFactor{LabelKey: "modern.factor.devout_obs", LogOddsDelta: -0.95})
		}

		var parentRels []string
		for _, pe := range ws.Graph.Outgoing(pid, kernel.RelParent) {
			if pEnt := ws.Entities.Get(pe.OtherEnd(pid)); pEnt != nil {
				if pPC, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); okP && pPC.ReligionID != "" {
					parentRels = append(parentRels, pPC.ReligionID)
				}
			}
		}
		if len(parentRels) >= 2 && parentRels[0] != parentRels[1] {
			factors = append(factors, statsdb.LogOddsFactor{LabelKey: "modern.factor.interfaith_home", LogOddsDelta: 0.85})
		}
		if npcPC.EnrolledDegree != "" && youthBps >= 1500 {
			factors = append(factors, statsdb.LogOddsFactor{LabelKey: "modern.factor.uni_secular", LogOddsDelta: 0.30})
		}
		abroad := npcPC.ResidenceCountryID != 0 && npcPC.CitizenshipCountryID != 0 && npcPC.ResidenceCountryID != npcPC.CitizenshipCountryID
		if abroad {
			factors = append(factors, statsdb.LogOddsFactor{LabelKey: "modern.factor.abroad", LogOddsDelta: 0.35})
		}
		upRel := modern.ReligionID(npcPC.UpbringingReligionID)
		if upRel == "" {
			upRel = modern.ReligionID(npcPC.ReligionID)
		}
		if !abroad && (upRel == modern.ReligionSunniIslam || upRel == modern.ReligionShiaIslam || upRel == modern.ReligionHindu || upRel == modern.ReligionSikh) {
			if okProf && len(prof.Affiliations) > 0 && prof.Affiliations[0].ID == upRel && prof.Affiliations[0].Bps >= 4000 {
				factors = append(factors, statsdb.LogOddsFactor{LabelKey: "modern.factor.core_majority", LogOddsDelta: -1.20})
			}
		}

		pSwitch := statsdb.ComputeLogOddsProb(baseRate, factors, 0.005, 0.70)
		swRNG := kernel.SplitRNG(ws.Seed, "youth_belief_switch", pid, ws.Clock.Tick)
		if swRNG.Float64() < pSwitch {
			if npcPC.UpbringingReligionID == "" {
				npcPC.UpbringingReligionID = npcPC.ReligionID
			}
			if npcPC.ReligionID == string(modern.ReligionUnaffiliated) || swRNG.Float64() >= 0.78 {
				for attempt := 0; attempt < 4; attempt++ {
					altRel, altObs := modern.SampleBirthReligion(swRNG, npcISO, npcCityDefID, primaryEthIDOf(npcPC.Heritage))
					if altRel != modern.ReligionUnaffiliated && string(altRel) != npcPC.ReligionID {
						npcPC.ReligionID = string(altRel)
						npcPC.Religiosity = string(altObs)
						break
					}
				}
			} else {
				npcPC.ReligionID = string(modern.ReligionUnaffiliated)
				npcPC.Religiosity = string(modern.ReligiositySecular)
			}
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, npcPC); err != nil {
				return err
			}
		}
	}

	return nil
}
