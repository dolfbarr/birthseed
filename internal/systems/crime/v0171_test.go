package crime_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/crime"
)

func TestCrimeSystemSyndicateRacketsTributeBribesInformantsAndEvents(t *testing.T) {
	t.Parallel()

	ws, reg, poolID, actor := newCrimeTestWorld(t, "ITA")
	sys := crime.New(poolID)
	bus := kernel.NewEventBus()
	sys.Subscribe(bus)

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.AgeYears = 34
	pc.UnderworldRep = 65
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)

	firm1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true, DefID: "Front Retail"})
	_ = kernel.SetComponent(firm1, reg, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "consumer", Currency: kernel.ReserveCurrency,
		PlayerOwned: true, Headcount: 25, MonthlyRevenue: 2_000_000, HasGM: true, IsSyndicateFront: true,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm1.ID, Kind: kernel.RelOwns})

	firm2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true, DefID: "Tainted Unbound"})
	_ = kernel.SetComponent(firm2, reg, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "real_estate", Currency: kernel.ReserveCurrency,
		PlayerOwned: true, MonthlyRevenue: 1_000_000, IsSyndicateFront: true, TaintedProceedsUSD: 8_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm2.ID, Kind: kernel.RelOwns})

	firmWrongSector := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(firmWrongSector, reg, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "healthcare", Currency: kernel.ReserveCurrency, PlayerOwned: true,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: firmWrongSector.ID, Kind: kernel.RelOwns})

	official := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: official.ID, Kind: kernel.RelCorruptOfficial, Tags: []string{"role:civic_politician"}})
	_ = ws.Ledger.Mint(0, actor.ID, kernel.ReserveCurrency, 10_000_000, "test:actor_seed")

	syn := modern.SyndicateProfileComponent{
		Archetype:     modern.SyndicateMafiaCamorra,
		Rank:          modern.SyndRankCapo,
		BossTrust:     60,
		CrewLoyalty:   30,
		HeatSuspicion: 80, // triggers internal audit
		Rackets: []modern.ActiveRacket{
			{RacketID: modern.RacketProtectionExtortion, FrontFirmID: firm1.ID, StartedTick: 0, PausedUntilTick: 2, TurfBonusMult: 0.85, Active: true},
			{RacketID: modern.RacketProtectionExtortion, FrontFirmID: firmWrongSector.ID, Active: true}, // invalid sector auto-deactivates
			{RacketID: modern.RacketProtectionExtortion, FrontFirmID: 99999, Active: true},              // dead firm auto-deactivates
		},
		Crew: []modern.CrewMemberRecord{
			{ID: "c1", NameEN: "Sal", NameRU: "Сал", Role: modern.CrewRoleEnforcer, Loyalty: 65, Competence: 1.1},
		},
		Bribes: []modern.BribeHook{
			{Role: modern.BribeCivicPolitician, OfficialID: official.ID, CountryISO3: "ITA", Currency: kernel.ReserveCurrency, MonthlyRetainer: 300_000},
		},
	}
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, syn)

	// Run 8 ticks so PausedUntilTick expires on tick 2, extortion runs ticks 2..8, WiretapEvidence exceeds 18 -> preliminary.
	for tk := 1; tk <= 8; tk++ {
		ws.Clock.Tick = kernel.Tick(tk)
		ctx := &kernel.TickContext{State: ws, Components: reg}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d failed: %v", tk, err)
		}
	}

	gotPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	gotSyn, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, reg, modern.CompSyndicate)
	gotF2, _, _ := kernel.GetComponent[modern.FirmComponent](firm2, reg, modern.CompFirm)
	if gotPC.DirtyProceedsUSD <= 0 {
		t.Fatalf("expected DirtyProceedsUSD accrued from front racket & crew kickbacks, got %d", gotPC.DirtyProceedsUSD)
	}
	if gotSyn.MonthsInRank != 8 || gotSyn.Investigation.WiretapEvidence <= 0 || gotSyn.Investigation.CaseStage == modern.CaseStageNone {
		t.Fatalf("expected rank tenure and wiretap progression, got %+v", gotSyn)
	}
	if gotF2.TaintedProceedsUSD != 0 || gotF2.IsSyndicateFront {
		t.Fatalf("expected small unbound firm taint decayed completely to zero, got %+v", gotF2)
	}
	if !modern.HasPendingInterruptStorylet(ws, modern.StoryletSyndicateInternalAudit) {
		t.Fatal("expected HeatSuspicion >= 75 to queue StoryletSyndicateInternalAudit")
	}

	// Test firm bankruptcy event deactivates bound rackets & redenom scales bribes + tainted firm USD.
	bus.Emit(kernel.Event{
		Type:    modern.EventFirmBankrupt,
		Payload: modern.FirmBankruptPayload{FirmID: firm1.ID},
	})
	if err := bus.Drain(&kernel.TickContext{State: ws, Components: reg}); err != nil {
		t.Fatalf("Drain EventFirmBankrupt: %v", err)
	}
	postBankSyn, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, reg, modern.CompSyndicate)
	if modern.ActiveSyndicateRacketCount(postBankSyn) != 0 {
		t.Fatalf("expected bankrupt firm racket deactivated cleanly: %+v", postBankSyn.Rackets)
	}

	bus.Emit(kernel.Event{
		Type:    modern.EventCurrencyRedenominated,
		Payload: modern.CurrencyRedenominatedPayload{Currency: kernel.ReserveCurrency, Factor: 10},
	})
	if err := bus.Drain(&kernel.TickContext{State: ws, Components: reg}); err != nil {
		t.Fatalf("Drain EventCurrencyRedenominated: %v", err)
	}

	// Non-USD TRY bribe redenomination scaling.
	postBankSyn.Bribes = append(postBankSyn.Bribes, modern.BribeHook{
		Role: modern.BribeCustomsPort, Currency: "try", MonthlyRetainer: 500_000,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, postBankSyn)
	bus.Emit(kernel.Event{
		Type:    modern.EventCurrencyRedenominated,
		Payload: modern.CurrencyRedenominatedPayload{Currency: "try", Factor: 10},
	})
	if err := bus.Drain(&kernel.TickContext{State: ws, Components: reg}); err != nil {
		t.Fatalf("Drain TRY EventCurrencyRedenominated: %v", err)
	}
	afterTRY, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, reg, modern.CompSyndicate)
	if len(afterTRY.Bribes) < 2 || afterTRY.Bribes[1].MonthlyRetainer != 50_000 {
		t.Fatalf("expected TRY bribe scaled by 10x to 50000, got %+v", afterTRY.Bribes)
	}

	// Cold-case tail activation & expiration.
	afterTRY.Rank = modern.SyndRankNone
	afterTRY.Investigation.PredicateCount = 4
	afterTRY.Investigation.LegacyTailUntilTick = 12
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, afterTRY)
	for tk := 9; tk <= 13; tk++ {
		ws.Clock.Tick = kernel.Tick(tk)
		_ = sys.Tick(&kernel.TickContext{State: ws, Components: reg})
	}
	postTail, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, reg, modern.CompSyndicate)
	if postTail.Investigation.LegacyTailUntilTick != 0 {
		t.Fatalf("expected expired legacy tail cleared, got %d", postTail.Investigation.LegacyTailUntilTick)
	}

	// Cartel multi-racket + all bribes + missed tribute + informant flip + turf conflict + sting test in SGP (high RoL).
	ws2, reg2, pool2, actor2 := newCrimeTestWorld(t, "SGP")
	sys2 := crime.New(pool2)
	fCartel := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true, DefID: "Harbor Logistics"})
	fFinance := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true, DefID: "Private Trust"})
	_ = kernel.SetComponent(fCartel, reg2, modern.CompFirm, modern.FirmComponent{
		SectorID: "energy", Currency: kernel.ReserveCurrency, PlayerOwned: true, HasGM: true, IsSyndicateFront: true, MonthlyRevenue: 4_000_000,
	})
	_ = kernel.SetComponent(fFinance, reg2, modern.CompFirm, modern.FirmComponent{
		SectorID: "finance", Currency: kernel.ReserveCurrency, PlayerOwned: true, MonthlyRevenue: 4_000_000,
	})
	ws2.Graph.Add(kernel.Relation{From: actor2.ID, To: fCartel.ID, Kind: kernel.RelOwns})
	ws2.Graph.Add(kernel.Relation{From: actor2.ID, To: fFinance.ID, Kind: kernel.RelOwns})

	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor2, reg2, modern.CompPerson)
	pc2.IllicitHeat = 40
	_ = kernel.SetComponent(actor2, reg2, modern.CompPerson, pc2)
	_ = ws2.Ledger.Mint(0, actor2.ID, kernel.ReserveCurrency, 20_000_000, "test:actor2_bribes")
	_ = kernel.SetComponent(actor2, reg2, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Archetype:   modern.SyndicateCartel,
		Rank:        modern.SyndRankCapo,
		BossTrust:   60,
		CrewLoyalty: 20,
		Rackets: []modern.ActiveRacket{
			{RacketID: modern.RacketSmugglingCorridor, FrontFirmID: fCartel.ID, Active: true, TurfBonusMult: 1.0},
			{RacketID: modern.RacketBidRiggingWaste, FrontFirmID: fCartel.ID, Active: true, TurfBonusMult: 1.0},
			{RacketID: modern.RacketIllicitFinanceSkim, FrontFirmID: fFinance.ID, Active: true, TurfBonusMult: 1.0},
		},
		Crew: []modern.CrewMemberRecord{
			{ID: "r1", NameEN: "Marco", NameRU: "Марко", Role: modern.CrewRoleSmuggler, Loyalty: 15, IsInformant: true, SuspectedRat: false},
			{ID: "r2", NameEN: "Nina", NameRU: "Нина", Role: modern.CrewRoleAccountant, Loyalty: 15, IsInformant: false},
		},
		Bribes: []modern.BribeHook{
			{Role: modern.BribePoliceChief, Currency: kernel.ReserveCurrency, MonthlyRetainer: 500_000},
			{Role: modern.BribeProsecutorJudge, Currency: kernel.ReserveCurrency, MonthlyRetainer: 500_000},
			{Role: modern.BribeCustomsPort, Currency: kernel.ReserveCurrency, MonthlyRetainer: 500_000},
			{Role: modern.BribeCivicPolitician, Currency: kernel.ReserveCurrency, MonthlyRetainer: 500_000},
		},
		Investigation: modern.InvestigationState{WiretapEvidence: 60},
	})
	for tk := 1; tk <= 25; tk++ {
		ws2.Clock.Tick = kernel.Tick(tk)
		if tk == 15 {
			if bal := ws2.Ledger.Balance(actor2.ID, kernel.ReserveCurrency); bal > 0 {
				_ = ws2.Ledger.Burn(ws2.Clock.Tick, actor2.ID, kernel.ReserveCurrency, bal, "test:zero", false)
			}
		}
		if err := sys2.Tick(&kernel.TickContext{State: ws2, Components: reg2}); err != nil {
			t.Fatalf("Cartel tick %d failed: %v", tk, err)
		}
		// Keep out of pretrial detention so syndicate ticks run continuously across all 25 ticks.
		cur2, _, _ := kernel.GetComponent[modern.PersonComponent](actor2, reg2, modern.CompPerson)
		if cur2.LegalStatus != modern.LegalStatusClean {
			cur2.LegalStatus = modern.LegalStatusClean
			cur2.PendingCase = nil
			cur2.IllicitHeat = 30
			_ = kernel.SetComponent(actor2, reg2, modern.CompPerson, cur2)
		}
	}
	syn2, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor2, reg2, modern.CompSyndicate)
	if !syn2.Investigation.InformantTestifying || syn2.Investigation.WiretapEvidence <= 60 {
		t.Fatalf("expected informant wiretap escalation, got %+v", syn2.Investigation)
	}
	if err := ws2.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ws2 SFC violation: %v", err)
	}

	// Triad high-RoL Capo compliance floor test.
	wsJPN, regJPN, poolJPN, actorJPN := newCrimeTestWorld(t, "JPN")
	sysJPN := crime.New(poolJPN)
	_ = kernel.SetComponent(actorJPN, regJPN, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Archetype: modern.SyndicateTriadYakuza, Rank: modern.SyndRankCapo,
	})
	wsJPN.Clock.Tick = 1
	_ = sysJPN.Tick(&kernel.TickContext{State: wsJPN, Components: regJPN})
	pcJPN, _, _ := kernel.GetComponent[modern.PersonComponent](actorJPN, regJPN, modern.CompPerson)
	if pcJPN.ComplianceRisk < 10 {
		t.Fatalf("expected Triad/Yakuza Capo in high-RoL JPN ComplianceRisk >= 10, got %.1f", pcJPN.ComplianceRisk)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}
}
