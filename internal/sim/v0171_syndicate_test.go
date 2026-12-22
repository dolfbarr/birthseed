package sim_test

import (
	"bytes"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func mustApplySyndicate(t *testing.T, eng *sim.Engine, cmdType string, payload any) {
	t.Helper()
	var raw []byte
	if payload != nil {
		var err error
		raw, err = sim.MarshalPayload(payload)
		if err != nil {
			t.Fatalf("MarshalPayload(%s): %v", cmdType, err)
		}
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: cmdType, Payload: raw}); err != nil {
		t.Fatalf("Apply(%s) failed: %v", cmdType, err)
	}
}

func assertSyndicateBlockedENRU(t *testing.T, eng *sim.Engine, cmdType string, payload any, wantDetailSub string) {
	t.Helper()
	var raw []byte
	if payload != nil {
		raw, _ = sim.MarshalPayload(payload)
	}
	env := kernel.CommandEnvelope{Type: cmdType, Payload: raw}
	pEN := eng.Preview("en", env)
	pRU := eng.Preview("ru", env)
	if pEN.Valid || pRU.Valid {
		t.Fatalf("expected %s to be blocked (detail~=%q), got valid en=%v ru=%v", cmdType, wantDetailSub, pEN.Valid, pRU.Valid)
	}
	if pEN.ErrorText == "" || pRU.ErrorText == "" || pEN.ErrorText == pRU.ErrorText {
		t.Fatalf("expected localized EN/RU errors for %s: en=%q ru=%q", cmdType, pEN.ErrorText, pRU.ErrorText)
	}
	if strings.Contains(pEN.ErrorText, wantDetailSub) || strings.Contains(pRU.ErrorText, wantDetailSub) {
		t.Fatalf("raw detail code leaked into ErrorText for %s: en=%q ru=%q", cmdType, pEN.ErrorText, pRU.ErrorText)
	}
	if _, err := eng.Apply(env); err == nil || !strings.Contains(err.Error(), wantDetailSub) {
		t.Fatalf("expected Apply(%s) error containing %q, got %v", cmdType, wantDetailSub, err)
	}
}

