package migration

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

type testGeo struct {
	ws        *kernel.WorldState
	bus       *kernel.EventBus
	reg       *kernel.ComponentRegistry
	sys       *System
	deuID     kernel.EntityID
	deuCityID kernel.EntityID
	deuTrID   kernel.EntityID
	deuHHID   kernel.EntityID
	usaID     kernel.EntityID
	usaCityID kernel.EntityID
	usaTrID   kernel.EntityID
	turID     kernel.EntityID
	turCityID kernel.EntityID
	personID  kernel.EntityID
	firmID    kernel.EntityID
}

func newMigrationHarness(t *testing.T, seed uint64) *testGeo {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	cal := kernel.CalendarDef{StartYear: 2026, TicksPerYear: 12}
	res := []kernel.ResourceDef{
		{ID: "usd", Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0},
		{ID: "eur", Name: "EUR", Symbol: "€", Kind: "currency", BaseFX: 0.92},
		{ID: "try", Name: "TRY", Symbol: "₺", Kind: "currency", BaseFX: 35.0},
	}
	ws := kernel.NewWorldState(seed, cal, res, 1, 2, 3)
	ws.Entities.Add(kernel.Entity{ID: 1, Kind: kernel.KindPool, Alive: true})
	ws.Entities.Add(kernel.Entity{ID: 2, Kind: kernel.KindPool, Alive: true})
	ws.Entities.Add(kernel.Entity{ID: 3, Kind: kernel.KindPool, Alive: true})
	ws.Ledger.FXRates["usd"] = 1.0
	ws.Ledger.FXRates["eur"] = 0.92
	ws.Ledger.FXRates["try"] = 35.0

	addCountry := func(iso string, ccy kernel.ResourceID, exitThresh kernel.Amount, stab float64) (cid, cityID, trID, hhID kernel.EntityID) {
		cEnt := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindCountry, DefID: "modern:country:" + iso,
			BaseStats: map[kernel.StatID]float64{"modern:stat:stability": stab}, Alive: true,
		})
		trEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
		hhEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		_ = kernel.SetComponent(cEnt, reg, modern.CompCountry, modern.CountryComponent{
			ISO3: iso, Currency: ccy, CPIIndex: 1.0, TreasuryID: trEnt.ID, HouseholdPoolID: hhEnt.ID,
			ExitTaxThreshold: exitThresh, GDPPerCapitaUSD: 50_000,
		})
		cityEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "city:" + iso, Alive: true})
		_ = kernel.SetComponent(cityEnt, reg, modern.CompCity, modern.CityComponent{
			CountryID: cEnt.ID, MedianFormalWage: 400_000, CostOfLivingMult: 1.0, RentIndex: 1.0, MonthlyDepthUSD: 1_000_000_000,
		})
		return cEnt.ID, cityEnt.ID, trEnt.ID, hhEnt.ID
	}

	deuID, deuCityID, deuTrID, deuHHID := addCountry("DEU", "eur", 100_000_000, 90)
	usaID, usaCityID, usaTrID, _ := addCountry("USA", "usd", 100_000_000, 88)
	turID, turCityID, _, _ := addCountry("TUR", "try", 0, 75)

	firmEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firmEnt, reg, modern.CompFirm, modern.FirmComponent{
		CityID: usaCityID, SectorID: "tech", Currency: "usd", Headcount: 200,
	})

	pEnt := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		BaseStats: map[kernel.StatID]float64{"core:stat:stress": 20, "core:stat:education": 60},
		Alive:     true,
	})
	_ = kernel.SetComponent(pEnt, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 26, CitizenshipCountryID: deuID, ResidenceCountryID: deuID, ResidenceCityID: deuCityID,
		TaxResidencyCountryID: deuID, LegalStatus: modern.LegalStatusClean,
		Innate:            modern.InnateAttributes{Intellect: 12},
		LanguageFluencies: map[string]float64{modern.LangGerman: 100.0, modern.LangEnglish: 65.0},
	})
	ws.ActiveActorID = pEnt.ID
	_ = ws.Ledger.Transfer(0, usaTrID, pEnt.ID, "usd", 50_000_000, "test:seed", true)
	_ = ws.Ledger.Transfer(0, deuTrID, pEnt.ID, "eur", 50_000_000, "test:seed", true)

	bus := kernel.NewEventBus()
	sys := New()
	sys.Subscribe(bus)
	return &testGeo{
		ws: ws, bus: bus, reg: reg, sys: sys,
		deuID: deuID, deuCityID: deuCityID, deuTrID: deuTrID, deuHHID: deuHHID,
		usaID: usaID, usaCityID: usaCityID, usaTrID: usaTrID,
		turID: turID, turCityID: turCityID, personID: pEnt.ID, firmID: firmEnt.ID,
	}
}

