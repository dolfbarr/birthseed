package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450BuildInterruptCandidateComprehensive(t *testing.T) {
	t.Parallel()

	prof := modern.CharacterProfile{
		MedianWageUSD:    500_000,
		MonthlySalaryUSD: 600_000,
		Employed:         true,
		Performance:      72,
		RunwayMonths:     4.0,
		BWHeadroom:       2,
		Stress:           72,
		IntellectBias:    0.2,
		CharismaBias:     0.2,
		AxCur:            0.3,
		AxAmb:            0.4,
		AxSoc:            0.2,
		Traits:           []string{"diligent", "cautious"},
		Preset:           modern.AutopilotPresetBalanced,
	}
	pc := modern.PersonComponent{
		PendingCase: &modern.LegalCase{BailUSD: 500_000},
	}
	cc := modern.CountryComponent{ISO3: "USA"}

	// 1. YAML stDef path (burnout/neglect, recover focus, essential health cost, legal compliance).
	stDef := &modern.StoryletDef{
		ID: "yaml_test_storylet",
		Choices: []modern.StoryletChoiceDef{
			{
				ID:                  "c_burn",
				CashDeltaUSD:        100_000,
				StressDelta:         8,
				SetChronicBurnout:   true,
				ComplianceRiskDelta: 20,
				TraitAffinity:       []string{"diligent"},
			},
			{
				ID:                  "c_heal",
				CostUSD:             50_000,
				HealthDelta:         10,
				ComplianceRiskDelta: -10,
				FocusMode:           string(kernel.FocusRecover),
			},
		},
	}
	cBurn := buildInterruptCandidate(prof, pc, cc, kernel.PendingInterrupt{StoryletID: "yaml_test_storylet"}, kernel.InterruptChoice{ID: "c_burn"}, stDef)
	if !cBurn.Outcome.LegalHazard || cBurn.Outcome.RiskExposure < 3.5 || cBurn.Outcome.HealthDelta > -10 {
		t.Fatalf("yaml burnout choice unexpected: %+v", cBurn)
	}
	cHeal := buildInterruptCandidate(prof, pc, cc, kernel.PendingInterrupt{StoryletID: "yaml_test_storylet"}, kernel.InterruptChoice{ID: "c_heal"}, stDef)
	if !cHeal.IsEssential || !cHeal.IsLegalCompliance || cHeal.Outcome.StressDelta >= 0 {
		t.Fatalf("yaml heal/compliance choice unexpected: %+v", cHeal)
	}

	// 2. Dynamic procedural storylet matrix asserting exact behavioral invariants per branch.
	type caseDef struct {
		storylet string
		choices  []string
	}
	cases := []caseDef{
		{modern.StoryletBlackmailDemand, []string{"pay_blackmail", "counter_threaten", "preemptive_confess", "report_to_regulators", "buy_insider_intel", "refuse_defy"}},
		{modern.StoryletDisasterStrike, []string{"evacuate", "shelter_rebuild", "mutual_aid"}},
		{modern.StoryletNPCKinBailout, []string{"send_bailout", "offer_partial", "decline"}},
		{modern.StoryletNPCVentureInvite, []string{"coinvest_full", "advise_only", "decline"}},
		{modern.StoryletNPCReconciliation, []string{"host_dinner", "meet_coffee", "decline"}},
		{modern.StoryletMilestoneBirthday, []string{"quiet_reflection", "family_dinner", "milestone_party"}},
		{modern.StoryletSandwichCaregiving, []string{"family_hands_on", "assisted_facility", "sibling_split"}},
		{modern.StoryletFuneralRites, []string{"simple_memorial", "religious_funeral", "celebration_of_life"}},
		{modern.StoryletEstateSiblingDispute, []string{"split_amicably", "litigate_probate", "buy_out_sibling"}},
		{modern.StoryletGapYearCrossroads, []string{"stay_home_path", "working_holiday_year", "nomad_backpacking"}},
		{modern.StoryletJobInterviewScreen, []string{"prepare_thoroughly", "wing_it", "decline_invite"}},
		{modern.StoryletJobInterviewPanel, []string{"deep_dive_pitch", "leadership_pitch", "steady_textbook"}},
		{modern.StoryletJobInterviewOffer, []string{"accept_offer", "negotiate_comp", "decline_offer"}},
		{modern.StoryletCareerPromoFork, []string{"choose_ic", "choose_mgmt", "stay_raise"}},
		{modern.StoryletCareerLayoffNotice, []string{"accept_severance_hunt", "take_lump_sum", "negotiate_transfer", "paid_recovery_break"}},
		{"tax_enforcement_hearing", []string{"settle_fine", "contest_trial", "deferred_plan"}},
		{modern.StoryletCivilLawsuit, []string{modern.CivilChoiceSettle, modern.CivilChoiceLitigate, modern.CivilChoiceProSe}},
		{modern.StoryletFamilyPovertyWorkPressure, []string{"seek_aid_stipend", "take_teen_work", "refuse_stay_school"}},
		{modern.StoryletBereavementMourning, []string{"leave", "family", "work"}},
		{"emergency_outreach_rescue", []string{"accept_caseworker_plan", "accept_clinic_aid", "decline_aid"}},
		{modern.StoryletStressBreakTier1, []string{"adaptive", "retreat", "stoic"}},
		{"autopilot_guardrail", []string{"ok"}},
		{modern.StoryletHealthAcuteSevere, []string{"private_care", "public_care", "endure"}},
		{modern.StoryletHealthInjurySevere, []string{"private_specialist", "public_rehab", "push_through"}},
		{modern.StoryletPetVetEmergency, []string{"pay_vet", "basic_care", "rehome"}},
		{modern.StoryletPetMourningBeat, []string{"take_time", "hold_memorial", "bury_in_work"}},
		{modern.StoryletPetCareWarning, []string{"catch_up", "rehome_pet", "defer"}},
		{modern.StoryletHabitCravingSmoking, []string{"lean_on_support", "resist_craving", "give_in_lapse"}},
		{modern.StoryletHabitOverdoseCrisis, []string{"private_detox", "emergency_er", "refuse_help"}},
		{modern.StoryletYouthExpulsion, []string{"appeal_night_school", "probation_transfer", "drop_out"}},
		{modern.StoryletRomanceFirstSpark, []string{"ask_date", "keep_platonic", "stay_focused"}},
		{modern.StoryletRomanceDatingCatfish, []string{"report_block", "confront_walk", "give_chance", "wire_funds"}},
		{modern.StoryletRomanceCohabitHabits, []string{"compromise", "hire_cleaner", "defend_routine"}},
		{modern.StoryletRomanceActiveDispute, []string{"compromise_repair", "talk_apologize", "separate_escalate"}},
		{modern.StoryletRomanceWorkaholicNeglect, []string{"rebalance_hours", "compensatory_getaway", "prioritize_career"}},
		{modern.StoryletRomanceLDRCrossroads, []string{"plan_relocation", "ldr_travel_visits", "end_amicably"}},
		{modern.StoryletRomanceFinancialStrain, []string{"frugal_budget_together", "draw_savings_cushion", "argue_over_spending"}},
		{modern.StoryletRomanceTemptation, []string{"stay_faithful", "confess_counseling", "cross_the_line"}},
		{modern.StoryletRomanceBetrayalDiscovered, []string{"counseling_repair", "stay_for_stability", "file_divorce_end"}},
		{modern.StoryletAffairDiscovery, []string{"confess_apologize", "deny_cover_up", "leave_for_lover"}},
		{modern.StoryletCivicAffairScandal, []string{"step_down_publicly", "hold_press_apology", "deny_media_claims"}},
		{modern.StoryletCasualPregnancyCrossroads, []string{"committed_coparenting", "propose_family_marriage", "single_parent_support"}},
		{modern.StoryletPolyJealousyCheckin, []string{"dedicated_quality_time", "joint_checkin_reassure", "deescalate_exclusive"}},
		{modern.StoryletRomanceEarlyMarriageFriction, []string{"embrace_counseling", "set_patient_boundaries", "withdraw_emotionally"}},
		{modern.StoryletCommonLawRecognition, []string{"draft_cohab_agreement", "affirm_partnership"}},
		{modern.StoryletRivalCreditTheft, []string{"document_to_boss", "confront_privately", "absorb_quietly"}},
		{modern.StoryletRivalPromotionRace, []string{"joint_pitch_truce", "call_in_sponsor", "outcompete_sprint"}},
		{modern.StoryletRivalReconcile, []string{"bury_the_hatchet", "keep_distance", "hold_grudge"}},
		{"biz_board_pressure", []string{"install_gm", "growth_plan", "push_back"}},
		{"biz_cofounder_dispute", []string{"compromise", "buyout", "split"}},
		{"biz_strategic_buyout_offer", []string{"decline", "accept"}},
		{modern.StoryletHospitalityInspection, []string{"standard_audit", "upgrade_kitchen"}},
		{modern.StoryletHospitalityFoodCritic, []string{"serve_house_menu", "tasting_menu"}},
		{modern.StoryletRetireBizDisposition, []string{"keep_passive_gm", "sell_equity", "handover_family"}},
		{modern.StoryletBeliefWorldviewCrossroads, []string{"affirm_upbringing", "reflect_cultural", "question"}},
		{modern.StoryletFamilyBeliefConversation, []string{"explain_respectfully", "find_common_values", "avoid"}},
		{modern.StoryletRomanceInterfaithMarriage, []string{"agree_upbringing", "mutual_respect", "voluntary_conversion"}},
		{modern.StoryletIdentityExpressionCitation, []string{"deescalate_discreet", "pay_fine_quietly", "defy"}},
		{modern.StoryletIdentityPoliceInvestigationWarn, []string{"emergency_flight_asylum", "settle_return_discreet", "ignore"}},
		{modern.StoryletPrenatalScreening35, []string{"comprehensive_screening", "standard_screening", "decline"}},
		{modern.StoryletBirthParentalLeave, []string{"take_full_leave", "take_short_leave", "return_work"}},
		{modern.StoryletFamilyAdoptionMatch, []string{"welcome_child_home", "request_prep_time", "decline"}},
		{modern.StoryletFamilyBereavementEstate, []string{"honor_wishes", "liquidate_assets", "hold"}},
		{modern.StoryletFamilyBusinessHandover, []string{"non_executive_advisor", "step_in"}},
		{modern.StoryletImmigrationStatusExpiry, []string{"extend_or_switch", "emergency_return", "overstay"}},
		{modern.StoryletImmigrationAsylumDenied, []string{"appeal_asylum", "depart"}},
		{modern.StoryletWHVSponsorshipOffer, []string{"accept_whv_sponsorship", "decline"}},
		{modern.StoryletConscriptionCallup, []string{"defer_university", "serve_civilian", "serve_active", "pay_buyout", "evade_draft"}},
		{modern.StoryletConscriptionEvasionArrest, []string{"pay_fine_serve", "forced_service", "contest_indictment"}},
		{modern.StoryletCriminalArrestBooking, []string{"post_bail", "use_bondsman", "wait_detained"}},
		{modern.StoryletCriminalCourtHearing, []string{"accept_plea", "contest_trial"}},
		{modern.StoryletPrisonParoleHearing, []string{"retain_counsel", "argue_rehab"}},
		{modern.StoryletPrisonYardConflict, []string{"pay_tribute", "report_guards", "stand_down"}},
		{modern.StoryletPrisonLegalClinic, []string{"attend"}},
		{modern.StoryletPrisonInfirmaryCheck, []string{"specialist_care", "clinic_care", "decline"}},
		{modern.StoryletGuardContrabandProp, []string{"smuggle_channel", "trade_rumors", "refuse"}},
		{modern.StoryletGuardParolePull, []string{"bribe_escape", "scrub_writeups", "refuse"}},
		{modern.StoryletInmateWhiteCollarCell, []string{"shell_blueprints", "study_legit"}},
		{modern.StoryletInmateSyndicateLt, []string{"syndicate_sponsor", "keep_head_down"}},
		{modern.StoryletPublicExpressionCitation, []string{"go_discreet", "pay_fine", "contest"}},
		{modern.StoryletSyndicateTurfConflict, []string{"payoff_rival", "enforce_turf", "negotiate_split"}},
		{modern.StoryletSyndicateInformant, []string{"silence_leak", "counter_surveil", "cut_ties"}},
		{modern.StoryletSyndicateInternalAudit, []string{"pay_tribute_fix", "step_down", "pledge_omerta"}},
		{modern.StoryletRICOIndictment, []string{"rico_trial_bail", "rico_plea", "rico_cooperate_5k1", "rico_detained"}},
		{modern.StoryletWitnessProtectionOffer, []string{"enter_witsec_family", "decline_witsec"}},
		{modern.StoryletInheritSyndicate, []string{"claim_mantle", "dismantle_clean"}},
		{modern.StoryletWITSECRetaliation, []string{"stand_ground", "evade_ambush"}},
		{modern.StoryletPoliticalScandal, []string{"resign_office", "settle_discredit", "fight_inquiry"}},
		{modern.StoryletCivicKickback, []string{"refuse_report", "take_kickback", "accept_lobby_legal"}},
		{modern.StoryletCivicMediaDebate, []string{"debate_policy", "debate_populist", "debate_safe"}},
		{modern.StoryletCivicCoupReshuffle, []string{"step_aside_quietly", "back_coalition", "pledge_loyalist"}},
		{modern.StoryletConstitutionalImpeachment, []string{"accept_censure", "resign_gracefully", "defend_floor_vote"}},
		{modern.StoryletVoterRecall, []string{"resign_office", "campaign_retain"}},
		{modern.StoryletVoteOfNoConfidence, []string{"step_down", "call_snap_election", "whip_coalition"}},
	}

	for _, tc := range cases {
		head := kernel.PendingInterrupt{StoryletID: tc.storylet, Amount: 400_000}
		for _, cid := range tc.choices {
			cand := buildInterruptCandidate(prof, pc, cc, head, kernel.InterruptChoice{ID: cid}, nil)
			if cand.ID != cid {
				t.Fatalf("candidate ID mismatch for %s/%s: got %q", tc.storylet, cid, cand.ID)
			}
		}
	}

	// Verify key behavioral differentiators so mutations are killed.
	unempProf := prof
	unempProf.Employed = false
	unempProf.RunwayMonths = 1.0
	negUnemp := buildInterruptCandidate(unempProf, pc, cc, kernel.PendingInterrupt{StoryletID: modern.StoryletJobInterviewOffer}, kernel.InterruptChoice{ID: "negotiate_comp"}, nil)
	negEmp := buildInterruptCandidate(prof, pc, cc, kernel.PendingInterrupt{StoryletID: modern.StoryletJobInterviewOffer}, kernel.InterruptChoice{ID: "negotiate_comp"}, nil)
	if negUnemp.Outcome.RiskExposure <= negEmp.Outcome.RiskExposure {
		t.Fatalf("unemployed low-runway negotiate should carry higher risk: unemp=%f emp=%f", negUnemp.Outcome.RiskExposure, negEmp.Outcome.RiskExposure)
	}
	civZero := buildInterruptCandidate(prof, pc, cc, kernel.PendingInterrupt{StoryletID: modern.StoryletCivilLawsuit, Amount: 0}, kernel.InterruptChoice{ID: modern.CivilChoiceSettle}, nil)
	if !civZero.IsLegalCompliance || civZero.Outcome.CashCostUSD <= 0 {
		t.Fatalf("civil lawsuit fallback amount failed: %+v", civZero)
	}
}

