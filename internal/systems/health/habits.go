package health

import (
	"fmt"
	"slices"
	"strconv"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
)

func tickHabitsAndYouth(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	hc *modern.HealthComponent,
	city *modern.CityComponent,
	cc *modern.CountryComponent,
	hasGeo, isActive, classroom, leaveOutFrightening bool,
) (pcChanged, hcChanged, diedByOverdose bool) {
	ws := ctx.State
	pid := ent.ID

	if hc.RehabUntilTick > 0 && ws.Clock.Tick >= hc.RehabUntilTick {
		hc.RehabUntilTick = 0
		hc.RehabInpatient = false
		hcChanged = true
		if isActive {
			ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.habit_rehab_done", nil), nil)
		}
	}

	var iso string
	var tobaccoPrev, audPrev float64
	if hasGeo {
		iso = cc.ISO3
		prof := modern.HealthProfileFor(*cc)
		tobaccoPrev = prof.TobaccoPrev
		audPrev = prof.AUDPrev
	} else {
		iso = "USA"
		tobaccoPrev = 0.16
		audPrev = 0.06
	}

	stress := ent.BaseStats[statStress]
	supportCount := -1

	// 1. Stress/bad-company-gated habit initiation (calm, well-adjusted characters do not spontaneously initiate).
	if pc.AgeYears >= 16 && pc.LegalStatus != modern.LegalStatusIncarcerated &&
		(stress >= 58 || pc.ChronicBurnout || hc.YouthConduct.BadCompanyLevel >= 1) {
		initRNG := kernel.SplitRNG(ws.Seed, "habit_init", pid, ws.Clock.Tick)
		stressBias := 0.0
		if stress >= 75 {
			stressBias = 0.65
		} else if stress >= 62 {
			stressBias = 0.25
		}
		badBias := 0.55 * float64(min(hc.YouthConduct.BadCompanyLevel, 2))
		anxBias := 0.0
		if modern.HasTrait(pc.EarnedTraits, modern.EarnedAnxious) || modern.HasTrait(pc.CongenitalTraits, modern.CongHighStrung) {
			anxBias = 0.35
		}
		candidates := []struct {
			kind    string
			minAge  int
			baseAnn float64
		}{
			{modern.HabitSmoking, 16, kernel.Clamp(tobaccoPrev*0.08, 0.004, 0.03)},
			{modern.HabitAlcohol, 16, kernel.Clamp(audPrev*0.14, 0.004, 0.028)},
			{modern.HabitSubstance, 18, 0.006},
		}
		for _, c := range candidates {
			if pc.AgeYears < c.minAge {
				continue
			}
			// Tier 0.2 (G2): Classroom mode disables HabitSubstance completely and disables <18 tobacco/alcohol initiation.
			if classroom && (c.kind == modern.HabitSubstance || pc.AgeYears < 18) {
				continue
			}
			cur, exists := modern.GetHabit(hc, c.kind)
			if exists && cur.Stage != modern.HabitStageNone {
				continue
			}
			factors := []modern.LogOddsFactor{
				{LabelKey: "modern.factor.stress", LogOddsDelta: stressBias},
				{LabelKey: "modern.factor.bad_company", LogOddsDelta: badBias},
				{LabelKey: "modern.factor.anxious", LogOddsDelta: anxBias},
			}
			if relBias := modern.HabitAbstinenceLogOdds(c.kind, modern.ReligionID(pc.ReligionID), modern.ReligiosityLevel(pc.Religiosity)); relBias != 0 {
				factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.belief", LogOddsDelta: relBias})
			}
			pAnn := modern.ComputeLogOddsProb(c.baseAnn, factors, 0.002, 0.18)
			if initRNG.Float64() < modern.AnnualToTickHazard(pAnn, 12) {
				hc.Habits = modern.UpsertHabit(hc.Habits, modern.HabitTrackState{
					Kind:  c.kind,
					Stage: modern.HabitStageCasual,
				})
				hcChanged = true
				if isActive {
					ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.habit_started", map[string]kernel.ParamValue{
						"Kind":  kernel.RefParam(kernel.NewTextRef("modern.habit.kind."+c.kind, nil)),
						"Stage": kernel.RefParam(kernel.NewTextRef("modern.habit.stage.casual", nil)),
					}), nil)
				}
			}
		}
	}

	// 2. Progress active habits: escalation, SFC cash cost, tolerance/wear, remission & H2 hybrid relapse.
	wil := pc.Innate.Normalized().Willpower
	totalEffPen := 0.0
	for i := range hc.Habits {
		h := &hc.Habits[i]
		switch h.Stage {
		case modern.HabitStageCasual, modern.HabitStageDependent:
			h.ExposureMonths++
			hcChanged = true

			if h.Stage == modern.HabitStageCasual {
				if classroom && h.Kind == modern.HabitSubstance {
					// Classroom safety: transition any pre-existing save substance habit to remission cleanly.
					h.Stage = modern.HabitStageRemission
					h.WithdrawalLeft = 0
					hcChanged = true
					continue
				}
				escRNG := kernel.SplitRNG(ws.Seed, "habit_esc_"+h.Kind, pid, ws.Clock.Tick)
				var fBuf [6]modern.LogOddsFactor
				factors := fBuf[:0]
				// Tier 1: Substance-specific base transition hazard + Weibull early-exposure peak (Years 1-3) + <18 initiation risk.
				baseEscAnn := 0.075
				switch h.Kind {
				case modern.HabitSmoking:
					baseEscAnn = 0.14 // Nicotine highest first-use-to-dependence transition (~32% cumulative)
				case modern.HabitSubstance:
					baseEscAnn = 0.11 // Illicit substance elevated dependence risk (~20-23%)
				case modern.HabitAlcohol:
					baseEscAnn = 0.065 // Alcohol (~15-20% cumulative)
				}
				if h.ExposureMonths <= 36 {
					// Weibull early-exposure peak (Years 1-3 highest transition hazard, decaying after).
					factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.early_exposure", LogOddsDelta: 0.35})
				} else if h.ExposureMonths > 72 {
					factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.late_exposure", LogOddsDelta: -0.45})
				}
				initAge := pc.AgeYears - h.ExposureMonths/12
				if initAge < 18 {
					factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.youth_initiation", LogOddsDelta: 0.65})
				}
				if ent.BaseStats[statStress] >= 60 {
					factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.stress", LogOddsDelta: 0.70})
				}
				if wil < 10 {
					factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.willpower", LogOddsDelta: float64(10-wil) * 0.12})
				}
				if modern.HasTrait(pc.EarnedTraits, modern.EarnedAnxious) {
					factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.anxious", LogOddsDelta: 0.45})
				}
				if hc.YouthConduct.BadCompanyLevel >= 1 {
					factors = append(factors, modern.LogOddsFactor{LabelKey: "modern.factor.bad_company", LogOddsDelta: 0.50})
				}
				pEscAnn := modern.ComputeLogOddsProb(baseEscAnn, factors, 0.015, 0.55)
				if escRNG.Float64() < modern.AnnualToTickHazard(pEscAnn, 12) {
					h.Stage = modern.HabitStageDependent
					if isActive {
						ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.habit_escalated", map[string]kernel.ParamValue{
							"Kind": kernel.RefParam(kernel.NewTextRef("modern.habit.kind."+h.Kind, nil)),
						}), nil)
					}
				}
			}

			if hasGeo && cc.Currency != "" && cc.HouseholdPoolID != 0 {
				costUSD := modern.HabitMonthlyCostUSD(h.Kind, h.Stage)
				costLocal := modern.ComputeHealthServiceCostLocal(ws, ctx.Components, city, cc, costUSD, 1.0)
				if costLocal > 0 && ws.Ledger.Balance(pid, cc.Currency) >= costLocal {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, pid, cc.HouseholdPoolID, cc.Currency, costLocal, "health:habit", false)
				}
			}

			sDelta, hDelta, repDelta, effPen := modern.HabitToleranceStressAndWear(*h)
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+sDelta, 0, 100)
			if hDelta < 0 {
				hpFloor := 50.0
				if h.Stage == modern.HabitStageDependent {
					hpFloor = 38.0
				}
				nextHP := ent.BaseStats[statHealth] + hDelta
				if ent.BaseStats[statHealth] > hpFloor {
					if nextHP < hpFloor {
						nextHP = hpFloor
					}
					ent.BaseStats[statHealth] = kernel.Clamp(nextHP, 0, 100)
				}
			}
			if repDelta != 0 {
				ent.BaseStats["core:stat:reputation"] = kernel.Clamp(ent.BaseStats["core:stat:reputation"]+repDelta, -100, 100)
			}
			totalEffPen += effPen
			hc.HabitBioAgeYears = kernel.Clamp(hc.HabitBioAgeYears+modern.HabitBioAgeMonthlyDelta(*h, pc.AgeYears), 0, 16.0)

			// Substance dependence overdose hazard (~2.5%/yr baseline, +stress risk).
			// Tier 0.2 (G2): Disabled in classroom mode; replaced with non-lethal protective care under leaveOutFrightening.
			if h.Kind == modern.HabitSubstance && h.Stage == modern.HabitStageDependent && !classroom {
				odRNG := kernel.SplitRNG(ws.Seed, "habit_overdose", pid, ws.Clock.Tick)
				odAnn := 0.025
				if ent.BaseStats[statStress] >= 75 {
					odAnn = 0.040
				}
				if odRNG.Float64() < modern.AnnualToTickHazard(odAnn, 12) {
					if leaveOutFrightening {
						if isActive {
							hc.MedicalLeaveUntilTick = ws.Clock.Tick + 3
							hc.RehabUntilTick = ws.Clock.Tick + 3
							h.Stage = modern.HabitStageRemission
							h.WithdrawalLeft = 0
							ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-20.0, 0, 100)
							hcChanged = true
							ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.mh_classroom_medical_leave", nil), nil)
						}
					} else if isActive && !hasPendingInterrupt(ws, modern.StoryletHabitOverdoseCrisis) {
						enqueueOverdoseCrisisInterrupt(ws)
					} else if !isActive && odRNG.Float64() < 0.25 {
						pc.DeathCauseKey = modern.DeathCauseSubstanceOverdose
						pcChanged = true
						diedByOverdose = true
					}
				}
			}

		case modern.HabitStageRemission:
			h.MonthsSober++
			hcChanged = true
			hc.HabitBioAgeYears = kernel.Clamp(hc.HabitBioAgeYears+modern.HabitBioAgeMonthlyDelta(*h, pc.AgeYears), 0, 16.0)

			if h.WithdrawalLeft > 0 {
				wStress, _, _, _ := modern.HabitToleranceStressAndWear(*h)
				if hc.RehabUntilTick > ws.Clock.Tick {
					wStress = 0
				} else if h.MedAssistedUntilTick > ws.Clock.Tick {
					wStress *= 0.50
				}
				if wStress > 0 {
					ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+wStress, 0, 100)
				}
				h.WithdrawalLeft--
			}

			// Skip craving/relapse rolls while strictly inside an active inpatient rehab stay.
			if !hc.RehabInpatient || hc.RehabUntilTick <= ws.Clock.Tick {
				if supportCount < 0 {
					supportCount = countSupportiveNonUsingContacts(ws, pid)
				}
				effSupport := supportCount
				congBW, _, _ := modern.CongregationStressBuffer(modern.ReligionID(pc.ReligionID), modern.ReligiosityLevel(pc.Religiosity))
				if congBW > 0 && pc.AgeYears >= 18 && !pc.ChronicBurnout && effSupport < 2 {
					effSupport = 2
				}
				relIn := modern.RelapseFactorsInput{
					Willpower:          wil,
					Stress:             ent.BaseStats[statStress],
					EarnedTraits:       pc.EarnedTraits,
					CongenitalTraits:   pc.CongenitalTraits,
					TherapyActive:      hc.TherapyActive,
					RehabBoostActive:   h.RehabBoostUntilTick > ws.Clock.Tick,
					MedAssistedActive:  h.MedAssistedUntilTick > ws.Clock.Tick,
					SupportiveContacts: effSupport,
					BadCompanyLevel:    hc.YouthConduct.BadCompanyLevel,
					QuitAttempts:       h.QuitAttempts,
				}
				relRNG := kernel.SplitRNG(ws.Seed, "habit_relapse_"+h.Kind, pid, ws.Clock.Tick)
				monthsCompletedBefore := max(h.MonthsSober-1, 0)
				if ent.BaseStats[statStress] >= 80 {
					// H2 Non-blocking Auto-Lapse to Chronicle when Stress >= 80.
					relOdds := modern.ComputeRelapseOdds(h.Kind, monthsCompletedBefore, relIn).FinalOdds
					if relRNG.Float64() < relOdds {
						revertHabitToActive(h, ws.Clock.Tick)
						ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+6.0, 0, 100)
						if isActive {
							ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.habit_auto_lapse", map[string]kernel.ParamValue{
								"Kind":   kernel.RefParam(kernel.NewTextRef("modern.habit.kind."+h.Kind, nil)),
								"Stress": kernel.IntParam(int64(ent.BaseStats[statStress])),
							}), nil)
						}
					}
				} else {
					// H2 Interactive Craving Temptation modal via ComputeCravingResistOdds when Stress < 80.
					cravingCooldownReady := h.LastCravingTick == 0 || ws.Clock.Tick-h.LastCravingTick >= 6
					trigProb, resistRes := modern.ComputeCravingResistOdds(h.Kind, monthsCompletedBefore, relIn, false)
					if (!isActive || cravingCooldownReady) && relRNG.Float64() < trigProb {
						if isActive {
							sid := modern.CravingStoryletForHabit(h.Kind)
							if !hasPendingInterrupt(ws, sid) {
								h.LastCravingTick = ws.Clock.Tick
								hcChanged = true
								enqueueCravingInterrupt(ws, h.Kind)
							}
						} else if relRNG.Float64() >= resistRes.FinalOdds {
							revertHabitToActive(h, ws.Clock.Tick)
						}
					}
				}
			}
		}
	}

	if totalEffPen > 0 {
		_ = ws.Modifiers.Add(kernel.Modifier{
			ID:       "habit_eff:" + strconv.FormatUint(uint64(pid), 10),
			EntityID: pid,
			Stat:     statEfficiency,
			Op:       kernel.ModAdd,
			Value:    -kernel.Clamp(totalEffPen, 0, 0.45),
			Source:   kernel.NewTextRef("ui.habits.title", nil),
		})
	} else if ws.Modifiers.HasTarget(pid, statEfficiency) {
		ws.Modifiers.RemoveByID("habit_eff:" + strconv.FormatUint(uint64(pid), 10))
	}

	// 3. Youth Truancy & Bad Company Drift (Active Actor Ages 11-17).
	if isActive && pc.AgeYears >= 11 && pc.AgeYears < 18 && pc.LegalStatus != modern.LegalStatusIncarcerated {
		drift := 0.0
		if ent.BaseStats[statStress] >= 62 ||
			pc.SchoolStatus == modern.SchoolStatusNotEnrolled ||
			(ws.Focus == kernel.FocusRecover && wil <= 8) {
			drift = 1.5
		} else if pc.ChildSchoolPlan == modern.ChildSchoolPrivate || pc.ChildSchoolPlan == modern.ChildSchoolTutored {
			drift = -2.0
		}
		if drift != 0 {
			nextTruancy := kernel.Clamp(hc.YouthConduct.TruancyScore+drift, 0, 100)
			if nextTruancy != hc.YouthConduct.TruancyScore {
				hc.YouthConduct.TruancyScore = nextTruancy
				hcChanged = true
			}
		}

		// Maintain matching bad_influence friend edges while BadCompanyLevel >= 1.
		targetPeers := min(hc.YouthConduct.BadCompanyLevel, 2)
		if targetPeers > 0 {
			existingPeers := countBadInfluenceFriends(ws, pid)
			for existingPeers < targetPeers {
				spawnBadInfluenceFriend(ctx, ent, *pc, iso, existingPeers+1)
				existingPeers++
			}
		}

		if pc.AgeYears >= 12 &&
			!pc.HasAnyEnrolledDegree() &&
			pc.SchoolStatus == modern.SchoolStatusEnrolled &&
			!hc.YouthConduct.ExpulsionInterruptFired &&
			(hc.YouthConduct.TruancyScore >= 75 || hc.YouthConduct.DisciplinaryStrikes >= 3) &&
			!hasPendingInterrupt(ws, modern.StoryletYouthExpulsion) {
			hc.YouthConduct.ExpulsionInterruptFired = true
			hcChanged = true
			enqueueYouthExpulsionInterrupt(ws)
		}
	}

	return pcChanged, hcChanged, diedByOverdose
}

