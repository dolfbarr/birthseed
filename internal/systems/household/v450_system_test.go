package household

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

type v450TestCatalog struct {
	items map[string]kernel.ItemDef
}

func (c v450TestCatalog) StatDef(kernel.StatID) (kernel.StatDef, bool) {
	return kernel.StatDef{}, false
}

func (c v450TestCatalog) ResourceDef(kernel.ResourceID) (kernel.ResourceDef, bool) {
	return kernel.ResourceDef{}, false
}

func (c v450TestCatalog) SimPackHash() string { return "v450-test" }

func (c v450TestCatalog) ItemDef(id string) (kernel.ItemDef, bool) {
	d, ok := c.items[id]
	return d, ok
}

func TestV450SystemConfigRedenomAndStressInspect(t *testing.T) {
	t.Parallel()

	// 1. SetContentFilter / SetLeaveOutFrightening / WithCatalog
	var nilSys *System
	nilSys.SetContentFilter("classroom")
	nilSys.SetLeaveOutFrightening(true)

	sys := New().WithCatalog(
		[]modern.CareerDef{{ID: "z_role"}, {ID: "a_role"}},
		[]modern.FacultyDef{{ID: "z_fac"}, {ID: "a_fac"}},
	)
	sys.SetContentFilter("classroom")
	if sys.contentFilter != "classroom" {
		t.Fatalf("expected classroom content filter, got %q", sys.contentFilter)
	}
	sys.SetContentFilter("unknown")
	if sys.contentFilter != "standard" {
		t.Fatalf("expected standard fallback filter, got %q", sys.contentFilter)
	}
	sys.SetLeaveOutFrightening(true)
	if !sys.leaveOutFrightening {
		t.Fatal("expected leaveOutFrightening true")
	}

	// 2. onRedenominate covering items, stipends, pending/active student loans, trust funds, lease deposit.
	ws, reg, ctryID, cityID, _, hhPoolID := v450HHWorld(t, 410, "USA", "usd")
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(ctryID), reg, modern.CompCountry)
	city, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cityID), reg, modern.CompCity)

	if err := sys.onRedenominate(ctx, kernel.Event{Payload: "wrong"}); err != nil {
		t.Fatalf("bad payload should be nil: %v", err)
	}
	if err := sys.onRedenominate(ctx, kernel.Event{Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1}}); err != nil {
		t.Fatalf("factor<=1 should be nil: %v", err)
	}

	itemUSD := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(itemUSD, reg, modern.CompItem, modern.ItemComponent{DefID: "car", Currency: "usd", PurchasePrice: 100_000, UpkeepMonthly: 10_000})
	itemEUR := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(itemEUR, reg, modern.CompItem, modern.ItemComponent{DefID: "watch", Currency: "eur", PurchasePrice: 50_000, UpkeepMonthly: 5_000})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 80, statStress: 30, statEducation: 65, statReputation: 50, statCreditScore: 700},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:               25,
		ResidenceCountryID:     ctryID,
		ResidenceCityID:        cityID,
		EnrolledStipendMonthly: 100_000,
		LeaseDepositHeld:       200_000,
		PendingStudentLoans: []modern.DeferredStudentLoan{
			{Currency: "usd", Principal: 1_000_000, RepaymentThresholdLocal: 500_000},
			{Currency: "eur", Principal: 500_000},
		},
		ActiveICLLoans: []modern.ActiveICLLoan{
			{Currency: "usd", RemainingPrincipal: 800_000, RepaymentThresholdLocal: 400_000},
			{Currency: "eur", RemainingPrincipal: 300_000},
		},
		TrustFunds: []modern.TrustFundAccount{
			{Currency: "usd", InitialPrincipal: 1_000_000},
			{Currency: "eur", InitialPrincipal: 200_000},
		},
	})
	if err := sys.onRedenominate(ctx, kernel.Event{Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 10}}); err != nil {
		t.Fatalf("onRedenominate failed: %v", err)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcAfter.EnrolledStipendMonthly != 10_000 || pcAfter.LeaseDepositHeld != 20_000 ||
		pcAfter.PendingStudentLoans[0].Principal != 100_000 || pcAfter.PendingStudentLoans[0].RepaymentThresholdLocal != 50_000 ||
		pcAfter.ActiveICLLoans[0].RemainingPrincipal != 80_000 || pcAfter.ActiveICLLoans[0].RepaymentThresholdLocal != 40_000 ||
		pcAfter.TrustFunds[0].InitialPrincipal != 100_000 {
		t.Fatalf("expected all USD person amounts divided by 10, got %+v", pcAfter)
	}
	icUSD, _, _ := kernel.GetComponent[modern.ItemComponent](itemUSD, reg, modern.CompItem)
	if icUSD.PurchasePrice != 10_000 || icUSD.UpkeepMonthly != 1_000 {
		t.Fatalf("expected USD item redenominated by 10, got %+v", icUSD)
	}

	// 3. InspectStressContext / InspectStressContextWithRituals (nil guard + comprehensive adult & youth BW/stress matrix)
	if empty := InspectStressContext(nil, nil, nil, nil, nil, nil, city, cc, true); empty.BandwidthUsed != 0 {
		t.Fatalf("expected zero StressInspectionContext for nil inputs, got %+v", empty)
	}

	// Build rich property & business portfolio on actor to hit all computeStressContext branches.
	propSpecs := []modern.PropertyComponent{
		{CityID: cityID, UseMode: modern.PropUseVacation, ManagedByAgency: true},
		{CityID: cityID, UseMode: modern.PropUseVacation, PropertyTier: modern.TierLuxuryVilla},
		{CityID: cityID, UseMode: modern.PropUseRenovating},
		{CityID: cityID, UseMode: modern.PropUsePrimary, IsPrimary: true},
		{CityID: cityID, UseMode: modern.PropUseRental, PropertyClass: modern.PropClassOffice, VacantMonths: 2},
		{CityID: cityID, UseMode: modern.PropUseRental, PropertyClass: modern.PropClassMultifamily},
		{CityID: cityID, UseMode: modern.PropUseRental, PropertyClass: modern.PropClassLandAgri},
		{CityID: cityID, UseMode: modern.PropUseRental, PropertyClass: modern.PropClassResidential},
	}
	for _, ps := range propSpecs {
		pe := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
		_ = kernel.SetComponent(pe, reg, modern.CompProperty, ps)
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: pe.ID, Kind: kernel.RelOwns})
	}
	// Firms: GM-managed + self-managed with cofounder, distress, rival reaction, debt.
	cof := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	firmGM := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firmGM, reg, modern.CompFirm, modern.FirmComponent{PlayerOwned: true, HasGM: true})
	firmSelf := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firmSelf, reg, modern.CompFirm, modern.FirmComponent{
		PlayerOwned: true, Headcount: 0, DistressStreak: 2, RivalReaction: "price_war", RivalReactionUntil: 50,
		DebtPrincipal: 100_000, CapTable: []modern.EquityHolder{{HolderID: cof.ID, Role: modern.EquityRoleCofounder, EquityBps: 2000, Active: true}},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: firmGM.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: firmSelf.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: itemUSD.ID, Kind: kernel.RelOwns})

	// App matches > 3, pinned opps > 2, non-custodial child, LDR spouse.
	for i := 0; i < 4; i++ {
		m := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: m.ID, Kind: kernel.RelAppMatch})
	}
	ws.Opportunities = []kernel.Opportunity{
		{ID: "o1", Pinned: true}, {ID: "o2", Pinned: true}, {ID: "o3", Pinned: true},
	}
	ncKid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(ncKid, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 9})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: ncKid.ID, Kind: kernel.RelChild, Tags: []string{modern.TagCustodyPrimaryOther}})

	otherCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	ldrSpouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(ldrSpouse, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCityID: otherCity.ID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: ldrSpouse.ID, Kind: kernel.RelSpouse, Strength: 75})

	// Adult components: Career (onsite + job search), Health (therapy, MH, pets, injury, inpatient rehab, elder autonomy, routine habits),
	// Creative, Hobbies, Social (dating profile), Syndicate, CivicOffice, Angel/LP, CivilCases, Sports/Idol/Symphony/Prototypes.
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: firmGM.ID, RemoteTier: modern.RemoteOnsite, MonthlySalary: 500_000, Currency: "usd"})
	hcAdult := modern.HealthComponent{
		TherapyActive:  true,
		RehabInpatient: true,
		RehabUntilTick: 20,
		Injury:         &modern.InjuryCondition{BandwidthPen: 6},
		Chronics:       []modern.ChronicCondition{{Kind: modern.MHKindDepression, Stage: "severe"}},
		Pets:           []modern.PetRecord{{Species: "dog"}},
		ElderAutonomy:  &modern.ElderAutonomyState{MobilityTier: modern.MobilityAssisted},
		RoutineHabits:  &modern.RoutineHealthHabits{SleepQuality: 90, DietQuality: 90},
	}
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, hcAdult)
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyGardening, Skill: 40, Active: true}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompCreative, modern.CreativeStudioComponent{
		ActiveProject: &modern.CreativeProject{Medium: modern.CreativeMediumFilm},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		DatingProfile: modern.DatingProfileConfig{Active: true},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, modern.SyndicateProfileComponent{Rank: 2, BossTrust: 60})

	pcAdult := modern.PersonComponent{
		AgeYears: 35, BandwidthCap: 100, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		LifestyleTier: modern.LifestyleUltra, HousingMode: modern.HousingRent,
		JobSearchActive: true, NomadBurnoutActive: true, ExamRetakeMonthsLeft: 3,
		ActiveSideHustle: modern.SideHustleGigDelivery,
		EnrolledDegrees:  []modern.EnrolledDegree{{Tier: modern.DegreeBachelors, MajorID: "computer_science", MinorMajorID: "economics", MonthsLeft: 24}},
		Military:         &modern.MilitaryCareerState{AcademyActive: true},
		Conscription:     modern.ConscriptionState{Status: modern.ConscriptionStatusActive, WeekendOnlyActive: true, MonthsLeft: 4},
		Prototypes:       []modern.PrototypeProject{{ID: "p1", Stage: "prototyping", MonthsDone: 1, MonthsTotal: 6}},
		SportsProfile:    &modern.SportsCareerState{Active: true, DisciplineID: "tennis"},
		IdolCareer:       &modern.IdolCareerState{Active: true, Stage: "group_active"},
		Symphony:         &modern.SymphonyCareerState{Active: true, OrchestraTier: modern.SymphonyTierWorld},
		CivicOffice:      &modern.CivicOfficeState{Track: "electoral", Rung: 2, CountryID: ctryID},
		AngelInvestments: []modern.AngelInvestment{
			{Status: modern.PrivateWealthStatusActive},
			{Status: modern.PrivateWealthStatusActive},
			{Status: modern.PrivateWealthStatusActive},
			{Status: modern.PrivateWealthStatusActive},
			{Status: modern.PrivateWealthStatusActive},
		},
		ActiveCivilCases: []modern.CivilLawsuit{{CaseID: "c1"}, {CaseID: "c2"}, {CaseID: "c3"}},
		Rituals:          []string{"journal"},
	}
	rituals := []modern.RitualDef{{ID: "journal", BandwidthCost: 3, StressAtten: 0.03}}
	ws.Clock.Tick = 5
	for _, fm := range []kernel.FocusMode{kernel.FocusGrindCareer, kernel.FocusUpskill, kernel.FocusNetwork, kernel.FocusScoutDeals, kernel.FocusRecover} {
		ws.Focus = fm
		insp := InspectStressContextWithRituals(ws, reg, nil, rituals, actor, &pcAdult, &hcAdult, city, cc, true)
		if insp.BandwidthUsed <= 0 || !insp.HasPrimary || len(insp.NonCustodialAgesMo) != 1 {
			t.Fatalf("unexpected stress inspection for focus %s: %+v", fm, insp)
		}
	}
	// Also test RoutineAlloc + other lifestyle tiers + unemployed JobSearch + youth computeStressContext branches.
	alloc := [6]uint8{10, 8, 8, 6, 4, 4}
	pcAdult.RoutineAlloc = &alloc
	for _, lt := range []string{modern.LifestyleFrugal, modern.LifestyleComfortable, modern.LifestyleLuxury, modern.LifestyleModest} {
		pcAdult.LifestyleTier = lt
		_ = InspectStressContext(ws, reg, nil, actor, &pcAdult, &hcAdult, city, cc, true)
	}
	// Youth stress context (Age 15 with NomadBurnout, ActiveLanguageCourse, Weekend Conscription, FocusGrindCareer, SideHustle).
	youth := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statHealth: 90, statStress: 20}})
	ws.ActiveActorID = youth.ID
	ws.Focus = kernel.FocusGrindCareer
	_ = kernel.SetComponent(youth, reg, modern.CompSocial, modern.SocialProfileComponent{
		Apprenticeship: &modern.ApprenticeshipState{MonthsRemaining: 6, BandwidthCost: 4},
	})
	pcYouth := modern.PersonComponent{
		AgeYears: 15, SchoolStatus: modern.SchoolStatusEnrolled, NomadBurnoutActive: true,
		ActiveSideHustle:      modern.SideHustleTeenPartTime,
		ActiveLanguageCourses: []string{"fra"},
		Conscription:          modern.ConscriptionState{Status: modern.ConscriptionStatusActive, WeekendOnlyActive: true, MonthsLeft: 2},
	}
	yInsp := InspectStressContext(ws, reg, nil, youth, &pcYouth, nil, city, cc, true)
	if yInsp.BWBreakdown.YouthBaseBW != 25 || yInsp.BWBreakdown.FocusBW != 8 {
		t.Fatalf("expected youth base BW=25 and focus BW=8, got %+v", yInsp.BWBreakdown)
	}
	_ = hhPoolID
}

