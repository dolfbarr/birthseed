package career

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (s *System) enqueueLayoffNotice(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	career modern.CareerComponent,
	firmID kernel.EntityID,
	firmDistress int,
	isBankrupt bool,
) {
	ws := ctx.State
	iso3 := s.countryISO3(ctx, career.EmployerCountryID, pc.ResidenceCountryID)
	sevMonths, sevMonthly := modern.ComputeLayoffPackage(iso3, career.TenureMonths, career.MonthlySalary, isBankrupt)

	payerID := firmID
	if isBankrupt || payerID == 0 {
		payerID = s.householdPoolFor(ctx, career.EmployerCountryID, pc.ResidenceCountryID)
	}

	pc.PendingLayoff = &modern.LayoffContext{
		FirmID:            firmID,
		EmployerCountryID: career.EmployerCountryID,
		CareerDefID:       career.CareerDefID,
		Currency:          career.Currency,
		MonthlySalary:     career.MonthlySalary,
		SeveranceMonths:   sevMonths,
		SeveranceMonthly:  sevMonthly,
		PayerID:           payerID,
		IsBankruptcy:      isBankrupt,
		FirmDistress:      firmDistress,
		TenureMonths:      career.TenureMonths,
		Performance:       career.Performance,
	}

	roleKey := "modern.career." + career.CareerDefID
	if career.CareerDefID == "" || career.CareerDefID == "direct_offer" {
		roleKey = "modern.career.direct_offer"
	}
	bodyKey := "modern.story.layoff_notice.body"
	if isBankrupt {
		bodyKey = "modern.story.layoff_notice.body_bankrupt"
	}
	params := map[string]kernel.ParamValue{
		"Role":    kernel.RefParam(kernel.NewTextRef(roleKey, nil)),
		"Months":  kernel.IntParam(int64(sevMonths)),
		"Monthly": kernel.MoneyValParam(sevMonthly, career.Currency),
	}
	if isBankrupt {
		params["Pct"] = kernel.IntParam(modern.BankruptcyBenefitPct(iso3))
		params["Salary"] = kernel.MoneyValParam(career.MonthlySalary, career.Currency)
	}
	choices := []kernel.InterruptChoice{
		{ID: "accept_severance_hunt", Label: kernel.NewTextRef("modern.story.layoff_notice.choice_severance", nil)},
	}
	if !isBankrupt && sevMonths >= 2 {
		choices = append(choices, kernel.InterruptChoice{
			ID:    "take_lump_sum",
			Label: kernel.NewTextRef("modern.story.layoff_notice.choice_lump_sum", nil),
		})
	}
	if !isBankrupt {
		choices = append(choices, kernel.InterruptChoice{
			ID:    "negotiate_transfer",
			Label: kernel.NewTextRef("modern.story.layoff_notice.choice_transfer", nil),
		})
	}
	choices = append(choices, kernel.InterruptChoice{
		ID:    "paid_recovery_break",
		Label: kernel.NewTextRef("modern.story.layoff_notice.choice_recovery", nil),
	})

	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletCareerLayoffNotice, ent.ID, ws.Clock.Tick),
		StoryletID: modern.StoryletCareerLayoffNotice,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.layoff_notice.title", nil),
		Body:       kernel.NewTextRef(bodyKey, params),
		Resource:   career.Currency,
		Amount:     sevMonthly,
		Choices:    choices,
	})
}

