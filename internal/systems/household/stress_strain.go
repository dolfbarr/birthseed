package household

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// ApplyV0102StressTick runs monthly v0.10.2 stress accumulation, OU recovery homeostasis,
// capped afterglow & durable-item ModifierStack syncing, cardiovascular wear, and 3-tier Stress Breaks.
func ApplyV0102StressTick(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	in modern.OngoingStressInput,
	buf modern.PassiveStressBuffer,
) error {
	ws := ctx.State

	// Reset monthly relief caps at start of each tick evaluation.
	pc.MonthlyRepeatableReliefUsed = 0
	pc.MonthlyTotalReliefUsed = 0

	// Decay afterglows & repeatable channel habituation loads.
	var afterglowNet float64
	pc.ActiveAfterglows, afterglowNet = modern.DecayAfterglows(pc.ActiveAfterglows, ws.Clock.Tick)
	pc.ReliefUsage = modern.DecayReliefUsage(pc.ReliefUsage, 0.80)
	if !in.EmergencyHousing && !in.HasArrears {
		pc.CrisisAdaptation = math.Max(0.0, pc.CrisisAdaptation-0.04)
	}

	// Sync capped afterglow & durable-item stress modifiers onto ModifierStack.
	syncStressModifiers(ws, ent.ID, afterglowNet)

	stress := ent.BaseStats[statStress]
	health := ent.BaseStats[statHealth]
	healthWearMult := modern.HealthWearMult(pc.Innate, pc.CongenitalTraits)
	if pc.HealthNeglectUntilTick > ws.Clock.Tick {
		healthWearMult *= 1.50
		health = kernel.Clamp(health-0.35*healthWearMult, 0, 100)
	}

	out := modern.OngoingStressLoad(in)
	recMult := modern.EffectiveStressRecoverMult(pc.Innate, pc.CongenitalTraits, pc.EarnedTraits, pc.CopingTraits)
	gainMult := modern.StressGainMultWithEarned(pc.Innate, pc.CongenitalTraits, pc.EarnedTraits) * buf.BufferMult()

	if pc.BandwidthUsed > pc.BandwidthCap {
		pc.StrainLevel++
		overload := modern.BandwidthOverloadStress(pc.BandwidthUsed, pc.BandwidthCap, pc.Innate, pc.CongenitalTraits, pc.CrisisAdaptation) * buf.BufferMult()
		if in.ErgonomicOverloadRelief {
			overload *= 0.90
		}
		stress += overload
		if pc.StrainLevel >= 3 {
			// OECD/ILO sustained long-hours cardiovascular wear even before Stress hits 70.
			health = kernel.Clamp(health-0.35*healthWearMult, 0, 100)
			if !pc.ChronicBurnout {
				pc.ChronicBurnout = true
				burnTag := "burnout_debuff:" + strconv.FormatUint(uint64(ent.ID), 10)
				if err := ws.Modifiers.Add(kernel.Modifier{
					ID:       burnTag,
					EntityID: ent.ID,
					Stat:     statEfficiency,
					Op:       kernel.ModAdd,
					Value:    -0.25,
					Source:   kernel.NewTextRef("modern.cause.bandwidth_overload", nil),
				}); err != nil {
					return err
				}
				if ent.ID == ws.ActiveActorID {
					cause := kernel.NewTextRef("modern.cause.bandwidth_overload", nil)
					ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.burnout", nil), &cause)
				}
			}
		}
	} else {
		if pc.StrainLevel > 0 {
			pc.StrainLevel--
		}
		isRecovery := ws.Focus == kernel.FocusRecover
		if pc.RoutineAlloc != nil && modern.ValidateRoutineAlloc(*pc.RoutineAlloc) {
			isRecovery = modern.RoutineAllocIsRecoveryMode(pc.RoutineAlloc)
		}
		if ent.ID == ws.ActiveActorID && isRecovery {
			recoverFloor := math.Min(28.0, math.Max(out.WorkLifeAmbient*0.60, 4.0)) + out.NonSuppressibleFloor
			if stress > recoverFloor {
				dec := math.Min(4.5, (1.8+0.025*(stress-recoverFloor))*recMult)
				stress = math.Max(recoverFloor, stress-dec)
			}
			if stress < 70.0 && pc.LegalStatus != modern.LegalStatusIncarcerated {
				health += 0.5
			}
		} else {
			if stress > out.EffectiveTarget {
				dec := (0.55 + 0.025*(stress-out.EffectiveTarget)) * recMult
				if stress > math.Max(0, out.WorkLifeAmbient-10.0) {
					dec += buf.CappedMainEffect()
				}
				stress = math.Max(out.EffectiveTarget, stress-dec)
			} else if stress < out.EffectiveTarget {
				inc := (0.75 + 0.02*(out.EffectiveTarget-stress)) * gainMult
				stress = math.Min(out.EffectiveTarget, stress+inc)
			}
		}
	}

	stress = kernel.Clamp(stress, out.NonSuppressibleFloor, 100)
	health = kernel.Clamp(health, 0, 100)

	// Sustained high stress & Chronic Burnout accelerate monthly health wear down to a 25 HP non-lethal floor (AUD-11).
	// Stress/burnout drives productivity collapse, Allostatic Load, and acute medical flares rather than instant age-25 HP=0 death.
	applyStressOnlyHPWear := func(wear float64) {
		if health <= 25.0 || wear <= 0 {
			return
		}
		health = math.Max(25.0, health-wear*healthWearMult)
	}
	switch {
	case stress >= 95:
		wear := 2.2
		if pc.ChronicBurnout {
			wear += 0.8
		}
		applyStressOnlyHPWear(wear)
		if err := ws.Modifiers.Add(kernel.Modifier{
			ID:       "stress_debuff:" + strconv.FormatUint(uint64(ent.ID), 10),
			EntityID: ent.ID,
			Stat:     statEfficiency,
			Op:       kernel.ModAdd,
			Value:    -0.25,
			Source:   kernel.NewTextRef("modern.cause.bandwidth_overload", nil),
		}); err != nil {
			return err
		}
	case stress >= 85:
		wear := 1.4
		if pc.ChronicBurnout {
			wear += 0.6
		}
		applyStressOnlyHPWear(wear)
	case pc.ChronicBurnout:
		applyStressOnlyHPWear(0.9)
	case stress >= 70:
		applyStressOnlyHPWear(0.5)
	}
	if stress < 95 && ws.Modifiers.HasTarget(ent.ID, statEfficiency) {
		ws.Modifiers.RemoveByID("stress_debuff:" + strconv.FormatUint(uint64(ent.ID), 10))
	}

	ent.BaseStats[statStress] = kernel.Clamp(stress, 0, 100)
	ent.BaseStats[statHealth] = kernel.Clamp(health, 0, 100)

	effStress := ws.Modifiers.EvalEntity(ent.ID, statStress, ent.BaseStats[statStress], 0, 100, true)
	if pc.ChronicBurnout && effStress < 55.0 && (pc.StrainLevel == 0 || pc.BandwidthUsed <= pc.BandwidthCap) {
		pc.ChronicBurnout = false
		ws.Modifiers.RemoveByID("burnout_debuff:" + strconv.FormatUint(uint64(ent.ID), 10))
		if ent.ID == ws.ActiveActorID {
			ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.burnout_recovered", nil), nil)
		}
	}

	if ent.ID == ws.ActiveActorID && !hasPendingStressBreak(ws) {
		evaluateStressBreaks(ctx, ent, pc, effStress)
	}
	return nil
}

