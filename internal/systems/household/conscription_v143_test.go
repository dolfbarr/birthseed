package household_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/household"
)

func TestConscriptionBirthdayScreeningExemptionsAndSwissTax(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(77, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "chf", Symbol: "Fr", BaseFX: 0.90},
	}, 1, 2, 3)

	cheTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	chePool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	che := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(che, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "CHE", Currency: "chf", CPIIndex: 1.0, TreasuryID: cheTr.ID, HouseholdPoolID: chePool.ID,
	})
	zurich := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(zurich, reg, modern.CompCity, modern.CityComponent{
		CountryID: che.ID, MedianFormalWage: 650_000, CostOfLivingMult: 1.4, MonthlyDepthUSD: 1_000_000_000,
	})

	// 1. Medically unfit male in CHE gets ExemptMedical + ExemptionTaxUntil=37 + pays 3% next birthday.
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 80, "core:stat:stress": 10,
	}})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "chf", 2_000_000, "test_seed")
	pc := modern.PersonComponent{
		AgeYears: 19, BiologicalSex: modern.BioSexMale,
		CitizenshipCountryID: che.ID, ResidenceCountryID: che.ID, ResidenceCityID: zurich.ID,
		CongenitalTraits: []string{modern.CongFrail},
	}
	cheCC, _, _ := kernel.GetComponent[modern.CountryComponent](che, reg, modern.CompCountry)
	cheCity, _, _ := kernel.GetComponent[modern.CityComponent](zurich, reg, modern.CompCity)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	household.ProcessConscriptionBirthday(ctx, actor, &pc, cheCity, cheCC, true)
	if pc.Conscription.Status != modern.ConscriptionStatusExemptMedical || pc.Conscription.ExemptionTaxUntil != 37 {
		t.Fatalf("expected CHE medical exemption & tax until 37, got %+v", pc.Conscription)
	}
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{
		EmployerID: cheTr.ID, Currency: "usd", MonthlySalary: 400_000,
	})
	pc.AgeYears = 20
	household.ProcessConscriptionBirthday(ctx, actor, &pc, cheCity, cheCC, true)
	if ws.Ledger.Balance(cheTr.ID, "chf") <= 0 {
		t.Fatalf("expected CHE Treasury to receive 3%% exemption tax, balance=%d", ws.Ledger.Balance(cheTr.ID, "chf"))
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error after Swiss exemption tax: %v", err)
	}

	// 2. Tier-3 USA male registers cleanly without blocking interrupt.
	usa := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(usa, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd"})
	usaCC, _, _ := kernel.GetComponent[modern.CountryComponent](usa, reg, modern.CompCountry)
	pcUS := modern.PersonComponent{AgeYears: 18, BiologicalSex: modern.BioSexMale, CitizenshipCountryID: usa.ID}
	household.ProcessConscriptionBirthday(ctx, actor, &pcUS, cheCity, usaCC, true)
	if !pcUS.Conscription.Tier3Registered || len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected Tier 3 registration without blocking interrupt, state=%+v intr=%+v", pcUS.Conscription, ws.PendingInterrupts)
	}

	// 3. Tier-1 SGP female has zero conscription obligation; Tier-1 SGP healthy male receives conscription_callup_notice.
	sgp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(sgp, reg, modern.CompCountry, modern.CountryComponent{ISO3: "SGP", Currency: "usd"})
	sgpCC, _, _ := kernel.GetComponent[modern.CountryComponent](sgp, reg, modern.CompCountry)
	pcSGFem := modern.PersonComponent{AgeYears: 18, BiologicalSex: modern.BioSexFemale, CitizenshipCountryID: sgp.ID}
	household.ProcessConscriptionBirthday(ctx, actor, &pcSGFem, cheCity, sgpCC, true)
	if len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected SGP female not to receive call-up, got %+v", ws.PendingInterrupts)
	}
	for tick := kernel.Tick(1); tick <= 30 && len(ws.PendingInterrupts) == 0; tick++ {
		ws.Clock.Tick = tick
		pcSGMale := modern.PersonComponent{AgeYears: 18, BiologicalSex: modern.BioSexMale, CitizenshipCountryID: sgp.ID}
		household.ProcessConscriptionBirthday(ctx, actor, &pcSGMale, cheCity, sgpCC, true)
	}
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != modern.StoryletConscriptionCallup {
		t.Fatalf("expected SGP male to enqueue %s, got %+v", modern.StoryletConscriptionCallup, ws.PendingInterrupts)
	}
}

