package sim

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// Surface 1: Blocking PendingInterrupt storylets (YAML + dynamic procedural interviews/breaks/layoffs).
func (e *Engine) resolveAutopilotInterrupts(maxIter int, chronCount *int) (bool, string) {
	ws := e.State
	if maxIter <= 0 {
		maxIter = 8
	}
	for iter := 0; iter < maxIter && len(ws.PendingInterrupts) > 0; iter++ {
		prof, actor, pc, _, cc, ok := e.buildAutopilotProfile()
		if !ok {
			return false, ""
		}
		head := ws.PendingInterrupts[0]
		if hit, rKey := matchesInterruptMilestone(head, pc.Autopilot.Milestones, pc); hit {
			if !e.isMilestoneInCooldown(pc, rKey, 1) {
				e.triggerAutopilotPause(actor, &pc, rKey, head.ID)
				return true, rKey
			}
		}

		scored := e.scoreInterruptChoices(prof, pc, cc, head)
		if len(scored) == 0 {
			rKey := "modern.autopilot.pause.unaffordable_interrupt"
			e.triggerAutopilotPause(actor, &pc, rKey, head.ID)
			return true, rKey
		}

		// Filter hard-excluded risky choices while keeping best remaining if all would be excluded.
		filtered := make([]modern.ScoredCandidate, 0, len(scored))
		for _, sc := range scored {
			if !modern.IsHardExcludedCandidate(prof, sc.Candidate) {
				filtered = append(filtered, sc)
			}
		}
		if len(filtered) > 0 {
			scored = filtered
		}

		tag := fmt.Sprintf("autopilot:intr:%d", iter)
		rng := kernel.SplitRNG(ws.Seed, tag, actor.ID, ws.Clock.Tick)
		chosen, picked := modern.SelectSoftmax(rng, scored, prof.Tau)
		if !picked {
			rKey := "modern.autopilot.pause.unaffordable_interrupt"
			e.triggerAutopilotPause(actor, &pc, rKey, head.ID)
			return true, rKey
		}

		// Re-check Marriage pre-commit if choosing an explicit proposal/marriage choice.
		if pc.Autopilot.Milestones.MarriageOrProposal && (chosen.Candidate.ID == "propose" || chosen.Candidate.ID == "accept_proposal") {
			e.triggerAutopilotPause(actor, &pc, "modern.autopilot.pause.marriage", head.ID)
			return true, "modern.autopilot.pause.marriage"
		}

		raw, _ := MarshalPayload(ResolveInterruptPayload{
			InterruptID: head.ID,
			ChoiceID:    chosen.Candidate.ID,
		})
		env := kernel.CommandEnvelope{Type: CmdResolveInterrupt, Payload: raw}
		if !e.Preview("en", env).Valid {
			// Fallback: pick first affordable unblocked choice cleanly.
			resolved := false
			for _, sc := range scored {
				fbRaw, _ := MarshalPayload(ResolveInterruptPayload{InterruptID: head.ID, ChoiceID: sc.Candidate.ID})
				fbEnv := kernel.CommandEnvelope{Type: CmdResolveInterrupt, Payload: fbRaw}
				if e.Preview("en", fbEnv).Valid && e.applySafe(fbEnv) {
					e.recordAutopilotDecision(actor.ID, sc.Candidate.Label, sc, chronCount)
					resolved = true
					break
				}
			}
			if !resolved {
				rKey := "modern.autopilot.pause.unaffordable_interrupt"
				e.triggerAutopilotPause(actor, &pc, rKey, head.ID)
				return true, rKey
			}
			continue
		}
		if _, err := e.Apply(env); err != nil {
			rKey := "modern.autopilot.pause.unaffordable_interrupt"
			e.triggerAutopilotPause(actor, &pc, rKey, head.ID)
			return true, rKey
		}
		e.recordAutopilotDecision(actor.ID, chosen.Candidate.Label, chosen, chronCount)
	}
	return false, ""
}

func (e *Engine) applySafe(env kernel.CommandEnvelope) bool {
	_, err := e.Apply(env)
	return err == nil
}

func (e *Engine) scoreInterruptChoices(prof modern.CharacterProfile, pc modern.PersonComponent, cc modern.CountryComponent, head kernel.PendingInterrupt) []modern.ScoredCandidate {
	var valid []kernel.InterruptChoice
	for _, ch := range head.Choices {
		if e.IsInterruptChoiceBlocked(head.StoryletID, ch.ID) {
			continue
		}
		if !e.CanAffordInterruptChoice(head.StoryletID, ch.ID) {
			continue
		}
		valid = append(valid, ch)
	}
	if len(valid) == 0 {
		return nil
	}
	var stDef *modern.StoryletDef
	if e.Bundle != nil {
		if s, ok := e.Bundle.Storylets[head.StoryletID]; ok {
			stDef = &s
		}
	}

	scored := make([]modern.ScoredCandidate, 0, len(valid))
	for _, ch := range valid {
		cand := buildInterruptCandidate(prof, pc, cc, head, ch, stDef)
		scored = append(scored, modern.ScoreCandidate(prof, cand))
	}
	return scored
}