func TestV450LivingCostUpkeepBankruptcyPensionsAndLoans(t *testing.T) {
	t.Parallel()

	ws, reg, ctryID, cityID, _, hhPoolID := v450HHWorld(t, 411, "SGP", "sgd")
	sys := New()
	cat := v450TestCatalog{items: map[string]kernel.ItemDef{
		"tax_legal_retainer": {
			ID: "tax_legal_retainer", NameKey: "modern.item.tax_retainer", UpkeepPerMonth: 50_000,
			GrantedModifiers: []kernel.ItemModDef{
				{Stat: statStress, Op: kernel.ModAdd, Value: -5.0}, // skipped on restore
				{Stat: statReputation, Op: kernel.ModAdd, Value: 3.0},
			},
		},
		"free_sub": {ID: "free_sub", NameKey: "modern.item.free_sub"},
	}}
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg, Catalog: cat}
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(ctryID), reg, modern.CompCountry)
	cc.HousingOverburdenRate = 0.40
	cc.PovertyHeadcountRate = 0.35
	cc.StrikeDaysPer1K = 500.0
	modern.HydrateCountryPension(&cc)
	_ = kernel.SetComponent(ws.Entities.Get(ctryID), reg, modern.CompCountry, cc)
	city, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cityID), reg, modern.CompCity)
	city.RentIndex = 1.2
	city.CostOfLivingMult = 1.15
	_ = kernel.SetComponent(ws.Entities.Get(cityID), reg, modern.CompCity, city)

	// 1. Living cost helpers across all branches & floors.
	if r, l, tot := EstimateMonthlyLivingCost(ws, city, cc, modern.PersonComponent{AgeYears: 12}, false); r != 0 || l != 0 || tot != 0 {
		t.Fatal("minor living cost must be zero")
	}
	if r, l, tot := EstimateMonthlyLivingCost(ws, city, cc, modern.PersonComponent{AgeYears: 25, HousingMode: modern.HousingEmergency}, false); r != 0 || l <= 0 || tot != l {
		t.Fatalf("emergency housing should have 0 rent and positive subsistence living, got %d %d %d", r, l, tot)
	}
	pcAltHome := modern.PersonComponent{
		AgeYears: 28, HousingMode: modern.HousingCamperVan, LifestyleTier: modern.LifestyleModest,
		Homestead: &modern.HomesteadState{Kind: modern.HomesteadPermaculture, SoilHealth: 85, TendedThisSeason: true},
	}
	_, lAlt, _ := EstimateMonthlyLivingCost(ws, city, cc, pcAltHome, false)
	if lAlt <= 0 {
		t.Fatal("expected positive living cost for camper van + homestead")
	}
	pcRentNomad := modern.PersonComponent{
		AgeYears: 28, HousingMode: modern.HousingRent, LifestyleTier: modern.LifestyleComfortable,
		CommuteZone: modern.ZoneDowntown, CommuteMode: modern.CommuteCar,
		NomadBurnoutActive: true,
	}
	rNomad, _, _ := EstimateMonthlyLivingCost(ws, city, cc, pcRentNomad, false)
	if rNomad <= 0 {
		t.Fatal("expected positive rent for downtown short-stay nomad")
	}
	// Empty HousingMode fallback across all lifestyle tiers + ownsPrimary + nomad.
	for _, lt := range []string{modern.LifestyleFrugal, modern.LifestyleComfortable, modern.LifestyleLuxury, modern.LifestyleUltra, modern.LifestyleModest} {
		_, _, _ = EstimateMonthlyLivingCost(ws, city, cc, modern.PersonComponent{AgeYears: 25, LifestyleTier: lt}, false)
	}
	_, _, _ = EstimateMonthlyLivingCost(ws, city, cc, modern.PersonComponent{AgeYears: 25, LifestyleTier: modern.LifestyleModest}, true)
	_, _, _ = EstimateMonthlyLivingCost(ws, city, cc, modern.PersonComponent{AgeYears: 25, LifestyleTier: modern.LifestyleModest, NomadBurnoutActive: true}, false)
	// Tiny city wage hits <50 floor clamp.
	tinyCity := city
	tinyCity.MedianFormalWage = 10
	rFloor, lFloor, _ := EstimateMonthlyLivingCost(ws, tinyCity, cc, modern.PersonComponent{AgeYears: 25}, false)
	if rFloor != 50 || lFloor != 50 {
		t.Fatalf("expected 50 floor clamp, got rent=%d living=%d", rFloor, lFloor)
	}
	// EstimateMonthlyLivingCostWithItems + ApplyGardeningLivingDiscount + EstimateMonthlyLivingCostWithHousehold
	aggFull := modern.ItemAggregateEffects{FoodLivingDiscount: 0.20, UtilLivingDiscount: 0.20, HasEVDrivetrain: true, HasVehicle: true}
	if _, _, tot := EstimateMonthlyLivingCostWithItems(ws, city, cc, modern.PersonComponent{AgeYears: 14}, false, aggFull); tot != 0 {
		t.Fatal("minor with items must be 0")
	}
	_, lEm, _ := EstimateMonthlyLivingCostWithItems(ws, city, cc, modern.PersonComponent{AgeYears: 25, HousingMode: modern.HousingEmergency}, false, aggFull)
	if lEm <= 0 {
		t.Fatal("expected positive emergency living with items")
	}
	_, _, totOwn := EstimateMonthlyLivingCostWithItems(ws, city, cc, modern.PersonComponent{AgeYears: 25, LifestyleTier: modern.LifestyleModest}, true, aggFull)
	_, _, totRent := EstimateMonthlyLivingCostWithItems(ws, city, cc, modern.PersonComponent{AgeYears: 25, LifestyleTier: modern.LifestyleModest}, false, aggFull)
	if totOwn <= 0 || totRent <= 0 {
		t.Fatal("expected positive living cost with item discounts")
	}
	if ApplyGardeningLivingDiscount(40, nil) != 40 {
		t.Fatal("expected <=50 living unchanged by gardening discount")
	}
	gardHob := &modern.HobbiesComponent{Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyGardening, Skill: 30, Active: true}}}
	if ApplyGardeningLivingDiscount(1000, gardHob) != 950 {
		t.Fatalf("expected 5%% gardening discount (950), got %d", ApplyGardeningLivingDiscount(1000, gardHob))
	}
	if ApplyGardeningLivingDiscount(51, gardHob) != 50 {
		t.Fatalf("expected gardening floor clamp at 50, got %d", ApplyGardeningLivingDiscount(51, gardHob))
	}
	if _, _, tot := EstimateMonthlyLivingCostWithHousehold(ws, city, cc, modern.PersonComponent{AgeYears: 14}, false, true, aggFull); tot != 0 {
		t.Fatal("minor with household must be 0")
	}
	_, _, _ = EstimateMonthlyLivingCostWithHousehold(ws, city, cc, modern.PersonComponent{AgeYears: 25, HousingMode: modern.HousingEmergency}, false, true, aggFull)
	rShared, _, _ := EstimateMonthlyLivingCostWithHousehold(ws, city, cc, modern.PersonComponent{AgeYears: 25, HousingMode: modern.HousingRent}, false, true, aggFull)
	if rShared <= 0 {
		t.Fatal("expected positive shared rent")
	}

	// 2. payMonthlyUpkeep: shocks, diet, commute, overburden/poverty stress, children, property_insured, sponsored relative, shortfall -> emergency housing + outreach rescue.
	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		Tags:      map[string]bool{"property_insured": true},
		BaseStats: map[kernel.StatID]float64{statHealth: 18, statStress: 30, statReputation: 50, statCreditScore: 700},
	})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, *gardHob)
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 1, MonthlySalary: 500_000, Currency: "sgd"})
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		RoutineHabits: &modern.RoutineHealthHabits{DietQuality: 92},
	})
	lease := ws.Contracts.Add(kernel.Contract{Kind: "rent", Active: true, Payer: actor.ID, Payee: hhPoolID, Resource: "sgd", Amount: 50_000})
	rel := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	pcPay := modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		HousingMode: modern.HousingRent, LifestyleTier: modern.LifestyleFrugal,
		CommuteMode: modern.CommuteCar, CommuteZone: modern.ZoneSuburb,
		PrimaryLeaseContractID: lease.ID,
		UpkeepShortfallStreak:  1,
		SponsoredRelatives:     []modern.SponsorshipRecord{{RelativeID: rel.ID, Status: modern.SponsorshipStatusArrived, SponsorshipUntilTick: 100}},
	}
	mr := modern.MacroRegimeComponent{
		ActiveShocks: []modern.ActiveMacroShock{
			{Kind: modern.ShockEnergy, StartTick: 0, EndTick: 50, AffectedCountries: []kernel.EntityID{ctryID}},
			{Kind: modern.ShockTradeWar, StartTick: 0, EndTick: 50, AffectedCountries: []kernel.EntityID{ctryID}},
		},
	}
	// First call with cash -> pays upkeep + sponsored relative support.
	_ = ws.Ledger.Transfer(1, hhPoolID, actor.ID, "sgd", 2_000_000, "seed", true)
	sys.payMonthlyUpkeep(ctx, actor, &pcPay, city, cc, mr, true, false, []int{60, 180}, []int{120}, aggFull, false, stressUpkeepPrecomp{})
	if ws.Ledger.Balance(rel.ID, "sgd") <= 0 {
		t.Fatal("expected arrived sponsored relative to receive affidavit support")
	}
	// Drain cash & remove lease so shortfall pushes frugal renter past eviction grace into emergency housing + outreach rescue interrupt.
	_ = ws.Ledger.Transfer(1, actor.ID, hhPoolID, "sgd", ws.Ledger.Balance(actor.ID, "sgd"), "drain", true)
	pcPay.PrimaryLeaseContractID = 0
	pcPay.UpkeepShortfallStreak = 5
	sys.payMonthlyUpkeep(ctx, actor, &pcPay, city, cc, mr, true, false, nil, nil, aggFull, false, stressUpkeepPrecomp{})
	if pcPay.HousingMode != modern.HousingEmergency {
		t.Fatalf("expected eviction into emergency housing, got %s", pcPay.HousingMode)
	}
	hasRescue := false
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == "emergency_outreach_rescue" {
			hasRescue = true
		}
	}
	if !hasRescue {
		t.Fatal("expected emergency_outreach_rescue interrupt when health <= 20 in emergency housing")
	}

	// 3. payMonthlyItemUpkeep: free subscription, grace period, 2nd missed month lapse clearing TaxRetainerActive, and recovery restoring GrantedModifiers.
	subFree := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(subFree, reg, modern.CompItem, modern.ItemComponent{DefID: "free_sub", Surface: string(kernel.SurfaceSubscription), SubscriptionActive: true, UpkeepMonthly: 0, Currency: "sgd"})
	subRet := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(subRet, reg, modern.CompItem, modern.ItemComponent{DefID: "tax_legal_retainer", Surface: string(kernel.SurfaceSubscription), SubscriptionActive: true, UpkeepMonthly: 50_000, Currency: "sgd"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: subFree.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: subRet.ID, Kind: kernel.RelOwns})
	pcPay.TaxRetainerActive = true
	// Month 1 broke -> grace chronicle + UpkeepLapsed=true.
	sys.payMonthlyItemUpkeep(ctx, actor, &pcPay, city, cc, false)
	icRet1, _, _ := kernel.GetComponent[modern.ItemComponent](subRet, reg, modern.CompItem)
	if !icRet1.UpkeepLapsed || icRet1.MissedUpkeepMonths != 1 {
		t.Fatalf("expected retainer lapsed month 1, got %+v", icRet1)
	}
	// Restore cash -> restores GrantedModifiers (rep modifier added, negative stress skipped).
	_ = ws.Ledger.Transfer(2, hhPoolID, actor.ID, "sgd", 1_000_000, "refill", true)
	sys.payMonthlyItemUpkeep(ctx, actor, &pcPay, city, cc, false)
	icRet2, _, _ := kernel.GetComponent[modern.ItemComponent](subRet, reg, modern.CompItem)
	if icRet2.UpkeepLapsed || icRet2.SubscribedMonths != 1 {
		t.Fatalf("expected retainer restored, got %+v", icRet2)
	}
	// Drain cash twice -> month 2 lapses permanently & clears TaxRetainerActive.
	_ = ws.Ledger.Transfer(3, actor.ID, hhPoolID, "sgd", ws.Ledger.Balance(actor.ID, "sgd"), "drain2", true)
	sys.payMonthlyItemUpkeep(ctx, actor, &pcPay, city, cc, false)
	sys.payMonthlyItemUpkeep(ctx, actor, &pcPay, city, cc, false)
	if pcPay.TaxRetainerActive || subRet.Alive {
		t.Fatal("expected tax_legal_retainer cancelled after 2 missed months")
	}

	// 4. tickPensionsAndRetirement: positive & negative live market returns + state pension (USA PAYG) + social floor + SGP mandatory provident annuity.
	usaEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	usaCC := modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0, GDPPerCapitaUSD: 70_000, TreasuryID: cc.TreasuryID, HouseholdPoolID: hhPoolID}
	modern.HydrateCountryPension(&usaCC)
	_ = kernel.SetComponent(usaEnt, reg, modern.CompCountry, usaCC)
	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "capital_markets_pool", Alive: true})
	_ = ws.Ledger.Transfer(3, hhPoolID, capPool.ID, "sgd", 50_000_000, "seed:cap", true)
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, reg, modern.CompMarket, modern.MarketComponent{AssetClass: modern.AssetClassIndexETF, PrevPrice: 100_000, Price: 105_000})
	pcRet := modern.PersonComponent{
		AgeYears: 66, Retired: true, RetiredAtAge: 65, PensionClaimAge: 65,
		ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		PensionContribMonthsByISO: map[string]int{"USA": 240},
		PensionAvgRealWageByISO:   map[string]kernel.Amount{"USA": 400_000},
		RetirementAccounts: []modern.RetirementAccount{
			{CountryISO3: "SGP", Currency: "sgd", Balance: 5_000_000, CostBasis: 2_000_000, UnlockAge: 65, YTDResetYear: -1},
		},
	}
	ws.Clock.Tick = 12
	sys.tickPensionsAndRetirement(ctx, actor, &pcRet, city, cc)
	if !pcRet.StatePensionStarted || pcRet.RetirementAccounts[0].CostBasis >= 2_000_000 {
		t.Fatalf("expected state pension started & SGP provident annuity drawn, started=%v acct=%+v", pcRet.StatePensionStarted, pcRet.RetirementAccounts[0])
	}
	// Negative market return triggers mtm loss transfer.
	_ = kernel.SetComponent(mkt, reg, modern.CompMarket, modern.MarketComponent{AssetClass: modern.AssetClassIndexETF, PrevPrice: 100_000, Price: 94_000})
	balBeforeLoss := pcRet.RetirementAccounts[0].Balance
	pcRet.Retired = false // isolate mtm loss without annuity draw
	sys.tickPensionsAndRetirement(ctx, actor, &pcRet, city, cc)
	if pcRet.RetirementAccounts[0].Balance >= balBeforeLoss {
		t.Fatalf("expected negative equity mtm loss to reduce retirement balance, before=%d after=%d", balBeforeLoss, pcRet.RetirementAccounts[0].Balance)
	}
	// FIRE early retiree (Age < PensionClaimAge) & legacy pension contract early returns.
	pcRet.Retired = true
	pcRet.AgeYears = 50
	sys.tickPensionsAndRetirement(ctx, actor, &pcRet, city, cc)
	pcRet.AgeYears = 68
	ws.Contracts.Add(kernel.Contract{Kind: "pension", Direction: kernel.DirectionInflow, Payee: actor.ID, Active: true})
	sys.tickPensionsAndRetirement(ctx, actor, &pcRet, city, cc)

	// 5. activatePendingStudentLoans + tickActiveICLLoans (same-tick skip, interest, partial/full payoff, write-off).
	pcLoan := modern.PersonComponent{
		PendingStudentLoans: []modern.DeferredStudentLoan{
			{DegreeTier: modern.DegreeBachelors, Currency: "sgd", Principal: 500_000, AnnualRate: 0.04, PayeeID: hhPoolID, TermMonths: 0},
			{DegreeTier: "", Currency: "sgd", Principal: 10_000, AnnualRate: 0.06, PayeeID: hhPoolID, IncomeContingent: true, RepaymentThresholdLocal: 120_000, RepaymentRate: 0.10, WriteOffMonths: 2},
			{DegreeTier: modern.DegreeMasters, Currency: "sgd", Principal: 200_000, PayeeID: hhPoolID}, // kept
		},
	}
	activatePendingStudentLoans(ctx, actor, &pcLoan, modern.DegreeBachelors)
	if len(pcLoan.PendingStudentLoans) != 1 || len(pcLoan.ActiveICLLoans) != 1 {
		t.Fatalf("expected 1 kept pending loan and 1 active ICL, got pending=%d icl=%d", len(pcLoan.PendingStudentLoans), len(pcLoan.ActiveICLLoans))
	}
	// Same tick -> skipped.
	sys.tickActiveICLLoans(ctx, actor, &pcLoan, cc)
	if pcLoan.ActiveICLLoans[0].MonthsElapsed != 0 {
		t.Fatal("ICL activated on same tick should be skipped")
	}
	// Next tick with cash & high salary -> pays off 10k ICL in 1 tick!
	ws.Clock.Tick = 13
	_ = ws.Ledger.Transfer(13, hhPoolID, actor.ID, "sgd", 500_000, "pay_icl", true)
	sys.tickActiveICLLoans(ctx, actor, &pcLoan, cc)
	if len(pcLoan.ActiveICLLoans) != 0 {
		t.Fatalf("expected 10k ICL fully paid off, remaining=%+v", pcLoan.ActiveICLLoans)
	}
	// Write-off path when unemployed & WriteOffMonthsLeft == 1.
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{})
	pcLoan.ActiveICLLoans = []modern.ActiveICLLoan{
		{RemainingPrincipal: 100_000, Currency: "sgd", AnnualRate: 0.03, PayeeID: hhPoolID, RepaymentThresholdLocal: 240_000, RepaymentRate: 0.09, HasWriteOff: true, WriteOffMonthsLeft: 1, ActivatedTick: 1},
	}
	sys.tickActiveICLLoans(ctx, actor, &pcLoan, cc)
	if len(pcLoan.ActiveICLLoans) != 0 {
		t.Fatalf("expected ICL written off at 0 months left, remaining=%+v", pcLoan.ActiveICLLoans)
	}
}

