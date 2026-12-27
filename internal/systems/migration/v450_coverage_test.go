package migration_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/migration"
)

func v450MigrationWorld(t *testing.T, seed uint64) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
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
	usTreas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	usHH := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	deTreas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	deHH := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})

	usa := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{"modern:stat:stability": 20}})
	_ = kernel.SetComponent(usa, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, TreasuryID: usTreas.ID, HouseholdPoolID: usHH.ID,
		ExitTaxThreshold: 1_000_000, SanctionRisk: 0.5,
	})
	nyc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(nyc, reg, modern.CompCity, modern.CityComponent{
		CountryID: usa.ID, MedianFormalWage: 500_000, MonthlyDepthUSD: 50_000_000,
	})

	deu := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{"modern:stat:stability": 80}})
	_ = kernel.SetComponent(deu, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", CPIIndex: 1.0, TreasuryID: deTreas.ID, HouseholdPoolID: deHH.ID,
	})
	berlin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(berlin, reg, modern.CompCity, modern.CityComponent{
		CountryID: deu.ID, MedianFormalWage: 450_000, MonthlyDepthUSD: 50_000_000,
	})
	return ws, reg, usa.ID, nyc.ID, deu.ID, berlin.ID, usHH.ID
}

func TestV450MigrationJobLostReunificationExitTaxLienAndOECD(t *testing.T) {
	t.Parallel()

	ws, reg, usaID, nycID, deuID, berlinID, usHHID := v450MigrationWorld(t, 55)
	sys := migration.New()
	sys.Subscribe(nil) // nil guard

	bus := kernel.NewEventBus()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Dead & bare persons skipped in Tick & onJobLost.
	dead := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	bare := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})

	// Employer firm in DEU for onJobLost ISO3 fallback matching.
	deFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(deFirm, reg, modern.CompFirm, modern.FirmComponent{CityID: berlinID, SectorID: "tech"})

	// Sponsor actor residing in DEU who previously had US tax residency and owns illiquid property > ExitTaxThreshold
	// with zero cash -> exit tax unaffordable -> exitTaxBlocked + tax lien contract + ComplianceRisk += 15.
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: nycID, Currency: "usd", CurrentValue: 10_000_000, IsPrimary: true,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})

	// Relatives for family reunification:
	// 1. Dead relative -> Denied
	// 2. Bare relative (no CompPerson) -> Denied
	// 3. Young child (<12) in USA with active remittance -> Approved, HeritageLangIDs set, EmigratedUnderAge12=true, remittance paused
	// 4. Adult relative in USA with onsite foreign job -> Approved, foreign onsite job severed
	childRel := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(childRel, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 8, ResidenceCountryID: usaID, ResidenceCityID: nycID, CitizenshipCountryID: usaID,
	})
	adultRel := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(adultRel, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: usaID, ResidenceCityID: nycID, CitizenshipCountryID: usaID,
	})
	_ = kernel.SetComponent(adultRel, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: deFirm.ID, EmployerCountryID: usaID, RemoteTier: "onsite", MonthlySalary: 300_000,
	})
	ws.Graph.Add(kernel.Relation{From: adultRel.ID, To: deFirm.ID, Kind: kernel.RelEmployedBy})

	remitC := ws.Contracts.Add(kernel.Contract{
		Kind: "remittance", Payer: actor.ID, Payee: childRel.ID, Resource: "eur", Amount: 50_000, Active: true,
	})

	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:              36,
		ResidenceCountryID:    deuID,
		ResidenceCityID:       berlinID,
		CitizenshipCountryID:  usaID,
		TaxResidencyCountryID: usaID,
		PresenceWindow:        []string{"DEU", "DEU", "DEU", "DEU", "DEU", "USA", "DEU"}, // mixed window -> DEU dominant >=6
		ActiveVisas: []modern.VisaRecord{
			{CountryISO3: "DEU", CountryID: deuID, Kind: modern.VisaSkilledWork, WorkRight: modern.WorkRightEmployerBound, ExpiresAtTick: 100},
			{CountryISO3: "USA", CountryID: usaID, Kind: modern.VisaStudent, ExpiresAtTick: 1}, // foreign expired visa -> pruned
		},
		Remittances: []modern.RemittanceOrder{
			{ID: "rem1", RecipientID: childRel.ID, ContractID: remitC.ID, Active: true},
		},
		SponsoredRelatives: []modern.SponsorshipRecord{
			{RelativeID: dead.ID, TargetCountryID: deuID, TargetISO3: "DEU", ApproveTick: 10, Status: modern.SponsorshipStatusQueued},
			{RelativeID: bare.ID, TargetCountryID: deuID, TargetISO3: "DEU", ApproveTick: 10, Status: modern.SponsorshipStatusQueued},
			{RelativeID: childRel.ID, TargetCountryID: deuID, TargetISO3: "DEU", ApproveTick: 10, Status: modern.SponsorshipStatusQueued},
			{RelativeID: adultRel.ID, TargetCountryID: deuID, TargetISO3: "DEU", ApproveTick: 10, Status: modern.SponsorshipStatusQueued},
		},
	})

	// onJobLost: bad payload, dead person, bare person, then valid actor via empISO3 fallback.
	ws.Clock.Tick = 10
	bus.Emit(kernel.Event{Type: modern.EventJobLost, Payload: "bad"})
	bus.Emit(kernel.Event{Type: modern.EventJobLost, Payload: modern.JobLostPayload{PersonID: dead.ID, FirmID: deFirm.ID}})
	bus.Emit(kernel.Event{Type: modern.EventJobLost, Payload: modern.JobLostPayload{PersonID: bare.ID, FirmID: deFirm.ID}})
	bus.Emit(kernel.Event{Type: modern.EventJobLost, Payload: modern.JobLostPayload{PersonID: actor.ID, FirmID: deFirm.ID}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain job lost: %v", err)
	}
	apcJob, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if apcJob.ActiveVisas[0].GraceUntilTick <= 10 {
		t.Fatalf("expected work visa grace period started via empISO3 fallback, got %+v", apcJob.ActiveVisas[0])
	}

	// Run Tick 10: exercises exit tax lien block, reunification approvals/denials, foreign visa pruning, and remittance pause.
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 10: %v", err)
	}

	apcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if apcAfter.TaxResidencyCountryID != usaID || apcAfter.ComplianceRisk < 15 {
		t.Fatalf("expected exit tax shortfall to block tax flip and add compliance risk, got tax=%d risk=%.1f", apcAfter.TaxResidencyCountryID, apcAfter.ComplianceRisk)
	}
	if len(ws.Contracts.OutflowsForPayer(actor.ID)) == 0 {
		t.Fatal("expected enforceable exit tax lien contract recorded")
	}
	if apcAfter.SponsoredRelatives[0].Status != modern.SponsorshipStatusDenied || apcAfter.SponsoredRelatives[1].Status != modern.SponsorshipStatusDenied {
		t.Fatalf("expected dead & bare relatives denied, got %+v", apcAfter.SponsoredRelatives[:2])
	}
	if apcAfter.SponsoredRelatives[2].Status == modern.SponsorshipStatusArrived {
		if ws.Contracts.Get(remitC.ID).Active || apcAfter.Remittances[0].Active {
			t.Fatal("expected remittance auto-paused after relative arrival")
		}
		cPC, _, _ := kernel.GetComponent[modern.PersonComponent](childRel, reg, modern.CompPerson)
		if !cPC.EmigratedUnderAge12 || len(cPC.HeritageLangIDs) == 0 {
			t.Fatalf("expected child <12 heritage language tracking set, got %+v", cPC)
		}
	}
	if apcAfter.SponsoredRelatives[3].Status == modern.SponsorshipStatusArrived {
		aCar, _, _ := kernel.GetComponent[modern.CareerComponent](adultRel, reg, modern.CompCareer)
		if aCar.EmployerID != 0 {
			t.Fatalf("expected incompatible foreign onsite job severed on arrival, got %+v", aCar)
		}
	}

	// Also verify OECD tie-breaker (vital interests via minor child / spouse, skipping divorced & adult child).
	tiePerson := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	divSpouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(divSpouse, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 35, ResidenceCountryID: deuID})
	adultKid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(adultKid, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 22, ResidenceCountryID: deuID})
	minorKid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(minorKid, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 7, ResidenceCountryID: usaID})
	ws.Graph.Add(kernel.Relation{From: tiePerson.ID, To: divSpouse.ID, Kind: kernel.RelSpouse, Tags: []string{modern.StageDivorced}}) // divorced
	ws.Graph.Add(kernel.Relation{From: tiePerson.ID, To: adultKid.ID, Kind: kernel.RelChild})
	ws.Graph.Add(kernel.Relation{From: tiePerson.ID, To: minorKid.ID, Kind: kernel.RelChild})
	_ = kernel.SetComponent(tiePerson, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 38, ResidenceCountryID: deuID, ResidenceCityID: berlinID, CitizenshipCountryID: deuID,
		PresenceWindow: []string{"DEU", "USA"}, // < 6 months -> triggers OECD tie-breaker -> minorKid in USA
	})
	_ = usHHID
	ws.Clock.Tick = 11
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 11: %v", err)
	}
	tpPC, _, _ := kernel.GetComponent[modern.PersonComponent](tiePerson, reg, modern.CompPerson)
	if tpPC.TaxResidencyCountryID != usaID {
		t.Fatalf("expected OECD Centre of Vital Interests tie-breaker to select minor child's USA (%d), got %d", usaID, tpPC.TaxResidencyCountryID)
	}
}