func spawnSyndicateTestBusiness(ws *kernel.WorldState, eng *sim.Engine, ownerID kernel.EntityID, sector string, monthlyRevUSD kernel.Amount) kernel.EntityID {
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](ws.Entities.Get(ownerID), eng.Components, modern.CompPerson)
	bEnt := ws.Entities.Add(kernel.Entity{
		Kind:    kernel.KindBusiness,
		Alive:   true,
		NameRef: kernel.NewTextRef("modern.sector."+sector, nil),
	})
	_ = kernel.SetComponent(bEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID:         pc.ResidenceCityID,
		SectorID:       sector,
		Currency:       kernel.ReserveCurrency,
		PlayerOwned:    true,
		SeedCapital:    5_000_000,
		MonthlyRevenue: monthlyRevUSD,
		Headcount:      10,
	})
	_ = ws.Ledger.Mint(ws.Clock.Tick, bEnt.ID, kernel.ReserveCurrency, 2_000_000, "test:front_cash")
	ws.Graph.Add(kernel.Relation{From: ownerID, To: bEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	return bEnt.ID
}

func TestSyndicateTributeAndFrontLaunderConservation(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(17101, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 60_000_000, StartingEducation: 82,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Blocked checks before prerequisites met.
	assertSyndicateBlockedENRU(t, eng, sim.CmdJoinSyndicate, sim.JoinSyndicatePayload{}, "syndicate_requires_rep_30")
	assertSyndicateBlockedENRU(t, eng, sim.CmdFoundSyndicateCrew, sim.FoundSyndicateCrewPayload{}, "syndicate_found_requires_rep_50")
	assertSyndicateBlockedENRU(t, eng, sim.CmdPromoteSyndicateRank, nil, "syndicate_requires_membership")
	assertSyndicateBlockedENRU(t, eng, sim.CmdRecruitCrew, sim.RecruitCrewPayload{Action: sim.CrewActionRecruit}, "syndicate_crew_requires_capo")
	assertSyndicateBlockedENRU(t, eng, sim.CmdManageSyndicateRacket, sim.ManageSyndicateRacketPayload{RacketID: modern.RacketProtectionExtortion}, "syndicate_racket_requires_soldier")
	assertSyndicateBlockedENRU(t, eng, sim.CmdBribeOfficial, sim.BribeOfficialPayload{Role: modern.BribePoliceChief}, "syndicate_bribe_requires_soldier")
	assertSyndicateBlockedENRU(t, eng, sim.CmdSyndicateBuyoutClean, nil, "syndicate_buyout_requires_capo")
	assertSyndicateBlockedENRU(t, eng, sim.CmdAcceptWitnessProtection, sim.AcceptWitnessProtectionPayload{}, "witsec_requires_cooperation")

	// Sponsored prison entry starts at Soldier so recurring front rackets & upstream tribute unlock immediately.
	sponsor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(sponsor, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 42})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: sponsor.ID, Kind: kernel.RelSyndicateContact,
		Strength: 76, Tags: []string{"syndicate:" + modern.SyndicateMafiaCamorra},
	})
	beforeBytes, _ := eng.EncodeSnapshot()
	prevJoin := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdJoinSyndicate, Payload: []byte(`{}`)})
	afterBytes, _ := eng.EncodeSnapshot()
	if !bytes.Equal(beforeBytes, afterBytes) || !prevJoin.Valid {
		t.Fatalf("expected deterministic valid join_syndicate preview: valid=%v", prevJoin.Valid)
	}
	mustApplySyndicate(t, eng, sim.CmdJoinSyndicate, sim.JoinSyndicatePayload{SponsorID: sponsor.ID})

	// Bind front racket on a retail business & collect revenue + pay upstream boss tribute cleanly.
	frontID := spawnSyndicateTestBusiness(ws, eng, actor.ID, "retail", 10_000_000)
	techFrontID := spawnSyndicateTestBusiness(ws, eng, actor.ID, "tech", 10_000_000)
	assertSyndicateBlockedENRU(t, eng, sim.CmdManageSyndicateRacket, sim.ManageSyndicateRacketPayload{
		RacketID: modern.RacketProtectionExtortion, FrontFirmID: techFrontID,
	}, "syndicate_racket_sector_incompatible")

	mustApplySyndicate(t, eng, sim.CmdManageSyndicateRacket, sim.ManageSyndicateRacketPayload{
		RacketID: modern.RacketProtectionExtortion, FrontFirmID: frontID,
	})
	for i := 0; i < 4; i++ {
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d: %v", i, err)
		}
		for len(ws.PendingInterrupts) > 0 {
			h := ws.PendingInterrupts[0]
			mustApplySyndicate(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
				InterruptID: h.ID, ChoiceID: h.Choices[0].ID,
			})
		}
	}
	pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcNow.DirtyProceedsUSD <= 0 {
		t.Fatal("expected recurring bound front racket to accrue dirty proceeds")
	}

	// Verify front-bound laundering conserves ledger AND never inflates bizEnt balance!
	firmCashBefore := ws.Ledger.Balance(frontID, kernel.ReserveCurrency)
	mustApplySyndicate(t, eng, sim.CmdLaunderProceeds, sim.LaunderProceedsPayload{
		Mode: sim.LaunderModeBusinessFront, FrontFirmID: frontID, AmountUSD: 2_500_000,
	})
	if ws.Ledger.Balance(frontID, kernel.ReserveCurrency) != firmCashBefore {
		t.Fatal("Mode A laundering must NEVER inflate front business entity balance")
	}
	fcNow, _, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(frontID), eng.Components, modern.CompFirm)
	if fcNow.TaintedProceedsUSD < 2_500_000 || !fcNow.IsSyndicateFront {
		t.Fatalf("expected firm tainted proceeds >= 2_500_000 and IsSyndicateFront=true, got %+v", fcNow)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed after syndicate ticks + front launder: %v", err)
	}

	// Stop racket, promote to Capo, recruit/bonus/dismiss crew.
	mustApplySyndicate(t, eng, sim.CmdManageSyndicateRacket, sim.ManageSyndicateRacketPayload{
		RacketID: modern.RacketProtectionExtortion, FrontFirmID: frontID, Stop: true,
	})
	syn, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, eng.Components, modern.CompSyndicate)
	syn.MonthsInRank = 18
	syn.BossTrust = 92
	syn.CrewLoyalty = 80
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, syn)
	pcNow, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcNow.UnderworldRep = 75
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)

	ws.Clock.Tick += 5
	for i := 0; i < 6; i++ {
		ws.Clock.Tick++
		mustApplySyndicate(t, eng, sim.CmdPromoteSyndicateRank, nil)
		curSyn, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, eng.Components, modern.CompSyndicate)
		if curSyn.Rank >= modern.SyndRankCapo {
			break
		}
	}
	curSyn, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, eng.Components, modern.CompSyndicate)
	if curSyn.Rank < modern.SyndRankCapo {
		t.Fatalf("expected promotion to Capo (>=3), got rank=%d", curSyn.Rank)
	}

	mustApplySyndicate(t, eng, sim.CmdRecruitCrew, sim.RecruitCrewPayload{Action: sim.CrewActionRecruit, Role: modern.CrewRoleHacker})
	mustApplySyndicate(t, eng, sim.CmdRecruitCrew, sim.RecruitCrewPayload{Action: sim.CrewActionBonus})
	mustApplySyndicate(t, eng, sim.CmdRecruitCrew, sim.RecruitCrewPayload{Action: sim.CrewActionDismiss})

	// Test CmdExitBusiness while tainted deactivates bound rackets & adds +15 ComplianceRisk.
	mustApplySyndicate(t, eng, sim.CmdManageSyndicateRacket, sim.ManageSyndicateRacketPayload{
		RacketID: modern.RacketProtectionExtortion, FrontFirmID: frontID,
	})
	pcBeforeExit, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	mustApplySyndicate(t, eng, sim.CmdExitBusiness, sim.ExitBusinessPayload{BusinessID: frontID})
	pcAfterExit, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcAfterExit.ComplianceRisk < pcBeforeExit.ComplianceRisk+14.9 {
		t.Fatalf("expected ExitBusiness of tainted front to add +15 ComplianceRisk: before=%.1f after=%.1f", pcBeforeExit.ComplianceRisk, pcAfterExit.ComplianceRisk)
	}
	synAfterExit, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, eng.Components, modern.CompSyndicate)
	if modern.ActiveSyndicateRacketCount(synAfterExit) != 0 {
		t.Fatalf("expected ExitBusiness to deactivate bound rackets on %d", frontID)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC leak after ExitBusiness: %v", err)
	}
}

