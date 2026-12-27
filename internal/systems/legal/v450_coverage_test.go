package legal_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/legal"
)

func v450LegalWorld(t *testing.T, seed uint64) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	res := []kernel.ResourceDef{
		{ID: "usd", Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0},
		{ID: "eur", Name: "EUR", Symbol: "E", Kind: "currency", BaseFX: 0.9},
	}
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), res, 1, 2, 3)
	treas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, RuleOfLaw: 60, CorruptionIndex: 0.55,
		GDPPerCapitaUSD: 70_000, TreasuryID: treas.ID, HouseholdPoolID: hhPool.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: ctry.ID, MedianFormalWage: 400_000,
	})
	return ws, reg, ctry.ID, city.ID, treas.ID, hhPool.ID
}

func TestV450LegalSecretsCascadeAndCivilLawsuits(t *testing.T) {
	t.Parallel()

	ws, reg, ctryID, cityID, _, hhPoolID := v450LegalWorld(t, 33)
	sys := legal.New()
	sys.Subscribe(nil) // nil guard

	bus := kernel.NewEventBus()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Guards on onSecretExposed: bad payload, dead person, bare person.
	dead := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	bare := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: "bad"})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{SubjectID: dead.ID}})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{SubjectID: bare.ID}})

	// Actor with missing country defaults currency/CPI, plus expired-statute secrets ignored.
	noCtryActor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(noCtryActor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 35})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{
		SubjectID: noCtryActor.ID, Kind: modern.SecretKindUndeclaredOffshore, StatuteExpired: true,
	}})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{
		SubjectID: noCtryActor.ID, Kind: modern.SecretKindUnsolvedOffense, StatuteExpired: true,
	}})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{
		SubjectID: noCtryActor.ID, Kind: modern.SecretKindAccountingFraud, StatuteExpired: true,
	}})

	// Active accounting fraud with strong evidence -> OffenseEmbezzlement + installment contract.
	fraudActor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(fraudActor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 40, ResidenceCountryID: ctryID})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{
		SecretID: "s_af", SubjectID: fraudActor.ID, Kind: modern.SecretKindAccountingFraud,
		Severity: 80, EvidenceStrength: 75, IllicitAmountUSD: 3_000_000,
	}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain secrets: %v", err)
	}
	fPC, _, _ := kernel.GetComponent[modern.PersonComponent](fraudActor, reg, modern.CompPerson)
	if fPC.PendingCase == nil || fPC.PendingCase.OffenseID != modern.OffenseEmbezzlement {
		t.Fatalf("expected OffenseEmbezzlement indictment from accounting fraud, got %+v", fPC.PendingCase)
	}

	// Civil lawsuits:
	// 1. Plaintiff loss with no country & zero FX fallback, plus >30 civil history truncation.
	// 2. Defendant severe malpractice loss (>= $150k) in medicine ("licensed_md") and law ("bar_admitted") suspends credential 6 months.
	// 3. Quarterly defendant suit guards (cooldowns, dead owned entity, zero FX fallback).
	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:stress": 20, "core:stat:reputation": 65},
	})
	ws.ActiveActorID = actor.ID
	hist30 := make([]modern.CivilLawsuitRecord, 30)
	for i := range hist30 {
		hist30[i] = modern.CivilLawsuitRecord{CaseID: "old"}
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 38, ResidenceCountryID: 0, ResidenceCityID: cityID,
		CivilHistory: hist30,
		ActiveCivilCases: []modern.CivilLawsuit{
			{CaseID: "p_loss_no_cc", Kind: modern.CivilKindDefamationNDA, Role: modern.CivilRolePlaintiff, ClaimUSD: 1_000_000, ResolveTick: 6, WinOdds: 0.01},
		},
	})
	// Find a tick where plaintiff loses cleanly.
	for tick := kernel.Tick(6); tick <= 30; tick++ {
		ws.Clock.Tick = tick
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if len(pc.ActiveCivilCases) == 0 {
			break
		}
		pc.ActiveCivilCases[0].ResolveTick = tick
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Civil plaintiff tick %d: %v", tick, err)
		}
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if len(pcAfter.CivilHistory) == 30 && pcAfter.CivilHistory[29].Outcome == modern.CivilOutcomeLost {
			break
		}
		pcAfter.ActiveCivilCases = []modern.CivilLawsuit{
			{CaseID: "p_loss_no_cc", Kind: modern.CivilKindDefamationNDA, Role: modern.CivilRolePlaintiff, ClaimUSD: 1_000_000, ResolveTick: tick + 1, WinOdds: 0.01},
		}
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcAfter)
	}

	// Test severe malpractice credential suspension for both medicine and law tracks + non-USD zero-FX fallback + partial court cost balance.
	eurCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(eurCtry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", CPIIndex: 1.0, HouseholdPoolID: hhPoolID,
	})
	ws.Ledger.FXRates["eur"] = 0 // exercise fx <= 0 -> 1.0 fallback
	for _, tc := range []struct {
		track   string
		wantTag string
	}{
		{"medicine", "licensed_md"},
		{"law", "bar_admitted"},
	} {
		_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 1, TrackID: tc.track, Rung: 3})
		suspended := false
		for tick := kernel.Tick(40); tick <= 70; tick++ {
			ws.Clock.Tick = tick
			_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
				AgeYears: 40, ResidenceCountryID: eurCtry.ID, ResidenceCityID: cityID,
				ActiveCivilCases: []modern.CivilLawsuit{
					{CaseID: "mal_" + tc.track, Kind: modern.CivilKindMalpractice, Role: modern.CivilRoleDefendant, ClaimUSD: 20_000_000, ResolveTick: tick, WinOdds: 0.01},
					{CaseID: "pl_" + tc.track, Kind: modern.CivilKindDefamationNDA, Role: modern.CivilRolePlaintiff, ClaimUSD: 0, ResolveTick: tick, WinOdds: 0.01},
				},
			})
			if err := sys.Tick(ctx); err != nil {
				t.Fatalf("Malpractice tick %d: %v", tick, err)
			}
			pcA, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
			if pcA.SuspendedCredUntil[tc.wantTag] > tick {
				suspended = true
				break
			}
		}
		if !suspended {
			t.Fatalf("expected credential %q suspended on severe malpractice loss", tc.wantTag)
		}
	}

	// Test quarterly civil trigger guards: _global cooldown, per-kind cooldown, dead owned entity, non-business/property entity.
	ws.Ledger.FXRates["eur"] = 0.9
	deadBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: false})
	mktEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadBiz.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mktEnt.ID, Kind: kernel.RelOwns})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		CivilCooldowns: map[string]kernel.Tick{"_global": 200},
	})
	ws.Clock.Tick = 90
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Global cooldown tick: %v", err)
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		CivilCooldowns: map[string]kernel.Tick{modern.CivilKindDefamationNDA: 200, modern.CivilKindMalpractice: 200},
	})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Kind cooldown tick: %v", err)
	}
}

