package legal

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
)

// Interrupt storylet and choice identifiers for tax/compliance enforcement hearings.
const (
	StoryletTaxEnforcement = "tax_enforcement_hearing"
	ChoiceSettleFine       = "settle_fine"
	ChoiceContestTrial     = "contest_trial"
	ChoiceDeferredPlan     = "deferred_plan"
)

const (
	statHealth     kernel.StatID = "core:stat:health"
	statStress     kernel.StatID = "core:stat:stress"
	statEducation  kernel.StatID = "core:stat:education"
	statReputation kernel.StatID = "core:stat:reputation"

	highWealthThresholdUSD kernel.Amount = 200_000_000 // $2M real USD
	offshoreWatchUSD       kernel.Amount = 5_000_000   // $50K offshore visibility threshold
	minEnforcementFineUSD  kernel.Amount = 1_500_000   // $15K minimum settlement
)

// System tracks wealth compliance visibility, offshore exposure, tax enforcement hearings,
// pretrial detention, parole supervision, prison networking, and playable incarceration arcs.
type System struct{}

// New constructs the stateless legal & compliance system.
func New() *System { return &System{} }

func (*System) Name() string        { return "modern:legal" }
func (*System) Phase() kernel.Phase { return kernel.PhaseEvents }

// Subscribe wires EventBus handlers for v1.5.0 exposed-secret regulatory & criminal cascades.
func (s *System) Subscribe(bus *kernel.EventBus) {
	if bus == nil {
		return
	}
	bus.Subscribe(modern.EventSecretExposed, s.onSecretExposed)
}

func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		pcPtr, ok, err := kernel.BorrowComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if err != nil || !ok {
			continue
		}
		if pcPtr.LegalStatus != modern.LegalStatusIncarcerated && (ent.ID != ws.ActiveActorID || pcPtr.AgeYears < 18) {
			continue
		}
		pc := *pcPtr

		// 1. Progress active incarceration arc for any incarcerated person.
		if pc.LegalStatus == modern.LegalStatusIncarcerated {
			if pc.PrisonState == nil {
				tickLegacyIncarceration(ctx, ent, &pc)
			} else {
				if err := tickActivePrisonLoop(ctx, ent, &pc); err != nil {
					return err
				}
			}
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
				return err
			}
			continue
		}

		// 2. Focus-only pretrial/fugitive/parole progression and tax compliance visibility for adult ActiveActorID.
		if ent.ID != ws.ActiveActorID || pc.AgeYears < 18 {
			continue
		}
		changed := false
		status := pc.LegalStatus
		if status == "" {
			status = modern.LegalStatusClean
		}

		switch status {
		case modern.LegalStatusArrested, modern.LegalStatusIndicted:
			if tickPretrialArrested(ctx, ent, &pc) {
				changed = true
			}
			if changed {
				if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
					return err
				}
			}
			continue
		case modern.LegalStatusFugitive:
			if tickFugitiveStatus(ctx, ent, &pc) {
				changed = true
			}
			if changed {
				if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
					return err
				}
			}
			continue
		case modern.LegalStatusParole:
			if tickParoleSupervision(ctx, ent, &pc) {
				changed = true
				if pc.LegalStatus != "" {
					status = pc.LegalStatus
				} else {
					status = modern.LegalStatusClean
				}
			}
		}

		if witChanged, witErr := tickWitnessProtectionAndRICO(ctx, ent, &pc, status); witErr != nil {
			return witErr
		} else if witChanged {
			changed = true
		}

		if pc.AgeYears >= 21 && tickCivilLawsuits(ctx, ent, &pc) {
			changed = true
		}

		// Tier 1 Probability Repair (Doc 25): Wrongful conviction is strictly gated on actual arrest/indictment,
		// eliminating the unconditional monthly false-imprisonment roll on clean law-abiding citizens.
		if (status == modern.LegalStatusArrested || status == modern.LegalStatusIndicted || pc.PendingCase != nil) &&
			pc.AgeYears >= 18 && pc.WrongfulConvictionID == "" && len(ws.PendingInterrupts) == 0 {
			if cc, hasCC := actorCountry(ws, ctx.Components, pc.ResidenceCountryID); hasCC {
				lowInc := modern.EstimateNetWorthUSD(ws, ctx.Components, ent.ID) < 2_500_000
				wcHaz := modern.WrongfulConvictionMonthlyHazard(cc.RuleOfLaw, len(pc.CriminalRecord) > 0, lowInc)
				wcRNG := kernel.SplitRNG(ws.Seed, "wrongful_conv_v2190", ent.ID, ws.Clock.Tick)
				if wcRNG.Float64() < wcHaz {
					recID := fmt.Sprintf("wc_%d_%d", ent.ID, ws.Clock.Tick)
					pc.WrongfulConvictionID = recID
					pc.CriminalRecord = append(pc.CriminalRecord, modern.ConvictionRecord{
						ID:             recID,
						OffenseID:      modern.OffenseBurglary,
						Class:          modern.OffenseClassFelProperty,
						CountryISO3:    cc.ISO3,
						ConvictedTick:  ws.Clock.Tick,
						SentenceMonths: 12,
					})
					pc.PendingCase = nil
					pc.LegalStatus = modern.LegalStatusIncarcerated
					pc.IncarceratedUntilTick = ws.Clock.Tick + 12
					pc.PrisonState = &modern.PrisonState{
						Routine:            modern.PrisonRoutineLibrary,
						StartTick:          ws.Clock.Tick,
						OrigSentenceMonths: 12,
						GoodBehavior:       75,
					}
					changed = true
					ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
						ID:         "v2190_wc_" + recID,
						StoryletID: modern.StoryletWrongfulConvictionAlert,
						Title:      kernel.NewTextRef("modern.storylet.v2190_wrongful_conviction_alert.title", nil),
						Body:       kernel.NewTextRef("modern.storylet.v2190_wrongful_conviction_alert.body", nil),
						Choices: []kernel.InterruptChoice{
							{ID: "innocence_appeal", Label: kernel.NewTextRef("modern.storylet.v2190_wrongful_conviction_alert.c_appeal", nil)},
							{ID: "public_defender", Label: kernel.NewTextRef("modern.storylet.v2190_wrongful_conviction_alert.c_pd", nil)},
							{ID: "serve_quietly", Label: kernel.NewTextRef("modern.storylet.v2190_wrongful_conviction_alert.c_serve", nil)},
						},
					})
				}
			}
		}

		if status != modern.LegalStatusClean && status != modern.LegalStatusUnderAudit {
			if changed {
				if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
					return err
				}
			}
			continue
		}

		if tickTaxCompliance(ctx, ent, &pc, status) {
			changed = true
		}
		if changed {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
				return err
			}
		}
	}
	return nil
}