func TestLaunderFrontThroughputCapBlocksShellExploit(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(17102, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 30, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 30_000_000, StartingEducation: 80,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.DirtyProceedsUSD = 12_000_000 // $120K dirty cash
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Zero-revenue shell company must block BOTH explicit amount and [L] shortcut.
	shellID := spawnSyndicateTestBusiness(ws, eng, actor.ID, "retail", 0)
	assertSyndicateBlockedENRU(t, eng, sim.CmdLaunderProceeds, sim.LaunderProceedsPayload{
		Mode: sim.LaunderModeBusinessFront, FrontFirmID: shellID, AmountUSD: 1_000_000,
	}, "launder_exceeds_front_cap")
	assertSyndicateBlockedENRU(t, eng, sim.CmdLaunderProceeds, sim.LaunderProceedsPayload{
		Mode: sim.LaunderModeBusinessFront, FrontFirmID: shellID,
	}, "launder_exceeds_front_cap")

	// $100K monthly revenue retail firm -> 45% wash ratio = $45,000 ($4.5M) cap.
	retailID := spawnSyndicateTestBusiness(ws, eng, actor.ID, "retail", 10_000_000)
	assertSyndicateBlockedENRU(t, eng, sim.CmdLaunderProceeds, sim.LaunderProceedsPayload{
		Mode: sim.LaunderModeBusinessFront, FrontFirmID: retailID, AmountUSD: 6_000_000,
	}, "launder_exceeds_front_cap")

	// $30K <= $45K cap must succeed cleanly!
	mustApplySyndicate(t, eng, sim.CmdLaunderProceeds, sim.LaunderProceedsPayload{
		Mode: sim.LaunderModeBusinessFront, FrontFirmID: retailID, AmountUSD: 3_000_000,
	})
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC leak: %v", err)
	}
}