func (s *System) tryAnnualPromotion(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pid kernel.EntityID,
	pc *modern.PersonComponent,
	career *modern.CareerComponent,
	firmDistress int,
) bool {
	effTenure := career.TenureMonths + career.CumulativeMNCMonths
	if career.TenureMonths%12 != 0 || effTenure < 24 || career.Performance < 72 {
		return false
	}
	ws := ctx.State
	edu := ent.BaseStats[statEducation]
	workISO3 := s.countryISO3(ctx, career.EmployerCountryID, pc.ResidenceCountryID)
	activeTags := s.activeCredTags(ctx, ent, workISO3)
	hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, activeTags, workISO3)

	// 1. Catalog-driven dual IC / Management branching or single-step promotion.
	if curDef, hasDef := s.careers[career.CareerDefID]; hasDef {
		if curDef.NextICCareerID != "" && curDef.NextMgmtCareerID != "" {
			icDef, okIC := s.careers[curDef.NextICCareerID]
			mgmtDef, okMgmt := s.careers[curDef.NextMgmtCareerID]
			if okIC && okMgmt {
				minReqEdu := math.Min(icDef.MinEducation, mgmtDef.MinEducation)
				if edu < minReqEdu-8 {
					return false
				}
				// Regulated professions still require active license and regulated gates before promotion.
				if icDef.RequiredCredTag != "" && !slices.Contains(activeTags, icDef.RequiredCredTag) {
					return false
				}
				if !meetsRegulatedCareerGate(icDef, *pc, *career, workISO3) || !meetsRegulatedCareerGate(mgmtDef, *pc, *career, workISO3) {
					return false
				}
				degMatch := modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, icDef.RequiredDegree, "", workISO3, hasMeister) ||
					modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, mgmtDef.RequiredDegree, "", workISO3, hasMeister)
				prob := modern.PromotionChanceForRung(career.Rung, career.Performance, effTenure, pc.Innate, pc.CongenitalTraits, firmDistress, degMatch)
				var promoFactors []modern.LogOddsFactor
				if uniDelta := modern.UniTierPromotionDelta(pc.EarnedDegrees); uniDelta > 0 {
					promoFactors = append(promoFactors, modern.LogOddsFactor{LabelKey: "modern.odds.uni_tier", LogOddsDelta: uniDelta * 4.0})
				}
				if pc.PublicationsCount > 0 && (curDef.TrackID == "science" || curDef.TrackID == "education") {
					promoFactors = append(promoFactors, modern.LogOddsFactor{LabelKey: "modern.odds.publications", LogOddsDelta: 0.25})
				}
				if netAdj := promoNetworkAdjustment(ws, pid); netAdj != 0 {
					promoFactors = append(promoFactors, modern.LogOddsFactor{LabelKey: "modern.odds.network", LogOddsDelta: netAdj * 4.0})
				}
				if len(promoFactors) > 0 {
					prob = modern.ComputeLogOddsProb(prob, promoFactors, 0.02, 0.95)
				}
				prob = s.applyMobilityPromoOdds(ctx, *pc, *career, prob)
				if prob <= 0 || kernel.SplitRNG(ws.Seed, "career_promo", pid, ws.Clock.Tick).Float64() >= prob {
					return false
				}
				icSal := s.computePromotedSalary(ctx, *career, icDef.WageMult)
				mgmtSal := s.computePromotedSalary(ctx, *career, mgmtDef.WageMult)
				if pid == ws.ActiveActorID && pc.PendingPromotionFork == nil {
					pc.PendingPromotionFork = &modern.PromotionForkContext{
						CurrentCareerID: career.CareerDefID,
						ICCareerID:      icDef.ID,
						MgmtCareerID:    mgmtDef.ID,
						ICSalary:        icSal,
						MgmtSalary:      mgmtSal,
						Currency:        career.Currency,
					}
					ws.EnqueueInterrupt(kernel.PendingInterrupt{
						ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletCareerPromoFork, pid, ws.Clock.Tick),
						StoryletID: modern.StoryletCareerPromoFork,
						Tick:       ws.Clock.Tick,
						PhaseOrder: int(kernel.PhasePlayer),
						EventSeq:   ws.NextEventSeq(),
						Title:      kernel.NewTextRef("modern.story.promo_fork.title", nil),
						Body:       kernel.NewTextRef("modern.story.promo_fork.body", nil),
						Choices: []kernel.InterruptChoice{
							{
								ID: "choose_ic",
								Label: kernel.NewTextRef("modern.story.promo_fork.choice_ic", map[string]kernel.ParamValue{
									"ICRole":   kernel.RefParam(kernel.NewTextRef(icDef.NameKey, nil)),
									"ICSalary": kernel.MoneyValParam(icSal, career.Currency),
								}),
							},
							{
								ID: "choose_mgmt",
								Label: kernel.NewTextRef("modern.story.promo_fork.choice_mgmt", map[string]kernel.ParamValue{
									"MgmtRole":   kernel.RefParam(kernel.NewTextRef(mgmtDef.NameKey, nil)),
									"MgmtSalary": kernel.MoneyValParam(mgmtSal, career.Currency),
								}),
							},
							{
								ID:    "stay_raise",
								Label: kernel.NewTextRef("modern.story.promo_fork.choice_stay", nil),
							},
						},
					})
					return true
				}
				// Non-active NPC picks deterministically by INT vs CHA.
				chosen := icDef
				chosenSal := icSal
				if pc.Innate.Normalized().Charisma > pc.Innate.Normalized().Intellect {
					chosen = mgmtDef
					chosenSal = mgmtSal
				}
				s.applyDirectPromotion(ctx, pid, pc, career, chosen, chosenSal)
				return true
			}
		}

		nextID := curDef.NextCareerID
		if nextID == "" {
			nextID = curDef.NextICCareerID
		}
		if nextID == "" {
			nextID = curDef.NextMgmtCareerID
		}
		if nextDef, okNext := s.careers[nextID]; okNext {
			if edu < nextDef.MinEducation-8 {
				return false
			}
			if nextDef.RequiredCredTag != "" && !slices.Contains(activeTags, nextDef.RequiredCredTag) {
				return false
			}
			if !meetsRegulatedCareerGate(nextDef, *pc, *career, workISO3) {
				return false
			}
			if modern.IsResidencyRole(career.CareerDefID) && (pc.ClinicalTraining == nil || !pc.ClinicalTraining.Completed) {
				return false
			}
			if nextDef.MajorGateMode == modern.MajorGateHard {
				mm := modern.EvaluateCareerMajorMatchWithFaculties(nextDef, pc.EarnedDegrees, pc.Degrees, workISO3, hasMeister, s.facultyList)
				if mm.HardBlocked {
					return false
				}
			}
			degMatch := nextDef.RequiredDegree != "" && modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, nextDef.RequiredDegree, "", workISO3, hasMeister)
			prob := modern.PromotionChanceForRung(career.Rung, career.Performance, effTenure, pc.Innate, pc.CongenitalTraits, firmDistress, degMatch)
			switch nextDef.ID {
			case "pro_athlete_allstar":
				hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies)
				sportsSk := modern.HobbyMaxSkillInDomain(&hob, modern.HobbyDomainSports)
				if sportsSk < 90 || (pc.Innate.Normalized().Physique < 14 && !modern.HasTrait(pc.CongenitalTraits, modern.CongSportsTalent)) {
					return false
				}
			case "pro_athlete_legend":
				hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies)
				sportsSk := modern.HobbyMaxSkillInDomain(&hob, modern.HobbyDomainSports)
				if sportsSk < 96 || ent.BaseStats[statReputation] < 70 {
					return false
				}
				prob *= 0.25
			case "cultural_icon":
				hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies)
				if hob.PublishedWorks < 4 || ent.BaseStats[statReputation] < 65 {
					return false
				}
			case "esports_world_finalist":
				hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies)
				if modern.HobbySkill(&hob, modern.HobbyEsports) < 88 || hob.CompetitionMedals < 1 || pc.AgeYears >= 29 {
					return false
				}
			case "esports_hall_of_famer":
				hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies)
				if modern.HobbySkill(&hob, modern.HobbyEsports) < 94 || hob.CompetitionMedals < 2 || ent.BaseStats[statReputation] < 55 || pc.AgeYears >= 30 {
					return false
				}
				prob *= 0.25
			}
			var promoFactors []modern.LogOddsFactor
			if uniDelta := modern.UniTierPromotionDelta(pc.EarnedDegrees); uniDelta > 0 {
				promoFactors = append(promoFactors, modern.LogOddsFactor{LabelKey: "modern.odds.uni_tier", LogOddsDelta: uniDelta * 4.0})
			}
			if pc.PublicationsCount > 0 && (curDef.TrackID == "science" || curDef.TrackID == "education") {
				promoFactors = append(promoFactors, modern.LogOddsFactor{LabelKey: "modern.odds.publications", LogOddsDelta: 0.25})
			}
			if netAdj := promoNetworkAdjustment(ws, pid); netAdj != 0 {
				promoFactors = append(promoFactors, modern.LogOddsFactor{LabelKey: "modern.odds.network", LogOddsDelta: netAdj * 4.0})
			}
			if len(promoFactors) > 0 {
				prob = modern.ComputeLogOddsProb(prob, promoFactors, 0.02, 0.95)
			}
			prob = s.applyMobilityPromoOdds(ctx, *pc, *career, prob)
			if prob > 0 && kernel.SplitRNG(ws.Seed, "career_promo", pid, ws.Clock.Tick).Float64() < prob {
				newSal := s.computePromotedSalary(ctx, *career, nextDef.WageMult)
				s.applyDirectPromotion(ctx, pid, pc, career, nextDef, newSal)
				return true
			}
			return false
		}
		return false
	}

	// 2. Fallback when catalog is not injected (isolated unit tests).
	if step, hasNext := modern.NextCareerRung(career.CareerDefID); hasNext {
		if edu >= step.MinEducation-8 {
			degMatch := step.PreferredDeg != "" && modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, step.PreferredDeg, "", workISO3, hasMeister)
			prob := modern.PromotionChanceForRung(career.Rung, career.Performance, effTenure, pc.Innate, pc.CongenitalTraits, firmDistress, degMatch)
			if uniDelta := modern.UniTierPromotionDelta(pc.EarnedDegrees); uniDelta > 0 {
				prob = modern.ComputeLogOddsProb(prob, []modern.LogOddsFactor{{LabelKey: "modern.odds.uni_tier", LogOddsDelta: uniDelta * 4.0}}, 0.02, 0.90)
			}
			prob = s.applyMobilityPromoOdds(ctx, *pc, *career, prob)
			if prob > 0 && kernel.SplitRNG(ws.Seed, "career_promo", pid, ws.Clock.Tick).Float64() < prob {
				newSal := s.computePromotedSalary(ctx, *career, step.NextWageMult)
				career.CareerDefID = step.NextCareerID
				career.Rung = step.NextRung
				if step.NextBandwidth > 0 {
					career.BandwidthCost = step.NextBandwidth
				}
				career.MonthlySalary = max(newSal, career.MonthlySalary+1)
				career.BaseMonthlySalary = career.MonthlySalary
				career.TenureMonths = 0
				career.Performance = 55
				s.resetCareerCOLABaseline(ws, ctx.Components, career)
				pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, *career, ws.Clock.Tick, 0)
				ctx.Bus.Emit(kernel.Event{
					Type:     modern.EventReliefShock,
					Tick:     ws.Clock.Tick,
					Seq:      ws.NextEventSeq(),
					SourceID: pid,
					Payload: modern.ReliefShockPayload{
						PersonID: pid,
						Key:      "promotion",
						Shock:    modern.ReliefShockPromotion(),
					},
				})
				if pid == ws.ActiveActorID {
					ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.rung_promoted", map[string]kernel.ParamValue{
						"Role": kernel.RefParam(kernel.NewTextRef("modern.career."+step.NextCareerID, nil)),
					}), nil)
				}
				return true
			}
		}
	}
	return false
}