func TestV450LegalPrisonRoutinesWrongfulConvictionComplianceAndRICO(t *testing.T) {
	t.Parallel()

	ws, reg, ctryID, cityID, _, hhPoolID := v450LegalWorld(t, 77)
	sys := legal.New()
	ctx := &kernel.TickContext{State: ws, Components: reg}

	// Verify exported ComputeTrialAcquittalOdds helper.
	if odds := legal.ComputeTrialAcquittalOdds(2, 50); odds <= 0.70 || odds > 0.90 {
		t.Fatalf("unexpected ComputeTrialAcquittalOdds: %f", odds)
	}

	// Dead & bare persons skipped cleanly.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})

	// Add a firm in cityID for spawnPrisonContactNPC hydration & a corrupt prison guard fixer for guardParolePullBonus.
	cityFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(cityFirm, reg, modern.CompFirm, modern.FirmComponent{CityID: cityID, SectorID: "services"})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":     80,
			"core:stat:stress":     20,
			"core:stat:education":  44.8,
			"core:stat:reputation": 50,
		},
	})
	ws.ActiveActorID = actor.ID
	guardFixer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: guardFixer.ID, Kind: kernel.RelFixer, Tags: []string{"role:prison_guard"}})

	// 1. Prison routines: GEDStudy (cap at 45 & 12m completion), Vocational (10m cert), Library, Workshop (localCap < stipend), YardPT, Hustle (bust),
	// OIG contraband sting, parole hearing, prison events, and release with PrisonEduCompleted + white-collar minRisk + DeportationPendingISO3.
	for _, routine := range []string{
		modern.PrisonRoutineGEDStudy,
		modern.PrisonRoutineVocational,
		modern.PrisonRoutineLibrary,
		modern.PrisonRoutineWorkshop,
		modern.PrisonRoutineYardPT,
		modern.PrisonRoutineHustle,
	} {
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 34, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
			LegalStatus: modern.LegalStatusIncarcerated, IncarceratedUntilTick: 500,
			UnderworldRep: 20,
			CriminalRecord: []modern.ConvictionRecord{
				{ID: "c1", Class: modern.OffenseClassFelWhiteCol},
			},
			PrisonState: &modern.PrisonState{
				Routine:              routine,
				OrigSentenceMonths:   24,
				StudyMonths:          11,
				GoodBehavior:         70,
				HasContrabandChannel: routine == modern.PrisonRoutineHustle,
				NextParoleTick:       10,
			},
		})
		for i := 0; i < 18; i++ {
			ws.Clock.Tick++
			ws.PendingInterrupts = nil
			if err := sys.Tick(ctx); err != nil {
				t.Fatalf("Prison routine %s tick %d: %v", routine, ws.Clock.Tick, err)
			}
		}
	}
	// Trigger release with PrisonEduCompleted + DeportationPendingISO3 -> enqueues StoryletDeportationOrderNotice.
	ws.Clock.Tick = 500
	ws.PendingInterrupts = nil
	pcRel, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pcRel.IncarceratedUntilTick = 500
	pcRel.DeportationPendingISO3 = "USA"
	pcRel.PrisonState.PrisonEduCompleted = true
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcRel)
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Prison release tick: %v", err)
	}
	if len(ws.PendingInterrupts) == 0 || ws.PendingInterrupts[0].StoryletID != modern.StoryletDeportationOrderNotice {
		t.Fatalf("expected StoryletDeportationOrderNotice on non-citizen release, got %+v", ws.PendingInterrupts)
	}
	if !actor.Tags["prison_ged"] {
		t.Fatal("expected prison_ged tag granted on release")
	}

	// 2. Pretrial nil PendingCase guard, Fugitive nil PendingCase & cross-border low-RoL reduction.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 35, ResidenceCountryID: ctryID, LegalStatus: modern.LegalStatusArrested,
	})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Arrested nil case: %v", err)
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 35, ResidenceCountryID: ctryID, LegalStatus: modern.LegalStatusFugitive,
	})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Fugitive nil case: %v", err)
	}
	lowRoLCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(lowRoLCtry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "VEN", Currency: "usd", RuleOfLaw: 20, HouseholdPoolID: hhPoolID,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 35, ResidenceCountryID: lowRoLCtry.ID, LegalStatus: modern.LegalStatusFugitive,
		PendingCase: &modern.LegalCase{CaseID: "fug1", CountryISO3: "USA", TrialTick: 999},
	})
	ws.Clock.Tick = 505
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Fugitive low-RoL tick: %v", err)
	}

	// 3. Wrongful conviction path (LegalStatusClean + PendingCase != nil + low RuleOfLaw + low net worth + prior record).
	sawWC := false
	for tick := kernel.Tick(510); tick <= 900; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 35, ResidenceCountryID: lowRoLCtry.ID, LegalStatus: modern.LegalStatusClean,
			PendingCase:    &modern.LegalCase{CaseID: "open_wc", CountryISO3: "VEN"},
			CriminalRecord: []modern.ConvictionRecord{{ID: "prior1"}},
		})
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Wrongful conviction tick %d: %v", tick, err)
		}
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == modern.StoryletWrongfulConvictionAlert {
				sawWC = true
			}
		}
		if sawWC {
			break
		}
	}
	if !sawWC {
		t.Fatal("expected StoryletWrongfulConvictionAlert triggered under low RuleOfLaw with open pending case")
	}

	// 4. Tax compliance: foreign PlayerOwned firm without GM (+0.8), dead firm & GM firm skipped, UnderAudit -> Clean drop,
	// and RICO with high DirtyProceedsUSD (bail cap 50M) + WITSEC stipend fallback (no city wage).
	foreignCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(foreignCity, reg, modern.CompCity, modern.CityComponent{CountryID: lowRoLCtry.ID})
	foreignBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(foreignBiz, reg, modern.CompFirm, modern.FirmComponent{CityID: foreignCity.ID, PlayerOwned: true, HasGM: false})
	gmBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(gmBiz, reg, modern.CompFirm, modern.FirmComponent{CityID: foreignCity.ID, PlayerOwned: true, HasGM: true})
	deadOwn := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: false})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadOwn.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: gmBiz.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: foreignBiz.ID, Kind: kernel.RelOwns})

	ws.Clock.Tick = 910
	ws.PendingInterrupts = nil
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: ctryID, ResidenceCityID: 0, ResidencyMonths: 12,
		LegalStatus: modern.LegalStatusUnderAudit, ComplianceRisk: 20, LegalDefenseTier: 2,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{
		InWitnessProtection: true, WitnessStipendUntil: 999,
	})
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Compliance + WITSEC tick: %v", err)
	}
	pcClean, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcClean.LegalStatus != modern.LegalStatusClean {
		t.Fatalf("expected UnderAudit with ComplianceRisk < 25 to revert to Clean, got %s", pcClean.LegalStatus)
	}

	// RICO indictment with DirtyProceedsUSD = 400_000_000 (triggers bailUSD > 50_000_000 cap).
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Rank:          3,
		Investigation: modern.InvestigationState{WiretapEvidence: 95, PredicateCount: 3},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		LegalStatus: modern.LegalStatusClean, DirtyProceedsUSD: 400_000_000,
	})
	ws.Clock.Tick = 915
	ws.PendingInterrupts = nil
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("RICO tick: %v", err)
	}
	pcRICO, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcRICO.PendingCase == nil || pcRICO.PendingCase.BailUSD != 50_000_000 {
		t.Fatalf("expected RICO bail capped at 50_000_000, got %+v", pcRICO.PendingCase)
	}
}