func tickLegacyIncarceration(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent) {
	ws := ctx.State
	if ws.Clock.Tick >= pc.IncarceratedUntilTick {
		pc.LegalStatus = modern.LegalStatusClean
		pc.IncarceratedUntilTick = 0
		pc.FineOwedUSD = 0
		pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk*0.35, 0, 30)
		pc.ActiveTraumas = modern.UpsertTrauma(pc.ActiveTraumas, modern.StressTrauma{
			ID:          fmt.Sprintf("reentry:%d", ws.Clock.Tick),
			Kind:        "incarceration",
			SourceKey:   "modern.chron.released_prison",
			InitialLoad: 10.0,
			HalfLifeMo:  4.0,
			StartTick:   ws.Clock.Tick,
			ExpiresTick: ws.Clock.Tick + 12,
		}, ws.Clock.Tick)
		if ent.ID == ws.ActiveActorID {
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.released_prison", nil), nil)
		}
		return
	}
	suspendEmploymentInCustody(ctx, ent, pc)
	ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+1.5, 62.0, 100)
	ent.BaseStats[statReputation] = kernel.Clamp(ent.BaseStats[statReputation]-0.5, -100, 100)
}

func tickActivePrisonLoop(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent) error {
	ws := ctx.State
	ps := pc.PrisonState
	if ws.Clock.Tick >= pc.IncarceratedUntilTick {
		for i := len(pc.CriminalRecord) - 1; i >= 0; i-- {
			if pc.CriminalRecord[i].CompletedTick == 0 {
				pc.CriminalRecord[i].CompletedTick = ws.Clock.Tick
				break
			}
		}
		if ps.PrisonEduCompleted {
			if ent.Tags == nil {
				ent.Tags = make(map[string]bool)
			}
			ent.Tags["prison_ged"] = true
		}
		pc.LegalStatus = modern.LegalStatusClean
		pc.IncarceratedUntilTick = 0
		pc.FineOwedUSD = 0
		pc.PrisonState = nil
		minRisk := 0.0
		if hasUnexpungedWhiteCollar(pc.CriminalRecord) {
			minRisk = 15.0
		}
		pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk*0.35, minRisk, 35)
		pc.ActiveTraumas = modern.UpsertTrauma(pc.ActiveTraumas, modern.StressTrauma{
			ID:          fmt.Sprintf("reentry:%d", ws.Clock.Tick),
			Kind:        "incarceration",
			SourceKey:   "modern.chron.released_prison",
			InitialLoad: 10.0,
			HalfLifeMo:  4.0,
			StartTick:   ws.Clock.Tick,
			ExpiresTick: ws.Clock.Tick + 12,
		}, ws.Clock.Tick)
		if ent.ID == ws.ActiveActorID {
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.released_prison", nil), nil)
			// v2.19.0 I3: Post-sentence non-citizen criminal deportation order notice & optional hardship appeal.
			if pc.DeportationPendingISO3 != "" && len(ws.PendingInterrupts) == 0 {
				ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
					ID:         fmt.Sprintf("v2190_deport_%d_%d", ent.ID, ws.Clock.Tick),
					StoryletID: modern.StoryletDeportationOrderNotice,
					Title:      kernel.NewTextRef("modern.storylet.v2190_deportation_order_notice.title", nil),
					Body:       kernel.NewTextRef("modern.storylet.v2190_deportation_order_notice.body", nil),
					Choices: []kernel.InterruptChoice{
						{ID: "appeal_hardship", Label: kernel.NewTextRef("modern.storylet.v2190_deportation_order_notice.c_appeal", nil)},
						{ID: "voluntary_departure", Label: kernel.NewTextRef("modern.storylet.v2190_deportation_order_notice.c_depart", nil)},
						{ID: "accept_removal", Label: kernel.NewTextRef("modern.storylet.v2190_deportation_order_notice.c_accept", nil)},
					},
				})
			}
		}
		return nil
	}

	suspendEmploymentInCustody(ctx, ent, pc)
	cc, hasCC := actorCountry(ws, ctx.Components, pc.ResidenceCountryID)
	gov := modern.EffectiveCountryGovernance(cc)
	fx := 1.0
	if hasCC && ws.Ledger != nil && ws.Ledger.FXRates[cc.Currency] > 0 {
		fx = ws.Ledger.FXRates[cc.Currency]
	}

	ps.Routine = modern.NormalizePrisonRoutine(ps.Routine)
	ps.ServedMonths++

	wear := modern.PrisonDailyWear(gov.RuleOfLaw)
	ent.BaseStats[statHealth] = kernel.Clamp(ent.BaseStats[statHealth]+wear, 5, 100)
	ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+1.2, 0, 100)
	ent.BaseStats[statReputation] = kernel.Clamp(ent.BaseStats[statReputation]-0.2, -100, 100)

	switch ps.Routine {
	case modern.PrisonRoutineGEDStudy:
		curEdu := ent.BaseStats[statEducation]
		if curEdu < 45.0 {
			softCap := modern.SoftCapFor(pc.Innate.Normalized().Intellect)
			nextEdu := curEdu + modern.ApplySoftCapGain(curEdu, 0.45, 1.0, softCap)
			if nextEdu > 45.0 {
				nextEdu = 45.0
			}
			ent.BaseStats[statEducation] = kernel.Clamp(nextEdu, 0, 100)
		}
		ps.StudyMonths++
		ps.GoodBehavior = kernel.Clamp(ps.GoodBehavior+1.5, 0, 100)
		ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-0.3, 0, 100)
		if ps.StudyMonths >= 12 && !ps.PrisonEduCompleted {
			ps.PrisonEduCompleted = true
			if ent.Tags == nil {
				ent.Tags = make(map[string]bool)
			}
			ent.Tags["prison_ged"] = true
			if ent.ID == ws.ActiveActorID {
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.prison_study_done", map[string]kernel.ParamValue{
					"Cert": kernel.RefParam(kernel.NewTextRef("modern.prison.cert.equivalency", nil)),
				}), nil)
			}
		}
	case modern.PrisonRoutineLibrary:
		curEdu := ent.BaseStats[statEducation]
		softCap := modern.SoftCapFor(pc.Innate.Normalized().Intellect)
		ent.BaseStats[statEducation] = kernel.Clamp(curEdu+modern.ApplySoftCapGain(curEdu, 0.35, 1.0, softCap), 0, 100)
		ps.StudyMonths++
		ps.GoodBehavior = kernel.Clamp(ps.GoodBehavior+1.8, 0, 100)
		ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-0.6, 0, 100)
	case modern.PrisonRoutineVocational:
		ps.StudyMonths++
		ps.GoodBehavior = kernel.Clamp(ps.GoodBehavior+1.6, 0, 100)
		if ps.StudyMonths >= 10 && (ent.Tags == nil || !ent.Tags["prison_vocational_cert"]) {
			if ent.Tags == nil {
				ent.Tags = make(map[string]bool)
			}
			ent.Tags["prison_vocational_cert"] = true
			if ent.ID == ws.ActiveActorID {
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.v2190_prison_vocational_done", nil), nil)
			}
		}
	case modern.PrisonRoutineWorkshop:
		ps.GoodBehavior = kernel.Clamp(ps.GoodBehavior+2.0, 0, 100)
		ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+0.5, 0, 100)
		if hasCC && cc.TreasuryID != 0 {
			stipend := modern.ScaleUSDReal2026ToLocal(12_000, modern.USCPIIndex(ws, ctx.Components), fx)
			if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
				if cityC, okCi, _ := kernel.BorrowComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity); okCi && cityC.MedianFormalWage > 0 {
					scaledWage := modern.ScaledNominalAmount(cityC.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
					if localCap := (scaledWage * 6) / 100; localCap > 0 && localCap < stipend {
						stipend = localCap
					}
				}
			}
			if stipend > 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, ent.ID, cc.Currency, stipend, "prison:workshop_stipend", true); err != nil {
					return err
				}
			}
		}
	case modern.PrisonRoutineYardPT:
		ent.BaseStats[statHealth] = kernel.Clamp(ent.BaseStats[statHealth]+0.65, 5, 100)
		ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-2.0, 0, 100)
		ps.GoodBehavior = kernel.Clamp(ps.GoodBehavior+0.5, 0, 100)
	case modern.PrisonRoutineHustle:
		pc.UnderworldRep = kernel.Clamp(pc.UnderworldRep+3.0, 0, 100)
		pc.IllicitHeat = kernel.Clamp(pc.IllicitHeat+1.5, 0, 100)
		ps.GoodBehavior = kernel.Clamp(ps.GoodBehavior-1.5, 0, 100)
		if hasCC && cc.HouseholdPoolID != 0 {
			comm := modern.ScaleUSDReal2026ToLocal(8_000, modern.USCPIIndex(ws, ctx.Components), fx)
			if comm > 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, ent.ID, cc.Currency, comm, "prison:commissary_hustle", true); err != nil {
					return err
				}
			}
		}
		if kernel.SplitRNG(ws.Seed, "prison_hustle_bust", ent.ID, ws.Clock.Tick).Float64() < 0.08 {
			ps.Infractions++
			ps.GoodBehavior = kernel.Clamp(ps.GoodBehavior-10, 0, 100)
			pc.IncarceratedUntilTick += 3
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+8, 0, 100)
			if ent.ID == ws.ActiveActorID {
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.prison_infraction", nil), nil)
			}
		}
	}

	// OIG contraband sting risk if illicit prison channel active.
	if ps.HasContrabandChannel {
		clr := gov.EnforcementClearanceMult
		if clr <= 0 {
			clr = 1.0
		}
		pSting := modern.AnnualToTickHazard(0.24, 12) * math.Max(clr, 0.50)
		if kernel.SplitRNG(ws.Seed, "oig_contraband_sting", ent.ID, ws.Clock.Tick).Float64() < pSting {
			ps.Infractions++
			ps.GoodBehavior = kernel.Clamp(ps.GoodBehavior-20, 0, 100)
			ps.HasContrabandChannel = false
			pc.IncarceratedUntilTick += 9
			if ent.ID == ws.ActiveActorID {
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.guard_bribe_busted", nil), nil)
			}
		}
	}

	if ent.ID != ws.ActiveActorID || len(ws.PendingInterrupts) > 0 {
		return nil
	}

	// Parole board periodic hearing trigger.
	if ps.OrigSentenceMonths >= 12 && ps.NextParoleTick > 0 && ws.Clock.Tick >= ps.NextParoleTick && ws.Clock.Tick < pc.IncarceratedUntilTick {
		_, priorFel := modern.CountActiveConvictions(pc.CriminalRecord)
		pOdds := modern.ComputeParoleOdds(ps.GoodBehavior, ps.PrisonEduCompleted, priorFel <= 1, pc.LegalDefenseTier, ps.Infractions, guardParolePullBonus(ws, ent.ID))
		intr := modern.BuildPrisonParoleInterrupt(ws.Clock.Tick, ps.ServedMonths, pOdds.FinalOdds)
		intr.EventSeq = ws.NextEventSeq()
		ws.EnqueueInterrupt(intr)
		ps.NextParoleTick = ws.Clock.Tick + 12
		return nil
	}

	// Prison baseline events & §2.5.1 guard/inmate networking events (cooldown >= 4 ticks).
	if ws.Clock.Tick-pc.LastPrisonNetTick >= 4 {
		rng := kernel.SplitRNG(ws.Seed, "prison_event", ent.ID, ws.Clock.Tick)
		if rng.Float64() < 0.28 {
			if firePrisonEvent(ctx, ent, pc, cc, gov, rng) {
				pc.LastPrisonNetTick = ws.Clock.Tick
			}
		}
	}
	return nil
}

