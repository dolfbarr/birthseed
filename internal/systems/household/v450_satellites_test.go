package household

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func v450HHWorld(t *testing.T, seed uint64, iso3 string, ccy kernel.ResourceID) (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, kernel.EntityID, kernel.EntityID, kernel.EntityID) {
	t.Helper()
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	res := []kernel.ResourceDef{
		{ID: "usd", Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0},
		{ID: "chf", Name: "CHF", Symbol: "Fr", Kind: "currency", BaseFX: 0.9},
		{ID: "eur", Name: "EUR", Symbol: "E", Kind: "currency", BaseFX: 0.92},
	}
	ws := kernel.NewWorldState(seed, kernel.DefaultMonthlyCalendar(), res, 1, 2, 3)
	treas := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	hhPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: iso3, Currency: ccy, CPIIndex: 1.0, GDPPerCapitaUSD: 60_000,
		ChildLabourRate: 0.15, TertiaryEnrollRate: 0.70,
		TreasuryID: treas.ID, HouseholdPoolID: hhPool.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:nyc", Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: ctry.ID, MedianFormalWage: 400_000, CostOfLivingMult: 1.0,
		Latitude: 42.0, MonthlyDepthUSD: 50_000_000,
	})
	return ws, reg, ctry.ID, city.ID, treas.ID, hhPool.ID
}