func syncStressModifiers(ws *kernel.WorldState, pid kernel.EntityID, afterglowNet float64) {
	hasTarget := ws.Modifiers.HasTarget(pid, statStress)
	if afterglowNet >= -0.01 && !hasTarget {
		return
	}
	pidStr := strconv.FormatUint(uint64(pid), 10)
	afterID := "afterglow:" + pidStr
	capID := "item_stress_cap:" + pidStr

	if afterglowNet < -0.01 {
		_ = ws.Modifiers.Add(kernel.Modifier{
			ID:       afterID,
			EntityID: pid,
			Stat:     statStress,
			Op:       kernel.ModAdd,
			Value:    afterglowNet,
			Source:   kernel.NewTextRef("modern.mod.afterglow", nil),
		})
	} else {
		ws.Modifiers.RemoveByID(afterID)
	}

	var itemSum float64
	if ws.Modifiers.HasTarget(pid, statStress) {
		ws.Modifiers.ForEachTarget(pid, statStress, func(m kernel.Modifier) bool {
			if m.ID == afterID || m.ID == capID || m.Op != kernel.ModAdd {
				return true
			}
			if strings.HasPrefix(m.ID, "item:") {
				itemSum += m.Value
			}
			return true
		})
	}
	if itemSum < modern.MaxItemStressModifier {
		_ = ws.Modifiers.Add(kernel.Modifier{
			ID:       capID,
			EntityID: pid,
			Stat:     statStress,
			Op:       kernel.ModAdd,
			Value:    modern.MaxItemStressModifier - itemSum,
			Source:   kernel.NewTextRef("modern.mod.item_stress_cap", nil),
		})
	} else if hasTarget {
		ws.Modifiers.RemoveByID(capID)
	}
}

func hasPendingStressBreak(ws *kernel.WorldState) bool {
	for _, intr := range ws.PendingInterrupts {
		if strings.HasPrefix(intr.StoryletID, "stress_break_tier_") {
			return true
		}
	}
	return false
}