func meetsRegulatedCareerGate(c modern.CareerDef, pc modern.PersonComponent, activeCar modern.CareerComponent, workISO3 string) bool {
	if c.MinAge > 0 && pc.AgeYears < c.MinAge {
		return false
	}
	if c.RequireCleanRecord && len(pc.CriminalRecord) > 0 {
		return false
	}
	if modern.IsJudicialRole(c.ID) {
		if pc.AgeYears < modern.JudicialMinAgeForCountry(workISO3) || len(pc.CriminalRecord) > 0 {
			return false
		}
	}
	if c.RequireSurgicalResidency {
		if pc.ClinicalTraining == nil || !pc.ClinicalTraining.SurgicalCompleted {
			// Backward-compat: allow actors already holding a post-residency practicing surgical role from pre-v1.1.0 saves.
			alreadySurgeon := modern.IsPracticingSurgeonRole(activeCar.CareerDefID)
			if !alreadySurgeon {
				for _, h := range pc.CareerHistory {
					if modern.IsPracticingSurgeonRole(h.PeakRoleDefID) || modern.IsPracticingSurgeonRole(h.LastCareerDefID) {
						alreadySurgeon = true
						break
					}
				}
			}
			if !alreadySurgeon {
				return false
			}
		}
	}
	return true
}

func (s *System) applyMobilityPromoOdds(ctx *kernel.TickContext, pc modern.PersonComponent, career modern.CareerComponent, prob float64) float64 {
	var delta float64
	if career.EmployerCountryID != 0 && pc.ResidenceCountryID != 0 && career.EmployerCountryID != pc.ResidenceCountryID &&
		(career.RemoteTier == modern.RemoteGlobal || career.RemoteTier == modern.RemoteRegional) {
		if tzDiff, okTZ := countryTZDiff(ctx, career.EmployerCountryID, pc.ResidenceCountryID); okTZ {
			_, _, promoLogDelta, _ := modern.TimezoneDesyncPenalty(tzDiff)
			delta += promoLogDelta
		}
		if career.Rung >= 3 {
			delta -= 0.20
		}
	}
	if slices.Contains(pc.EarnedTraits, "global_operator") && (career.Branch == "mgmt" || career.Rung >= 3) {
		delta += 0.08
	}
	// v5.0.0: Part-time FTE promotion drag + 6-axis structural bias promotion log-odds.
	if fteBps := modern.EffectiveWorkFTEBps(pc); fteBps < 10_000 {
		delta += modern.WorkFTEPromotionLogDelta(fteBps)
	}
	if ctx != nil && ctx.State != nil {
		var city modern.CityComponent
		var cc modern.CountryComponent
		if cEnt := ctx.State.Entities.Get(career.EmployerCityID); cEnt != nil {
			city, _, _ = kernel.GetComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity)
		}
		if ctEnt := ctx.State.Entities.Get(career.EmployerCountryID); ctEnt != nil {
			cc, _, _ = kernel.GetComponent[modern.CountryComponent](ctEnt, ctx.Components, modern.CompCountry)
		}
		isMNC := false
		if fEnt := ctx.State.Entities.Get(career.EmployerID); fEnt != nil {
			if fc, okF, _ := kernel.BorrowComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); okF {
				isMNC = fc.MNCGroupID != ""
			}
		}
		if cc.ISO3 != "" {
			bIn := modern.BuildBiasContext(ctx.State, ctx.Components, ctx.State.Entities.Get(ctx.State.ActiveActorID), pc, city, cc, career.SectorID, career.Rung, isMNC, s.contentFilter, s.leaveOutFrightening)
			bOut := modern.EvaluateStructuralBias(bIn)
			delta += bOut.PromotionLogOdds
		}
	}
	if delta == 0 {
		return prob
	}
	return modern.ComputeLogOddsProb(prob, []modern.LogOddsFactor{{LogOddsDelta: delta}}, 0.02, 0.95)
}

func (s *System) applyDirectPromotion(ctx *kernel.TickContext, pid kernel.EntityID, pc *modern.PersonComponent, career *modern.CareerComponent, nextDef modern.CareerDef, newSal kernel.Amount) {
	career.CareerDefID = nextDef.ID
	career.Rung = nextDef.Rung
	career.Branch = nextDef.Branch
	career.GradeKey = nextDef.GradeKey
	if nextDef.BandwidthCost > 0 {
		career.BandwidthCost = nextDef.BandwidthCost
	}
	career.MonthlySalary = max(newSal, career.MonthlySalary+1)
	career.BaseMonthlySalary = career.MonthlySalary
	career.TenureMonths = 0
	career.Performance = 55
	s.resetCareerCOLABaseline(ctx.State, ctx.Components, career)
	pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, *career, ctx.State.Clock.Tick, 0)
	ctx.Bus.Emit(kernel.Event{
		Type:     modern.EventReliefShock,
		Tick:     ctx.State.Clock.Tick,
		Seq:      ctx.State.NextEventSeq(),
		SourceID: pid,
		Payload: modern.ReliefShockPayload{
			PersonID: pid,
			Key:      "promotion",
			Shock:    modern.ReliefShockPromotion(),
		},
	})
	if pid == ctx.State.ActiveActorID {
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.rung_promoted", map[string]kernel.ParamValue{
			"Role": kernel.RefParam(kernel.NewTextRef(nextDef.NameKey, nil)),
		}), nil)
	}
}