func TestV450WealthFamilyAllowancesGiftsTrustsAndPoverty(t *testing.T) {
	t.Parallel()

	ws, reg, ctryID, cityID, _, hhPoolID := v450HHWorld(t, 101, "USA", "usd")
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(ctryID), reg, modern.CompCountry)
	city, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cityID), reg, modern.CompCity)

	// 1. CheckPovertyWorkPressure guards & distressed working-class vs extreme poverty trigger.
	if CheckPovertyWorkPressure(ctx, nil, nil, city, cc) {
		t.Fatal("nil entity should return false")
	}
	youth := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statEducation: 40}})
	ws.ActiveActorID = youth.ID
	p1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	p2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: youth.ID, To: p1.ID, Kind: kernel.RelParent, Strength: 75})
	ws.Graph.Add(kernel.Relation{From: youth.ID, To: p2.ID, Kind: kernel.RelParent, Strength: 75})
	fr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: youth.ID, To: fr.ID, Kind: kernel.RelFriend, Strength: 60})

	// Working class with wealthy parents -> not distressed -> returns false; then broke parents -> distressed triggers.
	_ = ws.Ledger.Transfer(0, hhPoolID, p1.ID, "usd", 5_000_000, "seed", true)
	pcY := modern.PersonComponent{AgeYears: 15, FamilyWealthClass: modern.FamilyClassWorkingClass}
	if CheckPovertyWorkPressure(ctx, youth, &pcY, city, cc) {
		t.Fatal("non-distressed working-class youth should not trigger poverty work pressure")
	}
	// Cooldown active guard.
	ws.StoryletCooldowns[modern.StoryletFamilyPovertyWorkPressure] = 50
	pcY.FamilyWealthClass = modern.FamilyClassExtremePoverty
	if CheckPovertyWorkPressure(ctx, youth, &pcY, city, cc) {
		t.Fatal("cooldown should suppress poverty work pressure")
	}
	ws.StoryletCooldowns[modern.StoryletFamilyPovertyWorkPressure] = 0
	// Broke working-class parents trigger over sweep.
	_ = ws.Ledger.Transfer(0, p1.ID, hhPoolID, "usd", 5_000_000, "drain", true)
	pcY.FamilyWealthClass = modern.FamilyClassWorkingClass
	firedPov := false
	for tick := kernel.Tick(1); tick <= 120; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		ws.StoryletCooldowns[modern.StoryletFamilyPovertyWorkPressure] = 0
		if CheckPovertyWorkPressure(ctx, youth, &pcY, city, cc) {
			firedPov = true
			break
		}
	}
	if !firedPov {
		t.Fatal("expected distressed working-class youth to trigger poverty work pressure")
	}

	// 2. ProcessYouthAndStudentAllowances: all 4 pocket policies + all 5 student wealth classes + employed pause + broke pause + EstimateParentAllowanceAvailable.
	if ProcessYouthAndStudentAllowances(ctx, nil, &pcY, city, cc) != 0 {
		t.Fatal("nil entity allowance should return 0")
	}
	if EstimateParentAllowanceAvailable(nil, nil, youth.ID, "usd", 40, 100, 100, false) != 0 {
		t.Fatal("nil ws EstimateParentAllowanceAvailable should return 0")
	}
	_ = ws.Ledger.Transfer(1, hhPoolID, p1.ID, "usd", 10_000_000, "seed:p1", true)
	_ = ws.Ledger.Transfer(1, hhPoolID, p2.ID, "usd", 10_000_000, "seed:p2", true)
	_ = kernel.SetComponent(p1, reg, modern.CompCareer, modern.CareerComponent{Currency: "usd", MonthlySalary: 500_000})
	_ = kernel.SetComponent(youth, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyTennis, Skill: 30, Active: true}},
	})
	if avail := EstimateParentAllowanceAvailable(ws, reg, youth.ID, "usd", 40, 100_000, 50_000, true); avail != 50_000 {
		t.Fatalf("expected 50_000 available with capToBudget, got %d", avail)
	}
	if avail := EstimateParentAllowanceAvailable(ws, reg, youth.ID, "usd", 40, 100_000, 999_999_999, true); avail != 0 {
		t.Fatalf("expected 0 when target exceeds parent budget cap, got %d", avail)
	}
	for _, pol := range []string{modern.YouthAllowanceSave, modern.YouthAllowanceFunFriends, modern.YouthAllowanceBooksHobbies, modern.YouthAllowanceBalanced} {
		pcP := modern.PersonComponent{AgeYears: 14, FamilyWealthClass: modern.FamilyClassAffluent, YouthAllowancePolicy: pol}
		if paid := ProcessYouthAndStudentAllowances(ctx, youth, &pcP, city, cc); paid <= 0 {
			t.Fatalf("expected positive youth allowance for policy %s, got %d", pol, paid)
		}
	}
	// Student allowances across all wealth classes.
	for _, wc := range []string{modern.FamilyClassMiddleClass, modern.FamilyClassAffluent, modern.FamilyClassUltraWealthy, modern.FamilyClassWorkingClass, modern.FamilyClassExtremePoverty} {
		pcS := modern.PersonComponent{AgeYears: 20, EnrolledDegree: modern.DegreeBachelors, DegreeMonthsLeft: 12, FamilyWealthClass: wc}
		paid := ProcessYouthAndStudentAllowances(ctx, youth, &pcS, city, cc)
		if wc == modern.FamilyClassExtremePoverty && paid != 0 {
			t.Fatalf("extreme poverty student should receive 0 allowance, got %d", paid)
		}
	}
	// High-earning student pauses allowance.
	_ = kernel.SetComponent(youth, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 1, MonthlySalary: 400_000})
	pcSE := modern.PersonComponent{AgeYears: 20, EnrolledDegree: modern.DegreeBachelors, DegreeMonthsLeft: 12, FamilyWealthClass: modern.FamilyClassAffluent}
	if paid := ProcessYouthAndStudentAllowances(ctx, youth, &pcSE, city, cc); paid != 0 || !pcSE.StudentAllowancePaused {
		t.Fatalf("expected employed student allowance paused, got paid=%d paused=%v", paid, pcSE.StudentAllowancePaused)
	}
	// Student with broke parents pauses allowance.
	_ = kernel.SetComponent(youth, reg, modern.CompCareer, modern.CareerComponent{})
	_ = ws.Ledger.Transfer(1, p1.ID, hhPoolID, "usd", ws.Ledger.Balance(p1.ID, "usd"), "drain", true)
	_ = ws.Ledger.Transfer(1, p2.ID, hhPoolID, "usd", ws.Ledger.Balance(p2.ID, "usd"), "drain", true)
	pcSB := modern.PersonComponent{AgeYears: 20, EnrolledDegree: modern.DegreeBachelors, DegreeMonthsLeft: 12, FamilyWealthClass: modern.FamilyClassAffluent}
	if paid := ProcessYouthAndStudentAllowances(ctx, youth, &pcSB, city, cc); paid != 0 || !pcSB.StudentAllowancePaused {
		t.Fatalf("expected broke-parent student allowance paused, got paid=%d paused=%v", paid, pcSB.StudentAllowancePaused)
	}

	// 3. ProcessComingOfAgeGiftV0102 across all wealth classes + orphan gift + already-paid guard.
	_ = ws.Ledger.Transfer(1, hhPoolID, p1.ID, "usd", 5_000_000, "seed:gift1", true)
	_ = ws.Ledger.Transfer(1, hhPoolID, p2.ID, "usd", 5_000_000, "seed:gift2", true)
	for _, wc := range []string{modern.FamilyClassExtremePoverty, modern.FamilyClassWorkingClass, modern.FamilyClassMiddleClass, modern.FamilyClassAffluent, modern.FamilyClassUltraWealthy} {
		pcG := modern.PersonComponent{AgeYears: 18, FamilyWealthClass: wc}
		g := ProcessComingOfAgeGiftV0102(ctx, youth, &pcG, city, cc)
		if wc == modern.FamilyClassExtremePoverty && g != 0 {
			t.Fatalf("extreme poverty coming-of-age gift should be 0, got %d", g)
		}
		if wc != modern.FamilyClassExtremePoverty && g <= 0 {
			t.Fatalf("expected positive coming-of-age gift for %s, got %d", wc, g)
		}
	}
	// Orphan (no living parents) receives gift from HouseholdPoolID.
	orphan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = orphan.ID
	pcOrph := modern.PersonComponent{AgeYears: 18}
	if g := ProcessComingOfAgeGiftV0102(ctx, orphan, &pcOrph, city, cc); g <= 0 {
		t.Fatalf("expected orphan coming-of-age gift from household pool, got %d", g)
	}

	// 4. ProcessTrustFundsTick: Age-16 reveal, stipulation pending, bachelors/clean-record/default stip, Age-30 50/50 partial forfeit.
	esc1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	esc2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Transfer(1, hhPoolID, esc1.ID, "usd", 200_000, "trust:1", true)
	_ = ws.Ledger.Transfer(1, hhPoolID, esc2.ID, "usd", 200_000, "trust:2", true)
	pcTF := modern.PersonComponent{
		AgeYears:    16,
		LegalStatus: modern.LegalStatusUnderAudit,
		TrustFunds: []modern.TrustFundAccount{
			{EscrowEntityID: esc1.ID, Currency: "usd", UnlockAge: 21, Stipulation: modern.TrustStipBachelorsDegree, Status: modern.TrustStatusLocked, GrantorID: p1.ID},
			{EscrowEntityID: esc2.ID, Currency: "usd", UnlockAge: 16, Stipulation: modern.TrustStipCleanRecord, Status: modern.TrustStatusLocked},
		},
	}
	ProcessTrustFundsTick(ctx, orphan, &pcTF, 15, cc)
	if pcTF.TrustFunds[1].Status != modern.TrustStatusStipulationPending {
		t.Fatalf("expected clean-record trust pending under audit, got %s", pcTF.TrustFunds[1].Status)
	}
	// Age 30 partial 50/50 forfeit on unmet bachelors stipulation -> splits 100k to actor and 100k back to grantor p1.
	pcTF.AgeYears = 30
	if !ProcessTrustFundsTick(ctx, orphan, &pcTF, 29, cc) {
		t.Fatal("expected trust funds tick change at age 30")
	}
	if pcTF.TrustFunds[0].Status != modern.TrustStatusForfeitedPartial || pcTF.TrustFunds[1].Status != modern.TrustStatusForfeitedPartial {
		t.Fatalf("expected Age-30 partial forfeit on unmet stipulations, got %+v", pcTF.TrustFunds)
	}
	if !trustStipulationSatisfied(modern.PersonComponent{}, "unknown_stip", "USA") {
		t.Fatal("unknown stipulation should default to satisfied (true)")
	}
}