func revertHabitToActive(h *modern.HabitTrackState, tick kernel.Tick) {
	if h.ExposureMonths < 12 {
		h.Stage = modern.HabitStageCasual
	} else {
		h.Stage = modern.HabitStageDependent
	}
	h.MonthsSober = 0
	h.WithdrawalLeft = 0
	h.MedAssistedUntilTick = 0
	h.LastRelapseTick = tick
}

func countSupportiveNonUsingContacts(ws *kernel.WorldState, pid kernel.EntityID) int {
	kinds := [7]string{
		kernel.RelParent, kernel.RelSibling, kernel.RelSpouse, kernel.RelCivilPartner,
		kernel.RelChild, kernel.RelFriend, kernel.RelMentor,
	}
	count := 0
	for _, rk := range kinds {
		ws.Graph.ForEachOutgoing(pid, rk, func(edge *kernel.Relation) bool {
			if slices.Contains(edge.Tags, modern.RelTagBadInfluence) {
				return true
			}
			other := ws.Entities.Get(edge.OtherEnd(pid))
			if other == nil || !other.Alive || edge.Strength < 60 {
				return true
			}
			count++
			return true
		})
	}
	return count
}

func countBadInfluenceFriends(ws *kernel.WorldState, pid kernel.EntityID) int {
	n := 0
	ws.Graph.ForEachOutgoing(pid, kernel.RelFriend, func(edge *kernel.Relation) bool {
		if !slices.Contains(edge.Tags, modern.RelTagBadInfluence) {
			return true
		}
		if other := ws.Entities.Get(edge.OtherEnd(pid)); other != nil && other.Alive {
			n++
		}
		return true
	})
	return n
}