func firePrisonEvent(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	cc modern.CountryComponent,
	gov modern.CountryGovernanceProfile,
	rng *kernel.RNG,
) bool {
	ws := ctx.State
	ps := pc.PrisonState
	totNet, fixCount, synCount := modern.CountUnderworldB6aContacts(ws, ent.ID)
	totContacts := modern.CountNonFamilyLivingContacts(ws, ent.ID)
	canB6a := totContacts < modern.MaxNonFamilyLivingContacts && totNet < modern.MaxUnderworldB6aContacts

	canNetEvent := func(storyletID string) bool {
		if pc.PrisonNetCooldowns != nil && pc.PrisonNetCooldowns[storyletID] > ws.Clock.Tick {
			return false
		}
		return true
	}

	type netCand struct {
		id     string
		weight float64
	}
	var pool []netCand
	if canB6a && fixCount < modern.MaxFixerContacts && gov.CorruptionIndex >= 0.35 && canNetEvent(modern.StoryletGuardContrabandProp) {
		pool = append(pool, netCand{modern.StoryletGuardContrabandProp, 1.3})
	}
	if canB6a && fixCount < modern.MaxFixerContacts && ps.GoodBehavior >= 60 && canNetEvent(modern.StoryletGuardParolePull) {
		pool = append(pool, netCand{modern.StoryletGuardParolePull, 1.2})
	}
	if canB6a && fixCount < modern.MaxFixerContacts && (ps.OrigSentenceMonths >= 12 || latestConvictionClass(pc.CriminalRecord) == modern.OffenseClassFelWhiteCol) && canNetEvent(modern.StoryletInmateWhiteCollarCell) {
		pool = append(pool, netCand{modern.StoryletInmateWhiteCollarCell, 1.3})
	}
	if canB6a && synCount < modern.MaxSyndicateContacts && (pc.UnderworldRep >= 10 || ps.Routine == modern.PrisonRoutineHustle || ps.OrigSentenceMonths >= 18) && canNetEvent(modern.StoryletInmateSyndicateLt) {
		pool = append(pool, netCand{modern.StoryletInmateSyndicateLt, 1.3})
	}
	pool = append(pool,
		netCand{modern.StoryletPrisonYardConflict, 1.0},
		netCand{modern.StoryletPrisonLegalClinic, 0.9},
		netCand{modern.StoryletPrisonInfirmaryCheck, 0.9},
	)

	var sumW float64
	for _, c := range pool {
		sumW += c.weight
	}
	pick := rng.Float64() * sumW
	chosen := pool[len(pool)-1].id
	for _, c := range pool {
		pick -= c.weight
		if pick <= 0 {
			chosen = c.id
			break
		}
	}

	if pc.PrisonNetCooldowns == nil {
		pc.PrisonNetCooldowns = make(map[string]kernel.Tick)
	}
	switch chosen {
	case modern.StoryletGuardContrabandProp:
		npc := spawnPrisonContactNPC(ctx, pc, cc.ISO3, rng, 34, "prison_guard")
		pc.PrisonNetCooldowns[chosen] = ws.Clock.Tick + 24
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_%s_%d", chosen, ws.Clock.Tick),
			StoryletID: chosen,
			Tick:       ws.Clock.Tick,
			PhaseOrder: int(kernel.PhaseEvents),
			EventSeq:   ws.NextEventSeq(),
			TargetID:   npc.ID,
			Title:      kernel.NewTextRef("modern.story.prison_guard_contraband.title", map[string]kernel.ParamValue{"Target": kernel.EntityParam(npc.ID)}),
			Body:       kernel.NewTextRef("modern.story.prison_guard_contraband.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(npc.ID)}),
			Choices: []kernel.InterruptChoice{
				{ID: "decline_clean", Label: kernel.NewTextRef("modern.story.prison_guard_contraband.choice_clean", nil)},
				{ID: "trade_rumors", Label: kernel.NewTextRef("modern.story.prison_guard_contraband.choice_info", nil)},
				{ID: "smuggle_channel", Label: kernel.NewTextRef("modern.story.prison_guard_contraband.choice_smuggle", nil)},
			},
		})
	case modern.StoryletGuardParolePull:
		npc := spawnPrisonContactNPC(ctx, pc, cc.ISO3, rng, 38, "prison_guard")
		pc.PrisonNetCooldowns[chosen] = ws.Clock.Tick + 24
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_%s_%d", chosen, ws.Clock.Tick),
			StoryletID: chosen,
			Tick:       ws.Clock.Tick,
			PhaseOrder: int(kernel.PhaseEvents),
			EventSeq:   ws.NextEventSeq(),
			TargetID:   npc.ID,
			Title:      kernel.NewTextRef("modern.story.prison_guard_parole.title", map[string]kernel.ParamValue{"Target": kernel.EntityParam(npc.ID)}),
			Body:       kernel.NewTextRef("modern.story.prison_guard_parole.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(npc.ID)}),
			Choices: []kernel.InterruptChoice{
				{ID: "certify_conduct", Label: kernel.NewTextRef("modern.story.prison_guard_parole.choice_certify", nil)},
				{ID: "scrub_writeups", Label: kernel.NewTextRef("modern.story.prison_guard_parole.choice_scrub", nil)},
				{ID: "bribe_escape", Label: kernel.NewTextRef("modern.story.prison_guard_parole.choice_escape", nil)},
			},
		})
	case modern.StoryletInmateWhiteCollarCell:
		npc := spawnPrisonContactNPC(ctx, pc, cc.ISO3, rng, 42, "white_collar_inmate")
		pc.PrisonNetCooldowns[chosen] = ws.Clock.Tick + 24
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_%s_%d", chosen, ws.Clock.Tick),
			StoryletID: chosen,
			Tick:       ws.Clock.Tick,
			PhaseOrder: int(kernel.PhaseEvents),
			EventSeq:   ws.NextEventSeq(),
			TargetID:   npc.ID,
			Title:      kernel.NewTextRef("modern.story.prison_inmate_wc.title", map[string]kernel.ParamValue{"Target": kernel.EntityParam(npc.ID)}),
			Body:       kernel.NewTextRef("modern.story.prison_inmate_wc.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(npc.ID)}),
			Choices: []kernel.InterruptChoice{
				{ID: "study_circle", Label: kernel.NewTextRef("modern.story.prison_inmate_wc.choice_study", nil)},
				{ID: "commissary_budget", Label: kernel.NewTextRef("modern.story.prison_inmate_wc.choice_budget", nil)},
				{ID: "shell_blueprints", Label: kernel.NewTextRef("modern.story.prison_inmate_wc.choice_shell", nil)},
			},
		})
	case modern.StoryletInmateSyndicateLt:
		npc := spawnPrisonContactNPC(ctx, pc, cc.ISO3, rng, 36, "syndicate_lt")
		pc.PrisonNetCooldowns[chosen] = ws.Clock.Tick + 24
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_%s_%d", chosen, ws.Clock.Tick),
			StoryletID: chosen,
			Tick:       ws.Clock.Tick,
			PhaseOrder: int(kernel.PhaseEvents),
			EventSeq:   ws.NextEventSeq(),
			TargetID:   npc.ID,
			Title:      kernel.NewTextRef("modern.story.prison_inmate_lt.title", map[string]kernel.ParamValue{"Target": kernel.EntityParam(npc.ID)}),
			Body:       kernel.NewTextRef("modern.story.prison_inmate_lt.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(npc.ID)}),
			Choices: []kernel.InterruptChoice{
				{ID: "keep_distance", Label: kernel.NewTextRef("modern.story.prison_inmate_lt.choice_distance", nil)},
				{ID: "block_solidarity", Label: kernel.NewTextRef("modern.story.prison_inmate_lt.choice_solidarity", nil)},
				{ID: "syndicate_sponsor", Label: kernel.NewTextRef("modern.story.prison_inmate_lt.choice_sponsor", nil)},
			},
		})
	case modern.StoryletPrisonYardConflict:
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_%s_%d", chosen, ws.Clock.Tick),
			StoryletID: chosen,
			Tick:       ws.Clock.Tick,
			PhaseOrder: int(kernel.PhaseEvents),
			EventSeq:   ws.NextEventSeq(),
			Title:      kernel.NewTextRef("modern.story.prison_yard_conflict.title", nil),
			Body:       kernel.NewTextRef("modern.story.prison_yard_conflict.body", nil),
			Choices: []kernel.InterruptChoice{
				{ID: "stand_ground", Label: kernel.NewTextRef("modern.story.prison_yard_conflict.stand", nil)},
				{ID: "pay_tribute", Label: kernel.NewTextRef("modern.story.prison_yard_conflict.pay", nil)},
				{ID: "report_guards", Label: kernel.NewTextRef("modern.story.prison_yard_conflict.guards", nil)},
			},
		})
	case modern.StoryletPrisonLegalClinic:
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_%s_%d", chosen, ws.Clock.Tick),
			StoryletID: chosen,
			Tick:       ws.Clock.Tick,
			PhaseOrder: int(kernel.PhaseEvents),
			EventSeq:   ws.NextEventSeq(),
			Title:      kernel.NewTextRef("modern.story.prison_legal_clinic.title", nil),
			Body:       kernel.NewTextRef("modern.story.prison_legal_clinic.body", nil),
			Choices: []kernel.InterruptChoice{
				{ID: "file_appeal", Label: kernel.NewTextRef("modern.story.prison_legal_clinic.appeal", nil)},
				{ID: "tutor_inmates", Label: kernel.NewTextRef("modern.story.prison_legal_clinic.tutor", nil)},
			},
		})
	case modern.StoryletPrisonInfirmaryCheck:
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_%s_%d", chosen, ws.Clock.Tick),
			StoryletID: chosen,
			Tick:       ws.Clock.Tick,
			PhaseOrder: int(kernel.PhaseEvents),
			EventSeq:   ws.NextEventSeq(),
			Title:      kernel.NewTextRef("modern.story.prison_infirmary_check.title", nil),
			Body:       kernel.NewTextRef("modern.story.prison_infirmary_check.body", nil),
			Choices: []kernel.InterruptChoice{
				{ID: "clinic_care", Label: kernel.NewTextRef("modern.story.prison_infirmary_check.free", nil)},
				{ID: "specialist_care", Label: kernel.NewTextRef("modern.story.prison_infirmary_check.private", nil)},
				{ID: "tough_it_out", Label: kernel.NewTextRef("modern.story.prison_infirmary_check.tough", nil)},
			},
		})
	}
	return true
}