func (s *System) resetCareerCOLABaseline(ws *kernel.WorldState, comps *kernel.ComponentRegistry, career *modern.CareerComponent) {
	if ws == nil || comps == nil || career == nil || career.EmployerCountryID == 0 {
		return
	}
	if empCtry := ws.Entities.Get(career.EmployerCountryID); empCtry != nil {
		if empCC, ok, _ := kernel.GetComponent[modern.CountryComponent](empCtry, comps, modern.CompCountry); ok && empCC.CPIIndex > 0 {
			career.LastCOLACPIIndex = empCC.CPIIndex
		}
	}
}

func (s *System) computePromotedSalary(ctx *kernel.TickContext, career modern.CareerComponent, nextWageMult float64) kernel.Amount {
	ws := ctx.State
	newSal, _ := kernel.MulDiv(career.MonthlySalary, 112, 100)
	if empCityEnt := ws.Entities.Get(career.EmployerCityID); empCityEnt != nil {
		if empCity, okCi, _ := kernel.GetComponent[modern.CityComponent](empCityEnt, ctx.Components, modern.CompCity); okCi {
			var empCC modern.CountryComponent
			cpi := 1.0
			if empCtry := ws.Entities.Get(career.EmployerCountryID); empCtry != nil {
				if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](empCtry, ctx.Components, modern.CompCountry); okCC {
					empCC = cc
					if cc.CPIIndex > 0 {
						cpi = cc.CPIIndex
					}
				}
			}
			isMNC := false
			if fEnt := ws.Entities.Get(career.EmployerID); fEnt != nil {
				if fc, okF, _ := kernel.BorrowComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); okF {
					isMNC = fc.MNCGroupID != ""
				}
			}
			scale := modern.NominalScale(cpi, ws.RedenomFactor[career.Currency])
			secBonus := 0.0
			if empCity.SectorBonuses != nil {
				secBonus = empCity.SectorBonuses[career.SectorID]
			}
			targetSal := modern.ComputeJobOfferSalary(modern.JobOfferSalaryInput{
				MedianFormalWage: empCity.MedianFormalWage,
				GDPPerCapUSD:     empCC.GDPPerCapitaUSD,
				SectorID:         career.SectorID,
				Rung:             career.Rung + 1,
				WageMult:         nextWageMult,
				SectorBonus:      secBonus,
				IsMNC:            isMNC,
				Scale:            scale,
			})
			if targetSal > newSal {
				newSal = targetSal
			}
		}
	}
	return max(newSal, career.MonthlySalary+1)
}