func evaluateStressBreaks(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, effStress float64) {
	ws := ctx.State
	sinceLast := ws.Clock.Tick - pc.LastStressBreakTick
	hasFiredBefore := pc.LastStressBreakTick > 0

	switch {
	case effStress >= 95.0 && (!hasFiredBefore || pc.LastStressBreakTier < 3 || sinceLast >= 18):
		pc.LastStressBreakTick = ws.Clock.Tick
		pc.LastStressBreakTier = 3
		pc.CrisisAdaptation = modern.BumpCrisisAdaptation(pc.CrisisAdaptation, 0.35)
		pc.JobSearchActive = false
		ws.Focus = kernel.FocusRecover
		ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-30.0, 0, 100)
		ent.BaseStats[statHealth] = kernel.Clamp(ent.BaseStats[statHealth]-8.0, 0, 100)
		_ = ws.Modifiers.Add(kernel.Modifier{
			ID:        fmt.Sprintf("stress_break_eff:%d", ent.ID),
			EntityID:  ent.ID,
			Stat:      statEfficiency,
			Op:        kernel.ModAdd,
			Value:     -0.30,
			ExpiresAt: ws.Clock.Tick + 4,
			Source:    kernel.NewTextRef("modern.cause.bandwidth_overload", nil),
		})
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.stress_break", map[string]kernel.ParamValue{
			"Tier": kernel.IntParam(3),
		}), nil)
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletStressBreakTier3, ws.Clock.Tick),
			StoryletID: modern.StoryletStressBreakTier3,
			Tick:       ws.Clock.Tick,
			PhaseOrder: int(kernel.PhasePlayer),
			EventSeq:   ws.NextEventSeq(),
			Title:      kernel.NewTextRef("modern.story.stress_break_3.title", nil),
			Body:       kernel.NewTextRef("modern.story.stress_break_3.body", nil),
			Choices: []kernel.InterruptChoice{
				{ID: "stabilize", Label: kernel.NewTextRef("modern.story.stress_break_3.choice_stabilize", nil)},
			},
		})
	case effStress >= 78.0 && (!hasFiredBefore || pc.LastStressBreakTier < 2 || sinceLast >= 15):
		pc.LastStressBreakTick = ws.Clock.Tick
		pc.LastStressBreakTier = 2
		pc.CrisisAdaptation = modern.BumpCrisisAdaptation(pc.CrisisAdaptation, 0.25)
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.stress_break", map[string]kernel.ParamValue{
			"Tier": kernel.IntParam(2),
		}), nil)
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletStressBreakTier2, ws.Clock.Tick),
			StoryletID: modern.StoryletStressBreakTier2,
			Tick:       ws.Clock.Tick,
			PhaseOrder: int(kernel.PhasePlayer),
			EventSeq:   ws.NextEventSeq(),
			Title:      kernel.NewTextRef("modern.story.stress_break_2.title", nil),
			Body:       kernel.NewTextRef("modern.story.stress_break_2.body", nil),
			Choices: []kernel.InterruptChoice{
				{ID: "leave", Label: kernel.NewTextRef("modern.story.stress_break_2.choice_leave", nil)},
				{ID: "retreat", Label: kernel.NewTextRef("modern.story.stress_break_2.choice_retreat", nil)},
				{ID: "push", Label: kernel.NewTextRef("modern.story.stress_break_2.choice_push", nil)},
			},
		})
	case effStress >= 55.0 && (!hasFiredBefore || sinceLast >= 12):
		pc.LastStressBreakTick = ws.Clock.Tick
		pc.LastStressBreakTier = 1
		pc.CrisisAdaptation = modern.BumpCrisisAdaptation(pc.CrisisAdaptation, 0.15)
		ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.stress_break", map[string]kernel.ParamValue{
			"Tier": kernel.IntParam(1),
		}), nil)
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletStressBreakTier1, ws.Clock.Tick),
			StoryletID: modern.StoryletStressBreakTier1,
			Tick:       ws.Clock.Tick,
			PhaseOrder: int(kernel.PhasePlayer),
			EventSeq:   ws.NextEventSeq(),
			Title:      kernel.NewTextRef("modern.story.stress_break_1.title", nil),
			Body:       kernel.NewTextRef("modern.story.stress_break_1.body", nil),
			Choices: []kernel.InterruptChoice{
				{ID: "adaptive", Label: kernel.NewTextRef("modern.story.stress_break_1.choice_adaptive", nil)},
				{ID: "maladaptive", Label: kernel.NewTextRef("modern.story.stress_break_1.choice_maladaptive", nil)},
				{ID: "stoic", Label: kernel.NewTextRef("modern.story.stress_break_1.choice_stoic", nil)},
			},
		})
	}
}