func buildInterruptCandidate(prof modern.CharacterProfile, pc modern.PersonComponent, cc modern.CountryComponent, head kernel.PendingInterrupt, ch kernel.InterruptChoice, stDef *modern.StoryletDef) modern.DecisionCandidate {
	cand := modern.DecisionCandidate{
		ID: ch.ID,
		Label: kernel.NewTextRef("modern.autopilot.action.interrupt", map[string]kernel.ParamValue{
			"Title":  kernel.RefParam(head.Title),
			"Choice": kernel.RefParam(ch.Label),
		}),
	}
	if stDef != nil && head.StoryletID != "emergency_outreach_rescue" {
		for _, defC := range stDef.Choices {
			if defC.ID == ch.ID {
				netStress := modern.EffectiveChoiceStressDelta(defC.StressDelta, prof.Traits, defC.TraitAffinity, defC.TraitConflict)
				cand.Outcome = modern.OutcomeVector{
					NetWorthDeltaUSD: float64(defC.CashDeltaUSD),
					EducationDelta:   defC.EducationDelta,
					HealthDelta:      defC.HealthDelta,
					StressDelta:      netStress,
					SocialDelta:      defC.ReputationDelta,
					CashCostUSD:      defC.CostUSD,
					LegalHazard:      defC.ComplianceRiskDelta >= 15,
					AffinityTraits:   defC.TraitAffinity,
					ConflictTraits:   defC.TraitConflict,
				}
				if defC.SetChronicBurnout || defC.HealthNeglectMonths > 0 {
					cand.Outcome.RiskExposure += 3.5
					cand.Outcome.HealthDelta -= 12
				}
				if defC.FocusMode == string(kernel.FocusRecover) {
					cand.Outcome.StressDelta -= 4
				}
				if defC.CostUSD > 0 && (defC.HealthDelta > 0 || defC.ComplianceRiskDelta < 0) {
					cand.IsEssential = true
				}
				if defC.ComplianceRiskDelta < 0 {
					cand.IsLegalCompliance = true
				}
				return cand
			}
		}
	}

	// Dynamic procedural storylet choice mappings.
	switch head.StoryletID {
	case modern.StoryletBlackmailDemand, modern.StoryletWhistleblowerWarning,
		modern.StoryletPressInquiry, modern.StoryletNDABreachNotice,
		modern.StoryletCorporateInsiderApproach, modern.StoryletDeadMansSwitch:
		switch ch.ID {
		case "pay_blackmail", "offer_nda_severance", "file_injunction", "emergency_catchup_pay", "acquire_estate_vault":
			cand.Outcome = modern.OutcomeVector{StressDelta: -6, CashCostUSD: head.Amount}
		case "counter_threaten":
			cand.Outcome = modern.OutcomeVector{StressDelta: -8, SocialDelta: 2}
		case "preemptive_confess", "voluntary_disclose", "give_preemptive_interview":
			cand.Outcome = modern.OutcomeVector{StressDelta: -4, SocialDelta: -4}
			cand.IsLegalCompliance = true
		case "report_to_regulators", "decline_clean":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 4, StressDelta: -2}
			cand.IsLegalCompliance = true
		case "buy_insider_intel", "discredit_counter_intel":
			cand.Outcome = modern.OutcomeVector{NetWorthDeltaUSD: 250_000, LegalHazard: true, RiskExposure: 2.0}
		default:
			cand.Outcome = modern.OutcomeVector{StressDelta: 4, RiskExposure: 1.5}
		}
	case modern.StoryletDisasterStrike, modern.StoryletDisasterTsunamiEvac:
		switch ch.ID {
		case "evacuate":
			cand.Outcome = modern.OutcomeVector{HealthDelta: 3, StressDelta: -4, CashCostUSD: 35_000}
			cand.IsEssential = true
		case "shelter_rebuild":
			cand.Outcome = modern.OutcomeVector{HealthDelta: 1, StressDelta: -1.5, NetWorthDeltaUSD: 2_000}
		case "mutual_aid":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 2.5, StressDelta: -3.5, AffinityTraits: []string{"gregarious", "diligent"}}
		}
	case modern.StoryletNPCKinBailout:
		switch ch.ID {
		case "send_bailout":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 14, CashCostUSD: head.Amount}
		case "offer_partial":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 7, CashCostUSD: head.Amount / 2}
		default:
			cand.Outcome = modern.OutcomeVector{SocialDelta: -3}
		}
	case modern.StoryletNPCVentureInvite:
		switch ch.ID {
		case "coinvest_full":
			cand.Outcome = modern.OutcomeVector{NetWorthDeltaUSD: float64(head.Amount) * 0.45, CashCostUSD: head.Amount, RiskExposure: 1.4, SocialDelta: 6}
		case "advise_only":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 6}
		default:
			cand.Outcome = modern.OutcomeVector{SocialDelta: -1}
		}
	case modern.StoryletNPCReconciliation:
		switch ch.ID {
		case "host_dinner":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 20, StressDelta: -6, CashCostUSD: head.Amount}
		case "meet_coffee":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 12, StressDelta: -3}
		default:
			cand.Outcome = modern.OutcomeVector{SocialDelta: -3}
		}
	case modern.StoryletMilestoneBirthday:
		switch ch.ID {
		case "quiet_reflection":
			cand.Outcome = modern.OutcomeVector{StressDelta: -4, AffinityTraits: []string{"introspective", "cautious"}}
		case "family_dinner":
			cand.Outcome = modern.OutcomeVector{StressDelta: -8, SocialDelta: 4, CashCostUSD: 25_000}
		case "milestone_party":
			cand.Outcome = modern.OutcomeVector{StressDelta: -12, SocialDelta: 7, CashCostUSD: 120_000, AffinityTraits: []string{"gregarious"}}
		}
	case modern.StoryletSandwichCaregiving:
		switch ch.ID {
		case "family_hands_on":
			cand.Outcome = modern.OutcomeVector{StressDelta: 1.5, BandwidthDelta: 8}
		case "assisted_facility":
			costUSD := kernel.Amount(math.Round(float64(prof.MedianWageUSD) * 0.38))
			cand.Outcome = modern.OutcomeVector{StressDelta: -1.5, BandwidthDelta: 2, CashCostUSD: costUSD}
		case "sibling_split":
			costUSD := kernel.Amount(math.Round(float64(prof.MedianWageUSD) * 0.18))
			cand.Outcome = modern.OutcomeVector{StressDelta: -0.5, BandwidthDelta: 4, CashCostUSD: costUSD}
		}
	case modern.StoryletFuneralRites:
		switch ch.ID {
		case "simple_memorial":
			cand.Outcome = modern.OutcomeVector{StressDelta: -4, SocialDelta: 2}
		case "religious_funeral":
			cand.Outcome = modern.OutcomeVector{StressDelta: -8, SocialDelta: 8, CashCostUSD: modern.FuneralReligiousBaseUSD}
		case "celebration_of_life":
			cand.Outcome = modern.OutcomeVector{StressDelta: -9, SocialDelta: 6, CashCostUSD: modern.FuneralCelebrationBaseUSD}
		}
	case modern.StoryletEstateSiblingDispute:
		switch ch.ID {
		case "split_amicably":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 6, StressDelta: -3}
		case "litigate_probate":
			cand.Outcome = modern.OutcomeVector{SocialDelta: -10, RiskExposure: 1.5, CashCostUSD: modern.EstateLitigationFeeBaseUSD}
		case "buy_out_sibling":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 2, CashCostUSD: 60_000}
		}
	case modern.StoryletGapYearCrossroads:
		switch ch.ID {
		case "stay_home_path":
			cand.Outcome = modern.OutcomeVector{StressDelta: -2}
		case "working_holiday_year":
			cand.Outcome = modern.OutcomeVector{EducationDelta: 2, SocialDelta: 4, StressDelta: -6, CashCostUSD: modern.GapYearWHVBaseUSD}
		case "nomad_backpacking":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 3, StressDelta: -8, CashCostUSD: modern.GapYearNomadBaseUSD}
		}
	case modern.StoryletJobInterviewScreen:
		switch ch.ID {
		case "prepare_thoroughly":
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: 1.5, StressDelta: 6, TrackFit: 0.85, AffinityTraits: []string{"diligent", "ambitious"}}
		case "wing_it":
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: 0.6, StressDelta: 2, RiskExposure: 0.7, AffinityTraits: []string{"risk_taker", "relaxed"}}
		case "decline_invite":
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: -1.0, StressDelta: -2}
			if prof.Employed && prof.Performance >= 60 {
				cand.Outcome.CareerLiftScore = 0.2
			}
		}
	case modern.StoryletJobInterviewPanel:
		switch ch.ID {
		case "deep_dive_pitch":
			lift := 1.4 + 0.6*prof.IntellectBias + 0.4*prof.AxCur
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: lift, StressDelta: 5, TrackFit: 0.9, AffinityTraits: []string{"curious", "prodigy"}}
		case "leadership_pitch":
			lift := 1.4 + 0.6*prof.CharismaBias + 0.4*prof.AxAmb
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: lift, StressDelta: 4, TrackFit: 0.85, AffinityTraits: []string{"ambitious", "gregarious", "charming"}}
		case "steady_textbook":
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: 1.0, StressDelta: 2, AffinityTraits: []string{"diligent", "cautious"}}
		}
	case modern.StoryletJobInterviewOffer:
		switch ch.ID {
		case "accept_offer":
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: 2.2, MonthlyIncomeDelta: float64(prof.MedianWageUSD) * 0.5, TrackFit: 0.85}
		case "negotiate_comp":
			if !prof.Employed && prof.RunwayMonths < 2.0 {
				cand.Outcome = modern.OutcomeVector{CareerLiftScore: 0.8, RiskExposure: 2.4}
			} else {
				cand.Outcome = modern.OutcomeVector{CareerLiftScore: 2.3 + 0.5*prof.CharismaBias, MonthlyIncomeDelta: float64(prof.MedianWageUSD) * 0.65, RiskExposure: 0.7, AffinityTraits: []string{"ambitious", "risk_taker"}}
			}
		case "decline_offer":
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: -1.8, SocialDelta: 1}
		}
	case modern.StoryletCareerPromoFork:
		switch ch.ID {
		case "choose_ic":
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: 2.2 + 0.5*prof.IntellectBias + 0.4*prof.AxCur, MonthlyIncomeDelta: float64(prof.MonthlySalaryUSD) * 0.22, TrackFit: 0.9}
		case "choose_mgmt":
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: 2.2 + 0.5*prof.CharismaBias + 0.4*prof.AxAmb + 0.3*prof.AxSoc, MonthlyIncomeDelta: float64(prof.MonthlySalaryUSD) * 0.26, TrackFit: 0.9}
		case "stay_raise":
			score := 1.2
			if prof.BWHeadroom < 4 || prof.Stress >= 68 {
				score += 1.4
			}
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: score, MonthlyIncomeDelta: float64(prof.MonthlySalaryUSD) * 0.07, StressDelta: -3}
		}
	case modern.StoryletCareerLayoffNotice:
		switch ch.ID {
		case "accept_severance_hunt":
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: 1.0, StressDelta: 8, MonthlyIncomeDelta: float64(prof.MedianWageUSD) * 0.4}
		case "take_lump_sum":
			cand.Outcome = modern.OutcomeVector{NetWorthDeltaUSD: float64(prof.MedianWageUSD) * 2.5, CareerLiftScore: 0.8, StressDelta: 9}
		case "negotiate_transfer":
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: 1.4 + 0.4*prof.CharismaBias, StressDelta: 6, RiskExposure: 0.8}
		case "paid_recovery_break":
			cand.Outcome = modern.OutcomeVector{StressDelta: -6, HealthDelta: 4, CareerLiftScore: 0.2}
		}
	case "tax_enforcement_hearing":
		switch ch.ID {
		case "settle_fine":
			cand.IsLegalCompliance = true
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{NetWorthDeltaUSD: -1_500_000, CashCostUSD: 1_500_000, RiskExposure: -1.5}
		case "contest_trial":
			cand.Outcome = modern.OutcomeVector{RiskExposure: 1.8, LegalHazard: true}
		case "deferred_plan":
			cand.Outcome = modern.OutcomeVector{StressDelta: 6, SocialDelta: -4, LegalHazard: true, RiskExposure: 2.2}
		}
	case modern.StoryletCivilLawsuit:
		claimUSD := head.Amount
		if claimUSD <= 0 {
			claimUSD = 1_500_000
		}
		settleUSD := modern.CivilLawsuitSettlementUSD(claimUSD)
		counselUSD := modern.CivilLawsuitCounselFeeUSD(claimUSD, pc.TaxRetainerActive)
		switch ch.ID {
		case modern.CivilChoiceSettle:
			cand.IsLegalCompliance = true
			if prof.RunwayMonths >= 3.0 {
				cand.IsEssential = true
			}
			cand.Outcome = modern.OutcomeVector{CashCostUSD: settleUSD, NetWorthDeltaUSD: -float64(settleUSD), RiskExposure: -1.8, StressDelta: -2}
		case modern.CivilChoiceLitigate:
			cand.Outcome = modern.OutcomeVector{CashCostUSD: counselUSD, NetWorthDeltaUSD: -float64(counselUSD), RiskExposure: 0.4, StressDelta: 2}
		default: // CivilChoiceProSe
			cand.Outcome = modern.OutcomeVector{RiskExposure: 1.4, StressDelta: 4}
		}
	case modern.StoryletFamilyPovertyWorkPressure:
		switch ch.ID {
		case "seek_aid_stipend":
			cand.Outcome = modern.OutcomeVector{NetWorthDeltaUSD: float64(prof.MedianWageUSD) * 0.25, StressDelta: -3, EducationDelta: 1}
		case "take_teen_work":
			cand.Outcome = modern.OutcomeVector{NetWorthDeltaUSD: float64(prof.MedianWageUSD) * 0.3, StressDelta: 4, SocialDelta: 4}
		case "refuse_stay_school":
			cand.Outcome = modern.OutcomeVector{EducationDelta: 3, StressDelta: 6, SocialDelta: -4}
		}
	case modern.StoryletBereavementMourning:
		switch ch.ID {
		case "leave":
			cand.Outcome = modern.OutcomeVector{StressDelta: -10, HealthDelta: 3}
		case "family":
			cand.Outcome = modern.OutcomeVector{StressDelta: -7, SocialDelta: 8}
		case "work":
			cand.Outcome = modern.OutcomeVector{StressDelta: 5, HealthDelta: -2, CareerLiftScore: 0.4}
		}
	case "emergency_outreach_rescue":
		switch ch.ID {
		case "accept_caseworker_plan":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{
				HealthDelta: 8, StressDelta: -4, SocialDelta: 2,
				CareerLiftScore: 0.9, NetWorthDeltaUSD: float64(prof.MedianWageUSD) * 0.25,
			}
		case "accept_clinic_aid":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{HealthDelta: 14, StressDelta: -6}
		case "decline_aid":
			cand.Outcome = modern.OutcomeVector{StressDelta: 2}
		}
	case modern.StoryletStressBreakTier1, modern.StoryletStressBreakTier2, modern.StoryletStressBreakTier3:
		switch ch.ID {
		case "adaptive", "leave", "stabilize":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: -14, HealthDelta: 6}
		case "retreat":
			costUSD := kernel.Amount(math.Round(float64(prof.MedianWageUSD) * 0.75))
			cand.Outcome = modern.OutcomeVector{StressDelta: -22, HealthDelta: 10, CashCostUSD: costUSD}
		case "stoic", "maladaptive", "push":
			cand.Outcome = modern.OutcomeVector{StressDelta: 4, HealthDelta: -6, RiskExposure: 1.8}
		}
	case "autopilot_guardrail":
		cand.IsEssential = true
		cand.Outcome = modern.OutcomeVector{StressDelta: -2}
	case modern.StoryletHealthAcuteSevere:
		switch ch.ID {
		case "private_care":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{HealthDelta: 12, StressDelta: -6, CashCostUSD: 240_000}
		case "public_care":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{HealthDelta: 6}
		case "endure":
			cand.Outcome = modern.OutcomeVector{HealthDelta: -8, StressDelta: 6, RiskExposure: 2.2}
		}
	case modern.StoryletHealthInjurySevere:
		switch ch.ID {
		case "private_specialist":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{HealthDelta: 8, CashCostUSD: 260_000}
		case "public_rehab":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{HealthDelta: 4}
		case "push_through":
			cand.Outcome = modern.OutcomeVector{HealthDelta: -10, StressDelta: 8, RiskExposure: 2.4}
		}
	case modern.StoryletPetVetEmergency:
		switch ch.ID {
		case "pay_vet":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: -4, CashCostUSD: 120_000}
		case "basic_care":
			cand.Outcome = modern.OutcomeVector{CashCostUSD: 25_000}
		case "rehome":
			cand.Outcome = modern.OutcomeVector{StressDelta: 6}
		}
	case modern.StoryletPetMourningBeat:
		switch ch.ID {
		case "take_time":
			cand.Outcome = modern.OutcomeVector{StressDelta: -8}
		case "hold_memorial":
			cand.Outcome = modern.OutcomeVector{StressDelta: -10, SocialDelta: 2, CashCostUSD: 25_000}
		case "bury_in_work":
			cand.Outcome = modern.OutcomeVector{StressDelta: 5}
		}
	case modern.StoryletPetCareWarning:
		switch ch.ID {
		case "catch_up":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{CashCostUSD: 20_000}
		case "rehome_pet":
			cand.Outcome = modern.OutcomeVector{StressDelta: 2}
		case "defer":
			cand.Outcome = modern.OutcomeVector{RiskExposure: 1.5}
		}
	case modern.StoryletHabitCravingSmoking, modern.StoryletHabitCravingAlcohol, modern.StoryletHabitCravingSubstance:
		switch ch.ID {
		case "lean_on_support":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{HealthDelta: 3, StressDelta: -2}
		case "resist_craving":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{HealthDelta: 2, StressDelta: 2}
		case "give_in_lapse":
			cand.Outcome = modern.OutcomeVector{HealthDelta: -4, StressDelta: 0, RiskExposure: 1.8}
		}
	case modern.StoryletHabitOverdoseCrisis:
		switch ch.ID {
		case "private_detox":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{HealthDelta: 8, StressDelta: -4, CashCostUSD: overdoseDetoxUSD}
		case "emergency_er":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{HealthDelta: -15, StressDelta: 6}
		case "refuse_help":
			cand.Outcome = modern.OutcomeVector{HealthDelta: -25, StressDelta: 10, RiskExposure: 4.0}
		}
	case modern.StoryletYouthExpulsion:
		switch ch.ID {
		case "appeal_night_school":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{EducationDelta: 2}
		case "probation_transfer":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{EducationDelta: 1, RiskExposure: 0.5}
		case "drop_out":
			cand.Outcome = modern.OutcomeVector{EducationDelta: -8, RiskExposure: 2.0}
		}
	case modern.StoryletRomanceFirstSpark:
		switch ch.ID {
		case "ask_date":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 10, StressDelta: -3}
		case "keep_platonic":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 4, StressDelta: -1}
		case "stay_focused":
			cand.Outcome = modern.OutcomeVector{EducationDelta: 2}
		}
	case modern.StoryletRomanceDatingCatfish:
		switch ch.ID {
		case "report_block":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 2, StressDelta: 1}
		case "confront_walk":
			cand.Outcome = modern.OutcomeVector{StressDelta: 3}
		case "give_chance":
			cand.Outcome = modern.OutcomeVector{StressDelta: 2, RiskExposure: 0.6}
		case "wire_funds":
			cand.Outcome = modern.OutcomeVector{CashCostUSD: 150_000, StressDelta: 8, RiskExposure: 4.5}
		}
	case modern.StoryletRomanceCohabitHabits:
		switch ch.ID {
		case "compromise":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 6, StressDelta: -2}
		case "hire_cleaner":
			cand.Outcome = modern.OutcomeVector{StressDelta: -4, HealthDelta: 1, CashCostUSD: 15_000}
		case "defend_routine":
			cand.Outcome = modern.OutcomeVector{StressDelta: 4, RiskExposure: 1.5}
		}
	case modern.StoryletRomanceActiveDispute:
		switch ch.ID {
		case "compromise_repair":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 8, StressDelta: -2}
		case "talk_apologize":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 5, StressDelta: -1}
		case "separate_escalate":
			cand.Outcome = modern.OutcomeVector{StressDelta: 12, RiskExposure: 3.0}
		}
	case modern.StoryletRomanceWorkaholicNeglect:
		switch ch.ID {
		case "rebalance_hours":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 6, StressDelta: -4}
		case "compensatory_getaway":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 10, StressDelta: -6, CashCostUSD: 60_000}
		case "prioritize_career":
			cand.Outcome = modern.OutcomeVector{StressDelta: 4, RiskExposure: 2.0}
		}
	case modern.StoryletRomanceLDRCrossroads:
		switch ch.ID {
		case "plan_relocation":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 6}
		case "ldr_travel_visits":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 8, StressDelta: -2, CashCostUSD: 30_000}
		case "end_amicably":
			cand.Outcome = modern.OutcomeVector{StressDelta: 6, RiskExposure: 2.5}
		}
	case modern.StoryletRomanceFinancialStrain:
		switch ch.ID {
		case "frugal_budget_together":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 8, StressDelta: -2}
		case "draw_savings_cushion":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 3, StressDelta: -1}
		case "argue_over_spending":
			cand.Outcome = modern.OutcomeVector{StressDelta: 6, RiskExposure: 2.5}
		}
	case modern.StoryletRomanceTemptation:
		switch ch.ID {
		case "stay_faithful":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 6, StressDelta: -1}
		case "confess_counseling":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 2, CashCostUSD: 30_000}
		case "cross_the_line":
			cand.Outcome = modern.OutcomeVector{StressDelta: 20, RiskExposure: 9.0, IsIrreversible: true}
		}
	case modern.StoryletRomanceBetrayalDiscovered:
		switch ch.ID {
		case "counseling_repair":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 4, StressDelta: 2}
		case "stay_for_stability":
			cand.Outcome = modern.OutcomeVector{StressDelta: 4, RiskExposure: 1.5}
		case "file_divorce_end":
			cand.Outcome = modern.OutcomeVector{StressDelta: 14, RiskExposure: 3.0, IsIrreversible: true}
		}
	case modern.StoryletAffairDiscovery:
		switch ch.ID {
		case "confess_apologize":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 4, StressDelta: 4}
		case "deny_cover_up":
			cand.Outcome = modern.OutcomeVector{StressDelta: 12, RiskExposure: 4.5}
		case "leave_for_lover":
			cand.Outcome = modern.OutcomeVector{StressDelta: 10, RiskExposure: 5.0, IsIrreversible: true}
		}
	case modern.StoryletCivicAffairScandal:
		switch ch.ID {
		case "step_down_publicly":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 2, StressDelta: 4}
		case "hold_press_apology":
			cand.Outcome = modern.OutcomeVector{StressDelta: 8, RiskExposure: 2.0}
		case "deny_media_claims":
			cand.Outcome = modern.OutcomeVector{StressDelta: 14, RiskExposure: 6.0}
		}
	case modern.StoryletCasualPregnancyCrossroads:
		switch ch.ID {
		case "committed_coparenting":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 8, StressDelta: 2}
		case "propose_family_marriage":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 6, StressDelta: 4}
		case "single_parent_support":
			cand.Outcome = modern.OutcomeVector{StressDelta: 6, CashCostUSD: 40_000}
		}
	case modern.StoryletPolyJealousyCheckin:
		switch ch.ID {
		case "dedicated_quality_time":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 8, StressDelta: 2}
		case "joint_checkin_reassure":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 5}
		case "deescalate_exclusive":
			cand.Outcome = modern.OutcomeVector{StressDelta: 6, RiskExposure: 2.0}
		}
	case modern.StoryletRomanceEarlyMarriageFriction:
		switch ch.ID {
		case "embrace_counseling":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 8, StressDelta: -2}
		case "set_patient_boundaries":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 4, StressDelta: -2}
		case "withdraw_emotionally":
			cand.Outcome = modern.OutcomeVector{StressDelta: 6, RiskExposure: 3.0}
		}
	case modern.StoryletCommonLawRecognition:
		switch ch.ID {
		case "draft_cohab_agreement":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 4}
		case "affirm_partnership":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 5}
		}
	case modern.StoryletRivalCreditTheft:
		switch ch.ID {
		case "document_to_boss":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 3, StressDelta: 2}
		case "confront_privately":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 4, StressDelta: 4}
		case "absorb_quietly":
			cand.Outcome = modern.OutcomeVector{StressDelta: 5, RiskExposure: 2.0}
		}
	case modern.StoryletRivalPromotionRace:
		switch ch.ID {
		case "joint_pitch_truce":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 6, StressDelta: -2}
		case "call_in_sponsor":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 3}
		case "outcompete_sprint":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 2, StressDelta: 4}
		}
	case modern.StoryletRivalReconcile:
		switch ch.ID {
		case "bury_the_hatchet":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 8, StressDelta: -3}
		case "keep_distance":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 1}
		case "hold_grudge":
			cand.Outcome = modern.OutcomeVector{StressDelta: 2, RiskExposure: 2.0}
		}
	case "biz_board_pressure":
		switch ch.ID {
		case "install_gm":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: -3, NetWorthDeltaUSD: 25_000}
		case "growth_plan":
			cand.Outcome = modern.OutcomeVector{StressDelta: 5, NetWorthDeltaUSD: 15_000}
		default:
			cand.Outcome = modern.OutcomeVector{RiskExposure: 0.5}
		}
	case "biz_cofounder_dispute":
		switch ch.ID {
		case "compromise":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 4, StressDelta: 3}
		case "buyout":
			cand.Outcome = modern.OutcomeVector{CashCostUSD: head.Amount, RiskExposure: 1.0}
		default:
			cand.Outcome = modern.OutcomeVector{SocialDelta: -8, StressDelta: 5, RiskExposure: 2.0}
		}
	case "biz_strategic_buyout_offer":
		switch ch.ID {
		case "decline":
			cand.Hysteresis = 0.2
		case "accept":
			cand.Outcome = modern.OutcomeVector{NetWorthDeltaUSD: float64(head.Amount) * 0.15, StressDelta: -6}
		}
	case modern.StoryletHospitalityInspection:
		switch ch.ID {
		case "standard_audit":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{RiskExposure: 0.2}
		default:
			cand.Outcome = modern.OutcomeVector{CashCostUSD: head.Amount, StressDelta: -1}
		}
	case modern.StoryletHospitalityFoodCritic:
		switch ch.ID {
		case "serve_house_menu":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 2}
		default:
			cand.Outcome = modern.OutcomeVector{CashCostUSD: head.Amount, SocialDelta: 5}
		}
	case modern.StoryletRetireBizDisposition:
		switch ch.ID {
		case "keep_passive_gm":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: -2}
		case "sell_equity":
			cand.Outcome = modern.OutcomeVector{NetWorthDeltaUSD: float64(head.Amount) * 0.10, StressDelta: -4}
		default:
			cand.Outcome = modern.OutcomeVector{SocialDelta: 4, StressDelta: -3}
		}
	case modern.StoryletBeliefWorldviewCrossroads:
		switch ch.ID {
		case "affirm_upbringing":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 2, StressDelta: -2}
		case "reflect_cultural":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 1}
		default:
			cand.Outcome = modern.OutcomeVector{StressDelta: 1}
		}
	case modern.StoryletFamilyBeliefConversation:
		switch ch.ID {
		case "explain_respectfully":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 6, StressDelta: 1}
		case "find_common_values":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 4}
		default:
			cand.Outcome = modern.OutcomeVector{StressDelta: 2}
		}
	case modern.StoryletRomanceInterfaithMarriage:
		switch ch.ID {
		case "agree_upbringing":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 6}
		case "mutual_respect":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 3, StressDelta: 1}
		case "voluntary_conversion":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 4, StressDelta: -1}
		}
	case modern.StoryletIdentityExpressionCitation:
		switch ch.ID {
		case "deescalate_discreet":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 2}
		case "pay_fine_quietly":
			cand.Outcome = modern.OutcomeVector{StressDelta: 4, RiskExposure: 2.0}
		default:
			cand.Outcome = modern.OutcomeVector{StressDelta: 6, RiskExposure: 6.0}
		}
	case modern.StoryletIdentityPoliceInvestigationWarn:
		switch ch.ID {
		case "emergency_flight_asylum":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 8}
		case "settle_return_discreet":
			cand.Outcome = modern.OutcomeVector{StressDelta: 12}
		default:
			cand.Outcome = modern.OutcomeVector{StressDelta: 16, RiskExposure: 2.5}
		}
	case modern.StoryletPrenatalScreening35:
		switch ch.ID {
		case "comprehensive_screening":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{HealthDelta: 2, StressDelta: -2}
		case "standard_screening":
			cand.Outcome = modern.OutcomeVector{HealthDelta: 1, StressDelta: -1}
		default:
			cand.Outcome = modern.OutcomeVector{StressDelta: 2}
		}
	case modern.StoryletBirthParentalLeave:
		switch ch.ID {
		case "take_full_leave":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 6, StressDelta: -4}
		case "take_short_leave":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 3, StressDelta: -2}
		default:
			cand.Outcome = modern.OutcomeVector{StressDelta: 4}
		}
	case modern.StoryletFamilyAdoptionMatch:
		switch ch.ID {
		case "welcome_child_home":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 16, BandwidthDelta: 12, IsIrreversible: true}
		case "request_prep_time":
			cand.Outcome = modern.OutcomeVector{StressDelta: -1}
		default:
			cand.Outcome = modern.OutcomeVector{SocialDelta: -4, StressDelta: 3}
		}
	case modern.StoryletFamilyBereavementEstate:
		switch ch.ID {
		case "honor_wishes":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 3, StressDelta: -4}
		case "liquidate_assets":
			cand.Outcome = modern.OutcomeVector{StressDelta: -2}
		default:
			cand.Outcome = modern.OutcomeVector{SocialDelta: 1, StressDelta: -3}
		}
	case modern.StoryletFamilyBusinessHandover:
		switch ch.ID {
		case "non_executive_advisor":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 2, StressDelta: -4}
		default:
			cand.Outcome = modern.OutcomeVector{SocialDelta: 4, StressDelta: -2}
		}
	case modern.StoryletImmigrationStatusExpiry:
		switch ch.ID {
		case "extend_or_switch":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 2}
		case "emergency_return":
			cand.Outcome = modern.OutcomeVector{StressDelta: 4}
		default:
			cand.Outcome = modern.OutcomeVector{StressDelta: 8, RiskExposure: 2.5}
		}
	case modern.StoryletImmigrationAsylumDenied:
		switch ch.ID {
		case "appeal_asylum":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 5}
		default:
			cand.Outcome = modern.OutcomeVector{StressDelta: 6}
		}
	case modern.StoryletWHVSponsorshipOffer:
		switch ch.ID {
		case "accept_whv_sponsorship":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: 6, SocialDelta: 2, StressDelta: 1}
		default:
			cand.Outcome = modern.OutcomeVector{}
		}
	case modern.StoryletConscriptionCallup:
		switch ch.ID {
		case "defer_university":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: 5}
		case "serve_civilian":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 4, BandwidthDelta: 30}
		case "serve_active":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{HealthDelta: 1, SocialDelta: 2, StressDelta: 8, BandwidthDelta: 30}
		case "pay_buyout":
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: 4, CashCostUSD: 1_250_000}
		default: // evade_draft
			cand.Outcome = modern.OutcomeVector{StressDelta: 14, RiskExposure: 4.0, LegalHazard: true}
		}
	case modern.StoryletConscriptionEvasionArrest:
		switch ch.ID {
		case "pay_fine_serve":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{CashCostUSD: 500_000, StressDelta: 6}
		case "forced_service":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 15, SocialDelta: -4}
		default: // contest_indictment
			cand.Outcome = modern.OutcomeVector{StressDelta: 12, RiskExposure: 5.0, LegalHazard: true}
		}
	case modern.StoryletCriminalArrestBooking:
		switch ch.ID {
		case "post_bail":
			var bailUSD kernel.Amount = 800_000
			if pc.PendingCase != nil && pc.PendingCase.BailUSD > 0 {
				bailUSD = pc.PendingCase.BailUSD
			}
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{CashCostUSD: bailUSD, StressDelta: -2}
		case "use_bondsman":
			var feeUSD kernel.Amount = 80_000
			if pc.PendingCase != nil && pc.PendingCase.BailUSD > 0 {
				feeUSD = maxAmount(15_000, pc.PendingCase.BailUSD/10)
			}
			cand.Outcome = modern.OutcomeVector{CashCostUSD: feeUSD, RiskExposure: 1.0}
		default: // wait_detained
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 6}
		}
	case modern.StoryletCriminalCourtHearing:
		switch ch.ID {
		case "accept_plea":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 4, RiskExposure: 1.5}
		default: // contest_trial
			cand.Outcome = modern.OutcomeVector{StressDelta: 10, RiskExposure: 4.5, LegalHazard: prof.Preset != modern.AutopilotPresetUnderworld && pc.LegalDefenseTier == 0}
		}
	case modern.StoryletPrisonParoleHearing:
		switch ch.ID {
		case "retain_counsel":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{CashCostUSD: 150_000, CareerLiftScore: 4, StressDelta: -4}
		default:
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: 2, StressDelta: -2}
		}
	case modern.StoryletPrisonYardConflict:
		switch ch.ID {
		case "pay_tribute":
			cand.Outcome = modern.OutcomeVector{CashCostUSD: 25_000, StressDelta: 1}
		case "report_guards":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 2, SocialDelta: -2}
		default:
			cand.Outcome = modern.OutcomeVector{StressDelta: 5}
		}
	case modern.StoryletPrisonLegalClinic:
		cand.IsEssential = true
		cand.Outcome = modern.OutcomeVector{EducationDelta: 2, StressDelta: -2}
	case modern.StoryletPrisonInfirmaryCheck:
		switch ch.ID {
		case "specialist_care":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{CashCostUSD: 150_000, HealthDelta: 18, StressDelta: -6}
		case "clinic_care":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{HealthDelta: 8}
		default:
			cand.Outcome = modern.OutcomeVector{HealthDelta: -4}
		}
	case modern.StoryletGuardContrabandProp:
		switch ch.ID {
		case "smuggle_channel":
			cand.Outcome = modern.OutcomeVector{CashCostUSD: 120_000, LegalHazard: true, RiskExposure: 3.5}
		case "trade_rumors":
			cand.Outcome = modern.OutcomeVector{SocialDelta: 2}
		default:
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: -1}
		}
	case modern.StoryletGuardParolePull:
		switch ch.ID {
		case "bribe_escape":
			cand.Outcome = modern.OutcomeVector{CashCostUSD: 2_500_000, LegalHazard: true, RiskExposure: 6.5}
		case "scrub_writeups":
			cand.Outcome = modern.OutcomeVector{CashCostUSD: 250_000, LegalHazard: true, RiskExposure: 2.5}
		default:
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{CareerLiftScore: 2}
		}
	case modern.StoryletInmateWhiteCollarCell:
		switch ch.ID {
		case "shell_blueprints":
			cand.Outcome = modern.OutcomeVector{LegalHazard: true, NetWorthDeltaUSD: 200_000}
		default:
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{EducationDelta: 4}
		}
	case modern.StoryletInmateSyndicateLt:
		switch ch.ID {
		case "syndicate_sponsor":
			cand.Outcome = modern.OutcomeVector{LegalHazard: true, NetWorthDeltaUSD: 300_000}
		default:
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{EducationDelta: 1}
		}
	case modern.StoryletPublicExpressionCitation:
		switch ch.ID {
		case "go_discreet":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 4}
		case "pay_fine":
			cand.Outcome = modern.OutcomeVector{CashCostUSD: 50_000, StressDelta: 3}
		default:
			cand.Outcome = modern.OutcomeVector{StressDelta: 10, RiskExposure: 2.0}
		}
	case modern.StoryletSyndicateTurfConflict:
		switch ch.ID {
		case "payoff_rival":
			cand.Outcome = modern.OutcomeVector{CashCostUSD: 250_000, StressDelta: -2}
		case "enforce_turf":
			cand.Outcome = modern.OutcomeVector{LegalHazard: true, RiskExposure: 4.5, NetWorthDeltaUSD: 200_000}
		default: // negotiate_split ($0 safe)
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 2}
		}
	case modern.StoryletSyndicateInformant:
		switch ch.ID {
		case "silence_leak":
			cand.Outcome = modern.OutcomeVector{LegalHazard: true, RiskExposure: 6.0}
		case "counter_surveil":
			cand.Outcome = modern.OutcomeVector{StressDelta: 4, RiskExposure: 2.5}
		default: // cut_ties ($0 safe)
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 2}
		}
	case modern.StoryletSyndicateInternalAudit:
		switch ch.ID {
		case "pay_tribute_fix":
			cand.Outcome = modern.OutcomeVector{CashCostUSD: 350_000, StressDelta: -4}
		case "step_down":
			cand.Outcome = modern.OutcomeVector{StressDelta: -6}
		default: // pledge_omerta ($0 safe)
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 3}
		}
	case modern.StoryletRICOIndictment:
		switch ch.ID {
		case "rico_trial_bail":
			cand.Outcome = modern.OutcomeVector{CashCostUSD: head.Amount, LegalHazard: prof.Preset != modern.AutopilotPresetUnderworld, RiskExposure: 5.5}
		case "rico_plea":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 6}
		case "rico_cooperate_5k1":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 4, RiskExposure: 1.5}
		default: // rico_detained ($0 safe fallback)
			cand.Outcome = modern.OutcomeVector{StressDelta: 12, RiskExposure: 6.0}
		}
	case modern.StoryletWitnessProtectionOffer:
		switch ch.ID {
		case "enter_witsec_family", "enter_witsec_solo":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: -8, HealthDelta: 4}
		default:
			cand.Outcome = modern.OutcomeVector{RiskExposure: 7.5, LegalHazard: true}
		}
	case modern.StoryletInheritSyndicate:
		switch ch.ID {
		case "claim_mantle":
			cand.Outcome = modern.OutcomeVector{NetWorthDeltaUSD: 400_000, RiskExposure: 3.5, LegalHazard: prof.Preset != modern.AutopilotPresetUnderworld}
		default: // dismantle_clean
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: -4}
		}
	case modern.StoryletWITSECRetaliation:
		switch ch.ID {
		case "stand_ground":
			cand.Outcome = modern.OutcomeVector{HealthDelta: -25, StressDelta: 25, RiskExposure: 7.5}
		default: // evade_ambush
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{HealthDelta: -18, StressDelta: 20, RiskExposure: 4.5}
		}
	case modern.StoryletPoliticalScandal:
		switch ch.ID {
		case "resign_office":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: -5, SocialDelta: -10}
		case "settle_discredit":
			cand.Outcome = modern.OutcomeVector{CashCostUSD: head.Amount, StressDelta: 6, RiskExposure: 1.5}
		default: // fight_inquiry
			cand.Outcome = modern.OutcomeVector{StressDelta: 12, RiskExposure: 5.5, LegalHazard: prof.Preset != modern.AutopilotPresetUnderworld}
		}
	case modern.StoryletCivicKickback:
		switch ch.ID {
		case "refuse_report":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 4}
		case "take_kickback":
			cand.Outcome = modern.OutcomeVector{NetWorthDeltaUSD: float64(head.Amount), RiskExposure: 6.5, LegalHazard: prof.Preset != modern.AutopilotPresetUnderworld}
		default: // accept_lobby_legal
			cand.IsEssential = true
		}
	case modern.StoryletCivicMediaDebate:
		switch ch.ID {
		case "debate_policy":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{SocialDelta: 4, StressDelta: 2}
		case "debate_populist":
			cand.Outcome = modern.OutcomeVector{SocialDelta: -2}
		default: // debate_safe
			cand.IsEssential = true
		}
	case modern.StoryletCivicCoupReshuffle:
		switch ch.ID {
		case "step_aside_quietly":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: -4}
		case "back_coalition":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 4, RiskExposure: 1.5}
		default: // pledge_loyalist
			cand.Outcome = modern.OutcomeVector{StressDelta: 6, RiskExposure: 2.5}
		}
	case modern.StoryletConstitutionalImpeachment:
		switch ch.ID {
		case "accept_censure":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 4, SocialDelta: -8}
		case "resign_gracefully":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: -4, SocialDelta: -10}
		default: // defend_floor_vote
			cand.Outcome = modern.OutcomeVector{StressDelta: 8, RiskExposure: 2.5}
		}
	case modern.StoryletVoterRecall:
		switch ch.ID {
		case "resign_office":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: -3}
		default: // campaign_retain
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 5, RiskExposure: 1.5}
		}
	case modern.StoryletVoteOfNoConfidence:
		switch ch.ID {
		case "step_down":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: -4}
		case "call_snap_election":
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 4, RiskExposure: 1.5}
		default: // whip_coalition
			cand.IsEssential = true
			cand.Outcome = modern.OutcomeVector{StressDelta: 6, RiskExposure: 2.0}
		}
	}
	_ = pc
	_ = cc
	return cand
}