func (s *System) tickJobSearchAndInterviews(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	career modern.CareerComponent,
	hasCareer bool,
) {
	ws := ctx.State
	if pc.AgeYears < 18 || pc.LegalStatus == modern.LegalStatusIncarcerated || pc.Retired || pc.PendingLayoff != nil || modern.IsInFullTimeConscription(pc.Conscription) {
		return
	}

	// Stage 1 (targeted apply) or Stage 2 (panel): trigger queued interview when scheduled tick arrives.
	if pc.ActiveInterview != nil {
		if pc.ActiveInterview.Stage == "screen_queued" && ws.Clock.Tick >= pc.ActiveInterview.ScheduledTick {
			pc.ActiveInterview.Stage = "screen"
			if cdef, ok := s.careers[pc.ActiveInterview.CareerDefID]; ok {
				s.enqueueScreenInterrupt(ctx, ent.ID, *pc.ActiveInterview, cdef)
			}
			return
		}
		if pc.ActiveInterview.Stage == "panel_queued" && ws.Clock.Tick >= pc.ActiveInterview.ScheduledTick {
			pc.ActiveInterview.Stage = "panel"
			s.enqueuePanelInterrupt(ctx, ent.ID, *pc.ActiveInterview)
		}
		return
	}

	// Stage 1: Monthly organic recruiter invite roll while JobSearchActive is enabled.
	if !pc.JobSearchActive || pc.NotSeekingJob || ws.Clock.Tick < pc.JobSearchCooldownTick || len(s.careerIDs) == 0 {
		return
	}
	pc.JobSearchMonthsActive++

	employed := hasCareer && career.EmployerID != 0
	curRung := 0
	if employed {
		curRung = career.Rung
	}
	edu := ws.Modifiers.EvalValue([]kernel.EntityID{ent.ID}, statEducation, ent.BaseStats[statEducation], 0, 100, true)
	rep := ws.Modifiers.EvalValue([]kernel.EntityID{ent.ID}, statReputation, ent.BaseStats[statReputation], -100, 100, true)
	workISO3 := s.countryISO3(ctx, pc.ResidenceCountryID, pc.CitizenshipCountryID)
	activeTags := s.activeCredTags(ctx, ent, workISO3)
	hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, activeTags, workISO3)

	hob, hasHob, _ := kernel.GetComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies)
	var hobPtr *modern.HobbiesComponent
	if hasHob {
		hobPtr = &hob
	}
	hcMob, hasHCMob, _ := kernel.GetComponent[modern.HealthComponent](ent, ctx.Components, modern.CompHealth)
	var hcMobPtr *modern.HealthComponent
	if hasHCMob {
		hcMobPtr = &hcMob
	}
	mobImpaired := modern.HasMobilityLimitation(pc.CongenitalTraits, hcMobPtr)
	prisonEdu := ent.Tags["prison_ged"] || (pc.PrisonState != nil && pc.PrisonState.PrisonEduCompleted)

	// PT-41: Refresh monthly job board openings while JobSearchActive == true so listings stay fresh.
	if ent.ID == ws.ActiveActorID {
		careerDefs := make([]modern.CareerDef, 0, len(s.careerIDs))
		for _, cid := range s.careerIDs {
			if cdef, ok := s.careers[cid]; ok {
				careerDefs = append(careerDefs, cdef)
			}
		}
		effHist := modern.EffectiveCareerHistory(pc.CareerHistory, career, ws.Clock.Tick)
		boardRNG := kernel.SplitRNG(ws.Seed, fmt.Sprintf("job_board_monthly:%d", pc.JobSearchMonthsActive), ent.ID, ws.Clock.Tick)
		pc.JobBoardDefIDs = modern.BuildJobSearchBoardCatalog(modern.JobSearchBoardInput{
			Careers:           careerDefs,
			Faculties:         s.facultyList,
			Edu:               edu,
			Earned:            pc.EarnedDegrees,
			Legacy:            pc.Degrees,
			ActiveCredTags:    activeTags,
			Congenital:        pc.CongenitalTraits,
			WorkISO3:          workISO3,
			HasMeister:        hasMeister,
			History:           pc.CareerHistory,
			ActiveCareer:      career,
			CurrentTick:       ws.Clock.Tick,
			TargetTrack:       pc.JobSearchTargetTrack,
			TargetBranch:      pc.JobSearchTargetBranch,
			PublicationsCount: pc.PublicationsCount,
			Hobbies:           hobPtr,
			AgeYears:          pc.AgeYears,
			Reputation:        rep,
			Charisma:          pc.Innate.Normalized().Charisma,
			MobilityImpaired:  mobImpaired,
			CoachMonths:       modern.CoachingMonthsFromHistory(effHist),
			PrevBoardIDs:      pc.JobBoardDefIDs,
			RNG:               boardRNG,
		})
	}

	cand, ok := s.pickInterviewCandidate(ws, ent.ID, *pc, career, employed, curRung, edu, rep, workISO3, activeTags, hasMeister, hobPtr, mobImpaired, prisonEdu)
	if !ok {
		return
	}
	targetCityID, targetCountryID, firmID, remTier, tCC, tCity, okFirm := s.findHiringFirmForRole(ctx, *pc, cand)
	if !okFirm {
		return
	}

	tCtryEnt := ws.Entities.Get(targetCountryID)
	unemp := 0.05
	gdp := 0.02
	if tCtryEnt != nil {
		unemp = tCtryEnt.BaseStats["modern:stat:unemployment"]
		gdp = tCtryEnt.BaseStats["modern:stat:gdp_growth"]
	}
	// v2.18.0 H5: Mortensen-Pissarides (1994) DMP Labor Matching (theta = V/U -> f(theta) invite boost).
	dmp := modern.ComputeDMPLaborMetrics(unemp, tCC.NaturalUnemp, gdp, tCC.LaborMarketTightness)
	dmpDelta := kernel.Clamp((dmp.JobFindingRate-0.22)*0.40, -0.08, 0.12)
	mm := modern.EvaluateCareerMajorMatchWithFaculties(cand, pc.EarnedDegrees, pc.Degrees, tCC.ISO3, hasMeister, s.facultyList)
	expMatch := modern.EvaluateCareerExperienceMatch(cand, pc.CareerHistory, career, pc.EarnedDegrees, pc.Degrees, activeTags, tCC.ISO3, hasMeister, ws.Clock.Tick)
	netScore := modern.ComputeDomainNetworkScore(ws, ent.ID, "career", cand.SectorID, targetCityID)
	netInviteDelta := math.Min(0.12, netScore*0.12)
	luckBias := modern.LuckOddsBias(pc.Innate, pc.CongenitalTraits)
	pInvite := modern.JobSearchInviteChance(
		employed, ws.Focus, unemp, edu, cand.MinEducation,
		mm.InviteDelta, mm.SpecBonusDelta, expMatch.InviteDelta, rep, false, remTier,
		pc.ChronicBurnout, pc.JobSearchMonthsActive, luckBias,
	)
	var carPtr *modern.CareerComponent
	if employed {
		carPtr = &career
	}
	agg := s.itemEffects(ctx, ent, *pc, carPtr)
	itemInviteDelta := agg.NetworkingBonus
	if remTier != modern.RemoteOnsite {
		itemInviteDelta += agg.RemoteInterviewAdd
	}
	unionDelta := modern.UnionInterviewBonus(pc.UnionActive, pc.UnionSectorID, cand.SectorID)
	housingDelta := 0.0
	if pc.HousingMode == modern.HousingEmergency {
		_, _, shelterPen := modern.ShelterStageModifiers(pc.ShelterStage)
		housingDelta = -shelterPen + math.Min(0.08, (modern.CrisisRecoveryMultiplier(pc.CrisisAdaptation)-1.0)*0.06)
	}
	_, crimLogDelta := modern.EvaluateCriminalCareerImpactForTrack(pc.CriminalRecord, cand.SectorID, cand.TrackID, cand.Rung, prisonEdu)
	crimInviteDelta := crimLogDelta * 0.25
	if uniDelta := modern.UniTierHiringDeltaForWorkISO(pc.EarnedDegrees, cand.Rung, tCC.ISO3); uniDelta != 0 || itemInviteDelta != 0 || netInviteDelta > 0 || unionDelta > 0 || housingDelta != 0 || crimInviteDelta != 0 || dmpDelta != 0 {
		pInvite = math.Max(0.08, math.Min(0.85, pInvite+uniDelta+itemInviteDelta+netInviteDelta+unionDelta+housingDelta+crimInviteDelta+dmpDelta))
	}

	if kernel.SplitRNG(ws.Seed, "job_search_invite", ent.ID, ws.Clock.Tick).Float64() >= pInvite {
		return
	}

	effHist := modern.EffectiveCareerHistory(pc.CareerHistory, career, ws.Clock.Tick)
	isMNC := false
	if fEnt := ws.Entities.Get(firmID); fEnt != nil {
		if fc, okF, _ := kernel.BorrowComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); okF {
			isMNC = fc.MNCGroupID != ""
		}
	}
	estSalary := s.estimateOfferSalaryV5(ws, ctx.Components, ent, *pc, tCC, tCity, targetCountryID, cand.SectorID, cand.WageMult, remTier, cand.Rung, modern.TotalCareerMonths(effHist), isMNC)
	iv := modern.InterviewState{
		Stage:           "screen",
		CareerDefID:     cand.ID,
		FirmID:          firmID,
		TargetCityID:    targetCityID,
		TargetCountryID: targetCountryID,
		RemoteTier:      remTier,
		Currency:        tCC.Currency,
		EstSalary:       estSalary,
		ScheduledTick:   ws.Clock.Tick,
	}
	bypassedScreen := false
	if soc, hasSoc, _ := kernel.GetComponent[modern.SocialProfileComponent](ent, ctx.Components, modern.CompSocial); hasSoc && len(soc.ActiveLetters) > 0 {
		for idx, ltr := range soc.ActiveLetters {
			if ltr.Category == modern.LetterCareer && ltr.ExpiresAt > ws.Clock.Tick {
				iv.Stage = "panel_queued"
				iv.ScheduledTick = ws.Clock.Tick + 1
				iv.ReferredByID = ltr.IssuerID
				iv.ReferralLogDelta = ltr.OddsLogDelta
				iv.OfferBumpPct = ltr.OfferBumpPct
				soc.ActiveLetters = append(soc.ActiveLetters[:idx], soc.ActiveLetters[idx+1:]...)
				_ = kernel.SetComponent(ent, ctx.Components, modern.CompSocial, soc)
				bypassedScreen = true
				break
			}
		}
	}
	pc.ActiveInterview = &iv
	pc.JobSearchMonthsActive = 0
	if !bypassedScreen {
		s.enqueueScreenInterrupt(ctx, ent.ID, iv, cand)
	}
}