func spawnBadInfluenceFriend(ctx *kernel.TickContext, actor *kernel.Entity, pc modern.PersonComponent, iso string, idx int) {
	ws := ctx.State
	rng := kernel.SplitRNG(ws.Seed, fmt.Sprintf("bad_peer_%d", idx), actor.ID, ws.Clock.Tick)
	ident := statsdb.GenerateIdentity(rng, iso)
	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	peerAge := max(11, pc.AgeYears+rng.IntN(3)-1)
	peer := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		DefID: fmt.Sprintf("modern:bad_peer:%d:%d", ws.Clock.Tick, idx),
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(ident.FullNameEN),
			"ru": kernel.StrParam(ident.FullNameRU),
		}),
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":    86,
			"core:stat:stress":    32,
			"core:stat:education": 28,
		},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	_ = kernel.SetComponent(peer, ctx.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:            ident.FullNameEN,
		FullNameRU:            ident.FullNameRU,
		NationalityEN:         ident.NationalityEN,
		NationalityRU:         ident.NationalityRU,
		BirthCityID:           pc.ResidenceCityID,
		BirthTick:             ws.Clock.Tick - kernel.Tick(peerAge*int(tpy)),
		AgeYears:              peerAge,
		CitizenshipCountryID:  pc.ResidenceCountryID,
		ResidenceCountryID:    pc.ResidenceCountryID,
		ResidenceCityID:       pc.ResidenceCityID,
		TaxResidencyCountryID: pc.ResidenceCountryID,
		LifestyleTier:         modern.LifestyleModest,
		BandwidthCap:          100,
		Traits:                []string{"risk_taker"},
	})
	ws.Graph.Add(kernel.Relation{
		From:      actor.ID,
		To:        peer.ID,
		Kind:      kernel.RelFriend,
		Strength:  55,
		Tags:      []string{modern.RelTagBadInfluence},
		CreatedAt: ws.Clock.Tick,
	})
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.youth_bad_peer", map[string]kernel.ParamValue{
		"Name": kernel.EntityParam(peer.ID),
	}), nil)
}