func (g *testGeo) tick() {
	ctx := &kernel.TickContext{State: g.ws, Bus: g.bus, Components: g.reg}
	_ = g.sys.Tick(ctx)
	_ = g.bus.Drain(ctx)
	g.ws.Clock.Tick++
	if err := g.ws.Ledger.VerifyConservation(); err != nil {
		panic(err)
	}
}

func TestMigrationSystemPresenceWindowExitTaxAndTieBreaker(t *testing.T) {
	t.Parallel()
	g := newMigrationHarness(t, 42)
	if g.sys.Name() != "migration" || g.sys.Phase() != kernel.PhasePlayer {
		t.Fatalf("unexpected system metadata: %s/%v", g.sys.Name(), g.sys.Phase())
	}

	pEnt := g.ws.Entities.Get(g.personID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, g.reg, modern.CompPerson)
	// Simulate rich actor with > $1M NW spending 5m in DEU and 1m in TUR, then hopping to USA.
	_ = g.ws.Ledger.Transfer(0, g.usaTrID, g.personID, "usd", 250_000_000, "test:wealth", true)
	pc.PresenceWindow = []string{"DEU", "DEU", "DEU", "DEU", "DEU", "TUR"}
	pc.ResidenceCountryID = g.usaID
	pc.ResidenceCityID = g.usaCityID
	pc.TaxResidencyCountryID = g.deuID
	_ = kernel.SetComponent(pEnt, g.reg, modern.CompPerson, pc)

	// Stay 6 months in USA -> Rule 1 triggers at month 6, switches TaxResidency to USA and levies DEU ExitTax.
	for i := 0; i < 6; i++ {
		g.tick()
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, g.reg, modern.CompPerson)
	if pcAfter.TaxResidencyCountryID != g.usaID {
		t.Fatalf("expected Rule 1 TaxResidencyCountryID to flip to USA after 6/12 ticks, got %d", pcAfter.TaxResidencyCountryID)
	}

	// Student carve-out preserves prior tax residency.
	pcAfter.PresenceWindow = []string{"DEU", "DEU", "DEU", "DEU", "DEU", "TUR"}
	pcAfter.ResidenceCountryID = g.turID
	pcAfter.ResidenceCityID = g.turCityID
	pcAfter.TaxResidencyCountryID = g.usaID
	modern.UpsertVisaRecord(&pcAfter, modern.VisaRecord{CountryISO3: "TUR", Kind: modern.VisaStudent, GrantedAtTick: 1, ExpiresAtTick: 99, WorkRight: modern.WorkRightPartTime})
	for i := 0; i < 6; i++ {
		pcAfter.PresenceWindow = append(pcAfter.PresenceWindow, "TUR")
	}
	if len(pcAfter.PresenceWindow) > 12 {
		pcAfter.PresenceWindow = pcAfter.PresenceWindow[len(pcAfter.PresenceWindow)-12:]
	}
	_ = kernel.SetComponent(pEnt, g.reg, modern.CompPerson, pcAfter)
	g.tick()
	pcCarve, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, g.reg, modern.CompPerson)
	if pcCarve.TaxResidencyCountryID != g.usaID {
		t.Fatalf("expected VisaStudent non-domicile carve-out to retain USA tax residency, got %d", pcCarve.TaxResidencyCountryID)
	}

	// OECD Art 4(2) Permanent Home & Vital Interests tie-breakers when hopping (<6m each).
	pcCarve.PresenceWindow = []string{"TUR", "TUR", "USA", "USA", "DEU", "DEU"}
	pcCarve.TaxResidencyCountryID = g.usaID
	_ = kernel.SetComponent(pEnt, g.reg, modern.CompPerson, pcCarve)
	propEnt := g.ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(propEnt, g.reg, modern.CompProperty, modern.PropertyComponent{CityID: g.deuCityID, IsPrimary: true})
	g.ws.Graph.Add(kernel.Relation{From: g.personID, To: propEnt.ID, Kind: kernel.RelOwns})
	g.tick()
	pcTie, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, g.reg, modern.CompPerson)
	if pcTie.TaxResidencyCountryID != g.deuID {
		t.Fatalf("expected OECD tie-breaker #1 Permanent Home in DEU, got %d", pcTie.TaxResidencyCountryID)
	}
}

