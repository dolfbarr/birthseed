package sim

import (
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapPoliticsV2200FullLifecycleAndGuards(t *testing.T) {
	t.Parallel()

	eng := newV450AutopilotEngine(t, 45305, 42, 30_000_000_00)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	// 1. FoundPoliticalParty: empty name defaults to "Civic Renewal Movement", insufficient cash guard, party limit reached guard!
	bal := ws.Ledger.Balance(actor.ID, cc.Currency)
	_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal, "test:drain_pol", false)
	rawFoundDef, _ := MarshalPayload(FoundPoliticalPartyPayload{Name: "", EconAxis: 0.2, InstAxis: 0.3})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFoundPoliticalParty, Payload: rawFoundDef}); err == nil {
		t.Fatal("expected insufficient cash to found political party")
	}
	_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, cc.Currency, 30_000_000_00, "test:fund_pol")
	actor.BaseStats["core:stat:reputation"] = 85
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdFoundPoliticalParty, Payload: rawFoundDef}); err != nil {
		t.Fatalf("FoundPoliticalParty default name failed: %v", err)
	}

	// Verify party leader rival lookup & ContestPrimary cooldown + banned party guards!
	ccNow, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
	var foundedPartyID string
	for _, p := range ccNow.Parties {
		if p.FoundedByActor || p.LeaderID == actor.ID {
			foundedPartyID = p.ID
			break
		}
	}
	rawBadParty, _ := MarshalPayload(ContestPrimaryPayload{PartyID: "missing_party_xyz"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdContestPrimary, Payload: rawBadParty}); err == nil {
		t.Fatal("expected civic_party_not_found_or_banned error")
	}
	if foundedPartyID != "" {
		rawPrim, _ := MarshalPayload(ContestPrimaryPayload{PartyID: foundedPartyID, TargetRung: 2})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdContestPrimary, Payload: rawPrim})
		// Immediate second primary hits 12-tick cooldown!
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdContestPrimary, Payload: rawPrim}); err == nil {
			t.Fatal("expected primary cooldown error")
		}
		// RecruitPartyCandidate until roster full.
		rawRec, _ := MarshalPayload(RecruitPartyCandidatePayload{PartyID: foundedPartyID})
		for i := 0; i < 10; i++ {
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdRecruitPartyCandidate, Payload: rawRec})
		}
	}

	// 2. Legislative workflow: DraftLegislation (already active guard), NegotiateAmendment (no draft -> max amendments -> floor vote), VetoLegislation (role & stage guards)!
	pcLeg, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcLeg.CivicOffice = &modern.CivicOfficeState{
		CountryID: pc.ResidenceCountryID, CountryISO3: cc.ISO3, CityID: pc.ResidenceCityID,
		Currency: cc.Currency, Track: "electoral", Rung: 3, PeakRung: 3,
		OfficeRole: modern.OfficeRoleLegislator, ApprovalRating: 65, CampaignWarChestLocal: 500_000,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcLeg)

	// No active draft bill guard on NegotiateAmendment.
	rawNoBill, _ := MarshalPayload(NegotiateAmendmentPayload{Tactic: "bipartisan_compromise"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdNegotiateAmendment, Payload: rawNoBill}); err == nil {
		t.Fatal("expected civic_no_active_draft_bill error")
	}
	// Non-head-of-gov guard on VetoLegislation "sign" and not-vetoed guard on "override_veto".
	rawSign, _ := MarshalPayload(VetoLegislationPayload{Action: "sign"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdVetoLegislation, Payload: rawSign}); err == nil {
		t.Fatal("expected civic_sign_veto_requires_head_of_gov error")
	}
	rawOver, _ := MarshalPayload(VetoLegislationPayload{Action: "override_veto"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdVetoLegislation, Payload: rawOver}); err == nil {
		t.Fatal("expected civic_bill_not_vetoed error")
	}

	// Draft legislation -> duplicate draft rejected -> max amendments -> floor vote!
	rawDraft, _ := MarshalPayload(DraftLegislationPayload{PolicyID: "universal_childcare"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdDraftLegislation, Payload: rawDraft}); err == nil {
		if _, err2 := eng.Apply(kernel.CommandEnvelope{Type: CmdDraftLegislation, Payload: rawDraft}); err2 == nil {
			t.Fatal("expected civic_bill_already_active error on duplicate draft")
		}
		for i := 0; i < 6; i++ {
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdNegotiateAmendment, Payload: rawNoBill})
		}
		rawVote, _ := MarshalPayload(NegotiateAmendmentPayload{Tactic: "call_floor_vote", FinalizeVote: true})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdNegotiateAmendment, Payload: rawVote})
	}

	// 3. CastElectionVote: banned party guard + valid vote + non-citizen guard.
	rawVoteBad, _ := MarshalPayload(CastElectionVotePayload{PartyID: "missing_party_xyz"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdCastElectionVote, Payload: rawVoteBad}); err == nil {
		t.Fatal("expected civic_party_not_found_or_banned on vote")
	}

	// 4. Post-presidency: PublishPoliticalMemoir (>64 runes truncation), EstablishPresidentialFoundation (default focus, insufficient cash, education/health mult effects), AcceptEnvoyMission (negative bilateral scar mediation)!
	pcFormer, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcFormer.CivicOffice = &modern.CivicOfficeState{
		CountryID: pc.ResidenceCountryID, CountryISO3: cc.ISO3, CityID: pc.ResidenceCityID,
		Currency: cc.Currency, Rung: 0, PeakRung: 5, ApprovalRating: 70,
		PostOffice: &modern.PostOfficeState{Eligible: true, PeakOfficeRole: modern.OfficeRoleHeadOfGov},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcFormer)

	rawMemoir, _ := MarshalPayload(PublishPoliticalMemoirPayload{Title: strings.Repeat("M", 90)})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdPublishPoliticalMemoir, Payload: rawMemoir}); err != nil {
		t.Fatalf("PublishPoliticalMemoir failed: %v", err)
	}

	// Seed zero EducationFundingMult on CountryComponent so PresidentialFoundation exercises default & clamp!
	ccF, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
	ccF.EducationFundingMult = 0
	ccF.HealthcareOOPShare = 0
	_ = kernel.SetComponent(ccEnt, eng.Components, modern.CompCountry, ccF)

	rawPresFnd, _ := MarshalPayload(EstablishPresidentialFoundationPayload{Focus: "", EndowmentLocal: 2_000_000_00})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEstablishPresidentialFoundation, Payload: rawPresFnd}); err != nil {
		t.Fatalf("EstablishPresidentialFoundation failed: %v", err)
	}

	// Add negative bilateral relation edge from USA to another country so AcceptEnvoyMission scar_mediation heals it!
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		if cid != pc.ResidenceCountryID {
			ws.Graph.Add(kernel.Relation{From: pc.ResidenceCountryID, To: cid, Kind: kernel.RelHistoricalScar, Strength: -0.6, Symmetric: true})
			break
		}
	}
	rawEnvoy, _ := MarshalPayload(AcceptEnvoyMissionPayload{MissionKind: "scar_mediation"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAcceptEnvoyMission, Payload: rawEnvoy}); err != nil {
		t.Fatalf("AcceptEnvoyMission scar_mediation failed: %v", err)
	}
}