// Surface 2: Evaluate Desk Opportunities pre-tick for Age >= 18.
func (e *Engine) evaluateAutopilotOpportunities(chronCount *int) (bool, string) {
	ws := e.State
	if len(ws.Opportunities) == 0 {
		return false, ""
	}
	prof, actor, pc, _, cc, ok := e.buildAutopilotProfile()
	if !ok || prof.AgeYears < 18 {
		return false, ""
	}

	opps := slices.Clone(ws.Opportunities)
	slices.SortFunc(opps, func(a, b kernel.Opportunity) int {
		return cmp.Compare(a.ID, b.ID)
	})

	for idx, opp := range opps {
		if len(ws.PendingInterrupts) > 0 {
			break
		}
		if evalTick, seen := pc.Autopilot.EvaluatedOppTicks[opp.ID]; seen && evalTick > 0 {
			// Re-evaluate only if pinned and about to expire next tick.
			if !opp.Pinned || ws.Clock.Tick < opp.ExpiresAt-1 {
				continue
			}
		}

		// Record mark-evaluated deterministically and prune map if oversized.
		if pc.Autopilot.EvaluatedOppTicks == nil {
			pc.Autopilot.EvaluatedOppTicks = make(map[string]kernel.Tick)
		}
		pc.Autopilot.EvaluatedOppTicks[opp.ID] = ws.Clock.Tick
		pruneSortedTickMap(&pc.Autopilot.EvaluatedOppTicks, 64)
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)

		cat := opp.Category
		if cat == "" {
			cat = modern.OpportunityCategory(opp.Kind)
		}
		priceUSD := modern.ConvertCurrencyFX(ws, opp.Price, opp.Resource, kernel.ReserveCurrency)

		cands := make([]modern.ScoredCandidate, 0, 5)
		oppOutcomeBase := e.estimateOpportunityOutcome(prof, pc, cc, opp, cat, priceUSD)

		// Option A: defer (no-op) so neutral opps aren't churned.
		cands = append(cands, modern.ScoreCandidate(prof, modern.DecisionCandidate{
			ID:         "defer",
			Hysteresis: 0.10,
			Label:      kernel.NewTextRef("modern.autopilot.action.opp_pass", map[string]kernel.ParamValue{"Title": kernel.RefParam(opp.Title)}),
			Outcome:    modern.OutcomeVector{},
		}))

		// Option B: pass (clear negative-fit opps).
		passEnvRaw, _ := MarshalPayload(OpportunityPayload{OpportunityID: opp.ID, ChoiceID: "pass"})
		passEnv := kernel.CommandEnvelope{Type: CmdAcceptOpportunity, Payload: passEnvRaw}
		if e.Preview("en", passEnv).Valid {
			cands = append(cands, modern.ScoreCandidate(prof, modern.DecisionCandidate{
				ID:    "pass",
				Label: kernel.NewTextRef("modern.autopilot.action.opp_pass", map[string]kernel.ParamValue{"Title": kernel.RefParam(opp.Title)}),
				Outcome: modern.OutcomeVector{
					StressDelta: 0, // Zero pass farming bonus per AUTOPILOT_SPEC §4
				},
			}))
		}

		// Option C: accept full.
		bizBlocked := cat == modern.OppCatBusiness && opp.Kind != "discount_property" &&
			(prof.SelfManagedBusinessCount >= 2 ||
				prof.Preset == modern.AutopilotPresetCautious ||
				(prof.Preset == modern.AutopilotPresetBalanced && (prof.SelfManagedBusinessCount >= 1 || prof.Stress >= 52 || prof.BWHeadroom < 14 || prof.AxRisk < 0)) ||
				(prof.Preset == modern.AutopilotPresetPersonality && (prof.SelfManagedBusinessCount >= 2 || (prof.SelfManagedBusinessCount >= 1 && (prof.Stress >= 48 || prof.BWHeadroom < 18)) || prof.Stress >= 52 || prof.BWHeadroom < 14)))
		canAffordFull := (priceUSD == 0 || (prof.LiquidCashUSD-priceUSD >= maxAmount(prof.ReserveTargetUSD, 100_000))) && !bizBlocked
		fullRaw, _ := MarshalPayload(OpportunityPayload{OpportunityID: opp.ID, ChoiceID: "full"})
		fullEnv := kernel.CommandEnvelope{Type: CmdAcceptOpportunity, Payload: fullRaw}
		if canAffordFull && e.Preview("en", fullEnv).Valid {
			fullCand := oppOutcomeBase
			fullCand.ID = "full"
			fullCand.Label = kernel.NewTextRef("modern.autopilot.action.opp_full", map[string]kernel.ParamValue{"Title": kernel.RefParam(opp.Title)})
			if opp.Kind == "discount_property" || cat == modern.OppCatBusiness {
				fullCand.IsInflationHedge = true
			}
			cands = append(cands, modern.ScoreCandidate(prof, fullCand))
		}

		// Option D: accept light.
		lightPriceUSD := priceUSD / 2
		canAffordLight := (lightPriceUSD == 0 || (prof.LiquidCashUSD-lightPriceUSD >= maxAmount(prof.ReserveTargetUSD, 100_000))) && !bizBlocked
		lightRaw, _ := MarshalPayload(OpportunityPayload{OpportunityID: opp.ID, ChoiceID: "light"})
		lightEnv := kernel.CommandEnvelope{Type: CmdAcceptOpportunity, Payload: lightRaw}
		if canAffordLight && e.Preview("en", lightEnv).Valid {
			lightCand := oppOutcomeBase
			lightCand.ID = "light"
			lightCand.Label = kernel.NewTextRef("modern.autopilot.action.opp_light", map[string]kernel.ParamValue{"Title": kernel.RefParam(opp.Title)})
			lightCand.Outcome.CashCostUSD = lightPriceUSD
			lightCand.Outcome.NetWorthDeltaUSD *= 0.55
			lightCand.Outcome.MonthlyIncomeDelta *= 0.55
			lightCand.Outcome.EducationDelta *= 0.60
			lightCand.Outcome.CareerLiftScore *= 0.60
			lightCand.Outcome.StressDelta *= 0.60
			lightCand.Outcome.RiskExposure *= 0.60
			cands = append(cands, modern.ScoreCandidate(prof, lightCand))
		}

		// Option E: pin if high utility but just short on cash for <= 2 ticks.
		if !opp.Pinned && ws.Clock.Tick+2 <= opp.ExpiresAt && !canAffordFull && priceUSD > 0 {
			fullScored := modern.ScoreCandidate(prof, oppOutcomeBase)
			maxReachCash := prof.LiquidCashUSD + prof.MonthlySalaryUSD*2
			if fullScored.Score >= 0.85 && maxReachCash >= priceUSD+prof.ReserveTargetUSD {
				pinRaw, _ := MarshalPayload(OpportunityPayload{OpportunityID: opp.ID})
				pinEnv := kernel.CommandEnvelope{Type: CmdPinOpportunity, Payload: pinRaw}
				if e.Preview("en", pinEnv).Valid {
					cands = append(cands, modern.ScoreCandidate(prof, modern.DecisionCandidate{
						ID:    "pin",
						Label: kernel.NewTextRef("modern.autopilot.action.opp_pin", map[string]kernel.ParamValue{"Title": kernel.RefParam(opp.Title)}),
						Outcome: modern.OutcomeVector{
							CareerLiftScore: oppOutcomeBase.Outcome.CareerLiftScore * 0.4,
							EducationDelta:  oppOutcomeBase.Outcome.EducationDelta * 0.4,
						},
					}))
				}
			}
		}

		tag := fmt.Sprintf("autopilot:opp:%d", idx)
		rng := kernel.SplitRNG(ws.Seed, tag, actor.ID, ws.Clock.Tick)
		picked, okPick := modern.SelectSoftmax(rng, cands, prof.Tau)
		if !okPick || picked.Candidate.ID == "defer" {
			continue
		}

		// Pre-commit InternationalRelocation guardrail on foreign expat_posting.
		if opp.Kind == "expat_posting" && (picked.Candidate.ID == "full" || picked.Candidate.ID == "light") &&
			pc.Autopilot.Milestones.InternationalRelocation && !e.isMilestoneInCooldown(pc, "modern.autopilot.pause.relocation", 2) {
			e.triggerAutopilotPause(actor, &pc, "modern.autopilot.pause.relocation", "")
			return true, "modern.autopilot.pause.relocation"
		}

		var chosenEnv kernel.CommandEnvelope
		switch picked.Candidate.ID {
		case "full":
			chosenEnv = fullEnv
		case "light":
			chosenEnv = lightEnv
		case "pin":
			pinRaw, _ := MarshalPayload(OpportunityPayload{OpportunityID: opp.ID})
			chosenEnv = kernel.CommandEnvelope{Type: CmdPinOpportunity, Payload: pinRaw}
		case "pass":
			chosenEnv = passEnv
		default:
			continue
		}
		applyScoredEnvelope(e, actor.ID, chosenEnv, picked.Candidate.Label, picked, chronCount)
		// Refresh pc copy in case opportunity mutated state.
		if aNow := ws.Entities.Get(actor.ID); aNow != nil {
			pc, _, _ = kernel.GetComponent[modern.PersonComponent](aNow, e.Components, modern.CompPerson)
		}
	}
	return false, ""
}

func (e *Engine) estimateOpportunityOutcome(prof modern.CharacterProfile, pc modern.PersonComponent, cc modern.CountryComponent, opp kernel.Opportunity, cat string, priceUSD kernel.Amount) modern.DecisionCandidate {
	cand := modern.DecisionCandidate{
		Outcome: modern.OutcomeVector{
			CashCostUSD: priceUSD,
		},
	}
	switch cat {
	case modern.OppCatCareer:
		lift := 1.4
		fit := 0.65
		if opp.Kind == "expat_posting" && pc.Autopilot.Preset == modern.AutopilotPresetAmbitious {
			lift += 0.6
		}
		if opp.Kind == "business_trip" {
			lift = 1.6
		}
		if prof.Employed && prof.TenureMonths < 6 {
			lift -= 1.0 // Respect switch hurdle early in tenure
		}
		if !prof.Employed {
			lift += 1.0
		}
		cand.Outcome.CareerLiftScore = lift
		cand.Outcome.TrackFit = fit
		cand.Outcome.MonthlyIncomeDelta = float64(prof.MedianWageUSD) * 0.35
		cand.Outcome.StressDelta = 3
	case modern.OppCatUniversity:
		eduVal := 7.0
		if opp.Kind == "uni_scholarship" && pc.EnrolledDegree != "" {
			eduVal = 0
		}
		cand.Outcome.EducationDelta = eduVal
		cand.Outcome.CareerLiftScore = 0.5
		cand.Outcome.StressDelta = 2
	case modern.OppCatBusiness:
		risk := 2.4
		bwCost := 16
		if opp.Kind == "discount_property" {
			risk = 0.8
			bwCost = 4
			cand.Outcome.NetWorthDeltaUSD = float64(priceUSD) * 0.25
		} else {
			cand.Outcome.MonthlyIncomeDelta = float64(prof.MedianWageUSD) * 0.55
			cand.Outcome.NetWorthDeltaUSD = float64(priceUSD) * 0.30
		}
		cand.Outcome.RiskExposure = risk
		cand.Outcome.StressDelta = 5
		cand.Outcome.BandwidthDelta = bwCost
		cand.Outcome.AffinityTraits = []string{"ambitious", "risk_taker"}
		cand.Outcome.ConflictTraits = []string{"cautious"}
	default: // OppCatLife
		cand.Outcome.SocialDelta = 6
		cand.Outcome.StressDelta = -2
		cand.Outcome.HealthDelta = 2
	}
	_ = cc
	return cand
}

// Surface 3: Optimize monthly FocusMode and quarterly/shock LifestyleTier.
func (e *Engine) optimizeFocusAndLifestyle(chronCount *int) {
	ws := e.State
	prof, actor, pc, _, _, ok := e.buildAutopilotProfile()
	if !ok {
		return
	}

	// 1. FocusMode optimization across all 5 kernel modes.
	curFocusBW := focusModeBW(prof.AgeYears, ws.Focus)
	baseProf := prof
	baseProf.BandwidthUsed = max(0, prof.BandwidthUsed-curFocusBW)
	baseProf.BWHeadroom = baseProf.BandwidthCap - baseProf.BandwidthUsed

	focusModes := []kernel.FocusMode{
		kernel.FocusRecover,
		kernel.FocusGrindCareer,
		kernel.FocusUpskill,
		kernel.FocusNetwork,
		kernel.FocusScoutDeals,
	}
	// PT-53: Infants/toddlers (age < 6) never pick adult "Work Hard" / "Study & Learn" focuses;
	// children/teens (age < 18) never pick "Work Hard" or "Scout Deals".
	switch {
	case prof.AgeYears < 6:
		focusModes = []kernel.FocusMode{kernel.FocusRecover}
	case prof.AgeYears < 14:
		focusModes = []kernel.FocusMode{kernel.FocusRecover, kernel.FocusUpskill, kernel.FocusNetwork}
	case prof.AgeYears < 18:
		focusModes = []kernel.FocusMode{kernel.FocusRecover, kernel.FocusUpskill, kernel.FocusNetwork}
	}
	focusCands := make([]modern.ScoredCandidate, 0, len(focusModes))
	for _, fm := range focusModes {
		c := modern.DecisionCandidate{
			ID: string(fm),
			Label: kernel.NewTextRef("modern.autopilot.action.focus", map[string]kernel.ParamValue{
				"Focus": kernel.RefParam(kernel.NewTextRef("core.focus."+string(fm), nil)),
			}),
		}
		if ws.Focus == fm {
			c.Hysteresis = 0.45
		}
		if fm != kernel.FocusRecover {
			guardStress := prof.BurnoutGuardStress
			if prof.Preset == modern.AutopilotPresetCautious || prof.Preset == modern.AutopilotPresetBalanced || prof.Preset == modern.AutopilotPresetPersonality {
				guardStress -= 6.0
			}
			modeBW := focusModeBW(prof.AgeYears, fm)
			nextBW := baseProf.BandwidthUsed + modeBW
			switch prof.Preset {
			case modern.AutopilotPresetCautious, modern.AutopilotPresetPersonality:
				if prof.Stress >= guardStress || pc.StrainLevel >= 1 || prof.ChronicBurnout ||
					nextBW > prof.BWCapEffective || (pc.StrainLevel >= 1 && nextBW > prof.BandwidthCap-4) {
					continue
				}
			case modern.AutopilotPresetBalanced:
				if prof.Stress >= guardStress || pc.StrainLevel >= 1 || prof.ChronicBurnout ||
					nextBW > prof.BWCapEffective-6 {
					continue
				}
			default: // Ambitious, Underworld
				if nextBW > prof.BandwidthCap+4 || ((pc.StrainLevel >= 2 || prof.ChronicBurnout) && nextBW > prof.BandwidthCap) ||
					(prof.Preset == modern.AutopilotPresetAmbitious && ((prof.Health < 62 && prof.AgeYears < 70) || (prof.ChronicBurnout && prof.Stress >= 66) || prof.Stress >= 74)) {
					continue
				}
			}
		}
		switch fm {
		case kernel.FocusRecover:
			guardStress := prof.BurnoutGuardStress
			if prof.Preset == modern.AutopilotPresetCautious || prof.Preset == modern.AutopilotPresetBalanced || prof.Preset == modern.AutopilotPresetPersonality {
				guardStress -= 6.0
			}
			relief := 8.0
			hp := 3.0
			if (prof.Health < 45 && prof.AgeYears < 70) || (prof.ChronicBurnout && prof.Stress >= 75) {
				relief = 24.0
				hp = 12.0
				c.IsEssential = true
			} else if prof.Stress >= guardStress || prof.ChronicBurnout || prof.BandwidthUsed > prof.BWCapEffective {
				relief = 18.0
				hp = 6.0
				c.IsEssential = true
			} else if prof.Stress < 35 && prof.Health >= 55 && !prof.ChronicBurnout && prof.BandwidthUsed <= prof.BandwidthCap {
				relief = 3.0
				hp = 0.8
			}
			careerCost := -0.4
			if prof.Employed && prof.Performance < 55 {
				careerCost = -0.8
			}
			c.Outcome = modern.OutcomeVector{StressDelta: -relief, HealthDelta: hp, CareerLiftScore: careerCost}
		case kernel.FocusGrindCareer:
			if prof.ChronicBurnout && prof.Health < 42 {
				continue
			}
			// Cautious characters already performing safely at mid-career (Rung >= 3) protect work-life balance instead of grinding for C-suite.
			if prof.Preset == modern.AutopilotPresetCautious && prof.Employed && prof.CurrentRung >= 3 && prof.Performance >= 65 {
				continue
			}
			if prof.Employed && !prof.Retired {
				lift := 1.4
				if prof.Performance < 75 && prof.Stress < prof.BurnoutGuardStress {
					lift = 2.0
				}
				c.Outcome = modern.OutcomeVector{
					CareerLiftScore:    lift,
					MonthlyIncomeDelta: float64(prof.MonthlySalaryUSD) * 0.08,
					StressDelta:        4.0,
					TrackFit:           0.8,
				}
			} else if !prof.Retired && prof.AgeYears >= 18 {
				c.Outcome = modern.OutcomeVector{CareerLiftScore: 0.6, StressDelta: 3.0}
			} else {
				c.Outcome = modern.OutcomeVector{CareerLiftScore: -0.5, StressDelta: 3.0}
			}
		case kernel.FocusUpskill:
			eduDelta := 5.0
			if prof.AgeYears < 18 || prof.EnrolledDegree != "" || prof.Education < 55 {
				eduDelta = 9.5
			} else if prof.Retired || prof.AgeYears >= 65 {
				eduDelta = 7.5
			}
			c.Outcome = modern.OutcomeVector{EducationDelta: eduDelta, StressDelta: 2.0, AffinityTraits: []string{"curious", "scholar"}}
		case kernel.FocusNetwork:
			socDelta := 6.0
			if (!prof.Employed && prof.AgeYears >= 18) || prof.ContactCount < 4 || prof.Retired || prof.AgeYears >= 65 {
				socDelta = 11.0
			}
			c.Outcome = modern.OutcomeVector{SocialDelta: socDelta, CareerLiftScore: 0.5, AffinityTraits: []string{"gregarious", "charming"}}
		case kernel.FocusScoutDeals:
			if prof.AgeYears >= 18 && prof.ExcessLiquidityUSD >= 1_500_000 {
				c.Outcome = modern.OutcomeVector{
					NetWorthDeltaUSD:   float64(prof.ExcessLiquidityUSD) * 0.12,
					MonthlyIncomeDelta: float64(prof.MedianWageUSD) * 0.12,
					RiskExposure:       0.6,
					AffinityTraits:     []string{"ambitious", "investor"},
				}
			} else {
				c.Outcome = modern.OutcomeVector{NetWorthDeltaUSD: -10_000, RiskExposure: 0.9}
			}
		}
		c.Outcome.BandwidthDelta = focusModeBW(prof.AgeYears, fm)
		focusCands = append(focusCands, modern.ScoreCandidate(baseProf, c))
	}
	rngF := kernel.SplitRNG(ws.Seed, "autopilot:focus", actor.ID, ws.Clock.Tick)
	if winF, okF := modern.SelectSoftmax(rngF, focusCands, prof.Tau); okF && kernel.FocusMode(winF.Candidate.ID) != ws.Focus {
		raw, _ := MarshalPayload(SetFocusPayload{Focus: kernel.FocusMode(winF.Candidate.ID)})
		env := kernel.CommandEnvelope{Type: CmdSetFocus, Payload: raw}
		applyScoredEnvelope(e, actor.ID, env, winF.Candidate.Label, winF, chronCount)
	}

	// 2. LifestyleTier optimization (Adults Age >= 18; quarterly OR immediate acute runway downgrade).
	if prof.AgeYears < 18 {
		return
	}
	isQuarterly := ws.Clock.Tick%3 == 0
	acuteShock := prof.RunwayMonths < 2.5 || prof.ArrearsUSD > 0
	if !isQuarterly && !acuteShock {
		return
	}

	tiers := []string{
		modern.LifestyleFrugal,
		modern.LifestyleModest,
		modern.LifestyleComfortable,
		modern.LifestyleLuxury,
		modern.LifestyleUltra,
	}
	curIdx := slices.Index(tiers, pc.LifestyleTier)
	if curIdx < 0 {
		curIdx = 1
	}

	curLifeBW := lifestyleTierBW(pc.LifestyleTier)
	baseLifeProf := prof
	baseLifeProf.BandwidthUsed = max(0, prof.BandwidthUsed-curLifeBW)
	baseLifeProf.BWHeadroom = baseLifeProf.BandwidthCap - baseLifeProf.BandwidthUsed

	lifeCands := make([]modern.ScoredCandidate, 0, len(tiers))
	for i, tier := range tiers {
		isUpgrade := i > curIdx
		if isUpgrade && (ws.Clock.Tick-pc.Autopilot.LastLifestyleSwitchTick < 3 || acuteShock) {
			continue
		}
		c := modern.DecisionCandidate{
			ID: tier,
			Label: kernel.NewTextRef("modern.autopilot.action.lifestyle", map[string]kernel.ParamValue{
				"Tier": kernel.RefParam(kernel.NewTextRef("modern.lifestyle."+tier, nil)),
			}),
		}
		if pc.LifestyleTier == tier {
			c.Hysteresis = 0.60
		}
		surplusUSD := float64(prof.MonthlySalaryUSD - prof.MonthlyOutflowUSD)
		switch tier {
		case modern.LifestyleFrugal:
			save := float64(prof.MedianWageUSD) * 0.30
			if acuteShock || (prof.Preset == modern.AutopilotPresetCautious && prof.RunwayMonths < 3.0) {
				save += float64(prof.MedianWageUSD) * 0.85
				c.IsEssential = true
			}
			c.Outcome = modern.OutcomeVector{MonthlyIncomeDelta: save, StressDelta: 2.5, HealthDelta: -1.0}
		case modern.LifestyleModest:
			if prof.RunwayMonths < 2.5 || prof.ArrearsUSD > 0 {
				c.Outcome = modern.OutcomeVector{MonthlyIncomeDelta: -float64(prof.MedianWageUSD) * 0.3, RiskExposure: 1.5}
			} else {
				c.Outcome = modern.OutcomeVector{StressDelta: -2.0, HealthDelta: 1.5, SocialDelta: 1.0}
			}
		case modern.LifestyleComfortable:
			if prof.RunwayMonths < 9.0 || prof.ArrearsUSD > 0 || surplusUSD <= float64(prof.MedianWageUSD)*0.30 {
				c.Outcome = modern.OutcomeVector{MonthlyIncomeDelta: -float64(prof.MedianWageUSD) * 0.8, RiskExposure: 2.2}
			} else {
				c.Outcome = modern.OutcomeVector{MonthlyIncomeDelta: -float64(prof.MedianWageUSD) * 0.25, StressDelta: -6.0, HealthDelta: 3.5, SocialDelta: 4.0}
			}
		case modern.LifestyleLuxury:
			if prof.NetWorthUSD < 500_000_000 || prof.RunwayMonths < 18.0 || prof.Preset == modern.AutopilotPresetCautious {
				c.Outcome = modern.OutcomeVector{MonthlyIncomeDelta: -float64(prof.MedianWageUSD) * 2.5, RiskExposure: 3.5}
			} else {
				c.Outcome = modern.OutcomeVector{MonthlyIncomeDelta: -float64(prof.MedianWageUSD) * 0.8, StressDelta: -9.0, HealthDelta: 1.5, SocialDelta: 9.0}
			}
		case modern.LifestyleUltra:
			if prof.NetWorthUSD < 1_500_000_000 || prof.RunwayMonths < 30.0 || prof.Preset == modern.AutopilotPresetCautious {
				c.Outcome = modern.OutcomeVector{MonthlyIncomeDelta: -float64(prof.MedianWageUSD) * 6.0, RiskExposure: 6.0}
			} else {
				c.Outcome = modern.OutcomeVector{MonthlyIncomeDelta: -float64(prof.MedianWageUSD) * 2.0, StressDelta: -12.0, HealthDelta: 2.0, SocialDelta: 14.0}
			}
		}
		c.Outcome.BandwidthDelta = lifestyleTierBW(tier)
		lifeCands = append(lifeCands, modern.ScoreCandidate(baseLifeProf, c))
	}

	rngL := kernel.SplitRNG(ws.Seed, "autopilot:lifestyle", actor.ID, ws.Clock.Tick)
	if winL, okL := modern.SelectSoftmax(rngL, lifeCands, prof.Tau); okL && winL.Candidate.ID != pc.LifestyleTier {
		raw, _ := MarshalPayload(SetLifestylePayload{Tier: winL.Candidate.ID})
		env := kernel.CommandEnvelope{Type: CmdSetLifestyle, Payload: raw}
		if applyScoredEnvelope(e, actor.ID, env, winL.Candidate.Label, winL, chronCount) {
			if aNow := ws.Entities.Get(actor.ID); aNow != nil {
				if pNow, okP, _ := kernel.GetComponent[modern.PersonComponent](aNow, e.Components, modern.CompPerson); okP {
					pNow.Autopilot.LastLifestyleSwitchTick = ws.Clock.Tick
					_ = kernel.SetComponent(aNow, e.Components, modern.CompPerson, pNow)
				}
			}
		}
	}
}