func TestBribeOfficialCleanBuyoutAndAllSyndicateInterrupts(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(17103, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 29, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 80_000_000, StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.UnderworldRep = 75
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	frontID := spawnSyndicateTestBusiness(ws, eng, actor.ID, "retail", 12_000_000)

	// Found independent crew -> starts at Capo with 3 subordinates!
	mustApplySyndicate(t, eng, sim.CmdFoundSyndicateCrew, sim.FoundSyndicateCrewPayload{Archetype: modern.SyndicateBratva})
	cv := eng.QueryCrimeLegal("en")
	if cv.Syndicate.Rank != modern.SyndRankCapo || len(cv.Syndicate.Crew) != 3 {
		t.Fatalf("expected Capo with 3 crew after founding crew, got rank=%d crew=%d", cv.Syndicate.Rank, len(cv.Syndicate.Crew))
	}

	// Retain police_chief & prosecutor_judge bribes -> verify QuerySocial RelCorruptOfficial + odds effects + cancel!
	rawBurg, _ := sim.MarshalPayload(sim.CommitOffensePayload{OffenseID: modern.OffenseBurglary})
	baseRisk := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: rawBurg}).RiskOdds.FinalOdds

	for tickStep := 0; tickStep < 6; tickStep++ {
		ws.Clock.Tick++
		curSyn, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, eng.Components, modern.CompSyndicate)
		if !modern.HasActiveBribeRole(curSyn, modern.BribePoliceChief) {
			mustApplySyndicate(t, eng, sim.CmdBribeOfficial, sim.BribeOfficialPayload{Role: modern.BribePoliceChief})
		} else {
			break
		}
	}
	for tickStep := 0; tickStep < 6; tickStep++ {
		ws.Clock.Tick++
		curSyn, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, eng.Components, modern.CompSyndicate)
		if !modern.HasActiveBribeRole(curSyn, modern.BribeProsecutorJudge) {
			mustApplySyndicate(t, eng, sim.CmdBribeOfficial, sim.BribeOfficialPayload{Role: modern.BribeProsecutorJudge})
		} else {
			break
		}
	}
	curSyn, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, eng.Components, modern.CompSyndicate)
	if len(curSyn.Bribes) != 2 {
		t.Fatalf("expected 2 active bribes, got %d", len(curSyn.Bribes))
	}
	// v2.11.0 N1: 3rd corrupt official is allowed (ceiling MaxCorruptOfficials=12) governed by payroll + quadratic wiretap risk.
	rawBribe3, _ := sim.MarshalPayload(sim.BribeOfficialPayload{Role: modern.BribeCustomsPort})
	if prev3 := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBribeOfficial, Payload: rawBribe3}); !prev3.Valid {
		t.Fatalf("expected 3rd bribe allowed under v2.11.0 soft-caps, got %+v", prev3)
	}

	bribedRisk := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: rawBurg}).RiskOdds.FinalOdds
	if bribedRisk >= baseRisk {
		t.Fatalf("expected police_chief bribe to lower CommitOffense risk: base=%.3f bribed=%.3f", baseRisk, bribedRisk)
	}
	soc := eng.QuerySocial("en")
	foundOfficial := false
	for _, c := range soc.Contacts {
		if c.Relation == kernel.RelCorruptOfficial {
			foundOfficial = true
			break
		}
	}
	if !foundOfficial {
		t.Fatal("expected corrupt_official visible in QuerySocial Contacts")
	}

	// Cancel police_chief, clean buyout test (using fresh world copy? no, right here then test RICO/WITSEC!).
	mustApplySyndicate(t, eng, sim.CmdBribeOfficial, sim.BribeOfficialPayload{Role: modern.BribePoliceChief, Cancel: true})
	mustApplySyndicate(t, eng, sim.CmdSyndicateBuyoutClean, nil)
	buySyn, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, eng.Components, modern.CompSyndicate)
	if buySyn.Rank != modern.SyndRankNone || buySyn.Investigation.LegacyTailUntilTick == 0 {
		t.Fatalf("expected clean buyout to clear rank and set LegacyTailUntilTick, got %+v", buySyn)
	}

	// Re-establish Capo state & resolve Turf, Informant, Audit, RICO (§5K1.1) & WITSEC relocation.
	buySyn.Rank = modern.SyndRankCapo
	buySyn.Archetype = modern.SyndicateCartel
	buySyn.Rackets = []modern.ActiveRacket{{RacketID: modern.RacketSmugglingCorridor, FrontFirmID: frontID, Active: true, TurfBonusMult: 1.0}}
	buySyn.Crew = []modern.CrewMemberRecord{{ID: "c1", NameEN: "Marco V.", NameRU: "Марко В.", Role: modern.CrewRoleEnforcer, Loyalty: 45, IsInformant: true, SuspectedRat: true}}
	buySyn.Investigation = modern.InvestigationState{WiretapEvidence: 82, PredicateCount: 3, CaseStage: modern.CaseStageGrandJury}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, buySyn)

	// Add spouse & minor child + adult child + non-family friend to verify selective WITSEC family relocation & edge severing.
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	originCityID := pc.ResidenceCityID
	spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 28, ResidenceCityID: originCityID, ResidenceCountryID: pc.ResidenceCountryID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 85})
	minorChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(minorChild, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 9, ResidenceCityID: originCityID, ResidenceCountryID: pc.ResidenceCountryID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: minorChild.ID, Kind: kernel.RelChild, Strength: 90})
	adultChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(adultChild, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 21, ResidenceCityID: originCityID, ResidenceCountryID: pc.ResidenceCountryID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: adultChild.ID, Kind: kernel.RelChild, Strength: 85})
	oldFriend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(oldFriend, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCityID: originCityID, ResidenceCountryID: pc.ResidenceCountryID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: oldFriend.ID, Kind: kernel.RelFriend, Strength: 75})

	resolveIntr := func(intr kernel.PendingInterrupt, choiceID string) {
		intr.EventSeq = ws.NextEventSeq()
		ws.EnqueueInterrupt(intr)
		mustApplySyndicate(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choiceID})
	}
	resolveIntr(modern.BuildTurfConflictInterrupt(ws.Clock.Tick, "$2,000", 0.65), "enforce_turf")
	resolveIntr(modern.BuildTurfConflictInterrupt(ws.Clock.Tick+1, "$2,000", 0.65), "payoff_rival")
	resolveIntr(modern.BuildTurfConflictInterrupt(ws.Clock.Tick+2, "$2,000", 0.65), "negotiate_split")
	resolveIntr(modern.BuildInformantSuspicionInterrupt(ws.Clock.Tick+3, "Marco V."), "counter_surveil")
	resolveIntr(modern.BuildInformantSuspicionInterrupt(ws.Clock.Tick+4, "Marco V."), "cut_ties")
	resolveIntr(modern.BuildInternalAuditInterrupt(ws.Clock.Tick+5, "$5,000"), "pay_tribute_fix")
	resolveIntr(modern.BuildInternalAuditInterrupt(ws.Clock.Tick+6, "$5,000"), "pledge_omerta")

	// RICO cooperate -> automatically queues WitnessProtectionOffer -> enter WITSEC with family!
	ricoIntr := modern.BuildRICOIndictmentInterrupt(ws.Clock.Tick+7, modern.LegalCase{
		CaseID: "rico_1", OffenseID: modern.OffenseUndergroundRkt, Class: modern.OffenseClassFelOrganized,
		CountryISO3: "USA", BailUSD: 5_000_000, PleaMonths: 48, TrialMonths: 96,
	}, 0.25)
	resolveIntr(ricoIntr, "rico_cooperate_5k1")
	if !modern.HasPendingInterruptStorylet(ws, modern.StoryletWitnessProtectionOffer) {
		t.Fatal("expected rico_cooperate_5k1 to queue StoryletWitnessProtectionOffer")
	}
	wIntr := ws.PendingInterrupts[0]
	mustApplySyndicate(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
		InterruptID: wIntr.ID, ChoiceID: "enter_witsec_family",
	})

	pcAfterW, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	synAfterW, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, eng.Components, modern.CompSyndicate)
	if !synAfterW.InWitnessProtection || synAfterW.ProtocolBroken {
		t.Fatalf("expected active compliant WITSEC state, got %+v", synAfterW)
	}
	if pcAfterW.ResidenceCityID == originCityID {
		t.Fatal("expected WITSEC relocation out of origin city")
	}
	if !strings.Contains(eng.RenderTextRef("en", actor.NameRef), "Mercer") || !strings.Contains(eng.RenderTextRef("ru", actor.NameRef), "Мерсер") {
		t.Fatalf("expected actor.NameRef updated to EN/RU Mercer alias, got en=%q ru=%q", eng.RenderTextRef("en", actor.NameRef), eng.RenderTextRef("ru", actor.NameRef))
	}
	if pcAfterW.UnderworldRep != 0 || pcAfterW.IllicitHeat != 0 || pcAfterW.DirtyProceedsUSD != 0 {
		t.Fatalf("expected zero UnderworldRep/Heat/DirtyProceeds after WITSEC, got %+v", pcAfterW)
	}
	if len(ws.Graph.Outgoing(actor.ID, kernel.RelFriend)) != 0 {
		t.Fatal("expected non-family friend edges severed under WITSEC")
	}
	spPC, _, _ := kernel.GetComponent[modern.PersonComponent](spouse, eng.Components, modern.CompPerson)
	mcPC, _, _ := kernel.GetComponent[modern.PersonComponent](minorChild, eng.Components, modern.CompPerson)
	acPC, _, _ := kernel.GetComponent[modern.PersonComponent](adultChild, eng.Components, modern.CompPerson)
	if spPC.ResidenceCityID != pcAfterW.ResidenceCityID || mcPC.ResidenceCityID != pcAfterW.ResidenceCityID || acPC.ResidenceCityID != originCityID {
		t.Fatal("expected spouse and minor child relocated with actor, adult child kept in origin city")
	}
	hud := eng.QueryHUD("en", "main")
	chView := eng.QueryCharacter("en")
	if !hud.InWitnessProtection || !chView.InWitnessProtection {
		t.Fatal("expected InWitnessProtection reflected in HUDView and CharacterView")
	}

	// Compliant WITSEC receives stipend and fires ZERO retaliation interrupts across 6 ticks.
	for i := 0; i < 6; i++ {
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick WITSEC %d: %v", i, err)
		}
		if modern.HasPendingInterruptStorylet(ws, modern.StoryletWITSECRetaliation) {
			t.Fatal("compliant WITSEC actor must suffer 0% retaliation interrupts")
		}
		for len(ws.PendingInterrupts) > 0 {
			mustApplySyndicate(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
				InterruptID: ws.PendingInterrupts[0].ID, ChoiceID: ws.PendingInterrupts[0].Choices[0].ID,
			})
		}
	}

	// Returning home breaches WITSEC protocol; fatal ambush at health <= 25 sets DeathCauseSyndicateRetaliation.
	actor.BaseStats["core:stat:health"] = 20
	resolveIntr(modern.BuildWITSECRetaliationInterrupt(ws.Clock.Tick+1), "evade_ambush")
	pcDead, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if actor.Alive || pcDead.DeathCauseKey != modern.DeathCauseSyndicateRetaliation {
		t.Fatalf("expected fatal WITSEC ambush with DeathCauseSyndicateRetaliation, alive=%v cause=%q", actor.Alive, pcDead.DeathCauseKey)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed at end of WITSEC scenario: %v", err)
	}

	// Verify minor vs adult CmdPassToHeir succession!
	// 1) Revive temp Capo parent -> pass to minorChild (age 9) -> NO CompSyndicate transferred!
	engMin, _ := sim.NewPlayableModernEngine(17109, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 35, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 25_000_000,
	})
	wsMin := engMin.State
	pMin := wsMin.Entities.Get(wsMin.ActiveActorID)
	_ = kernel.SetComponent(pMin, engMin.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Archetype: modern.SyndicateMafiaCamorra, Rank: modern.SyndRankCapo,
		Investigation: modern.InvestigationState{WiretapEvidence: 50},
	})
	pcMinP, _, _ := kernel.GetComponent[modern.PersonComponent](pMin, engMin.Components, modern.CompPerson)
	pcMinP.DirtyProceedsUSD = 4_000_000
	_ = kernel.SetComponent(pMin, engMin.Components, modern.CompPerson, pcMinP)
	minorH := wsMin.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(minorH, engMin.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 10, BirthTick: wsMin.Clock.Tick - 120, ResidenceCityID: pcMinP.ResidenceCityID, ResidenceCountryID: pcMinP.ResidenceCountryID})
	wsMin.Graph.Add(kernel.Relation{From: pMin.ID, To: minorH.ID, Kind: kernel.RelChild, Strength: 95})
	wsMin.Graph.Add(kernel.Relation{From: minorH.ID, To: pMin.ID, Kind: kernel.RelParent, Strength: 95})
	pMin.Alive = false
	mustApplySyndicate(t, engMin, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: minorH.ID})
	if _, hasS, _ := kernel.GetComponent[modern.SyndicateProfileComponent](minorH, engMin.Components, modern.CompSyndicate); hasS {
		t.Fatal("minor heir must NEVER receive CompSyndicate")
	}
	if modern.HasPendingInterruptStorylet(wsMin, modern.StoryletInheritSyndicate) {
		t.Fatal("minor heir must NOT receive StoryletInheritSyndicate interrupt")
	}

	// 2) Adult heir (age 22) receives staged CompSyndicate + StoryletInheritSyndicate!
	engAd, _ := sim.NewPlayableModernEngine(17110, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 52, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 25_000_000,
	})
	wsAd := engAd.State
	pAd := wsAd.Entities.Get(wsAd.ActiveActorID)
	_ = kernel.SetComponent(pAd, engAd.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Archetype: modern.SyndicateMafiaCamorra, Rank: modern.SyndRankCapo,
		Investigation: modern.InvestigationState{WiretapEvidence: 30},
	})
	pcAdP, _, _ := kernel.GetComponent[modern.PersonComponent](pAd, engAd.Components, modern.CompPerson)
	adultH := wsAd.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(adultH, engAd.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 22, ResidenceCityID: pcAdP.ResidenceCityID, ResidenceCountryID: pcAdP.ResidenceCountryID})
	wsAd.Graph.Add(kernel.Relation{From: pAd.ID, To: adultH.ID, Kind: kernel.RelChild, Strength: 95})
	wsAd.Graph.Add(kernel.Relation{From: adultH.ID, To: pAd.ID, Kind: kernel.RelParent, Strength: 95})
	pAd.Alive = false
	mustApplySyndicate(t, engAd, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: adultH.ID})
	if !modern.HasPendingInterruptStorylet(wsAd, modern.StoryletInheritSyndicate) {
		t.Fatal("expected adult heir of Capo+ to receive StoryletInheritSyndicate")
	}
	mustApplySyndicate(t, engAd, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
		InterruptID: wsAd.PendingInterrupts[0].ID, ChoiceID: "claim_mantle",
	})
	synAd, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](adultH, engAd.Components, modern.CompSyndicate)
	if synAd.Rank != modern.SyndRankCapo {
		t.Fatalf("expected claim_mantle to promote adult heir to Capo, got rank=%d", synAd.Rank)
	}
}