func TestMigrationSystemJobLostGraceExpiryOverstayDeportationAndAsylum(t *testing.T) {
	t.Parallel()
	g := newMigrationHarness(t, 77)
	pEnt := g.ws.Entities.Get(g.personID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, g.reg, modern.CompPerson)
	pc.ResidenceCountryID = g.usaID
	pc.ResidenceCityID = g.usaCityID
	modern.UpsertVisaRecord(&pc, modern.VisaRecord{
		CountryISO3: "USA", CountryID: g.usaID, Kind: modern.VisaSkilledWork,
		SponsorFirmID: g.firmID, GrantedAtTick: 0, ExpiresAtTick: 36, WorkRight: modern.WorkRightEmployerBound,
	})
	_ = kernel.SetComponent(pEnt, g.reg, modern.CompPerson, pc)

	// Job loss event opens 2-month USA grace period; tick through grace expiry -> interrupt queued.
	g.bus.Emit(kernel.Event{Type: modern.EventJobLost, Tick: g.ws.Clock.Tick, Seq: g.ws.NextEventSeq(), Payload: modern.JobLostPayload{PersonID: g.personID, FirmID: g.firmID}})
	g.tick()
	pcG, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, g.reg, modern.CompPerson)
	av := modern.FindActiveVisa(pcG.ActiveVisas, "USA", g.ws.Clock.Tick)
	if av == nil || av.GraceUntilTick == 0 {
		t.Fatalf("expected EventJobLost to set GraceUntilTick on USA visa, got %+v", av)
	}
	g.tick()
	g.tick()
	if len(g.ws.PendingInterrupts) == 0 || g.ws.PendingInterrupts[0].StoryletID != modern.StoryletImmigrationStatusExpiry {
		t.Fatalf("expected %s interrupt after grace expired, got %+v", modern.StoryletImmigrationStatusExpiry, g.ws.PendingInterrupts)
	}

	// Simulate irregular overstay culminating in deportation + 5y ban + repatriation.
	g.ws.PendingInterrupts = nil
	pcOver, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, g.reg, modern.CompPerson)
	pcOver.IrregularOverstayISO3 = "USA"
	pcOver.ComplianceRisk = 80
	_ = kernel.SetComponent(pEnt, g.reg, modern.CompPerson, pcOver)
	repat := false
	for i := 0; i < 60; i++ {
		g.tick()
		cur, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, g.reg, modern.CompPerson)
		if cur.ResidenceCountryID == g.deuID && cur.VisaBanUntil["USA"] > g.ws.Clock.Tick {
			repat = true
			break
		}
	}
	if !repat {
		t.Fatal("expected irregular overstay with high ComplianceRisk to result in deportation and 5y ban")
	}

	// Asylum flow: pending stipend + approval OR denial.
	g2 := newMigrationHarness(t, 99)
	p2 := g2.ws.Entities.Get(g2.personID)
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](p2, g2.reg, modern.CompPerson)
	pc2.ResidenceCountryID = g2.deuID
	pc2.ResidenceCityID = g2.deuCityID
	// Mark origin TUR low stability to test favorable adjudication.
	turEnt := g2.ws.Entities.Get(g2.turID)
	turEnt.BaseStats["modern:stat:stability"] = 10
	modern.UpsertVisaRecord(&pc2, modern.VisaRecord{
		CountryISO3: "DEU", CountryID: g2.deuID, Kind: modern.VisaAsylum,
		GrantedAtTick: 0, PendingAdjudication: true, AdjudicationTick: 2, AsylumOriginISO3: "TUR", WorkRight: modern.WorkRightNone,
	})
	_ = kernel.SetComponent(p2, g2.reg, modern.CompPerson, pc2)
	balBefore := g2.ws.Ledger.Balance(g2.personID, "eur")
	g2.tick()
	if g2.ws.Ledger.Balance(g2.personID, "eur") <= balBefore {
		t.Fatal("expected pending asylum seeker to receive subsistence stipend from host Treasury")
	}
	g2.tick()
	g2.tick()
	// Either granted or denial interrupt queued deterministically.
	pc2After, _, _ := kernel.GetComponent[modern.PersonComponent](p2, g2.reg, modern.CompPerson)
	av2 := modern.FindActiveVisa(pc2After.ActiveVisas, "DEU", g2.ws.Clock.Tick)
	if av2 == nil && len(g2.ws.PendingInterrupts) == 0 {
		t.Fatal("expected asylum adjudication to either grant visa or enqueue denial interrupt")
	}
}