// Surface 4: Proactive Life & Portfolio Commands (max <= 2 executed commands/tick).
func (e *Engine) executeAutopilotProactive(maxCmds int, chronCount *int) (bool, string) {
	ws := e.State
	if maxCmds <= 0 {
		maxCmds = 2
	}
	prof, actor, pc, _, cc, ok := e.buildAutopilotProfile()
	if !ok {
		return false, ""
	}
	// Teens 14-17 in extreme poverty may take teen part-time shift or stay in school; youth 8-17 may engage hobbies; adult suite starts at Age 18.
	if prof.AgeYears < 18 {
		if prof.AgeYears >= 6 && pc.ChildhoodActivity == "" {
			e.runAutopilotChildhoodActivity(prof, &pc, actor, chronCount)
		}
		if prof.AgeYears >= 14 && pc.FamilyWealthClass == modern.FamilyClassExtremePoverty && pc.ActiveSideHustle == "" && prof.RunwayMonths < 2.0 {
			raw, _ := MarshalPayload(ToggleSideHustlePayload{HustleID: modern.SideHustleTeenPartTime})
			env := kernel.CommandEnvelope{Type: CmdToggleSideHustle, Payload: raw}
			if applyScoredEnvelope(e, actor.ID, env, kernel.NewTextRef("modern.hustle."+modern.SideHustleTeenPartTime, nil),
				modern.ScoreCandidate(prof, modern.DecisionCandidate{ID: "teen_work", Outcome: modern.OutcomeVector{NetWorthDeltaUSD: 20_000}}), chronCount) {
				return false, ""
			}
		}
		e.runAutopilotHobbyHook(prof, &pc, actor, chronCount)
		return false, ""
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		e.manageIncarceratedAutopilotRoutine(prof, actor, pc, chronCount)
		return false, ""
	}

	executed := 0
	if e.shedOverloadedAutopilotHobbies(prof, actor, chronCount) {
		executed++
		if aNow := ws.Entities.Get(actor.ID); aNow != nil {
			if pNow, okP, _ := kernel.GetComponent[modern.PersonComponent](aNow, e.Components, modern.CompPerson); okP {
				pc = pNow
			}
		}
		if refProf, _, _, _, _, okRef := e.buildAutopilotProfile(); okRef {
			prof = refProf
		}
	}
	if executed < maxCmds && pc.ActiveSideHustle != "" &&
		(pc.BandwidthUsed > pc.BandwidthCap-2 || pc.StrainLevel >= 1 || prof.ChronicBurnout) &&
		prof.RunwayMonths >= 1.5 {
		rawStop, _ := MarshalPayload(ToggleSideHustlePayload{HustleID: ""})
		envStop := kernel.CommandEnvelope{Type: CmdToggleSideHustle, Payload: rawStop}
		if e.Preview("en", envStop).Valid {
			refStop := kernel.NewTextRef("modern.hustle."+pc.ActiveSideHustle, nil)
			scStop := modern.ScoreCandidate(prof, modern.DecisionCandidate{
				ID: "shed_hustle", Label: refStop, IsEssential: true,
				Outcome: modern.OutcomeVector{StressDelta: -6, BandwidthDelta: -14},
			})
			if applyScoredEnvelope(e, actor.ID, envStop, refStop, scStop, chronCount) {
				executed++
				if aNow := ws.Entities.Get(actor.ID); aNow != nil {
					if pNow, okP, _ := kernel.GetComponent[modern.PersonComponent](aNow, e.Components, modern.CompPerson); okP {
						pc = pNow
					}
				}
				if refProf, _, _, _, _, okRef := e.buildAutopilotProfile(); okRef {
					prof = refProf
				}
			}
		}
	}
	if executed < maxCmds && e.manageAutopilotChildCare(prof, &pc, actor, chronCount) {
		executed++
		if aNow := ws.Entities.Get(actor.ID); aNow != nil {
			if pNow, okP, _ := kernel.GetComponent[modern.PersonComponent](aNow, e.Components, modern.CompPerson); okP {
				pc = pNow
			}
		}
		if refProf, _, _, _, _, okRef := e.buildAutopilotProfile(); okRef {
			prof = refProf
		}
	}
	vacAllowed := (prof.Stress >= 58 && prof.RunwayMonths >= 1.2 &&
		(prof.Preset == modern.AutopilotPresetPersonality || prof.Preset == modern.AutopilotPresetCautious || prof.Preset == modern.AutopilotPresetBalanced)) ||
		(prof.Stress >= 70 && prof.RunwayMonths >= 1.5 && prof.Preset == modern.AutopilotPresetAmbitious)
	if executed < maxCmds && vacAllowed {
		rawVac, _ := MarshalPayload(VacationPayload{Mode: "domestic"})
		envVac := kernel.CommandEnvelope{Type: CmdTakeVacation, Payload: rawVac}
		if e.Preview("en", envVac).Valid {
			refVac := kernel.NewTextRef("ui.cmd.take_vacation", nil)
			scVac := modern.ScoreCandidate(prof, modern.DecisionCandidate{
				ID:          "take_vacation",
				Label:       refVac,
				IsEssential: true,
				Outcome:     modern.OutcomeVector{StressDelta: -14, HealthDelta: 3},
			})
			if applyScoredEnvelope(e, actor.ID, envVac, refVac, scVac, chronCount) {
				executed++
				if aNow := ws.Entities.Get(actor.ID); aNow != nil {
					if pNow, okP, _ := kernel.GetComponent[modern.PersonComponent](aNow, e.Components, modern.CompPerson); okP {
						pc = pNow
					}
				}
				if refProf, _, _, _, _, okRef := e.buildAutopilotProfile(); okRef {
					prof = refProf
				}
			}
		}
	}
	tryExec := func(slot string, cands []modern.ScoredCandidate, envForID func(id string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool {
		if executed >= maxCmds || len(cands) == 0 || len(ws.PendingInterrupts) > 0 {
			return false
		}
		rng := kernel.SplitRNG(ws.Seed, slot, actor.ID, ws.Clock.Tick)
		picked, okPick := modern.SelectSoftmax(rng, cands, prof.Tau)
		if !okPick || picked.Candidate.ID == "hold" {
			return false
		}
		env, actionRef, okEnv := envForID(picked.Candidate.ID)
		if !okEnv {
			return false
		}
		if applyScoredEnvelope(e, actor.ID, env, actionRef, picked, chronCount) {
			executed++
			return true
		}
		return false
	}

	// --- Slot A: Career & Business (gated by DomainCareer, boosted by BucketList goals) ---
	if pc.Autopilot.IsDomainCareerEnabled() {
		if e.runProactiveCareerBusiness(prof, &pc, &executed, maxCmds, chronCount, tryExec) {
			return true, "modern.autopilot.pause.relocation"
		}
		if executed >= maxCmds || len(ws.PendingInterrupts) > 0 {
			return false, ""
		}

		// --- Slot B: Education, Credentials, Gear & Child School ---
		e.runProactiveEducationAndGear(prof, &pc, cc, &executed, maxCmds, chronCount, tryExec)
		if executed >= maxCmds || len(ws.PendingInterrupts) > 0 {
			return false, ""
		}
	}

	// --- Slot C: Legal Defense, Liquidity Rescue, Mortgage & Surplus Investing (gated by DomainFinance) ---
	if pc.Autopilot.IsDomainFinanceEnabled() {
		e.runProactiveFinanceAndLegal(prof, &pc, cc, &executed, maxCmds, chronCount, tryExec)
		if executed >= maxCmds || len(ws.PendingInterrupts) > 0 {
			return false, ""
		}
	}

	// --- Slot D: Romance, Social, Family, Campaign & Health (each sub-domain independently gated) ---
	if paused, rKey := e.runProactiveSocialAndFamily(prof, &pc, &executed, maxCmds, chronCount, tryExec); paused {
		return true, rKey
	}

	return false, ""
}

func (e *Engine) runProactiveCareerBusiness(
	prof modern.CharacterProfile,
	pc *modern.PersonComponent,
	executed *int,
	maxCmds int,
	chronCount *int,
	tryExec func(string, []modern.ScoredCandidate, func(string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool,
) bool {
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return false
	}

	// 0. Distressed Business Exit & Existing Firm GM Delegation / Levers before adding career load.
	if *executed < maxCmds && pc.ResidenceCityID != 0 {
		bizRows := e.QueryBusinesses("en")
		for _, bz := range bizRows {
			// Exit chronically unprofitable/high-debt venture when draining liquidity.
			if bz.MonthlyRevenue < bz.MonthlyPayroll && bz.DebtPrincipal > 0 && prof.RunwayMonths < 2.0 {
				raw, _ := MarshalPayload(ExitBusinessPayload{BusinessID: bz.BusinessID})
				env := kernel.CommandEnvelope{Type: CmdExitBusiness, Payload: raw}
				if e.Preview("en", env).Valid {
					sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
						ID:      "exit_biz",
						Label:   kernel.NewTextRef("modern.autopilot.action.exit_business", nil),
						Outcome: modern.OutcomeVector{StressDelta: -8, RiskExposure: -1.2},
					})
					if applyScoredEnvelope(e, actor.ID, env, sc.Candidate.Label, sc, chronCount) {
						*executed++
						return false
					}
				}
			}
			bEnt := ws.Entities.Get(bz.BusinessID)
			if bEnt == nil || !bEnt.Alive {
				continue
			}
			fc, hasFC, _ := kernel.GetComponent[modern.FirmComponent](bEnt, e.Components, modern.CompFirm)
			if !hasFC || !fc.PlayerOwned {
				continue
			}
			wantGM := fc.HasGM
			if !fc.HasGM && bz.MonthlyRevenue > bz.MonthlyPayroll &&
				(prof.BandwidthUsed > prof.BWCapEffective || prof.Stress >= prof.BurnoutGuardStress || prof.ChronicBurnout) {
				wantGM = true
			}
			targetHC := scaledTargetHeadcount(prof, fc, prof.ExcessLiquidityUSD, prof.MedianWageUSD)
			if wantGM != fc.HasGM || targetHC != fc.Headcount {
				raw, _ := MarshalPayload(SetBusinessLeversPayload{
					BusinessID:     bz.BusinessID,
					Headcount:      targetHC,
					PricingLever:   fc.PricingLever,
					MarketingLever: fc.MarketingLever,
					ReinvestLever:  fc.ReinvestLever,
					HasGM:          wantGM,
				})
				env := kernel.CommandEnvelope{Type: CmdSetBusinessLevers, Payload: raw}
				if e.Preview("en", env).Valid {
					outVec := modern.OutcomeVector{
						MonthlyIncomeDelta: float64(prof.MedianWageUSD) * 0.15,
						RiskExposure:       0.4,
					}
					if wantGM && !fc.HasGM {
						outVec = modern.OutcomeVector{
							StressDelta:    -6,
							BandwidthDelta: -12,
							RiskExposure:   -0.6,
						}
					}
					sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
						ID:      "tune_biz",
						Label:   kernel.NewTextRef("modern.autopilot.action.tune_business", nil),
						Outcome: outVec,
					})
					if applyScoredEnvelope(e, actor.ID, env, sc.Candidate.Label, sc, chronCount) {
						*executed++
						return false
					}
				}
			}
		}
	}

	needJobSearch := !prof.Employed && !prof.Retired && pc.EnrolledDegree == "" && !pc.JobSearchActive && !pc.NotSeekingJob && pc.BandwidthUsed <= prof.BWCapEffective
	needJobApply := !prof.Retired && pc.ActiveInterview == nil && (ws.Clock.Tick-pc.Autopilot.LastJobApplyTick >= 3) &&
		(pc.EnrolledDegree == "" || prof.RunwayMonths < 2.0) &&
		(!prof.Employed || prof.TenureMonths >= 6 || prof.EmployerDistress >= 2 || prof.ChronicBurnout || prof.AgeYears >= 65)

	var ch CharacterView
	if needJobSearch || needJobApply {
		ch = e.QueryCharacter("en")
	}

	// 1. Activate Job Search when unemployed, not studying full-time, and not retired.
	if needJobSearch {
		bestTrack := ""
		if len(ch.CandidateTracks) > 1 {
			bestTrack = ch.CandidateTracks[1]
		}
		branch := ""
		if prof.AxAmb > 0 || prof.CharismaBias > prof.IntellectBias {
			branch = modern.BranchManagement
		} else if prof.AxCur > 0 || prof.IntellectBias > prof.CharismaBias {
			branch = modern.BranchIC
		}
		raw, _ := MarshalPayload(ToggleJobSearchPayload{
			Active:       true,
			TargetTrack:  bestTrack,
			TargetBranch: branch,
		})
		env := kernel.CommandEnvelope{Type: CmdToggleJobSearch, Payload: raw}
		sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
			ID:      "job_search",
			Label:   kernel.NewTextRef("modern.autopilot.action.job_search", nil),
			Outcome: modern.OutcomeVector{CareerLiftScore: 2.2, StressDelta: 1},
		})
		if applyScoredEnvelope(e, actor.ID, env, sc.Candidate.Label, sc, chronCount) {
			*executed++
			return false
		}
	}

	// 2. Apply to eligible job on board (respecting 3-tick cooldown + 18% raise gate for upgrades).
	if needJobApply && len(ch.Careers) > 0 {
		jobPayloads := make(map[string]kernel.CommandEnvelope)
		jobRefs := make(map[string]kernel.TextRef)
		jobHoldHyst := 0.15
		if prof.Employed {
			jobHoldHyst = 0.65
		}
		jobSearchBW := 0
		if !prof.Employed && pc.JobSearchActive {
			jobSearchBW = 8
		}
		jobFloorBW := max(0, prof.BandwidthUsed-focusModeBW(prof.AgeYears, ws.Focus)-jobSearchBW+focusModeBW(prof.AgeYears, kernel.FocusRecover))
		jobProf := prof
		jobProf.BandwidthUsed = jobFloorBW
		jobProf.BWHeadroom = jobProf.BandwidthCap - jobFloorBW
		jobHold := modern.ScoreCandidate(jobProf, modern.DecisionCandidate{
			ID:         "hold",
			Hysteresis: jobHoldHyst,
			Label:      kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil),
		})
		var jobOpts []modern.ScoredCandidate

		activeCar, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
		curSalUSD := float64(prof.MonthlySalaryUSD)
		curJobBW := 0
		if prof.Employed && hasCar {
			curJobBW = activeCar.BandwidthCost
		}
		bwSafePreset := prof.Preset == modern.AutopilotPresetCautious ||
			prof.Preset == modern.AutopilotPresetBalanced ||
			prof.Preset == modern.AutopilotPresetPersonality
		for _, role := range ch.Careers {
			if role.DegreeBlocked || role.MajorBlocked || role.LicenseBlocked || role.MobilityBlocked {
				continue
			}
			if hasCar && activeCar.EmployerID != 0 && activeCar.CareerDefID == role.DefID {
				continue
			}
			extraBW := role.BandwidthCost - curJobBW
			if !prof.Employed {
				extraBW = role.BandwidthCost
			}
			if !prof.Employed {
				if bwSafePreset && (prof.RunwayMonths >= 3.0 || prof.EnrolledDegree != "") && jobFloorBW+role.BandwidthCost > prof.BandwidthCap {
					continue
				}
			} else if bwSafePreset {
				capLimit := prof.BWCapEffective
				if prof.Preset == modern.AutopilotPresetBalanced {
					capLimit = prof.BWCapEffective - 6
				}
				overloaded := jobFloorBW+extraBW > capLimit ||
					prof.Stress >= prof.BurnoutGuardStress-8 || prof.ChronicBurnout
				if overloaded && role.BandwidthCost >= curJobBW {
					continue
				}
			}
			// Cautious preset values job security & work-life balance over chasing executive R5+ roles once secure.
			if prof.Preset == modern.AutopilotPresetCautious && prof.Employed && prof.CurrentRung >= 3 && role.Rung >= 5 && prof.RunwayMonths >= 6.0 {
				continue
			}
			// Estimate salary lift cleanly from WageMult vs current rung if employed.
			salGainMult := role.WageMult
			if prof.Employed && role.Rung <= prof.CurrentRung && role.Rung > 0 {
				continue
			}
			estNewUSD := float64(prof.MedianWageUSD) * salGainMult
			if prof.Employed && prof.TenureMonths < 6 && prof.EmployerDistress < 2 {
				continue
			}
			minRaiseMult := 1.18
			if prof.Preset == modern.AutopilotPresetAmbitious && role.Rung > prof.CurrentRung {
				minRaiseMult = 1.08
			}
			if prof.Employed && estNewUSD < curSalUSD*minRaiseMult {
				continue
			}

			raw, _ := MarshalPayload(ApplyJobPayload{
				CareerDefID:  role.DefID,
				TargetCityID: pc.ResidenceCityID,
				RemoteTier:   role.RemoteTier,
			})
			env := kernel.CommandEnvelope{Type: CmdApplyJob, Payload: raw}
			prev := e.Preview("en", env)
			if !prev.Valid || (prev.Odds != nil && prev.Odds.FinalOdds < 0.30) {
				continue
			}
			candID := "job:" + role.DefID
			actRef := kernel.NewTextRef("modern.autopilot.action.apply_job", map[string]kernel.ParamValue{
				"Role": kernel.StrParam(role.Name),
			})
			jobPayloads[candID] = env
			jobRefs[candID] = actRef
			lift := 1.6 + float64(role.Rung)*0.35 + BucketListUtilityBoost(*pc, "career")
			if !prof.Employed {
				lift += 1.5
			}
			jobOpts = append(jobOpts, modern.ScoreCandidate(jobProf, modern.DecisionCandidate{
				ID:    candID,
				Label: actRef,
				Outcome: modern.OutcomeVector{
					CareerLiftScore:    lift,
					MonthlyIncomeDelta: math.Max(0, estNewUSD-curSalUSD),
					BandwidthDelta:     extraBW,
					TrackFit:           0.85,
				},
			}))
		}
		if len(jobOpts) > 0 {
			if tryExec("autopilot:pro:career", topTwoWithHold(jobHold, jobOpts), func(id string) (kernel.CommandEnvelope, kernel.TextRef, bool) {
				env, ok := jobPayloads[id]
				return env, jobRefs[id], ok
			}) {
				if aNow := ws.Entities.Get(actor.ID); aNow != nil {
					if pNow, okP, _ := kernel.GetComponent[modern.PersonComponent](aNow, e.Components, modern.CompPerson); okP {
						pNow.Autopilot.LastJobApplyTick = ws.Clock.Tick
						_ = kernel.SetComponent(aNow, e.Components, modern.CompPerson, pNow)
						*pc = pNow
					}
				}
				return false
			}
		}
	}

	if *executed >= maxCmds {
		return false
	}

	// 3. Anti-churn Voluntary Resign ONLY after 36+ ticks post-hire AND severe Stress >= 82 & ChronicBurnout with >= 10m runway.
	if prof.Employed && prof.ChronicBurnout && prof.Stress >= 82.0 && prof.RunwayMonths >= 10.0 && (ws.Clock.Tick-pc.Autopilot.LastHireTick >= 36) {
		raw, _ := MarshalPayload(struct{}{})
		env := kernel.CommandEnvelope{Type: CmdResignJob, Payload: raw}
		if e.Preview("en", env).Valid {
			cands := []modern.ScoredCandidate{
				modern.ScoreCandidate(prof, modern.DecisionCandidate{ID: "hold", Hysteresis: 1.20, Label: kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil)}),
				modern.ScoreCandidate(prof, modern.DecisionCandidate{
					ID:                "resign",
					IsSpeculativeQuit: true,
					Label:             kernel.NewTextRef("modern.autopilot.action.resign_job", nil),
					Outcome: modern.OutcomeVector{
						StressDelta:        -16.0,
						HealthDelta:        6.0,
						MonthlyIncomeDelta: -float64(prof.MonthlySalaryUSD),
						BandwidthDelta:     -40,
					},
				}),
			}
			if tryExec("autopilot:pro:resign", cands, func(id string) (kernel.CommandEnvelope, kernel.TextRef, bool) {
				return env, kernel.NewTextRef("modern.autopilot.action.resign_job", nil), id == "resign"
			}) {
				return false
			}
		}
	}

	// 4. Retirement at country statutory age (or 65+) when pension, net worth, or runway comfortably covers lifestyle.
	statRetAge := 65
	var projPenUSD kernel.Amount
	if pc.ResidenceCountryID != 0 {
		if rEnt := ws.Entities.Get(pc.ResidenceCountryID); rEnt != nil {
			if rCC, hasCC, _ := kernel.GetComponent[modern.CountryComponent](rEnt, e.Components, modern.CompCountry); hasCC {
				if rCC.StatRetireAge > 0 {
					statRetAge = rCC.StatRetireAge
				}
				_, _, _, projPenLocal := modern.EstimateMonthlyStatePensionBreakdown(ws, e.Components, actor.ID, *pc, pc.AgeYears)
				projPenUSD = modern.ConvertCurrencyFX(ws, projPenLocal, rCC.Currency, kernel.ReserveCurrency)
			}
		}
	}
	pensionCovers := prof.MonthlyOutflowUSD > 0 && projPenUSD >= (prof.MonthlyOutflowUSD*85)/100
	if !prof.Retired && prof.AgeYears >= statRetAge && (pensionCovers || prof.NetWorthUSD >= prof.MonthlyOutflowUSD*120 || prof.RunwayMonths >= 24.0) && prof.Preset != modern.AutopilotPresetAmbitious {
		env := kernel.CommandEnvelope{Type: CmdRetire}
		if e.Preview("en", env).Valid {
			cands := []modern.ScoredCandidate{
				modern.ScoreCandidate(prof, modern.DecisionCandidate{ID: "hold", Hysteresis: 0.35, Label: kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil)}),
				modern.ScoreCandidate(prof, modern.DecisionCandidate{
					ID:    "retire",
					Label: kernel.NewTextRef("modern.autopilot.action.retire", nil),
					Outcome: modern.OutcomeVector{
						StressDelta: -10.0,
						HealthDelta: 4.0,
					},
				}),
			}
			if tryExec("autopilot:pro:retire", cands, func(id string) (kernel.CommandEnvelope, kernel.TextRef, bool) {
				return env, kernel.NewTextRef("modern.autopilot.action.retire", nil), id == "retire"
			}) {
				return false
			}
		}
	}

	// 5. Business Launch (only when excess liquidity >= SeedCapital threshold & selfManaged < 2).
	if *executed < maxCmds && pc.ResidenceCityID != 0 {
		bizRows := e.QueryBusinesses("en")
		// Consider launching a venture semi-annually with preset-differentiated capital, BW, and trait gates.
		allowBiz := false
		minExcessNum, minExcessDen := int64(7), int64(5)
		holdBizHyst := 0.65
		ownedCount := len(bizRows)
		switch prof.Preset {
		case modern.AutopilotPresetCautious:
			allowBiz = false
		case modern.AutopilotPresetAmbitious:
			allowBiz = ownedCount < 2 && prof.Stress < 60 && prof.BWHeadroom >= 12
			minExcessNum, minExcessDen = 6, 5
			holdBizHyst = 0.45
		case modern.AutopilotPresetBalanced:
			allowBiz = (prof.AxAmb > 0 || prof.AxRisk >= 0) && ownedCount == 0 && prof.Stress < 52 && prof.BWHeadroom >= 14
			minExcessNum, minExcessDen = 3, 2
			holdBizHyst = 0.75
		default: // AutopilotPresetPersonality / AutopilotPresetUnderworld
			allowBiz = ((prof.AxAmb > 0 || prof.AxRisk > 0) || prof.Preset == modern.AutopilotPresetUnderworld) &&
				ownedCount < 2 && prof.Stress < 56 && prof.BWHeadroom >= 14
			minExcessNum, minExcessDen = 7, 5
			holdBizHyst = 0.65
		}
		// PT-53: Prevent unrealistic early-adult business-equity wealth spikes (age 18-22 living at home).
		minBizAge := 24
		if prof.Preset == modern.AutopilotPresetAmbitious || prof.Preset == modern.AutopilotPresetUnderworld {
			minBizAge = 21
		}
		if ws.Clock.Tick%6 == 0 && allowBiz && prof.AgeYears >= minBizAge {
			var medLocal kernel.Amount = 500_000
			ccy := kernel.ReserveCurrency
			if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
				if ci, hasCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity); hasCi && ci.MedianFormalWage > 0 {
					medLocal = ci.MedianFormalWage
				}
			}
			if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
				if cc2, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); hasCC {
					ccy = cc2.Currency
					medLocal = modern.ScaledNominalAmount(medLocal, cc2.CPIIndex, ws.RedenomFactor[cc2.Currency])
				}
			}
			seedLocal := medLocal * 2
			seedUSD := modern.ConvertCurrencyFX(ws, seedLocal, ccy, kernel.ReserveCurrency)
			if prof.ExcessLiquidityUSD >= (seedUSD*kernel.Amount(minExcessNum))/kernel.Amount(minExcessDen) {
				sectors := e.Bundle.SectorList()
				bizEnvs := make(map[string]kernel.CommandEnvelope)
				bizRefs := make(map[string]kernel.TextRef)
				holdBiz := modern.ScoreCandidate(prof, modern.DecisionCandidate{
					ID: "hold", Hysteresis: holdBizHyst, Label: kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil),
				})
				hireGM := prof.Employed || prof.SelfManagedBusinessCount >= 1 || prof.BWHeadroom < 28
				bizBW := 16
				if hireGM {
					bizBW = modern.GMManagedBusinessBW(ownedCount + 1)
					if prof.Employed {
						bizBW += 4
					}
				}
				var bizOpts []modern.ScoredCandidate
				for _, sec := range sectors {
					raw, _ := MarshalPayload(StartBusinessPayload{
						CityID:      pc.ResidenceCityID,
						SectorID:    sec.ID,
						SeedCapital: seedLocal,
						HireManager: hireGM,
					})
					env := kernel.CommandEnvelope{Type: CmdStartBusiness, Payload: raw}
					if !e.Preview("en", env).Valid {
						continue
					}
					cid := "biz:" + sec.ID
					ref := kernel.NewTextRef("modern.autopilot.action.start_business", map[string]kernel.ParamValue{
						"Sector": kernel.RefParam(kernel.NewTextRef("modern.sector."+sec.ID, nil)),
					})
					bizEnvs[cid] = env
					bizRefs[cid] = ref
					bizOpts = append(bizOpts, modern.ScoreCandidate(prof, modern.DecisionCandidate{
						ID:               cid,
						IsInflationHedge: true,
						Label:            ref,
						Outcome: modern.OutcomeVector{
							MonthlyIncomeDelta: float64(prof.MedianWageUSD) * 0.65,
							NetWorthDeltaUSD:   float64(seedUSD) * 0.35,
							CashCostUSD:        seedUSD,
							BandwidthDelta:     bizBW,
							RiskExposure:       1.6,
							AffinityTraits:     []string{"ambitious", "risk_taker"},
							ConflictTraits:     []string{"cautious"},
						},
					}))
				}
				if len(bizOpts) > 0 {
					tryExec("autopilot:pro:biz", topTwoWithHold(holdBiz, bizOpts), func(id string) (kernel.CommandEnvelope, kernel.TextRef, bool) {
						env, ok := bizEnvs[id]
						return env, bizRefs[id], ok
					})
				}
			}
		}
	}
	return false
}

