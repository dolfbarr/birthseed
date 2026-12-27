package social

import (
	"fmt"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (s *System) tickRelationshipConflicts(ctx *kernel.TickContext) error {
	ws := ctx.State
	s.syncAlimonyContracts(ctx)

	if ws.ActiveActorID == 0 {
		return nil
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return nil
	}
	actorPC, hasPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !hasPC || actorPC.AgeYears < 18 || actorPC.LegalStatus == modern.LegalStatusIncarcerated {
		return err
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	if soc.ActionCooldowns == nil {
		soc.ActionCooldowns = make(map[string]kernel.Tick)
	}

	hasLiveCounselContract := false
	hasLiveLDRTravelContract := false
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer != actor.ID {
			continue
		}
		switch c.Kind {
		case "couples_counseling":
			hasLiveCounselContract = true
		case "ldr_travel":
			hasLiveLDRTravelContract = true
		}
	}
	actorCounseling := soc.CounselingUntilTick > ws.Clock.Tick || hasLiveCounselContract

	_, exclPartnerID := modern.HasActiveExclusiveOrMarried(ws, actor.ID)
	overworked := actorPC.BandwidthUsed > actorPC.BandwidthCap || (ws.Focus == kernel.FocusGrindCareer && !actorCounseling)
	if exclPartnerID != 0 {
		if overworked {
			soc.NeglectStreakMonths++
		} else if soc.NeglectStreakMonths > 0 {
			soc.NeglectStreakMonths--
		}
	} else {
		soc.NeglectStreakMonths = 0
	}

	finDistress := actorPC.BankruptUntilTick > ws.Clock.Tick ||
		actorPC.UpkeepShortfallStreak >= 2 ||
		actorPC.UnemployedMonths >= 6

	employed := false
	if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); okC && car.EmployerID != 0 {
		employed = true
	}
	ownsBiz := false
	for _, pe := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if bEnt := ws.Entities.Get(pe.To); bEnt != nil && bEnt.Alive && bEnt.Kind == kernel.KindBusiness {
			ownsBiz = true
			break
		}
	}
	hasYoungChild := false
	for _, ce := range ws.Graph.Outgoing(actor.ID, kernel.RelChild) {
		if ch := ws.Entities.Get(ce.To); ch != nil && ch.Alive {
			if cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](ch, ctx.Components, modern.CompPerson); okC && cpc.AgeYears < 6 {
				hasYoungChild = true
				break
			}
		}
	}

	sc := modern.StorytellerConfigFor(ws.StorytellerPreset)
	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}

	var partnerEdges []*kernel.Relation
	activePartnerIDs := make(map[kernel.EntityID]bool)
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
		for _, e := range slices.Clone(ws.Graph.Outgoing(actor.ID, kind)) {
			if rel := ws.Graph.Get(e.ID); rel != nil {
				partnerEdges = append(partnerEdges, rel)
				st := modern.RelationStage(rel)
				other := ws.Entities.Get(rel.OtherEnd(actor.ID))
				if other != nil && other.Alive && st != modern.StageDivorced && st != modern.StageWidowed && st != modern.StageBrokenUp {
					activePartnerIDs[other.ID] = true
				}
			}
		}
	}
	if len(soc.ActiveDisputes) > 0 {
		for _, d := range slices.Clone(soc.ActiveDisputes) {
			if !activePartnerIDs[d.PartnerID] {
				soc.ActiveDisputes = modern.RemoveDispute(soc.ActiveDisputes, d.PartnerID)
			}
		}
	}

	for _, rel := range partnerEdges {
		other := ws.Entities.Get(rel.OtherEnd(actor.ID))
		if other == nil || !other.Alive {
			continue
		}
		stage := modern.RelationStage(rel)
		if stage == modern.StageDivorced || stage == modern.StageWidowed || stage == modern.StageBrokenUp {
			continue
		}
		if rel.Meta == nil {
			rel.Meta = make(map[string]float64)
		}
		otherPC, hasOPC, _ := kernel.GetComponent[modern.PersonComponent](other, ctx.Components, modern.CompPerson)
		if !hasOPC {
			continue
		}

		counseling := actorCounseling || kernel.Tick(rel.Meta[modern.MetaCounselingUntil]) > ws.Clock.Tick
		committed := (rel.Kind == kernel.RelSpouse && stage != modern.StageSeparated) ||
			(rel.Kind == kernel.RelCivilPartner && stage != modern.StageSeparated) ||
			(rel.Kind == kernel.RelPartner && (stage == modern.StageExclusive || stage == modern.StageCohabiting || stage == modern.StageEngaged))

		// 1. Active Counseling healing.
		if counseling {
			rel.Meta[modern.MetaStrain] = kernel.Clamp(rel.Meta[modern.MetaStrain]-4.0, 0, 100)
			rel.Strength = kernel.Clamp(rel.Strength+1.5, 0, 100)
		}

		// 2. Workaholism & neglect driver (scaled by country CrudeDivorceRate + log-logistic union-duration curve & education gradient).
		divMult := 1.0
		if resCty := ws.Entities.Get(actorPC.ResidenceCountryID); resCty != nil {
			if rCC, okCC, _ := kernel.BorrowComponent[modern.CountryComponent](resCty, ctx.Components, modern.CompCountry); okCC {
				_, divMult = modern.DeriveMarriageDivorceRateMults(rCC.CrudeMarriageRate, rCC.CrudeDivorceRate)
			}
		}
		// CDC NSFG log-logistic duration hazard: rises Years 1-3, peaks Years 4-7 ("seven-year itch"), declines after Year 15.
		unionMonths := int(ws.Clock.Tick - rel.CreatedAt)
		durMult := 1.0
		switch {
		case unionMonths >= 36 && unionMonths <= 96:
			durMult = 1.25
		case unionMonths >= 180:
			durMult = 0.72
		}
		if len(actorPC.EarnedDegrees) > 0 || actor.BaseStats["core:stat:education"] >= 65 {
			durMult *= 0.85 // higher-education marital stability gradient
		}
		divMult *= durMult
		if committed && soc.NeglectStreakMonths >= 4 && !counseling {
			rel.Meta[modern.MetaStrain] = kernel.Clamp(rel.Meta[modern.MetaStrain]+4.5*divMult, 0, 100)
			rel.Meta[modern.MetaRomance] = kernel.Clamp(rel.Meta[modern.MetaRomance]-1.8, 0, 100)
			if rel.Meta[modern.MetaStrain] >= 50 &&
				len(ws.PendingInterrupts) == 0 &&
				ws.StoryletCooldowns[modern.StoryletRomanceWorkaholicNeglect] <= ws.Clock.Tick &&
				ws.StoryletCooldowns["__global_narrative"] <= ws.Clock.Tick {
				ws.StoryletCooldowns[modern.StoryletRomanceWorkaholicNeglect] = ws.Clock.Tick + 24
				ws.StoryletCooldowns["__global_narrative"] = ws.Clock.Tick + sc.NarrativeGapTicks
				ws.EnqueueInterrupt(kernel.PendingInterrupt{
					ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletRomanceWorkaholicNeglect, ws.Clock.Tick),
					StoryletID: modern.StoryletRomanceWorkaholicNeglect,
					Tick:       ws.Clock.Tick,
					PhaseOrder: int(kernel.PhasePlayer),
					EventSeq:   ws.NextEventSeq(),
					TargetID:   other.ID,
					Title:      kernel.NewTextRef("modern.story.romance_workaholic_neglect.title", nil),
					Body:       kernel.NewTextRef("modern.story.romance_workaholic_neglect.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(other.ID)}),
					Choices: []kernel.InterruptChoice{
						{ID: "rebalance_hours", Label: kernel.NewTextRef("modern.story.romance_workaholic_neglect.choice_rebalance", nil)},
						{ID: "compensatory_getaway", Label: kernel.NewTextRef("modern.story.romance_workaholic_neglect.choice_getaway", nil)},
						{ID: "prioritize_career", Label: kernel.NewTextRef("modern.story.romance_workaholic_neglect.choice_career", nil)},
					},
				})
			}
		}

		// 3. Long-distance (LDR) strain driver & crossroads interrupt.
		isLDR := otherPC.ResidenceCityID != 0 && actorPC.ResidenceCityID != 0 &&
			otherPC.ResidenceCityID != actorPC.ResidenceCityID && stage != modern.StageSeparated
		if isLDR {
			modern.SetRelationTag(rel, "ldr")
			rel.Meta[modern.MetaLDRMonths] += 1.0
			decayMult := 1.0
			if hasLiveLDRTravelContract || rel.Meta[modern.MetaLDRTravelActive] > 0 {
				decayMult = 0.45
			}
			rel.Meta[modern.MetaStrain] = kernel.Clamp(rel.Meta[modern.MetaStrain]+3.5*decayMult, 0, 100)
			rel.Meta[modern.MetaRomance] = kernel.Clamp(rel.Meta[modern.MetaRomance]-1.5*decayMult, 0, 100)
			if rel.Meta[modern.MetaLDRMonths] >= 12 &&
				len(ws.PendingInterrupts) == 0 &&
				ws.StoryletCooldowns[modern.StoryletRomanceLDRCrossroads] <= ws.Clock.Tick &&
				ws.StoryletCooldowns["__global_narrative"] <= ws.Clock.Tick {
				ws.StoryletCooldowns[modern.StoryletRomanceLDRCrossroads] = ws.Clock.Tick + 24
				ws.StoryletCooldowns["__global_narrative"] = ws.Clock.Tick + sc.NarrativeGapTicks
				ws.EnqueueInterrupt(kernel.PendingInterrupt{
					ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletRomanceLDRCrossroads, ws.Clock.Tick),
					StoryletID: modern.StoryletRomanceLDRCrossroads,
					Tick:       ws.Clock.Tick,
					PhaseOrder: int(kernel.PhasePlayer),
					EventSeq:   ws.NextEventSeq(),
					TargetID:   other.ID,
					Title:      kernel.NewTextRef("modern.story.romance_ldr_crossroads.title", nil),
					Body:       kernel.NewTextRef("modern.story.romance_ldr_crossroads.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(other.ID)}),
					Choices: []kernel.InterruptChoice{
						{ID: "plan_relocation", Label: kernel.NewTextRef("modern.story.romance_ldr_crossroads.choice_relocate", nil)},
						{ID: "ldr_travel_visits", Label: kernel.NewTextRef("modern.story.romance_ldr_crossroads.choice_travel", nil)},
						{ID: "end_amicably", Label: kernel.NewTextRef("modern.story.romance_ldr_crossroads.choice_end", nil)},
					},
				})
			}
		} else if modern.HasRelationTag(rel, "ldr") {
			modern.RemoveRelationTag(rel, "ldr")
			rel.Meta[modern.MetaLDRMonths] = 0
		}

		// 4. Financial distress strain driver.
		if committed && finDistress {
			finMult := 1.0
			switch modern.NormalizeFinanceMode(soc.HouseholdFinanceMode) {
			case modern.FinanceModeJointPool:
				finMult = 1.5
			default:
				if modern.HasTrait(otherPC.Traits, modern.TraitLoyal) || modern.HasTrait(otherPC.Traits, modern.TraitFrugal) {
					finMult = 0.6
				}
			}
			rel.Meta[modern.MetaStrain] = kernel.Clamp(rel.Meta[modern.MetaStrain]+5.0*finMult, 0, 100)
			if len(ws.PendingInterrupts) == 0 &&
				ws.StoryletCooldowns[modern.StoryletRomanceFinancialStrain] <= ws.Clock.Tick &&
				ws.StoryletCooldowns["__global_narrative"] <= ws.Clock.Tick {
				ws.StoryletCooldowns[modern.StoryletRomanceFinancialStrain] = ws.Clock.Tick + 18
				ws.StoryletCooldowns["__global_narrative"] = ws.Clock.Tick + sc.NarrativeGapTicks
				ws.EnqueueInterrupt(kernel.PendingInterrupt{
					ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletRomanceFinancialStrain, ws.Clock.Tick),
					StoryletID: modern.StoryletRomanceFinancialStrain,
					Tick:       ws.Clock.Tick,
					PhaseOrder: int(kernel.PhasePlayer),
					EventSeq:   ws.NextEventSeq(),
					TargetID:   other.ID,
					Title:      kernel.NewTextRef("modern.story.romance_financial_strain.title", nil),
					Body:       kernel.NewTextRef("modern.story.romance_financial_strain.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(other.ID)}),
					Choices: []kernel.InterruptChoice{
						{ID: "frugal_budget_together", Label: kernel.NewTextRef("modern.story.romance_financial_strain.choice_frugal", nil)},
						{ID: "draw_savings_cushion", Label: kernel.NewTextRef("modern.story.romance_financial_strain.choice_cushion", nil)},
						{ID: "argue_over_spending", Label: kernel.NewTextRef("modern.story.romance_financial_strain.choice_argue", nil)},
					},
				})
			}
		}

		// 5. Voluntary idle Partner-Supported strain trade-off.
		if committed && modern.NormalizeFinanceMode(soc.HouseholdFinanceMode) == modern.FinanceModePartnerSupported &&
			soc.FinanceSupporterID == other.ID &&
			!employed && !ownsBiz && actorPC.EnrolledDegree == "" && !hasYoungChild {
			idleStrain := 2.0
			if modern.HasTrait(otherPC.Traits, modern.TraitFrugal) || modern.HasTrait(otherPC.Traits, modern.TraitAmbitious) {
				idleStrain = 3.5
			}
			rel.Meta[modern.MetaStrain] = kernel.Clamp(rel.Meta[modern.MetaStrain]+idleStrain, 0, 100)
		}

		// 6. ActiveDisputes opening & severity escalation.
		if disp, hasDisp := modern.GetDisputeForPartner(soc.ActiveDisputes, other.ID); hasDisp {
			lastEsc := disp.LastEscalatedTick
			if lastEsc == 0 {
				lastEsc = disp.CreatedTick
			}
			if stage != modern.StageSeparated && ws.Clock.Tick >= lastEsc+4 && disp.Severity < 3 {
				disp.Severity++
				disp.LastEscalatedTick = ws.Clock.Tick
				soc.ActiveDisputes = modern.UpsertDispute(soc.ActiveDisputes, disp)
				rel.Meta[modern.MetaStrain] = kernel.Clamp(rel.Meta[modern.MetaStrain]+3.0, 0, 100)
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.dispute_escalated", map[string]kernel.ParamValue{
					"Target":   kernel.EntityParam(other.ID),
					"Severity": kernel.IntParam(int64(disp.Severity)),
				}), nil)
			}
		} else if rel.Meta[modern.MetaStrain] >= 38 &&
			stage != modern.StageSeparated &&
			soc.ActionCooldowns[fmt.Sprintf("dispute:%d", other.ID)] <= ws.Clock.Tick {
			pAnn := kernel.Clamp(0.35+(rel.Meta[modern.MetaStrain]-38.0)*0.015, 0.35, 0.90)
			pTick := modern.AnnualToTickHazard(pAnn, tpy)
			if kernel.SplitRNG(ws.Seed, "dispute_open", other.ID, ws.Clock.Tick).Float64() < pTick {
				topic := modern.DisputeTopicValuesTraits
				switch {
				case finDistress:
					topic = modern.DisputeTopicFinances
				case soc.NeglectStreakMonths >= 4:
					topic = modern.DisputeTopicNeglect
				case kernel.Tick(rel.Meta[modern.MetaBetrayalScarUntil]) > ws.Clock.Tick:
					topic = modern.DisputeTopicInfidelityAftermath
				}
				soc.ActiveDisputes = modern.UpsertDispute(soc.ActiveDisputes, modern.DisputeState{
					ID:          fmt.Sprintf("disp_%d_%d", other.ID, ws.Clock.Tick),
					PartnerID:   other.ID,
					Topic:       topic,
					Severity:    1,
					CreatedTick: ws.Clock.Tick,
				})
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.dispute_opened", map[string]kernel.ParamValue{
					"Target": kernel.EntityParam(other.ID),
					"Topic":  kernel.RefParam(kernel.NewTextRef("modern.dispute.topic."+topic, nil)),
				}), nil)
				if len(ws.PendingInterrupts) == 0 && ws.StoryletCooldowns[modern.StoryletRomanceActiveDispute] <= ws.Clock.Tick {
					ws.StoryletCooldowns[modern.StoryletRomanceActiveDispute] = ws.Clock.Tick + 6
					ws.EnqueueInterrupt(kernel.PendingInterrupt{
						ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletRomanceActiveDispute, ws.Clock.Tick),
						StoryletID: modern.StoryletRomanceActiveDispute,
						Tick:       ws.Clock.Tick,
						PhaseOrder: int(kernel.PhasePlayer),
						EventSeq:   ws.NextEventSeq(),
						TargetID:   other.ID,
						Title:      kernel.NewTextRef("modern.story.romance_active_dispute.title", nil),
						Body:       kernel.NewTextRef("modern.story.romance_active_dispute.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(other.ID)}),
						Choices: []kernel.InterruptChoice{
							{ID: "compromise_repair", Label: kernel.NewTextRef("modern.story.romance_active_dispute.choice_compromise", nil)},
							{ID: "talk_apologize", Label: kernel.NewTextRef("modern.story.romance_active_dispute.choice_talk", nil)},
							{ID: "separate_escalate", Label: kernel.NewTextRef("modern.story.romance_active_dispute.choice_separate", nil)},
						},
					})
				}
			}
		}

		// 7. Infidelity / Temptation (strictly zero when healthy).
		if committed {
			pInf := modern.ComputeMonthlyInfidelityHazard(
				rel.Meta[modern.MetaStrain],
				rel.Meta[modern.MetaRomance],
				rel.Strength,
				int(rel.Meta[modern.MetaLDRMonths]),
				otherPC.Traits,
				int(tpy),
			)
			if counseling {
				pInf *= 0.5
			}
			if pInf > 0 && len(ws.PendingInterrupts) == 0 && ws.StoryletCooldowns["__global_narrative"] <= ws.Clock.Tick {
				if kernel.SplitRNG(ws.Seed, "romance_infidelity", other.ID, ws.Clock.Tick).Float64() < pInf {
					if kernel.SplitRNG(ws.Seed, "romance_infidelity_dir", actor.ID, ws.Clock.Tick).IntN(2) == 0 &&
						ws.StoryletCooldowns[modern.StoryletRomanceTemptation] <= ws.Clock.Tick {
						ws.StoryletCooldowns[modern.StoryletRomanceTemptation] = ws.Clock.Tick + 48
						ws.StoryletCooldowns["__global_narrative"] = ws.Clock.Tick + sc.NarrativeGapTicks
						ws.EnqueueInterrupt(kernel.PendingInterrupt{
							ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletRomanceTemptation, ws.Clock.Tick),
							StoryletID: modern.StoryletRomanceTemptation,
							Tick:       ws.Clock.Tick,
							PhaseOrder: int(kernel.PhasePlayer),
							EventSeq:   ws.NextEventSeq(),
							TargetID:   other.ID,
							Title:      kernel.NewTextRef("modern.story.romance_temptation.title", nil),
							Body:       kernel.NewTextRef("modern.story.romance_temptation.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(other.ID)}),
							Choices: []kernel.InterruptChoice{
								{ID: "stay_faithful", Label: kernel.NewTextRef("modern.story.romance_temptation.choice_faithful", nil)},
								{ID: "confess_counseling", Label: kernel.NewTextRef("modern.story.romance_temptation.choice_counseling", nil)},
								{ID: "cross_the_line", Label: kernel.NewTextRef("modern.story.romance_temptation.choice_betray", nil)},
							},
						})
					} else if ws.StoryletCooldowns[modern.StoryletRomanceBetrayalDiscovered] <= ws.Clock.Tick {
						ws.StoryletCooldowns[modern.StoryletRomanceBetrayalDiscovered] = ws.Clock.Tick + 48
						ws.StoryletCooldowns["__global_narrative"] = ws.Clock.Tick + sc.NarrativeGapTicks
						ws.EnqueueInterrupt(kernel.PendingInterrupt{
							ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletRomanceBetrayalDiscovered, ws.Clock.Tick),
							StoryletID: modern.StoryletRomanceBetrayalDiscovered,
							Tick:       ws.Clock.Tick,
							PhaseOrder: int(kernel.PhasePlayer),
							EventSeq:   ws.NextEventSeq(),
							TargetID:   other.ID,
							Title:      kernel.NewTextRef("modern.story.romance_betrayal_discovered.title", nil),
							Body:       kernel.NewTextRef("modern.story.romance_betrayal_discovered.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(other.ID)}),
							Choices: []kernel.InterruptChoice{
								{ID: "file_divorce_end", Label: kernel.NewTextRef("modern.story.romance_betrayal_discovered.choice_end", nil)},
								{ID: "counseling_repair", Label: kernel.NewTextRef("modern.story.romance_betrayal_discovered.choice_repair", nil)},
								{ID: "stay_for_stability", Label: kernel.NewTextRef("modern.story.romance_betrayal_discovered.choice_stability", nil)},
							},
						})
					}
				}
			}
		}

		// 8. Natural gentle strain cooling when no active stressors operate.
		if !counseling && !isLDR && !finDistress && soc.NeglectStreakMonths == 0 && stage != modern.StageSeparated && rel.Meta[modern.MetaStrain] > 0 {
			rel.Meta[modern.MetaStrain] = kernel.Clamp(rel.Meta[modern.MetaStrain]-0.5, 0, 100)
		}
	}

	return kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc)
}

func (s *System) syncAlimonyContracts(ctx *kernel.TickContext) {
	ws := ctx.State
	changed := false
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Kind != "alimony" {
			continue
		}
		recEnt := ws.Entities.Get(c.Payee)
		recDead := recEnt == nil || !recEnt.Alive
		recRemarried := false
		if !recDead {
			for _, spEdge := range ws.Graph.Outgoing(c.Payee, kernel.RelSpouse) {
				if sp := ws.Entities.Get(spEdge.OtherEnd(c.Payee)); sp != nil && sp.Alive {
					st := modern.RelationStage(spEdge)
					if st != modern.StageDivorced && st != modern.StageWidowed {
						recRemarried = true
						break
					}
				}
			}
		}
		if recDead || recRemarried {
			c.Active = false
			changed = true
			if c.Payer == ws.ActiveActorID || c.Payee == ws.ActiveActorID {
				ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.alimony_ended", nil), nil)
			}
		}
	}
	if changed {
		ws.Contracts.RebuildIndexes()
	}
}