func TestV0171CommandEdgeCasesRICOChoicesWITSECCommandAndAutopilot(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(17111, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 29, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 90_000_000, StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Cover CmdAcceptWitnessProtection direct command after 5K1 cooperation.
	synInit := modern.SyndicateProfileComponent{
		Archetype: modern.SyndicateCyber, Rank: modern.SyndRankCapo, MarkedTraitor: true,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, synInit)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.DirtyProceedsUSD = 2_000_000
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	frontBiz := spawnSyndicateTestBusiness(ws, eng, actor.ID, "tech", 10_000_000)
	fcTmp, _, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(frontBiz), eng.Components, modern.CompFirm)
	fcTmp.IsSyndicateFront = true
	fcTmp.TaintedProceedsUSD = 1_500_000
	_ = kernel.SetComponent(ws.Entities.Get(frontBiz), eng.Components, modern.CompFirm, fcTmp)

	mustApplySyndicate(t, eng, sim.CmdAcceptWitnessProtection, sim.AcceptWitnessProtectionPayload{IncludeFamily: true})
	synW, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, eng.Components, modern.CompSyndicate)
	if !synW.InWitnessProtection || synW.Rank != modern.SyndRankNone {
		t.Fatalf("expected direct CmdAcceptWitnessProtection to relocate & clear rank: %+v", synW)
	}
	// Reset WITSEC to test RICO trial, plea, detained, and remaining choices.
	synW.InWitnessProtection = false
	synW.MarkedTraitor = false
	synW.Archetype = modern.SyndicateWhiteCollar
	synW.Rank = modern.SyndRankUnderboss
	synW.BossTrust = 88
	synW.CrewLoyalty = 80
	synW.Investigation = modern.InvestigationState{WiretapEvidence: 85, PredicateCount: 3, CaseStage: modern.CaseStageGrandJury}
	synW.Crew = []modern.CrewMemberRecord{
		{ID: "r1", NameEN: "Viktor", NameRU: "Виктор", Role: modern.CrewRoleAccountant, Loyalty: 40, IsInformant: true, SuspectedRat: true},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, synW)

	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.DirtyProceedsUSD = 4_000_000
	pc.UnderworldRep = 80
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Blocked gates for buyout & crew/rackets.
	assertSyndicateBlockedENRU(t, eng, sim.CmdSyndicateBuyoutClean, nil, "syndicate_buyout_requires_clean_case")
	synW.Investigation = modern.InvestigationState{}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, synW)
	assertSyndicateBlockedENRU(t, eng, sim.CmdSyndicateBuyoutClean, nil, "syndicate_buyout_requires_zero_dirty")
	assertSyndicateBlockedENRU(t, eng, sim.CmdJoinSyndicate, sim.JoinSyndicatePayload{}, "syndicate_already_member")
	assertSyndicateBlockedENRU(t, eng, sim.CmdFoundSyndicateCrew, sim.FoundSyndicateCrewPayload{}, "syndicate_already_member")

	// Resolve remaining choices across all 7 storylets.
	enqueueAndResolve := func(intr kernel.PendingInterrupt, choice string) {
		intr.EventSeq = ws.NextEventSeq()
		ws.EnqueueInterrupt(intr)
		mustApplySyndicate(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choice})
	}
	enqueueAndResolve(modern.BuildInformantSuspicionInterrupt(ws.Clock.Tick, "Viktor"), "silence_leak")
	enqueueAndResolve(modern.BuildWitnessProtectionInterrupt(ws.Clock.Tick+1, "Denver"), "decline_witsec")
	enqueueAndResolve(modern.BuildInheritSyndicateInterrupt(ws.Clock.Tick+2, modern.SyndicateBratva), "dismantle_clean")

	// Restore Boss & test RICO trial bail + plea + detained + Internal Audit step_down.
	for _, rcChoice := range []string{"rico_trial_bail", "rico_plea", "rico_detained"} {
		pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcCur.LegalStatus = modern.LegalStatusClean
		pcCur.IncarceratedUntilTick = 0
		pcCur.PrisonState = nil
		pcCur.DirtyProceedsUSD = 2_000_000
		pcCur.PendingCase = &modern.LegalCase{
			CaseID: "rico_" + rcChoice, OffenseID: modern.OffenseUndergroundRkt, Class: modern.OffenseClassFelOrganized,
			CountryISO3: "USA", BailUSD: 3_000_000, PleaMonths: 36, TrialMonths: 72,
			PleaFineUSD: 1_000_000, TrialFineUSD: 3_000_000,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
		enqueueAndResolve(modern.BuildRICOIndictmentInterrupt(ws.Clock.Tick+3, *pcCur.PendingCase, 0.25), rcChoice)
	}

	pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcCur.LegalStatus = modern.LegalStatusClean
	pcCur.PrisonState = nil
	pcCur.PendingCase = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
	enqueueAndResolve(modern.BuildInternalAuditInterrupt(ws.Clock.Tick+4, "$4,000"), "step_down")

	// Test stand_ground non-fatal survival then fatal ambush.
	actor.Alive = true
	actor.BaseStats["core:stat:health"] = 95
	enqueueAndResolve(modern.BuildWITSECRetaliationInterrupt(ws.Clock.Tick+5), "stand_ground")

	// Autopilot Surface 1 interrupt resolution across all 7 syndicate storylets cleanly.
	engAuto, _ := sim.NewPlayableModernEngine(17112, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 30, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 60_000_000, StartingEducation: 85,
	})
	autoOn := true
	mustApplySyndicate(t, engAuto, sim.CmdToggleAutopilot, sim.ToggleAutopilotPayload{Enabled: &autoOn})
	wsA := engAuto.State
	allNewIntrs := []kernel.PendingInterrupt{
		modern.BuildTurfConflictInterrupt(wsA.Clock.Tick, "$2,000", 0.55),
		modern.BuildInformantSuspicionInterrupt(wsA.Clock.Tick, "Alex"),
		modern.BuildInternalAuditInterrupt(wsA.Clock.Tick, "$3,000"),
		modern.BuildRICOIndictmentInterrupt(wsA.Clock.Tick, modern.LegalCase{CaseID: "a1", OffenseID: modern.OffenseUndergroundRkt, BailUSD: 3_000_000, PleaMonths: 36, TrialMonths: 72}, 0.15),
		modern.BuildWitnessProtectionInterrupt(wsA.Clock.Tick, "Seattle"),
		modern.BuildInheritSyndicateInterrupt(wsA.Clock.Tick, modern.SyndicateCartel),
		modern.BuildWITSECRetaliationInterrupt(wsA.Clock.Tick),
	}
	for _, intr := range allNewIntrs {
		intr.EventSeq = wsA.NextEventSeq()
		wsA.PendingInterrupts = []kernel.PendingInterrupt{intr}
		actA := wsA.Entities.Get(wsA.ActiveActorID)
		actA.Alive = true
		actA.BaseStats["core:stat:health"] = 90
		pcA, _, _ := kernel.GetComponent[modern.PersonComponent](actA, engAuto.Components, modern.CompPerson)
		pcA.LegalStatus = modern.LegalStatusClean
		pcA.IncarceratedUntilTick = 0
		pcA.PrisonState = nil
		_ = kernel.SetComponent(actA, engAuto.Components, modern.CompPerson, pcA)
		if _, err := engAuto.Advance(1); err != nil {
			t.Fatalf("Autopilot Advance(1) for %s failed: %v", intr.StoryletID, err)
		}
	}

	// Verify EN & RU translations for all 29 new syndicate/laundering error codes & query views.
	for _, code := range []string{
		"syndicate_witsec_barred", "syndicate_already_member", "syndicate_requires_rep_30",
		"syndicate_found_requires_age_23", "syndicate_found_requires_rep_50", "syndicate_found_requires_front_or_contacts",
		"insufficient cash for syndicate startup escrow", "syndicate_requires_membership", "syndicate_already_max_rank",
		"syndicate_promotion_gates_unmet", "syndicate_crew_requires_capo", "syndicate_crew_at_cap",
		"syndicate_crew_member_not_found", "insufficient cash for crew bonus", "syndicate_racket_requires_soldier",
		"syndicate_racket_requires_edu_50", "syndicate_racket_requires_owned_firm", "syndicate_racket_sector_incompatible",
		"syndicate_bribe_not_active", "syndicate_bribe_requires_soldier", "syndicate_bribe_role_already_active",
		"syndicate_bribe_at_cap", "insufficient cash for bribe retainer", "syndicate_buyout_requires_capo",
		"syndicate_buyout_requires_clean_case", "syndicate_buyout_requires_zero_dirty", "insufficient cash for buyout severance",
		"witsec_requires_cooperation", "launder_exceeds_front_cap",
	} {
		en := engAuto.FormatCommandErrorText("en", code)
		ru := engAuto.FormatCommandErrorText("ru", code)
		if en == "" || ru == "" || en == ru || strings.Contains(en, code) || strings.Contains(ru, code) {
			t.Fatalf("incomplete error localization for %q: en=%q ru=%q", code, en, ru)
		}
	}
	cvRU := engAuto.QueryCrimeLegal("ru")
	hudRU := engAuto.QueryHUD("ru", "main")
	chRU := engAuto.QueryCharacter("ru")
	if cvRU.Syndicate.CaseStageText == "" || hudRU.FullName == "" || chRU.LegalStatusText == "" {
		t.Fatal("expected populated localized syndicate/HUD/character views in Russian")
	}
}