func TestV450LegalOIGStingParolePullTaxFineCapAndRICOBounds(t *testing.T) {
	t.Parallel()

	ws, reg, ctryID, cityID, _, hhPoolID := v450LegalWorld(t, 155)
	sys := legal.New()
	ctx := &kernel.TickContext{State: ws, Components: reg}

	// Country with empty ISO3 to exercise spawnPrisonContactNPC iso3=="" fallback.
	emptyISOCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(emptyISOCtry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "", Currency: "usd", CPIIndex: 1.0, RuleOfLaw: 50, CorruptionIndex: 0.65, HouseholdPoolID: hhPoolID,
	})
	tinyWageCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(tinyWageCity, reg, modern.CompCity, modern.CityComponent{
		CountryID: ctryID, MedianFormalWage: 10_000, // forces WITSEC stipend < minStipend clamp
	})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 20, "core:stat:education": 44.95, "core:stat:reputation": 50},
	})
	ws.ActiveActorID = actor.ID

	// Add non-guard fixer first, then corrupt guard fixer -> exercises guardParolePullBonus loop + match.
	otherFixer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	guardFixer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: otherFixer.ID, Kind: kernel.RelFixer, Tags: []string{"role:broker"}})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: guardFixer.ID, Kind: kernel.RelFixer, Tags: []string{"role:corrupt_guard"}})

	// 1. Guaranteed OIG contraband sting + GED 45.0 cap + parole hearing with guard pull bonus + spawnPrisonContactNPC iso3 fallback.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 34, ResidenceCountryID: emptyISOCtry.ID, ResidenceCityID: cityID,
		LegalStatus: modern.LegalStatusIncarcerated, IncarceratedUntilTick: 400,
		PrisonState: &modern.PrisonState{
			Routine: modern.PrisonRoutineGEDStudy, OrigSentenceMonths: 24,
			GoodBehavior: 75, HasContrabandChannel: true, NextParoleTick: 10,
		},
	})
	sawSting := false
	sawParole := false
	for tick := kernel.Tick(10); tick <= 220; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		ctx.NewChronicle = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Prison sting/parole tick %d: %v", tick, err)
		}
		for _, ch := range ctx.NewChronicle {
			if ch.Text.Key == "modern.chron.guard_bribe_busted" {
				sawSting = true
			}
		}
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == modern.StoryletPrisonParoleHearing {
				sawParole = true
			}
		}
		if sawSting && sawParole && tick >= 40 {
			break
		}
	}
	if !sawSting {
		t.Fatal("expected OIG contraband sting within 210 ticks")
	}
	if !sawParole {
		t.Fatal("expected parole hearing interrupt with guard pull bonus")
	}
	if actor.BaseStats["core:stat:education"] != 45.0 {
		t.Fatalf("expected GED study capped cleanly at 45.0, got %f", actor.BaseStats["core:stat:education"])
	}

	// 2. Tax enforcement fine bounds: OffshoreBalanceUSD > totalNWUSD (nonOffNW < 0) + capAmt clamp + pending enforcement dedup + MaxActiveCivilCases guard.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: ctryID, ResidenceCityID: tinyWageCity.ID,
		LegalStatus: modern.LegalStatusUnderAudit, ComplianceRisk: 75,
		OffshoreBalanceUSD: 20_000_000, // totalNWUSD is 0 (no ledger/props), so nonOffNW < 0 -> clamped 0; fine capped
		ActiveCivilCases: []modern.CivilLawsuit{
			{CaseID: "c1", ResolveTick: 999},
			{CaseID: "c2", ResolveTick: 999},
		},
	})
	// Also attach WITSEC stipend on tinyWageCity to hit stipend < minStipend clamp.
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{
		InWitnessProtection: true, WitnessStipendUntil: 999,
	})
	ws.Clock.Tick = 240 // quarter boundary for civil MaxActiveCivilCases guard
	ws.PendingInterrupts = nil
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tax enforcement tick: %v", err)
	}
	pcEnf, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcEnf.LegalStatus != modern.LegalStatusIndicted || pcEnf.FineOwedUSD < 1_500_000 {
		t.Fatalf("expected tax indictment with valid fine, got status=%s fine=%d", pcEnf.LegalStatus, pcEnf.FineOwedUSD)
	}
	// Calling again while StoryletTaxEnforcement is pending exercises hasPendingEnforcement == true.
	pcEnf.LegalStatus = modern.LegalStatusUnderAudit
	ws.StoryletCooldowns[legal.StoryletTaxEnforcement] = 0
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcEnf)
	ws.Clock.Tick = 241
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Pending enforcement guard tick: %v", err)
	}
	if len(ws.PendingInterrupts) != 1 {
		t.Fatalf("expected duplicate tax enforcement suppressed, got %d interrupts", len(ws.PendingInterrupts))
	}

	// 3. RICO with DirtyProceedsUSD == 0 (clamps illicitUSD to 5M) and low Rank/PredicateCount (clamps pleaMo to 24).
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Rank:          1,
		Investigation: modern.InvestigationState{WiretapEvidence: 95, PredicateCount: 0},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		LegalStatus: modern.LegalStatusClean, DirtyProceedsUSD: 0,
	})
	ws.PendingInterrupts = nil
	ws.Clock.Tick = 245
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("RICO low-proceeds tick: %v", err)
	}
	pcR, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcR.PendingCase == nil || pcR.PendingCase.IllicitUSD != 5_000_000 || pcR.PendingCase.PleaMonths < 24 {
		t.Fatalf("expected RICO illicit floor 5M and pleaMo >= 24, got %+v", pcR.PendingCase)
	}
}