func (e *Engine) runProactiveEducationAndGear(
	prof modern.CharacterProfile,
	pc *modern.PersonComponent,
	cc modern.CountryComponent,
	executed *int,
	maxCmds int,
	chronCount *int,
	tryExec func(string, []modern.ScoredCandidate, func(string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool,
) {
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return
	}

	// 1. Night school if school not completed.
	if pc.SchoolStatus == modern.SchoolStatusNotEnrolled && !prof.Retired && *executed < maxCmds {
		raw, _ := MarshalPayload(EnrollEducationPayload{Kind: "night_school"})
		env := kernel.CommandEnvelope{Type: CmdEnrollEducation, Payload: raw}
		if e.Preview("en", env).Valid {
			sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
				ID:      "night_school",
				Label:   kernel.NewTextRef("modern.autopilot.action.night_school", nil),
				Outcome: modern.OutcomeVector{EducationDelta: 12, CareerLiftScore: 0.8},
			})
			if applyScoredEnvelope(e, actor.ID, env, sc.Candidate.Label, sc, chronCount) {
				*executed++
				return
			}
		}
	}

	// 2. Higher Education Enrollment (semi-annual check, respecting BW headroom on Cautious/Balanced/Personality).
	floorBW := max(0, prof.BandwidthUsed-focusModeBW(prof.AgeYears, e.State.Focus)+focusModeBW(prof.AgeYears, kernel.FocusRecover))
	eduBWGuard := prof.Preset != modern.AutopilotPresetAmbitious && prof.Preset != modern.AutopilotPresetUnderworld
	eduSafe := !eduBWGuard || (prof.Stress < prof.BurnoutGuardStress-10 && (!prof.Employed || floorBW <= prof.BWCapEffective-24))
	if ws.Clock.Tick%6 == 0 && pc.EnrolledDegree == "" && !prof.Retired && prof.AgeYears <= 42 && *executed < maxCmds && floorBW <= prof.BWCapEffective-16 && eduSafe {
		cat := e.QueryEducationCatalog("en")
		eduEnvs := make(map[string]kernel.CommandEnvelope)
		eduRefs := make(map[string]kernel.TextRef)
		eduHoldHyst := 1.00
		if prof.Preset == modern.AutopilotPresetCautious || prof.Preset == modern.AutopilotPresetBalanced {
			eduHoldHyst = 1.25
		} else if prof.Preset == modern.AutopilotPresetPersonality && prof.AxCur <= 0 {
			eduHoldHyst = 1.15
		} else if prof.AxCur > 0 {
			eduHoldHyst = 0.75
		}
		eduProf := prof
		eduProf.BandwidthUsed = floorBW
		eduProf.BWHeadroom = eduProf.BandwidthCap - floorBW
		holdEdu := modern.ScoreCandidate(eduProf, modern.DecisionCandidate{
			ID: "hold", Hysteresis: eduHoldHyst, Label: kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil),
		})
		var eduOpts []modern.ScoredCandidate

		facID := "cs_ict"
		if len(cat.Faculties) > 0 {
			for _, f := range cat.Faculties {
				if f.ID == "economics_finance" && prof.AxAmb > 0 {
					facID = f.ID
					break
				}
				if f.ID == "education_pedagogy" && prof.AxEmp > 0 {
					facID = f.ID
					break
				}
			}
			if e.Bundle != nil {
				if _, okF := e.Bundle.Faculties[facID]; !okF {
					facID = cat.Faculties[0].ID
				}
			}
		}

		for _, deg := range cat.Degrees {
			if !deg.Eligible || deg.AlreadyEnrolled {
				continue
			}
			// Do not repeat same or lower tier unless pursuing Masters/PhD.
			if degreeTierRank(deg.Tier) <= prof.HighestDegreeRank {
				continue
			}
			degBW := 20
			if spec, okS := modern.DegreeSpecFor(deg.Tier); okS && spec.BandwidthCost > 0 {
				degBW = spec.BandwidthCost
			}
			if eduBWGuard && (floorBW+degBW > prof.BWCapEffective-6 || (prof.Employed && prof.MinorChildrenCount > 0)) {
				continue
			}
			uniOpts := e.QueryDomesticUniOptions("en", deg.Tier, facID, "")
			for _, opt := range uniOpts {
				if opt.OddsPct < 35 {
					continue
				}
				costUSD := modern.ConvertCurrencyFX(ws, opt.TotalLocal, cc.Currency, kernel.ReserveCurrency)
				var payMode string
				useLoan := false

				parSup := e.QueryParentTuitionSupport("en", deg.Tier, opt.TotalLocal)
				switch {
				case opt.TotalLocal == 0:
					payMode = modern.EduPayCash
				case parSup.FullEligible:
					payMode = modern.EduPayParentsFull
					costUSD = 0
				case prof.LiquidCashUSD-costUSD >= maxAmount(prof.ReserveTargetUSD, 100_000):
					payMode = modern.EduPayCash
				case parSup.CopayEligible && prof.LiquidCashUSD-(costUSD/2) >= maxAmount(prof.ReserveTargetUSD, 100_000):
					payMode = modern.EduPayParentsCopay
					costUSD /= 2
				case opt.ICLEligible && deg.Tier != modern.DegreeVocational:
					payMode = modern.EduPayICLLoan
					useLoan = true
					costUSD = 0
				case deg.CanUseLoan && prof.CreditScore >= 620 && prof.DTI <= 0.25 && prof.Preset != modern.AutopilotPresetCautious:
					payMode = modern.EduPayLoan
					useLoan = true
					costUSD = 0
				default:
					continue
				}

				raw, _ := MarshalPayload(EnrollEducationPayload{
					Kind:            "degree",
					DegreeTier:      deg.Tier,
					MajorID:         facID,
					InstitutionTier: opt.Tier,
					SeatTrack:       opt.Seat,
					PaymentMode:     payMode,
					UseLoan:         useLoan,
				})
				env := kernel.CommandEnvelope{Type: CmdEnrollEducation, Payload: raw}
				if !e.Preview("en", env).Valid {
					continue
				}
				cid := fmt.Sprintf("edu:%s:%s", deg.Tier, opt.Seat)
				ref := kernel.NewTextRef("modern.autopilot.action.enroll_degree", map[string]kernel.ParamValue{
					"Tier": kernel.StrParam(deg.ShortName),
				})
				eduEnvs[cid] = env
				eduRefs[cid] = ref
				eduGain := 16.0 + float64(degreeTierRank(deg.Tier))*3.5
				eduGoalBoost := BucketListUtilityBoost(*pc, "education")
				eduOpts = append(eduOpts, modern.ScoreCandidate(eduProf, modern.DecisionCandidate{
					ID:    cid,
					Label: ref,
					Outcome: modern.OutcomeVector{
						EducationDelta:     eduGain,
						CareerLiftScore:    1.4 + float64(degreeTierRank(deg.Tier))*0.25 + eduGoalBoost,
						MonthlyIncomeDelta: float64(prof.MedianWageUSD) * 0.28,
						CashCostUSD:        costUSD,
						BandwidthDelta:     degBW,
						StressDelta:        3,
						AffinityTraits:     []string{"curious", "prodigy", "scholar"},
					},
				}))
				break // Pick best eligible domestic seat per tier to keep candidate set crisp
			}
		}
		if len(eduOpts) > 0 {
			if tryExec("autopilot:pro:edu", topTwoWithHold(holdEdu, eduOpts), func(id string) (kernel.CommandEnvelope, kernel.TextRef, bool) {
				env, ok := eduEnvs[id]
				return env, eduRefs[id], ok
			}) {
				return
			}
		}
	}

	if *executed >= maxCmds {
		return
	}

	// 3. Store Gear, Credentials & Recurring Plans — quarterly above liquidity reserve & 12-tick sell cooldown.
	if ws.Clock.Tick%3 == 0 {
		itemsView := e.QueryItems("en")
		credsView := e.QueryCredentials("en", false)
		subsView := e.QuerySubscriptions("en")
		var allRows []CatalogItemRow
		allRows = append(allRows, itemsView.Catalog...)
		allRows = append(allRows, credsView.Licenses...)
		allRows = append(allRows, credsView.Certifications...)
		allRows = append(allRows, subsView.Catalog...)

		itemEnvs := make(map[string]kernel.CommandEnvelope)
		itemRefs := make(map[string]kernel.TextRef)
		holdItem := modern.ScoreCandidate(prof, modern.DecisionCandidate{
			ID: "hold", Hysteresis: 0.65, Label: kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil),
		})
		var itemOpts []modern.ScoredCandidate

		for _, it := range allRows {
			if it.AlreadyOwned || it.EligibilityBlocked || it.CooldownMonths > 0 {
				continue
			}
			if sellTick, sold := pc.Autopilot.LastItemSellTicks[it.DefID]; sold && (ws.Clock.Tick-sellTick) < 12 {
				continue
			}
			priceUSD := modern.ConvertCurrencyFX(ws, it.PriceLocal, itemsView.CashCurrency, kernel.ReserveCurrency)
			if prof.ExcessLiquidityUSD < (priceUSD*3)/2 || prof.LiquidCashUSD-priceUSD < maxAmount(prof.ReserveTargetUSD, 100_000) {
				continue
			}
			if it.Surface == string(kernel.SurfaceCredential) && it.ExamOdds < 0.55 {
				continue
			}
			if (it.Category == "luxury" || it.StoreAisle == "ultra_luxury") && prof.NetWorthUSD < 50_000_000 {
				continue
			}
			if it.StoreAisle == "ultra_luxury" && prof.NetWorthUSD < 500_000_000 {
				continue
			}
			switch it.DefID {
			case "private_security_detail", "private_chef_housekeeper", "private_wealth_manager":
				if prof.NetWorthUSD < 200_000_000 {
					continue
				}
			case "concierge_medicine", "personal_trainer_nutritionist":
				if prof.NetWorthUSD < 50_000_000 {
					continue
				}
			}
			raw, _ := MarshalPayload(BuyItemPayload{ItemDefID: it.DefID})
			env := kernel.CommandEnvelope{Type: CmdBuyItem, Payload: raw}
			if !e.Preview("en", env).Valid {
				continue
			}
			cid := "item:" + it.DefID
			ref := kernel.NewTextRef("modern.autopilot.action.buy_item", map[string]kernel.ParamValue{
				"Item": kernel.StrParam(it.Name),
			})
			itemEnvs[cid] = env
			itemRefs[cid] = ref
			out := modern.OutcomeVector{CashCostUSD: priceUSD}
			switch it.Surface {
			case string(kernel.SurfaceCredential):
				out.CareerLiftScore = 1.6
				out.EducationDelta = 2.0
				out.MonthlyIncomeDelta = float64(prof.MedianWageUSD) * 0.25
			case string(kernel.SurfaceSubscription):
				if it.Category == "health" {
					out.HealthDelta = 4.0
				} else {
					out.CareerLiftScore = 1.1
				}
			default:
				switch it.Category {
				case "gear":
					out.EducationDelta = 3.0
					out.CareerLiftScore = 0.8
				case "transport", "utility":
					out.StressDelta = -2.0
					out.HealthDelta = 2.0
				default:
					out.SocialDelta = 3.0
				}
			}
			itemOpts = append(itemOpts, modern.ScoreCandidate(prof, modern.DecisionCandidate{
				ID: cid, Label: ref, Outcome: out,
			}))
		}
		if len(itemOpts) > 0 {
			if tryExec("autopilot:pro:items", topTwoWithHold(holdItem, itemOpts), func(id string) (kernel.CommandEnvelope, kernel.TextRef, bool) {
				env, ok := itemEnvs[id]
				return env, itemRefs[id], ok
			}) {
				return
			}
		}
	}

	// 4. Child School Upgrade when comfortably affordable.
	if *executed < maxCmds && prof.MinorChildrenCount > 0 && ws.Clock.Tick%6 == 0 {
		soc := e.QuerySocial("en")
		surplusUSD := prof.MonthlySalaryUSD - prof.MonthlyOutflowUSD
		if surplusUSD >= prof.MedianWageUSD/2 {
			for _, contact := range soc.Contacts {
				if contact.Alive && contact.Relation == kernel.RelChild && contact.AgeYears >= 6 && contact.AgeYears < 18 && contact.ChildSchoolPlan == modern.ChildSchoolPublic {
					raw, _ := MarshalPayload(SetChildSchoolPayload{ChildID: contact.PersonID, Plan: modern.ChildSchoolTutored})
					env := kernel.CommandEnvelope{Type: CmdSetChildSchool, Payload: raw}
					if e.Preview("en", env).Valid {
						ref := kernel.NewTextRef("modern.autopilot.action.child_school", map[string]kernel.ParamValue{
							"Plan": kernel.RefParam(kernel.NewTextRef("modern.child_school."+modern.ChildSchoolTutored, nil)),
						})
						sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
							ID: "child_school", Label: ref, Outcome: modern.OutcomeVector{SocialDelta: 6, EducationDelta: 4},
						})
						if applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount) {
							*executed++
							return
						}
					}
					break
				}
			}
		}
	}
}