// HandlePersonDied applies tiered bereavement grief, decaying trauma, CrisisAdaptation,
// Chronicle log, and primary-kin mourning beat when an active actor's relation dies.
func HandlePersonDied(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.PersonDiedPayload)
	if !ok {
		return nil
	}
	ws := ctx.State
	if p.PersonID != 0 {
		if decEnt := ws.Entities.Get(p.PersonID); decEnt != nil {
			if dpc, okD, _ := kernel.GetComponent[modern.PersonComponent](decEnt, ctx.Components, modern.CompPerson); okD {
				var dCity modern.CityComponent
				var dCC modern.CountryComponent
				if cEnt := ws.Entities.Get(dpc.ResidenceCityID); cEnt != nil {
					dCity, _, _ = kernel.GetComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity)
				}
				if ctyEnt := ws.Entities.Get(dpc.ResidenceCountryID); ctyEnt != nil {
					if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](ctyEnt, ctx.Components, modern.CompCountry); okC {
						dCC = cc
						PayLineOfDutySurvivorGratuity(ctx, decEnt, dpc, dCity, dCC)
					}
				}
			}
		}
	}
	if ws.ActiveActorID == 0 || p.PersonID == 0 || p.PersonID == ws.ActiveActorID {
		return nil
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return nil
	}
	pc, hasPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !hasPC {
		return err
	}
	handleCoParentDeathCustodyTransfer(ctx, actor, p.PersonID)

	relKinds := []string{
		kernel.RelChild, kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelParent, kernel.RelSibling,
		kernel.RelGrandparent, kernel.RelGrandchild, kernel.RelFriend, kernel.RelMentor,
		kernel.RelAuntUncle, kernel.RelNieceNephew, kernel.RelCousin, kernel.RelInLaw,
	}
	var matchedKind string
	var matchedStrength float64
	for _, rk := range relKinds {
		edges := ws.Graph.FindBetween(actor.ID, p.PersonID, rk)
		if len(edges) > 0 {
			if r := ws.Graph.Get(edges[0]); r != nil {
				matchedKind = rk
				matchedStrength = r.Strength
				break
			}
		}
	}
	if matchedKind == "" {
		return nil
	}

	acute, tr := modern.BereavementShockParams(matchedKind, p.AgeYears, pc.AgeYears, matchedStrength, ws.Clock.Tick, p.PersonID)
	if acute <= 0 {
		return nil
	}
	cushion := v131BereavementCushionMult(pc)
	acute *= cushion
	tr.InitialLoad *= cushion

	finalShock := modern.StressEventShockWithEarned(acute, pc.Innate, pc.CongenitalTraits, pc.EarnedTraits, pc.CrisisAdaptation)
	actor.BaseStats[statStress] = kernel.Clamp(actor.BaseStats[statStress]+finalShock, 0, 100)
	pc.ActiveTraumas = modern.UpsertTrauma(pc.ActiveTraumas, tr, ws.Clock.Tick)

	isPrimaryKin := matchedKind == kernel.RelChild || matchedKind == kernel.RelSpouse ||
		matchedKind == kernel.RelCivilPartner || matchedKind == kernel.RelParent || matchedKind == kernel.RelSibling
	if isPrimaryKin {
		pc.CrisisAdaptation = modern.BumpCrisisAdaptation(pc.CrisisAdaptation, 0.25)
		if finalShock >= 14 && actor.BaseStats[statStress] >= 60 {
			if hc, hasHC, _ := kernel.GetComponent[modern.HealthComponent](actor, ctx.Components, modern.CompHealth); hasHC {
				if _, exists := modern.HasChronic(&hc, modern.MHKindPTSDGrief); !exists {
					rng := kernel.SplitRNG(ws.Seed, "mh_ptsd_onset", actor.ID, ws.Clock.Tick)
					if rng.Float64() < 0.12 {
						hc.Chronics = modern.UpsertChronic(hc.Chronics, modern.ChronicCondition{
							Kind:      modern.MHKindPTSDGrief,
							Stage:     "undiagnosed",
							Severity:  0.55,
							OnsetTick: ws.Clock.Tick,
						})
						_ = kernel.SetComponent(actor, ctx.Components, modern.CompHealth, hc)
						ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.mh_condition_onset", map[string]kernel.ParamValue{
							"Kind": kernel.RefParam(kernel.NewTextRef("modern.health.chronic."+modern.MHKindPTSDGrief, nil)),
						}), nil)
					}
				}
			}
		}
	}
	if matchedKind == kernel.RelParent {
		handleLastSurvivingParentEstate(ctx, actor, &pc, p.PersonID)
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}

	causeKey := p.DeathCauseKey
	if causeKey == "" {
		causeKey = modern.DeathCauseUnknown
	}
	causeRef := kernel.NewTextRef("modern.death_cause."+causeKey, nil)
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.relative_died", map[string]kernel.ParamValue{
		"Name":  kernel.EntityParam(p.PersonID),
		"Age":   kernel.IntParam(int64(p.AgeYears)),
		"Cause": kernel.RefParam(causeRef),
	}), nil)

	if isPrimaryKin {
		berParams := map[string]kernel.ParamValue{
			"Name": kernel.EntityParam(p.PersonID),
			"Relation": kernel.RefParam(kernel.NewTextRef("modern.rel."+matchedKind, map[string]kernel.ParamValue{
				"__target_id": kernel.IntParam(int64(p.PersonID)), // #nosec G115 -- EntityID fits in int64
			})),
			"Age":   kernel.IntParam(int64(p.AgeYears)),
			"Cause": kernel.RefParam(causeRef),
		}
		// SA-53: Adapt bereavement choices to actor's age & employment status (never offer work/leave to children or unemployed actors).
		leaveKey := "modern.story.bereavement.choice_leave"
		workKey := "modern.story.bereavement.choice_work"
		car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
		employed := hasCar && car.EmployerID != 0
		if pc.AgeYears < 16 {
			leaveKey = "modern.story.bereavement.choice_leave_child"
			workKey = "modern.story.bereavement.choice_work_child"
		} else if !employed {
			leaveKey = "modern.story.bereavement.choice_leave_unemployed"
			workKey = "modern.story.bereavement.choice_work_unemployed"
		}
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletBereavementMourning, p.PersonID, ws.Clock.Tick),
			StoryletID: modern.StoryletBereavementMourning,
			Tick:       ws.Clock.Tick,
			PhaseOrder: int(kernel.PhasePlayer),
			EventSeq:   ws.NextEventSeq(),
			TargetID:   p.PersonID,
			Title:      kernel.NewTextRef("modern.story.bereavement.title", berParams),
			Body:       kernel.NewTextRef("modern.story.bereavement.body", berParams),
			Choices: []kernel.InterruptChoice{
				{ID: "leave", Label: kernel.NewTextRef(leaveKey, nil)},
				{ID: "family", Label: kernel.NewTextRef("modern.story.bereavement.choice_family", nil)},
				{ID: "work", Label: kernel.NewTextRef(workKey, nil)},
			},
		})
	}
	return nil
}