func TestV450MigrationAsylumWHVHeritageLanguagesSpouseAndLDR(t *testing.T) {
	t.Parallel()

	ws, reg, usaID, nycID, deuID, berlinID, usHHID := v450MigrationWorld(t, 88)
	sys := migration.New()
	ctx := &kernel.TickContext{State: ws, Components: reg}

	// Add a firm in Berlin for accompanying spouse job placement & WHV employer cap.
	deFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(deFirm, reg, modern.CompFirm, modern.FirmComponent{CityID: berlinID, SectorID: "tech"})

	// 1. Asylum final denial after appeal (AsylumAppealUsed: true) -> removes asylum visa & enqueues StatusExpiry.
	// Also test unused language decay (multiple keys sorted + B2 floor 35),
	// cross-border LDR stress (+1.2), and NomadBurnout clearance + ICT global_operator.
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 20}})
	ws.ActiveActorID = actor.ID

	foreignSpouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(foreignSpouse, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 32, ResidenceCountryID: usaID, ResidenceCityID: nycID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: foreignSpouse.ID, Kind: kernel.RelSpouse})

	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:             32,
		ResidenceCountryID:   deuID,
		ResidenceCityID:      berlinID,
		CitizenshipCountryID: usaID,
		LanguageFluencies:    map[string]float64{"en": 98, "de": 30, "es": 50, "ja": 35.1},
		B2AchievedLangs:      []string{"ja"},
		NomadBurnoutActive:   true,
		SettledMonthsInCity:  6,
		ActiveVisas: []modern.VisaRecord{
			{
				CountryISO3: "DEU", CountryID: deuID, Kind: modern.VisaAsylum,
				PendingAdjudication: true, AdjudicationTick: 20, AsylumAppealUsed: true, AsylumOriginISO3: "USA",
			},
			{
				CountryISO3: "DEU", CountryID: deuID, Kind: modern.VisaICT,
				GrantedAtTick: 0, ExpiresAtTick: 20, RenewableLeft: 1, WorkRight: modern.WorkRightFull,
			},
		},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: deFirm.ID, EmployerCountryID: deuID, ExpatMonthsAbroad: 17, Performance: 90,
	})

	// Zero-cash student trying to pay for French course (no asylum stipend) -> stops course cleanly.
	brokeLearner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(brokeLearner, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 25, ResidenceCountryID: deuID, ResidenceCityID: berlinID, CitizenshipCountryID: deuID,
		ActiveLanguageCourse: "fr", LanguageFluencies: map[string]float64{"de": 98, "fr": 20},
	})

	// 2. Child <18 with unaffordable weekend_school heritage plan (falls back to home_only) + child with HeritagePlanNone attrition.
	poorParent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(poorParent, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 40, ResidenceCountryID: deuID, ResidenceCityID: berlinID})
	kidWeekend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(kidWeekend, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 10, ResidenceCountryID: deuID, ResidenceCityID: berlinID, CitizenshipCountryID: usaID,
		HeritageLangIDs: []string{"en", "de"}, HeritageLangPlan: modern.HeritagePlanWeekendSchool,
		LanguageFluencies: map[string]float64{"en": 50, "de": 60},
	})
	ws.Graph.Add(kernel.Relation{From: kidWeekend.ID, To: poorParent.ID, Kind: kernel.RelParent})

	kidAttrit := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(kidAttrit, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 10, ResidenceCountryID: deuID, ResidenceCityID: berlinID, CitizenshipCountryID: usaID,
		HeritageLangIDs: []string{"en"}, HeritageLangPlan: modern.HeritagePlanNone, EmigratedUnderAge12: true,
		LanguageFluencies: map[string]float64{"en": 96},
	})

	// 3. WHV actor reaching 6-month single-employer cap + 6-month cosmopolitan trait.
	whvPerson := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 50, "core:stat:stress": 30}})
	_ = kernel.SetComponent(whvPerson, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 24, ResidenceCountryID: deuID, ResidenceCityID: berlinID, CitizenshipCountryID: usaID,
		WHVMonthsAbroad: 5, WHVCurrentEmployerID: deFirm.ID, WHVCurrentEmployerMonths: 5,
		ActiveVisas: []modern.VisaRecord{
			{CountryISO3: "DEU", CountryID: deuID, Kind: modern.VisaWorkingHoliday, GrantedAtTick: 10, ExpiresAtTick: 22, WorkRight: modern.WorkRightFull},
		},
	})
	_ = kernel.SetComponent(whvPerson, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: deFirm.ID, EmployerCountryID: deuID, Performance: 85,
	})
	ws.Graph.Add(kernel.Relation{From: whvPerson.ID, To: deFirm.ID, Kind: kernel.RelEmployedBy})

	// 4. Accompanying spouse job search: mo=6 guaranteed placement in Berlin.
	expLead := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	accSpouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(expLead, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 34, ResidenceCountryID: deuID, ResidenceCityID: berlinID, CitizenshipCountryID: usaID,
		SpouseJobSearchMonths: 6,
		ActiveVisas:           []modern.VisaRecord{{CountryISO3: "DEU", CountryID: deuID, Kind: modern.VisaSkilledWork, WorkRight: modern.WorkRightFull, ExpiresAtTick: 100}},
	})
	_ = kernel.SetComponent(accSpouse, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 33, ResidenceCountryID: deuID, ResidenceCityID: berlinID, CitizenshipCountryID: usaID,
	})
	ws.Graph.Add(kernel.Relation{From: expLead.ID, To: accSpouse.ID, Kind: kernel.RelSpouse})

	// 5. Overstay deportation triggering repatriatePerson (severs active job & moves back to USA).
	overstayer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(overstayer, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 29, ResidenceCountryID: deuID, ResidenceCityID: berlinID, CitizenshipCountryID: usaID,
		IrregularOverstayISO3: "DEU", ComplianceRisk: 95,
		CriminalRecord: []modern.ConvictionRecord{{OffenseID: "fraud"}},
	})
	_ = kernel.SetComponent(overstayer, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: deFirm.ID, EmployerCountryID: deuID,
	})
	ws.Graph.Add(kernel.Relation{From: overstayer.ID, To: deFirm.ID, Kind: kernel.RelEmployedBy})
	_ = usHHID

	ws.Clock.Tick = 20
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick 20: %v", err)
	}

	// Verify behavioral results of Tick 20.
	blPC, _, _ := kernel.GetComponent[modern.PersonComponent](brokeLearner, reg, modern.CompPerson)
	if blPC.ActiveLanguageCourse != "" {
		t.Fatalf("expected unaffordable language course stopped, got %q", blPC.ActiveLanguageCourse)
	}
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if apc.LanguageFluencies["ja"] != 35.0 {
		t.Fatalf("expected B2 language ja to floor at 35.0, got %f", apc.LanguageFluencies["ja"])
	}
	if apc.NomadBurnoutActive {
		t.Fatal("expected NomadBurnout cleared after 6 settled months")
	}
	if actor.BaseStats["core:stat:stress"] <= 20 {
		t.Fatalf("expected cross-border LDR stress increase, got %f", actor.BaseStats["core:stat:stress"])
	}
	kaPC, _, _ := kernel.GetComponent[modern.PersonComponent](kidAttrit, reg, modern.CompPerson)
	if kaPC.LanguageFluencies["en"] >= 96 {
		t.Fatalf("expected HeritagePlanNone critical-period attrition below 96, got %f", kaPC.LanguageFluencies["en"])
	}
	wPC, _, _ := kernel.GetComponent[modern.PersonComponent](whvPerson, reg, modern.CompPerson)
	wCar, _, _ := kernel.GetComponent[modern.CareerComponent](whvPerson, reg, modern.CompCareer)
	if wCar.EmployerID != 0 {
		t.Fatalf("expected 6-month WHV single-employer cap to sever job, got %+v", wCar)
	}
	if len(wPC.EarnedTraits) == 0 || wPC.EarnedTraits[0] != "cosmopolitan" {
		t.Fatalf("expected cosmopolitan trait earned at month 6, got %v", wPC.EarnedTraits)
	}
	spCar, _, _ := kernel.GetComponent[modern.CareerComponent](accSpouse, reg, modern.CompCareer)
	if spCar.EmployerID != deFirm.ID || spCar.MonthlySalary <= 0 {
		t.Fatalf("expected accompanying spouse placed at Berlin firm at mo=6, got %+v", spCar)
	}

	// Advance overstayer up to 40 ticks until deportation triggers and verifies repatriation to USA.
	deported := false
	for tick := kernel.Tick(21); tick <= 60; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Deport tick %d: %v", tick, err)
		}
		oPC, _, _ := kernel.GetComponent[modern.PersonComponent](overstayer, reg, modern.CompPerson)
		if oPC.ResidenceCountryID == usaID {
			deported = true
			oCar, _, _ := kernel.GetComponent[modern.CareerComponent](overstayer, reg, modern.CompCareer)
			if oCar.EmployerID != 0 {
				t.Fatalf("expected deported person's foreign career severed, got %+v", oCar)
			}
			break
		}
	}
	if !deported {
		t.Fatal("expected high-risk overstayer to be deported and repatriated to USA within 40 ticks")
	}
}