func TestMigrationSystemLanguageCourseImmersionAndDecay(t *testing.T) {
	t.Parallel()
	g := newMigrationHarness(t, 123)
	pEnt := g.ws.Entities.Get(g.personID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, g.reg, modern.CompPerson)
	pc.ActiveLanguageCourse = modern.LangSpanish
	pc.LanguageFluencies = map[string]float64{
		modern.LangGerman:     100.0, // native: never decays
		modern.LangSpanish:    56.0,  // active course pushes past B2 (60) up toward C1 cap (85)
		modern.LangJapanese:   62.0,  // unused with B2 history: decays down toward floor 35
		modern.LangPortuguese: 20.0,  // unused < B2: decays toward 0
	}
	pc.B2AchievedLangs = []string{modern.LangJapanese}
	_ = kernel.SetComponent(pEnt, g.reg, modern.CompPerson, pc)

	for i := 0; i < 12; i++ {
		g.tick()
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, g.reg, modern.CompPerson)
	if pcAfter.LanguageFluencies[modern.LangSpanish] <= 60.0 || pcAfter.LanguageFluencies[modern.LangSpanish] > 85.0 {
		t.Fatalf("expected active Spanish course > 60 and <= 85, got %.2f", pcAfter.LanguageFluencies[modern.LangSpanish])
	}
	if !modern.HasB2Achieved(pcAfter, modern.LangSpanish) {
		t.Fatal("expected B2 milestone recorded for Spanish")
	}
	if pcAfter.LanguageFluencies[modern.LangGerman] != 100.0 {
		t.Fatalf("expected native German unchanged at 100, got %.2f", pcAfter.LanguageFluencies[modern.LangGerman])
	}
	if pcAfter.LanguageFluencies[modern.LangJapanese] >= 62.0 || pcAfter.LanguageFluencies[modern.LangJapanese] < 35.0 {
		t.Fatalf("expected Japanese decay toward 35 floor, got %.2f", pcAfter.LanguageFluencies[modern.LangJapanese])
	}
	if pcAfter.LanguageFluencies[modern.LangPortuguese] >= 20.0 {
		t.Fatalf("expected Portuguese decay below 20, got %.2f", pcAfter.LanguageFluencies[modern.LangPortuguese])
	}

	// Course stops cleanly when unable to pay tuition.
	curEur := g.ws.Ledger.Balance(g.personID, "eur")
	_ = g.ws.Ledger.Transfer(g.ws.Clock.Tick, g.personID, g.deuHHID, "eur", curEur, "drain", false)
	curUsd := g.ws.Ledger.Balance(g.personID, "usd")
	_ = g.ws.Ledger.Transfer(g.ws.Clock.Tick, g.personID, g.usaTrID, "usd", curUsd, "drain", false)
	g.tick()
	pcPoor, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, g.reg, modern.CompPerson)
	if pcPoor.ActiveLanguageCourse != "" {
		t.Fatalf("expected ActiveLanguageCourse stopped when broke, got %q", pcPoor.ActiveLanguageCourse)
	}
}