// HandleContractPaidOff translates EventContractPaidOff into positive debt-freedom stress relief.
func HandleContractPaidOff(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.ContractPaidOffPayload)
	if !ok {
		return nil
	}
	ent := ctx.State.Entities.Get(p.PayerID)
	if ent == nil || !ent.Alive || ent.Kind != kernel.KindPerson {
		return nil
	}
	pc, has, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
	if err != nil || !has {
		return err
	}
	ApplyReliefShock(ctx, ent, &pc, modern.ReliefShockDebtPaidOff(p.Kind))
	return kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc)
}

func handleCoParentDeathCustodyTransfer(ctx *kernel.TickContext, actor *kernel.Entity, deceasedID kernel.EntityID) {
	ws := ctx.State
	if ws == nil || actor == nil || deceasedID == 0 {
		return
	}
	custodyUpdated := false
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelChild) {
		cEnt := ws.Entities.Get(edge.To)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		cpc, ok, _ := kernel.GetComponent[modern.PersonComponent](cEnt, ctx.Components, modern.CompPerson)
		if !ok || cpc.AgeYears >= 18 {
			continue
		}
		if len(ws.Graph.FindBetween(deceasedID, cEnt.ID, kernel.RelChild)) == 0 {
			continue
		}
		if rel := ws.Graph.Get(edge.ID); rel != nil && modern.RelationCustody(rel) != modern.CustodyPrimaryActor {
			filtered := make([]string, 0, len(rel.Tags)+1)
			for _, t := range rel.Tags {
				if t != modern.TagCustodyShared && t != modern.TagCustodyPrimaryOther && t != modern.TagCustodyPrimaryActor {
					filtered = append(filtered, t)
				}
			}
			rel.Tags = append(filtered, modern.TagCustodyPrimaryActor)
			custodyUpdated = true
		}
	}
	contractsDeactivated := false
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Kind != "child_support" {
			continue
		}
		if (c.Payer == deceasedID && c.Payee == actor.ID) || (c.Payer == actor.ID && c.Payee == deceasedID) {
			c.Active = false
			contractsDeactivated = true
		}
	}
	if contractsDeactivated {
		ws.Contracts.RebuildIndexes()
	}
	if custodyUpdated || contractsDeactivated {
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.custody_sole_transferred", nil), nil)
	}
}