func spawnPrisonContactNPC(ctx *kernel.TickContext, pc *modern.PersonComponent, iso3 string, rng *kernel.RNG, ageBase int, roleTag string) *kernel.Entity {
	ws := ctx.State
	if iso3 == "" {
		iso3 = "USA"
	}
	sex := modern.BioSexMale
	if rng.Float64() < 0.35 {
		sex = modern.BioSexFemale
	}
	ident := statsdb.GenerateIdentityForSex(rng, iso3, sex)
	age := ageBase + rng.IntN(14)
	npc := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(ident.FullNameEN),
			"ru": kernel.StrParam(ident.FullNameRU),
		}),
		BaseStats: map[kernel.StatID]float64{
			statHealth:    86,
			statStress:    24,
			statEducation: 52,
		},
		Tags:      map[string]bool{"prison_contact": true, roleTag: true},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	_ = kernel.SetComponent(npc, ctx.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:         ident.FullNameEN,
		FullNameRU:         ident.FullNameRU,
		NationalityEN:      ident.NationalityEN,
		NationalityRU:      ident.NationalityRU,
		BiologicalSex:      sex,
		GenderIdentity:     sex,
		AgeYears:           age,
		BirthTick:          ws.Clock.Tick - kernel.Tick(age*12),
		ResidenceCountryID: pc.ResidenceCountryID,
		ResidenceCityID:    pc.ResidenceCityID,
	})
	// v2.19.0 I3: Hydrate spawned prison contacts with real CareerComponent & seeded ledger balances (not hollow stubs).
	if cc, hasCC := actorCountry(ws, ctx.Components, pc.ResidenceCountryID); hasCC && cc.Currency != "" {
		var firmID kernel.EntityID
		for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
			fEnt := ws.Entities.Get(fid)
			if fEnt != nil && fEnt.Alive {
				if fc, okF, _ := kernel.BorrowComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); okF && fc.CityID == pc.ResidenceCityID {
					firmID = fid
					break
				}
			}
		}
		rung := 1 + rng.IntN(3)
		sal := kernel.Amount(240_000 + rng.IntN(320_000))
		_ = kernel.SetComponent(npc, ctx.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID:        firmID,
			EmployerCityID:    pc.ResidenceCityID,
			EmployerCountryID: pc.ResidenceCountryID,
			SectorID:          "services",
			TrackID:           "public_safety",
			Rung:              rung,
			Currency:          cc.Currency,
			MonthlySalary:     sal,
			BaseMonthlySalary: sal,
			Performance:       65,
		})
		if firmID != 0 {
			ws.Graph.Add(kernel.Relation{
				From: npc.ID, To: firmID, Kind: kernel.RelEmployedBy, Strength: 60, CreatedAt: ws.Clock.Tick,
			})
		}
		seedCash := sal * 3
		if cc.HouseholdPoolID != 0 && ws.Ledger != nil {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, npc.ID, cc.Currency, seedCash, "legal:contact_seed", true)
		}
	}
	return npc
}