func (e *Engine) runProactiveFinanceAndLegal(
	prof modern.CharacterProfile,
	pc *modern.PersonComponent,
	cc modern.CountryComponent,
	executed *int,
	maxCmds int,
	chronCount *int,
	tryExec func(string, []modern.ScoredCandidate, func(string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool,
) {
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return
	}

	// 0a. Retiree tax-advantaged drawdown when runway falls below 6 months.
	if *executed < maxCmds && prof.Retired && prof.RunwayMonths < 6.0 && len(pc.RetirementAccounts) > 0 {
		for _, acct := range pc.RetirementAccounts {
			if acct.Balance <= 0 || (pc.AgeYears < acct.UnlockAge && prof.RunwayMonths >= 1.5) {
				continue
			}
			pol := modern.PensionPolicyForISO(acct.CountryISO3, 0)
			if pol.WrapperArch == modern.WrapperMandatoryProvident && pc.AgeYears >= acct.UnlockAge {
				continue // mandatory provident accounts already auto-annuitize monthly
			}
			drawAmt := min(acct.Balance, max(acct.Balance/12, 50_000))
			if drawAmt <= 0 {
				continue
			}
			raw, _ := MarshalPayload(WithdrawRetirementPayload{CountryISO3: acct.CountryISO3, Amount: drawAmt})
			env := kernel.CommandEnvelope{Type: CmdWithdrawRetirement, Payload: raw}
			if e.Preview("en", env).Valid {
				drawUSD := modern.ConvertCurrencyFX(ws, drawAmt, acct.Currency, kernel.ReserveCurrency)
				drawBoost := 0.70
				if prof.RunwayMonths < 2.0 {
					drawBoost = 1.80
				}
				cands := []modern.ScoredCandidate{
					modern.ScoreCandidate(prof, modern.DecisionCandidate{ID: "hold", Hysteresis: 0.15, Label: kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil)}),
					modern.ScoreCandidate(prof, modern.DecisionCandidate{
						ID:         "draw",
						Label:      kernel.NewTextRef("modern.autopilot.action.retirement", nil),
						Hysteresis: drawBoost,
						Outcome: modern.OutcomeVector{
							StressDelta:        -8.0,
							HealthDelta:        2.0,
							MonthlyIncomeDelta: float64(drawUSD),
						},
					}),
				}
				if tryExec("autopilot:pro:ret_drawdown", cands, func(id string) (kernel.CommandEnvelope, kernel.TextRef, bool) {
					return env, kernel.NewTextRef("modern.autopilot.action.retirement", nil), id == "draw"
				}) {
					if aNow := ws.Entities.Get(actor.ID); aNow != nil {
						if pNow, okP, _ := kernel.GetComponent[modern.PersonComponent](aNow, e.Components, modern.CompPerson); okP {
							*pc = pNow
						}
					}
					return
				}
			}
		}
	}

	// 0. Emergency Housing, Welfare & Survival Cash Recovery (runs even while bankrupt).
	// Skip means-tested basic aid & day labor when the actor holds substantial investment wealth
	// (>= 12 months outflow and >= $250K NW) so wealthy equity holders liquidate shares instead.
	wealthyInvestor := prof.NetWorthUSD >= maxAmount(prof.MonthlyOutflowUSD*12, 25_000_000) && (prof.EquityShare > 0.10 || prof.BondShare > 0.10)
	if *executed < maxCmds && prof.AgeYears >= 18 {
		syncAutopilotPerson := func() {
			if aNow := ws.Entities.Get(actor.ID); aNow != nil {
				if pNow, okP, _ := kernel.GetComponent[modern.PersonComponent](aNow, e.Components, modern.CompPerson); okP {
					*pc = pNow
				}
			}
		}
		trySurvival := func(id, cmdType string, payload any, outcome modern.OutcomeVector, essen bool) bool {
			raw, _ := MarshalPayload(payload)
			env := kernel.CommandEnvelope{Type: cmdType, Payload: raw}
			if !e.Preview("en", env).Valid {
				return false
			}
			ref := kernel.NewTextRef("modern.autopilot.action.survival", nil)
			sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{ID: id, IsEssential: essen, Label: ref, Outcome: outcome})
			if applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount) {
				syncAutopilotPerson()
				*executed++
				return true
			}
			return false
		}
		if !prof.Employed && pc.LastLayoffInvoluntary && ws.Clock.Tick <= pc.LastLayoffTick+3 {
			if trySurvival("welfare:ui", CmdApplyWelfare, ApplyWelfarePayload{Program: modern.WelfareProgramUnemployment},
				modern.OutcomeVector{NetWorthDeltaUSD: float64(prof.MedianWageUSD) * 0.5, StressDelta: -3}, true) {
				return
			}
		}
		if !wealthyInvestor && (pc.HousingMode == modern.HousingEmergency || (!prof.Employed && prof.RunwayMonths < 1.5 && prof.LiquidCashUSD < prof.MedianWageUSD)) {
			if trySurvival("welfare:basic_aid", CmdApplyWelfare, ApplyWelfarePayload{Program: modern.WelfareProgramBasicAid},
				modern.OutcomeVector{NetWorthDeltaUSD: float64(prof.MedianWageUSD) * 0.25, StressDelta: -2}, true) {
				return
			}
		}
		if pc.HousingMode == modern.HousingEmergency {
			if trySurvival("housing:family_shelter", CmdRequestFamilyShelter, RequestFamilyShelterPayload{},
				modern.OutcomeVector{HealthDelta: 5, StressDelta: -6, SocialDelta: 2}, true) {
				return
			}
			if !wealthyInvestor {
				if trySurvival("survival:day_labor", CmdDayLabor, DayLaborPayload{},
					modern.OutcomeVector{NetWorthDeltaUSD: float64(prof.MedianWageUSD) * 0.22, StressDelta: 3, HealthDelta: -2}, true) {
					return
				}
			}
			// Exit emergency housing into roommates as soon as 1.5x roommate rent cash buffer is saved (even during bankruptcy).
			if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
				if city, okCity, _ := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity); okCity && city.MedianFormalWage > 0 {
					scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
					roomRent := modern.ComputeHousingMonthlyRent(scaledWage, city.RentIndex, modern.HousingRoommates, "", false, false)
					if cashLocal := ws.Ledger.Balance(actor.ID, cc.Currency); cashLocal >= (roomRent*3)/2 {
						if trySurvival("housing:exit_emergency", CmdChangeHousing, ChangeHousingPayload{Mode: modern.HousingRoommates},
							modern.OutcomeVector{HealthDelta: 8, StressDelta: -8}, true) {
							return
						}
					}
				}
			}
		} else if !wealthyInvestor && !prof.Employed && prof.RunwayMonths < 1.0 && prof.Health >= 35 {
			if trySurvival("survival:day_labor", CmdDayLabor, DayLaborPayload{},
				modern.OutcomeVector{NetWorthDeltaUSD: float64(prof.MedianWageUSD) * 0.22, StressDelta: 3, HealthDelta: -2}, true) {
				return
			}
		}
	}

	// 1. Emergency Legal Defense if UnderAudit, Indicted, or Arrested and no defense retained.
	if (prof.LegalStatus == modern.LegalStatusUnderAudit || prof.LegalStatus == modern.LegalStatusIndicted || prof.LegalStatus == modern.LegalStatusArrested) &&
		pc.LegalDefenseTier == 0 && *executed < maxCmds {
		tier := 1
		if prof.ExcessLiquidityUSD >= eliteDefenseUSD {
			tier = 2
		}
		defCostUSD := modern.ScaledLegalDefenseCostUSD(tier, pc.PendingCase)
		if prof.LiquidCashUSD >= defCostUSD && defCostUSD > 0 {
			raw, _ := MarshalPayload(LegalDefensePayload{Tier: tier})
			env := kernel.CommandEnvelope{Type: CmdLegalDefense, Payload: raw}
			if e.Preview("en", env).Valid {
				ref := kernel.NewTextRef("modern.autopilot.action.legal_defense", nil)
				sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
					ID:                "legal_defense",
					IsEssential:       true,
					IsLegalCompliance: true,
					Label:             ref,
					Outcome:           modern.OutcomeVector{RiskExposure: -2.0, CashCostUSD: defCostUSD},
				})
				if applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount) {
					*executed++
					return
				}
			}
		}
	}

	// 1b. AutopilotPresetUnderworld syndicate entry, operations & proceeds laundering when free.
	if prof.Preset == modern.AutopilotPresetUnderworld && (prof.LegalStatus == modern.LegalStatusClean || prof.LegalStatus == "") && *executed < maxCmds {
		if syn := loadSyndicate(actor, e.Components); syn.Rank == modern.SyndRankNone {
			arch := ""
			if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); hasCar &&
				car.Rung >= 3 && (car.SectorID == "finance" || car.SectorID == "legal" || car.SectorID == "real_estate") {
				arch = modern.SyndicateWhiteCollar
			}
			rawJ, _ := MarshalPayload(JoinSyndicatePayload{Archetype: arch})
			envJ := kernel.CommandEnvelope{Type: CmdJoinSyndicate, Payload: rawJ}
			if e.Preview("en", envJ).Valid {
				refJ := kernel.NewTextRef("ui.cmd.join_syndicate", nil)
				scJ := modern.ScoreCandidate(prof, modern.DecisionCandidate{
					ID: "join_syndicate", IsEssential: true, Label: refJ,
					Outcome: modern.OutcomeVector{NetWorthDeltaUSD: 600_000, RiskExposure: 1.5},
				})
				if applyScoredEnvelope(e, actor.ID, envJ, refJ, scJ, chronCount) {
					*executed++
					return
				}
			}
		}
		if pc.DirtyProceedsUSD >= 1_000_000 || (pc.DirtyProceedsUSD >= 100_000 && (prof.RunwayMonths < 3.0 || prof.ArrearsUSD > 0)) {
			for _, mode := range []string{LaunderModeBusinessFront, LaunderModeOffshore} {
				rawL, _ := MarshalPayload(LaunderProceedsPayload{Mode: mode})
				envL := kernel.CommandEnvelope{Type: CmdLaunderProceeds, Payload: rawL}
				if e.Preview("en", envL).Valid {
					refL := kernel.NewTextRef("ui.cmd.launder_proceeds", nil)
					scL := modern.ScoreCandidate(prof, modern.DecisionCandidate{
						ID: "launder_" + mode, IsEssential: true, Label: refL,
						Outcome: modern.OutcomeVector{NetWorthDeltaUSD: float64(pc.DirtyProceedsUSD) * 0.2},
					})
					if applyScoredEnvelope(e, actor.ID, envL, refL, scL, chronCount) {
						*executed++
						return
					}
				}
			}
		}
		recentlyLiquidated := pc.Autopilot.LastAssetSellTick > 0 && ws.Clock.Tick-pc.Autopilot.LastAssetSellTick < 12
		if !recentlyLiquidated && pc.IllicitHeat < 40 && prof.ArrearsUSD == 0 && ws.Clock.Tick >= pc.BankruptUntilTick && prof.RunwayMonths >= 4.0 && prof.Health >= 45 && prof.Stress < prof.BurnoutGuardStress && !pc.ChronicBurnout && ws.Clock.Tick%3 == 0 {
			var bestSc modern.ScoredCandidate
			var bestEnv kernel.CommandEnvelope
			var bestOK bool
			for _, opID := range []string{modern.OffenseFenceGoods, modern.OffenseAutoTheft, modern.OffenseBurglary, modern.OffensePettyTheft} {
				rawOp, _ := MarshalPayload(CommitOffensePayload{OffenseID: opID})
				envOp := kernel.CommandEnvelope{Type: CmdCommitOffense, Payload: rawOp}
				prevOp := e.Preview("en", envOp)
				if !prevOp.Valid {
					continue
				}
				refOp := kernel.NewTextRef("modern.crime.offense."+opID, nil)
				candOp := modern.DecisionCandidate{
					ID: "crime_" + opID, Label: refOp,
					Outcome: modern.OutcomeVector{
						NetWorthDeltaUSD: 400_000,
						LegalHazard:      true,
						RiskExposure:     1.8,
					},
				}
				if !modern.IsHardExcludedCandidate(prof, candOp) {
					sc := modern.ScoreCandidate(prof, candOp)
					if !bestOK || sc.Score > bestSc.Score {
						bestSc = sc
						bestEnv = envOp
						bestOK = true
					}
				}
			}
			if bestOK && applyScoredEnvelope(e, actor.ID, bestEnv, bestSc.Candidate.Label, bestSc, chronCount) {
				*executed++
				return
			}
		}
	}

	// 2. Distress Subscription Shedding when Runway < 0.90m or Arrears > 0 (skip for wealthy equity holders who replenish cash first).
	if !wealthyInvestor && (prof.RunwayMonths < 0.90 || prof.ArrearsUSD > 0) && *executed < maxCmds {
		subs := e.QuerySubscriptions("en")
		cancelOrder := []string{
			"private_security_detail", "private_chef_housekeeper", "private_wealth_manager",
			"concierge_medicine", "personal_trainer_nutritionist", "gym_recovery_club",
			"exec_coaching", "tax_legal_retainer", "health_plan_plus", "basic_health_plan",
		}
		for _, targetDef := range cancelOrder {
			for _, ap := range subs.ActivePlans {
				if ap.DefID != targetDef {
					continue
				}
				raw, _ := MarshalPayload(CancelSubscriptionPayload{ItemID: ap.EntityID, DefID: ap.DefID})
				env := kernel.CommandEnvelope{Type: CmdCancelSubscription, Payload: raw}
				if e.Preview("en", env).Valid {
					ref := kernel.NewTextRef("modern.autopilot.action.liquidate", nil)
					sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{ID: "cancel_sub:" + ap.DefID, IsEssential: true, Label: ref, Outcome: modern.OutcomeVector{NetWorthDeltaUSD: 50_000}})
					if applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount) {
						*executed++
						return
					}
				}
			}
		}
	}

	// 2a. Downgrade rent to roommates FIRST for non-wealthy actors when Runway < 2.0m so they cut burn rate before selling investments.
	tryDowngradeRoommates := func() bool {
		if pc.HousingMode != modern.HousingRent || prof.RunwayMonths >= 2.0 || ws.Clock.Tick < pc.LeaseLockUntilTick {
			return false
		}
		raw, _ := MarshalPayload(ChangeHousingPayload{Mode: modern.HousingRoommates})
		env := kernel.CommandEnvelope{Type: CmdChangeHousing, Payload: raw}
		if !e.Preview("en", env).Valid {
			return false
		}
		ref := kernel.NewTextRef("modern.autopilot.action.housing", nil)
		sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
			ID:          "housing:roommates",
			IsEssential: true,
			Label:       ref,
			Outcome:     modern.OutcomeVector{NetWorthDeltaUSD: 50_000},
		})
		if !applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount) {
			return false
		}
		if aNow := ws.Entities.Get(actor.ID); aNow != nil {
			if pNow, okP, _ := kernel.GetComponent[modern.PersonComponent](aNow, e.Components, modern.CompPerson); okP {
				*pc = pNow
			}
		}
		*executed++
		return true
	}
	if !wealthyInvestor && *executed < maxCmds && prof.AgeYears >= 18 && !prof.Bankrupt && !prof.OwnsPrimaryHome {
		if tryDowngradeRoommates() {
			return
		}
	}

	// 2b. Proactive Liquidity Replenishment (HYSA & fractional Equities when runway < 1m, arrears > 0,
	// or runway < 2m while cashflow-negative; Bonds/CDs when urgent).
	if e.runProactiveLiquidityReplenishment(prof, actor, pc, executed, maxCmds, chronCount) {
		return
	}

	overcrowded := modern.ComputeOvercrowdedSlots(pc.HousingMode, pc.HousingTier, prof.MinorChildrenCount)

	// 2c. Proactive Housing Management via CmdChangeHousing when overcrowded, in roommates/parents, or upgrading/downgrading.
	if *executed < maxCmds && prof.AgeYears >= 18 && !prof.Bankrupt && !prof.OwnsPrimaryHome &&
		(overcrowded > 0 || pc.HousingMode == modern.HousingRoommates || ws.Clock.Tick%3 == 0) {
		if tryDowngradeRoommates() {
			return
		}
		if !(pc.HousingMode == modern.HousingRent && prof.RunwayMonths < 2.0) &&
			(pc.Autopilot.LastAssetSellTick == 0 || ws.Clock.Tick-pc.Autopilot.LastAssetSellTick >= 12) &&
			(pc.PrimaryLeaseContractID == 0 || ws.Clock.Tick >= pc.LeaseLockUntilTick || overcrowded > 0) {
			var candidateTiers []string
			if prof.ExcessLiquidityUSD >= 40_000_000 && prof.Stress >= 40 {
				if prof.MinorChildrenCount > 0 {
					candidateTiers = []string{modern.TierPenthouse, modern.TierFamily}
				} else {
					candidateTiers = []string{modern.TierPenthouse, modern.TierFamily, modern.Tier1BR}
				}
			} else if prof.MinorChildrenCount > 0 {
				candidateTiers = []string{modern.TierFamily}
			} else if pc.HousingMode == modern.HousingRoommates || (pc.HousingMode == modern.HousingParents && prof.AgeYears >= 25) {
				if prof.ExcessLiquidityUSD >= 10_000_000 || prof.Stress >= 55 {
					candidateTiers = []string{modern.TierFamily, modern.Tier1BR, modern.TierStudio}
				} else if prof.Employed && prof.RunwayMonths >= 3.0 {
					candidateTiers = []string{modern.Tier1BR, modern.TierStudio}
				}
			} else if pc.HousingMode == modern.HousingRent && (pc.HousingTier == modern.TierStudio || pc.HousingTier == modern.Tier1BR) &&
				prof.Stress >= 50 && prof.ExcessLiquidityUSD >= 12_000_000 {
				candidateTiers = []string{modern.TierFamily}
			}

			if len(candidateTiers) > 0 {
				if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
					if city, okCity, _ := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity); okCity && city.MedianFormalWage > 0 {
						scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
						shortStay := modern.IsShortStayNomadRent(*pc, ws.Clock.Tick)
						for _, tier := range candidateTiers {
							if pc.HousingMode == modern.HousingRent && pc.HousingTier == tier {
								continue
							}
							newRentLocal := modern.ComputeHousingMonthlyRent(scaledWage, city.RentIndex, modern.HousingRent, tier, false, false)
							if shortStay && newRentLocal > 0 {
								if adj, errAdj := kernel.MulDiv(newRentLocal, 118, 100); errAdj == nil && adj > 0 {
									newRentLocal = adj
								}
							}
							newRentUSD := modern.ConvertCurrencyFX(ws, newRentLocal, cc.Currency, kernel.ReserveCurrency)
							capUSD := maxAmount((prof.MonthlySalaryUSD*45)/100, prof.ExcessLiquidityUSD/36)
							if overcrowded > 0 {
								capUSD = maxAmount((prof.MonthlySalaryUSD*60)/100, prof.ExcessLiquidityUSD/24)
							}
							if newRentUSD > capUSD {
								continue
							}
							raw, _ := MarshalPayload(ChangeHousingPayload{Mode: modern.HousingRent, Tier: tier})
							env := kernel.CommandEnvelope{Type: CmdChangeHousing, Payload: raw}
							if e.Preview("en", env).Valid {
								ref := kernel.NewTextRef("modern.autopilot.action.housing", nil)
								sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
									ID:          "housing:" + tier,
									IsEssential: overcrowded > 0 || pc.HousingMode == modern.HousingRoommates,
									Label:       ref,
									Outcome: modern.OutcomeVector{
										CashCostUSD: newRentUSD,
										StressDelta: -2.5,
									},
								})
								if applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount) {
									if aNow := ws.Entities.Get(actor.ID); aNow != nil {
										if pNow, okP, _ := kernel.GetComponent[modern.PersonComponent](aNow, e.Components, modern.CompPerson); okP {
											*pc = pNow
										}
									}
									*executed++
									return
								}
							}
						}
					}
				}
			}
		}
	}

	// 3. Primary Home Mortgage (or tier upgrade) when settled, creditworthy, rates < 8.5%, DTI_after <= 0.32, and reserve intact.
	if *executed < maxCmds && (!prof.OwnsPrimaryHome || overcrowded > 0 || (pc.HousingTier != modern.TierPenthouse && prof.Stress >= 50 && prof.ExcessLiquidityUSD >= 60_000_000)) &&
		prof.AgeYears >= 24 && prof.Employed && prof.TenureMonths >= 12 &&
		prof.CreditScore >= 640 && prof.PolicyRate < 0.085 && prof.DTI < 0.22 && !prof.Bankrupt {
		var candidateTiers []string
		if prof.ExcessLiquidityUSD >= 60_000_000 && prof.Stress >= 45 {
			candidateTiers = []string{modern.TierPenthouse, modern.TierFamily}
			if !prof.OwnsPrimaryHome && prof.MinorChildrenCount == 0 {
				candidateTiers = append(candidateTiers, modern.Tier1BR)
			}
		} else if prof.MinorChildrenCount > 0 || prof.HasSpouse || prof.ExcessLiquidityUSD >= 15_000_000 {
			candidateTiers = []string{modern.TierFamily}
			if !prof.OwnsPrimaryHome && prof.MinorChildrenCount == 0 {
				candidateTiers = append(candidateTiers, modern.Tier1BR)
			}
		} else if !prof.OwnsPrimaryHome {
			candidateTiers = []string{modern.Tier1BR}
		}

		offered := false
		for _, tier := range candidateTiers {
			if offered {
				break
			}
			if prof.OwnsPrimaryHome && pc.HousingTier == tier {
				continue
			}
			q := e.EstimatePropertyQuote("en", modern.PropClassResidential, tier, modern.RateTypeFixed, 240, true)
			if q == nil || len(q.Presets) == 0 {
				continue
			}
			// Prefer first valid financed/down-payment preset if down payment stays inside ExcessLiquidityUSD.
			for _, pr := range q.Presets {
				if !pr.Preview.Valid {
					continue
				}
				downUSD := modern.ConvertCurrencyFX(ws, pr.DownPaymentLocal, q.Currency, kernel.ReserveCurrency)
				pmtUSD := modern.ConvertCurrencyFX(ws, pr.MonthlyPaymentLocal, q.Currency, kernel.ReserveCurrency)
				if prof.LiquidCashUSD-downUSD < maxAmount(prof.ReserveTargetUSD, 100_000) {
					continue
				}
				netInc := math.Max(float64(prof.MonthlySalaryUSD), 100_000)
				dtiAfter := prof.DTI + float64(pmtUSD)/netInc
				if dtiAfter > 0.32 {
					continue
				}
				raw, _ := MarshalPayload(TakeMortgagePayload{
					CityID:        q.CityID,
					PurchasePrice: q.PurchasePriceLocal,
					DownPayment:   pr.DownPaymentLocal,
					IsPrimary:     true,
					PropertyClass: modern.PropClassResidential,
					PropertyTier:  tier,
					RateType:      modern.RateTypeFixed,
					TermMonths:    240,
					CashPurchase:  pr.DownPct == 100,
				})
				env := kernel.CommandEnvelope{Type: CmdTakeMortgage, Payload: raw}
				if e.Preview("en", env).Valid {
					offered = true
					ref := kernel.NewTextRef("modern.autopilot.action.mortgage", nil)
					cands := []modern.ScoredCandidate{
						modern.ScoreCandidate(prof, modern.DecisionCandidate{ID: "hold", Hysteresis: 0.70, Label: kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil)}),
						modern.ScoreCandidate(prof, modern.DecisionCandidate{
							ID:               "mortgage",
							IsInflationHedge: true,
							IsDebtFinanced:   true,
							Label:            ref,
							Outcome: modern.OutcomeVector{
								NetWorthDeltaUSD: float64(downUSD) * 0.20,
								CashCostUSD:      downUSD,
								HealthDelta:      2.0,
								StressDelta:      -2.0,
								SocialDelta:      3.0,
							},
						}),
					}
					if tryExec("autopilot:pro:mortgage", cands, func(id string) (kernel.CommandEnvelope, kernel.TextRef, bool) {
						return env, ref, id == "mortgage"
					}) {
						if aNow := ws.Entities.Get(actor.ID); aNow != nil {
							if pNow, okP, _ := kernel.GetComponent[modern.PersonComponent](aNow, e.Components, modern.CompPerson); okP {
								*pc = pNow
							}
						}
						return
					}
					break
				}
			}
		}
	}

	// 4. Surplus Investing strictly above ReserveTargetUSD + $1,000 minimum order floor (quarterly cadence).
	// Avoid buying new investments within 6 months of a liquidity asset sale to prevent buy/sell tax churn.
	const minInvestOrderUSD kernel.Amount = 100_000 // $1,000
	recentlySoldForCash := pc.Autopilot.LastAssetSellTick > 0 && ws.Clock.Tick-pc.Autopilot.LastAssetSellTick < 6
	if *executed < maxCmds && ws.Clock.Tick%3 == 0 && !recentlySoldForCash && prof.ExcessLiquidityUSD >= minInvestOrderUSD {
		investBudgetUSD := (prof.ExcessLiquidityUSD * 60) / 100
		if investBudgetUSD < minInvestOrderUSD {
			investBudgetUSD = minInvestOrderUSD
		}
		if investBudgetUSD > 2_500_000 {
			investBudgetUSD = 2_500_000 // Cap per-tick ticket to prevent single-month slippage spikes
		}
		if prof.LiquidCashUSD-investBudgetUSD >= maxAmount(prof.ReserveTargetUSD, 100_000) {
			// Target bond weight per AUTOPILOT_SPEC §4 Slot C.
			var targetBondShare float64
			switch prof.Preset {
			case modern.AutopilotPresetCautious:
				targetBondShare = 0.75
			case modern.AutopilotPresetAmbitious:
				targetBondShare = 0.15
			case modern.AutopilotPresetBalanced:
				targetBondShare = 0.40
			case modern.AutopilotPresetUnderworld:
				targetBondShare = 0.20
			default:
				highInf := 0.0
				if prof.Inflation >= 0.06 {
					highInf = 1.0
				}
				targetBondShare = clampFloat(0.45-0.25*prof.AxRisk-0.15*highInf, 0.10, 0.85)
			}

			mkts := e.QueryMarkets("en", 0, 0)
			finEnvs := make(map[string]kernel.CommandEnvelope)
			finRefs := make(map[string]kernel.TextRef)
			holdFin := modern.ScoreCandidate(prof, modern.DecisionCandidate{
				ID: "hold", Hysteresis: 0.25, Label: kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil),
			})
			var finOpts []modern.ScoredCandidate

			// Tax-advantaged retirement wrapper contribution prioritized while annual cap headroom remains.
			if !prof.Retired && pc.AgeYears >= 18 {
				retView := e.QueryRetirement("en")
				if retView.HasWrapper && retView.RemainingCapLocal >= 10_000 {
					contribLocal := min(modern.ConvertCurrencyFX(ws, (prof.ExcessLiquidityUSD*50)/100, kernel.ReserveCurrency, cc.Currency), retView.RemainingCapLocal)
					contribUSD := modern.ConvertCurrencyFX(ws, contribLocal, cc.Currency, kernel.ReserveCurrency)
					if contribLocal >= 10_000 && contribUSD >= 10_000 && ws.Ledger.Balance(actor.ID, cc.Currency) >= contribLocal {
						raw, _ := MarshalPayload(ContributeRetirementPayload{Amount: contribLocal})
						env := kernel.CommandEnvelope{Type: CmdContributeRetirement, Payload: raw}
						if e.Preview("en", env).Valid {
							ref := kernel.NewTextRef("modern.autopilot.action.retirement", nil)
							finEnvs["retirement"] = env
							finRefs["retirement"] = ref
							taxBonus := 0.08
							if retView.TaxTreatment == modern.RetirementTaxEET {
								taxBonus += cc.IncomeTaxRate * 0.25
							}
							matchBonus := retView.MatchRatePct / 100.0
							finOpts = append(finOpts, modern.ScoreCandidate(prof, modern.DecisionCandidate{
								ID:         "retirement",
								Label:      ref,
								Hysteresis: 0.35 + matchBonus,
								Outcome: modern.OutcomeVector{
									NetWorthDeltaUSD:   float64(contribUSD) * (0.07 + taxBonus + matchBonus),
									MonthlyIncomeDelta: float64(contribUSD) * 0.05 / 12.0,
									CashCostUSD:        contribUSD,
									RiskExposure:       0.12,
								},
							}))
						}
					}
				}
			}

			// Bond candidate in home country.
			if pc.ResidenceCountryID != 0 {
				principalLocal := modern.ConvertCurrencyFX(ws, investBudgetUSD, kernel.ReserveCurrency, cc.Currency)
				if principalLocal >= 100_000 {
					raw, _ := MarshalPayload(BuyBondPayload{CountryID: pc.ResidenceCountryID, Principal: principalLocal})
					env := kernel.CommandEnvelope{Type: CmdBuyBond, Payload: raw}
					if e.Preview("en", env).Valid {
						ref := kernel.NewTextRef("modern.autopilot.action.buy_bond", nil)
						finEnvs["bond"] = env
						finRefs["bond"] = ref
						rebalBoost := math.Max(0, targetBondShare-prof.BondShare) * 2.0
						finOpts = append(finOpts, modern.ScoreCandidate(prof, modern.DecisionCandidate{
							ID:                  "bond",
							IsRateSensitiveSafe: true,
							IsNominalCashDrag:   true,
							Label:               ref,
							Hysteresis:          rebalBoost,
							Outcome: modern.OutcomeVector{
								NetWorthDeltaUSD:   float64(investBudgetUSD) * (0.04 + prof.PolicyRate),
								MonthlyIncomeDelta: float64(investBudgetUSD) * (0.03 + prof.PolicyRate) / 12.0,
								CashCostUSD:        investBudgetUSD,
								RiskExposure:       0.15,
							},
						}))
					}
				}
			}

			// Top diversified/domestic equity candidate (if price within budget).
			for _, eq := range mkts.Equities {
				if eq.Price <= 0 || eq.IsCompanyListing {
					continue
				}
				if eq.AssetClass == modern.AssetClassCrypto && prof.AxRisk <= 0.65 {
					continue
				}
				priceUSD := modern.ConvertCurrencyFX(ws, eq.Price, eq.Currency, kernel.ReserveCurrency)
				if priceUSD <= 0 || priceUSD > prof.ExcessLiquidityUSD {
					continue
				}
				shares := int64(investBudgetUSD / priceUSD)
				if shares < 1 {
					shares = 1
				}
				costUSD := kernel.Amount(shares) * priceUSD
				if prof.LiquidCashUSD-costUSD < maxAmount(prof.ReserveTargetUSD, 100_000) {
					continue
				}
				raw, _ := MarshalPayload(BuyAssetPayload{MarketID: eq.MarketID, Qty: shares})
				env := kernel.CommandEnvelope{Type: CmdBuyAsset, Payload: raw}
				if !e.Preview("en", env).Valid {
					continue
				}
				cid := fmt.Sprintf("eq:%d", eq.MarketID)
				ref := kernel.NewTextRef("modern.autopilot.action.buy_equity", map[string]kernel.ParamValue{
					"Market": kernel.StrParam(eq.Name),
				})
				finEnvs[cid] = env
				finRefs[cid] = ref
				rebalBoost := math.Max(0, (1.0-targetBondShare)-prof.EquityShare) * 2.0
				finOpts = append(finOpts, modern.ScoreCandidate(prof, modern.DecisionCandidate{
					ID:               cid,
					IsInflationHedge: true,
					Label:            ref,
					Hysteresis:       rebalBoost,
					Outcome: modern.OutcomeVector{
						NetWorthDeltaUSD:   float64(costUSD) * 0.08,
						MonthlyIncomeDelta: float64(costUSD) * 0.03 / 12.0,
						CashCostUSD:        costUSD,
						RiskExposure:       0.65 * math.Max(eq.Beta, 0.8),
						AffinityTraits:     []string{"investor", "risk_taker"},
					},
				}))
				if len(finEnvs) >= 4 {
					break
				}
			}

			if len(finOpts) > 0 {
				tryExec("autopilot:pro:invest", topTwoWithHold(holdFin, finOpts), func(id string) (kernel.CommandEnvelope, kernel.TextRef, bool) {
					env, ok := finEnvs[id]
					return env, finRefs[id], ok
				})
			}
		}
	}
}