func handleLastSurvivingParentEstate(ctx *kernel.TickContext, actor *kernel.Entity, pc *modern.PersonComponent, deceasedParentID kernel.EntityID) {
	ws := ctx.State
	if ws == nil || actor == nil || pc == nil || deceasedParentID == 0 {
		return
	}
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
		if edge.To == deceasedParentID {
			continue
		}
		if other := ws.Entities.Get(edge.To); other != nil && other.Alive {
			return
		}
	}
	parentEnt := ws.Entities.Get(deceasedParentID)
	if parentEnt == nil {
		return
	}
	parentPC, _, _ := kernel.GetComponent[modern.PersonComponent](parentEnt, ctx.Components, modern.CompPerson)
	parentSoc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](parentEnt, ctx.Components, modern.CompSocial)

	countryID := parentPC.TaxResidencyCountryID
	if countryID == 0 {
		countryID = pc.ResidenceCountryID
	}
	var cc modern.CountryComponent
	if countryID != 0 {
		if cEnt := ws.Entities.Get(countryID); cEnt != nil {
			cc, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
		}
	}

	var livingSibs []kernel.EntityID
	seenChild := map[kernel.EntityID]bool{actor.ID: true}
	for _, edge := range ws.Graph.Outgoing(deceasedParentID, kernel.RelChild) {
		cid := edge.To
		if seenChild[cid] {
			continue
		}
		if cEnt := ws.Entities.Get(cid); cEnt != nil && cEnt.Alive && cEnt.Kind == kernel.KindPerson {
			seenChild[cid] = true
			livingSibs = append(livingSibs, cid)
		}
	}
	slices.SortFunc(livingSibs, cmp.Compare[kernel.EntityID])
	nHeirs := kernel.Amount(1 + len(livingSibs))

	ccys := make([]kernel.ResourceID, 0, len(ws.Ledger.FXRates))
	for ccy := range ws.Ledger.FXRates {
		ccys = append(ccys, ccy)
	}
	slices.Sort(ccys)

	var actorReceivedTotal kernel.Amount
	var actorReceivedCcy kernel.ResourceID
	probateBps := modern.ProbateRateBps(parentSoc.Will.Preset)
	capPoolID := modern.FindCapitalMarketsPoolID(ws)

	// v1.4.0 Unified NPC parent estate settlement: compute total gross estate across all asset classes,
	// settle creditor loans from estate assets, apply statutory exemption ONCE in USD, and raise liquidity if needed.
	valSummary := modern.ComputeUnifiedEstateValuationUSD(ws, ctx.Components, deceasedParentID)
	var debtSettledUSD kernel.Amount
	for _, edge := range ws.Graph.Outgoing(deceasedParentID, kernel.RelOwes) {
		lEnt := ws.Entities.Get(edge.To)
		if lEnt == nil || !lEnt.Alive || lEnt.Kind != kernel.KindLoan {
			continue
		}
		lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, ctx.Components, modern.CompLoan)
		if !okL || lc.RemainingPrincipal <= 0 {
			continue
		}
		dueUSD := modern.ConvertCurrencyFX(ws, lc.RemainingPrincipal, lc.Currency, kernel.ReserveCurrency)
		_, _, _, _ = modern.RaiseEstateLiquidityUSD(ws, ctx.Components, deceasedParentID, capPoolID, cc.HouseholdPoolID, dueUSD, lc.Currency)
		lender := lc.LenderID
		if lender == 0 {
			lender = cc.HouseholdPoolID
		}
		avail := ws.Ledger.Balance(deceasedParentID, lc.Currency)
		pay := min(avail, lc.RemainingPrincipal)
		if pay > 0 && lender != 0 {
			if ws.Ledger.Transfer(ws.Clock.Tick, deceasedParentID, lender, lc.Currency, pay, "estate:creditor_payoff", false) == nil {
				debtSettledUSD += modern.ConvertCurrencyFX(ws, pay, lc.Currency, kernel.ReserveCurrency)
			}
		}
		lc.RemainingPrincipal = 0
		if lc.ContractID != 0 && ws.Contracts != nil {
			if c := ws.Contracts.Get(lc.ContractID); c != nil {
				c.Active = false
				c.ArrearsAmount = 0
			}
		}
		_ = kernel.SetComponent(lEnt, ctx.Components, modern.CompLoan, lc)
		lEnt.Alive = false
	}

	netEstateUSD := max(0, valSummary.GrossEstateUSD-debtSettledUSD)
	estateTaxUSD, _ := modern.ComputeUnifiedEstateOrGiftTaxUSD(netEstateUSD, cc.InheritanceTaxRate, cc.ISO3, parentPC.LifetimeGiftUsedUSD, false, cc.CPIIndex)
	afterTaxUSD := max(0, netEstateUSD-estateTaxUSD)
	probateFeeUSD, _ := kernel.MulDiv(afterTaxUSD, probateBps, 10_000)
	if totalDueUSD := estateTaxUSD + probateFeeUSD; totalDueUSD > 0 {
		_, _, _, _ = modern.RaiseEstateLiquidityUSD(ws, ctx.Components, deceasedParentID, capPoolID, cc.HouseholdPoolID, totalDueUSD, cc.Currency)
	}
	if estateTaxUSD > 0 && cc.TreasuryID != 0 && cc.Currency != "" {
		taxLocal := modern.ConvertCurrencyFX(ws, estateTaxUSD, kernel.ReserveCurrency, cc.Currency)
		if avail := ws.Ledger.Balance(deceasedParentID, cc.Currency); avail < taxLocal {
			taxLocal = avail
		}
		if taxLocal > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, deceasedParentID, cc.TreasuryID, cc.Currency, taxLocal, "estate:inheritance_tax", false)
		}
	}
	if probateFeeUSD > 0 && cc.HouseholdPoolID != 0 && cc.Currency != "" {
		probLocal := modern.ConvertCurrencyFX(ws, probateFeeUSD, kernel.ReserveCurrency, cc.Currency)
		if avail := ws.Ledger.Balance(deceasedParentID, cc.Currency); avail < probLocal {
			probLocal = avail
		}
		if probLocal > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, deceasedParentID, cc.HouseholdPoolID, cc.Currency, probLocal, "estate:probate_fee", false)
		}
	}

	// Liquidate any remaining NPC non-cash holdings so heirs receive full multi-asset net estate proceeds.
	_, _, _, _ = modern.RaiseEstateLiquidityUSD(ws, ctx.Components, deceasedParentID, capPoolID, cc.HouseholdPoolID, 1_000_000_000_000, cc.Currency)

	for _, ccy := range ccys {
		netDist := ws.Ledger.Balance(deceasedParentID, ccy)
		if netDist <= 0 {
			continue
		}
		each := netDist / nHeirs
		rem := netDist - each*nHeirs
		actorShare := each + rem
		if actorShare > 0 {
			if pc.AgeYears >= 18 {
				if ws.Ledger.Transfer(ws.Clock.Tick, deceasedParentID, actor.ID, ccy, actorShare, "estate:parent_inheritance", false) == nil && ccy == cc.Currency {
					actorReceivedTotal += actorShare
					actorReceivedCcy = ccy
				}
			} else {
				escrow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true, CreatedAt: ws.Clock.Tick})
				if ws.Ledger.Transfer(ws.Clock.Tick, deceasedParentID, escrow.ID, ccy, actorShare, "estate:minor_trust", false) == nil {
					pc.TrustFunds = append(pc.TrustFunds, modern.TrustFundAccount{
						ID:               fmt.Sprintf("minor_trust_%d_%s_%d", deceasedParentID, ccy, ws.Clock.Tick),
						Kind:             modern.TrustKindMinorGuardianship,
						EscrowEntityID:   escrow.ID,
						GrantorID:        deceasedParentID,
						Currency:         ccy,
						InitialPrincipal: actorShare,
						UnlockAge:        18,
						Stipulation:      modern.TrustStipNone,
						Status:           modern.TrustStatusLocked,
						CreatedTick:      ws.Clock.Tick,
					})
					if pc.TrustLockedUntilTick < pc.BirthTick+216 {
						pc.TrustLockedUntilTick = pc.BirthTick + 216
					}
					if ccy == cc.Currency || actorReceivedCcy == "" {
						actorReceivedTotal += actorShare
						actorReceivedCcy = ccy
					}
				}
			}
		}
		for _, sibID := range livingSibs {
			if each > 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, deceasedParentID, sibID, ccy, each, "estate:parent_inheritance", false)
			}
		}
	}

	if pc.AgeYears < 18 && len(ws.Graph.Incoming(actor.ID, kernel.RelGuardian)) == 0 {
		var guardianID kernel.EntityID
		if gID := parentSoc.Will.GuardianID; gID != 0 {
			if gEnt := ws.Entities.Get(gID); gEnt != nil && gEnt.Alive && gEnt.Kind == kernel.KindPerson {
				if gpc, okG, _ := kernel.GetComponent[modern.PersonComponent](gEnt, ctx.Components, modern.CompPerson); okG && gpc.AgeYears >= 18 && gpc.LegalStatus != modern.LegalStatusIncarcerated {
					guardianID = gID
				}
			}
		}
		if guardianID == 0 {
			for _, rk := range []string{kernel.RelSibling, kernel.RelGrandparent, kernel.RelAuntUncle, kernel.RelGrandchild, kernel.RelInLaw} {
				for _, edge := range ws.Graph.Outgoing(actor.ID, rk) {
					kID := edge.OtherEnd(actor.ID)
					if kEnt := ws.Entities.Get(kID); kEnt != nil && kEnt.Alive && kEnt.Kind == kernel.KindPerson {
						if kpc, okK, _ := kernel.GetComponent[modern.PersonComponent](kEnt, ctx.Components, modern.CompPerson); okK && kpc.AgeYears >= 18 && kpc.LegalStatus != modern.LegalStatusIncarcerated {
							guardianID = kID
							break
						}
					}
				}
				if guardianID != 0 {
					break
				}
			}
		}
		if guardianID != 0 {
			ws.Graph.Add(kernel.Relation{From: guardianID, To: actor.ID, Kind: kernel.RelGuardian, Strength: 70, CreatedAt: ws.Clock.Tick})
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.minor_guardian_assigned", map[string]kernel.ParamValue{
				"Guardian": kernel.EntityParam(guardianID),
				"Heir":     kernel.EntityParam(actor.ID),
			}), nil)
		}
	}

	if actorReceivedCcy == "" {
		actorReceivedCcy = cc.Currency
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.parent_estate_settled", map[string]kernel.ParamValue{
		"Parent": kernel.EntityParam(deceasedParentID),
		"Amount": kernel.MoneyValParam(actorReceivedTotal, actorReceivedCcy),
	}), nil)
	estParams := map[string]kernel.ParamValue{
		"Name": kernel.EntityParam(deceasedParentID),
	}
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletFamilyBereavementEstate, deceasedParentID, ws.Clock.Tick),
		StoryletID: modern.StoryletFamilyBereavementEstate,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		TargetID:   deceasedParentID,
		Title:      kernel.NewTextRef("modern.story.family_bereavement_estate.title", estParams),
		Body:       kernel.NewTextRef("modern.story.family_bereavement_estate.body", estParams),
		Choices: []kernel.InterruptChoice{
			{ID: "honor_wishes", Label: kernel.NewTextRef("modern.story.family_bereavement_estate.choice_honor", nil)},
			{ID: "liquidate_assets", Label: kernel.NewTextRef("modern.story.family_bereavement_estate.choice_liquidate", nil)},
			{ID: "settle_quietly", Label: kernel.NewTextRef("modern.story.family_bereavement_estate.choice_quiet", nil)},
		},
	})
}