func TestV0171CustodyZeroCashAndCapEdgeBranches(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(17113, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 21, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 10_000, StartingEducation: 35,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.UnderworldRep = 60
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Age < 23 blocks CmdFoundSyndicateCrew; Rep 60 allows CmdJoinSyndicate cold entry!
	assertSyndicateBlockedENRU(t, eng, sim.CmdFoundSyndicateCrew, sim.FoundSyndicateCrewPayload{}, "syndicate_found_requires_age_23")
	for step := 0; step < 6; step++ {
		ws.Clock.Tick++
		mustApplySyndicate(t, eng, sim.CmdJoinSyndicate, sim.JoinSyndicatePayload{Archetype: modern.SyndicateCyber})
		curSyn, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, eng.Components, modern.CompSyndicate)
		if curSyn.Rank > modern.SyndRankNone {
			break
		}
	}

	// Bump age >= 25 but zero cash -> blocked insufficient cash on found, bonus, bribe, buyout!
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 28
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	assertSyndicateBlockedENRU(t, eng, sim.CmdPromoteSyndicateRank, nil, "syndicate_promotion_gates_unmet")

	// Elevate to Soldier -> test CyberFraud Edu < 50 block, then Boss -> max rank block, crew cap block.
	syn, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, eng.Components, modern.CompSyndicate)
	syn.Rank = modern.SyndRankSoldier
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, syn)
	assertSyndicateBlockedENRU(t, eng, sim.CmdManageSyndicateRacket, sim.ManageSyndicateRacketPayload{RacketID: modern.RacketCyberFraudOps}, "syndicate_racket_requires_edu_50")
	assertSyndicateBlockedENRU(t, eng, sim.CmdBribeOfficial, sim.BribeOfficialPayload{Role: modern.BribePoliceChief}, "insufficient cash for bribe retainer")
	assertSyndicateBlockedENRU(t, eng, sim.CmdBribeOfficial, sim.BribeOfficialPayload{Role: modern.BribePoliceChief, Cancel: true}, "syndicate_bribe_not_active")

	syn.Rank = modern.SyndRankBoss
	syn.CrewLoyalty = 60
	for i := 0; i < modern.MaxSyndicateCrew; i++ {
		syn.Crew = append(syn.Crew, modern.CrewMemberRecord{ID: "x", NameEN: "X", NameRU: "Х", Role: modern.CrewRoleEnforcer, Loyalty: 60})
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, syn)
	assertSyndicateBlockedENRU(t, eng, sim.CmdPromoteSyndicateRank, nil, "syndicate_already_max_rank")
	assertSyndicateBlockedENRU(t, eng, sim.CmdRecruitCrew, sim.RecruitCrewPayload{Action: sim.CrewActionRecruit, Role: modern.CrewRoleEnforcer}, "syndicate_crew_at_cap")
	assertSyndicateBlockedENRU(t, eng, sim.CmdRecruitCrew, sim.RecruitCrewPayload{Action: sim.CrewActionBonus}, "insufficient cash for crew bonus")
	assertSyndicateBlockedENRU(t, eng, sim.CmdRecruitCrew, sim.RecruitCrewPayload{Action: sim.CrewActionDismiss, MemberID: "missing_id"}, "syndicate_crew_member_not_found")
	assertSyndicateBlockedENRU(t, eng, sim.CmdSyndicateBuyoutClean, nil, "insufficient cash for buyout severance")

	// Custody blocks all non-prison syndicate commands.
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.LegalStatus = modern.LegalStatusIncarcerated
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	for _, tc := range []struct {
		cmd string
		pay any
	}{
		{sim.CmdJoinSyndicate, sim.JoinSyndicatePayload{}},
		{sim.CmdFoundSyndicateCrew, sim.FoundSyndicateCrewPayload{}},
		{sim.CmdPromoteSyndicateRank, nil},
		{sim.CmdRecruitCrew, sim.RecruitCrewPayload{Action: sim.CrewActionRecruit}},
		{sim.CmdManageSyndicateRacket, sim.ManageSyndicateRacketPayload{RacketID: modern.RacketProtectionExtortion}},
		{sim.CmdBribeOfficial, sim.BribeOfficialPayload{Role: modern.BribePoliceChief}},
		{sim.CmdSyndicateBuyoutClean, nil},
		{sim.CmdAcceptWitnessProtection, sim.AcceptWitnessProtectionPayload{}},
	} {
		assertSyndicateBlockedENRU(t, eng, tc.cmd, tc.pay, "crime_blocked_in_custody")
	}
}