func TestV450V2170EducationMilitaryAndConscription(t *testing.T) {
	t.Parallel()

	ws, reg, ctryID, cityID, _, hhPoolID := v450HHWorld(t, 202, "CHE", "chf")
	sys := New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(ctryID), reg, modern.CompCountry)
	city, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cityID), reg, modern.CompCity)

	// Add a second country (KOR) for conscription buyout/deferment/evasion & defense firm for aviator graduation.
	kor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(kor, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "KOR", Currency: "usd", CPIIndex: 1.0, HouseholdPoolID: hhPoolID, // TreasuryID==0 tests fallback to HouseholdPoolID
	})
	seoul := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(seoul, reg, modern.CompCity, modern.CityComponent{CountryID: kor.ID, MedianFormalWage: 300_000})
	defFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(defFirm, reg, modern.CompFirm, modern.FirmComponent{CityID: seoul.ID, SectorID: "defense"})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 85, statStress: 88, statEducation: 70, statReputation: 60},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Transfer(0, hhPoolID, actor.ID, "usd", 10_000_000, "seed:usd", true)
	_ = ws.Ledger.Transfer(0, hhPoolID, actor.ID, "chf", 10_000_000, "seed:chf", true)

	// 1. tickV2170Monthly: nil guard, magnet school + active hobby, futoko onset (with anxiety), exam retake completion,
	// semester exchange completion, license adaptation completion, academy aviator graduation, GI-bill, military pension, survivor stipend.
	sys.tickV2170Monthly(ctx, nil, nil, city, cc, true)
	licItem := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(licItem, reg, modern.CompItem, modern.ItemComponent{DefID: "med_license", JurisdictionISO3: "USA"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: licItem.ID, Kind: kernel.RelOwns})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyTennis, Skill: 40, Active: true}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Chronics: []modern.ChronicCondition{{Kind: modern.MHKindAnxiety, Stage: "moderate"}},
	})

	pc := modern.PersonComponent{
		AgeYears:             15,
		BiologicalSex:        modern.BioSexMale,
		ResidenceCountryID:   kor.ID,
		ResidenceCityID:      seoul.ID,
		CitizenshipCountryID: ctryID,
		SchoolStatus:         modern.SchoolStatusEnrolled,
		MagnetSchool:         modern.MagnetGiftedScience,
		ExamRetakeMonthsLeft: 1,
		EnrolledDegree:       modern.DegreeBachelors,
		DegreeMonthsLeft:     12,
		SemesterExchange:     &modern.SemesterExchangeState{HostISO3: "DEU", MonthsLeft: 1, MonthlyStipend: 50_000},
		LicenseAdaptations:   []modern.LicenseAdaptationState{{ItemDefID: "med_license", TargetISO3: "CHE", MonthsLeft: 1}},
		Military: &modern.MilitaryCareerState{
			AcademyActive:         true,
			AcademyCountryISO3:    "KOR",
			AcademyBranch:         "aviator",
			AcademyMonthsLeft:     1,
			AcademyStipendMonthly: 40_000,
			GIBillEligible:        true,
			GIBillMonthsRemaining: 6,
		},
		SurvivorStipend: &modern.SurvivorStipendState{MonthlyReal: 30_000, MonthsLeft: 1},
	}
	ws.Clock.Tick = 12
	korCC, _, _ := kernel.GetComponent[modern.CountryComponent](kor, reg, modern.CompCountry)
	seoulCity, _, _ := kernel.GetComponent[modern.CityComponent](seoul, reg, modern.CompCity)
	sys.tickV2170Monthly(ctx, actor, &pc, seoulCity, korCC, true)
	if pc.SemesterExchange != nil || len(pc.LicenseAdaptations) != 0 || pc.SurvivorStipend != nil || pc.Military.AcademyActive {
		t.Fatalf("expected exchange, adaptation, survivor stipend, and aviator academy completed: %+v", pc)
	}
	icAfter, _, _ := kernel.GetComponent[modern.ItemComponent](licItem, reg, modern.CompItem)
	if icAfter.JurisdictionISO3 != "CHE" {
		t.Fatalf("expected adapted license JurisdictionISO3 == CHE, got %q", icAfter.JurisdictionISO3)
	}
	// Also test PensionVested payout when separated from military (clearing CareerComponent).
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{})
	pc.Military.PensionVested = true
	pc.Military.PensionCountryID = ctryID
	pc.Military.PensionBaseMonthlyReal = 100_000
	pc.Military.PensionReplacementPct = 0.50
	sys.tickV2170Monthly(ctx, actor, &pc, city, cc, true)
	if !pc.Military.PensionStarted {
		t.Fatal("expected vested military pension started upon separation")
	}

	// PayLineOfDutySurvivorGratuity: nil guard, non-active-duty guard, minor child fallback when no spouse.
	PayLineOfDutySurvivorGratuity(ctx, nil, pc, city, cc)
	PayLineOfDutySurvivorGratuity(ctx, actor, pc, city, cc) // not active duty
	kidBen := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(kidBen, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 8})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: kidBen.ID, Kind: kernel.RelChild})
	pcActiveDuty := modern.PersonComponent{Military: &modern.MilitaryCareerState{AcademyActive: true}}
	PayLineOfDutySurvivorGratuity(ctx, actor, pcActiveDuty, city, cc)
	if ws.Ledger.Balance(kidBen.ID, "chf") <= 0 {
		t.Fatal("expected minor child beneficiary to receive line-of-duty survivor gratuity")
	}

	// 2. Conscription tick & birthday: active weekend + full-time fitness + civilian + completion + deferred (timeout/maxAge) + evasion arrest + Swiss exemption tax + medical/quota exemptions.
	ProcessConscriptionTick(ctx, nil, nil, city, cc, true)
	ProcessConscriptionBirthday(ctx, nil, nil, city, cc, true)
	// Full-time active service reaching FitnessAccum >= 2.5 & completing.
	pcCon := modern.PersonComponent{
		AgeYears: 20, BiologicalSex: modern.BioSexMale, CitizenshipISO3s: []string{"KOR"},
		Conscription: modern.ConscriptionState{Status: modern.ConscriptionStatusActive, MonthsLeft: 1, FitnessAccum: 2.3},
	}
	ProcessConscriptionTick(ctx, actor, &pcCon, seoulCity, korCC, true)
	if pcCon.Conscription.Status != modern.ConscriptionStatusCompleted || pcCon.Conscription.FitnessGained != 1 || !actor.Tags[modern.TagVeteranService] {
		t.Fatalf("expected active conscription fitness gain + completion, got %+v", pcCon.Conscription)
	}
	// Weekend-only + Civilian status.
	pcWk := modern.PersonComponent{
		AgeYears: 20, BiologicalSex: modern.BioSexMale, CitizenshipISO3s: []string{"KOR"},
		Conscription: modern.ConscriptionState{Status: modern.ConscriptionStatusActive, WeekendOnlyActive: true, MonthsLeft: 3},
	}
	ProcessConscriptionTick(ctx, actor, &pcWk, seoulCity, korCC, true)
	pcCiv := modern.PersonComponent{
		AgeYears: 20, BiologicalSex: modern.BioSexMale, CitizenshipISO3s: []string{"KOR"},
		Conscription: modern.ConscriptionState{Status: modern.ConscriptionStatusCivilian, MonthsLeft: 3},
	}
	ProcessConscriptionTick(ctx, actor, &pcCiv, seoulCity, korCC, true)
	// Deferred past MaxAge completes; deferred studyEnded enqueues callup with buyout/uni/civilian choices.
	pcDefOld := modern.PersonComponent{
		AgeYears: 45, BiologicalSex: modern.BioSexMale, CitizenshipCountryID: ctryID,
		Conscription: modern.ConscriptionState{Status: modern.ConscriptionStatusDeferred},
	}
	ProcessConscriptionTick(ctx, actor, &pcDefOld, city, cc, true)
	if pcDefOld.Conscription.Status != modern.ConscriptionStatusCompleted {
		t.Fatalf("expected over-MaxAge deferred conscription completed, got %s", pcDefOld.Conscription.Status)
	}
	ws.PendingInterrupts = nil
	pcDefEnd := modern.PersonComponent{
		AgeYears: 22, BiologicalSex: modern.BioSexMale, CitizenshipCountryID: ctryID,
		Conscription: modern.ConscriptionState{Status: modern.ConscriptionStatusDeferred},
	}
	ProcessConscriptionTick(ctx, actor, &pcDefEnd, city, cc, true)
	if !hasPendingConscriptionInterrupt(ws) {
		t.Fatal("expected deferred study-ended callup interrupt")
	}
	// Domestic draft-evasion arrest sweep.
	ws.PendingInterrupts = nil
	pcEvade := modern.PersonComponent{
		AgeYears: 22, BiologicalSex: modern.BioSexMale, ResidenceCountryID: kor.ID, CitizenshipCountryID: kor.ID,
		Conscription: modern.ConscriptionState{Status: modern.ConscriptionStatusEvaded, CountryISO3: "KOR", EvaderISO3: []string{"KOR"}},
	}
	sawArrest := false
	for tick := kernel.Tick(20); tick <= 60; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		ProcessConscriptionTick(ctx, actor, &pcEvade, seoulCity, korCC, true)
		if hasPendingConscriptionArrestInterrupt(ws) {
			sawArrest = true
			break
		}
	}
	if !sawArrest {
		t.Fatal("expected domestic draft-evasion arrest interrupt")
	}
	// Birthday: Swiss exemption tax (unemployed fallback & auto-FX from USD) + medical exemption + suppressWartime + selective lottery quota exemption.
	_ = ws.Ledger.Transfer(60, actor.ID, hhPoolID, "chf", ws.Ledger.Balance(actor.ID, "chf"), "drain:chf", true)
	pcSwiss := modern.PersonComponent{
		AgeYears: 22, BiologicalSex: modern.BioSexMale, CitizenshipCountryID: ctryID, ResidenceCountryID: kor.ID,
		Conscription: modern.ConscriptionState{ExemptionTaxUntil: 37},
	}
	actor.BaseStats[statHealth] = 25 // triggers medical exemption
	ProcessConscriptionBirthdayWithSafety(ctx, actor, &pcSwiss, seoulCity, korCC, true, false)
	if pcSwiss.Conscription.Status != modern.ConscriptionStatusExemptMedical {
		t.Fatalf("expected medical exemption at health=25, got %s", pcSwiss.Conscription.Status)
	}
	// Selective lottery country (DEU/DNK/BRA) with suppressWartime=true vs false.
	actor.BaseStats[statHealth] = 90
	pcBra := modern.PersonComponent{AgeYears: 19, BiologicalSex: modern.BioSexMale, CitizenshipISO3s: []string{"BRA"}}
	ProcessConscriptionBirthdayWithSafety(ctx, actor, &pcBra, city, cc, false, true)
	for tick := kernel.Tick(70); tick <= 120; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		pcBra.Conscription.Status = modern.ConscriptionStatusNone
		ProcessConscriptionBirthdayWithSafety(ctx, actor, &pcBra, city, cc, true, false)
		if pcBra.Conscription.Status == modern.ConscriptionStatusExemptQuota {
			break
		}
	}
	if pcBra.Conscription.Status != modern.ConscriptionStatusExemptQuota {
		t.Fatal("expected selective lottery quota exemption for BRA")
	}
}