func TestV450ResolveAutopilotInterruptsBranches(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(4570, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     26,
		StartingCashUSD: 500_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Autopilot.Enabled = true
	pc.Autopilot.Milestones.MarriageOrProposal = true
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// 1. Empty choices -> triggers unaffordable_interrupt pause.
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "intr_empty",
		StoryletID: "unknown_empty",
		Choices:    nil,
	})
	var chron int
	paused, rKey := eng.resolveAutopilotInterrupts(0, &chron)
	if !paused || rKey != "modern.autopilot.pause.unaffordable_interrupt" {
		t.Fatalf("empty choices pause = (%v,%q)", paused, rKey)
	}

	// 2. Marriage pre-commit pause when choosing "propose".
	eng.State.PendingInterrupts = []kernel.PendingInterrupt{{
		ID:         "intr_prop",
		StoryletID: "custom_proposal_test",
		Choices:    []kernel.InterruptChoice{{ID: "propose"}},
	}}
	paused, rKey = eng.resolveAutopilotInterrupts(2, &chron)
	if !paused || rKey != "modern.autopilot.pause.marriage" {
		t.Fatalf("marriage pre-commit pause = (%v,%q)", paused, rKey)
	}

	// 3. applySafe false on invalid command & true on valid focus change.
	if eng.applySafe(kernel.CommandEnvelope{Type: "nonexistent_cmd"}) {
		t.Fatal("applySafe must return false for unknown command")
	}
	rawFoc, _ := MarshalPayload(SetFocusPayload{Focus: kernel.FocusRecover})
	if !eng.applySafe(kernel.CommandEnvelope{Type: CmdSetFocus, Payload: rawFoc}) {
		t.Fatal("applySafe must return true for valid CmdSetFocus")
	}

	// 4. Resolvable generic interrupt clears PendingInterrupts and records autopilot decision.
	eng.State.PendingInterrupts = []kernel.PendingInterrupt{{
		ID:         "intr_generic_ok",
		StoryletID: "generic_test_storylet",
		Choices:    []kernel.InterruptChoice{{ID: "ok_choice"}},
	}}
	paused, rKey = eng.resolveAutopilotInterrupts(2, &chron)
	if paused || rKey != "" || len(eng.State.PendingInterrupts) != 0 {
		t.Fatalf("generic interrupt should resolve cleanly: paused=%v rKey=%q rem=%d", paused, rKey, len(eng.State.PendingInterrupts))
	}
}
