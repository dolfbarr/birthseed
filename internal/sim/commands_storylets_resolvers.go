package sim

import (
	"fmt"
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (e *Engine) resolveFamilyPovertyWorkPressure(ctx *kernel.TickContext, choiceID string) {
	ws := ctx.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return
	}
	switch choiceID {
	case "take_teen_work":
		pc.ActiveSideHustle = modern.SideHustleTeenPartTime
		pc.TeenWorkRemitShare = 0.50
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)
		adjustRelKindStrength(ws, actor.ID, kernel.RelParent, 4)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.side_hustle_changed", map[string]kernel.ParamValue{
			"Hustle": kernel.RefParam(kernel.NewTextRef("modern.hustle."+modern.SideHustleTeenPartTime, nil)),
		}), nil)
	case "refuse_stay_school":
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
		addSoftCapStatDelta(actor, pc, true, "core:stat:education", 2)
		adjustRelKindStrength(ws, actor.ID, kernel.RelParent, -4)
	case "seek_aid_stipend":
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		shield := modern.WelfarePolicyFor(modern.EffectiveWelfareTier(cc)).FamilyPovertyShield
		multBps := int64(math.Round((0.50 + shield) * 1000))
		grant, _ := kernel.MulDiv(scaledWage/4, multBps, 1000)
		if grant < 25_000 {
			grant = 25_000
		}
		payer := cc.TreasuryID
		if payer == 0 {
			payer = cc.HouseholdPoolID
		}
		if payer != 0 && cc.Currency != "" {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, payer, actor.ID, cc.Currency, grant, "family:youth_aid_grant", true)
		}
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3, 0, 100)
		addSoftCapStatDelta(actor, pc, true, "core:stat:education", 1)
	}
	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
}

func (e *Engine) resolveEmergencyOutreachRescue(ctx *kernel.TickContext, choiceID string) {
	ws := ctx.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return
	}
	switch choiceID {
	case "accept_clinic_aid":
		actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+14, 0, 100)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-6, 0, 100)
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.emergency_outreach_rescue", nil), nil)
	case "accept_caseworker_plan":
		actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+6, 0, 100)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3, 0, 100)
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+2, -100, 100)
		pc.JobSearchActive = true
		pc.NotSeekingJob = false
		if pc.WelfareProgram == "" || pc.WelfareMonthsLeft <= 0 {
			pol := modern.WelfarePolicyFor(modern.EffectiveWelfareTier(cc))
			citOrPR := modern.IsCitizenOrPermanentResident(pc, cc.ISO3, ws.Clock.Tick)
			scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
			if monthly := modern.ComputeSocialAssistMonthly(pol, scaledWage, citOrPR); monthly > 0 {
				payer := cc.TreasuryID
				if payer == 0 {
					payer = cc.HouseholdPoolID
				}
				if payer != 0 && cc.Currency != "" {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, payer, actor.ID, cc.Currency, monthly, "welfare:"+modern.WelfareProgramBasicAid, true)
				}
				pc.WelfareProgram = modern.WelfareProgramBasicAid
				pc.WelfareMonthsLeft = 5
				pc.WelfareMonthlyLocal = monthly
				pc.WelfareCurrency = cc.Currency
				pc.WelfareCountryID = pc.ResidenceCountryID
			}
		}
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.emergency_outreach_rescue", nil), nil)
	default: // decline_aid
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2, 0, 100)
	}
	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
}