func (e *Engine) runProactiveSocialAndFamily(
	prof modern.CharacterProfile,
	pc *modern.PersonComponent,
	executed *int,
	maxCmds int,
	chronCount *int,
	tryExec func(string, []modern.ScoredCandidate, func(string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool,
) (bool, string) {
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || *executed >= maxCmds {
		return false, ""
	}
	soc := e.QuerySocial("en")

	// 0. Proactive conflict resolution & couples counseling before stress spirals (DomainRomance).
	if pc.Autopilot.IsDomainRomanceEnabled() && len(soc.ActiveDisputes) > 0 && *executed < maxCmds {
		disp := soc.ActiveDisputes[0]
		for _, act := range []string{modern.DisputeActCompromise, modern.DisputeActTalkItOut, modern.DisputeActApologize, modern.DisputeActCounseling} {
			rawD, _ := MarshalPayload(ResolveDisputePayload{PartnerID: disp.PartnerID, ActionKind: act})
			envD := kernel.CommandEnvelope{Type: CmdResolveDispute, Payload: rawD}
			if e.Preview("en", envD).Valid {
				if _, err := e.Apply(envD); err == nil {
					*executed++
					return false, ""
				}
			}
		}
	}
	if pc.Autopilot.IsDomainRomanceEnabled() && prof.AgeYears >= 18 && *executed < maxCmds && ws.Clock.Tick%2 == 0 {
		for _, c := range soc.Contacts {
			if !c.Alive || (c.Relation != kernel.RelSpouse && c.Relation != kernel.RelPartner) || c.InCounseling {
				continue
			}
			if c.Strain >= 45 && prof.RunwayMonths >= 4.0 {
				rawC, _ := MarshalPayload(RomanceActionPayload{TargetID: c.PersonID, Kind: "counseling"})
				envC := kernel.CommandEnvelope{Type: CmdRomanceAction, Payload: rawC}
				if e.Preview("en", envC).Valid {
					if _, err := e.Apply(envC); err == nil {
						*executed++
						return false, ""
					}
				}
			}
		}
	}

	// 0b. Proactive family planning / contraception for unmarried career/cautious/balanced adults (DomainRomance).
	if pc.Autopilot.IsDomainRomanceEnabled() && prof.AgeYears >= 18 && !prof.HasSpouse && pc.ContraceptionStance == "" && *executed < maxCmds &&
		(prof.Preset == modern.AutopilotPresetAmbitious || prof.Preset == modern.AutopilotPresetCautious || prof.Preset == modern.AutopilotPresetBalanced) {
		tryStances := []string{}
		if prof.RunwayMonths >= 3.0 {
			tryStances = append(tryStances, modern.ContraceptionLARC)
		}
		if prof.RunwayMonths >= 2.0 {
			tryStances = append(tryStances, modern.ContraceptionBarrierPill)
		}
		for _, stance := range tryStances {
			rawCon, _ := MarshalPayload(SetContraceptionPayload{Stance: stance})
			envCon := kernel.CommandEnvelope{Type: CmdSetContraception, Payload: rawCon}
			if e.Preview("en", envCon).Valid {
				if _, err := e.Apply(envCon); err == nil {
					*executed++
					return false, ""
				}
			}
		}
	}

	// 1. Online Dating, Structured Courtship, Marriage & Childbirth consideration (DomainRomance).
	if pc.Autopilot.IsDomainRomanceEnabled() && prof.AgeYears >= 20 && !prof.HasSpouse && soc.DatingProfile.Active && (pc.BandwidthUsed > pc.BandwidthCap-2 || prof.Stress >= 78) && *executed < maxCmds {
		rawOff, _ := MarshalPayload(ManageDatingProfilePayload{Action: "toggle"})
		if _, err := e.Apply(kernel.CommandEnvelope{Type: CmdManageDatingProfile, Payload: rawOff}); err == nil {
			*executed++
			return false, ""
		}
	}
	if pc.Autopilot.IsDomainRomanceEnabled() && prof.AgeYears >= 20 && !prof.HasSpouse && *executed < maxCmds && ws.Clock.Tick%3 == 0 {
		progressed := false
		// 1a. Advance an existing RelPartner through marriage / propose / cohabit / become_exclusive / date_night.
		for _, c := range soc.Contacts {
			if !c.Alive || c.Relation != kernel.RelPartner {
				continue
			}
			if c.CanMarryDirect && prof.AgeYears >= 22 && prof.RunwayMonths >= 4.0 {
				rawM, _ := MarshalPayload(MarryPayload{TargetID: c.PersonID})
				envM := kernel.CommandEnvelope{Type: CmdMarry, Payload: rawM}
				if !e.Preview("en", envM).Valid {
					rawCU, _ := MarshalPayload(EnterCivilUnionPayload{TargetID: c.PersonID})
					envCU := kernel.CommandEnvelope{Type: CmdEnterCivilUnion, Payload: rawCU}
					if e.Preview("en", envCU).Valid {
						envM = envCU
					}
				}
				if e.Preview("en", envM).Valid {
					ref := kernel.NewTextRef("modern.autopilot.action.marry", nil)
					cands := []modern.ScoredCandidate{
						modern.ScoreCandidate(prof, modern.DecisionCandidate{ID: "hold", Hysteresis: 0.55, Label: kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil)}),
						modern.ScoreCandidate(prof, modern.DecisionCandidate{
							ID:      "marry",
							Label:   ref,
							Outcome: modern.OutcomeVector{SocialDelta: 16, StressDelta: -6, HealthDelta: 3, IsIrreversible: true},
						}),
					}
					rngM := kernel.SplitRNG(ws.Seed, "autopilot:pro:marry", actor.ID, ws.Clock.Tick)
					if winM, okM := modern.SelectSoftmax(rngM, cands, prof.Tau); okM && winM.Candidate.ID == "marry" {
						if pc.Autopilot.Milestones.MarriageOrProposal && !e.isMilestoneInCooldown(*pc, "modern.autopilot.pause.marriage", 2) {
							e.triggerAutopilotPause(actor, pc, "modern.autopilot.pause.marriage", "")
							return true, "modern.autopilot.pause.marriage"
						}
						if applyScoredEnvelope(e, actor.ID, envM, ref, winM, chronCount) {
							*executed++
							return false, ""
						}
					}
				}
			}
			for _, stepKind := range []string{"propose", "cohabit", "become_exclusive", "date_night"} {
				if stepKind == "date_night" && c.Romance >= 75 && prof.Stress < 55 {
					continue
				}
				rawR, _ := MarshalPayload(RomanceActionPayload{TargetID: c.PersonID, Kind: stepKind})
				envR := kernel.CommandEnvelope{Type: CmdRomanceAction, Payload: rawR}
				if !e.Preview("en", envR).Valid {
					continue
				}
				if stepKind == "propose" && pc.Autopilot.Milestones.MarriageOrProposal && !e.isMilestoneInCooldown(*pc, "modern.autopilot.pause.marriage", 2) {
					e.triggerAutopilotPause(actor, pc, "modern.autopilot.pause.marriage", "")
					return true, "modern.autopilot.pause.marriage"
				}
				if _, err := e.Apply(envR); err == nil {
					*executed++
					progressed = true
					break
				}
			}
			if progressed {
				return false, ""
			}
		}

		// 1b. Screen or ask out compatible RelAppMatch or warm Acquaintance/Friend.
		if !progressed && *executed < maxCmds {
			for _, c := range soc.Contacts {
				if !c.Alive || !c.IsRomanticEligible {
					continue
				}
				if c.Relation == kernel.RelAppMatch {
					if !c.VerifiedVideo {
						rawV, _ := MarshalPayload(DatingMessagePayload{TargetID: c.PersonID, Kind: "verify_video"})
						if _, err := e.Apply(kernel.CommandEnvelope{Type: CmdDatingMessage, Payload: rawV}); err == nil {
							*executed++
							return false, ""
						}
					}
					if c.Compatibility >= 52 {
						rawA, _ := MarshalPayload(RomanceActionPayload{TargetID: c.PersonID, Kind: "ask_out"})
						if _, err := e.Apply(kernel.CommandEnvelope{Type: CmdRomanceAction, Payload: rawA}); err == nil {
							*executed++
							return false, ""
						}
					}
				} else if (c.Relation == kernel.RelFriend || c.Relation == kernel.RelAcquaintance) && c.Strength >= 50 && c.Compatibility >= 60 {
					rawA, _ := MarshalPayload(RomanceActionPayload{TargetID: c.PersonID, Kind: "ask_out"})
					if _, err := e.Apply(kernel.CommandEnvelope{Type: CmdRomanceAction, Payload: rawA}); err == nil {
						*executed++
						return false, ""
					}
				}
			}
		}

		// 1c. Enable online dating profile cleanly when single with bandwidth headroom.
		if !progressed && !soc.DatingProfile.Active && !soc.DatingProfile.PausedForExclusive && soc.DatingProfile.Eligible &&
			pc.BandwidthUsed+modern.DatingProfileBWCost <= pc.BandwidthCap-6 && prof.Stress < 65 && prof.RunwayMonths >= 3.0 {
			rawOn, _ := MarshalPayload(ManageDatingProfilePayload{Action: "toggle"})
			if _, err := e.Apply(kernel.CommandEnvelope{Type: CmdManageDatingProfile, Payload: rawOn}); err == nil {
				*executed++
				return false, ""
			}
		}
	}
	floorBWChild := max(0, prof.BandwidthUsed-focusModeBW(prof.AgeYears, ws.Focus)+focusModeBW(prof.AgeYears, kernel.FocusRecover))
	childReqBW := 14
	if prof.Preset == modern.AutopilotPresetCautious || prof.Preset == modern.AutopilotPresetBalanced || prof.Preset == modern.AutopilotPresetPersonality {
		childReqBW = 18
	}
	if prof.AgeYears >= 22 && prof.HasSpouse && prof.AgeYears <= 40 && prof.MinorChildrenCount < 2 && prof.RunwayMonths >= 5.0 &&
		!pc.TryingToConceive && pc.PregnancyMonthsLeft == 0 && ws.Clock.Tick%6 == 0 &&
		(prof.Preset == modern.AutopilotPresetAmbitious || prof.Preset == modern.AutopilotPresetUnderworld || floorBWChild+childReqBW <= prof.BWCapEffective) {
		env := kernel.CommandEnvelope{Type: CmdHaveChild}
		if e.Preview("en", env).Valid {
			ref := kernel.NewTextRef("modern.autopilot.action.have_child", nil)
			cands := []modern.ScoredCandidate{
				modern.ScoreCandidate(prof, modern.DecisionCandidate{ID: "hold", Hysteresis: 0.85, Label: kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil)}),
				modern.ScoreCandidate(prof, modern.DecisionCandidate{
					ID:      "have_child",
					Label:   ref,
					Outcome: modern.OutcomeVector{SocialDelta: 18, StressDelta: 6, BandwidthDelta: 14, IsIrreversible: true, AffinityTraits: []string{"empathetic", "loyal"}},
				}),
			}
			rngC := kernel.SplitRNG(ws.Seed, "autopilot:pro:child", actor.ID, ws.Clock.Tick)
			if winC, okC := modern.SelectSoftmax(rngC, cands, prof.Tau); okC && winC.Candidate.ID == "have_child" {
				if pc.Autopilot.Milestones.ChildBirthOrAdoption && !e.isMilestoneInCooldown(*pc, "modern.autopilot.pause.child", 2) {
					e.triggerAutopilotPause(actor, pc, "modern.autopilot.pause.child", "")
					return true, "modern.autopilot.pause.child"
				}
				if applyScoredEnvelope(e, actor.ID, env, ref, winC, chronCount) {
					*executed++
					return false, ""
				}
			}
		}
	}

	// 2. Social bond maintenance (`deepen_bond` on lowest-strength living contact, 3-tick per-target cooldown, DomainSocial).
	if pc.Autopilot.IsDomainSocialEnabled() && *executed < maxCmds && (prof.Stress >= 45 || prof.AvgStrength < 60 || prof.AxSoc > 0) {
		var bestTarget *SocialContactRow
		for i := range soc.Contacts {
			c := &soc.Contacts[i]
			if !c.Alive {
				continue
			}
			if lastTick, seen := pc.Autopilot.LastSocialTicks[uint64(c.PersonID)]; seen && (ws.Clock.Tick-lastTick) < 3 {
				continue
			}
			if bestTarget == nil || c.Strength < bestTarget.Strength {
				bestTarget = c
			}
		}
		if bestTarget != nil {
			raw, _ := MarshalPayload(SocialActionPayload{TargetID: bestTarget.PersonID, Kind: "deepen_bond"})
			env := kernel.CommandEnvelope{Type: CmdSocialAction, Payload: raw}
			if e.Preview("en", env).Valid {
				ref := kernel.NewTextRef("modern.autopilot.action.social_bond", nil)
				cands := []modern.ScoredCandidate{
					modern.ScoreCandidate(prof, modern.DecisionCandidate{ID: "hold", Hysteresis: 0.35, Label: kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil)}),
					modern.ScoreCandidate(prof, modern.DecisionCandidate{
						ID:      "social",
						Label:   ref,
						Outcome: modern.OutcomeVector{SocialDelta: 8 + BucketListUtilityBoost(*pc, "social")*4, StressDelta: -4},
					}),
				}
				if tryExec("autopilot:pro:social", cands, func(id string) (kernel.CommandEnvelope, kernel.TextRef, bool) {
					return env, ref, id == "social"
				}) {
					if aNow := ws.Entities.Get(actor.ID); aNow != nil {
						if pNow, okP, _ := kernel.GetComponent[modern.PersonComponent](aNow, e.Components, modern.CompPerson); okP {
							if pNow.Autopilot.LastSocialTicks == nil {
								pNow.Autopilot.LastSocialTicks = make(map[uint64]kernel.Tick)
							}
							pNow.Autopilot.LastSocialTicks[uint64(bestTarget.PersonID)] = ws.Clock.Tick
							pruneSortedUintTickMap(&pNow.Autopilot.LastSocialTicks, 32)
							_ = kernel.SetComponent(aNow, e.Components, modern.CompPerson, pNow)
							*pc = pNow
						}
					}
					return false, ""
				}
			}
		}
	}

	// 3. Networking Outreach Campaign ONLY when unemployed >= 2m & no pending opps & excess liquidity covers 2x (DomainSocial).
	if pc.Autopilot.IsDomainSocialEnabled() && *executed < maxCmds && prof.UnemployedMonths >= 2 && len(ws.Opportunities) == 0 && ws.Clock.Tick >= pc.CampaignCooldownUntil && prof.ExcessLiquidityUSD >= 200_000 {
		raw, _ := MarshalPayload(RunCampaignPayload{Kind: "job_hunt"})
		env := kernel.CommandEnvelope{Type: CmdRunCampaign, Payload: raw}
		if e.Preview("en", env).Valid {
			ref := kernel.NewTextRef("modern.autopilot.action.run_campaign", nil)
			sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
				ID:      "campaign",
				Label:   ref,
				Outcome: modern.OutcomeVector{CareerLiftScore: 1.4, SocialDelta: 4, CashCostUSD: 80_000},
			})
			if applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount) {
				*executed++
				return false, ""
			}
		}
	}

	// 4. Proactive Health Screening & Protected Medical Leave under Autopilot (DomainHealth).
	if !pc.Autopilot.IsDomainHealthEnabled() {
		return false, ""
	}
	if *executed < maxCmds && prof.AgeYears >= 25 && (prof.Health < 68 || prof.AgeYears >= 45) && prof.ExcessLiquidityUSD >= 50_000 {
		env := kernel.CommandEnvelope{Type: CmdPreventiveScreening}
		if e.Preview("en", env).Valid {
			ref := kernel.NewTextRef("modern.autopilot.action.screening", nil)
			sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
				ID:          "screening",
				Label:       ref,
				IsEssential: true,
				Outcome:     modern.OutcomeVector{HealthDelta: 4, CashCostUSD: screeningBaseUSD},
			})
			if applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount) {
				*executed++
				return false, ""
			}
		}
	}
	if *executed < maxCmds && prof.Employed && prof.Health < 55 {
		rawML, _ := MarshalPayload(MedicalLeavePayload{Months: 2})
		env := kernel.CommandEnvelope{Type: CmdTakeMedicalLeave, Payload: rawML}
		if e.Preview("en", env).Valid {
			ref := kernel.NewTextRef("modern.autopilot.action.medical_leave", nil)
			sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
				ID:          "medical_leave",
				Label:       ref,
				IsEssential: true,
				Outcome:     modern.OutcomeVector{HealthDelta: 6, StressDelta: -8},
			})
			if applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount) {
				*executed++
				return false, ""
			}
		}
	}
	if hcAut, okHC, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth); okHC {
		if *executed < maxCmds && hcAut.YouthConduct.BadCompanyLevel > 0 && prof.Preset != modern.AutopilotPresetAmbitious {
			env := kernel.CommandEnvelope{Type: CmdDistancePeer}
			if e.Preview("en", env).Valid {
				ref := kernel.NewTextRef("modern.autopilot.action.distance_peer", nil)
				sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
					ID:          "distance_peer",
					Label:       ref,
					IsEssential: true,
					Outcome:     modern.OutcomeVector{EducationDelta: 2, RiskExposure: -1.0},
				})
				if applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount) {
					*executed++
					return false, ""
				}
			}
		}
		for _, hb := range hcAut.Habits {
			if *executed >= maxCmds {
				break
			}
			if hb.Stage == modern.HabitStageDependent {
				rawRehab, _ := MarshalPayload(RehabProgramPayload{Kind: hb.Kind, Mode: "outpatient"})
				env := kernel.CommandEnvelope{Type: CmdRehabProgram, Payload: rawRehab}
				if e.Preview("en", env).Valid {
					ref := kernel.NewTextRef("modern.autopilot.action.rehab_program", nil)
					sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
						ID:          "rehab_" + hb.Kind,
						Label:       ref,
						IsEssential: true,
						Outcome:     modern.OutcomeVector{HealthDelta: 6, CashCostUSD: rehabOutpatientUSD},
					})
					if applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount) {
						*executed++
						return false, ""
					}
				}
				rawQuit, _ := MarshalPayload(QuitHabitPayload{Kind: hb.Kind, Mode: "cold_turkey"})
				qEnv := kernel.CommandEnvelope{Type: CmdQuitHabit, Payload: rawQuit}
				if e.Preview("en", qEnv).Valid {
					ref := kernel.NewTextRef("modern.autopilot.action.quit_habit", nil)
					sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
						ID:          "quit_" + hb.Kind,
						Label:       ref,
						IsEssential: true,
						Outcome:     modern.OutcomeVector{HealthDelta: 4},
					})
					if applyScoredEnvelope(e, actor.ID, qEnv, ref, sc, chronCount) {
						*executed++
						return false, ""
					}
				}
			}
		}
	}

	// 4b. Conservative Youth/Young-Adult Hobby Start & Tier Progression (age 8..24, headroom >= 16, Stress < 65).
	if *executed < maxCmds && e.runAutopilotHobbyHook(prof, pc, actor, chronCount) {
		*executed++
		return false, ""
	}

	// 4b. Proactive Mental Health Therapy & Psychiatric Medication when granular MH tracks emerge (v0.21.3).
	if *executed < maxCmds && prof.AgeYears >= 16 && pc.LegalStatus != modern.LegalStatusIncarcerated {
		if hcMH, hasMHComp, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth); hasMHComp {
			activeMH := modern.ActiveMentalHealthConditions(&hcMH)
			if len(activeMH) > 0 {
				if !hcMH.PsychMedActive && prof.RunwayMonths >= 2.0 {
					en := true
					rawM, _ := MarshalPayload(TogglePsychMedPayload{Enable: &en})
					env := kernel.CommandEnvelope{Type: CmdTogglePsychMed, Payload: rawM}
					if e.Preview("en", env).Valid {
						ref := kernel.NewTextRef("modern.delta.psych_med", nil)
						cands := []modern.ScoredCandidate{
							modern.ScoreCandidate(prof, modern.DecisionCandidate{ID: "hold", Hysteresis: 0.25, Label: kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil)}),
							modern.ScoreCandidate(prof, modern.DecisionCandidate{
								ID: "psych_med", Label: ref, IsEssential: true,
								Outcome: modern.OutcomeVector{StressDelta: -6, HealthDelta: 3, CashCostUSD: modern.PsychMedMonthlyUSD},
							}),
						}
						if tryExec("autopilot:pro:psych_med", cands, func(id string) (kernel.CommandEnvelope, kernel.TextRef, bool) {
							return env, ref, id == "psych_med"
						}) {
							*executed++
						}
					}
				}
				if *executed < maxCmds && !hcMH.TherapyActive && prof.RunwayMonths >= 3.0 && prof.BWHeadroom >= 4 {
					env := kernel.CommandEnvelope{Type: CmdAttendTherapy}
					if e.Preview("en", env).Valid {
						ref := kernel.NewTextRef("modern.delta.therapy", nil)
						cands := []modern.ScoredCandidate{
							modern.ScoreCandidate(prof, modern.DecisionCandidate{ID: "hold", Hysteresis: 0.35, Label: kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil)}),
							modern.ScoreCandidate(prof, modern.DecisionCandidate{
								ID: "therapy", Label: ref,
								Outcome: modern.OutcomeVector{StressDelta: -8, HealthDelta: 3, BandwidthDelta: 4, CashCostUSD: therapySessionUSD},
							}),
						}
						if tryExec("autopilot:pro:therapy", cands, func(id string) (kernel.CommandEnvelope, kernel.TextRef, bool) {
							return env, ref, id == "therapy"
						}) {
							*executed++
						}
					}
				}
			} else {
				if hcMH.PsychMedActive {
					dis := false
					rawM, _ := MarshalPayload(TogglePsychMedPayload{Enable: &dis})
					env := kernel.CommandEnvelope{Type: CmdTogglePsychMed, Payload: rawM}
					if e.Preview("en", env).Valid {
						_, _ = e.Apply(env)
					}
				}
				if hcMH.TherapyActive && prof.Stress < 55 {
					env := kernel.CommandEnvelope{Type: CmdAttendTherapy}
					if e.Preview("en", env).Valid {
						_, _ = e.Apply(env)
					}
				}
			}
		}
	}

	// 5. Rare UHNW Ambitious Biotech Longevity Protocol ($10M+ NW & $2M+ excess liquidity, max +4y, evaluated via softmax).
	if *executed < maxCmds && prof.Preset == modern.AutopilotPresetAmbitious && ws.Clock.Tick%24 == 0 && prof.AgeYears >= 55 && pc.BioAgeOffsetYears < 4.0 &&
		prof.NetWorthUSD >= 1_000_000_000 && prof.ExcessLiquidityUSD >= 200_000_000 {
		env := kernel.CommandEnvelope{Type: CmdBiotechTherapy}
		if e.Preview("en", env).Valid {
			ref := kernel.NewTextRef("modern.autopilot.action.biotech", nil)
			cands := []modern.ScoredCandidate{
				modern.ScoreCandidate(prof, modern.DecisionCandidate{ID: "hold", Hysteresis: 1.60, Label: kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil)}),
				modern.ScoreCandidate(prof, modern.DecisionCandidate{
					ID:      "biotech",
					Label:   ref,
					Outcome: modern.OutcomeVector{HealthDelta: 8.0, CashCostUSD: 5_000_000},
				}),
			}
			tryExec("autopilot:pro:biotech", cands, func(id string) (kernel.CommandEnvelope, kernel.TextRef, bool) {
				return env, ref, id == "biotech"
			})
		}
	}

	e.executeAutopilotV240Parity(prof, actor, pc, executed, maxCmds, chronCount)

	return false, ""
}