// HandleReliefShock consumes EventReliefShock events emitted by non-household systems.
func HandleReliefShock(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.ReliefShockPayload)
	if !ok || p.PersonID == 0 {
		return nil
	}
	ent := ctx.State.Entities.Get(p.PersonID)
	if ent == nil || !ent.Alive || ent.Kind != kernel.KindPerson {
		return nil
	}
	pc, has, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
	if err != nil || !has {
		return err
	}
	ApplyReliefShock(ctx, ent, &pc, p.Shock)
	return kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc)
}

// ApplyReliefShock applies one ReliefEventShock with habituation scaling, monthly caps, and decaying afterglow.
func ApplyReliefShock(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, shock modern.ReliefEventShock) {
	ws := ctx.State
	priorLoad := 0.0
	if shock.Channel != "" {
		pc.ReliefUsage, priorLoad = modern.IncrementReliefUsage(pc.ReliefUsage, shock.Channel)
	}
	res := modern.ComputeEffectiveRelief(shock, priorLoad, pc.MonthlyRepeatableReliefUsed, pc.MonthlyTotalReliefUsed)
	if shock.Channel != "" {
		pc.MonthlyRepeatableReliefUsed += math.Abs(res.AppliedImmediate)
	}
	pc.MonthlyTotalReliefUsed += math.Abs(res.AppliedImmediate)
	ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+res.AppliedImmediate, 0, 100)

	if res.AppliedAfterglow < -0.01 && shock.MaxMonths > 0 {
		hl := shock.HalfLifeMonths
		if hl <= 0 {
			hl = float64(shock.MaxMonths) / 2.0
		}
		pc.ActiveAfterglows = modern.UpsertAfterglow(pc.ActiveAfterglows, modern.ActiveAfterglow{
			ID:             shock.ID,
			CurrentOffset:  res.AppliedAfterglow,
			HalfLifeMonths: hl,
			ExpiresAt:      ws.Clock.Tick + kernel.Tick(shock.MaxMonths),
			Source:         shock.Source,
		})
		_, afterglowNet := modern.DecayAfterglows(append([]modern.ActiveAfterglow(nil), pc.ActiveAfterglows...), ws.Clock.Tick)
		if afterglowNet < res.AppliedAfterglow {
			afterglowNet = math.Max(modern.MaxStackedAfterglow, afterglowNet)
		}
		syncStressModifiers(ws, ent.ID, math.Max(modern.MaxStackedAfterglow, afterglowNet))
	}
}

// ApplyLifestyleShortfallAutoDowngrade downgrades lifestyle tier by 1 step after >= 2 consecutive shortfalls.
func ApplyLifestyleShortfallAutoDowngrade(pc *modern.PersonComponent) bool {
	pc.UpkeepShortfallStreak++
	if pc.UpkeepShortfallStreak < 2 {
		return false
	}
	switch pc.LifestyleTier {
	case modern.LifestyleUltra:
		pc.LifestyleTier = modern.LifestyleLuxury
		pc.UpkeepShortfallStreak = 0
		return true
	case modern.LifestyleLuxury:
		pc.LifestyleTier = modern.LifestyleComfortable
		pc.UpkeepShortfallStreak = 0
		return true
	case modern.LifestyleComfortable:
		pc.LifestyleTier = modern.LifestyleModest
		pc.UpkeepShortfallStreak = 0
		return true
	case modern.LifestyleModest:
		pc.LifestyleTier = modern.LifestyleFrugal
		pc.UpkeepShortfallStreak = 0
		return true
	default:
		return false
	}
}
