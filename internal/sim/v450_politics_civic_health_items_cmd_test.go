package sim

import (
	"errors"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450PoliticsCivicHealthAndItemsCommands(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(45051, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     42,
		StartingCashUSD: 25_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine USA: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	apply := func(cmdType string, payload any) error {
		var raw []byte
		if payload != nil {
			raw, _ = MarshalPayload(payload)
		}
		return eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: cmdType, Payload: raw})
	}
	ctx := &kernel.TickContext{State: ws}

	// --- 1. Politics v2200 & Civic Commands (commands_politics_v2200.go + commands_civic.go) ---
	if clampIntLocal(1, 5, 10) != 5 || clampIntLocal(20, 5, 10) != 10 {
		t.Fatal("clampIntLocal mismatch")
	}
	normalizeNationalBudgetShares(nil, 0)
	nb := &modern.NationalBudgetState{HealthcareShare: 0.9, EducationShare: 0.9, WelfareShare: 0.9, DefenseShare: 0.9, InfraShare: 0.9}
	normalizeNationalBudgetShares(nb, 4.5)
	_ = scaledCivicWage(ws, modern.CityComponent{MedianFormalWage: 0}, cc)
	_ = spawnPoliticalRivalNPCs(nil, nil, 0, 0, nil, "", 0)

	// Cast vote, found party, set platform, recruit candidate, contest primary.
	_ = apply(CmdCastElectionVote, CastElectionVotePayload{PartyID: "nonexistent"})
	if len(cc.Parties) > 0 {
		_ = apply(CmdCastElectionVote, CastElectionVotePayload{PartyID: cc.Parties[0].ID})
	}
	_ = apply(CmdFoundPoliticalParty, FoundPoliticalPartyPayload{Name: "", EconAxis: 0.2, InstAxis: 0.3, SeedTreasuryLocal: 500_000})
	cc, _, _ = kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
	var partyID string
	for _, pt := range cc.Parties {
		if pt.FoundedByActor || pt.LeaderID == actor.ID {
			partyID = pt.ID
			break
		}
	}
	if partyID == "" && len(cc.Parties) > 0 {
		partyID = cc.Parties[0].ID
	}
	if partyID != "" {
		_ = apply(CmdSetPartyPlatform, SetPartyPlatformPayload{PartyID: partyID, EconAxis: -0.1, InstAxis: 0.4})
		_ = apply(CmdRecruitPartyCandidate, RecruitPartyCandidatePayload{PartyID: partyID})
		_ = apply(CmdContestPrimary, ContestPrimaryPayload{PartyID: partyID, TargetRole: modern.OfficeRoleLegislator, TargetRung: 3})
	}

	// Declare candidacy, campaign actions, civic appointment, illicit funds, enact policy.
	_ = apply(CmdDeclareCandidacy, DeclareCandidacyPayload{TargetRung: 2, NominationPath: "bogus"})
	_ = apply(CmdDeclareCandidacy, DeclareCandidacyPayload{TargetRung: 2, NominationPath: modern.NominationIndependent, PartyID: partyID, SelfFundLocal: 100_000})
	_ = apply(CmdCampaignAction, CampaignActionPayload{Kind: "bogus"})
	_ = apply(CmdCampaignAction, CampaignActionPayload{Kind: modern.CivicActTownHall})
	_ = apply(CmdCampaignAction, CampaignActionPayload{Kind: modern.CivicActMediaBlitz})
	_ = apply(CmdApplyCivicAppointment, ApplyCivicAppointmentPayload{TargetRung: 3, TargetRole: modern.OfficeRoleCabinet, Portfolio: ""})

	// Put actor in legislative / speaker / head-of-gov office to exercise legislation, amendment, veto, budget, policy cooldowns, VP resign, post-office.
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.CivicOffice = &modern.CivicOfficeState{
		Rung: 4, OfficeRole: modern.OfficeRoleSpeakerLead, PartyID: partyID,
		ApprovalRating: 60, CampaignWarChestLocal: 500_000,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	_ = apply(CmdDraftLegislation, DraftLegislationPayload{PolicyID: modern.CivicPolicyTaxCut})
	_ = apply(CmdNegotiateAmendment, NegotiateAmendmentPayload{Tactic: "bogus"})
	_ = apply(CmdNegotiateAmendment, NegotiateAmendmentPayload{Tactic: modern.AmendPartyWhip, FinalizeVote: false})
	_ = apply(CmdNegotiateAmendment, NegotiateAmendmentPayload{Tactic: modern.AmendPartyWhip, FinalizeVote: true})
	_ = apply(CmdVetoLegislation, VetoLegislationPayload{Action: "bogus"})

	// Test Veto + Override as HeadOfGov / Rung 4.
	cc, _, _ = kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
	cc.ActiveBill = &modern.LegislativeBillState{ID: "bill_v", PolicyID: modern.CivicPolicyTaxCut, Stage: modern.BillStageExecutiveDesk, SupportBps: 5200}
	_ = kernel.SetComponent(ccEnt, eng.Components, modern.CompCountry, cc)
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.CivicOffice.OfficeRole = modern.OfficeRoleHeadOfGov
	pc.CivicOffice.Rung = 5
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = apply(CmdVetoLegislation, VetoLegislationPayload{Action: "veto"})
	_ = apply(CmdVetoLegislation, VetoLegislationPayload{Action: "override_veto"})

	_ = apply(CmdSetNationalBudget, SetNationalBudgetPayload{
		TaxRatePct: 28, HealthcareShare: 0.25, EducationShare: 0.20, WelfareShare: 0.25, DefenseShare: 0.15, InfraShare: 0.15,
	})
	_ = apply(CmdEnactCivicPolicy, EnactCivicPolicyPayload{PolicyID: modern.CivicPolicyLocalPolicing})
	_ = apply(CmdEnactCivicPolicy, EnactCivicPolicyPayload{PolicyID: modern.CivicPolicyLocalPolicing}) // cooldown
	_ = apply(CmdAcceptIllicitCampaignFunds, AcceptIllicitCampaignFundsPayload{DirectKickback: true})

	// Civic & v2200 interrupt resolvers (impeachment, recall, no confidence, scandal, coup reshuffle).
	eng.resolveV2200CivicInterrupt(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletConstitutionalImpeachment}, "defend_floor_vote")
	eng.resolveV2200CivicInterrupt(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletVoterRecall}, "campaign_retain")
	eng.resolveV2200CivicInterrupt(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletVoteOfNoConfidence}, "whip_coalition")
	eng.resolveCivicStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletPoliticalScandal, Amount: 0}, "settle_discredit")
	eng.resolveCivicStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletCivicCoupReshuffle}, "back_coalition")

	// Resign cleanly as VP (sets penFrac = 0.30 & SecurityDetailActive = true), then post-office commands (memoir, foundation, envoy mission).
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.CivicOffice = &modern.CivicOfficeState{
		Rung: 4, OfficeRole: modern.OfficeRoleVP, ApprovalRating: 75, ScandalHeat: 10,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = apply(CmdResignCivicOffice, ResignCivicOfficePayload{})
	_ = apply(CmdPublishPoliticalMemoir, PublishPoliticalMemoirPayload{Title: ""})
	_ = apply(CmdEstablishPresidentialFoundation, EstablishPresidentialFoundationPayload{Focus: "bogus"})
	_ = apply(CmdEstablishPresidentialFoundation, EstablishPresidentialFoundationPayload{Focus: modern.FoundationFocusPublicHealth, EndowmentLocal: 2_000_000})
	_ = apply(CmdAcceptEnvoyMission, AcceptEnvoyMissionPayload{MissionKind: "", TargetISO3: "DEU"})

	// --- 2. Health Commands & Reconcilers (commands_health.go) ---
	var nilEng *Engine
	nilEng.reconcileCountriesForHealthOnLoad("0.10.0")
	// Zero out one SimLOD country's health fields and run reconcileCountriesForHealthOnLoad("0.10.0")!
	if poolEnt := eng.findSimLODPool(); poolEnt != nil {
		if lod, okL, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, eng.Components, modern.CompSimLOD); okL && len(lod.Countries) > 0 {
			lod.Countries[0].Region = ""
			lod.Countries[0].HealthcareRegime = ""
			lod.Countries[0].PaidSickTier = ""
			lod.Countries[0].IllnessRiskMult = 0
			lod.Countries[0].HealthcareOOPShare = 0
			lod.Countries[0].TobaccoPrev = 0
			lod.Countries[0].AUDPrev = 0
			_ = kernel.SetComponent(poolEnt, eng.Components, modern.CompSimLOD, lod)
			eng.reconcileCountriesForHealthOnLoad("0.10.0")
		}
	}
	if ok, _ := hasEligibleMedicalCondition(modern.HealthComponent{Chronics: []modern.ChronicCondition{{Kind: "copd", Stage: "uncontrolled"}}}); !ok {
		t.Fatal("expected uncontrolled chronic to be eligible for medical leave")
	}

	_ = apply(CmdPreventiveScreening, nil)
	_ = apply(CmdAttendTherapy, nil)
	_ = apply(CmdTakeVacation, VacationPayload{Mode: "abroad", TargetISO3: "DEU", TripStyle: "comfort", Companions: modern.TripCompPartner})
	_ = apply(CmdStartSabbatical, SabbaticalPayload{Months: 3, Abroad: true, TargetISO3: "ZZZ"})
	_ = apply(CmdStartSabbatical, SabbaticalPayload{Months: 3, Abroad: true, TargetISO3: "DEU"})
	_ = apply(CmdEndSabbaticalEarly, nil)
	_ = apply(CmdTakeMedicalLeave, MedicalLeavePayload{Months: 12})
	_ = apply(CmdAdoptPet, AdoptPetPayload{Species: modern.PetSpeciesDog, Origin: "shelter"})
	// Toggle HRT ON then OFF.
	_ = apply(CmdToggleHRT, ToggleHRTPayload{})
	_ = apply(CmdToggleHRT, ToggleHRTPayload{})

	// Pet lost search & litter interrupt resolvers.
	for tick := kernel.Tick(1); tick <= 12; tick++ {
		ws.Clock.Tick = tick
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
		if len(hc.Pets) == 0 {
			hc.Pets = []modern.PetRecord{{ID: "p_lost", Species: modern.PetSpeciesDog, AgeMonths: 12}}
			_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)
		}
		eng.resolvePetLostSearch(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletPetLostSearch}, "search_neighborhood")
	}
	eng.resolvePetLitter(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletPetLitter}, "rehome_all")

	// --- 3. Items Commands (commands_items.go) ---
	// Re-enroll lapsed subscription item + tax_legal_retainer + FinanceAutoLoan guards + SellItem subscription cancel.
	var subDefID, vehDefID string
	for id, def := range eng.Bundle.Items {
		if def.Surface == kernel.SurfaceSubscription && subDefID == "" {
			subDefID = id
		}
		if def.Slot == "vehicle" && vehDefID == "" {
			vehDefID = id
		}
	}
	if subDefID != "" {
		subEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: subDefID, Alive: true})
		_ = kernel.SetComponent(subEnt, eng.Components, modern.CompItem, modern.ItemComponent{
			DefID: subDefID, Surface: string(kernel.SurfaceSubscription), SubscriptionActive: false, UpkeepLapsed: true, Currency: cc.Currency,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: subEnt.ID, Kind: kernel.RelOwns})
		_ = apply(CmdBuyItem, BuyItemPayload{ItemDefID: subDefID})
		_ = apply(CmdSellItem, SellItemPayload{ItemID: subEnt.ID})
	}
	_ = apply(CmdBuyItem, BuyItemPayload{ItemDefID: "tax_legal_retainer"})
	if vehDefID != "" {
		// FinanceAutoLoan guards: bad credit score, then valid financed purchase.
		actor.BaseStats["core:stat:credit_score"] = 500
		_ = apply(CmdBuyItem, BuyItemPayload{ItemDefID: vehDefID, FinanceAutoLoan: true, DownPaymentPct: 0, TermMonths: 999})
		actor.BaseStats["core:stat:credit_score"] = 780
		_ = apply(CmdBuyItem, BuyItemPayload{ItemDefID: vehDefID, FinanceAutoLoan: true, DownPaymentPct: 0.25, TermMonths: 48})
		_ = apply(CmdBuyItem, BuyItemPayload{ItemDefID: "tax_legal_retainer", TradeInVehicleID: "v1"})
	}
	if err := apply(CmdSellItem, SellItemPayload{ItemID: 999999}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("sell nonexistent item = %v", err)
	}
}