func enqueueCravingInterrupt(ws *kernel.WorldState, kind string) {
	sid := modern.CravingStoryletForHabit(kind)
	prefix := "modern.story." + sid
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", sid, ws.Clock.Tick),
		StoryletID: sid,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef(prefix+".title", nil),
		Body:       kernel.NewTextRef(prefix+".body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "resist_craving", Label: kernel.NewTextRef(prefix+".choice_resist", nil)},
			{ID: "lean_on_support", Label: kernel.NewTextRef(prefix+".choice_support", nil)},
			{ID: "give_in_lapse", Label: kernel.NewTextRef(prefix+".choice_lapse", nil)},
		},
	})
}

func enqueueOverdoseCrisisInterrupt(ws *kernel.WorldState) {
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletHabitOverdoseCrisis, ws.Clock.Tick),
		StoryletID: modern.StoryletHabitOverdoseCrisis,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.habit_overdose_crisis.title", nil),
		Body:       kernel.NewTextRef("modern.story.habit_overdose_crisis.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "emergency_er", Label: kernel.NewTextRef("modern.story.habit_overdose_crisis.choice_er", nil)},
			{ID: "private_detox", Label: kernel.NewTextRef("modern.story.habit_overdose_crisis.choice_detox", nil)},
			{ID: "refuse_help", Label: kernel.NewTextRef("modern.story.habit_overdose_crisis.choice_refuse", nil)},
		},
	})
}

func enqueueYouthExpulsionInterrupt(ws *kernel.WorldState) {
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletYouthExpulsion, ws.Clock.Tick),
		StoryletID: modern.StoryletYouthExpulsion,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.youth_school_expulsion.title", nil),
		Body:       kernel.NewTextRef("modern.story.youth_school_expulsion.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "appeal_night_school", Label: kernel.NewTextRef("modern.story.youth_school_expulsion.choice_night_school", nil)},
			{ID: "probation_transfer", Label: kernel.NewTextRef("modern.story.youth_school_expulsion.choice_transfer", nil)},
			{ID: "drop_out", Label: kernel.NewTextRef("modern.story.youth_school_expulsion.choice_dropout", nil)},
		},
	})
}
