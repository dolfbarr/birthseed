package legal_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/legal"
)

func newLegalV0170World(t *testing.T, iso3 string) (*kernel.WorldState, *kernel.ComponentRegistry, *kernel.Entity, *kernel.Entity) {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(17020, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	treasury := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = ws.Ledger.Mint(0, pool.ID, kernel.ReserveCurrency, 200_000_000, "test:seed")
	_ = ws.Ledger.Mint(0, treasury.ID, kernel.ReserveCurrency, 200_000_000, "test:seed")

	cEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cc := modern.CountryComponent{
		ISO3:            iso3,
		Currency:        kernel.ReserveCurrency,
		HouseholdPoolID: pool.ID,
		TreasuryID:      treasury.ID,
		CPIIndex:        1.0,
		GDPPerCapitaUSD: 52_000,
	}
	modern.HydrateCountryGovernance(&cc)
	_ = kernel.SetComponent(cEnt, reg, modern.CompCountry, cc)

	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{CountryID: cEnt.ID, MedianFormalWage: 400_000})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:stress": 25, "core:stat:education": 55, "core:stat:reputation": 10},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           30,
		ResidenceCountryID: cEnt.ID,
		ResidenceCityID:    city.ID,
		LegalStatus:        modern.LegalStatusClean,
	})
	return ws, reg, cEnt, actor
}