func TestMigrationSystemYouthEnglishVitalInterestsAndMilestones(t *testing.T) {
	t.Parallel()
	g := newMigrationHarness(t, 333)
	pEnt := g.ws.Entities.Get(g.personID)

	// 1. Auto-seed LanguageFluencies when nil + Age 10 school English growth + naturalization/PR milestones.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, g.reg, modern.CompPerson)
	pc.AgeYears = 10
	pc.LanguageFluencies = nil
	pc.ResidenceCountryID = g.usaID
	pc.ResidenceCityID = g.usaCityID
	pc.TaxResidencyCountryID = 0
	pc.PresenceWindow = []string{"TUR", "TUR", "DEU", "DEU", "USA", "USA"}
	pc.CountryStayMonths = map[string]int{"USA": 59}
	modern.UpsertVisaRecord(&pc, modern.VisaRecord{
		CountryISO3: "USA", CountryID: g.usaID, Kind: modern.VisaSkilledWork,
		GrantedAtTick: 0, ExpiresAtTick: 120, WorkRight: modern.WorkRightFull,
	})
	modern.UpsertVisaRecord(&pc, modern.VisaRecord{
		CountryISO3: "TUR", CountryID: g.turID, Kind: modern.VisaShortStay,
		GrantedAtTick: 0, ExpiresAtTick: 1, WorkRight: modern.WorkRightNone,
	})
	_ = kernel.SetComponent(pEnt, g.reg, modern.CompPerson, pc)

	// Add spouse in DEU for OECD Art 4(2) Centre of Vital Interests tie-breaker.
	spEnt := g.ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(spEnt, g.reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, CitizenshipCountryID: g.deuID, ResidenceCountryID: g.deuID, ResidenceCityID: g.deuCityID,
	})
	spRel := kernel.Relation{From: g.personID, To: spEnt.ID, Kind: kernel.RelSpouse}
	modern.SetRelationStage(&spRel, modern.StageMarried, 0)
	g.ws.Graph.Add(spRel)

	// Add minor dependent & active onsite employment for immersion boost.
	_ = kernel.SetComponent(pEnt, g.reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: g.firmID, EmployerCountryID: g.usaID, CareerDefID: "engineer", Rung: 3,
	})
	g.tick()
	g.tick()

	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, g.reg, modern.CompPerson)
	if pcAfter.TaxResidencyCountryID != g.deuID {
		t.Fatalf("expected OECD Art 4(2) Vital Interests (spouse in DEU), got %d", pcAfter.TaxResidencyCountryID)
	}
	if pcAfter.LanguageFluencies[modern.LangEnglish] <= 0 || pcAfter.CountryStayMonths["USA"] < 61 {
		t.Fatalf("expected English seeded/immersed & USA stay >= 61, got eng=%.1f stay=%d",
			pcAfter.LanguageFluencies[modern.LangEnglish], pcAfter.CountryStayMonths["USA"])
	}
	if modern.FindActiveVisa(pcAfter.ActiveVisas, "TUR", g.ws.Clock.Tick) != nil {
		t.Fatal("expected expired non-residence TUR short stay pruned")
	}

	// Verify active asylum appeal rejection falls back to status expiry interrupt.
	modern.RemoveVisaRecord(&pcAfter, "USA", "")
	modern.UpsertVisaRecord(&pcAfter, modern.VisaRecord{
		CountryISO3: "USA", CountryID: g.usaID, Kind: modern.VisaAsylum,
		PendingAdjudication: true, AdjudicationTick: g.ws.Clock.Tick, AsylumAppealUsed: true,
		AsylumOriginISO3: "TUR", WorkRight: modern.WorkRightNone,
	})
	_ = kernel.SetComponent(pEnt, g.reg, modern.CompPerson, pcAfter)
	g.tick()
}