func (s *System) pickInterviewCandidate(
	ws *kernel.WorldState,
	actorID kernel.EntityID,
	pc modern.PersonComponent,
	career modern.CareerComponent,
	employed bool,
	curRung int,
	edu, rep float64,
	workISO3 string,
	activeTags []string,
	hasMeister bool,
	hob *modern.HobbiesComponent,
	mobImpaired bool,
	prisonEdu bool,
) (modern.CareerDef, bool) {
	effHist := modern.EffectiveCareerHistory(pc.CareerHistory, career, ws.Clock.Tick)
	hasBach := modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeBachelors, "", workISO3, hasMeister)
	coachMonths := modern.CoachingMonthsFromHistory(effHist)
	cha := pc.Innate.Normalized().Charisma
	var strict []modern.CareerDef
	var broad []modern.CareerDef
	for _, id := range s.careerIDs {
		c := s.careers[id]
		if modern.IsSpecialHobbyCareer(c.ID) {
			if okGate, _ := modern.MeetsHobbyCareerGate(c.ID, pc.AgeYears, rep, cha, hasBach, mobImpaired, coachMonths, hob); !okGate {
				continue
			}
		}
		maxRung := modern.EffectiveMaxRungForRole(
			c, effHist, career, pc.EarnedDegrees, pc.Degrees,
			activeTags, workISO3, hasMeister, ws.Clock.Tick,
		)
		if c.Rung > maxRung {
			continue
		}
		if employed && c.ID == career.CareerDefID && curRung > 0 {
			continue
		}
		if mobImpaired && c.ID == "field_technician" {
			continue
		}
		if c.RequiredDegree != "" && !modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, c.RequiredDegree, "", workISO3, hasMeister) {
			continue
		}
		mm := modern.EvaluateCareerMajorMatchWithFaculties(c, pc.EarnedDegrees, pc.Degrees, workISO3, hasMeister, s.facultyList)
		if mm.HardBlocked {
			continue
		}
		if c.RequiredCredTag != "" && !slices.Contains(activeTags, c.RequiredCredTag) {
			continue
		}
		if !meetsRegulatedCareerGate(c, pc, career, workISO3) {
			continue
		}
		if c.MinEducation > edu+18 {
			continue
		}
		if crimBlocked, _ := modern.EvaluateCriminalCareerImpactForTrack(pc.CriminalRecord, c.SectorID, c.TrackID, c.Rung, prisonEdu); crimBlocked {
			continue
		}
		broad = append(broad, c)
		if pc.JobSearchTargetTrack != "" && c.TrackID != pc.JobSearchTargetTrack {
			continue
		}
		if pc.JobSearchTargetBranch != "" && c.Branch != "" && c.Branch != modern.BranchCore && c.Branch != pc.JobSearchTargetBranch {
			continue
		}
		strict = append(strict, c)
	}
	pool := strict
	if len(pool) == 0 {
		if pc.JobSearchTargetTrack != "" {
			return modern.CareerDef{}, false
		}
		pool = broad
	}
	if len(pool) == 0 {
		return modern.CareerDef{}, false
	}

	type scoredCandidate struct {
		def   modern.CareerDef
		score float64
	}
	scored := make([]scoredCandidate, 0, len(pool))
	for _, c := range pool {
		sc := modern.ScoreCareerRelevance(
			c, s.facultyList, edu, pc.EarnedDegrees, pc.Degrees,
			activeTags, workISO3, hasMeister, effHist, career, ws.Clock.Tick, pc.PublicationsCount,
		)
		scored = append(scored, scoredCandidate{def: c, score: sc})
	}
	slices.SortFunc(scored, func(a, b scoredCandidate) int {
		if n := cmp.Compare(b.score, a.score); n != 0 {
			return n
		}
		if n := cmp.Compare(b.def.Rung, a.def.Rung); n != 0 {
			return n
		}
		return cmp.Compare(a.def.ID, b.def.ID)
	})

	topScore := scored[0].score
	top := make([]scoredCandidate, 0, min(len(scored), 5))
	for _, sc := range scored {
		if len(top) >= 5 {
			break
		}
		if len(top) > 0 && sc.score < topScore-25.0 {
			break
		}
		top = append(top, sc)
	}
	if len(top) == 1 {
		return top[0].def, true
	}

	minTopScore := top[len(top)-1].score
	totalW := 0.0
	weights := make([]float64, len(top))
	for i, sc := range top {
		w := math.Max(1.0, sc.score-minTopScore+10.0)
		weights[i] = w
		totalW += w
	}
	rng := kernel.SplitRNG(ws.Seed, "job_search_pick", actorID, ws.Clock.Tick)
	roll := rng.Float64() * totalW
	acc := 0.0
	for i, w := range weights {
		acc += w
		if roll < acc {
			return top[i].def, true
		}
	}
	return top[len(top)-1].def, true
}

