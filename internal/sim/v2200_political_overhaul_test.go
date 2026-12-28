package sim_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV2200GrandPoliticalOverhaulEndToEndJ1ToJ4(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(220101, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       40,
		StartingEducation: 92,
		StartingCashUSD:   80_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:reputation"] = 85
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Innate.Charisma = 16
	pc.EarnedDegrees = append(pc.EarnedDegrees, modern.EarnedDegree{Tier: modern.DegreeMasters, MajorID: "public_policy_diplomacy", CountryISO3: "USA"})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// 0. Verify CommandDurationMonths == 0 for all 12 new v2.20.0 commands and SimVersion >= "2.20.0".
	if sim.SimVersion != "2.20.0" && sim.SimVersion != "2.21.0" && sim.SimVersion != "2.22.0" && sim.SimVersion != "2.23.0" && sim.SimVersion != "2.23.1" && sim.SimVersion != "2.23.2" && sim.SimVersion != "3.0.0" && sim.SimVersion != "3.1.0" && sim.SimVersion != "3.1.1" && sim.SimVersion != "3.2.0" && sim.SimVersion != "3.2.2" && sim.SimVersion != "4.0.0" && sim.SimVersion != "4.1.0" && sim.SimVersion != "4.2.0" && sim.SimVersion != "4.3.0" && sim.SimVersion != "4.4.0" && sim.SimVersion != "4.5.0" && sim.SimVersion != "4.6.0" && sim.SimVersion != "4.7.0" && sim.SimVersion != "4.8.0" && sim.SimVersion != "4.8.1" && sim.SimVersion != "5.0.0" {
		t.Fatalf("SimVersion = %q, want 2.20.0..5.0.0", sim.SimVersion)
	}
	for _, cmd := range []string{
		sim.CmdContestPrimary, sim.CmdFoundPoliticalParty, sim.CmdSetPartyPlatform, sim.CmdRecruitPartyCandidate,
		sim.CmdDraftLegislation, sim.CmdNegotiateAmendment, sim.CmdVetoLegislation, sim.CmdSetNationalBudget,
		sim.CmdCastElectionVote, sim.CmdPublishPoliticalMemoir, sim.CmdEstablishPresidentialFoundation, sim.CmdAcceptEnvoyMission,
	} {
		if d := eng.CommandDurationMonths(kernel.CommandEnvelope{Type: cmd}); d != 0 {
			t.Fatalf("CommandDurationMonths(%s) = %d, want 0", cmd, d)
		}
	}

	// 1. J3 Citizen Voting for non-politician adult citizen (PT-17 / QA-26: requires explicit party_id & active election window).
	cEntVote := ws.Entities.Get(pc.ResidenceCountryID)
	ccVote, _, _ := kernel.GetComponent[modern.CountryComponent](cEntVote, eng.Components, modern.CompCountry)
	ccVote.NextElectionTick = ws.Clock.Tick + 2
	_ = kernel.SetComponent(cEntVote, eng.Components, modern.CompCountry, ccVote)
	cvInit := eng.QueryCivicOffice("en")
	if len(cvInit.Parties) == 0 {
		t.Fatal("expected seeded country parties")
	}
	civicMustApply(t, eng, sim.CmdCastElectionVote, sim.CastElectionVotePayload{PartyID: cvInit.Parties[0].ID})
	pcVoted, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcVoted.VotesCastCount != 1 {
		t.Fatalf("expected VotesCastCount=1, got %d", pcVoted.VotesCastCount)
	}

	// 2. J1 Found Political Party, Set Platform, Recruit real KindPerson NPC candidates, Contest Primary.
	civicMustApply(t, eng, sim.CmdFoundPoliticalParty, sim.FoundPoliticalPartyPayload{
		Name: "Liberty Civic Alliance", EconAxis: 0.35, InstAxis: 0.75, SeedTreasuryLocal: 1_000_000,
	})
	civicMustApply(t, eng, sim.CmdSetPartyPlatform, sim.SetPartyPlatformPayload{EconAxis: 0.25, InstAxis: 0.80})
	civicMustApply(t, eng, sim.CmdRecruitPartyCandidate, sim.RecruitPartyCandidatePayload{})

	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	var playerPartyID string
	for _, pt := range cc.Parties {
		if pt.FoundedByActor {
			playerPartyID = pt.ID
			if len(pt.CandidateIDs) != 1 {
				t.Fatalf("expected 1 recruited NPC candidate, got %d", len(pt.CandidateIDs))
			}
			candEnt := ws.Entities.Get(pt.CandidateIDs[0])
			if candEnt == nil || candEnt.Kind != kernel.KindPerson || !candEnt.Alive {
				t.Fatalf("expected real KindPerson candidate entity, got %+v", candEnt)
			}
		}
	}
	if playerPartyID == "" {
		t.Fatal("expected FoundedByActor party persisted on CountryComponent")
	}

	// Major nomination pathway requires winning primary when PartyID is specified.
	majorPartyID := cc.Parties[0].ID
	rawNeedPrim, _ := sim.MarshalPayload(sim.DeclareCandidacyPayload{
		TargetRung: 3, TargetRole: modern.OfficeRoleLegislator, NominationPath: modern.NominationMajor, PartyID: majorPartyID,
	})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDeclareCandidacy, Payload: rawNeedPrim}); prev.Valid {
		t.Fatal("expected major nomination with PartyID to require winning contest_primary first")
	}

	// Win primary for player's own party (high boost) and declare candidacy with real KindPerson rivals.
	wonPrimary := false
	for i := 0; i < 10 && !wonPrimary; i++ {
		ws.Clock.Tick += 12
		civicMustApply(t, eng, sim.CmdContestPrimary, sim.ContestPrimaryPayload{PartyID: playerPartyID, TargetRole: modern.OfficeRoleGovernor, TargetRung: 3})
		pcChk, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcChk.CivicOffice != nil && pcChk.CivicOffice.PrimaryWon && len(pcChk.CivicOffice.CampaignRivalIDs) >= 2 {
			wonPrimary = true
		}
	}
	if !wonPrimary {
		t.Fatal("expected party founder to win primary within 10 tries")
	}

	// Declare Independent & Major candidacies; test Cabinet Minister appointment (R4-Cab Finance).
	civicMustApply(t, eng, sim.CmdDeclareCandidacy, sim.DeclareCandidacyPayload{
		TargetRung: 3, TargetRole: modern.OfficeRoleGovernor, NominationPath: modern.NominationIndependent, SelfFundLocal: 500_000,
	})
	cvCamp := eng.QueryCivicOffice("en")
	if !cvCamp.CampaignActive || len(cvCamp.Rivals) < 2 {
		t.Fatalf("expected active campaign with >=2 real rival NPCs, got %+v", cvCamp.Rivals)
	}
	civicMustApply(t, eng, sim.CmdResignCivicOffice, sim.ResignCivicOfficePayload{})

	// Apply for Cabinet Minister (Finance) appointment in CPRES.
	civicMustApply(t, eng, sim.CmdApplyCivicAppointment, sim.ApplyCivicAppointmentPayload{
		TargetRung: 4, TargetRole: modern.OfficeRoleCabinet, Portfolio: modern.CabinetFinance,
	})
	civicMustApply(t, eng, sim.CmdResignCivicOffice, sim.ResignCivicOfficePayload{})

	// 3. J3 3-Stage Legislation (Draft -> Negotiate Amendment -> Floor Vote -> Veto -> Supermajority Override & Sign).
	pcLeg, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcLeg.CivicOffice = &modern.CivicOfficeState{
		CountryID: pcLeg.ResidenceCountryID, CountryISO3: "USA", CityID: pcLeg.ResidenceCityID, Currency: kernel.ReserveCurrency,
		Track: modern.CivicModeElectoral, Rung: 5, OfficeRole: modern.OfficeRoleHeadOfGov,
		TitleKey: "modern.civic.title.president", ApprovalRating: 72, TermEndTick: ws.Clock.Tick + 48, PeakRung: 5,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcLeg)

	civicMustApply(t, eng, sim.CmdDraftLegislation, sim.DraftLegislationPayload{PolicyID: modern.CivicPolicyJudicialReform})
	civicMustApply(t, eng, sim.CmdNegotiateAmendment, sim.NegotiateAmendmentPayload{Tactic: modern.AmendBipartisanCompromise})
	civicMustApply(t, eng, sim.CmdNegotiateAmendment, sim.NegotiateAmendmentPayload{Tactic: modern.AmendPartyWhip})
	civicMustApply(t, eng, sim.CmdNegotiateAmendment, sim.NegotiateAmendmentPayload{Tactic: modern.AmendCallFloorVote, FinalizeVote: true})

	ccBill, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	if ccBill.ActiveBill == nil || ccBill.ActiveBill.Stage != modern.BillStageExecutiveDesk {
		t.Fatalf("expected bill on executive_desk after amendments + floor vote, got %+v", ccBill.ActiveBill)
	}
	// Test Veto -> Supermajority Override!
	ccBill.ActiveBill.SupportBps = 7200
	_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, ccBill)
	civicMustApply(t, eng, sim.CmdVetoLegislation, sim.VetoLegislationPayload{Action: modern.VetoActionVeto})
	civicMustApply(t, eng, sim.CmdVetoLegislation, sim.VetoLegislationPayload{Action: modern.VetoActionOverride})
	ccOvr, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	if ccOvr.ActiveBill.Stage != modern.BillStageOverridden {
		t.Fatalf("expected overridden stage at 72%% support, got %s", ccOvr.ActiveBill.Stage)
	}

	// Draft second bill & Executive Sign it into law.
	civicMustApply(t, eng, sim.CmdDraftLegislation, sim.DraftLegislationPayload{PolicyID: modern.CivicPolicyEduFunding})
	civicMustApply(t, eng, sim.CmdNegotiateAmendment, sim.NegotiateAmendmentPayload{Tactic: modern.AmendFiscalConcession})
	civicMustApply(t, eng, sim.CmdNegotiateAmendment, sim.NegotiateAmendmentPayload{Tactic: modern.AmendUnionBacking})
	civicMustApply(t, eng, sim.CmdNegotiateAmendment, sim.NegotiateAmendmentPayload{Tactic: modern.AmendCallFloorVote, FinalizeVote: true})
	civicMustApply(t, eng, sim.CmdVetoLegislation, sim.VetoLegislationPayload{Action: modern.VetoActionSign})

	// 4. J3 Annual National Budget Allocation wired into macro & markets.
	civicMustApply(t, eng, sim.CmdSetNationalBudget, sim.SetNationalBudgetPayload{
		TaxRatePct: 0.28, HealthcareShare: 0.25, EducationShare: 0.22, WelfareShare: 0.25, DefenseShare: 0.13, InfraShare: 0.15,
	})
	ccBud, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	if ccBud.NationalBudget == nil || ccBud.IncomeTaxRate != 0.28 {
		t.Fatalf("expected enacted NationalBudget at 28%% tax, got %+v tax=%.2f", ccBud.NationalBudget, ccBud.IncomeTaxRate)
	}

	// 5. J3 Formal Constitutional Impeachment (censure & removal WITHOUT criminal indictment), Recall & No Confidence interrupts.
	applyIntr := func(intr kernel.PendingInterrupt, ch string) {
		t.Helper()
		ws.PendingInterrupts = []kernel.PendingInterrupt{intr}
		r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: ch})
		if _, aErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r}); aErr != nil {
			t.Fatalf("resolve %s/%s: %v", intr.StoryletID, ch, aErr)
		}
	}
	applyIntr(modern.BuildConstitutionalImpeachmentInterrupt(ws.Clock.Tick, 0.55, "modern.civic.title.president"), "accept_censure")
	pcCen, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcCen.CivicOffice.CensuredCount != 1 || pcCen.LegalStatus == modern.LegalStatusIndicted || pcCen.PendingCase != nil {
		t.Fatalf("expected political censure without criminal indictment, got censured=%d legal=%s pending=%+v", pcCen.CivicOffice.CensuredCount, pcCen.LegalStatus, pcCen.PendingCase)
	}
	applyIntr(modern.BuildVoterRecallInterrupt(ws.Clock.Tick+1, 0.80, "modern.civic.title.president"), "campaign_retain")
	applyIntr(modern.BuildVoteOfNoConfidenceInterrupt(ws.Clock.Tick+2, 0.70, 0.60), "call_snap_election")

	// 6. J4 Clean resignation from R5 unlocks Post-Presidency: Memoir -> CompCreative, Foundation -> MemoryAnchor, Envoy -> RelHistoricalScar.
	civicMustApply(t, eng, sim.CmdResignCivicOffice, sim.ResignCivicOfficePayload{})
	cvPost := eng.QueryCivicOffice("en")
	if cvPost.PostOffice == nil || !cvPost.PostOffice.Eligible || !cvPost.PostOffice.PensionActive || !cvPost.PostOffice.SecurityDetailActive {
		t.Fatalf("expected PostOffice unlocked with pension + security detail after R5 step-down, got %+v", cvPost.PostOffice)
	}

	civicMustApply(t, eng, sim.CmdPublishPoliticalMemoir, sim.PublishPoliticalMemoirPayload{Title: "A Republic Tested"})
	cs, _, _ := kernel.GetComponent[modern.CreativeStudioComponent](actor, eng.Components, modern.CompCreative)
	if len(cs.Catalog) == 0 {
		t.Fatal("expected published political memoir registered in CompCreative catalog")
	}

	civicMustApply(t, eng, sim.CmdEstablishPresidentialFoundation, sim.EstablishPresidentialFoundationPayload{Focus: modern.FoundationFocusDiplomacy})
	civicMustApply(t, eng, sim.CmdAcceptEnvoyMission, sim.AcceptEnvoyMissionPayload{MissionKind: modern.EnvoyMissionScarMediation})

	pcFin, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcFin.CivicOffice.PostOffice.EnvoyMissionsCompleted != 1 || !pcFin.CivicOffice.PostOffice.FoundationEstablished {
		t.Fatalf("expected PostOffice foundation & envoy recorded: %+v", pcFin.CivicOffice.PostOffice)
	}
	if len(pcFin.MemoryAnchors) < 2 {
		t.Fatalf("expected MemoryAnchors recorded for party/memoir/foundation, got %d", len(pcFin.MemoryAnchors))
	}

	// Verify wire_bridge query.civic projection includes parties, active_bill, national_budget, post_office.
	gv, err := eng.WireQueryGenericView("en", "query.civic", nil)
	if err != nil {
		t.Fatalf("QueryGenericView(query.civic): %v", err)
	}
	if gv.Meta["parties"] == nil || gv.Meta["national_budget"] == nil || gv.Meta["post_office"] == nil {
		t.Fatalf("expected enriched query.civic wire meta, got %+v", gv.Meta)
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation failed: %v", err)
	}
}

