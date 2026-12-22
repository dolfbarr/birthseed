package household

import (
	"fmt"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (*System) v130ParentCareAndExtrasBW(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	pid kernel.EntityID,
	pc modern.PersonComponent,
) int {
	used := 0
	// Extracurricular shuttle/coordination BW: 2 per active minor child extra (waived if ChildCareTier == nanny).
	if pc.ChildCareTier != modern.ChildCareNanny {
		for _, edge := range ws.Graph.Outgoing(pid, kernel.RelChild) {
			cEnt := ws.Entities.Get(edge.OtherEnd(pid))
			if cEnt == nil || !cEnt.Alive {
				continue
			}
			cpc, okC, _ := kernel.BorrowComponent[modern.PersonComponent](cEnt, comps, modern.CompPerson)
			if okC && cpc.AgeYears < 18 && cpc.ChildDev != nil {
				used += 2 * len(cpc.ChildDev.Extracurriculars)
			}
		}
	}

	// Per-parent elder caregiving BW (with legacy ParentCareMode fallback).
	if len(pc.ParentCarePlans) > 0 {
		for _, plan := range pc.ParentCarePlans {
			pEnt := ws.Entities.Get(plan.ParentID)
			if pEnt == nil || !pEnt.Alive {
				continue
			}
			phc, _, _ := kernel.BorrowComponent[modern.HealthComponent](pEnt, comps, modern.CompHealth)
			var ea *modern.ElderAutonomyState
			if phc != nil {
				ea = phc.ElderAutonomy
			}
			used += modern.ParentCareBandwidthForNeed(plan.Mode, modern.CareNeedTier(ea))
		}
	} else if pc.ParentCareMode != "" && pc.ParentCareMode != modern.ParentCareNone {
		used += modern.ParentCareBandwidth(pc.ParentCareMode)
	}
	return used
}

func (*System) v130ElderCareStressDelta(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	pid kernel.EntityID,
	pc modern.PersonComponent,
) float64 {
	delta := 0.0
	if len(pc.ParentCarePlans) > 0 {
		for _, plan := range pc.ParentCarePlans {
			pEnt := ws.Entities.Get(plan.ParentID)
			if pEnt == nil || !pEnt.Alive {
				continue
			}
			phc, _, _ := kernel.BorrowComponent[modern.HealthComponent](pEnt, comps, modern.CompHealth)
			var ea *modern.ElderAutonomyState
			if phc != nil {
				ea = phc.ElderAutonomy
			}
			delta += modern.ParentCareStressForNeed(plan.Mode, modern.CareNeedTier(ea))
		}
	} else {
		delta += modern.ParentCareStressDelta(pc.ParentCareMode)
	}
	if pc.AgeYears >= 65 {
		if hc, okH, _ := kernel.BorrowComponent[modern.HealthComponent](ws.Entities.Get(pid), comps, modern.CompHealth); okH && hc.ElderAutonomy != nil {
			if hc.ElderAutonomy.MobilityTier >= modern.MobilityAssisted && modern.NormalizeSelfElderCareMode(pc.SelfElderCareMode) == modern.SelfElderCareIndependent {
				delta += 0.15
			}
		}
	}
	// v2.11.0 N1: heavy extracurricular schedules (>2 per child) add coordination stress for the parent.
	for _, edge := range ws.Graph.Outgoing(pid, kernel.RelChild) {
		cEnt := ws.Entities.Get(edge.OtherEnd(pid))
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		if cpc, okC, _ := kernel.BorrowComponent[modern.PersonComponent](cEnt, comps, modern.CompPerson); okC && cpc.AgeYears < 18 && cpc.ChildDev != nil && len(cpc.ChildDev.Extracurriculars) > 2 {
			delta += 1.5 * float64(len(cpc.ChildDev.Extracurriculars)-2)
		}
	}
	return delta
}

func (*System) applyV130ElderCareUpkeep(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
	depth kernel.Amount,
) {
	ws := ctx.State
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])

	// 1. Per-parent care plans (with legacy scalar fallback).
	var livingParents []kernel.EntityID
	for _, edge := range ws.Graph.Outgoing(ent.ID, kernel.RelParent) {
		if pEnt := ws.Entities.Get(edge.OtherEnd(ent.ID)); pEnt != nil && pEnt.Alive {
			livingParents = append(livingParents, pEnt.ID)
		}
	}
	slices.Sort(livingParents)
	if len(livingParents) == 0 {
		pc.ParentCareMode = modern.ParentCareNone
		pc.ParentCarePlans = nil
	} else {
		for _, parentID := range livingParents {
			pEnt := ws.Entities.Get(parentID)
			ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson)
			if !okP {
				continue
			}
			mode := modern.GetParentCareMode(*pc, parentID)
			phc, _, _ := kernel.GetComponent[modern.HealthComponent](pEnt, ctx.Components, modern.CompHealth)
			if ppc.AgeYears >= 65 && phc.ElderAutonomy == nil {
				phc.ElderAutonomy = &modern.ElderAutonomyState{}
			}
			careNeed := modern.CareNeedTier(phc.ElderAutonomy)
			if mode != modern.ParentCareNone {
				cost := modern.ParentCareMonthlyCostForNeed(mode, phc.ElderAutonomy, scaledWage)
				if cost > 0 {
					if payErr := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, cost, depth, "life:parent_care"); payErr != nil {
						fallback := modern.ParentCareNone
						if ppc.ResidenceCityID == 0 || pc.ResidenceCityID == ppc.ResidenceCityID {
							fallback = modern.ParentCareHandsOn
						}
						mode = fallback
						modern.SetParentCarePlan(pc, modern.ParentCarePlan{ParentID: parentID, Mode: fallback, SinceTick: ws.Clock.Tick})
						if ent.ID == ws.ActiveActorID {
							ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.parent_care_shortfall", map[string]kernel.ParamValue{
								"Parent": kernel.EntityParam(parentID),
								"Mode":   kernel.RefParam(kernel.NewTextRef("modern.parent_care."+fallback, nil)),
							}), nil)
						}
					}
				}
			}
			// Propagate care quality onto the aging parent and adjust RelParent trust.
			if phc.ElderAutonomy != nil {
				phc.ElderAutonomy.ActiveCareQuality = modern.ParentCareQuality(mode)
				_ = kernel.SetComponent(pEnt, ctx.Components, modern.CompHealth, phc)
			}
			if bondDelta := modern.ParentCareBondDelta(mode, careNeed); bondDelta != 0 && ppc.AgeYears >= 65 {
				for _, relID := range ws.Graph.FindBetween(ent.ID, parentID, kernel.RelParent) {
					if rel := ws.Graph.Get(relID); rel != nil {
						rel.Strength = kernel.Clamp(rel.Strength+bondDelta, 5, 100)
					}
				}
			}
		}
	}

	// 2. Protagonist self elder care + physio rehab (Age 65+) with optional ReciprocalCare split-pay.
	if pc.AgeYears >= 65 {
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](ent, ctx.Components, modern.CompHealth)
		if hc.ElderAutonomy == nil {
			hc.ElderAutonomy = &modern.ElderAutonomyState{}
		}
		selfMode := modern.NormalizeSelfElderCareMode(pc.SelfElderCareMode)
		selfCost := modern.SelfElderCareMonthlyCostLocal(selfMode, hc.ElderAutonomy, scaledWage)
		if selfCost > 0 {
			childShare := kernel.Amount(0)
			if pc.ReciprocalCare != nil && pc.ReciprocalCare.Accepted && pc.ReciprocalCare.CostSharePct > 0 {
				if chEnt := ws.Entities.Get(pc.ReciprocalCare.ChildID); chEnt != nil && chEnt.Alive {
					if part, mErr := kernel.MulDiv(selfCost, int64(pc.ReciprocalCare.CostSharePct), 100); mErr == nil && part > 0 {
						if ws.Ledger.Balance(chEnt.ID, cc.Currency) >= part*2 {
							if errS := ws.Ledger.Transfer(ws.Clock.Tick, chEnt.ID, cc.HouseholdPoolID, cc.Currency, part, "life:reciprocal_care_share", false); errS == nil {
								childShare = part
							}
						}
					}
				}
			}
			actorPay := selfCost - childShare
			if actorPay > 0 {
				if payErr := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, actorPay, depth, "life:self_elder_care"); payErr != nil {
					selfMode = modern.SelfElderCareIndependent
					pc.SelfElderCareMode = selfMode
				}
			}
		}
		if hc.ElderAutonomy.PhysioActive {
			physCost := modern.PhysioMonthlyCostLocal(scaledWage)
			if physCost > 0 {
				if payErr := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, physCost, depth, "health:elder_physio"); payErr != nil {
					hc.ElderAutonomy.PhysioActive = false
				}
			}
		}
		if selfMode == modern.SelfElderCareFamilyHome && pc.ReciprocalCare != nil && pc.ReciprocalCare.Accepted {
			for _, relID := range ws.Graph.FindBetween(ent.ID, pc.ReciprocalCare.ChildID, kernel.RelChild) {
				if rel := ws.Graph.Get(relID); rel != nil {
					rel.Strength = kernel.Clamp(rel.Strength+0.40, 0, 100)
				}
			}
		}
		hc.ElderAutonomy.ActiveCareQuality = modern.SelfElderCareQuality(selfMode, modern.CareNeedTier(hc.ElderAutonomy))
		_ = kernel.SetComponent(ent, ctx.Components, modern.CompHealth, hc)
	}
}