func (e *Engine) shedOverloadedAutopilotHobbies(
	prof modern.CharacterProfile,
	actor *kernel.Entity,
	chronCount *int,
) bool {
	ws := e.State
	if ws == nil || actor == nil || len(ws.PendingInterrupts) > 0 || prof.AgeYears < 18 {
		return false
	}
	overloaded := prof.BWHeadroom < 14 || prof.ChronicBurnout || prof.Stress >= 58 || prof.EnrolledDegree != "" || (prof.Employed && prof.BWHeadroom < 20)
	if !overloaded {
		return false
	}
	hobAut := e.actorHobbies(ws, actor)
	if hobAut == nil {
		return false
	}
	var dropDisc string
	bestBW := -1
	for _, hr := range hobAut.Hobbies {
		if !hr.Active {
			continue
		}
		bw := max(hr.BandwidthCost, modern.HobbyTierBandwidth(hr.Tier))
		if bw > bestBW || (bw == bestBW && hr.Discipline < dropDisc) {
			bestBW = bw
			dropDisc = hr.Discipline
		}
	}
	if dropDisc == "" {
		return false
	}
	rawD, _ := MarshalPayload(DropHobbyPayload{Discipline: dropDisc})
	env := kernel.CommandEnvelope{Type: CmdDropHobby, Payload: rawD}
	if !e.Preview("en", env).Valid {
		return false
	}
	ref := kernel.NewTextRef("ui.cmd.drop_hobby", nil)
	sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
		ID:          "drop_hobby",
		Label:       ref,
		IsEssential: true,
		Outcome:     modern.OutcomeVector{StressDelta: -6, BandwidthDelta: -bestBW},
	})
	return applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount)
}

func (e *Engine) runAutopilotHobbyHook(
	prof modern.CharacterProfile,
	pc *modern.PersonComponent,
	actor *kernel.Entity,
	chronCount *int,
) bool {
	ws := e.State
	if ws == nil || actor == nil || pc == nil || len(ws.PendingInterrupts) > 0 || ws.Clock.Tick%6 != 0 ||
		prof.AgeYears < 8 || prof.AgeYears > 24 || prof.ChronicBurnout || prof.BWHeadroom < 20 || prof.Stress >= 55 {
		return false
	}
	if prof.AgeYears >= 18 && (prof.EnrolledDegree != "" || prof.Employed || prof.BWHeadroom < 28) {
		return false
	}
	hobAut := e.actorHobbies(ws, actor)
	activeCount := 0
	upgradeTarget := ""
	if hobAut != nil {
		for _, hr := range hobAut.Hobbies {
			if hr.Active {
				activeCount++
				if upgradeTarget == "" && prof.AgeYears <= 17 && prof.Stress < 50 &&
					((hr.Tier == modern.HobbyTierCasual && prof.AgeYears >= 10 && hr.Skill >= 25 && prof.BWHeadroom >= 28) ||
						(hr.Tier == modern.HobbyTierCompetitive && prof.AgeYears >= 14 && hr.Skill >= 55 && prof.BWHeadroom >= 34)) {
					upgradeTarget = hr.Discipline
				}
			}
		}
	}
	if prof.AgeYears >= 18 && hobAut != nil && len(hobAut.Hobbies) > 0 && activeCount == 0 {
		return false
	}
	if activeCount == 0 {
		disc := modern.HobbyBasketball
		if pc.Innate.Normalized().Intellect >= pc.Innate.Normalized().Physique {
			disc = modern.HobbyCoding
		}
		if prof.AxCur > 0.25 || prof.AxEmp > 0.30 {
			disc = modern.HobbyWriting
		}
		rawH, _ := MarshalPayload(StartHobbyPayload{Discipline: disc})
		env := kernel.CommandEnvelope{Type: CmdStartHobby, Payload: rawH}
		if !e.Preview("en", env).Valid {
			return false
		}
		ref := kernel.NewTextRef("ui.cmd.start_hobby", nil)
		cands := []modern.ScoredCandidate{
			modern.ScoreCandidate(prof, modern.DecisionCandidate{ID: "hold", Hysteresis: 0.35, Label: kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil)}),
			modern.ScoreCandidate(prof, modern.DecisionCandidate{
				ID:      "start_hobby",
				Label:   ref,
				Outcome: modern.OutcomeVector{StressDelta: -6, BandwidthDelta: 6, HealthDelta: 3, EducationDelta: 3, CareerLiftScore: 0.4},
			}),
		}
		rng := kernel.SplitRNG(ws.Seed, "autopilot:pro:hobby_start", actor.ID, ws.Clock.Tick)
		if picked, ok := modern.SelectSoftmax(rng, cands, prof.Tau); ok && picked.Candidate.ID == "start_hobby" {
			return applyScoredEnvelope(e, actor.ID, env, ref, picked, chronCount)
		}
		return false
	}
	if upgradeTarget != "" {
		rawU, _ := MarshalPayload(UpgradeHobbyTierPayload{Discipline: upgradeTarget})
		env := kernel.CommandEnvelope{Type: CmdUpgradeHobbyTier, Payload: rawU}
		if !e.Preview("en", env).Valid {
			return false
		}
		ref := kernel.NewTextRef("ui.cmd.upgrade_hobby_tier", nil)
		cands := []modern.ScoredCandidate{
			modern.ScoreCandidate(prof, modern.DecisionCandidate{ID: "hold", Hysteresis: 0.45, Label: kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil)}),
			modern.ScoreCandidate(prof, modern.DecisionCandidate{
				ID:      "upgrade_hobby",
				Label:   ref,
				Outcome: modern.OutcomeVector{CareerLiftScore: 0.9, StressDelta: -3, BandwidthDelta: 6},
			}),
		}
		rng := kernel.SplitRNG(ws.Seed, "autopilot:pro:hobby_upgrade", actor.ID, ws.Clock.Tick)
		if picked, ok := modern.SelectSoftmax(rng, cands, prof.Tau); ok && picked.Candidate.ID == "upgrade_hobby" {
			return applyScoredEnvelope(e, actor.ID, env, ref, picked, chronCount)
		}
	}
	return false
}

func topTwoWithHold(hold modern.ScoredCandidate, options []modern.ScoredCandidate) []modern.ScoredCandidate {
	if len(options) == 0 {
		return nil
	}
	best := options[0]
	for _, opt := range options[1:] {
		if opt.Score > best.Score || (opt.Score == best.Score && opt.Candidate.ID < best.Candidate.ID) {
			best = opt
		}
	}
	return []modern.ScoredCandidate{hold, best}
}

func maxAmount(a, b kernel.Amount) kernel.Amount { return max(a, b) }

func focusModeBW(ageYears int, fm kernel.FocusMode) int {
	if ageYears < 6 {
		return 0
	}
	if ageYears < 18 {
		if fm == kernel.FocusRecover {
			return 0
		}
		return 15
	}
	switch fm {
	case kernel.FocusGrindCareer:
		return 25
	case kernel.FocusUpskill:
		return 20
	case kernel.FocusNetwork:
		return 18
	case kernel.FocusScoutDeals:
		return 22
	default:
		return 5
	}
}

func lifestyleTierBW(tier string) int {
	switch tier {
	case modern.LifestyleFrugal:
		return 8
	case modern.LifestyleComfortable:
		return 6
	case modern.LifestyleLuxury:
		return 12
	case modern.LifestyleUltra:
		return 15
	default:
		return 5
	}
}

func scaledTargetHeadcount(prof modern.CharacterProfile, fc modern.FirmComponent, excessLiquidityUSD, cityWageUSD kernel.Amount) int {
	hc := fc.Headcount
	if fc.DistressStreak > 0 || fc.MonthlyRevenue <= (fc.MonthlyPayroll*6)/5 || prof.RunwayMonths < 3.0 {
		return hc
	}
	maxCap := 8
	if prof.Preset == modern.AutopilotPresetAmbitious || fc.HasGM {
		maxCap = 24
	} else if prof.Preset == modern.AutopilotPresetBalanced {
		maxCap = 12
	}
	if hc >= maxCap || cityWageUSD <= 0 {
		return hc
	}
	if excessLiquidityUSD < cityWageUSD*6 {
		return hc
	}
	step := 2
	if prof.Preset == modern.AutopilotPresetAmbitious && excessLiquidityUSD >= cityWageUSD*16 {
		step = 4
	}
	if hc+step > maxCap {
		return maxCap
	}
	return hc + step
}

func (e *Engine) manageAutopilotChildCare(prof modern.CharacterProfile, pc *modern.PersonComponent, actor *kernel.Entity, chronCount *int) bool {
	if e.State == nil || pc == nil || actor == nil || prof.MinorChildrenCount <= 0 {
		return false
	}
	floorBW := max(0, prof.BandwidthUsed-focusModeBW(prof.AgeYears, e.State.Focus)+focusModeBW(prof.AgeYears, kernel.FocusRecover))
	curCare := pc.ChildCareTier
	if curCare == "" {
		curCare = modern.ChildCareFamily
	}
	wantCare := curCare
	switch {
	case (floorBW >= prof.BWCapEffective-12 || pc.StrainLevel >= 1 || prof.ChronicBurnout || prof.Stress >= prof.BurnoutGuardStress-8) &&
		prof.RunwayMonths >= 5.0 && prof.ExcessLiquidityUSD >= prof.MedianWageUSD*2 && (prof.Employed || prof.BusinessCount > 0):
		wantCare = modern.ChildCareNanny
	case curCare == modern.ChildCareFamily &&
		(floorBW >= prof.BWCapEffective-16 || pc.StrainLevel >= 1 || prof.Stress >= prof.BurnoutGuardStress-10) &&
		prof.RunwayMonths >= 3.0 && (prof.Employed || prof.BusinessCount > 0):
		wantCare = modern.ChildCareDaycare
	case prof.RunwayMonths < 1.8 && curCare != modern.ChildCareFamily:
		wantCare = modern.ChildCareFamily
	}
	if wantCare == curCare {
		return false
	}
	rawCC, _ := MarshalPayload(SetChildCarePayload{Tier: wantCare})
	envCC := kernel.CommandEnvelope{Type: CmdSetChildCare, Payload: rawCC}
	if !e.Preview("en", envCC).Valid {
		return false
	}
	refCC := kernel.NewTextRef("modern.childcare."+wantCare, nil)
	scCC := modern.ScoreCandidate(prof, modern.DecisionCandidate{
		ID:          "child_care_" + wantCare,
		Label:       refCC,
		IsEssential: true,
		Outcome:     modern.OutcomeVector{StressDelta: -6, BandwidthDelta: -6},
	})
	return applyScoredEnvelope(e, actor.ID, envCC, refCC, scCC, chronCount)
}

func (e *Engine) manageIncarceratedAutopilotRoutine(prof modern.CharacterProfile, actor *kernel.Entity, pc modern.PersonComponent, chronCount *int) bool {
	if pc.LegalStatus != modern.LegalStatusIncarcerated || pc.PrisonState == nil || actor == nil {
		return false
	}
	wantRoutine := modern.PrisonRoutineWorkshop
	if prof.Health < 45 || prof.Stress >= 75 || pc.ChronicBurnout {
		wantRoutine = modern.PrisonRoutineYardPT
	} else if prof.Preset == modern.AutopilotPresetUnderworld {
		wantRoutine = modern.PrisonRoutineHustle
	} else if !pc.PrisonState.PrisonEduCompleted && !actor.Tags["prison_ged"] {
		wantRoutine = modern.PrisonRoutineGEDStudy
	}
	if modern.NormalizePrisonRoutine(pc.PrisonState.Routine) == wantRoutine {
		return false
	}
	rawR, _ := MarshalPayload(SetPrisonRoutinePayload{Routine: wantRoutine})
	envR := kernel.CommandEnvelope{Type: CmdSetPrisonRoutine, Payload: rawR}
	if !e.Preview("en", envR).Valid {
		return false
	}
	refR := kernel.NewTextRef("modern.prison.routine."+wantRoutine, nil)
	scR := modern.ScoreCandidate(prof, modern.DecisionCandidate{
		ID:          "prison_routine",
		IsEssential: true,
		Label:       refR,
		Outcome:     modern.OutcomeVector{EducationDelta: 3},
	})
	return applyScoredEnvelope(e, actor.ID, envR, refR, scR, chronCount)
}

func pruneSortedTickMapOrdered[K cmp.Ordered](m *map[K]kernel.Tick, limit int) {
	if m == nil || len(*m) <= limit {
		return
	}
	type kv struct {
		k K
		v kernel.Tick
	}
	list := make([]kv, 0, len(*m))
	for k, v := range *m {
		list = append(list, kv{k: k, v: v})
	}
	slices.SortFunc(list, func(a, b kv) int {
		if n := cmp.Compare(b.v, a.v); n != 0 {
			return n
		}
		return cmp.Compare(a.k, b.k)
	})
	next := make(map[K]kernel.Tick, limit)
	for i := 0; i < limit && i < len(list); i++ {
		next[list[i].k] = list[i].v
	}
	*m = next
}

func pruneSortedTickMap(m *map[string]kernel.Tick, limit int) {
	pruneSortedTickMapOrdered(m, limit)
}

func pruneSortedUintTickMap(m *map[uint64]kernel.Tick, limit int) {
	pruneSortedTickMapOrdered(m, limit)
}

func (e *Engine) runProactiveLiquidityReplenishment(
	prof modern.CharacterProfile,
	actor *kernel.Entity,
	pc *modern.PersonComponent,
	executed *int,
	maxCmds int,
	chronCount *int,
) bool {
	ws := e.State
	if prof.AgeYears < 18 || *executed >= maxCmds {
		return false
	}
	// Keep trigger strictly below preset ReserveBufferMonths and avoid panic-selling when cashflow is positive
	// and runway is still >= 1.0 month (prevents unnecessary capital-gains tax & buy/sell churn).
	triggerRunway := min(2.0, max(1.0, prof.ReserveBufferMonths*0.75))
	cashDraining := !prof.Employed || prof.MonthlySalaryUSD < prof.MonthlyOutflowUSD
	needsReplenish := prof.ArrearsUSD > 0 || prof.RunwayMonths < 1.0 || (prof.RunwayMonths < triggerRunway && cashDraining)
	if !needsReplenish {
		return false
	}
	urgentLiquidity := prof.ArrearsUSD > 0 || prof.RunwayMonths < 0.75
	if !urgentLiquidity && pc.Autopilot.LastAssetSellTick > 0 && (ws.Clock.Tick-pc.Autopilot.LastAssetSellTick < 2) {
		return false
	}
	targetMonths := min(4.0, max(2.0, prof.ReserveBufferMonths*0.95))
	targetCashUSD := float64(prof.MonthlyOutflowUSD)*targetMonths + float64(prof.ArrearsUSD)
	if minTarget := float64(prof.MedianWageUSD) * 2.0; minTarget > targetCashUSD {
		maxNoChurn := float64(prof.ReserveTargetUSD) + float64(prof.ArrearsUSD)
		if maxNoChurn > targetCashUSD {
			targetCashUSD = min(minTarget, maxNoChurn)
		}
	}
	needUSD := targetCashUSD - float64(prof.LiquidCashUSD)
	if needUSD <= 0 {
		return false
	}

	liquidatedAny := false
	tryLiquidate := func(env kernel.CommandEnvelope, candID string, deltaUSD float64) bool {
		if *executed >= maxCmds || !e.Preview("en", env).Valid {
			return false
		}
		ref := kernel.NewTextRef("modern.autopilot.action.liquidate", nil)
		sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
			ID: candID, IsEssential: true, Label: ref, Outcome: modern.OutcomeVector{NetWorthDeltaUSD: deltaUSD},
		})
		if !applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount) {
			return false
		}
		if aNow := ws.Entities.Get(actor.ID); aNow != nil {
			if pNow, okP, _ := kernel.GetComponent[modern.PersonComponent](aNow, e.Components, modern.CompPerson); okP {
				pNow.Autopilot.LastAssetSellTick = ws.Clock.Tick
				_ = kernel.SetComponent(aNow, e.Components, modern.CompPerson, pNow)
				*pc = pNow
			}
		}
		*executed++
		liquidatedAny = true
		cashAfter := modern.ComputeLiquidUSD(ws, actor.ID)
		needUSD = max(0.0, targetCashUSD-float64(cashAfter))
		return true
	}

	// 1. HYSA / Savings withdrawal first (zero tax, zero early-break penalty).
	type savCand struct {
		entityID kernel.EntityID
		currency kernel.ResourceID
		balance  kernel.Amount
		valUSD   kernel.Amount
	}
	var savs []savCand
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		it := ws.Entities.Get(edge.To)
		if it == nil || !it.Alive || it.Kind != kernel.KindItem {
			continue
		}
		if sav, okS, _ := kernel.GetComponent[modern.SavingsAccountComponent](it, e.Components, modern.CompSavings); okS && sav.Balance > 0 && sav.FrozenByCountryID == 0 {
			savs = append(savs, savCand{
				entityID: it.ID,
				currency: sav.Currency,
				balance:  sav.Balance,
				valUSD:   modern.ConvertCurrencyFX(ws, sav.Balance, sav.Currency, kernel.ReserveCurrency),
			})
		}
	}
	slices.SortFunc(savs, func(a, b savCand) int {
		if c := cmp.Compare(b.valUSD, a.valUSD); c != 0 {
			return c
		}
		return cmp.Compare(a.entityID, b.entityID)
	})
	for _, sv := range savs {
		if needUSD <= 0 || *executed >= maxCmds {
			break
		}
		needLocal := modern.ConvertCurrencyFX(ws, kernel.Amount(math.Ceil(needUSD)), kernel.ReserveCurrency, sv.currency)
		drawLocal := min(sv.balance, max(needLocal, 1))
		raw, _ := MarshalPayload(WithdrawSavingsPayload{SavingsEntityID: sv.entityID, AmountLocal: drawLocal})
		tryLiquidate(kernel.CommandEnvelope{Type: CmdWithdrawSavings, Payload: raw}, "withdraw_hysa", max(needUSD, 50_000))
	}
	if needUSD <= 0 || *executed >= maxCmds {
		return liquidatedAny
	}

	mkts := e.QueryMarkets("en", 0, 0)

	// 2. Equities: sort liquid holdings by USD market value descending, sell exact fractional Millis needed.
	type eqCand struct {
		row      EquityRow
		valueUSD kernel.Amount
	}
	var eqs []eqCand
	for _, eq := range mkts.Equities {
		if eq.OwnedMillis < 100 || eq.Price <= 0 || eq.FrozenByCountryID != 0 || eq.FounderLockupLeft > 0 {
			continue
		}
		valLocal, errVal := kernel.MulDiv(eq.Price, eq.OwnedMillis, 1000)
		if errVal != nil || valLocal <= 0 {
			continue
		}
		valUSD := modern.ConvertCurrencyFX(ws, valLocal, eq.Currency, kernel.ReserveCurrency)
		eqs = append(eqs, eqCand{row: eq, valueUSD: valUSD})
	}
	slices.SortFunc(eqs, func(a, b eqCand) int {
		if c := cmp.Compare(b.valueUSD, a.valueUSD); c != 0 {
			return c
		}
		return cmp.Compare(a.row.MarketID, b.row.MarketID)
	})
	for _, ec := range eqs {
		if needUSD <= 0 || *executed >= maxCmds {
			break
		}
		eq := ec.row
		maxSellable, _, _ := ComputeMaxSellableAssetMillis(ws, e.Components, actor.ID, eq.MarketID)
		if maxSellable > eq.OwnedMillis {
			maxSellable = eq.OwnedMillis
		}
		if maxSellable < 100 {
			continue
		}
		// Gross-up slightly only when unrealized capital gains exist to avoid overshooting reserve into ExcessLiquidityUSD.
		grossUp := 1.03
		if eq.UnrealizedPnLLocal > 0 {
			grossUp = 1.12
		}
		grossNeedUSD := kernel.Amount(math.Ceil(needUSD * grossUp))
		needLocal := modern.ConvertCurrencyFX(ws, grossNeedUSD, kernel.ReserveCurrency, eq.Currency)
		if needLocal <= 0 {
			needLocal = 1
		}
		needMillisF := math.Ceil(float64(needLocal) * 1000.0 / float64(eq.Price))
		var sellMillis int64
		if needMillisF >= float64(maxSellable) {
			sellMillis = maxSellable
		} else {
			sellMillis = max(int64(needMillisF), 100)
		}
		raw, _ := MarshalPayload(SellAssetPayload{MarketID: eq.MarketID, Millis: sellMillis})
		tryLiquidate(kernel.CommandEnvelope{Type: CmdSellAsset, Payload: raw}, "sell_eq", max(needUSD, 100_000))
	}
	if needUSD <= 0 || *executed >= maxCmds || !urgentLiquidity {
		return liquidatedAny
	}

	// 3. Sovereign Bonds if HYSA/Equities couldn't cover urgent shortfall (Runway < 0.75m or Arrears > 0).
	for _, b := range mkts.Bonds {
		if needUSD <= 0 || *executed >= maxCmds {
			break
		}
		if b.OwnedPrincipal > 0 {
			raw, _ := MarshalPayload(SellBondPayload{BondID: b.BondEntityID})
			tryLiquidate(kernel.CommandEnvelope{Type: CmdSellBond, Payload: raw}, "sell_bond", max(needUSD, 100_000))
		}
	}
	if needUSD <= 0 || *executed >= maxCmds {
		return liquidatedAny
	}

	// 4. Certificates of Deposit as final liquid fallback (carries early-break penalty).
	for _, dep := range mkts.Deposits {
		if needUSD <= 0 || *executed >= maxCmds {
			break
		}
		if dep.Principal > 0 {
			raw, _ := MarshalPayload(RedeemCDPayload{DepositID: dep.DepositID})
			tryLiquidate(kernel.CommandEnvelope{Type: CmdRedeemCD, Payload: raw}, "redeem_cd", max(needUSD, 80_000))
		}
	}
	return liquidatedAny
}