func TestV2200ValidationGuardsInterruptBranchesAndAutopilot(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(220202, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       38,
		StartingEducation: 90,
		StartingCashUSD:   50_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	mustFail := func(cmd string, payload any) {
		t.Helper()
		raw, _ := sim.MarshalPayload(payload)
		if _, aErr := eng.Apply(kernel.CommandEnvelope{Type: cmd, Payload: raw}); aErr == nil {
			t.Fatalf("expected %s to fail", cmd)
		}
	}

	// Guard checks before office/party/post-office.
	mustFail(sim.CmdSetPartyPlatform, sim.SetPartyPlatformPayload{EconAxis: 0.1, InstAxis: 0.1})
	mustFail(sim.CmdRecruitPartyCandidate, sim.RecruitPartyCandidatePayload{})
	mustFail(sim.CmdDraftLegislation, sim.DraftLegislationPayload{PolicyID: "bad_pol"})
	mustFail(sim.CmdDraftLegislation, sim.DraftLegislationPayload{PolicyID: modern.CivicPolicyEduFunding})
	mustFail(sim.CmdNegotiateAmendment, sim.NegotiateAmendmentPayload{Tactic: modern.AmendPartyWhip})
	mustFail(sim.CmdVetoLegislation, sim.VetoLegislationPayload{Action: modern.VetoActionSign})
	mustFail(sim.CmdSetNationalBudget, sim.SetNationalBudgetPayload{})
	mustFail(sim.CmdPublishPoliticalMemoir, sim.PublishPoliticalMemoirPayload{})
	mustFail(sim.CmdEstablishPresidentialFoundation, sim.EstablishPresidentialFoundationPayload{Focus: "invalid"})
	mustFail(sim.CmdAcceptEnvoyMission, sim.AcceptEnvoyMissionPayload{MissionKind: "invalid"})
	mustFail(sim.CmdDeclareCandidacy, sim.DeclareCandidacyPayload{TargetRung: 2, NominationPath: "bad_path"})
	mustFail(sim.CmdApplyCivicAppointment, sim.ApplyCivicAppointmentPayload{TargetRung: 4, TargetRole: modern.OfficeRoleCabinet, Portfolio: "bad_port"})

	// Citizen vote cooldown, explicit party_id & underage block (QA-26: open scheduled election window).
	pcVote2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cEntVote2 := ws.Entities.Get(pcVote2.ResidenceCountryID)
	ccVote2, _, _ := kernel.GetComponent[modern.CountryComponent](cEntVote2, eng.Components, modern.CompCountry)
	ccVote2.NextElectionTick = ws.Clock.Tick + 2
	_ = kernel.SetComponent(cEntVote2, eng.Components, modern.CompCountry, ccVote2)
	cv2 := eng.QueryCivicOffice("en")
	votePID := cv2.Parties[0].ID
	mustFail(sim.CmdCastElectionVote, sim.CastElectionVotePayload{})
	civicMustApply(t, eng, sim.CmdCastElectionVote, sim.CastElectionVotePayload{PartyID: votePID})
	mustFail(sim.CmdCastElectionVote, sim.CastElectionVotePayload{PartyID: votePID})

	// Found party low-rep guard, then boost rep -> duplicate founding guard -> recruit until full.
	actor.BaseStats["core:stat:reputation"] = 20
	mustFail(sim.CmdFoundPoliticalParty, sim.FoundPoliticalPartyPayload{Name: "Too Early"})
	actor.BaseStats["core:stat:reputation"] = 75
	civicMustApply(t, eng, sim.CmdFoundPoliticalParty, sim.FoundPoliticalPartyPayload{Name: "A Very Long Political Party Name Exceeding Forty Eight Characters Easily"})
	mustFail(sim.CmdFoundPoliticalParty, sim.FoundPoliticalPartyPayload{Name: "Duplicate"})

	// Exercise Governor & Cabinet policy levers via CmdEnactCivicPolicy + NationalBudget validation & cooldown.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.CivicOffice = &modern.CivicOfficeState{
		CountryID: pc.ResidenceCountryID, CountryISO3: "USA", CityID: pc.ResidenceCityID, Currency: kernel.ReserveCurrency,
		Track: modern.CivicModeElectoral, Rung: 5, OfficeRole: modern.OfficeRoleHeadOfGov,
		TitleKey: "modern.civic.title.president", ApprovalRating: 65, TermEndTick: ws.Clock.Tick + 60, PeakRung: 5,
		PostOffice: &modern.PostOfficeState{Eligible: true, PeakOfficeRole: modern.OfficeRoleHeadOfGov},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	for _, pol := range []string{
		modern.CivicPolicyRegionalZoning, modern.CivicPolicyRegionalInfra, modern.CivicPolicyDisasterPrep,
		modern.CivicPolicyJudicialReform, modern.CivicPolicyDefenseAct, modern.CivicPolicyForeignTradeAct,
		modern.CivicPolicyLaborReform, modern.CivicPolicyCivicInfraBill,
	} {
		ws.Clock.Tick += 12
		civicMustApply(t, eng, sim.CmdEnactCivicPolicy, sim.EnactCivicPolicyPayload{PolicyID: pol})
	}

	// National budget bad sum -> default budget -> cooldown.
	mustFail(sim.CmdSetNationalBudget, sim.SetNationalBudgetPayload{TaxRatePct: 0.25, HealthcareShare: 0.50, EducationShare: 0.50, WelfareShare: 0.50})
	civicMustApply(t, eng, sim.CmdSetNationalBudget, sim.SetNationalBudgetPayload{})
	mustFail(sim.CmdSetNationalBudget, sim.SetNationalBudgetPayload{})

	// Post-office foundation variants, envoy variants (trade_pact, global_summit), invalid focus/kind, cooldowns.
	mustFail(sim.CmdEstablishPresidentialFoundation, sim.EstablishPresidentialFoundationPayload{Focus: "bad_focus"})
	mustFail(sim.CmdEstablishPresidentialFoundation, sim.EstablishPresidentialFoundationPayload{Focus: modern.FoundationFocusPublicHealth, EndowmentLocal: 100})
	civicMustApply(t, eng, sim.CmdEstablishPresidentialFoundation, sim.EstablishPresidentialFoundationPayload{Focus: modern.FoundationFocusPublicHealth})
	mustFail(sim.CmdEstablishPresidentialFoundation, sim.EstablishPresidentialFoundationPayload{Focus: modern.FoundationFocusScholarships})

	mustFail(sim.CmdAcceptEnvoyMission, sim.AcceptEnvoyMissionPayload{MissionKind: "bad_kind"})
	civicMustApply(t, eng, sim.CmdAcceptEnvoyMission, sim.AcceptEnvoyMissionPayload{MissionKind: modern.EnvoyMissionTradePact})
	mustFail(sim.CmdAcceptEnvoyMission, sim.AcceptEnvoyMissionPayload{MissionKind: modern.EnvoyMissionGlobalSummit})
	ws.Clock.Tick += 12
	civicMustApply(t, eng, sim.CmdAcceptEnvoyMission, sim.AcceptEnvoyMissionPayload{MissionKind: modern.EnvoyMissionGlobalSummit})

	// Exercise remaining interrupt choice branches + Autopilot Surface 1 on all 3 v2.20.0 interrupts.
	applyChoice := func(intr kernel.PendingInterrupt, ch string) {
		ws.PendingInterrupts = []kernel.PendingInterrupt{intr}
		raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: ch})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
			t.Fatalf("resolve %s/%s: %v", intr.StoryletID, ch, err)
		}
	}
	for _, tc := range []struct {
		intr kernel.PendingInterrupt
		ch   string
	}{
		{modern.BuildConstitutionalImpeachmentInterrupt(ws.Clock.Tick, 0.50, "modern.civic.title.president"), "defend_floor_vote"},
		{modern.BuildConstitutionalImpeachmentInterrupt(ws.Clock.Tick+1, 0.50, "modern.civic.title.president"), "resign_gracefully"},
		{modern.BuildVoterRecallInterrupt(ws.Clock.Tick+2, 0.50, "modern.civic.title.president"), "resign_office"},
		{modern.BuildVoteOfNoConfidenceInterrupt(ws.Clock.Tick+3, 0.50, 0.80), "whip_coalition"},
		{modern.BuildVoteOfNoConfidenceInterrupt(ws.Clock.Tick+4, 0.50, 0.80), "step_down"},
	} {
		pcR, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcR.CivicOffice.Rung = 5
		pcR.CivicOffice.OfficeRole = modern.OfficeRoleHeadOfGov
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcR)
		applyChoice(tc.intr, tc.ch)
	}

	// Autopilot Surface 1 auto-resolution of all 3 v2.20.0 interrupts.
	pcA, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcA.Autopilot.Enabled = true
	pcA.Autopilot.Preset = modern.AutopilotPresetBalanced
	pcA.CivicOffice.Rung = 5
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcA)
	for _, intr := range []kernel.PendingInterrupt{
		modern.BuildConstitutionalImpeachmentInterrupt(ws.Clock.Tick+10, 0.55, "modern.civic.title.president"),
		modern.BuildVoterRecallInterrupt(ws.Clock.Tick+11, 0.55, "modern.civic.title.president"),
		modern.BuildVoteOfNoConfidenceInterrupt(ws.Clock.Tick+12, 0.55, 0.70),
	} {
		ws.PendingInterrupts = []kernel.PendingInterrupt{intr}
		if _, err := eng.Advance(1); err != nil {
			t.Fatalf("autopilot Advance(%s): %v", intr.StoryletID, err)
		}
	}

	// OPB regime blocks party founding; MJA absolute monarchy blocks citizen voting.
	engCHN, _ := sim.NewPlayableModernEngine(220203, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "CHN", StartingAge: 35, StartingCashUSD: 10_000_000,
	})
	rawFP, _ := sim.MarshalPayload(sim.FoundPoliticalPartyPayload{Name: "Blocked"})
	if prev := engCHN.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFoundPoliticalParty, Payload: rawFP}); prev.Valid {
		t.Fatal("expected OPB CHN to block found_political_party")
	}
	engSAU, _ := sim.NewPlayableModernEngine(220204, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "SAU", StartingAge: 35, StartingCashUSD: 10_000_000,
	})
	rawVote, _ := sim.MarshalPayload(sim.CastElectionVotePayload{})
	if prev := engSAU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCastElectionVote, Payload: rawVote}); prev.Valid {
		t.Fatal("expected absolute monarchy SAU to block cast_election_vote")
	}
}
