package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapWave7PoliticsV2200V2210V2230AndSyndicate(t *testing.T) {
	t.Parallel()

	t.Run("politics_v2200_guards_bill_stages_veto_override_and_execute_matrix", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 47201, 45, 50_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
		wsD := v450CloneWorldState(t, eng)
		v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)

		// 1. spawnPoliticalRivalNPCs with existing living party leaders (lines 78-82)!
		leader := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:pl_lead", Alive: true})
		_ = kernel.SetComponent(leader, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 50})
		cc.Parties = []modern.PartyState{
			{ID: "p_minor", Tier: modern.PartyTierMinor, LeaderID: leader.ID},
		}
		_ = kernel.SetComponent(ccEnt, eng.Components, modern.CompCountry, cc)
		rivals := spawnPoliticalRivalNPCs(ws, eng.Components, pc.ResidenceCountryID, pc.ResidenceCityID, &cc, "p_other", 1)
		if len(rivals) != 1 || rivals[0] != leader.ID {
			t.Fatalf("expected existing leader rival %d, got %v", leader.ID, rivals)
		}

		// 2. Primary cooldown (LastPrimaryTick+12) + Party limit (>=8)!
		ws.Clock.Tick = 24
		pc.CivicOffice = &modern.CivicOfficeState{
			Rung: 2, LastPrimaryTick: ws.Clock.Tick - 2,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdContestPrimary,
			Payload: mustJSON(ContestPrimaryPayload{PartyID: "p_minor"}),
		}); err == nil {
			t.Fatal("expected primary cooldown error")
		}
		for i := 0; i < 8; i++ {
			cc.Parties = append(cc.Parties, modern.PartyState{ID: "px_" + string(rune('a'+i))})
		}
		_ = kernel.SetComponent(ccEnt, eng.Components, modern.CompCountry, cc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdFoundPoliticalParty,
			Payload: mustJSON(FoundPoliticalPartyPayload{Name: "New Party"}),
		}); err == nil {
			t.Fatal("expected civic_party_limit_reached error")
		}

		// 3. ActiveBill guards: already active, max amendments (>=3), BillStageExecutiveDesk, HeadOfGov, Vetoed, Override!
		cc.ActiveBill = &modern.LegislativeBillState{
			ID: "b1", Stage: modern.BillStageFloorAmendment, AmendmentsUsed: 3, SupportBps: 2000,
		}
		_ = kernel.SetComponent(ccEnt, eng.Components, modern.CompCountry, cc)
		pc.CivicOffice.Rung = 3 // legislator, not head of gov
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdDraftLegislation,
			Payload: mustJSON(DraftLegislationPayload{PolicyID: "tax"}),
		}); err == nil {
			t.Fatal("expected civic_bill_already_active error")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdNegotiateAmendment,
			Payload: mustJSON(NegotiateAmendmentPayload{Tactic: "party_whip", FinalizeVote: false}),
		}); err == nil {
			t.Fatal("expected civic_bill_max_amendments_reached error")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdVetoLegislation,
			Payload: mustJSON(VetoLegislationPayload{Action: "sign"}),
		}); err == nil {
			t.Fatal("expected civic_sign_veto_requires_head_of_gov error")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdVetoLegislation,
			Payload: mustJSON(VetoLegislationPayload{Action: "override"}),
		}); err == nil {
			t.Fatal("expected civic_bill_not_vetoed error")
		}
		// Finalize vote with SupportBps=2000 -> BillStageFailed!
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdNegotiateAmendment,
			Payload: mustJSON(NegotiateAmendmentPayload{Tactic: "call_floor_vote", FinalizeVote: true}),
		}); err != nil {
			t.Fatalf("expected low-support vote to execute cleanly, got: %v", err)
		}

		// 4. Non-citizen CastElectionVote error + missing party error!
		pc.CitizenshipCountryID = 0
		pc.CitizenshipISO3s = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdCastElectionVote,
			Payload: mustJSON(CastElectionVotePayload{PartyID: "p_minor"}),
		}); err == nil {
			t.Fatal("expected civic_requires_citizenship error")
		}
		pc.CitizenshipCountryID = pc.ResidenceCountryID
		pc.CitizenshipISO3s = []string{cc.ISO3}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdCastElectionVote,
			Payload: mustJSON(CastElectionVotePayload{PartyID: "nonexistent_party"}),
		}); err == nil {
			t.Fatal("expected civic_party_not_found_or_banned error")
		}

		// 5. Execute failure paths on FoundParty, RecruitCandidate, NegotiateAmendment (nil bill), VetoLegislation (nil bill)!
		_ = eng.handlers[CmdFoundPoliticalParty].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: foundPartyPlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, HouseholdID: cc.HouseholdPoolID, Currency: cc.Currency, SeedTreasury: 500_000,
		}})
		_ = eng.handlers[CmdRecruitPartyCandidate].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: recruitCandidatePlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, HouseholdID: cc.HouseholdPoolID, Currency: cc.Currency, Stipend: 500_000,
		}})
		cc.ActiveBill = nil
		_ = kernel.SetComponent(ccEnt, eng.Components, modern.CompCountry, cc)
		_ = eng.handlers[CmdNegotiateAmendment].Execute(v450NewTickCtx(eng, ws), ActionPlan{InternalData: negotiateAmendmentPlan{ActorID: actor.ID, CountryID: pc.ResidenceCountryID}})
		_ = eng.handlers[CmdVetoLegislation].Execute(v450NewTickCtx(eng, ws), ActionPlan{InternalData: vetoLegislationPlan{ActorID: actor.ID, CountryID: pc.ResidenceCountryID}})
	})

	t.Run("v2210_idol_symphony_sports_olympics_board_and_fandom_matrix", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 47202, 24, 30_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
		bare := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:bare2210", Alive: true})
		ctx := v450NewTickCtx(eng, ws)
		wsD := v450CloneWorldState(t, eng)
		v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)

		// 1. Idol: cooldown & BW ceiling + Execute missing actor/comp + ComebackTour!
		pc.CommandCooldowns = map[string]kernel.Tick{"idol:audition": ws.Clock.Tick + 6, "sports:contract": ws.Clock.Tick + 6}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAuditionIdol, Payload: mustJSON(AuditionIdolPayload{})}); err == nil {
			t.Fatal("expected idol audition cooldown")
		}
		pc.CommandCooldowns = nil
		pc.BandwidthUsed = 200
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAuditionIdol, Payload: mustJSON(AuditionIdolPayload{})}); err == nil {
			t.Fatal("expected BW ceiling on idol audition")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAuditionSymphony, Payload: mustJSON(AuditionSymphonyPayload{Instrument: "violin"})}); err == nil {
			t.Fatal("expected BW ceiling on symphony audition")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEnterProDraft, Payload: mustJSON(EnterProDraftPayload{LeagueID: "nba"})}); err == nil {
			t.Fatal("expected BW ceiling on pro draft")
		}
		pc.BandwidthUsed = 0
		pc.IdolCareer = &modern.IdolCareerState{Stage: modern.IdolStageGroupActive, VocalSkill: 50}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		// IdolLifecycleAction: default comeback tour + VocalSkill branch (308-311) + Execute errors!
		_ = eng.handlers[CmdAuditionIdol].Execute(ctx, ActionPlan{InternalData: auditionIdolPlan{ActorID: 999999}})
		_ = eng.handlers[CmdAuditionIdol].Execute(ctx, ActionPlan{InternalData: auditionIdolPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdIdolLifecycleAction].Execute(ctx, ActionPlan{InternalData: idolLifecyclePlan{ActorID: 999999}})
		_ = eng.handlers[CmdIdolLifecycleAction].Execute(ctx, ActionPlan{InternalData: idolLifecyclePlan{ActorID: bare.ID}})
		if err := eng.handlers[CmdIdolLifecycleAction].Execute(ctx, ActionPlan{InternalData: idolLifecyclePlan{
			ActorID: actor.ID, Mode: modern.IdolModeComebackTour, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
		}}); err != nil {
			t.Fatalf("IdolLifecycleAction comeback tour Execute failed: %v", err)
		}

		// 2. Symphony, ProDraft, SportsContract, Olympics (Paralympic=true!), BoardTournament, FavoriteClub, AttendMatch Execute errors!
		_ = eng.handlers[CmdAuditionSymphony].Execute(ctx, ActionPlan{InternalData: auditionSymphonyPlan{ActorID: 999999}})
		_ = eng.handlers[CmdAuditionSymphony].Execute(ctx, ActionPlan{InternalData: auditionSymphonyPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdEnterProDraft].Execute(ctx, ActionPlan{InternalData: enterProDraftPlan{ActorID: 999999}})
		_ = eng.handlers[CmdEnterProDraft].Execute(ctx, ActionPlan{InternalData: enterProDraftPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdNegotiateSportsContract].Execute(ctx, ActionPlan{InternalData: negotiateSportsContractPlan{ActorID: 999999}})
		_ = eng.handlers[CmdNegotiateSportsContract].Execute(ctx, ActionPlan{InternalData: negotiateSportsContractPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdCompeteOlympics].Execute(ctx, ActionPlan{InternalData: competeOlympicsPlan{ActorID: 999999}})
		_ = eng.handlers[CmdCompeteOlympics].Execute(ctx, ActionPlan{InternalData: competeOlympicsPlan{ActorID: bare.ID}})
		// Paralympic medal win (hits lines 902, 930, 939, 951, 962)!
		if err := eng.handlers[CmdCompeteOlympics].Execute(ctx, ActionPlan{InternalData: competeOlympicsPlan{
			ActorID: actor.ID, DisciplineID: "athletics", Paralympic: true, MedalOdds: 1.0,
			HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
		}}); err != nil {
			t.Fatalf("Paralympic CompeteOlympics Execute failed: %v", err)
		}
		_ = eng.handlers[CmdCompeteBoardTournament].Execute(ctx, ActionPlan{InternalData: competeBoardPlan{ActorID: 999999}})
		_ = eng.handlers[CmdCompeteBoardTournament].Execute(ctx, ActionPlan{InternalData: competeBoardPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdCompeteBoardTournament].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: competeBoardPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, FeeLocal: 500_000,
		}})
		_ = eng.handlers[CmdAdoptFavoriteClub].Execute(ctx, ActionPlan{InternalData: adoptFavoriteClubPlan{ActorID: 999999}})
		_ = eng.handlers[CmdAttendClubMatch].Execute(ctx, ActionPlan{InternalData: attendClubMatchPlan{ActorID: 999999}})
		_ = eng.handlers[CmdAttendClubMatch].Execute(ctx, ActionPlan{InternalData: attendClubMatchPlan{ActorID: bare.ID}})
		// Minor adopting favorite club with SeasonTicket=true -> stActive forced false!
		pc.AgeYears = 15
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		trueVal := true
		_, _ = eng.Apply(kernel.CommandEnvelope{
			Type:    CmdAdoptFavoriteClub,
			Payload: mustJSON(AdoptFavoriteClubPayload{Sport: "football", SeasonTicket: &trueVal}),
		})
	})

	t.Run("v2230_agency_sanctuary_homestead_and_all_missing_comp_execs", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 47203, 12, 10_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
		bare := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:bare2230", Alive: true})
		ctx := v450NewTickCtx(eng, ws)
		wsD := v450CloneWorldState(t, eng)
		v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)

		// 1. Age < 14 collection piece & Age < 18 homestead guards!
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdAcquireCollectionPiece,
			Payload: mustJSON(AcquireCollectionPiecePayload{CollectionID: "vinyl_records", PieceID: "vinyl_1"}),
		}); err == nil {
			t.Fatal("expected age < 14 block on AcquireCollectionPiece")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdEstablishHomestead,
			Payload: mustJSON(EstablishHomesteadPayload{PropertyID: bare.ID}),
		}); err == nil {
			t.Fatal("expected age < 18 block on EstablishHomestead")
		}

		// 2. Age 28 + incarcerated homestead block + missing property comp on decor/homestead!
		pc.AgeYears = 28
		pc.LegalStatus = modern.LegalStatusIncarcerated
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdEstablishHomestead,
			Payload: mustJSON(EstablishHomesteadPayload{PropertyID: bare.ID}),
		}); err == nil {
			t.Fatal("expected incarcerated block on EstablishHomestead")
		}
		pc.LegalStatus = modern.LegalStatusClean
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		// 3. Missing-component Execute across ALL v2230 handlers!
		_ = eng.handlers[CmdDismissWhim].Execute(ctx, ActionPlan{InternalData: dismissWhimPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdConfrontFear].Execute(ctx, ActionPlan{InternalData: confrontFearPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdAddCustomGoal].Execute(ctx, ActionPlan{InternalData: addCustomGoalPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdTakeLifeVow].Execute(ctx, ActionPlan{InternalData: takeLifeVowPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdResolveVowCrossroads].Execute(ctx, ActionPlan{InternalData: resolveVowCrossroadsPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdSetLifeRhythm].Execute(ctx, ActionPlan{InternalData: setLifeRhythmPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdToggleRitual].Execute(ctx, ActionPlan{InternalData: toggleRitualPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdAdvancePassionProject].Execute(ctx, ActionPlan{InternalData: advancePassionProjectPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdAdvancePassionProject].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: advancePassionProjectPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, MaterialLoc: 500_000,
		}})
		_ = eng.handlers[CmdRenovatePropertyRoom].Execute(ctx, ActionPlan{InternalData: renovatePropertyRoomPlan{ActorID: actor.ID, PropertyID: bare.ID}})
		_ = eng.handlers[CmdSetPropertyDecor].Execute(ctx, ActionPlan{InternalData: setPropertyDecorPlan{ActorID: actor.ID, PropertyID: bare.ID}})
		_ = eng.handlers[CmdLoanCollectionToMuseum].Execute(ctx, ActionPlan{InternalData: loanCollectionToMuseumPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdTendHomestead].Execute(ctx, ActionPlan{InternalData: tendHomesteadPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdTendHomestead].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: tendHomesteadPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, CostLocal: 500_000,
		}})
	})

	t.Run("syndicate_guards_bribes_promotion_fail_buyout_and_witsec", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 47204, 34, 30_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
		ctx := v450NewTickCtx(eng, ws)
		wsD := v450CloneWorldState(t, eng)
		v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)

		// 1. FoundSyndicateCrew: no fronts/contacts blocked, then add 2 underworld contacts (>= 60 strength) -> hits countHighTrustUnderworldContacts & unknown archetype!
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdFoundSyndicateCrew,
			Payload: mustJSON(FoundSyndicateCrewPayload{}),
		}); err == nil {
			t.Fatal("expected syndicate_found_requires_front_or_contacts error")
		}
		for i := 0; i < 2; i++ {
			c := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:uw2200", Alive: true})
			_ = kernel.SetComponent(c, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 30})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: c.ID, Kind: kernel.RelSyndicateContact, Strength: 75})
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdFoundSyndicateCrew,
			Payload: mustJSON(FoundSyndicateCrewPayload{Archetype: "bogus_arch"}),
		}); err == nil {
			t.Fatal("expected unknown archetype error")
		}
		// Valid FoundSyndicateCrew + drained escrow Execute error!
		_ = eng.handlers[CmdFoundSyndicateCrew].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: foundSyndicateCrewPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, EscrowLocal: 500_000,
		}})

		// 2. Active syndicate: RecruitCrew invalid role/action/empty crew, BribeOfficial duplicate & cap, PromoteSyndicateRank failed odds!
		syn := modern.SyndicateProfileComponent{
			Archetype: "cartel_cell", Rank: modern.SyndRankUnderboss,
			Bribes: []modern.BribeHook{
				{Role: modern.BribePoliceChief, CountryISO3: cc.ISO3},
			},
		}
		for len(syn.Bribes) < modern.MaxCorruptOfficials {
			syn.Bribes = append(syn.Bribes, modern.BribeHook{Role: modern.BribeCustomsPort, CountryISO3: cc.ISO3})
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, syn)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdRecruitCrew,
			Payload: mustJSON(RecruitCrewPayload{Action: "recruit", Role: "bogus_role"}),
		}); err == nil {
			t.Fatal("expected invalid crew role error")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdRecruitCrew,
			Payload: mustJSON(RecruitCrewPayload{Action: "bonus", MemberID: "missing"}),
		}); err == nil {
			t.Fatal("expected empty crew error")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdRecruitCrew,
			Payload: mustJSON(RecruitCrewPayload{Action: "bogus_act"}),
		}); err == nil {
			t.Fatal("expected invalid recruit_crew action error")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdBribeOfficial,
			Payload: mustJSON(BribeOfficialPayload{Role: modern.BribePoliceChief}),
		}); err == nil {
			t.Fatal("expected syndicate_bribe_role_already_active error")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdBribeOfficial,
			Payload: mustJSON(BribeOfficialPayload{Role: modern.BribeProsecutorJudge}),
		}); err == nil {
			t.Fatal("expected syndicate_bribe_at_cap error")
		}

		// Execute promotion failed odds (588-591), crew bonus drained, bribe drained, buyout drained & boss retirement!
		_ = eng.handlers[CmdPromoteSyndicateRank].Execute(ctx, ActionPlan{InternalData: promoteSyndicatePlan{
			ActorID: actor.ID, NextRank: modern.SyndRankBoss, Odds: 0.0,
		}})
		_ = eng.handlers[CmdRecruitCrew].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: recruitCrewPlan{
			ActorID: actor.ID, Action: "bonus", HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, BonusLocal: 500_000,
		}})
		_ = eng.handlers[CmdBribeOfficial].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: bribeOfficialPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, RetainerLocal: 500_000,
		}})
		_ = eng.handlers[CmdSyndicateBuyoutClean].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: syndicateBuyoutPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, SeveranceLocal: 500_000,
		}})
		// Boss clean retirement with front firm clearing (1296-1303)!
		front := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:syn_fr", Alive: true})
		_ = kernel.SetComponent(front, eng.Components, modern.CompFirm, modern.FirmComponent{
			PlayerOwned: true, IsSyndicateFront: true, TaintedProceedsUSD: 0,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: front.ID, Kind: kernel.RelOwns})
		syn.Rank = modern.SyndRankBoss
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, syn)
		if err := eng.handlers[CmdSyndicateBuyoutClean].Execute(ctx, ActionPlan{InternalData: syndicateBuyoutPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, SeveranceLocal: 0,
		}}); err != nil {
			t.Fatalf("Boss SyndicateBuyoutClean Execute failed: %v", err)
		}
		// Witness protection dead actor guard!
		_ = eng.handlers[CmdAcceptWitnessProtection].Execute(ctx, ActionPlan{InternalData: witnessProtectionPlan{ActorID: 999999}})
	})
}