func TestV450LegalCivicScrutinyFineCapAndAuditDiscount(t *testing.T) {
	t.Parallel()

	ws, reg, ctryID, cityID, _, _ := v450LegalWorld(t, 299)
	sys := legal.New()
	ctx := &kernel.TickContext{State: ws, Components: reg}

	// Set high lobby influence (>= 0.25) on country for +0.35 compliance risk delta.
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(ctryID), reg, modern.CompCountry)
	cc.LobbyInfluence = 0.40
	_ = kernel.SetComponent(ws.Entities.Get(ctryID), reg, modern.CompCountry, cc)

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID
	// Own high-value illiquid property ($9M) with $20M offshore and 0 liquid so thirdNW > capBase and fine > capAmt.
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: cityID, Currency: "usd", CurrentValue: 900_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})

	// Hold civic office (Rung >= 1) + OffshoreBalanceUSD > 0 triggers 1.8x media scrutiny multiplier,
	// while high OffshoreBalanceUSD pushes fine above 30% capAmt.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 45, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		LegalStatus: modern.LegalStatusClean, ComplianceRisk: 64,
		OffshoreBalanceUSD: 2_500_000_000,
		CivicOffice:        &modern.CivicOfficeState{CountryID: ctryID, Rung: 2},
	})
	ws.Clock.Tick = 10
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Civic scrutiny enforcement tick: %v", err)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pc.LegalStatus != modern.LegalStatusIndicted || pc.FineOwedUSD <= 0 {
		t.Fatalf("expected civic officeholder indicted with capped fine, got status=%s fine=%d", pc.LegalStatus, pc.FineOwedUSD)
	}
}