func tickPretrialArrested(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent) bool {
	ws := ctx.State
	if pc.PendingCase == nil {
		return false
	}
	changed := false
	if pc.PendingCase.DetainedPretrial {
		suspendEmploymentInCustody(ctx, ent, pc)
		ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+2.0, 0, 100)
		ent.BaseStats[statHealth] = kernel.Clamp(ent.BaseStats[statHealth]-0.35, 5, 100)
		if pc.PendingCase.PleaMonths > 1 {
			pc.PendingCase.PleaMonths--
		}
		if pc.PendingCase.TrialMonths > 1 {
			pc.PendingCase.TrialMonths--
		}
		changed = true
	}
	if ws.Clock.Tick >= pc.PendingCase.TrialTick &&
		!modern.HasPendingInterruptStorylet(ws, modern.StoryletCriminalCourtHearing) &&
		!modern.HasPendingInterruptStorylet(ws, modern.StoryletCriminalArrestBooking) {
		_, priorFel := modern.CountActiveConvictions(pc.CriminalRecord)
		hasRetainer := pc.TaxRetainerActive || ent.Tags["retained_counsel"]
		tOdds := modern.ComputeCriminalTrialOddsForISO(
			pc.PendingCase.CountryISO3,
			pc.LegalDefenseTier,
			pc.PendingCase.EvidenceStrength,
			priorFel,
			ent.BaseStats[statReputation],
			pc.Innate.Normalized().Charisma,
			hasRetainer,
		)
		intr := modern.BuildCriminalCourtInterrupt(ws.Clock.Tick, *pc.PendingCase, tOdds.FinalOdds)
		intr.EventSeq = ws.NextEventSeq()
		ws.EnqueueInterrupt(intr)
		changed = true
	}
	return changed
}