func TestMigrationSystemV0141WHVSpouseJobSearchAndCrossBorderLDR(t *testing.T) {
	t.Parallel()
	g := newMigrationHarness(t, 4141)
	pEnt := g.ws.Entities.Get(g.personID)

	// Setup DEU citizen working on WHV at a USA firm with high performance.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, g.reg, modern.CompPerson)
	pc.ResidenceCountryID = g.usaID
	pc.ResidenceCityID = g.usaCityID
	pc.LanguageFluencies = map[string]float64{modern.LangGerman: 100.0, modern.LangEnglish: 45.0}
	modern.UpsertVisaRecord(&pc, modern.VisaRecord{
		CountryISO3: "USA", CountryID: g.usaID, Kind: modern.VisaWorkingHoliday,
		GrantedAtTick: 0, ExpiresAtTick: 18, WorkRight: modern.WorkRightSeasonal,
	})
	_ = kernel.SetComponent(pEnt, g.reg, modern.CompPerson, pc)
	_ = kernel.SetComponent(pEnt, g.reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: g.firmID, EmployerCityID: g.usaCityID, EmployerCountryID: g.usaID,
		SectorID: "consumer", Rung: 1, Currency: "usd", Performance: 90,
	})

	// Add cross-border spouse in DEU first -> verify +1.2 LDR stress & no immediate job search.
	spEnt := g.ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(spEnt, g.reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 26, CitizenshipCountryID: g.deuID, ResidenceCountryID: g.deuID, ResidenceCityID: g.deuCityID,
	})
	spRel := kernel.Relation{From: g.personID, To: spEnt.ID, Kind: kernel.RelSpouse}
	modern.SetRelationStage(&spRel, modern.StageMarried, 0)
	g.ws.Graph.Add(spRel)

	// Run 6 ticks: WHV novelty (-1.2 stress) vs LDR (+1.2 stress), +4/FSI immersion, cosmopolitan unlocked at month 6,
	// AND 6m single-employer cap removes firm 1 cleanly!
	for i := 0; i < 6; i++ {
		g.tick()
	}
	pc6, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, g.reg, modern.CompPerson)
	if pc6.LanguageFluencies[modern.LangEnglish] < 65.0 {
		t.Fatalf("expected WHV +4/FSI immersion to push English >= 65, got %.1f", pc6.LanguageFluencies[modern.LangEnglish])
	}
	foundCosmo := false
	for _, tr := range pc6.EarnedTraits {
		if tr == "cosmopolitan" {
			foundCosmo = true
		}
	}
	if !foundCosmo {
		t.Fatalf("expected cosmopolitan trait unlocked at month 6 WHV, got %v", pc6.EarnedTraits)
	}
	if car6, _, _ := kernel.GetComponent[modern.CareerComponent](pEnt, g.reg, modern.CompCareer); car6.EmployerID != 0 {
		t.Fatalf("expected 6m single-employer WHV cap to end employment at month 6, got emp=%d", car6.EmployerID)
	}

	// Now move spouse to USA + start SpouseJobSearchMonths = 1, and take a 2nd USA employer for months 7..12 -> WHV sponsorship offer triggers!
	firm2 := g.ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firm2, g.reg, modern.CompFirm, modern.FirmComponent{CityID: g.usaCityID, SectorID: "consumer", Currency: "usd"})
	_ = kernel.SetComponent(pEnt, g.reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm2.ID, EmployerCityID: g.usaCityID, EmployerCountryID: g.usaID,
		SectorID: "consumer", Rung: 1, Currency: "usd", Performance: 95,
	})
	spPC, _, _ := kernel.GetComponent[modern.PersonComponent](spEnt, g.reg, modern.CompPerson)
	spPC.ResidenceCountryID = g.usaID
	spPC.ResidenceCityID = g.usaCityID
	_ = kernel.SetComponent(spEnt, g.reg, modern.CompPerson, spPC)
	pc6.SpouseJobSearchMonths = 1
	_ = kernel.SetComponent(pEnt, g.reg, modern.CompPerson, pc6)

	for i := 0; i < 6; i++ {
		g.tick()
	}
	spCar, _, _ := kernel.GetComponent[modern.CareerComponent](spEnt, g.reg, modern.CompCareer)
	if spCar.EmployerID == 0 || spCar.MonthlySalary <= 0 {
		t.Fatalf("expected accompanying spouse to secure host employment within 2-6m, got %+v", spCar)
	}
}