func (s *System) findHiringFirmForRole(
	ctx *kernel.TickContext,
	pc modern.PersonComponent,
	cand modern.CareerDef,
) (cityID, countryID, firmID kernel.EntityID, remTier string, tCC modern.CountryComponent, tCity modern.CityComponent, ok bool) {
	ws := ctx.State
	remTier = cand.RemoteTier
	if pc.JobSearchRemotePref != "" {
		switch pc.JobSearchRemotePref {
		case modern.RemoteOnsite:
			remTier = modern.RemoteOnsite
		case modern.RemoteDomestic:
			if cand.RemoteTier != modern.RemoteOnsite {
				remTier = modern.RemoteDomestic
			}
		case modern.RemoteRegional:
			if cand.RemoteTier == modern.RemoteRegional || cand.RemoteTier == modern.RemoteGlobal {
				remTier = modern.RemoteRegional
			}
		case modern.RemoteGlobal:
			if cand.RemoteTier == modern.RemoteGlobal {
				remTier = modern.RemoteGlobal
			}
		}
	}

	// Prefer the healthiest alive firm (DistressStreak == 0 first) in ResidenceCityID.
	var bestFirmID kernel.EntityID
	bestDistress := 1 << 30
	var bestCity modern.CityComponent
	var bestCountry modern.CountryComponent
	var bestCountryID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fEnt := ws.Entities.Get(fid)
		if fEnt == nil || !fEnt.Alive {
			continue
		}
		fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm)
		if !hasF || fc.SectorID != cand.SectorID || fc.CityID != pc.ResidenceCityID {
			continue
		}
		cEnt := ws.Entities.Get(fc.CityID)
		if cEnt == nil {
			continue
		}
		ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity)
		if !okCi {
			continue
		}
		ctryEnt := ws.Entities.Get(ci.CountryID)
		if ctryEnt == nil {
			continue
		}
		cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctryEnt, ctx.Components, modern.CompCountry)
		if !okCC {
			continue
		}
		if fc.DistressStreak < bestDistress {
			bestDistress = fc.DistressStreak
			bestFirmID = fid
			bestCountryID = ci.CountryID
			bestCountry = cc
			bestCity = ci
			if bestDistress == 0 {
				break
			}
		}
	}
	if bestFirmID != 0 {
		return pc.ResidenceCityID, bestCountryID, bestFirmID, remTier, bestCountry, bestCity, true
	}
	return 0, 0, 0, "", modern.CountryComponent{}, modern.CityComponent{}, false
}

func (s *System) estimateOfferSalary(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	pc modern.PersonComponent,
	tCC modern.CountryComponent,
	tCity modern.CityComponent,
	targetCountryID kernel.EntityID,
	wageMult float64,
	remTier string,
	rung int,
	trackMonths int,
) kernel.Amount {
	return s.estimateOfferSalaryV5(ws, comps, nil, pc, tCC, tCity, targetCountryID, "", wageMult, remTier, rung, trackMonths, false)
}

func (s *System) estimateOfferSalaryV5(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	actor *kernel.Entity,
	pc modern.PersonComponent,
	tCC modern.CountryComponent,
	tCity modern.CityComponent,
	targetCountryID kernel.EntityID,
	sectorID string,
	wageMult float64,
	remTier string,
	rung int,
	trackMonths int,
	isMNC bool,
) kernel.Amount {
	scale := modern.NominalScale(tCC.CPIIndex, ws.RedenomFactor[tCC.Currency])
	colaMult := 1.0
	if (remTier == modern.RemoteRegional || remTier == modern.RemoteGlobal) && targetCountryID != pc.ResidenceCountryID {
		empWageUSD := float64(modern.ConvertCurrencyFX(ws, tCity.MedianFormalWage, tCC.Currency, kernel.ReserveCurrency)) / 100.0
		resWageUSD := empWageUSD
		if comps != nil && pc.ResidenceCityID != 0 {
			if rCityEnt := ws.Entities.Get(pc.ResidenceCityID); rCityEnt != nil {
				if rCity, okRC, _ := kernel.GetComponent[modern.CityComponent](rCityEnt, comps, modern.CompCity); okRC && rCity.MedianFormalWage > 0 {
					resCcy := tCC.Currency
					if rCtyEnt := ws.Entities.Get(pc.ResidenceCountryID); rCtyEnt != nil {
						if rCC, okRCC, _ := kernel.GetComponent[modern.CountryComponent](rCtyEnt, comps, modern.CompCountry); okRCC {
							resCcy = rCC.Currency
						}
					}
					resWageUSD = float64(modern.ConvertCurrencyFX(ws, rCity.MedianFormalWage, resCcy, kernel.ReserveCurrency)) / 100.0
				}
			}
		}
		colaMult = modern.RemoteGeoLocalizationMultV5(resWageUSD, empWageUSD, isMNC && remTier == modern.RemoteGlobal)
	}
	tierMult := modern.UniTierStartingSalaryMult(pc.EarnedDegrees, rung, trackMonths)
	nashMult := 1.0
	if tCC.LaborMarketTightness > 0 {
		nashMult = modern.ComputeDMPLaborMetrics(tCC.NaturalUnemp, tCC.NaturalUnemp, 0.02, tCC.LaborMarketTightness).NashWageMult
	}
	// v2.19.0 I5: Mincer (1974) concave experience-earnings + TechWave skill obsolescence.
	techObs := 0.0
	for _, poolID := range ws.Entities.ByKind(kernel.KindPool) {
		twEnt := ws.Entities.Get(poolID)
		if twEnt == nil || twEnt.DefID != "modern:pool:techwaves" {
			continue
		}
		if twc, okTW, _ := kernel.BorrowComponent[modern.TechWavesComponent](twEnt, comps, modern.CompTechWaves); okTW {
			for _, w := range twc.Waves {
				if w.Phase == "mature" || w.Phase == "disruption" {
					techObs += 0.02
				}
			}
		}
		break
	}
	mincerMult := modern.MincerEarningsMultiplier(float64(trackMonths)/12.0, techObs)
	secBonus := 0.0
	if tCity.SectorBonuses != nil && sectorID != "" {
		secBonus = tCity.SectorBonuses[sectorID]
	}
	sal := modern.ComputeJobOfferSalary(modern.JobOfferSalaryInput{
		MedianFormalWage: tCity.MedianFormalWage,
		GDPPerCapUSD:     tCC.GDPPerCapitaUSD,
		SectorID:         sectorID,
		Rung:             rung,
		WageMult:         wageMult,
		SectorBonus:      secBonus,
		IsMNC:            isMNC,
		COLAMult:         colaMult,
		Scale:            scale,
		TierMult:         tierMult,
		NashMult:         nashMult,
		MincerMult:       mincerMult,
	})
	if actor != nil && tCC.ISO3 != "" {
		bIn := modern.BuildBiasContext(ws, comps, actor, pc, tCity, tCC, sectorID, rung, isMNC, s.contentFilter, s.leaveOutFrightening)
		bOut := modern.EvaluateStructuralBias(bIn)
		if bOut.WageMult > 0 && math.Abs(bOut.WageMult-1.0) > 0.001 {
			sal = max(100, kernel.Amount(math.Round(float64(sal)*bOut.WageMult)))
		}
	}
	return sal
}

