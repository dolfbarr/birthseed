package crime

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func setupV450CrimeWorld(seed uint64, iso3 string) (*kernel.WorldState, *kernel.ComponentRegistry, *kernel.EventBus, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.92},
	}, 1, 2, 3)
	ws.RedenomFactor["usd"] = 1.0
	ws.RedenomFactor["eur"] = 1.0
	ws.Ledger.FXRates["eur"] = 0.92

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")
	_ = ws.Ledger.Mint(0, hh.ID, "eur", 500_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:                      iso3,
		Currency:                  "usd",
		CPIIndex:                  1.0,
		HouseholdPoolID:           hh.ID,
		RuleOfLaw:                 85,
		SanctionRisk:              0.4,
		PropertyVictimizationRate: 0.60,
		ViolentVictimizationRate:  0.40,
		AntiCorruptionUntilTick:   500,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID:               country.ID,
		MedianFormalWage:        500_000,
		Population:              4_000_000,
		LocalPolicingBonusUntil: 500,
	})
	return ws, reg, kernel.NewEventBus(), hh.ID, country.ID, city.ID
}

func TestV450CrimeSecretsGuardsAndHelperEdgeCases(t *testing.T) {
	t.Parallel()
	ws, reg, bus, _, _, _ := setupV450CrimeWorld(4520, "USA")
	sys := New(0)
	sys.Subscribe(nil)
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// onSecretExposed guards: invalid payload, unrelated kind, dead/non-person entity, person without CompSyndicate.
	if err := sys.onSecretExposed(ctx, kernel.Event{Payload: "bad"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := sys.onSecretExposed(ctx, kernel.Event{Payload: modern.SecretExposedPayload{SubjectID: 1, Kind: modern.SecretKindHiddenAffair}}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	dead := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	if err := sys.onSecretExposed(ctx, kernel.Event{Payload: modern.SecretExposedPayload{SubjectID: dead.ID, Kind: modern.SecretKindBribery}}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	noSyn := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	if err := sys.onSecretExposed(ctx, kernel.Event{Payload: modern.SecretExposedPayload{SubjectID: noSyn.ID, Kind: modern.SecretKindInformantIdentity}}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// onRedenominate guards: bad payload, factor<=1, non-reserve currency scales bribes only.
	if err := sys.onRedenominate(ctx, kernel.Event{Payload: "bad"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, DirtyProceedsUSD: 200_000})
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Bribes: []modern.BribeHook{{Role: modern.BribePoliceChief, Currency: "eur", MonthlyRetainer: 50_000}},
	})
	if err := sys.onRedenominate(ctx, kernel.Event{Payload: modern.CurrencyRedenominatedPayload{Currency: "eur", Factor: 10}}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	synAfter, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, reg, modern.CompSyndicate)
	if pcAfter.DirtyProceedsUSD != 200_000 {
		t.Fatalf("non-reserve redenom must not rescale DirtyProceedsUSD, got %d", pcAfter.DirtyProceedsUSD)
	}
	if synAfter.Bribes[0].MonthlyRetainer != 5_000 {
		t.Fatalf("expected EUR bribe scaled 50000->5000, got %d", synAfter.Bribes[0].MonthlyRetainer)
	}

	// Nil-safe helper edge cases.
	if err := sys.Tick(&kernel.TickContext{State: nil}); err != nil {
		t.Fatalf("nil state Tick should return nil, got %v", err)
	}
	deactivateFirmSyndicateRackets(nil, reg, 1)
	if ids := actorOwnedFirms(nil, reg, actor.ID); len(ids) != 0 {
		t.Fatalf("expected empty actorOwnedFirms for nil ws")
	}
	if hasActiveBusinessFront(nil, actor.ID) {
		t.Fatalf("expected false hasActiveBusinessFront for nil ws")
	}
	if hasActiveSameSexPartner(nil, reg, actor, pcAfter) {
		t.Fatalf("expected false hasActiveSameSexPartner for nil ws")
	}
	if d, o := isActorDiscreetAndOptedIn(ws, nil, pcAfter); d || o {
		t.Fatalf("expected false/false for nil actor")
	}
	if _, _, ok := actorGeoContext(ws, reg, modern.PersonComponent{ResidenceCountryID: dead.ID}); ok {
		t.Fatalf("expected false actorGeoContext for non-country entity")
	}
	if firmLabel(&kernel.Entity{DefID: "biz_alpha"}, modern.FirmComponent{SectorID: "tech"}) != "biz_alpha" {
		t.Fatalf("expected DefID firmLabel")
	}
	if firmLabel(&kernel.Entity{}, modern.FirmComponent{SectorID: "tech"}) != "Firm#tech" {
		t.Fatalf("expected fallback Firm#tech label")
	}
	if minFloat(5.0, 2.0) != 2.0 || minFloat(1.0, 3.0) != 1.0 {
		t.Fatalf("unexpected minFloat result")
	}
	removeCorruptOfficialEdge(nil, actor.ID, 1, modern.BribePoliceChief)

	// Discreet/opt-out edge tags + divorced same-sex partner skip.
	partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(partner, reg, modern.CompPerson, modern.PersonComponent{BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan})
	divRel := ws.Graph.Add(kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelSpouse, Tags: []string{"stage:divorced", "discreet_mode"}})
	if hasActiveSameSexPartner(ws, reg, actor, modern.PersonComponent{BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan}) {
		t.Fatalf("divorced partner must not count as active same-sex partner")
	}
	ws.Graph.Remove(divRel.ID)
	optRel := ws.Graph.Add(kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Tags: []string{"discreet_opt_out"}})
	if d, o := isActorDiscreetAndOptedIn(ws, actor, pcAfter); d || !o {
		t.Fatalf("expected discreet=false optOut=true from relation tag, got d=%v o=%v", d, o)
	}
	ws.Graph.Remove(optRel.ID)
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Tags: []string{"discreet_mode"}})
	if d, o := isActorDiscreetAndOptedIn(ws, actor, pcAfter); !d || o {
		t.Fatalf("expected discreet=true optOut=false from relation tag, got d=%v o=%v", d, o)
	}
}