func TestV0170PretrialPrisonRoutinesParoleNetworkingAndCollateralFloor(t *testing.T) {
	t.Parallel()

	ws, reg, cEnt, actor := newLegalV0170World(t, "BRA")
	sys := legal.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// 1. Pretrial detention credits sentence time-served and triggers criminal court hearing at TrialTick.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.LegalStatus = modern.LegalStatusArrested
	pc.PendingCase = &modern.LegalCase{
		CaseID:           "c1",
		OffenseID:        modern.OffenseBurglary,
		Class:            modern.OffenseClassFelProperty,
		CountryISO3:      "BRA",
		IllicitUSD:       1_500_000,
		EvidenceStrength: modern.EvidenceModerate,
		BailUSD:          800_000,
		DetainedPretrial: true,
		PleaMonths:       8,
		TrialMonths:      14,
		ArrestedTick:     1,
		TrialTick:        3,
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
	for tick := kernel.Tick(1); tick <= 3; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("pretrial tick %d: %v", tick, err)
		}
	}
	if !modern.HasPendingInterruptStorylet(ws, modern.StoryletCriminalCourtHearing) {
		t.Fatal("expected StoryletCriminalCourtHearing at TrialTick=3")
	}
	pcAfterCourt, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcAfterCourt.PendingCase.TrialMonths >= 14 {
		t.Fatalf("expected pretrial time-served credit to decrement TrialMonths, got %d", pcAfterCourt.PendingCase.TrialMonths)
	}

	// 2. Active prison loop across all 4 routines, GED graduation, OIG contraband sting, parole & §2.5.1 networking.
	ws.PendingInterrupts = nil
	guard := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: guard.ID, Kind: kernel.RelFixer, Tags: []string{"origin:prison", "role:prison_guard"}})

	pcAfterCourt.PendingCase = nil
	pcAfterCourt.LegalStatus = modern.LegalStatusIncarcerated
	pcAfterCourt.IncarceratedUntilTick = 40
	pcAfterCourt.CriminalRecord = []modern.ConvictionRecord{
		{ID: "rec1", OffenseID: modern.OffenseEmbezzlement, Class: modern.OffenseClassFelWhiteCol, CountryISO3: "BRA", ConvictedTick: 3, SentenceMonths: 36},
	}
	pcAfterCourt.PrisonState = &modern.PrisonState{
		Routine:              modern.PrisonRoutineGEDStudy,
		StartTick:            3,
		OrigSentenceMonths:   36,
		GoodBehavior:         68,
		StudyMonths:          11,
		NextParoleTick:       10,
		HasContrabandChannel: true,
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcAfterCourt)

	routines := []string{
		modern.PrisonRoutineGEDStudy,
		modern.PrisonRoutineWorkshop,
		modern.PrisonRoutineYardPT,
		modern.PrisonRoutineHustle,
	}
	seenEvents := make(map[string]bool)
	for tick := kernel.Tick(4); tick <= 45; tick++ {
		ws.Clock.Tick = tick
		cur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if cur.PrisonState != nil {
			cur.PrisonState.Routine = routines[int(tick)%len(routines)]
			if tick == 20 {
				cur.PrisonState.HasContrabandChannel = true
			}
			_ = kernel.SetComponent(actor, reg, modern.CompPerson, cur)
		}
		ws.PendingInterrupts = nil // allow cycling through multiple prison events cleanly
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("prison tick %d: %v", tick, err)
		}
		for _, intr := range ws.PendingInterrupts {
			seenEvents[intr.StoryletID] = true
			if intr.StoryletID == modern.StoryletGuardContrabandProp ||
				intr.StoryletID == modern.StoryletGuardParolePull ||
				intr.StoryletID == modern.StoryletInmateWhiteCollarCell ||
				intr.StoryletID == modern.StoryletInmateSyndicateLt {
				if intr.TargetID == 0 {
					t.Fatalf("expected non-zero TargetID for networking storylet %s", intr.StoryletID)
				}
			}
		}
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed in prison loop: %v", err)
	}
	if !seenEvents[modern.StoryletPrisonParoleHearing] {
		t.Fatalf("expected StoryletPrisonParoleHearing to fire during 36m term; seen=%v", seenEvents)
	}
	if len(seenEvents) < 3 {
		t.Fatalf("expected multiple prison/networking storylets to fire, got %v", seenEvents)
	}
	if !actor.Tags["prison_ged"] {
		t.Fatal("expected prison_ged tag preserved after GED completion & release")
	}

	// 3. White-collar permanent compliance scrutiny floor >= 15.0 and Parole supervision completion.
	postRel, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if postRel.ComplianceRisk < 15.0 {
		t.Fatalf("expected white-collar scrutiny floor >= 15.0, got %.2f", postRel.ComplianceRisk)
	}
	postRel.LegalStatus = modern.LegalStatusParole
	postRel.ParoleMonthsRemaining = 2
	postRel.ParoleUntilTick = 50
	postRel.CriminalRecord = append(postRel.CriminalRecord, modern.ConvictionRecord{
		ID: "rec2", OffenseID: modern.OffenseBurglary, Class: modern.OffenseClassFelProperty, CountryISO3: "BRA", ConvictedTick: 45, SentenceMonths: 12,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, postRel)
	ws.Clock.Tick = 46
	_ = sys.Tick(ctx)
	ws.Clock.Tick = 47
	_ = sys.Tick(ctx)
	postParole, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if postParole.LegalStatus != modern.LegalStatusClean || postParole.ParoleMonthsRemaining != 0 || postParole.CriminalRecord[1].CompletedTick != 47 {
		t.Fatalf("expected parole completion to restore Clean status and set CompletedTick=47, got %+v / %+v", postParole.LegalStatus, postParole.CriminalRecord[1])
	}

	// 4. Fugitive recapture -> re-arrested with DetainedPretrial.
	postParole.LegalStatus = modern.LegalStatusFugitive
	postParole.PendingCase = &modern.LegalCase{CaseID: "f1", OffenseID: modern.OffenseAutoTheft, Class: modern.OffenseClassFelProperty, CountryISO3: "USA", TrialMonths: 12}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, postParole)
	_ = cEnt // country already has BRA ISO3 (different from USA pending case)
	recaptured := false
	for tick := kernel.Tick(48); tick <= 300; tick++ {
		ws.Clock.Tick = tick
		_ = sys.Tick(ctx)
		cur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if cur.LegalStatus == modern.LegalStatusArrested && cur.PendingCase.DetainedPretrial {
			recaptured = true
			break
		}
	}
	if !recaptured {
		t.Fatal("expected fugitive recapture within 252 ticks")
	}
}