func TestV450SchoolingExamsTraitsAndLifecycleTick(t *testing.T) {
	t.Parallel()

	ws, reg, ctryID, cityID, _, hhPoolID := v450HHWorld(t, 412, "USA", "usd")
	sys := New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(ctryID), reg, modern.CompCountry)
	cc.PrimaryEnrollRate = 0.0001
	cc.SecondaryEnrollRate = 0.0001
	cc.UpperSecCompletionRate = 0.0001
	_ = kernel.SetComponent(ws.Entities.Get(ctryID), reg, modern.CompCountry, cc)
	city, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cityID), reg, modern.CompCity)

	// Parent with education_pedagogy faculty.
	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statHealth: 80, statStress: 20}})
	_ = kernel.SetComponent(parent, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 76, BirthTick: -76 * 12, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		EarnedDegrees: []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "education_pedagogy"}},
	})
	ws.ActiveActorID = parent.ID

	// Child of active actor for isChildOfActiveActor, aptitude probe, schooling modifiers, and uni dropout chronicle.
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statHealth: 85, statStress: 80, statEducation: 20}})
	ws.Graph.Add(kernel.Relation{From: parent.ID, To: child.ID, Kind: kernel.RelChild})
	if !isChildOfActiveActor(ws, child.ID) {
		t.Fatal("expected child to be recognized by isChildOfActiveActor")
	}
	if !parentHasFaculty(ws, reg, child.ID, "education_pedagogy") {
		t.Fatal("expected parentHasFaculty to return true for education_pedagogy")
	}
	if parentHasFaculty(nil, nil, child.ID, "education_pedagogy") {
		t.Fatal("nil world should return false for parentHasFaculty")
	}

	// Run Tick on tick 6 with child having extracurriculars, night school, teen hustle, truancy, futoko, transfer transition, bilingual immersion, and double degree hitting dropout review.
	_ = kernel.SetComponent(child, reg, modern.CompHealth, modern.HealthComponent{YouthConduct: modern.YouthConductState{TruancyScore: 45}})
	_ = kernel.SetComponent(child, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 1, MonthlySalary: 500_000, Currency: "usd"})
	_ = kernel.SetComponent(child, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 14, BirthTick: 0, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		SchoolStatus: modern.SchoolStatusNightSchool, ActiveSideHustle: modern.SideHustleTeenPartTime,
		FutokoActive: true, SchoolTransitionMonths: 2,
		HeritageLangIDs: []string{"spa"}, HeritageLangPlan: modern.HeritagePlanBilingualImmersion,
		ChildDev: &modern.ChildDevState{Extracurriculars: []string{modern.ExtraYouthSports}},
		EnrolledDegrees: []modern.EnrolledDegree{
			{Tier: modern.DegreeBachelors, MajorID: "computer_science", MonthsLeft: 13, TotalMonths: 48, StudyMode: modern.StudyModePartTimeEvening},
			{Tier: modern.DegreeVocational, MajorID: "economics", MonthsLeft: 13, TotalMonths: 24},
		},
	})
	// Adult completing night school at edu >= 38.
	adultNS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statHealth: 80, statStress: 20, statEducation: 38}})
	_ = kernel.SetComponent(adultNS, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 22, ResidenceCountryID: ctryID, ResidenceCityID: cityID, SchoolStatus: modern.SchoolStatusNightSchool,
	})
	ws.Clock.Tick = 6
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick failed: %v", err)
	}
	pcNS, _, _ := kernel.GetComponent[modern.PersonComponent](adultNS, reg, modern.CompPerson)
	if !pcNS.SecondaryCompleted || pcNS.SchoolStatus != modern.SchoolStatusCompleted {
		t.Fatalf("expected adult night school completed at edu>=38, got %+v", pcNS)
	}

	// Default secondary tracks across all 5 branches.
	if defaultSecondaryTrack(modern.InnateAttributes{Physique: 16}, nil) != modern.TrackAthletics ||
		defaultSecondaryTrack(modern.InnateAttributes{Intellect: 15, Physique: 10}, nil) != modern.TrackSTEM ||
		defaultSecondaryTrack(modern.InnateAttributes{Charisma: 15, Intellect: 10, Physique: 10}, nil) != modern.TrackEconomics ||
		defaultSecondaryTrack(modern.InnateAttributes{Intellect: 7, Physique: 10, Charisma: 10}, nil) != modern.TrackTrades ||
		defaultSecondaryTrack(modern.InnateAttributes{Intellect: 10, Physique: 10, Charisma: 10}, nil) != modern.TrackHumanities {
		t.Fatal("unexpected defaultSecondaryTrack classification")
	}

	// recordSchoolExam: honors, passed, struggled (with stress >= 75).
	exEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statEducation: 50, statStress: 80, statReputation: 50}})
	pcEx := modern.PersonComponent{Innate: modern.InnateAttributes{Intellect: 10}}
	recordSchoolExam(ctx, exEnt, &pcEx, "graduation", 60.0) // 50 - 10 = 40 < 50 -> struggled
	if exEnt.BaseStats[statStress] <= 80 {
		t.Fatal("expected struggled exam to increase stress")
	}
	exEnt.BaseStats[statStress] = 20
	exEnt.BaseStats[statEducation] = 75
	recordSchoolExam(ctx, exEnt, &pcEx, "graduation", 60.0) // honors
	exEnt.BaseStats[statEducation] = 55
	recordSchoolExam(ctx, exEnt, &pcEx, "mid_school", 60.0) // passed

	// updateEarnedTraits covering market qty_millis/qty, deposit, bond, firm, non-primary property, permanent trait preservation.
	updateEarnedTraits(ctx, nil, nil)
	invEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statHealth: 85, statStress: 15, statEducation: 80, statReputation: 70}})
	ws.ActiveActorID = invEnt.ID
	mktEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	depEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(depEnt, reg, modern.CompDeposit, modern.DepositComponent{Principal: 100_000})
	bondEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bondEnt, reg, modern.CompBond, modern.BondHoldingComponent{Principal: 100_000})
	propRent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(propRent, reg, modern.CompProperty, modern.PropertyComponent{IsPrimary: false})

	ws.Graph.Add(kernel.Relation{From: invEnt.ID, To: mktEnt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty": 2}})
	pcTr := modern.PersonComponent{AgeYears: 30, EarnedTraits: []string{modern.EarnedResilient}}
	updateEarnedTraits(ctx, invEnt, &pcTr)
	// Also test deposit, bond, and non-primary property discovery individually.
	for _, target := range []kernel.EntityID{depEnt.ID, bondEnt.ID, propRent.ID} {
		e2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statHealth: 80, statStress: 20, statEducation: 70}})
		ws.Graph.Add(kernel.Relation{From: e2.ID, To: target, Kind: kernel.RelOwns})
		pc2 := modern.PersonComponent{AgeYears: 30}
		updateEarnedTraits(ctx, e2, &pc2)
	}

	// elderlyLivingParentID + hasPendingHouseholdStorylet + expireTermLifeIfAgedOut + applyAgingAndMortality edge transitions (age 6 missed, age 12 missed, age 18 failed upper sec).
	if elderlyLivingParentID(nil, nil, invEnt.ID) != 0 || hasPendingHouseholdStorylet(nil, "") {
		t.Fatal("nil guards failed")
	}
	ws.Graph.Add(kernel.Relation{From: invEnt.ID, To: parent.ID, Kind: kernel.RelParent})
	if elderlyLivingParentID(ws, reg, invEnt.ID) != parent.ID {
		t.Fatal("expected elderlyLivingParentID to find age-76 parent")
	}
	expireTermLifeIfAgedOut(ctx, nil, nil)

	// Force missed primary (age 5->6), missed secondary (age 11->12), and failed upper secondary (age 17->18) on active actor and child.
	for _, ageStart := range []struct {
		prev int
		tick kernel.Tick
	}{{5, 6 * 12}, {11, 12 * 12}, {17, 18 * 12}} {
		ws.Clock.Tick = ageStart.tick
		pcAge := modern.PersonComponent{
			AgeYears: ageStart.prev, BirthTick: 0, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
			PrimaryEnrolled: true, SecondaryEnrolled: true, SchoolStatus: modern.SchoolStatusEnrolled,
		}
		ws.ActiveActorID = invEnt.ID
		sys.applyAgingAndMortality(ctx, invEnt, &pcAge, city, cc, true)
		// Also as child of active actor for age 6 missed primary child chronicle.
		if ageStart.prev == 5 {
			ws.ActiveActorID = parent.ID
			pcCh := modern.PersonComponent{AgeYears: 5, BirthTick: 0, ResidenceCountryID: ctryID, ResidenceCityID: cityID}
			sys.applyAgingAndMortality(ctx, child, &pcCh, city, cc, true)
		}
	}
	_ = hhPoolID
}