func TestV450CrimeRacketBustNPCDecayAndVictimizationStratification(t *testing.T) {
	t.Parallel()
	ws, reg, bus, hhID, countryID, cityID := setupV450CrimeWorld(4521, "USA")
	sys := New(0)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Dead person + NPC with IllicitHeat > 0 (decays without player-specific hooks).
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	npc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(npc, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 32, IllicitHeat: 12.0, ResidenceCountryID: countryID, ResidenceCityID: cityID,
	})

	// Active player with high heat, zero city wage fallback (clamps payoutLocal>=50k and payoutUSD>=10k),
	// delayed investigation with LegalDefenseTier=2, and ambient crime victimization!
	_ = kernel.SetComponent(ws.Entities.Get(cityID), reg, modern.CompCity, modern.CityComponent{
		CountryID:               countryID,
		MedianFormalWage:        0, // exercises baseWageLocal<=0 fallback
		Population:              5_000_000,
		LocalPolicingBonusUntil: 500,
	})
	actor := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health": 85.0,
			"core:stat:stress": 20.0,
		},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 10_000_000, "cash")
	// Add a home security item to trigger agg.CrimeHazardDiscount > 0.
	secItem := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(secItem, reg, modern.CompItem, modern.ItemComponent{DefID: "home_security_system"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: secItem.ID, Kind: kernel.RelOwns})

	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           22,
		ResidenceCountryID: countryID,
		ResidenceCityID:    cityID,
		Innate:             modern.DefaultInnateAttributes(),
		RacketActive:       true,
		IllicitHeat:        95.0,
		CriminalRecord: []modern.ConvictionRecord{
			{OffenseID: modern.OffenseBurglary, Class: modern.OffenseClassFelProperty},
			{OffenseID: modern.OffenseAutoTheft, Class: modern.OffenseClassFelProperty},
			{OffenseID: modern.OffenseFenceGoods, Class: modern.OffenseClassFelProperty},
		},
		LegalDefenseTier: 2,
		HousingMode:      modern.HousingEmergency,
	})

	var busted, propHit, violHit bool
	for tick := kernel.Tick(1); tick <= 160; tick++ {
		ws.Clock.Tick = tick
		// Switch age to >=55, LifestyleLuxury, and add delayed investigation midway to cover both branches.
		if tick == 80 {
			pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
			pc.AgeYears = 60
			pc.LifestyleTier = modern.LifestyleLuxury
			pc.HousingMode = modern.HousingOwnedPrimary
			pc.DelayedInvestigations = []modern.DelayedInvestigation{
				{OffenseID: modern.OffenseShellTaxFraud, Class: modern.OffenseClassFelWhiteCol, AnnualHazard: 0.40, IllicitUSD: 250_000, ExpiresTick: 500},
			}
			_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
			_ = kernel.SetComponent(ws.Entities.Get(cityID), reg, modern.CompCity, modern.CityComponent{
				CountryID:               countryID,
				MedianFormalWage:        100_000, // capLoss = 35k < 3% of 10M -> exercises capLoss clamp!
				Population:              5_000_000,
				LocalPolicingBonusUntil: 500,
			})
		}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d failed: %v", tick, err)
		}
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if pc.LegalStatus == modern.LegalStatusArrested && pc.PendingCase != nil {
			if pc.PendingCase.OffenseID == modern.OffenseUndergroundRkt {
				busted = true
			}
			// Reset arrest state so subsequent ticks can finish victimization sweeps.
			pc.LegalStatus = modern.LegalStatusClean
			pc.PendingCase = nil
			if !busted {
				pc.RacketActive = true
			}
			ws.PendingInterrupts = nil
			_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
		}
		if ws.StoryletCooldowns["crime_victim_prop_cd"] > tick {
			propHit = true
		}
		if ws.StoryletCooldowns["crime_victim_viol_cd"] > tick {
			violHit = true
		}
		if busted && propHit && violHit && tick >= 81 {
			break
		}
	}
	if !busted {
		t.Fatalf("expected racket bust within 120 ticks")
	}
	if !propHit || !violHit {
		t.Fatalf("expected both property (%v) and violent (%v) victimization triggers", propHit, violHit)
	}
	npcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](npc, reg, modern.CompPerson)
	if npcAfter.IllicitHeat >= 12.0 {
		t.Fatalf("expected NPC IllicitHeat to decay from 12.0, got %.2f", npcAfter.IllicitHeat)
	}
	_ = hhID
}