func TestV450V2230AgencyRhythmParentingFinancesIdentityAndNetworking(t *testing.T) {
	t.Parallel()

	ws, reg, ctryID, cityID, _, hhPoolID := v450HHWorld(t, 303, "USA", "usd")
	sys := New().WithRituals([]modern.RitualDef{
		{ID: "evening_journaling", StressAtten: 0.04, HealthDelta: 0.2, SocialDelta: 0.1, EnrichesMemoir: true, SpawnsContact: true, MonthlyCostUSD: 5_000},
		{ID: "letter_writing_kin", StressAtten: 0.04, EnrichesMemoir: true},
	})
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(ctryID), reg, modern.CompCountry)
	city, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cityID), reg, modern.CompCity)

	// 1. HandleMoodletTriggered guards & duration clamps (<1 -> 2, >6 -> 6).
	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 75, statStress: 30, statEducation: 70, statReputation: 60},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Transfer(0, hhPoolID, actor.ID, "usd", 5_000_000, "seed", true)
	_ = ws.Ledger.Transfer(0, hhPoolID, actor.ID, "eur", 100_000, "seed:eur", true)
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 35, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	_ = HandleMoodletTriggered(ctx, kernel.Event{Payload: "bad"})
	_ = HandleMoodletTriggered(ctx, kernel.Event{Payload: modern.MoodletTriggeredPayload{PersonID: 999999, Kind: "joy"}})
	_ = HandleMoodletTriggered(ctx, kernel.Event{Payload: modern.MoodletTriggeredPayload{PersonID: actor.ID, Kind: "joy1", DurationMonths: 0}})
	_ = HandleMoodletTriggered(ctx, kernel.Event{Payload: modern.MoodletTriggeredPayload{PersonID: actor.ID, Kind: "joy2", DurationMonths: 20}})

	// 2. v2230ExtraBandwidth, v2230StressBufferExtras, isWhimFulfilled (all 8), evaluateCustomGoalValue (all 9), isLifeVowBreached (all 5), Homestead & Sailboat cyclone.
	if sys.v2230ExtraBandwidth(nil, true) != 0 {
		t.Fatal("nil pc bandwidth should be 0")
	}
	if a, b, c := sys.v2230StressBufferExtras(ws, ctx, actor.ID, nil); a != 0 || b != 0 || c != 0 {
		t.Fatal("nil pc stress extras should be 0")
	}
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{IsPrimary: true, CityID: cityID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: "stargazing", Skill: 50, Active: true},
			{Discipline: modern.HobbyMusic, Skill: 60, Active: true},
			{Discipline: modern.HobbyCulinary, Skill: 45, Active: true},
		},
	})
	loanEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(loanEnt, reg, modern.CompLoan, modern.LoanComponent{RemainingPrincipal: 100_000})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: loanEnt.ID, Kind: kernel.RelOwes})
	for i := 0; i < 5; i++ {
		it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
		_ = kernel.SetComponent(it, reg, modern.CompItem, modern.ItemComponent{Surface: string(kernel.SurfaceStore)})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: it.ID, Kind: kernel.RelOwns})
	}
	pc2230 := modern.PersonComponent{
		AgeYears: 35, ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: 999,
		HousingMode: modern.HousingLiveaboardSailboat, DwellingMeta: &modern.DwellingMeta{Condition: 0},
		UpkeepShortfallStreak: 1, TripsTaken: 2, VisitedISO3s: []string{"USA", "DEU"},
		YTDInflowLocal: 1_000_000, YTDCharitableGivingLocal: 10_000,
		LifetimeMetrics: &modern.LifetimeMetrics{BooksRead: 5, FlightsTaken: 1},
		Rituals:         []string{"evening_journaling", "letter_writing_kin", "sunday_family_dinner", "weekly_farmers_market"},
		Homestead:       &modern.HomesteadState{Kind: modern.HomesteadPermaculture, PropertyID: prop.ID, SoilHealth: 60, LastSeasonTended: "winter", TendedThisSeason: true},
		PassionProjects: []modern.PassionProject{
			{Kind: modern.PassionBackyardObserv, ProgressMonths: 1, TargetMonths: 10},
			{Kind: modern.PassionFamilyCookbook, ProgressMonths: 1, TargetMonths: 10},
		},
		Whims: []modern.ActiveWhim{
			{TemplateID: "fear_debt", Kind: modern.WhimKindFear},
			{TemplateID: "read_classic_novel", Kind: modern.WhimKindWish, CreatedTick: 1, BaselineValue: 0},
		},
		CustomGoals: []modern.CustomGoal{
			{ID: "g_exp", MetricKind: modern.GoalMetricEducation, TargetValue: 10, DeadlineTick: 1},
			{ID: "g_notitle", MetricKind: modern.GoalMetricEducation, TargetValue: 50},
		},
		LifeVows: []modern.ActiveVow{
			{ID: modern.VowZeroDebt, StartedTick: 1},
			{ID: modern.VowMinimalist4Items, StartedTick: 1},
			{ID: modern.VowZeroFlight, StartedTick: 1},
			{ID: modern.VowRadicalGenerous, StartedTick: 1, SustainedMonths: 11},
			{ID: modern.VowLifelongLearner, StartedTick: 1, SustainedMonths: 11},
			{ID: "unknown_vow", StartedTick: 1},
		},
	}
	ws.Clock.Tick = 11 // month0 == 11
	_ = sys.v2230ExtraBandwidth(&pc2230, true)
	_, ritAtt, _ := sys.v2230StressBufferExtras(ws, ctx, actor.ID, &pc2230)
	if ritAtt != 0.06 {
		t.Fatalf("expected ritualAtten capped at 0.06, got %f", ritAtt)
	}
	for _, tpl := range []string{"host_sunday_table", "handwrite_letter", "read_classic_novel", "stargaze_night", "explore_neighbor_town", "visit_botanical_garden", "learn_a_song", "bake_sourdough", "unknown"} {
		_ = sys.isWhimFulfilled(ws, ctx, actor, &pc2230, modern.ActiveWhim{TemplateID: tpl, CreatedTick: 1})
	}
	for _, mk := range []string{modern.GoalMetricNetWorthUSD, modern.GoalMetricEducation, modern.GoalMetricHealth, modern.GoalMetricReputation, modern.GoalMetricCountriesVisit, modern.GoalMetricBooksRead, modern.GoalMetricHobbySkill, modern.GoalMetricWhimsFulfilled, modern.GoalMetricVowMonthsSust, "unknown"} {
		_ = sys.evaluateCustomGoalValue(ws, ctx, actor, &pc2230, mk)
	}
	for _, v := range pc2230.LifeVows {
		_ = sys.isLifeVowBreached(ws, ctx, actor, &pc2230, v, 11)
	}
	cityCyclone := city
	cityCyclone.ActiveDisasterKind = "cyclone"
	if err := sys.tickV2230AgencyRhythmSanctuary(ctx, actor, &pc2230, cityCyclone, cc, true); err != nil {
		t.Fatalf("tickV2230AgencyRhythmSanctuary: %v", err)
	}
	if pc2230.DwellingMeta.Condition != 84.0 { // 90 - 6.0 cyclone wear
		t.Fatalf("expected sailboat cyclone wear to 84.0, got %f", pc2230.DwellingMeta.Condition)
	}
	// Homestead with unowned/dead property deactivates cleanly.
	pc2230.Homestead = &modern.HomesteadState{Kind: modern.HomesteadPermaculture, PropertyID: 999999}
	_ = sys.tickV2230AgencyRhythmSanctuary(ctx, actor, &pc2230, city, cc, true)
	if pc2230.Homestead != nil {
		t.Fatal("expected homestead cleared when property missing")
	}

	// 3. parenting_elder_v130: disabled child + Hikikomori 8050 stress, special-needs care, foster stipend, aging-out & in-law elder care, orphan guardian, child Age-18 trade/cofund.
	disKid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(disKid, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 10, Disability: &modern.DisabilityProfile{MobilityGMFCS: 3},
		ChildDev: &modern.ChildDevState{Extracurriculars: []string{"a", "b", "c"}, SpecialNeedsCarePlan: modern.SpecialNeedsEarlyIntervention},
	})
	hikiKid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(hikiKid, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, Disability: &modern.DisabilityProfile{HikikomoriActive: true},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: disKid.ID, Kind: kernel.RelChild})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: hikiKid.ID, Kind: kernel.RelChild})
	pcEld := modern.PersonComponent{
		AgeYears: 68, IsFosterChild: true, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		ParentCareMode: modern.ParentCareHandsOn, SelfElderCareMode: modern.SelfElderCareFamilyHome,
		ReciprocalCare: &modern.ReciprocalCareOffer{ChildID: hikiKid.ID, Accepted: true, CostSharePct: 30},
	}
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		ElderAutonomy: &modern.ElderAutonomyState{MobilityTier: modern.MobilityAssisted, PhysioActive: true},
	})
	if stDelta := sys.v130ElderCareStressDelta(ws, reg, actor.ID, pcEld); stDelta <= 0 {
		t.Fatalf("expected positive elder/disabled/8050 stress delta, got %f", stDelta)
	}
	// Add foster ward & elderly in-law for upkeep/storylets.
	ward := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(ward, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 10})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: ward.ID, Kind: kernel.RelGuardian, Tags: []string{modern.TagFosterWard}})
	inLaw := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(inLaw, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 75})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: inLaw.ID, Kind: kernel.RelInLaw, Strength: 60})
	ws.PendingInterrupts = nil
	sys.applyV130ElderCareUpkeep(ctx, actor, &pcEld, city, cc, 50_000_000)
	if !pcEld.FosterAgingOutPrompted {
		t.Fatal("expected FosterAgingOutPrompted set for age>=18 foster child")
	}
	ws.PendingInterrupts = nil
	sys.applyV130ElderCareUpkeep(ctx, actor, &pcEld, city, cc, 50_000_000)
	// Orphan routing -> foster care when no kin guardian exists.
	orphKid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	pcOK := modern.PersonComponent{AgeYears: 10}
	sys.routeOrphanMinorGuardian(ctx, orphKid, &pcOK)
	if !pcOK.IsFosterChild {
		t.Fatal("expected orphan without living kin routed to foster care")
	}
	// Child Age-18 transitions: TradeApp & UniPrep CoFundFull with CoFundCapLocal.
	chTrade := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statEducation: 75}})
	pcCT := modern.PersonComponent{AgeYears: 18, ChildDev: &modern.ChildDevState{CrossroadsChoice: modern.CrossroadsTradeApp}}
	processActiveChildAge18Transition(ctx, chTrade, &pcCT, city, cc)
	if pcCT.EnrolledDegree != modern.DegreeVocational {
		t.Fatalf("expected CrossroadsTradeApp enrolled in vocational, got %s", pcCT.EnrolledDegree)
	}
	chUni := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statEducation: 85}})
	pcCU := modern.PersonComponent{AgeYears: 18, ChildSchoolPlan: modern.ChildSchoolTutored, ChildDev: &modern.ChildDevState{CrossroadsChoice: modern.CrossroadsUniPrep, CoFundUniMode: modern.CoFundFull, CoFundCapLocal: 500_000}}
	processActiveChildAge18Transition(ctx, chUni, &pcCU, city, cc)

	// 4. finances_v121: PartnerSupported (actor as supporter, external supporter paying & shortfall dispute, activeCohabitingOrSpousePartner).
	partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(partner, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 34, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	_ = kernel.SetComponent(partner, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 1, MonthlySalary: 600_000})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 1, MonthlySalary: 600_000})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Tags: []string{modern.StageCohabiting}})
	// Actor supporting partner (frac > 0.20 clamped to 0.20).
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		HouseholdFinanceMode: modern.FinanceModePartnerSupported, FinanceSupporterID: actor.ID, DependentAllowanceFrac: 0.35,
	})
	if err := sys.applyActorHouseholdFinanceUpkeep(ctx, actor, city, cc, 50_000, 50_000_000); err != nil {
		t.Fatalf("actor supporter upkeep: %v", err)
	}
	// External supporter paying with frac <= 0 (defaults 0.10), then external supporter broke -> reverts to Separate + dispute.
	_ = ws.Ledger.Transfer(11, hhPoolID, partner.ID, "usd", 500_000, "seed:partner", true)
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		HouseholdFinanceMode: modern.FinanceModePartnerSupported, FinanceSupporterID: partner.ID, DependentAllowanceFrac: 0,
	})
	if err := sys.applyActorHouseholdFinanceUpkeep(ctx, actor, city, cc, 50_000, 50_000_000); err != nil {
		t.Fatalf("partner supporter upkeep: %v", err)
	}
	_ = ws.Ledger.Transfer(11, partner.ID, hhPoolID, "usd", ws.Ledger.Balance(partner.ID, "usd"), "drain:partner", true)
	if err := sys.applyActorHouseholdFinanceUpkeep(ctx, actor, city, cc, 50_000, 50_000_000); err != nil {
		t.Fatalf("partner supporter shortfall fallback: %v", err)
	}
	socDis, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, reg, modern.CompSocial)
	if socDis.HouseholdFinanceMode != modern.FinanceModeSeparate || len(socDis.ActiveDisputes) == 0 {
		t.Fatalf("expected shortfall to revert to Separate & open finances dispute, got %+v", socDis)
	}

	// 5. identity_v131 & networking_v130: congregation upkeep, bereavement cushion, same-sex/transition stress, rival stress cap 1.5, high circle upkeep pct cap 6%.
	sys.payCongregationUpkeep(ctx, actor, modern.PersonComponent{AgeYears: 30, ReligionID: string(modern.ReligionCatholic), Religiosity: string(modern.ReligiosityDevout), LifestyleTier: modern.LifestyleModest}, city, cc, 50_000_000)
	if v131BereavementCushionMult(modern.PersonComponent{ReligionID: string(modern.ReligionCatholic), Religiosity: string(modern.ReligiosityDevout)}) != 0.80 ||
		v131BereavementCushionMult(modern.PersonComponent{ReligionID: string(modern.ReligionCatholic), Religiosity: string(modern.ReligiosityObservant)}) != 0.88 ||
		v131BereavementCushionMult(modern.PersonComponent{ReligionID: string(modern.ReligionCatholic), Religiosity: string(modern.ReligiosityCultural)}) != 1.0 {
		t.Fatal("unexpected bereavement cushion multipliers")
	}
	pcTrans := modern.PersonComponent{AgeYears: 30, TransitionState: modern.TransitionMedical, ResidenceCityID: cityID}
	_ = sys.v131IdentitySocialStress(ws, ctx, actor.ID, &pcTrans, &cc, true)
	for i := 0; i < 4; i++ {
		r := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: r.ID, Kind: kernel.RelRival})
	}
	if rs := sys.v130RivalStress(ws, actor.ID); rs != 1.5 {
		t.Fatalf("expected rival stress capped at 1.5, got %f", rs)
	}
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		CirclePriorities: map[string]string{modern.CircleFamily: modern.PrioHigh, modern.CirclePartner: modern.PrioHigh, modern.CircleUseful: modern.PrioHigh, modern.CircleFriends: modern.PrioHigh},
		ContactPins:      map[kernel.EntityID]string{partner.ID: modern.PinHigh, ward.ID: modern.PinHigh},
	})
	sys.payHighCircleUpkeep(ctx, actor, modern.PersonComponent{AgeYears: 30}, city, cc, 50_000_000)
}