func (e *Engine) resolveBereavementMourning(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor, pc, _, _, err := e.activeActorContext(ws)
	if err != nil {
		return
	}
	switch choiceID {
	case "leave":
		ws.Focus = kernel.FocusRecover
		if until := ws.Clock.Tick + 3; until > pc.TherapyBufferUntilTick {
			pc.TherapyBufferUntilTick = until
		}
		ctx.Bus.Emit(kernel.Event{
			Type:     modern.EventReliefShock,
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextEventSeq(),
			SourceID: actor.ID,
			Payload: modern.ReliefShockPayload{
				PersonID: actor.ID,
				Key:      "bereavement_leave",
				Shock: modern.ReliefEventShock{
					ID:             "bereavement_leave",
					ImmediateDelta: -6.0,
					AfterglowPeak:  -4.0,
					HalfLifeMonths: 2.0,
					MaxMonths:      4,
					Source:         kernel.NewTextRef("modern.delta.stress", nil),
				},
			},
		})
	case "family":
		for _, rk := range []string{kernel.RelParent, kernel.RelSibling, kernel.RelSpouse, kernel.RelChild} {
			adjustRelKindStrength(ws, actor.ID, rk, 6)
		}
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-4, 0, 100)
		ctx.Bus.Emit(kernel.Event{
			Type:     modern.EventReliefShock,
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextEventSeq(),
			SourceID: actor.ID,
			Payload: modern.ReliefShockPayload{
				PersonID: actor.ID,
				Key:      "bereavement_family",
				Shock: modern.ReliefEventShock{
					ID:             "bereavement_family",
					ImmediateDelta: -4.0,
					AfterglowPeak:  -3.0,
					HalfLifeMonths: 2.0,
					MaxMonths:      3,
					Source:         kernel.NewTextRef("modern.delta.stress", nil),
				},
			},
		})
	case "work":
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+5, 0, 100)
		actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]-2, 0, 100)
		addCopingTrait(&pc, modern.CopingWorkaholicNumbing)
	}
	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
	if intr.TargetID != 0 && pc.AgeYears >= 16 && pc.LegalStatus != modern.LegalStatusIncarcerated && !hasPendingStoryletSim(ws, modern.StoryletFuneralRites) {
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletFuneralRites, intr.TargetID, ws.Clock.Tick),
			StoryletID: modern.StoryletFuneralRites,
			Tick:       ws.Clock.Tick,
			PhaseOrder: int(kernel.PhasePlayer),
			EventSeq:   ws.NextEventSeq(),
			TargetID:   intr.TargetID,
			Title:      kernel.NewTextRef("modern.story.funeral_rites.title", map[string]kernel.ParamValue{"Target": kernel.EntityParam(intr.TargetID)}),
			Body:       kernel.NewTextRef("modern.story.funeral_rites.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(intr.TargetID)}),
			Choices: []kernel.InterruptChoice{
				{ID: "simple_memorial", Label: kernel.NewTextRef("modern.story.funeral_rites.choice_simple", nil)},
				{ID: "religious_funeral", Label: kernel.NewTextRef("modern.story.funeral_rites.choice_religious", nil)},
				{ID: "celebration_of_life", Label: kernel.NewTextRef("modern.story.funeral_rites.choice_celebration", nil)},
			},
		})
	}
}

func (e *Engine) resolveStressBreak(ctx *kernel.TickContext, tier int, choiceID string) {
	ws := ctx.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return
	}
	switch tier {
	case 1:
		switch choiceID {
		case "adaptive":
			adaptPool := []string{modern.CopingJournaling, modern.CopingExerciseOutlet, modern.CopingConfidant}
			picked := adaptPool[kernel.SplitRNG(ws.Seed, "stress_coping_adapt", actor.ID, ws.Clock.Tick).IntN(len(adaptPool))]
			addCopingTrait(&pc, picked)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-8, 0, 100)
			ws.Focus = kernel.FocusRecover
		case "maladaptive":
			malPool := []string{modern.CopingComfortSpending, modern.CopingSubstanceUse, modern.CopingWorkaholicNumbing}
			picked := malPool[kernel.SplitRNG(ws.Seed, "stress_coping_mal", actor.ID, ws.Clock.Tick).IntN(len(malPool))]
			addCopingTrait(&pc, picked)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-12, 0, 100)
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]-3, 0, 100)
		case "stoic":
			addCopingTrait(&pc, modern.CopingCynicalDetachment)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-4, 0, 100)
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]-2, 0, 100)
		}
	case 2:
		switch choiceID {
		case "leave":
			ws.Focus = kernel.FocusRecover
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-14, 0, 100)
			pc.JobSearchActive = false
			if until := ws.Clock.Tick + 6; until > pc.TherapyBufferUntilTick {
				pc.TherapyBufferUntilTick = until
			}
		case "retreat":
			scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
			fee := (scaledWage * 3) / 4
			if cc.HouseholdPoolID != 0 && cc.Currency != "" && fee > 0 {
				depth := city.MonthlyDepthUSD
				if depth <= 0 {
					depth = 1_000_000_000
				}
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, fee, depth, "health:stress_retreat")
			}
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-22, 0, 100)
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+6, 0, 100)
			if until := ws.Clock.Tick + 6; until > pc.TherapyBufferUntilTick {
				pc.TherapyBufferUntilTick = until
			}
		case "push":
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]-6, 0, 100)
			if until := ws.Clock.Tick + 6; until > pc.HealthNeglectUntilTick {
				pc.HealthNeglectUntilTick = until
			}
			addCopingTrait(&pc, modern.CopingWorkaholicNumbing)
		}
	default:
		ws.Focus = kernel.FocusRecover
		pc.ActiveSideHustle = ""
		pc.SideHustleMonths = 0
		pc.TeenWorkRemitShare = 0
		if until := ws.Clock.Tick + 6; until > pc.TherapyBufferUntilTick {
			pc.TherapyBufferUntilTick = until
		}
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-8, 0, 100)
	}
	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
}