func (s *System) enqueueScreenInterrupt(ctx *kernel.TickContext, pid kernel.EntityID, iv modern.InterviewState, cand modern.CareerDef) {
	ws := ctx.State
	gradeKey := cand.GradeKey
	if gradeKey == "" {
		gradeKey = "middle"
	}
	params := map[string]kernel.ParamValue{
		"Role":   kernel.RefParam(kernel.NewTextRef(cand.NameKey, nil)),
		"Badge":  kernel.RefParam(kernel.NewTextRef("modern.grade."+gradeKey, nil)),
		"City":   kernel.EntityParam(iv.TargetCityID),
		"Remote": kernel.RefParam(kernel.NewTextRef("modern.remote."+iv.RemoteTier, nil)),
		"Salary": kernel.MoneyValParam(iv.EstSalary, iv.Currency),
	}
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletJobInterviewScreen, pid, ws.Clock.Tick),
		StoryletID: modern.StoryletJobInterviewScreen,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.interview_screen.title", params),
		Body:       kernel.NewTextRef("modern.story.interview_screen.body", params),
		Resource:   iv.Currency,
		Amount:     iv.EstSalary,
		Choices: []kernel.InterruptChoice{
			{ID: "prepare_thoroughly", Label: kernel.NewTextRef("modern.story.interview_screen.choice_prepare", nil)},
			{ID: "wing_it", Label: kernel.NewTextRef("modern.story.interview_screen.choice_wing", nil)},
			{ID: "decline_invite", Label: kernel.NewTextRef("modern.story.interview_screen.choice_decline", nil)},
		},
	})
}

func (s *System) enqueuePanelInterrupt(ctx *kernel.TickContext, pid kernel.EntityID, iv modern.InterviewState) {
	ws := ctx.State
	roleKey := "modern.career." + iv.CareerDefID
	gradeKey := "middle"
	if cdef, ok := s.careers[iv.CareerDefID]; ok {
		roleKey = cdef.NameKey
		if cdef.GradeKey != "" {
			gradeKey = cdef.GradeKey
		}
	}
	params := map[string]kernel.ParamValue{
		"Role":   kernel.RefParam(kernel.NewTextRef(roleKey, nil)),
		"Badge":  kernel.RefParam(kernel.NewTextRef("modern.grade."+gradeKey, nil)),
		"City":   kernel.EntityParam(iv.TargetCityID),
		"Salary": kernel.MoneyValParam(iv.EstSalary, iv.Currency),
	}
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletJobInterviewPanel, pid, ws.Clock.Tick),
		StoryletID: modern.StoryletJobInterviewPanel,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.interview_panel.title", params),
		Body:       kernel.NewTextRef("modern.story.interview_panel.body", params),
		Resource:   iv.Currency,
		Amount:     iv.EstSalary,
		Choices: []kernel.InterruptChoice{
			{ID: "deep_dive_pitch", Label: kernel.NewTextRef("modern.story.interview_panel.choice_deep_dive", nil)},
			{ID: "leadership_pitch", Label: kernel.NewTextRef("modern.story.interview_panel.choice_leadership", nil)},
			{ID: "steady_textbook", Label: kernel.NewTextRef("modern.story.interview_panel.choice_steady", nil)},
		},
	})
}

func (s *System) activeCredTags(ctx *kernel.TickContext, actor *kernel.Entity, workISO3 string) []string {
	if ctx == nil {
		return nil
	}
	return modern.ActiveCredTags(ctx.State, ctx.Components, ctx.Catalog, actor, workISO3)
}

func promoNetworkAdjustment(ws *kernel.WorldState, pid kernel.EntityID) float64 {
	if ws == nil || pid == 0 {
		return 0
	}
	lift := 0.0
	for _, kind := range []string{kernel.RelBoss, kernel.RelMentor} {
		for _, e := range ws.Graph.Outgoing(pid, kind) {
			other := ws.Entities.Get(e.OtherEnd(pid))
			if other == nil || !other.Alive || e.Strength < 75 {
				continue
			}
			inf := 0.45
			if e.Meta != nil && e.Meta[modern.MetaInfluence] > 0 {
				inf = e.Meta[modern.MetaInfluence]
			}
			if inf >= 0.55 {
				lift += 0.04
				if lift >= 0.08 {
					lift = 0.08
					break
				}
			}
		}
		if lift >= 0.08 {
			break
		}
	}
	drag := 0.0
	hasUnresolvedRival := false
	for _, e := range ws.Graph.Outgoing(pid, kernel.RelRival) {
		other := ws.Entities.Get(e.OtherEnd(pid))
		if other != nil && other.Alive && modern.RelationStage(e) != "reconciled" && e.Meta != nil && e.Meta[modern.MetaRivalry] >= 50 {
			hasUnresolvedRival = true
			break
		}
	}
	if hasUnresolvedRival {
		maxBossTrust := 0.0
		for _, e := range ws.Graph.Outgoing(pid, kernel.RelBoss) {
			if other := ws.Entities.Get(e.OtherEnd(pid)); other != nil && other.Alive && e.Strength > maxBossTrust {
				maxBossTrust = e.Strength
			}
		}
		if maxBossTrust < 65 {
			drag = -0.06
		}
	}
	// v2.19.0 I5: Granovetter (1973) Strength of Weak Ties — cross-firm weak ties add 2.2x referral lift.
	var myFirmID kernel.EntityID
	if myEmp := ws.Graph.Outgoing(pid, kernel.RelEmployedBy); len(myEmp) > 0 {
		myFirmID = myEmp[0].To
	}
	weakTieBonus := 0.0
	for _, kind := range []string{kernel.RelColleague, kernel.RelFriend, kernel.RelAcquaintance} {
		for _, e := range ws.Graph.Outgoing(pid, kind) {
			other := ws.Entities.Get(e.OtherEnd(pid))
			if other == nil || !other.Alive {
				continue
			}
			sameFirm := false
			if myFirmID != 0 {
				if oEmp := ws.Graph.Outgoing(other.ID, kernel.RelEmployedBy); len(oEmp) > 0 && oEmp[0].To == myFirmID {
					sameFirm = true
				}
			}
			if modern.GranovetterJobReferralLift(e.Strength, sameFirm) >= modern.GranovetterWeakTieReferralLift {
				weakTieBonus += 0.015
				if weakTieBonus >= 0.045 {
					weakTieBonus = 0.045
					break
				}
			}
		}
		if weakTieBonus >= 0.045 {
			break
		}
	}
	return lift + weakTieBonus + drag
}

func (*System) countryISO3(ctx *kernel.TickContext, primary, fallback kernel.EntityID) string {
	for _, id := range []kernel.EntityID{primary, fallback} {
		if id == 0 {
			continue
		}
		if ent := ctx.State.Entities.Get(id); ent != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, ctx.Components, modern.CompCountry); ok && cc.ISO3 != "" {
				return cc.ISO3
			}
		}
	}
	return "USA"
}

func (*System) householdPoolFor(ctx *kernel.TickContext, primary, fallback kernel.EntityID) kernel.EntityID {
	for _, id := range []kernel.EntityID{primary, fallback} {
		if id == 0 {
			continue
		}
		if ent := ctx.State.Entities.Get(id); ent != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, ctx.Components, modern.CompCountry); ok && cc.HouseholdPoolID != 0 {
				return cc.HouseholdPoolID
			}
		}
	}
	return 0
}