func TestV450MigrationWHVSponsorSpouseGuardsLDRAndActiveChronicles(t *testing.T) {
	t.Parallel()

	ws, reg, usaID, nycID, deuID, berlinID, _ := v450MigrationWorld(t, 177)
	sys := migration.New()
	ctx := &kernel.TickContext{State: ws, Components: reg}

	// Dead city in USA to exercise dead-city skip inside repatriatePerson.
	ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: false})

	// Berlin firm for WHV sponsorship offer.
	deFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(deFirm, reg, modern.CompFirm, modern.FirmComponent{CityID: berlinID, SectorID: "tech"})

	// 1. ActiveActor on WHV months 9..12 with Performance 95 -> triggers StoryletWHVSponsorshipOffer,
	// plus unaffordable language course chronicle, plus active ldr_travel contract suppressing LDR stress.
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 20}})
	ws.ActiveActorID = actor.ID
	foreignSpouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(foreignSpouse, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: usaID, ResidenceCityID: nycID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: foreignSpouse.ID, Kind: kernel.RelSpouse})
	ws.Contracts.Add(kernel.Contract{Kind: "ldr_travel", Payer: actor.ID, Payee: foreignSpouse.ID, Resource: "eur", Amount: 1000, Active: true})

	// Add relative to sponsor with criminal record + compliance 100 + sanctions -> triggers reunification_denied chronicle.
	relDeny := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(relDeny, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: usaID, ResidenceCityID: nycID})
	ws.Graph.Add(kernel.Relation{From: deuID, To: usaID, Kind: kernel.RelSanctions, Strength: 100})

	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 25, ResidenceCountryID: deuID, ResidenceCityID: berlinID, CitizenshipCountryID: usaID,
		WHVMonthsAbroad: 9, ActiveLanguageCourse: "fr", ComplianceRisk: 100,
		CriminalRecord: []modern.ConvictionRecord{{OffenseID: "fraud"}},
		SponsoredRelatives: []modern.SponsorshipRecord{
			{RelativeID: relDeny.ID, TargetCountryID: deuID, TargetISO3: "DEU", ApproveTick: 10, Status: modern.SponsorshipStatusQueued},
		},
		ActiveVisas: []modern.VisaRecord{
			{CountryISO3: "DEU", CountryID: deuID, Kind: modern.VisaWorkingHoliday, GrantedAtTick: 0, ExpiresAtTick: 30, WorkRight: modern.WorkRightFull},
		},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: deFirm.ID, EmployerCountryID: deuID, Performance: 98,
	})

	// 2. Spouse job search guards:
	// - remote-only visa skips
	// - divorced/dead/other-city/already-employed spouses skipped -> SpouseJobSearchMonths resets to 0
	// - mo == 1 waits (increments to 2)
	// - valid spouse in city with NO firm resets SpouseJobSearchMonths to 0
	remoteP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(remoteP, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: deuID, ResidenceCityID: berlinID, SpouseJobSearchMonths: 3,
		ActiveVisas: []modern.VisaRecord{{CountryISO3: "DEU", Kind: modern.VisaDigitalNomad, WorkRight: modern.WorkRightRemoteOnly, ExpiresAtTick: 100}},
	})
	noValidSpouseP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(noValidSpouseP, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: deuID, ResidenceCityID: berlinID, SpouseJobSearchMonths: 3,
	})
	divSp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	deadSp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	otherCitySp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(otherCitySp, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: usaID, ResidenceCityID: nycID})
	empSp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(empSp, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: deuID, ResidenceCityID: berlinID})
	_ = kernel.SetComponent(empSp, reg, modern.CompCareer, modern.CareerComponent{EmployerID: deFirm.ID})
	ws.Graph.Add(kernel.Relation{From: noValidSpouseP.ID, To: divSp.ID, Kind: kernel.RelSpouse, Tags: []string{modern.StageDivorced}})
	ws.Graph.Add(kernel.Relation{From: noValidSpouseP.ID, To: deadSp.ID, Kind: kernel.RelSpouse})
	ws.Graph.Add(kernel.Relation{From: noValidSpouseP.ID, To: otherCitySp.ID, Kind: kernel.RelSpouse})
	ws.Graph.Add(kernel.Relation{From: noValidSpouseP.ID, To: empSp.ID, Kind: kernel.RelSpouse})

	waitP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	waitSp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(waitP, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: deuID, ResidenceCityID: berlinID, SpouseJobSearchMonths: 1,
	})
	_ = kernel.SetComponent(waitSp, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: deuID, ResidenceCityID: berlinID,
	})
	ws.Graph.Add(kernel.Relation{From: waitP.ID, To: waitSp.ID, Kind: kernel.RelSpouse})

	// City with no firms (NYC) -> mo=6 resets SpouseJobSearchMonths to 0.
	noFirmP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	noFirmSp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(noFirmP, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: usaID, ResidenceCityID: nycID, SpouseJobSearchMonths: 6,
	})
	_ = kernel.SetComponent(noFirmSp, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: usaID, ResidenceCityID: nycID,
	})
	ws.Graph.Add(kernel.Relation{From: noFirmP.ID, To: noFirmSp.ID, Kind: kernel.RelSpouse})

	// Run ticks 10..20 (avoiding 6m WHV cap by resetting WHVCurrentEmployerMonths) to hit WHV sponsorship interrupt + reunification denial.
	sawWHVSponsor := false
	for tick := kernel.Tick(10); tick <= 25; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		if pcA, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson); ok {
			pcA.WHVMonthsAbroad = 10
			pcA.WHVCurrentEmployerMonths = 1
			_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcA)
		}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Tick %d: %v", tick, err)
		}
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == modern.StoryletWHVSponsorshipOffer {
				sawWHVSponsor = true
			}
		}
		if sawWHVSponsor {
			break
		}
	}
	if !sawWHVSponsor {
		t.Fatal("expected StoryletWHVSponsorshipOffer triggered for high-performance WHV actor")
	}
	if actor.BaseStats["core:stat:stress"] > 20 {
		t.Fatalf("expected active ldr_travel contract to suppress LDR stress, got %f", actor.BaseStats["core:stat:stress"])
	}
	nvsPC, _, _ := kernel.GetComponent[modern.PersonComponent](noValidSpouseP, reg, modern.CompPerson)
	if nvsPC.SpouseJobSearchMonths != 0 {
		t.Fatalf("expected SpouseJobSearchMonths reset to 0 when no eligible spouse, got %d", nvsPC.SpouseJobSearchMonths)
	}
	nfPC, _, _ := kernel.GetComponent[modern.PersonComponent](noFirmP, reg, modern.CompPerson)
	if nfPC.SpouseJobSearchMonths != 0 {
		t.Fatalf("expected SpouseJobSearchMonths reset to 0 when city has no firms, got %d", nfPC.SpouseJobSearchMonths)
	}

	// 3. Initial asylum denial (!AsylumAppealUsed) -> StoryletImmigrationAsylumDenied, then expired visa -> StatusExpiry, then ActiveActor deportation -> visa_deported chronicle.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, ResidenceCountryID: deuID, ResidenceCityID: berlinID, CitizenshipCountryID: usaID,
		ActiveVisas: []modern.VisaRecord{
			{CountryISO3: "DEU", CountryID: deuID, Kind: modern.VisaAsylum, PendingAdjudication: true, AdjudicationTick: 30, AsylumOriginISO3: "DEU"},
		},
	})
	ws.Clock.Tick = 30
	ws.PendingInterrupts = nil
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Asylum tick 30: %v", err)
	}

	// Expired non-renewable visa -> StoryletImmigrationStatusExpiry, followed by overstay deportation chronicle on ActiveActor.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, ResidenceCountryID: deuID, ResidenceCityID: berlinID, CitizenshipCountryID: usaID,
		ActiveVisas: []modern.VisaRecord{
			{CountryISO3: "DEU", CountryID: deuID, Kind: modern.VisaStudent, ExpiresAtTick: 31},
		},
	})
	ws.Clock.Tick = 31
	ws.PendingInterrupts = nil
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Expiry tick 31: %v", err)
	}
	if len(ws.PendingInterrupts) == 0 || ws.PendingInterrupts[0].StoryletID != modern.StoryletImmigrationStatusExpiry {
		t.Fatalf("expected StoryletImmigrationStatusExpiry, got %+v", ws.PendingInterrupts)
	}

	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, ResidenceCountryID: deuID, ResidenceCityID: berlinID, CitizenshipCountryID: usaID,
		IrregularOverstayISO3: "DEU", ComplianceRisk: 98,
		CriminalRecord: []modern.ConvictionRecord{{OffenseID: "fraud"}},
	})
	deportedActive := false
	for tick := kernel.Tick(32); tick <= 80; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		ctx.NewChronicle = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Active deport tick %d: %v", tick, err)
		}
		for _, ch := range ctx.NewChronicle {
			if ch.Text.Key == "modern.chron.visa_deported" {
				deportedActive = true
			}
		}
		if deportedActive {
			break
		}
	}
	if !deportedActive {
		t.Fatal("expected active actor deportation chronicle modern.chron.visa_deported")
	}
}