func enqueueChildSecondaryTrackInterrupt(ctx *kernel.TickContext, childID kernel.EntityID) {
	ws := ctx.State
	params := map[string]kernel.ParamValue{"Child": kernel.EntityParam(childID)}
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletChildSecondaryTrack, childID, ws.Clock.Tick),
		StoryletID: modern.StoryletChildSecondaryTrack,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.child_secondary_track.title", params),
		Body:       kernel.NewTextRef("modern.story.child_secondary_track.body", params),
		Choices: []kernel.InterruptChoice{
			{ID: fmt.Sprintf("track:%d:%s", childID, modern.TrackSTEM), Label: kernel.NewTextRef("modern.story.child_secondary_track.choice_stem", nil)},
			{ID: fmt.Sprintf("track:%d:%s", childID, modern.TrackHumanities), Label: kernel.NewTextRef("modern.story.child_secondary_track.choice_humanities", nil)},
			{ID: fmt.Sprintf("track:%d:%s", childID, modern.TrackTrades), Label: kernel.NewTextRef("modern.story.child_secondary_track.choice_trades", nil)},
			{ID: fmt.Sprintf("track:%d:child_choice", childID), Label: kernel.NewTextRef("modern.story.child_secondary_track.choice_auto", nil)},
		},
	})
}