func (e *Engine) applyStoryletExtendedHooks(ctx *kernel.TickContext, actor *kernel.Entity, chosen *modern.StoryletChoiceDef) {
	if ctx == nil || ctx.State == nil || actor == nil || !actor.Alive || chosen == nil {
		return
	}
	ws := ctx.State
	if chosen.RelStrengthDelta != 0 && ws.Graph != nil {
		for _, rk := range []string{
			kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner,
			kernel.RelParent, kernel.RelChild, kernel.RelFriend,
		} {
			adjustRelKindStrength(ws, actor.ID, rk, chosen.RelStrengthDelta)
		}
	}
	if chosen.EmitReliefShock != "" && ctx.Bus != nil {
		if shock, ok := modern.ReliefShockForStoryletPreset(chosen.EmitReliefShock); ok {
			ctx.Bus.Emit(kernel.Event{
				Type:     modern.EventReliefShock,
				Tick:     ws.Clock.Tick,
				Seq:      ws.NextEventSeq(),
				SourceID: actor.ID,
				Payload: modern.ReliefShockPayload{
					PersonID: actor.ID,
					Key:      "storylet:" + chosen.EmitReliefShock,
					Shock:    shock,
				},
			})
		}
	}
	if (chosen.PropertyConditionDelta != 0 || chosen.BusinessProdDelta != 0) && ws.Graph != nil {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			target := ws.Entities.Get(edge.To)
			if target == nil || !target.Alive {
				continue
			}
			if chosen.PropertyConditionDelta != 0 && target.Kind == kernel.KindProperty {
				if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](target, e.Components, modern.CompProperty); ok {
					if prop.Condition <= 0 {
						prop.Condition = 100
					}
					prop.Condition = clampFloat(prop.Condition+chosen.PropertyConditionDelta, 20, 100)
					_ = kernel.SetComponent(target, e.Components, modern.CompProperty, prop)
				}
			}
			if chosen.BusinessProdDelta != 0 && (target.Kind == kernel.KindBusiness || target.Kind == kernel.KindFirm) {
				if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](target, e.Components, modern.CompFirm); ok {
					if fc.Productivity <= 0 {
						fc.Productivity = 1.0
					}
					fc.Productivity = clampFloat(fc.Productivity+chosen.BusinessProdDelta, 0.25, 2.50)
					_ = kernel.SetComponent(target, e.Components, modern.CompFirm, fc)
				}
			}
		}
	}
	// v2.4.0 Secrets parity: mirror ambient SeedSecretKind / SecretEvidenceDelta onto critical storylets.
	if chosen.SeedSecretKind != "" || chosen.SecretEvidenceDelta != 0 {
		storeEnt, sc := modern.FindOrCreateSecretsStore(ws, e.Components)
		if chosen.SeedSecretKind != "" {
			modern.UpsertSecret(&sc, modern.SecretRecord{
				SubjectID:        actor.ID,
				Kind:             chosen.SeedSecretKind,
				Severity:         55,
				EvidenceStrength: kernel.Clamp(40+chosen.SecretEvidenceDelta, 10, 100),
				CreatedTick:      ws.Clock.Tick,
			})
		} else if chosen.SecretEvidenceDelta != 0 {
			for i := range sc.Secrets {
				if sc.Secrets[i].ExposedTick == 0 && sc.Secrets[i].SubjectID == actor.ID {
					sc.Secrets[i].EvidenceStrength = kernel.Clamp(sc.Secrets[i].EvidenceStrength+chosen.SecretEvidenceDelta, 0, 100)
					break
				}
			}
		}
		_ = kernel.SetComponent(storeEnt, e.Components, modern.CompSecrets, sc)
	}
	// v2.4.0 Mod SDK declarative tag & chain verbs (F5).
	if len(chosen.AddTags) > 0 {
		if actor.Tags == nil {
			actor.Tags = make(map[string]bool, len(chosen.AddTags))
		}
		for _, tag := range chosen.AddTags {
			if t := strings.TrimSpace(tag); t != "" {
				actor.Tags[t] = true
			}
		}
	}
	if len(chosen.RemoveTags) > 0 && actor.Tags != nil {
		for _, tag := range chosen.RemoveTags {
			if t := strings.TrimSpace(tag); t != "" {
				delete(actor.Tags, t)
			}
		}
	}
	if chosen.ChainStoryletID != "" && e.Bundle != nil {
		if nextSt, ok := e.Bundle.Storylets[chosen.ChainStoryletID]; ok {
			if chosen.ChainDelayTicks > 0 {
				if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okPC {
					pc.PendingStoryletChains = append(pc.PendingStoryletChains, modern.ScheduledStoryletChain{
						StoryletID:  nextSt.ID,
						TriggerTick: ws.Clock.Tick + kernel.Tick(chosen.ChainDelayTicks),
					})
					_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
				}
			} else if nextSt.Critical {
				dup := false
				for _, pi := range ws.PendingInterrupts {
					if pi.StoryletID == nextSt.ID {
						dup = true
						break
					}
				}
				if !dup {
					choices := make([]kernel.InterruptChoice, 0, len(nextSt.Choices))
					for _, ch := range nextSt.Choices {
						choices = append(choices, kernel.InterruptChoice{
							ID:    ch.ID,
							Label: kernel.NewTextRef(ch.LabelKey, nil),
						})
					}
					ws.EnqueueInterrupt(kernel.PendingInterrupt{
						ID:         fmt.Sprintf("intr_%s_%d_%d", nextSt.ID, ws.Clock.Tick, ws.NextEventSeq()),
						StoryletID: nextSt.ID,
						Tick:       ws.Clock.Tick,
						PhaseOrder: int(kernel.PhasePlayer),
						EventSeq:   ws.NextEventSeq(),
						Title:      kernel.NewTextRef(nextSt.TitleKey, nil),
						Body:       kernel.NewTextRef(nextSt.BodyKey, nil),
						Choices:    choices,
					})
				}
			} else if len(nextSt.Choices) > 0 {
				ctx.RecordChronicle(nextSt.Category, kernel.NewTextRef(nextSt.BodyKey, nil), nil)
			}
		}
	}
}