func tickFugitiveStatus(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent) bool {
	ws := ctx.State
	if pc.PendingCase == nil {
		return false
	}
	cc, _ := actorCountry(ws, ctx.Components, pc.ResidenceCountryID)
	gov := modern.EffectiveCountryGovernance(cc)
	clr := gov.EnforcementClearanceMult
	if clr <= 0 {
		clr = 1.0
	}
	pCap := modern.AnnualToTickHazard(0.35, 12) * clr
	if pc.PendingCase.CountryISO3 != "" && cc.ISO3 != pc.PendingCase.CountryISO3 && gov.RuleOfLaw < 55 {
		pCap *= 0.50
	}
	if kernel.SplitRNG(ws.Seed, "fugitive_capture", ent.ID, ws.Clock.Tick).Float64() < kernel.Clamp(pCap, 0.01, 0.25) {
		pc.LegalStatus = modern.LegalStatusArrested
		pc.PendingCase.DetainedPretrial = true
		pc.PendingCase.TrialTick = ws.Clock.Tick + 1
		return true
	}
	return false
}

func tickParoleSupervision(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent) bool {
	ws := ctx.State
	if pc.ParoleMonthsRemaining > 0 {
		pc.ParoleMonthsRemaining--
	}
	if pc.ParoleMonthsRemaining <= 0 || (pc.ParoleUntilTick > 0 && ws.Clock.Tick >= pc.ParoleUntilTick) {
		for i := len(pc.CriminalRecord) - 1; i >= 0; i-- {
			if pc.CriminalRecord[i].CompletedTick == 0 {
				pc.CriminalRecord[i].CompletedTick = ws.Clock.Tick
				break
			}
		}
		pc.LegalStatus = modern.LegalStatusClean
		pc.ParoleUntilTick = 0
		pc.ParoleMonthsRemaining = 0
		if ent.ID == ws.ActiveActorID {
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.parole_completed", nil), nil)
		}
	}
	return true
}

func tickTaxCompliance(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, status string) bool {
	ws := ctx.State
	changed := false
	liquidUSD := modern.ComputeLiquidUSD(ws, ent.ID)
	totalNWUSD := modern.EstimateNetWorthUSD(ws, ctx.Components, ent.ID)
	var lobbyInfluence float64
	var resISO string
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, hasC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); hasC {
			lobbyInfluence = cc.LobbyInfluence
			resISO = cc.ISO3
		}
	}

	var delta float64
	if pc.OffshoreBalanceUSD >= offshoreWatchUSD {
		delta += 1.2 + kernel.Clamp(float64(pc.OffshoreBalanceUSD)/50_000_000.0, 0, 4.0)
	}
	switch {
	case totalNWUSD >= 2_000_000_000: // >= $20M
		delta += 0.85
	case totalNWUSD >= 500_000_000: // >= $5M
		delta += 0.50
	case totalNWUSD >= highWealthThresholdUSD: // >= $2M
		delta += 0.25
	}
	if lobbyInfluence >= 0.25 {
		delta += 0.35
	}
	if pc.ResidencyMonths >= 6 && !modern.IsTerritorialTaxISO(resISO) {
		for _, oe := range ws.Graph.Outgoing(ent.ID, kernel.RelOwns) {
			bEnt := ws.Entities.Get(oe.To)
			if bEnt == nil || !bEnt.Alive || (bEnt.Kind != kernel.KindBusiness && bEnt.Kind != kernel.KindFirm) {
				continue
			}
			fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, ctx.Components, modern.CompFirm)
			if !okF || !fc.PlayerOwned || fc.HasGM {
				continue
			}
			if bCityEnt := ws.Entities.Get(fc.CityID); bCityEnt != nil {
				if bCity, okC, _ := kernel.GetComponent[modern.CityComponent](bCityEnt, ctx.Components, modern.CompCity); okC && bCity.CountryID != 0 && bCity.CountryID != pc.ResidenceCountryID {
					delta += 0.8
					break
				}
			}
		}
	}
	if pc.LegalDefenseTier > 0 {
		delta -= 0.55 * float64(pc.LegalDefenseTier)
	}
	if pc.TaxRetainerActive || ent.Tags["retained_counsel"] {
		delta -= 0.35
	}
	if pc.OffshoreBalanceUSD < offshoreWatchUSD && totalNWUSD < highWealthThresholdUSD {
		delta -= 0.85
	}
	// v0.17.2 Media Scrutiny: active public officeholders holding offshore accounts or illicit proceeds draw 1.8x ComplianceRisk accrual.
	if delta > 0 && pc.CivicOffice != nil && pc.CivicOffice.Rung >= 1 &&
		(pc.OffshoreBalanceUSD > 0 || pc.DirtyProceedsUSD > 0 || pc.CivicOffice.IllicitFundsTaken > 0) {
		delta *= 1.8
	}

	minRiskFloor := 0.0
	if hasUnexpungedWhiteCollar(pc.CriminalRecord) {
		minRiskFloor = 15.0
	}
	nextRisk := kernel.Clamp(pc.ComplianceRisk+delta, minRiskFloor, 100)
	if math.Abs(nextRisk-pc.ComplianceRisk) > 1e-6 {
		pc.ComplianceRisk = nextRisk
		changed = true
	}

	if pc.ComplianceRisk >= 35.0 && status == modern.LegalStatusClean {
		pc.LegalStatus = modern.LegalStatusUnderAudit
		changed = true
	} else if pc.ComplianceRisk < 25.0 && status == modern.LegalStatusUnderAudit {
		pc.LegalStatus = modern.LegalStatusClean
		changed = true
	}

	if pc.ComplianceRisk >= 65.0 && ws.StoryletCooldowns[StoryletTaxEnforcement] <= ws.Clock.Tick && !hasPendingEnforcement(ws) {
		fineUSD := computeEnforcementFineUSD(liquidUSD, totalNWUSD, pc.OffshoreBalanceUSD)
		agg := modern.AggregateActorItemEffects(ws, ctx.Components, ctx.Catalog, ent.ID, nil, nil, pc, nil)
		if agg.AuditPenaltyDiscount > 0 {
			disc := kernel.Clamp(agg.AuditPenaltyDiscount, 0, 0.60)
			if scaledFine, fErr := kernel.MulDiv(fineUSD, int64(math.Round((1.0-disc)*10_000)), 10_000); fErr == nil && scaledFine > 0 {
				fineUSD = scaledFine
			}
		}
		pc.LegalStatus = modern.LegalStatusIndicted
		pc.FineOwedUSD = fineUSD
		ws.StoryletCooldowns[StoryletTaxEnforcement] = ws.Clock.Tick + 24
		indictShock := modern.StressEventShockWithEarned(18.0, pc.Innate, pc.CongenitalTraits, pc.EarnedTraits, pc.CrisisAdaptation)
		ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+indictShock, 0, 100)
		pc.CrisisAdaptation = modern.BumpCrisisAdaptation(pc.CrisisAdaptation, 0.20)
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_%s_%d", StoryletTaxEnforcement, ws.Clock.Tick),
			StoryletID: StoryletTaxEnforcement,
			Tick:       ws.Clock.Tick,
			PhaseOrder: int(kernel.PhaseEvents),
			EventSeq:   ws.NextEventSeq(),
			Title:      kernel.NewTextRef("modern.story.tax_enforcement.title", nil),
			Body:       kernel.NewTextRef("modern.story.tax_enforcement.body", nil),
			Choices: []kernel.InterruptChoice{
				{ID: ChoiceSettleFine, Label: kernel.NewTextRef("modern.story.tax_enforcement.choice_settle", nil)},
				{ID: ChoiceContestTrial, Label: kernel.NewTextRef("modern.story.tax_enforcement.choice_contest", nil)},
				{ID: ChoiceDeferredPlan, Label: kernel.NewTextRef("modern.story.tax_enforcement.choice_deferred", nil)},
			},
		})
		changed = true
	}
	return changed
}

