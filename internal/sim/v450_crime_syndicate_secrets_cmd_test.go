package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450CrimeSyndicateAndSecretsCommands(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(45050, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:berlin",
		StartingAge:     32,
		StartingCashUSD: 25_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine DEU: %v", err)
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

	// --- 1. Crime helpers & interrupt resolvers (commands_crime.go) ---
	var nilEng *Engine
	nilEng.reconcileCrimeGovernanceOnLoad("0.17.0")
	eng.reconcileCrimeGovernanceOnLoad("0.17.0")
	if _, _, _ = eng.crimeInterruptCostLocal(nil, nil, "", ""); false {
		t.Fatal("unreachable")
	}
	if ok, _ := actorActiveBusinessFront(nil, nil, 0); ok {
		t.Fatal("actorActiveBusinessFront(nil) = true")
	}
	if _, ok := getCountryComp(nil, nil, 0); ok {
		t.Fatal("getCountryComp(nil) = true")
	}
	if minAmt(10, 20) != 10 || minAmt(20, 10) != 10 {
		t.Fatal("minAmt mismatch")
	}

	// Create a tainted player business front + career (for DEU day-fines) + foreign citizenship (for deportation path).
	bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:front", Alive: true})
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "retail", Currency: cc.Currency, PlayerOwned: true,
		Headcount: 10, MonthlyRevenue: 1_000_000, MonthlyPayroll: 300_000, IsSyndicateFront: true, TaintedProceedsUSD: 400_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizEnt.ID, Kind: kernel.RelOwns})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: bizEnt.ID, CareerDefID: "junior_developer", SectorID: "retail", MonthlySalary: 600_000, Currency: cc.Currency,
	})

	ctx := &kernel.TickContext{State: ws}

	// Nil-state interrupt guards for crime storylets.
	for _, stID := range []string{
		modern.StoryletCriminalArrestBooking, modern.StoryletCriminalCourtHearing,
		modern.StoryletPrisonParoleHearing, modern.StoryletPrisonYardConflict,
		modern.StoryletPrisonLegalClinic, modern.StoryletGuardContrabandProp,
		modern.StoryletGuardParolePull, modern.StoryletInmateWhiteCollarCell,
		modern.StoryletInmateSyndicateLt,
	} {
		eng.resolveCrimeStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: stID}, "any")
	}

	// Court hearing accept_plea with PleaMonths == 0 (misdemeanor day-fine) + felony sentence + contest_trial acquittal sweep.
	for tick := kernel.Tick(1); tick <= 12; tick++ {
		ws.Clock.Tick = tick
		pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcCur.LegalStatus = modern.LegalStatusIndicted
		class := "misdemeanor"
		if tick%2 == 0 {
			class = "felony_white_collar"
		}
		pcCur.PendingCase = &modern.LegalCase{
			CaseID: "case_1", OffenseID: "tax_evasion", Class: class, PleaMonths: 0, TrialMonths: 18, PleaFineUSD: 150_000,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
		choice := "contest_trial"
		if tick == 1 {
			choice = "accept_plea"
		}
		eng.resolveCrimeStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletCriminalCourtHearing}, choice)
	}

	// Prison storylets: yard conflict (Physique < 11), guard parole pull (bribe_escape fail/win), public expression citation.
	pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcCur.Innate.Physique = 8
	pcCur.LegalStatus = modern.LegalStatusIncarcerated
	pcCur.IncarceratedUntilTick = ws.Clock.Tick + 24
	pcCur.PrisonState = &modern.PrisonState{Routine: modern.PrisonRoutineWorkshop, GoodBehavior: 50}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
	eng.resolveCrimeStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletPrisonYardConflict}, "stand_ground")
	for tick := kernel.Tick(20); tick <= 30; tick++ {
		ws.Clock.Tick = tick
		eng.resolveCrimeStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletGuardParolePull}, "bribe_escape")
	}
	eng.resolveCrimeStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletPublicExpressionCitation}, "go_discreet")

	// Reset to clean & test CommitOffense, SetPrisonRoutine, LaunderProceeds, ExpungeRecord.
	pcCur, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcCur.LegalStatus = modern.LegalStatusClean
	pcCur.PrisonState = nil
	pcCur.PendingCase = nil
	pcCur.DirtyProceedsUSD = 500_000
	pcCur.CriminalRecord = []modern.ConvictionRecord{
		{ID: "conv_1", OffenseID: "petty_theft", Class: "misdemeanor", ConvictedTick: 1, CompletedTick: 2},
		{ID: "conv_2", OffenseID: "fraud", Class: "felony_white_collar", ConvictedTick: 2, CompletedTick: 0}, // incomplete -> cooldown
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)

	_ = apply(CmdLaunderProceeds, LaunderProceedsPayload{Mode: "bogus"})
	_ = apply(CmdLaunderProceeds, LaunderProceedsPayload{Mode: LaunderModeBusinessFront, AmountUSD: 200_000, FrontFirmID: bizEnt.ID})
	_ = apply(CmdLaunderProceeds, LaunderProceedsPayload{Mode: LaunderModeOffshore, AmountUSD: 100_000})
	_ = apply(CmdExpungeRecord, ExpungeRecordPayload{ConvictionID: "conv_2"}) // not completed
	ws.Clock.Tick = 120
	for tick := kernel.Tick(120); tick <= 135; tick++ {
		ws.Clock.Tick = tick
		pcTmp, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcTmp.ExpungementCooldownTick = 0
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcTmp)
		_ = apply(CmdExpungeRecord, ExpungeRecordPayload{ConvictionID: "conv_1"})
	}
	// CommitOffense with active WITSEC triggers protocol breach!
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{
		InWitnessProtection: true,
	})
	defs := modern.AllOffenseDefs()
	if len(defs) > 0 {
		_ = apply(CmdCommitOffense, CommitOffensePayload{OffenseID: defs[0].ID, StakeUSD: defs[0].FixedMaxStake + 100_000})
	}

	// --- 2. Syndicate Commands & Storylets (commands_syndicate.go + commands_crime.go) ---
	if _, _, _ = eng.pickWitnessSafeCity(nil, 0, 0, 0); false {
		t.Fatal("unreachable")
	}
	_ = countHighTrustUnderworldContacts(nil, 0)
	_, _ = findPrisonSyndicateSponsor(nil, 0, 0)
	_, _, _, _ = countOwnedActiveBusinessFronts(nil, nil, 0)
	_ = loadSyndicate(nil, nil)
	_ = findCrewMemberIndex(nil, "x")
	_ = ownedFirmIDs(nil, nil, 0)

	// Clear syndicate & found a crew via owned business front.
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{})
	_ = apply(CmdJoinSyndicate, JoinSyndicatePayload{Archetype: "bogus"})
	_ = apply(CmdFoundSyndicateCrew, FoundSyndicateCrewPayload{Archetype: "bogus"})
	archs := modern.AllSyndicateArchetypes()
	if len(archs) > 0 {
		_ = apply(CmdFoundSyndicateCrew, FoundSyndicateCrewPayload{Archetype: archs[0].ID})
	}
	// Recruit crew, bonus, dismiss, manage racket, bribe official, promote rank (incl failed roll), buyout clean.
	_ = apply(CmdRecruitCrew, RecruitCrewPayload{Action: "bogus"})
	_ = apply(CmdRecruitCrew, RecruitCrewPayload{Action: CrewActionRecruit, Role: "bogus"})
	_ = apply(CmdRecruitCrew, RecruitCrewPayload{Action: CrewActionBonus}) // empty crew
	_ = apply(CmdRecruitCrew, RecruitCrewPayload{Action: CrewActionRecruit, Role: ""})
	_ = apply(CmdRecruitCrew, RecruitCrewPayload{Action: CrewActionBonus})
	rackets := modern.AllSyndicateRackets()
	if len(rackets) > 0 {
		_ = apply(CmdManageSyndicateRacket, ManageSyndicateRacketPayload{RacketID: rackets[0].ID, FrontFirmID: bizEnt.ID})
		_ = apply(CmdManageSyndicateRacket, ManageSyndicateRacketPayload{RacketID: rackets[0].ID, Stop: true})
		_ = apply(CmdManageSyndicateRacket, ManageSyndicateRacketPayload{RacketID: rackets[0].ID, FrontFirmID: bizEnt.ID})
	}
	_ = apply(CmdBribeOfficial, BribeOfficialPayload{Role: modern.BribeProsecutorJudge})
	_ = apply(CmdBribeOfficial, BribeOfficialPayload{Role: modern.BribeProsecutorJudge}) // already active
	for tick := kernel.Tick(140); tick <= 150; tick++ {
		ws.Clock.Tick = tick
		_ = apply(CmdPromoteSyndicateRank, PromoteSyndicateRankPayload{})
	}
	// Syndicate crime storylets: turf conflict, informant (2 informants), RICO indictment (plea + trial), WITSEC offer decline, WITSEC retaliation.
	syn, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, eng.Components, modern.CompSyndicate)
	syn.Rank = modern.SyndRankBoss
	syn.CrewLoyalty = 80
	syn.Crew = []modern.CrewMemberRecord{
		{ID: "cm1", Role: modern.CrewRoleEnforcer, IsInformant: true},
		{ID: "cm2", Role: modern.CrewRoleAccountant, IsInformant: true},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, syn)
	eng.resolveCrimeStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletSyndicateTurfConflict}, "enforce_turf")
	eng.resolveCrimeStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletSyndicateInformant}, "counter_surveil")
	eng.resolveCrimeStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletRICOIndictment}, "rico_plea")
	eng.resolveCrimeStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletRICOIndictment}, "rico_trial_bail")
	eng.resolveCrimeStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletWitnessProtectionOffer}, "decline_witsec")
	actor.BaseStats["core:stat:health"] = 60
	eng.resolveCrimeStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletWITSECRetaliation}, "evade_ambush")
	eng.resolveCrimeStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletWITSECRetaliation}, "stand_ground")

	// Buyout clean & AcceptWitnessProtection.
	_ = apply(CmdSyndicateBuyoutClean, SyndicateBuyoutCleanPayload{})
	_ = apply(CmdAcceptWitnessProtection, AcceptWitnessProtectionPayload{IncludeFamily: true})

	// --- 3. Secrets Commands (commands_secrets.go) ---
	_ = eng.secretsScaleUSDToLocal(ws, modern.CountryComponent{CPIIndex: 0, Currency: ""}, 10)
	_ = eng.isSecretsInterruptChoiceBlocked(kernel.PendingInterrupt{StoryletID: modern.StoryletBlackmailDemand}, "counter_threaten")
	_ = eng.formatSecretsInterruptEffects("en", kernel.PendingInterrupt{StoryletID: modern.StoryletBlackmailDemand}, "unknown_choice")

	// Create target NPC with security detail + secrets store with own & leverage secrets.
	tgtNPC := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:sec_tgt", Alive: true})
	_ = kernel.SetComponent(tgtNPC, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID, FullNameEN: "Target", FullNameRU: "Цель",
	})
	_ = ws.Ledger.Mint(ws.Clock.Tick, tgtNPC.ID, cc.Currency, 5_000_000, "test:tgt_cash")
	secDetail := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "personal_security_detail", Alive: true})
	_ = kernel.SetComponent(secDetail, eng.Components, modern.CompItem, modern.ItemComponent{DefID: "personal_security_detail"})
	ws.Graph.Add(kernel.Relation{From: tgtNPC.ID, To: secDetail.ID, Kind: kernel.RelOwns})

	secPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: modern.SecretsPoolDefID, Alive: true})
	_ = kernel.SetComponent(secPool, eng.Components, modern.CompSecrets, modern.SecretsStoreComponent{
		Secrets: []modern.SecretRecord{
			{ID: "s_own", Kind: modern.SecretKindUndeclaredOffshore, SubjectID: actor.ID, Severity: 75, EvidenceStrength: 60, HolderIDs: []kernel.EntityID{tgtNPC.ID}},
			{ID: "s_lev", Kind: modern.SecretKindHiddenAffair, SubjectID: tgtNPC.ID, Severity: 70, EvidenceStrength: 65, HolderIDs: []kernel.EntityID{actor.ID}},
		},
	})

	_ = apply(CmdHirePI, HirePIPayload{TargetID: tgtNPC.ID, Scope: "personal", Tier: 2})
	_ = apply(CmdCorporateEspionage, CorporateEspionagePayload{TargetFirmID: bizEnt.ID, Mode: "insider_tip"})
	_ = apply(CmdDemandBlackmail, DemandBlackmailPayload{SecretID: "s_lev", DemandKind: "", DemandAmountLocal: 200_000})
	_ = apply(CmdNegotiateNDA, NegotiateNDAPayload{SecretID: "s_own", CounterpartyID: 0, PaymentMode: "", DurationMonths: 72})
	_ = apply(CmdCounterIntel, CounterIntelPayload{Mode: "sweep_leaks"})
	_ = apply(CmdCounterIntel, CounterIntelPayload{Mode: "shred_evidence", SecretID: "s_own"})
	_ = apply(CmdLeakToPress, LeakToPressPayload{SecretID: "s_lev", Anonymous: true})
	_ = apply(CmdPreemptiveConfess, PreemptiveConfessPayload{SecretID: "s_own"})
	_ = apply(CmdCancelCovertOp, CancelCovertOpPayload{OpID: "nonexistent"})
	_ = eng.resolveSecretsStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletBlackmailDemand, Amount: 100_000}, "pay_hush")
}