func TestConscriptionActiveTickStipendUniPauseCompletionAndDeferReTrigger(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(101, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	kor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(kor, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "KOR", Currency: "usd", CPIIndex: 1.0, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	seoul := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(seoul, reg, modern.CompCity, modern.CityComponent{
		CountryID: kor.ID, MedianFormalWage: 300_000, CostOfLivingMult: 1.0, MonthlyDepthUSD: 1_000_000_000,
	})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 80, "core:stat:stress": 10, "core:stat:education": 35, "core:stat:reputation": 5,
	}, Tags: map[string]bool{modern.TagConscripted: true}})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 20, BirthTick: -20 * 12, BiologicalSex: modern.BioSexMale,
		CitizenshipCountryID: kor.ID, ResidenceCountryID: kor.ID, ResidenceCityID: seoul.ID,
		EnrolledDegree: modern.DegreeBachelors, DegreeMonthsLeft: 12,
		Innate: modern.InnateAttributes{Physique: 10, Intellect: 12, Charisma: 10, Willpower: 12, Luck: 10},
		Conscription: modern.ConscriptionState{
			Status:              modern.ConscriptionStatusActive,
			CountryISO3:         "KOR",
			MonthsLeft:          7,
			JobPausedForService: true,
		},
	})

	sys := household.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Advance 7 ticks -> DegreeMonthsLeft stays 12 during full-time service, stipend paid each tick, +PHY gained, then completed!
	for i := 0; i < 7; i++ {
		ws.Clock.Tick++
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("household tick %d failed: %v", i, err)
		}
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcAfter.Conscription.Status != modern.ConscriptionStatusCompleted || pcAfter.Conscription.MonthsLeft != 0 || pcAfter.Conscription.JobPausedForService {
		t.Fatalf("expected completed conscription state, got %+v", pcAfter.Conscription)
	}
	if !actor.Tags[modern.TagVeteranService] || actor.Tags[modern.TagConscripted] {
		t.Fatalf("expected veteran_service tag and cleared conscripted tag, tags=%+v", actor.Tags)
	}
	if pcAfter.Innate.Physique != 11 {
		t.Fatalf("expected 7*0.4=2.8 -> +1 Innate.Physique (10->11), got %d", pcAfter.Innate.Physique)
	}
	// Check university paused until tick 7 completed: on tick 7 ProcessConscriptionTick completed service right before step 2? Wait: step 2 ran BEFORE step 3! So all 7 ticks saw full-time conscription during step 2, leaving DegreeMonthsLeft == 12!
	if pcAfter.DegreeMonthsLeft != 12 {
		t.Fatalf("expected DegreeMonthsLeft preserved at 12 while serving, got %d", pcAfter.DegreeMonthsLeft)
	}
	// Each month paid 30% of 300_000 = 90_000; some went to upkeep, treasury balance negative = -630_000 -> conservation holds.
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error: %v", err)
	}

	// Verify deferred status re-triggers call-up notice when university ends, and evader triggers arrest check.
	korCC, _, _ := kernel.GetComponent[modern.CountryComponent](kor, reg, modern.CompCountry)
	seoulCity, _, _ := kernel.GetComponent[modern.CityComponent](seoul, reg, modern.CompCity)
	pcDef := modern.PersonComponent{
		AgeYears: 22, CitizenshipCountryID: kor.ID, ResidenceCountryID: kor.ID, ResidenceCityID: seoul.ID,
		Conscription: modern.ConscriptionState{Status: modern.ConscriptionStatusDeferred, CountryISO3: "KOR"},
	}
	ws.PendingInterrupts = nil
	ws.Clock.Tick++
	household.ProcessConscriptionTick(ctx, actor, &pcDef, seoulCity, korCC, true)
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != modern.StoryletConscriptionCallup {
		t.Fatalf("expected dropped/graduated deferred actor to receive callup interrupt, got %+v", ws.PendingInterrupts)
	}

	ws.PendingInterrupts = nil
	pcEv := modern.PersonComponent{
		AgeYears: 22, CitizenshipCountryID: kor.ID, ResidenceCountryID: kor.ID, ResidenceCityID: seoul.ID,
		Conscription: modern.ConscriptionState{Status: modern.ConscriptionStatusEvaded, CountryISO3: "KOR", EvaderISO3: []string{"KOR"}},
	}
	for tck := kernel.Tick(100); tck < 160 && len(ws.PendingInterrupts) == 0; tck++ {
		ws.Clock.Tick = tck
		household.ProcessConscriptionTick(ctx, actor, &pcEv, seoulCity, korCC, true)
	}
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != modern.StoryletConscriptionEvasionArrest {
		t.Fatalf("expected domestic evader to trigger evasion arrest interrupt, got %+v", ws.PendingInterrupts)
	}

	// Verify civilian alt service completion, weekend SMN stress/BW branch, Tier-2 quota exemption, and deferred timeout.
	aut := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(aut, reg, modern.CompCountry, modern.CountryComponent{ISO3: "AUT", Currency: "usd", TreasuryID: tr.ID})
	autCC, _, _ := kernel.GetComponent[modern.CountryComponent](aut, reg, modern.CompCountry)
	vienna := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(vienna, reg, modern.CompCity, modern.CityComponent{CountryID: aut.ID, MedianFormalWage: 300_000})
	vCity, _, _ := kernel.GetComponent[modern.CityComponent](vienna, reg, modern.CompCity)

	actor.Tags = nil
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 20, BirthTick: -20 * 12, BiologicalSex: modern.BioSexMale,
		CitizenshipCountryID: aut.ID, ResidenceCountryID: aut.ID, ResidenceCityID: vienna.ID,
		Conscription: modern.ConscriptionState{Status: modern.ConscriptionStatusCivilian, CountryISO3: "AUT", MonthsLeft: 1},
	})
	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("civilian tick failed: %v", err)
	}
	pcCiv, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcCiv.Conscription.Status != modern.ConscriptionStatusCompleted || actor.Tags[modern.TagVeteranService] {
		t.Fatalf("civilian completion should complete without veteran_service tag, status=%v tags=%+v", pcCiv.Conscription.Status, actor.Tags)
	}

	// Verify active deferment countdown re-triggers when DeferredUntilTick is reached.
	ws.PendingInterrupts = nil
	pcWaitDef := modern.PersonComponent{
		AgeYears: 22, CitizenshipCountryID: aut.ID, ResidenceCountryID: aut.ID, ResidenceCityID: vienna.ID,
		EnrolledDegree: modern.DegreeBachelors, DegreeMonthsLeft: 12,
		Conscription: modern.ConscriptionState{Status: modern.ConscriptionStatusDeferred, CountryISO3: "AUT", DeferredUntilTick: ws.Clock.Tick, BuyoutDeferCount: 1},
	}
	household.ProcessConscriptionTick(ctx, actor, &pcWaitDef, vCity, autCC, true)
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != modern.StoryletConscriptionCallup {
		t.Fatalf("expected deferred timeout to enqueue callup interrupt, got %+v", ws.PendingInterrupts)
	}

	mex := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(mex, reg, modern.CompCountry, modern.CountryComponent{ISO3: "MEX", Currency: "usd", TreasuryID: tr.ID})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 19, BirthTick: -19 * 12, BiologicalSex: modern.BioSexMale,
		CitizenshipCountryID: mex.ID, ResidenceCountryID: mex.ID, ResidenceCityID: seoul.ID,
		Conscription: modern.ConscriptionState{Status: modern.ConscriptionStatusActive, CountryISO3: "MEX", MonthsLeft: 2, WeekendOnlyActive: true},
	})
	ws.Clock.Tick++
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("weekend SMN tick failed: %v", err)
	}
	pcMex, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcMex.Conscription.MonthsLeft != 1 || !pcMex.Conscription.WeekendOnlyActive {
		t.Fatalf("expected weekend SMN countdown 2->1, got %+v", pcMex.Conscription)
	}

	// Tier-2 selective quota exemption check (BRA 7% rate).
	bra := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(bra, reg, modern.CompCountry, modern.CountryComponent{ISO3: "BRA", Currency: "usd"})
	braCC, _, _ := kernel.GetComponent[modern.CountryComponent](bra, reg, modern.CompCountry)
	var sawExemptQuota bool
	for tick := kernel.Tick(200); tick < 240; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		pcBRA := modern.PersonComponent{AgeYears: 18, BiologicalSex: modern.BioSexMale, CitizenshipCountryID: bra.ID}
		household.ProcessConscriptionBirthday(ctx, actor, &pcBRA, vCity, braCC, true)
		if pcBRA.Conscription.Status == modern.ConscriptionStatusExemptQuota {
			sawExemptQuota = true
			break
		}
	}
	if !sawExemptQuota {
		t.Fatal("expected BRA selective lottery roll to produce ConscriptionStatusExemptQuota")
	}

	// Deferred re-trigger after MaxAge clears to Completed without call-up.
	pcOldDef := modern.PersonComponent{
		AgeYears: 36, CitizenshipCountryID: aut.ID, ResidenceCountryID: aut.ID,
		Conscription: modern.ConscriptionState{Status: modern.ConscriptionStatusDeferred, CountryISO3: "AUT", DeferredUntilTick: ws.Clock.Tick + 10},
	}
	household.ProcessConscriptionTick(ctx, actor, &pcOldDef, vCity, autCC, true)
	if pcOldDef.Conscription.Status != modern.ConscriptionStatusCompleted {
		t.Fatalf("expected deferred past MaxAge to become Completed, got %v", pcOldDef.Conscription.Status)
	}
}