func suspendEmploymentInCustody(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent) {
	ws := ctx.State
	if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
		pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, car, ws.Clock.Tick, 0)
		_ = kernel.SetComponent(ent, ctx.Components, modern.CompCareer, modern.CareerComponent{})
	}
	if edges := ws.Graph.Outgoing(ent.ID, kernel.RelEmployedBy); len(edges) > 0 {
		for _, e := range edges {
			ws.Graph.Remove(e.ID)
		}
		_ = kernel.SetComponent(ent, ctx.Components, modern.CompCareer, modern.CareerComponent{})
	}
}

func actorCountry(ws *kernel.WorldState, reg *kernel.ComponentRegistry, countryID kernel.EntityID) (modern.CountryComponent, bool) {
	if ws == nil || countryID == 0 {
		return modern.CountryComponent{}, false
	}
	cEnt := ws.Entities.Get(countryID)
	if cEnt == nil {
		return modern.CountryComponent{}, false
	}
	cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, reg, modern.CompCountry)
	return cc, ok
}

func hasUnexpungedWhiteCollar(record []modern.ConvictionRecord) bool {
	for _, r := range record {
		if !r.Expunged && r.Class == modern.OffenseClassFelWhiteCol {
			return true
		}
	}
	return false
}

func latestConvictionClass(record []modern.ConvictionRecord) string {
	if len(record) == 0 {
		return ""
	}
	return record[len(record)-1].Class
}

func guardParolePullBonus(ws *kernel.WorldState, actorID kernel.EntityID) float64 {
	if ws == nil || ws.Graph == nil {
		return 0
	}
	for _, e := range ws.Graph.Outgoing(actorID, kernel.RelFixer) {
		if slices.Contains(e.Tags, "role:prison_guard") || slices.Contains(e.Tags, "role:corrupt_guard") {
			return 0.25
		}
	}
	return 0
}

// ComputeTrialAcquittalOdds returns the deterministic acquittal probability for tax compliance Contest Trial.
func ComputeTrialAcquittalOdds(defenseTier int, reputation float64) float64 {
	return ComputeTrialAcquittalOddsWithRetainer(defenseTier, reputation, false)
}

// ComputeTrialAcquittalOddsWithRetainer adds a +10% acquittal bonus when retained tax counsel is active.
func ComputeTrialAcquittalOddsWithRetainer(defenseTier int, reputation float64, hasRetainer bool) float64 {
	odds := 0.35 + 0.22*float64(defenseTier) + kernel.Clamp(reputation*0.002, -0.10, 0.15)
	if hasRetainer {
		odds += 0.10
	}
	return kernel.Clamp(odds, 0.10, 0.90)
}

func computeEnforcementFineUSD(liquidUSD, totalNWUSD, offshoreUSD kernel.Amount) kernel.Amount {
	offPortion, _ := kernel.MulDiv(offshoreUSD, 12, 100)
	nonOffNW := totalNWUSD - offshoreUSD
	if nonOffNW < 0 {
		nonOffNW = 0
	}
	nwPortion, _ := kernel.MulDiv(nonOffNW, 15, 1000)
	fine := offPortion + nwPortion
	if fine < minEnforcementFineUSD {
		fine = minEnforcementFineUSD
	}
	capBase := liquidUSD + offshoreUSD
	if thirdNW := totalNWUSD / 3; thirdNW > capBase {
		capBase = thirdNW
	}
	capAmt, _ := kernel.MulDiv(capBase, 30, 100)
	if capAmt > minEnforcementFineUSD && fine > capAmt {
		fine = capAmt
	}
	return fine
}

func hasPendingEnforcement(ws *kernel.WorldState) bool {
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == StoryletTaxEnforcement {
			return true
		}
	}
	return false
}