func (e *Engine) disasterInterruptCostLocal(ws *kernel.WorldState, storyletID, choiceID string) (kernel.Amount, kernel.ResourceID, kernel.EntityID) {
	if e == nil || ws == nil || (storyletID != modern.StoryletDisasterStrike && storyletID != modern.StoryletDisasterTsunamiEvac) {
		return 0, "", 0
	}
	if choiceID != "evacuate" {
		return 0, "", 0
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return 0, "", 0
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return 0, "", 0
	}
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cEnt == nil {
		return 0, "", 0
	}
	cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
	if !hasCC || cc.HouseholdPoolID == 0 || cc.Currency == "" {
		return 0, "", 0
	}
	fx := ws.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	localAmt := modern.ScaleUSDReal2026ToLocal(35_000, modern.USCPIIndex(ws, e.Components), fx)
	if localAmt < 100 {
		localAmt = 100
	}
	return localAmt, cc.Currency, cc.HouseholdPoolID
}

func (e *Engine) resolveDisasterStoryletChoice(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	if e == nil || ctx == nil || ctx.State == nil {
		return
	}
	ws := ctx.State
	actor, pc, _, cc, err := e.activeActorContext(ws)
	if err != nil {
		return
	}
	switch choiceID {
	case "evacuate":
		if cost, ccy, poolID := e.disasterInterruptCostLocal(ws, intr.StoryletID, choiceID); cost > 0 && poolID != 0 {
			_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, poolID, ccy, ccy, cost, 1_000_000_000, "disaster:evacuate")
		}
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-4.0, 0, 100)
		hpBoost := 2.0
		if intr.StoryletID == modern.StoryletDisasterTsunamiEvac {
			hpBoost = 3.0
		}
		actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+hpBoost, 0, 100)
	case "shelter_rebuild":
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-1.5, 0, 100)
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			target := ws.Entities.Get(edge.To)
			if target == nil || !target.Alive || target.Kind != kernel.KindProperty {
				continue
			}
			if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](target, e.Components, modern.CompProperty); ok && prop.CityID == pc.ResidenceCityID {
				if prop.Condition <= 0 {
					prop.Condition = 100
				}
				prop.Condition = clampFloat(prop.Condition+3.0, 20, 100)
				_ = kernel.SetComponent(target, e.Components, modern.CompProperty, prop)
			}
		}
	case "mutual_aid":
		addSoftCapStatDelta(actor, pc, true, "core:stat:reputation", 2.5)
		adjustRelKindStrength(ws, actor.ID, kernel.RelFriend, 2.0)
		if ctx.Bus != nil {
			if shock, ok := modern.ReliefShockForStoryletPreset("community_bond"); ok {
				ctx.Bus.Emit(kernel.Event{
					Type:     modern.EventReliefShock,
					Tick:     ws.Clock.Tick,
					Seq:      ws.NextEventSeq(),
					SourceID: actor.ID,
					Payload: modern.ReliefShockPayload{
						PersonID: actor.ID,
						Key:      "disaster:mutual_aid",
						Shock:    shock,
					},
				})
			}
		}
	}
	_ = cc
}