func enqueueChildTeenCrossroadsInterrupt(ctx *kernel.TickContext, childID kernel.EntityID) {
	ws := ctx.State
	params := map[string]kernel.ParamValue{"Child": kernel.EntityParam(childID)}
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletChildTeenCrossroads, childID, ws.Clock.Tick),
		StoryletID: modern.StoryletChildTeenCrossroads,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.child_teen_crossroads.title", params),
		Body:       kernel.NewTextRef("modern.story.child_teen_crossroads.body", params),
		Choices: []kernel.InterruptChoice{
			{ID: fmt.Sprintf("cross:%d:%s:%s", childID, modern.CrossroadsUniPrep, modern.CoFundFull), Label: kernel.NewTextRef("modern.story.child_teen_crossroads.choice_uni_full", nil)},
			{ID: fmt.Sprintf("cross:%d:%s:%s", childID, modern.CrossroadsUniPrep, modern.CoFundPartial), Label: kernel.NewTextRef("modern.story.child_teen_crossroads.choice_uni_partial", nil)},
			{ID: fmt.Sprintf("cross:%d:%s:%s", childID, modern.CrossroadsTradeApp, modern.CoFundNone), Label: kernel.NewTextRef("modern.story.child_teen_crossroads.choice_trade", nil)},
			{ID: fmt.Sprintf("cross:%d:%s:%s", childID, modern.CrossroadsWorkforce, modern.CoFundNone), Label: kernel.NewTextRef("modern.story.child_teen_crossroads.choice_work", nil)},
		},
	})
}