func TestV450CrimeSyndicateFrontGMLeakColdTailBribesRacketsCrewAndTribute(t *testing.T) {
	t.Parallel()
	ws, reg, bus, _, countryID, cityID := setupV450CrimeWorld(4522, "USA")
	sys := New(0)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Actor with zero balance (to trigger failed bribe payment & missed boss tribute!), owning:
	// - frontFirm (active GM + syndicate front -> triggers front_gm_leak + firmLabel)
	// - deadFirm (deactivates racket)
	// - nonPlayerFirm (deactivates racket)
	// - wrongSectorFirm (deactivates racket)
	// - smuggleFirm & wasteFirm (covers smuggling + customs bribe, bid rigging + civic bribe, police bribe, paused racket resume)
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID

	frontFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true, DefID: "front_gm_corp"})
	_ = kernel.SetComponent(frontFirm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: cityID, SectorID: "energy", Currency: "usd", PlayerOwned: true, HasGM: true, IsSyndicateFront: true, Headcount: 25,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: frontFirm.ID, Kind: kernel.RelOwns})

	wasteFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(wasteFirm, reg, modern.CompFirm, modern.FirmComponent{
		CityID: cityID, SectorID: "real_estate", Currency: "usd", PlayerOwned: true, Headcount: 15,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: wasteFirm.ID, Kind: kernel.RelOwns})

	deadFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: false})
	nonPlayerFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(nonPlayerFirm, reg, modern.CompFirm, modern.FirmComponent{CityID: cityID, SectorID: "logistics", PlayerOwned: false})
	wrongSectorFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(wrongSectorFirm, reg, modern.CompFirm, modern.FirmComponent{CityID: cityID, SectorID: "healthcare", PlayerOwned: true})

	// Corrupt official with unpaid retainer -> PayWithAutoFX fails -> removeCorruptOfficialEdge removes edge!
	official := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: official.ID, Kind: kernel.RelCorruptOfficial, Tags: []string{"role:" + modern.BribeCustomsPort}})

	// Crew members: dead linked entity, incarcerated linked entity, already arrested, active with Competence=0.
	deadCrew := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	jailedCrew := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(jailedCrew, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, LegalStatus: modern.LegalStatusIncarcerated})
	activeCrew := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(activeCrew, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, LegalStatus: modern.LegalStatusClean})

	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           35,
		ResidenceCountryID: countryID,
		ResidenceCityID:    cityID,
		Innate:             modern.DefaultInnateAttributes(),
	})
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Archetype:   modern.SyndicateMafiaCamorra,
		Rank:        modern.SyndRankCapo,
		BossTrust:   15.0, // low boss trust -> high GM leak hazard
		CrewLoyalty: 50.0,
		Bribes: []modern.BribeHook{
			{Role: modern.BribeCustomsPort, OfficialID: official.ID, Currency: "usd", MonthlyRetainer: 999_999_999}, // unaffordable -> removed
			{Role: modern.BribeCivicPolitician, Currency: "usd", MonthlyRetainer: 0},                                // active free civic bribe
			{Role: modern.BribePoliceChief, Currency: "usd", MonthlyRetainer: 0},                                    // active free police bribe
		},
		Rackets: []modern.ActiveRacket{
			{RacketID: modern.RacketSmugglingCorridor, FrontFirmID: frontFirm.ID, Active: true, PausedUntilTick: 2, TurfBonusMult: 1.25},
			{RacketID: modern.RacketBidRiggingWaste, FrontFirmID: wasteFirm.ID, Active: true},
			{RacketID: modern.RacketProtectionExtortion, FrontFirmID: deadFirm.ID, Active: true},
			{RacketID: modern.RacketProtectionExtortion, FrontFirmID: nonPlayerFirm.ID, Active: true},
			{RacketID: modern.RacketSmugglingCorridor, FrontFirmID: wrongSectorFirm.ID, Active: true},
		},
		Crew: []modern.CrewMemberRecord{
			{ID: "c_dead", EntityID: deadCrew.ID, Loyalty: 80},
			{ID: "c_jail", EntityID: jailedCrew.ID, Loyalty: 80},
			{ID: "c_arr", Arrested: true, Loyalty: 80},
			{ID: "c_act", EntityID: activeCrew.ID, Loyalty: 40, Competence: 0},
		},
	})

	// Tick 1: paused smuggling skipped, dead/non-player/wrong-sector rackets deactivated, unpaid bribe removed,
	// dead/jailed crew marked arrested, active crew kickback paid with default Competence=1.0.
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 1 failed: %v", err)
	}
	syn1, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, reg, modern.CompSyndicate)
	if len(ws.Graph.Outgoing(actor.ID, kernel.RelCorruptOfficial)) != 0 {
		t.Fatalf("expected corrupt official edge removed after failed bribe payment")
	}
	if syn1.Rackets[2].Active || syn1.Rackets[3].Active || syn1.Rackets[4].Active {
		t.Fatalf("expected invalid front rackets deactivated: %+v", syn1.Rackets[2:5])
	}
	if !syn1.Crew[0].Arrested || !syn1.Crew[1].Arrested {
		t.Fatalf("expected dead and incarcerated linked crew marked Arrested")
	}

	// Force missed boss tribute by setting TributeRate path: drain actor cash right before tick 2?
	// Note rackets deposit cash BEFORE tribute is paid, so make TributeRate > 1? No, tribute is fraction of totalGrossLocal
	// UNLESS actor starts with negative balance? No, Ledger disallows negative on non-overdraft!
	// Wait: tribute uses PayWithAutoFX on cc.Currency! If we add a zero-balance check: actually if totalGrossLocal > 0,
	// actor just received totalGrossLocal, so PayWithAutoFX only fails if tribute > balance! Can that happen?
	// Only if actor already had a negative balance (from overdraft) OR if totalGrossLocal < tribute (impossible since TributeRate <= 0.35).
	// Wait: can we give actor a negative balance? Yes! Transfer with allowOverdraft=true from actor!
	bal := ws.Ledger.Balance(actor.ID, "usd")
	if bal > 0 {
		_ = ws.Ledger.Transfer(1, actor.ID, ws.Entities.ByKind(kernel.KindPool)[0], "usd", bal+50_000_000, "test:overdraft_for_tribute_fail", true)
	}

	// Re-add customs bribe (free) and run ticks 2..80 to trigger paused racket resume, smuggling+customs bribe,
	// missed boss tribute, and front GM leak!
	syn1.Bribes = append(syn1.Bribes, modern.BribeHook{Role: modern.BribeCustomsPort, Currency: "usd", MonthlyRetainer: 0})
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, syn1)

	var missedTribute, gmLeak bool
	for tick := kernel.Tick(2); tick <= 80; tick++ {
		ws.Clock.Tick = tick
		beforeChron := len(ctx.NewChronicle)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d failed: %v", tick, err)
		}
		for _, ch := range ctx.NewChronicle[beforeChron:] {
			if ch.Text.Key == "modern.chron.tribute_missed" {
				missedTribute = true
			}
			if ch.Text.Key == "modern.chron.front_gm_leak" {
				gmLeak = true
			}
		}
		if missedTribute && gmLeak {
			break
		}
	}
	if !missedTribute {
		t.Fatalf("expected missed boss tribute chronicle when actor has overdraft deficit")
	}
	if !gmLeak {
		t.Fatalf("expected front GM leak chronicle within 80 ticks")
	}

	// Test legacy cold-case tail escalation and expiration.
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Rank: modern.SyndRankNone,
		Investigation: modern.InvestigationState{
			PredicateCount:      4,
			WiretapEvidence:     10,
			LegacyTailUntilTick: 300,
		},
	})
	var tailHit bool
	for tick := kernel.Tick(100); tick <= 260; tick++ {
		ws.Clock.Tick = tick
		synBefore, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, reg, modern.CompSyndicate)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("cold tail tick %d failed: %v", tick, err)
		}
		synAfter, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, reg, modern.CompSyndicate)
		if synAfter.Investigation.WiretapEvidence > synBefore.Investigation.WiretapEvidence {
			tailHit = true
			break
		}
	}
	if !tailHit {
		t.Fatalf("expected legacy cold-case tail escalation")
	}
	ws.Clock.Tick = 300
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("cold tail expiry tick failed: %v", err)
	}
	synExp, _, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, reg, modern.CompSyndicate)
	if synExp.Investigation.LegacyTailUntilTick != 0 {
		t.Fatalf("expected LegacyTailUntilTick cleared to 0 at tick 300, got %d", synExp.Investigation.LegacyTailUntilTick)
	}
}