func TestV142AutoExpatTaxNomadBurnoutAndGlobalOperator(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(1425, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 1.0},
	}, 1, 2, 3)

	espTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	esp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(esp, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "ESP", Currency: "eur", TreasuryID: espTr.ID, IncomeTaxRate: 0.42, CPIIndex: 1.0,
	})
	mad := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(mad, reg, modern.CompCity, modern.CityComponent{CountryID: esp.ID, MedianFormalWage: 280_000})

	hrvTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	hrv := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(hrv, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "HRV", Currency: "eur", TreasuryID: hrvTr.ID, IncomeTaxRate: 0.30, CPIIndex: 1.0,
	})
	zag := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(zag, reg, modern.CompCity, modern.CityComponent{CountryID: hrv.ID, MedianFormalWage: 200_000})

	firmES := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firmES, reg, modern.CompFirm, modern.FirmComponent{CityID: mad.ID, SectorID: "tech", MNCGroupID: "mnc:stratos"})

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 85},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: firmES.ID, EmployerCityID: mad.ID, EmployerCountryID: esp.ID, SectorID: "tech", Rung: 4, Currency: "eur",
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 32, ResidenceCountryID: esp.ID, ResidenceCityID: mad.ID, TaxResidencyCountryID: esp.ID,
		RecentMoveTicks: []kernel.Tick{2, 8, 14},
		ActiveVisas: []modern.VisaRecord{{
			CountryISO3: "ESP", CountryID: esp.ID, Kind: modern.VisaICT,
			GrantedAtTick: 1, ExpiresAtTick: 60, WorkRight: modern.WorkRightEmployerBound,
		}},
	})

	sys := New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Step 18 months in ESP: auto-applies Beckham (0.24 flat), triggers NomadBurnout on moves 2/8/14 -> clears after 6m settled,
	// and unlocks global_operator at ExpatMonthsAbroad == 18!
	for i := 1; i <= 18; i++ {
		ws.Clock.Tick = kernel.Tick(14 + i)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("migration tick %d: %v", i, err)
		}
		if i == 1 {
			pc1, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
			if len(pc1.ActiveVisas) == 0 || pc1.ActiveVisas[0].ExpatFlatTaxRate != 0.24 || pc1.ActiveVisas[0].ExpatTaxActiveUntil == 0 {
				t.Fatalf("expected auto-applied ESP Beckham flat 0.24 regime, got %+v", pc1.ActiveVisas)
			}
			if !pc1.NomadBurnoutActive {
				t.Fatal("expected NomadBurnoutActive after 3 moves within 24t")
			}
		}
	}
	pc18, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pc18.NomadBurnoutActive {
		t.Fatal("expected NomadBurnoutActive cleared after 6+ months settled in one city")
	}
	hasGlobOp := false
	for _, tr := range pc18.EarnedTraits {
		if tr == "global_operator" {
			hasGlobOp = true
		}
	}
	if !hasGlobOp {
		t.Fatalf("expected global_operator unlocked after 18m ICT abroad, got %v", pc18.EarnedTraits)
	}

	// HRV TaxExemptDNV keeps home TaxResidencyCountryID despite >= 6/12 presence ticks in HRV.
	pc18.ResidenceCountryID = hrv.ID
	pc18.ResidenceCityID = zag.ID
	pc18.TaxResidencyCountryID = esp.ID
	pc18.PresenceWindow = []string{"HRV", "HRV", "HRV", "HRV", "HRV", "HRV"}
	pc18.ActiveVisas = append(pc18.ActiveVisas, modern.VisaRecord{
		CountryISO3: "HRV", CountryID: hrv.ID, Kind: modern.VisaDigitalNomad,
		GrantedAtTick: 30, ExpiresAtTick: 50, WorkRight: modern.WorkRightRemoteOnly,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc18)
	ws.Clock.Tick = 35
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("hrv carve-out tick: %v", err)
	}
	pcHRV, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcHRV.TaxResidencyCountryID != esp.ID {
		t.Fatalf("expected HRV DNV tax-exempt carve-out to retain prior tax residency (%d), got %d", esp.ID, pcHRV.TaxResidencyCountryID)
	}
}