func processActiveChildAge18Transition(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
) {
	ws := ctx.State
	dev := pc.ChildDev
	crossroads := modern.CrossroadsUndecided
	coFund := modern.CoFundNone
	if dev != nil {
		crossroads = modern.NormalizeCrossroadsChoice(dev.CrossroadsChoice)
		coFund = modern.NormalizeCoFundMode(dev.CoFundUniMode)
	}

	if crossroads == modern.CrossroadsTradeApp {
		if vocSpec, okV := modern.DegreeSpecFor(modern.DegreeVocational); okV {
			pc.EnrolledDegree = modern.DegreeVocational
			pc.EnrolledMajor = "applied_trades"
			pc.EnrolledUniTier = modern.UniTier3StandardRegional
			pc.DegreeMonthsLeft = vocSpec.DurationMonths
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_uni_admitted", map[string]kernel.ParamValue{
				"Child": kernel.EntityParam(ent.ID),
			}), nil)
		}
		return
	}
	if crossroads == modern.CrossroadsWorkforce || crossroads == modern.CrossroadsGapYear {
		return
	}

	bsSpec, okSpec := modern.DegreeSpecFor(modern.DegreeBachelors)
	if !okSpec {
		return
	}
	base, ed, ad, td, ld := modern.DegreeAdmissionOdds(bsSpec, ent.BaseStats["core:stat:education"], pc.Innate, pc.CongenitalTraits, cc.TertiaryEnrollRate, pc.Degrees)
	planBoost := 0.0
	switch pc.ChildSchoolPlan {
	case modern.ChildSchoolPrivate:
		planBoost = 0.14
	case modern.ChildSchoolTutored:
		planBoost = 0.07
	}
	if crossroads == modern.CrossroadsUniPrep {
		planBoost += 0.08
	}
	if parentHasFaculty(ws, ctx.Components, ent.ID, "education_pedagogy") {
		planBoost += 0.10
	}
	admitProb := kernel.Clamp(base+ed+ad+td+ld+planBoost, 0.08, 0.96)
	if kernel.SplitRNG(ws.Seed, "child_uni_admit", ent.ID, ws.Clock.Tick).Float64() >= admitProb {
		return
	}

	major := modern.PickChildMajor(*pc, ws.Seed, ent.ID, ws.Clock.Tick)
	tier := modern.UniTier3StandardRegional
	maxTier, _ := modern.MaxUniTierForISO3(cc.ISO3)
	edu := ent.BaseStats["core:stat:education"]
	if edu >= 72 || pc.ChildSchoolPlan == modern.ChildSchoolPrivate {
		tier = maxTier
	} else if edu >= 55 && maxTier == modern.UniTier1GlobalElite {
		tier = modern.UniTier2NationalFlagship
	}

	pc.EnrolledDegree = modern.DegreeBachelors
	pc.EnrolledMajor = major
	pc.EnrolledUniTier = tier
	pc.DegreeMonthsLeft = bsSpec.DurationMonths

	// SFC-conserved parental co-funding transfer when promised at crossroads.
	if coFund != modern.CoFundNone && ws.ActiveActorID != 0 && cc.HouseholdPoolID != 0 {
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		pct := int64(150) // 1.5x median wage partial co-fund
		if coFund == modern.CoFundFull {
			pct = 300 // 3.0x median wage full co-fund
		}
		if amt, err := kernel.MulDiv(scaledWage, pct, 100); err == nil && amt > 0 {
			if dev != nil && dev.CoFundCapLocal > 0 && amt > dev.CoFundCapLocal {
				amt = dev.CoFundCapLocal
			}
			destID := cc.TreasuryID
			if destID == 0 {
				destID = cc.HouseholdPoolID
			}
			if ws.Ledger.Balance(ws.ActiveActorID, cc.Currency) >= amt {
				if ws.Ledger.Transfer(ws.Clock.Tick, ws.ActiveActorID, destID, cc.Currency, amt, "edu:child_uni_cofund", false) == nil {
					ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_uni_cofunded", map[string]kernel.ParamValue{
						"Child":  kernel.EntityParam(ent.ID),
						"Amount": kernel.MoneyValParam(amt, cc.Currency),
					}), nil)
				}
			}
		}
	}

	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_uni_admitted", map[string]kernel.ParamValue{
		"Child": kernel.EntityParam(ent.ID),
	}), nil)
}