func tickWitnessProtectionAndRICO(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, status string) (bool, error) {
	ws := ctx.State
	syn, hasSyn, err := kernel.GetComponent[modern.SyndicateProfileComponent](ent, ctx.Components, modern.CompSyndicate)
	if err != nil || !hasSyn {
		return false, err
	}
	cc, hasCC := actorCountry(ws, ctx.Components, pc.ResidenceCountryID)
	gov := modern.EffectiveCountryGovernance(cc)
	fx := 1.0
	if hasCC && ws.Ledger != nil && ws.Ledger.FXRates[cc.Currency] > 0 {
		fx = ws.Ledger.FXRates[cc.Currency]
	}

	pcChanged := false
	synChanged := false

	// 1. USMS WITSEC stipend, compliance check & protocol-breach ambush hazard.
	if syn.InWitnessProtection {
		if syn.WitnessOriginCityID != 0 && pc.ResidenceCityID == syn.WitnessOriginCityID {
			syn.ProtocolBroken = true
			syn.InWitnessProtection = false
			synChanged = true
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.witsec_protocol_breach", nil), nil)
		} else if ws.Clock.Tick < syn.WitnessStipendUntil && hasCC && cc.TreasuryID != 0 {
			var scaledCityWage kernel.Amount
			if ciEnt := ws.Entities.Get(pc.ResidenceCityID); ciEnt != nil {
				if city, okC, _ := kernel.GetComponent[modern.CityComponent](ciEnt, ctx.Components, modern.CompCity); okC && city.MedianFormalWage > 0 {
					scaledCityWage = modern.ScaleLocalReal2026(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
				}
			}
			usCPI := modern.USCPIIndex(ws, ctx.Components)
			if scaledCityWage <= 0 {
				scaledCityWage = modern.ScaleUSDReal2026ToLocal(300_000, usCPI, fx)
			}
			stipend := scaledCityWage / 2
			minStipend := modern.ScaleUSDReal2026ToLocal(50_000, usCPI, fx)
			if stipend < minStipend {
				stipend = minStipend
			}
			if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, ent.ID, cc.Currency, stipend, "crime:witsec_stipend", true); err != nil {
				return pcChanged, err
			}
		}
	}

	if syn.ProtocolBroken &&
		ws.Clock.Tick >= ws.StoryletCooldowns[modern.StoryletWITSECRetaliation] &&
		!modern.HasPendingInterruptStorylet(ws, modern.StoryletWITSECRetaliation) {
		aggLegal := modern.AggregateActorItemEffects(ws, ctx.Components, ctx.Catalog, ent.ID, nil, nil, pc, nil)
		ambushHazard := modern.AnnualToTickHazard(0.18, 12) * math.Max(0.15, 1.0-aggLegal.CrimeHazardDiscount)
		if kernel.SplitRNG(ws.Seed, "witsec_ambush", ent.ID, ws.Clock.Tick).Float64() < ambushHazard {
			ws.StoryletCooldowns[modern.StoryletWITSECRetaliation] = ws.Clock.Tick + 12
			intr := modern.BuildWITSECRetaliationInterrupt(ws.Clock.Tick)
			intr.EventSeq = ws.NextEventSeq()
			ws.EnqueueInterrupt(intr)
		}
	}

	// 2. RICO Conspiracy Indictment trigger when wiretaps & predicates reach threshold.
	if syn.Rank > modern.SyndRankNone && !syn.InWitnessProtection && pc.PendingCase == nil &&
		(status == modern.LegalStatusClean || status == modern.LegalStatusUnderAudit) &&
		((syn.Investigation.WiretapEvidence >= 75 && syn.Investigation.PredicateCount >= 2) || syn.Investigation.WiretapEvidence >= 90) &&
		!modern.HasPendingInterruptStorylet(ws, modern.StoryletRICOIndictment) {
		rngR := kernel.SplitRNG(ws.Seed, "rico_indictment", ent.ID, ws.Clock.Tick)
		illicitUSD := pc.DirtyProceedsUSD
		if illicitUSD < 5_000_000 {
			illicitUSD = 5_000_000
		}
		bailUSD := illicitUSD / 4
		if bailUSD > 50_000_000 {
			bailUSD = 50_000_000
		}
		if bailUSD < 1_000_000 {
			bailUSD = 1_000_000
		}
		trialMo := modern.ComputeRICOSentenceMonths(syn.Rank, syn.Investigation.PredicateCount, gov.SentencingMult, rngR)
		pleaMo := (trialMo * 60) / 100
		if pleaMo < 24 {
			pleaMo = 24
		}
		lc := modern.LegalCase{
			CaseID:           fmt.Sprintf("rico_%d_%d", ent.ID, ws.Clock.Tick),
			OffenseID:        modern.OffenseUndergroundRkt,
			Class:            modern.OffenseClassFelOrganized,
			CountryISO3:      cc.ISO3,
			IllicitUSD:       illicitUSD,
			EvidenceStrength: modern.EvidenceStrong,
			BailUSD:          bailUSD,
			PleaMonths:       pleaMo,
			PleaFineUSD:      bailUSD,
			TrialMonths:      trialMo,
			TrialFineUSD:     minAmt(illicitUSD, 100_000_000),
			ArrestedTick:     ws.Clock.Tick,
			TrialTick:        ws.Clock.Tick + 2,
		}
		acqOdds := modern.ComputeRICOTrialAcquittalOdds(modern.RICOTrialInput{
			LegalDefenseTier:    pc.LegalDefenseTier,
			PredicateCount:      syn.Investigation.PredicateCount,
			InformantTestifying: syn.Investigation.InformantTestifying,
			HasProsecutorBribe:  modern.HasActiveBribeRole(syn, modern.BribeProsecutorJudge),
			RuleOfLaw:           modern.CivicEffectiveRuleOfLaw(cc, ws.Clock.Tick),
		})
		pc.LegalStatus = modern.LegalStatusArrested
		pc.PendingCase = &lc
		pcChanged = true
		intr := modern.BuildRICOIndictmentInterrupt(ws.Clock.Tick, lc, acqOdds.FinalOdds)
		intr.EventSeq = ws.NextEventSeq()
		ws.EnqueueInterrupt(intr)
	}

	if synChanged {
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompSyndicate, syn); err != nil {
			return pcChanged, err
		}
	}
	return pcChanged, nil
}

func minAmt(a, b kernel.Amount) kernel.Amount {
	if a <= b {
		return a
	}
	return b
}
