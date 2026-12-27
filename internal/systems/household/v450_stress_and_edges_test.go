package household

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450StressStrainDeathCustodyEstateAndRelief(t *testing.T) {
	t.Parallel()

	ws, reg, ctryID, cityID, _, hhPoolID := v450HHWorld(t, 420, "USA", "usd")
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(ctryID), reg, modern.CompCountry)
	cc.InheritanceTaxRate = 0.20
	_ = kernel.SetComponent(ws.Entities.Get(ctryID), reg, modern.CompCountry, cc)
	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "capital_markets_pool", Alive: true})
	_ = ws.Ledger.Transfer(0, hhPoolID, capPool.ID, "usd", 100_000_000, "seed:cap", true)

	// 1. HandleContractPaidOff & HandleReliefShock guards + real relief application.
	if err := HandleContractPaidOff(ctx, kernel.Event{Payload: "bad"}); err != nil {
		t.Fatalf("bad contract payload: %v", err)
	}
	if err := HandleContractPaidOff(ctx, kernel.Event{Payload: modern.ContractPaidOffPayload{PayerID: 99999}}); err != nil {
		t.Fatalf("missing payer: %v", err)
	}
	if err := HandleReliefShock(ctx, kernel.Event{Payload: "bad"}); err != nil {
		t.Fatalf("bad relief payload: %v", err)
	}
	if err := HandleReliefShock(ctx, kernel.Event{Payload: modern.ReliefShockPayload{PersonID: 99999}}); err != nil {
		t.Fatalf("missing relief person: %v", err)
	}

	minorActor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statHealth: 85, statStress: 60}})
	ws.ActiveActorID = minorActor.ID
	_ = kernel.SetComponent(minorActor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 14, BirthTick: 0, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
	})
	_ = HandleContractPaidOff(ctx, kernel.Event{Payload: modern.ContractPaidOffPayload{PayerID: minorActor.ID, Kind: "mortgage"}})
	_ = HandleReliefShock(ctx, kernel.Event{Payload: modern.ReliefShockPayload{PersonID: minorActor.ID, Key: "win", Shock: modern.ReliefShockTrustUnlocked()}})

	// 2. handleCoParentDeathCustodyTransfer: nil guards + shared child custody flip + child_support contract cancellation.
	handleCoParentDeathCustodyTransfer(ctx, nil, 0)
	coParent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	sharedKid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(sharedKid, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 8})
	adultKid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(adultKid, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 20})
	ws.Graph.Add(kernel.Relation{From: minorActor.ID, To: sharedKid.ID, Kind: kernel.RelChild, Tags: []string{modern.TagCustodyPrimaryOther}})
	ws.Graph.Add(kernel.Relation{From: coParent.ID, To: sharedKid.ID, Kind: kernel.RelChild})
	ws.Graph.Add(kernel.Relation{From: minorActor.ID, To: adultKid.ID, Kind: kernel.RelChild})
	csContract := ws.Contracts.Add(kernel.Contract{Kind: "child_support", Direction: kernel.DirectionOutflow, Payer: coParent.ID, Payee: minorActor.ID, Active: true})
	handleCoParentDeathCustodyTransfer(ctx, minorActor, coParent.ID)
	if csContract.Active {
		t.Fatal("expected child_support contract deactivated on co-parent death")
	}
	foundPrimary := false
	for _, e := range ws.Graph.Outgoing(minorActor.ID, kernel.RelChild) {
		if e.To == sharedKid.ID && modern.RelationCustody(e) == modern.CustodyPrimaryActor {
			foundPrimary = true
		}
	}
	if !foundPrimary {
		t.Fatal("expected sole custody transferred to surviving parent")
	}

	// 3. handleLastSurvivingParentEstate: creditor loan payoff, inheritance tax + probate fee, sibling split, minor trust escrow, and kin guardian assignment.
	handleLastSurvivingParentEstate(ctx, nil, nil, 0)
	lastParent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	_ = kernel.SetComponent(lastParent, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 52, ResidenceCountryID: ctryID, TaxResidencyCountryID: ctryID, ResidenceCityID: cityID,
	})
	_ = ws.Ledger.Transfer(1, hhPoolID, lastParent.ID, "usd", 50_000_000, "estate:cash", true)
	loanC := ws.Contracts.Add(kernel.Contract{Kind: "personal_loan", Direction: kernel.DirectionOutflow, Payer: lastParent.ID, Payee: hhPoolID, Active: true, ArrearsAmount: 50_000})
	loanEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(loanEnt, reg, modern.CompLoan, modern.LoanComponent{
		RemainingPrincipal: 1_000_000, Currency: "usd", LenderID: hhPoolID, ContractID: loanC.ID,
	})
	ws.Graph.Add(kernel.Relation{From: lastParent.ID, To: loanEnt.ID, Kind: kernel.RelOwes})

	// Living adult sibling + aunt/uncle kin guardian fallback.
	sib := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(sib, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 24})
	ws.Graph.Add(kernel.Relation{From: lastParent.ID, To: sib.ID, Kind: kernel.RelChild})
	ws.Graph.Add(kernel.Relation{From: lastParent.ID, To: minorActor.ID, Kind: kernel.RelChild})
	ws.Graph.Add(kernel.Relation{From: minorActor.ID, To: lastParent.ID, Kind: kernel.RelParent})
	ws.Graph.Add(kernel.Relation{From: minorActor.ID, To: sib.ID, Kind: kernel.RelSibling})

	// Trigger via HandlePersonDied event so full bereavement + estate path runs end-to-end.
	if err := HandlePersonDied(ctx, kernel.Event{Payload: "bad"}); err != nil {
		t.Fatalf("bad death payload: %v", err)
	}
	if err := HandlePersonDied(ctx, kernel.Event{Payload: modern.PersonDiedPayload{PersonID: lastParent.ID}}); err != nil {
		t.Fatalf("HandlePersonDied failed: %v", err)
	}
	pcMinor, _, _ := kernel.GetComponent[modern.PersonComponent](minorActor, reg, modern.CompPerson)
	if len(pcMinor.TrustFunds) == 0 || pcMinor.TrustFunds[0].Kind != modern.TrustKindMinorGuardianship {
		t.Fatalf("expected minor inheritance placed into TrustKindMinorGuardianship, got %+v", pcMinor.TrustFunds)
	}
	if loanEnt.Alive || loanC.Active {
		t.Fatal("expected deceased parent loan settled & deactivated during estate settlement")
	}
	if ws.Ledger.Balance(sib.ID, "usd") <= 0 {
		t.Fatal("expected living sibling to inherit equal estate share")
	}
	if len(ws.Graph.Incoming(minorActor.ID, kernel.RelGuardian)) == 0 {
		t.Fatal("expected adult sibling assigned as minor's guardian")
	}
}

func TestV450TaxVisibilityExpandedArrearsAndUniCrossroads(t *testing.T) {
	t.Parallel()

	ws, reg, ctryID, cityID, _, hhPoolID := v450HHWorld(t, 421, "USA", "usd")
	sys := New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(ctryID), reg, modern.CompCountry)
	city, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cityID), reg, modern.CompCity)

	// 1. tax_visibility.go: all AnnualAuditHazardForTaxProfile brackets + CheckCapitalVisibilityV0102 paths.
	if AnnualAuditHazardForTaxProfile(0, 1_000_000, false, 0) <= 0 {
		t.Fatal("expected EITC bracket hazard > 0 with default RoL")
	}
	if AnnualAuditHazardForTaxProfile(0, 10_000_000, true, 80) <= AnnualAuditHazardForTaxProfile(0, 10_000_000, false, 80) {
		t.Fatal("expected self-employed hazard boost")
	}
	if AnnualAuditHazardForTaxProfile(0, 60_000_000, false, 80) <= 0 {
		t.Fatal("expected $500k-$1M bracket hazard > 0")
	}
	if AnnualAuditHazardForTaxProfile(200_000_000, 0, true, 30) <= AnnualAuditHazardForTaxProfile(200_000_000, 0, false, 30) {
		t.Fatal("expected HNW self-employed hazard boost")
	}
	// Correspondence audit (<$1M) with asset-rich cash-poor compliance bump.
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statHealth: 85, statStress: 20, statCreditScore: 700}})
	ws.ActiveActorID = actor.ID
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{CurrentValue: 50_000_000, Currency: "usd"})
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})
	pcTax := modern.PersonComponent{AgeYears: 32, ResidenceCountryID: ctryID, ResidenceCityID: cityID}
	audited := false
	for tick := kernel.Tick(1); tick <= 3000; tick++ {
		ws.Clock.Tick = tick
		ws.StoryletCooldowns = map[string]kernel.Tick{}
		CheckCapitalVisibilityV0102(ctx, actor, &pcTax, cc)
		if pcTax.AuditCount > 0 {
			audited = true
			break
		}
	}
	if !audited || pcTax.ComplianceRisk <= 0 {
		t.Fatalf("expected correspondence audit on cash-poor asset holder to bump ComplianceRisk, pc=%+v", pcTax)
	}
	// Retainer resolution with tax_legal_retainer item.
	_ = ws.Ledger.Transfer(1, hhPoolID, actor.ID, "usd", 2_000_000_000, "hnw:cash", true)
	pcTax.AuditCount = 0
	pcTax.TaxRetainerActive = true
	for tick := kernel.Tick(1); tick <= 500; tick++ {
		ws.Clock.Tick = tick
		ws.StoryletCooldowns = map[string]kernel.Tick{}
		CheckCapitalVisibilityV0102(ctx, actor, &pcTax, cc)
		if pcTax.AuditCount > 0 {
			break
		}
	}
	if pcTax.AuditCount == 0 {
		t.Fatal("expected HNW retained audit resolution")
	}

	// 2. expanded_v122.go: civil partner open, partner open, fling secret affair, acceptance bands 1/2/3/4, contraception regimes.
	cp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	fl := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: cp.ID, Kind: kernel.RelCivilPartner, Tags: []string{"rel_mode:" + modern.RelModeOpen}})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: fl.ID, Kind: kernel.RelFling, Tags: []string{"rel_mode:" + modern.RelModeAffairSecret}})
	pcExp := modern.PersonComponent{AgeYears: 30, Traits: []string{modern.TraitLoyal}, ContraceptionStance: modern.ContraceptionBarrierPill}
	if bw := sys.v122ExpandedRelationshipBW(ws, actor.ID, &pcExp); bw < 14 {
		t.Fatalf("expected affair + open fling BW >= 14, got %d", bw)
	}
	for _, tc := range []struct {
		iso    string
		minOff float64
	}{{"SAU", 6.9}, {"JPN", 6.8}, {"POL", 6.55}, {"SWE", 6.5}} {
		ccBand := cc
		ccBand.ISO3 = tc.iso
		off, hasAff := sys.v122ExpandedRelationshipStress(ws, &pcExp, actor.ID, &ccBand, true)
		if !hasAff || off < tc.minOff {
			t.Fatalf("expected loyal affair + open acceptance stress for %s >= %f, got %f", tc.iso, tc.minOff, off)
		}
		sys.applyActorV122ExpandedUpkeep(ctx, actor, pcExp, city, ccBand, 50_000_000)
	}

	// 3. arrears_v2231.go: nil guards, partial pay + accrual, credit hit, full repayment closing contract.
	if findHouseholdArrearsContract(nil, actor.ID) != nil {
		t.Fatal("nil world should return nil arrears contract")
	}
	if p, u := settleHouseholdUpkeepShortfall(ctx, actor, cc, 0, 1_000_000); p != 0 || u != 0 {
		t.Fatal("zero upkeep should return 0,0")
	}
	repayHouseholdArrears(ctx, nil, cc, 1_000_000)
	// Drain actor to 10_000 then shortfall 50_000 -> pays 10_000, accrues 40_000 arrears.
	_ = ws.Ledger.Transfer(10, actor.ID, hhPoolID, "usd", ws.Ledger.Balance(actor.ID, "usd")-10_000, "trim", true)
	paid, unpaid := settleHouseholdUpkeepShortfall(ctx, actor, cc, 50_000, 1_000_000)
	if paid != 10_000 || unpaid != 40_000 {
		t.Fatalf("expected paid=10000 unpaid=40000, got %d %d", paid, unpaid)
	}
	_ = ws.Ledger.Transfer(11, hhPoolID, actor.ID, "usd", 100_000, "repay_cash", true)
	repayHouseholdArrears(ctx, actor, cc, 1_000_000)
	if findHouseholdArrearsContract(ws, actor.ID) != nil {
		t.Fatal("expected household arrears contract closed after full repayment")
	}

	// 4. uni_crossroads.go: guard returns + adult & youth triggers.
	ws.Clock.Tick = 9
	ws.PendingInterrupts = nil
	ws.StoryletCooldowns = nil
	if CheckUniCrossroads(ctx, nil, &pcExp, city, cc) {
		t.Fatal("nil entity must return false")
	}
	if CheckUniCrossroads(ctx, actor, &modern.PersonComponent{AgeYears: 20, LegalStatus: modern.LegalStatusIncarcerated}, city, cc) {
		t.Fatal("incarcerated actor must return false")
	}
	if CheckUniCrossroads(ctx, actor, &modern.PersonComponent{AgeYears: 20, EnrolledDegree: modern.DegreeBachelors, DegreeMonthsLeft: 12}, city, cc) {
		t.Fatal("enrolled actor must return false")
	}
	if CheckUniCrossroads(ctx, actor, &modern.PersonComponent{AgeYears: 20, Degrees: []string{modern.DegreeBachelors}}, city, cc) {
		t.Fatal("bachelors holder must return false")
	}
	if CheckUniCrossroads(ctx, actor, &modern.PersonComponent{AgeYears: 20, SecondaryEnrolled: true}, city, cc) {
		t.Fatal("secondary enrolled youth must return false")
	}
	cc.TertiaryEnrollRate = 0.80
	pcAdultUni := modern.PersonComponent{AgeYears: 26, FamilyWealthClass: modern.FamilyClassAffluent}
	triggeredAdult := false
	for tick := kernel.Tick(9); tick <= 300; tick += 3 {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		ws.StoryletCooldowns = nil
		if CheckUniCrossroads(ctx, actor, &pcAdultUni, city, cc) {
			triggeredAdult = true
			break
		}
	}
	if !triggeredAdult {
		t.Fatal("expected adult uni crossroads interrupt to trigger")
	}
}

func TestV450HouseholdDeepCoverageFinal(t *testing.T) {
	t.Parallel()

	ws, reg, ctryID, cityID, _, hhPoolID := v450HHWorld(t, 422, "DEU", "eur")
	sys := New().WithCatalog(
		[]modern.CareerDef{{ID: "swe_l1", TrackID: "tech", Rung: 1}},
		[]modern.FacultyDef{{ID: "computer_science"}},
	)
	cat := v450TestCatalog{items: map[string]kernel.ItemDef{
		"zen_chair": {ID: "zen_chair", NameKey: "modern.item.zen", UpkeepPerMonth: 5_000, Effects: kernel.ItemFunctionalEffects{AmbientStressOffset: -2.0}},
	}}
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg, Catalog: cat}
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(ctryID), reg, modern.CompCountry)
	city, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cityID), reg, modern.CompCity)

	// 1. Tick: PhD graduation with thesis defense + Post-Study Work visa (non-citizen) + JobSearch board refresh + InheritedTick post-inherit flow + JournalHistory cap >= 400.
	otherCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(otherCtry, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0})

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{statHealth: 85, statStress: 40, statEducation: 75, statReputation: 50, statCreditScore: 720},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Transfer(0, hhPoolID, actor.ID, "eur", 10_000_000, "seed", true)

	// Add 2 luxury villas (vacationRelief > 5.0 cap), cohabiting partner owning primary home, local parent (grandparentSupport), friend & mentor, ambient stress item, positive & negative moodlets, therapy pet, medical/parental leave, congregation.
	for i := 0; i < 2; i++ {
		v := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
		_ = kernel.SetComponent(v, reg, modern.CompProperty, modern.PropertyComponent{UseMode: modern.PropUseVacation, PropertyTier: modern.TierLuxuryVilla})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: v.ID, Kind: kernel.RelOwns})
	}
	cohab := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(cohab, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 28, ResidenceCityID: cityID, ResidenceCountryID: ctryID})
	_ = kernel.SetComponent(cohab, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 1, MonthlySalary: 500_000, Currency: "eur"})
	cohabHome := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(cohabHome, reg, modern.CompProperty, modern.PropertyComponent{IsPrimary: true, CityID: cityID})
	ws.Graph.Add(kernel.Relation{From: cohab.ID, To: cohabHome.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: cohab.ID, Kind: kernel.RelPartner, Strength: 80, Tags: []string{modern.StageCohabiting}})

	elderParent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(elderParent, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 76, BirthTick: -76 * 12, ResidenceCityID: cityID, ResidenceCountryID: ctryID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: elderParent.ID, Kind: kernel.RelParent, Strength: 75})

	friend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	mentor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: friend.ID, Kind: kernel.RelFriend, Strength: 70})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mentor.ID, Kind: kernel.RelMentor, Strength: 70})

	zenItem := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(zenItem, reg, modern.CompItem, modern.ItemComponent{DefID: "zen_chair", Currency: "eur", UpkeepMonthly: 5_000})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: zenItem.ID, Kind: kernel.RelOwns})

	// Passive inflow contract + outflow contract + active loan so Tick journal accounting exercises all branches.
	ws.Contracts.Add(kernel.Contract{Kind: "dividend", Direction: kernel.DirectionOutflow, Payer: hhPoolID, Payee: actor.ID, Resource: "eur", Amount: 20_000, Active: true})
	ws.Contracts.Add(kernel.Contract{Kind: "dues", Direction: kernel.DirectionOutflow, Payer: actor.ID, Payee: hhPoolID, Resource: "eur", Amount: 5_000, Active: true})
	loanEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(loanEnt, reg, modern.CompLoan, modern.LoanComponent{RemainingPrincipal: 100_000, Currency: "eur"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: loanEnt.ID, Kind: kernel.RelOwes})

	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		MedicalLeaveUntilTick: 30,
		Pets:                  []modern.PetRecord{{Species: "dog", TherapyCertified: true}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyGardening, Skill: 50, Active: true}},
	})
	fullHist := make([]modern.JournalPoint, 400)
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 27, BirthTick: -27 * 12, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		CitizenshipCountryID: otherCtry.ID, BandwidthCap: 100,
		LifestyleTier: modern.LifestyleComfortable, HousingMode: modern.HousingRent,
		JobSearchActive: true, ParentalLeaveUntilTick: 30, TherapyBufferUntilTick: 30,
		ReligionID: string(modern.ReligionCatholic), Religiosity: string(modern.ReligiosityDevout),
		EarnedTraits:  []string{modern.EarnedResilient},
		InheritedTick: 1,
		EnrolledDegrees: []modern.EnrolledDegree{
			{Tier: modern.DegreePhD, MajorID: "computer_science", MonthsLeft: 1, CountryISO3: "DEU"},
		},
		ActiveICLLoans: []modern.ActiveICLLoan{{RemainingPrincipal: 50_000, Currency: "eur", ActivatedTick: 12}},
		Moodlets:       []modern.Moodlet{{Kind: "calm", Valence: 1, StressNudge: -2.0, CreatedTick: 1, ExpiresTick: 30}},
		JournalHistory: fullHist,
	})

	// Youth actor with owned item exercises youth item upkeep path inside Tick.
	youth := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statHealth: 90, statStress: 15}})
	_ = kernel.SetComponent(youth, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 14, BirthTick: -14 * 12, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	yItem := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(yItem, reg, modern.CompItem, modern.ItemComponent{DefID: "zen_chair", Currency: "eur", UpkeepMonthly: 1_000})
	ws.Graph.Add(kernel.Relation{From: youth.ID, To: yItem.ID, Kind: kernel.RelOwns})

	ws.Clock.Tick = 12
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick failed: %v", err)
	}
	pcGrad, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if len(pcGrad.ResearchRecords) == 0 || len(pcGrad.JournalHistory) != 400 || pcGrad.PostInheritInflowUSD <= 0 {
		t.Fatalf("expected PhD thesis defended, journal capped at 400, post-inherit inflow tracked: %+v", pcGrad)
	}

	// 2. finances_v121: FinanceModeProportional, FinanceModeJointPool, divorced/broken-up partner skipping, personMonthlyIncome nil/unemployed.
	if sys.personMonthlyIncome(ws, reg, 999999) != 0 {
		t.Fatal("missing entity monthly income must be 0")
	}
	_ = ws.Ledger.Transfer(12, hhPoolID, cohab.ID, "eur", 5_000_000, "seed:cohab", true)
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 1, MonthlySalary: 500_000, Currency: "eur"})
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{HouseholdFinanceMode: modern.FinanceModeProportional})
	if err := sys.applyActorHouseholdFinanceUpkeep(ctx, actor, city, cc, 100_000, 50_000_000); err != nil {
		t.Fatalf("proportional upkeep failed: %v", err)
	}
	// JointPool when actor cash < upkeep draws shortfall from cohabiting partner.
	_ = ws.Ledger.Transfer(12, actor.ID, hhPoolID, "eur", ws.Ledger.Balance(actor.ID, "eur")-10_000, "drain:actor", true)
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{HouseholdFinanceMode: modern.FinanceModeJointPool})
	if err := sys.applyActorHouseholdFinanceUpkeep(ctx, actor, city, cc, 100_000, 50_000_000); err != nil {
		t.Fatalf("joint pool upkeep failed: %v", err)
	}
	// Skip divorced spouse + non-cohabiting partner in activeCohabitingOrSpousePartner.
	single := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	exSpouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	datingP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: single.ID, To: exSpouse.ID, Kind: kernel.RelSpouse, Tags: []string{modern.StageDivorced}})
	ws.Graph.Add(kernel.Relation{From: single.ID, To: datingP.ID, Kind: kernel.RelPartner, Tags: []string{modern.StageDating}})
	if pEnt, _, _ := sys.activeCohabitingOrSpousePartner(ws, reg, single.ID); pEnt != nil {
		t.Fatal("divorced spouse and dating partner should not match activeCohabitingOrSpousePartner")
	}

	// 3. HandlePersonDied PTSD onset sweep + adult direct inheritance + Will.GuardianID + living second parent early return.
	adultHeir := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statHealth: 85, statStress: 75}})
	ws.ActiveActorID = adultHeir.ID
	_ = kernel.SetComponent(adultHeir, reg, modern.CompHealth, modern.HealthComponent{})
	gotPTSD := false
	for tick := kernel.Tick(1); tick <= 60; tick++ {
		ws.Clock.Tick = tick
		adultHeir.BaseStats[statStress] = 75
		_ = kernel.SetComponent(adultHeir, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
		pDead := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
		_ = kernel.SetComponent(pDead, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
		_ = ws.Ledger.Transfer(tick, hhPoolID, pDead.ID, "eur", 500_000, "p_cash", true)
		ws.Graph.Add(kernel.Relation{From: adultHeir.ID, To: pDead.ID, Kind: kernel.RelSpouse, Strength: 95})
		_ = HandlePersonDied(ctx, kernel.Event{Payload: modern.PersonDiedPayload{PersonID: pDead.ID, AgeYears: 30}})
		hcNow, _, _ := kernel.GetComponent[modern.HealthComponent](adultHeir, reg, modern.CompHealth)
		if _, hasPTSD := modern.HasChronic(&hcNow, modern.MHKindPTSDGrief); hasPTSD {
			gotPTSD = true
			break
		}
	}
	if !gotPTSD {
		t.Fatal("expected primary kin bereavement at high stress to trigger MHKindPTSDGrief")
	}
	// Adult heir direct inheritance from last surviving parent.
	pLast := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	_ = kernel.SetComponent(pLast, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 65, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	_ = ws.Ledger.Transfer(61, hhPoolID, pLast.ID, "eur", 1_000_000, "estate:adult", true)
	ws.Graph.Add(kernel.Relation{From: adultHeir.ID, To: pLast.ID, Kind: kernel.RelParent, Strength: 80})
	balBeforeInh := ws.Ledger.Balance(adultHeir.ID, "eur")
	pcAdultHeir, _, _ := kernel.GetComponent[modern.PersonComponent](adultHeir, reg, modern.CompPerson)
	handleLastSurvivingParentEstate(ctx, adultHeir, &pcAdultHeir, pLast.ID)
	if ws.Ledger.Balance(adultHeir.ID, "eur") <= balBeforeInh {
		t.Fatal("expected adult heir direct cash inheritance from last surviving parent")
	}

	// 4. Extra behavioral coverage for v2170 (futoko onset, officer academy graduation w/ Treasury fallback, spouse line-of-duty gratuity) + parenting ParentCarePlans + conscription Swiss tax & TUR buyout.
	// Futoko onset on stressed depressed youth in JPN.
	jpn := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	jpnCC := modern.CountryComponent{ISO3: "JPN", Currency: "jpy", CPIIndex: 1.0, TreasuryID: cc.TreasuryID, HouseholdPoolID: hhPoolID}
	_ = kernel.SetComponent(jpn, reg, modern.CompCountry, jpnCC)
	fYouth := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statHealth: 80, statStress: 96, statEducation: 40}})
	ws.ActiveActorID = fYouth.ID
	_ = kernel.SetComponent(fYouth, reg, modern.CompHealth, modern.HealthComponent{
		Chronics: []modern.ChronicCondition{{Kind: modern.MHKindDepression, Stage: "severe"}},
	})
	pcFut := modern.PersonComponent{AgeYears: 14, SchoolStatus: modern.SchoolStatusEnrolled, ResidenceCountryID: jpn.ID, ResidenceCityID: cityID}
	for tick := kernel.Tick(1); tick <= 120; tick++ {
		ws.Clock.Tick = tick
		sys.tickV2170Monthly(ctx, fYouth, &pcFut, city, jpnCC, true)
		if pcFut.FutokoActive {
			break
		}
	}
	if !pcFut.FutokoActive {
		t.Fatal("expected stressed depressed JPN youth to trigger FutokoActive")
	}
	// Officer academy graduation with TreasuryID fallback (no defense firm in country) + spouse line-of-duty gratuity.
	cad := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statHealth: 85, statEducation: 60, statReputation: 50}})
	ws.ActiveActorID = cad.ID
	spBen := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(spBen, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 24})
	ws.Graph.Add(kernel.Relation{From: cad.ID, To: spBen.ID, Kind: kernel.RelSpouse, Strength: 85})
	pcCad := modern.PersonComponent{
		AgeYears: 22, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		Military: &modern.MilitaryCareerState{AcademyActive: true, AcademyCountryISO3: "DEU", AcademyBranch: "officer", AcademyMonthsLeft: 1},
	}
	sys.graduateMilitaryAcademy(ctx, cad, &pcCad, city, cc, true)
	if pcCad.Military.AcademyActive || pcCad.Military.OfficerGrade != 1 {
		t.Fatalf("expected officer academy graduation, got %+v", pcCad.Military)
	}
	PayLineOfDutySurvivorGratuity(ctx, cad, pcCad, city, cc)
	if ws.Ledger.Balance(spBen.ID, "eur") <= 0 {
		t.Fatal("expected living spouse to receive line-of-duty survivor gratuity")
	}
	// ParentCarePlans with estranged + alive elder + dead parent in v130ParentCareAndExtrasBW & v130ElderCareStressDelta.
	deadP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	estP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	aliveP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(aliveP, reg, modern.CompHealth, modern.HealthComponent{ElderAutonomy: &modern.ElderAutonomyState{MobilityTier: modern.MobilityAssisted}})
	ws.Graph.Add(kernel.Relation{From: cad.ID, To: estP.ID, Kind: kernel.RelParent, Tags: []string{modern.TagEstranged}})
	ws.Graph.Add(kernel.Relation{From: cad.ID, To: aliveP.ID, Kind: kernel.RelParent})
	pcPlans := modern.PersonComponent{
		AgeYears: 45,
		ParentCarePlans: []modern.ParentCarePlan{
			{ParentID: deadP.ID, Mode: modern.ParentCareHandsOn},
			{ParentID: estP.ID, Mode: modern.ParentCareHandsOn},
			{ParentID: aliveP.ID, Mode: modern.ParentCareHandsOn},
		},
	}
	if sys.v130ParentCareAndExtrasBW(ws, reg, cad.ID, pcPlans) <= 0 || sys.v130ElderCareStressDelta(ws, reg, cad.ID, pcPlans) <= 0 {
		t.Fatal("expected positive BW and stress from active ParentCarePlans")
	}
	// Swiss Wehrpflichtersatzabgabe on employed CHF earner + TUR buyout callup interrupt.
	tur := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	turCC := modern.CountryComponent{ISO3: "TUR", Currency: "try", CPIIndex: 1.0, TreasuryID: cc.TreasuryID, HouseholdPoolID: hhPoolID}
	_ = kernel.SetComponent(tur, reg, modern.CompCountry, turCC)
	turCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(turCity, reg, modern.CompCity, modern.CityComponent{CountryID: tur.ID, MedianFormalWage: 200_000})
	ws.PendingInterrupts = nil
	pcTur := modern.PersonComponent{AgeYears: 20, BiologicalSex: modern.BioSexMale, CitizenshipCountryID: tur.ID, ResidenceCountryID: tur.ID, ResidenceCityID: turCity.ID, EnrolledDegree: modern.DegreeBachelors, DegreeMonthsLeft: 12}
	enqueueConscriptionCallupInterrupt(ws, &pcTur, modern.CountryConscriptionPolicyFor("TUR"), tur.ID, "TUR")
	if len(ws.PendingInterrupts) == 0 {
		t.Fatal("expected TUR conscription callup interrupt enqueued")
	}
	_ = ws.Ledger.Transfer(62, hhPoolID, cad.ID, "eur", 2_000_000, "chf_tax_cash", true)
	_ = kernel.SetComponent(cad, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 1, MonthlySalary: 500_000, Currency: "eur"})
	applySwissExemptionTax(ctx, cad, modern.PersonComponent{AgeYears: 25, CitizenshipCountryID: ctryID, ResidenceCountryID: ctryID, ResidenceCityID: cityID}, city, cc, true)
	// Will.GuardianID assignment on minor heir when last parent dies.
	willGuard := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(willGuard, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 40})
	minHeir := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	pcMinH := modern.PersonComponent{AgeYears: 10, ResidenceCountryID: ctryID, ResidenceCityID: cityID}
	pWill := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	_ = kernel.SetComponent(pWill, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 45, ResidenceCountryID: ctryID})
	_ = kernel.SetComponent(pWill, reg, modern.CompSocial, modern.SocialProfileComponent{Will: modern.WillConfig{GuardianID: willGuard.ID}})
	ws.Graph.Add(kernel.Relation{From: minHeir.ID, To: pWill.ID, Kind: kernel.RelParent})
	handleLastSurvivingParentEstate(ctx, minHeir, &pcMinH, pWill.ID)
	foundWillGuard := false
	for _, e := range ws.Graph.Incoming(minHeir.ID, kernel.RelGuardian) {
		if e.From == willGuard.ID {
			foundWillGuard = true
		}
	}
	if !foundWillGuard {
		t.Fatal("expected Will.GuardianID assigned as minor's guardian")
	}
	// Gap year crossroads (age 19, no degree, no pending interrupts).
	gapActor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statHealth: 90, statStress: 20}})
	ws.ActiveActorID = gapActor.ID
	ws.PendingInterrupts = nil
	ws.Clock.Tick = 19 * 12
	pcGap := modern.PersonComponent{AgeYears: 19, BirthTick: 0, ResidenceCountryID: ctryID, ResidenceCityID: cityID}
	sys.applyAgingAndMortality(ctx, gapActor, &pcGap, city, cc, true)
	if !pcGap.GapYearPrompted || !hasPendingHouseholdStorylet(ws, modern.StoryletGapYearCrossroads) {
		t.Fatal("expected StoryletGapYearCrossroads enqueued at age 19")
	}
}

func TestV450HouseholdEdgeCoverageBoost(t *testing.T) {
	t.Parallel()

	ws, reg, ctryID, cityID, _, hhPoolID := v450HHWorld(t, 423, "NLD", "eur")
	sys := New()
	cat := v450TestCatalog{items: map[string]kernel.ItemDef{
		"super_gear": {
			ID: "super_gear", NameKey: "modern.item.gear", UpkeepPerMonth: 0,
			Effects: kernel.ItemFunctionalEffects{
				CommuteBWSave: 4, RemoteBWSave: 4, DomesticBWSave: 40, HealthRegenMonthly: 0.8,
			},
		},
	}}
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg, Catalog: cat}
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(ctryID), reg, modern.CompCountry)
	modern.HydrateCountryPension(&cc)
	_ = kernel.SetComponent(ws.Entities.Get(ctryID), reg, modern.CompCountry, cc)
	city, _, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cityID), reg, modern.CompCity)

	// 1. Item BW saves (CommuteBWSave, RemoteBWSave, DomesticBWSave -> FloorClampBW), HealthRegenMonthly, unlabelled spouse stage=="", youth full-time conscription.
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statHealth: 70, statStress: 30, statEducation: 60}})
	ws.ActiveActorID = actor.ID
	gear := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(gear, reg, modern.CompItem, modern.ItemComponent{DefID: "super_gear", Currency: "eur"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: gear.ID, Kind: kernel.RelOwns})
	spNoStage := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(spNoStage, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, ResidenceCityID: cityID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: spNoStage.ID, Kind: kernel.RelSpouse, Strength: 75})
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 1, RemoteTier: modern.RemoteOnsite, MonthlySalary: 400_000, Currency: "eur"})
	pcGear := modern.PersonComponent{
		AgeYears: 30, BirthTick: -30 * 12, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		BandwidthCap: 100, LifestyleTier: modern.LifestyleModest, HousingMode: modern.HousingParents,
		EnrolledDegree: modern.DegreeBachelors, DegreeMonthsLeft: 12,
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcGear)
	inspOnsite := InspectStressContext(ws, reg, cat, actor, &pcGear, nil, city, cc, true)
	if inspOnsite.BWBreakdown.CommuteSaveBW >= 0 || inspOnsite.BWBreakdown.RemoteItemSaveBW >= 0 || inspOnsite.BWBreakdown.DomesticSaveBW >= 0 {
		t.Fatalf("expected negative BW saves for commute/remote/domestic, got %+v", inspOnsite.BWBreakdown)
	}
	// Unemployed actor with DomesticBWSave=40 hits FloorClampBW (used < 0 -> clamped 0).
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{})
	pcClamp := modern.PersonComponent{AgeYears: 30, ResidenceCountryID: ctryID, ResidenceCityID: cityID, BandwidthCap: 100, LifestyleTier: modern.LifestyleModest}
	inspClamp := InspectStressContext(ws, reg, cat, actor, &pcClamp, nil, city, cc, true)
	if inspClamp.BWBreakdown.DomesticSaveBW >= 0 || inspClamp.BandwidthUsed <= 0 {
		t.Fatalf("expected DomesticSaveBW < 0 and positive BandwidthUsed, got %+v", inspClamp.BWBreakdown)
	}
	// Youth in full-time conscription hits onServicePause (+85 BW).
	yCon := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	pcYCon := modern.PersonComponent{AgeYears: 17, Conscription: modern.ConscriptionState{Status: modern.ConscriptionStatusActive, MonthsLeft: 6}}
	if yI := InspectStressContext(ws, reg, cat, yCon, &pcYCon, nil, city, cc, true); yI.BWBreakdown.CivicOpsBW < 85 {
		t.Fatalf("expected youth full-time conscription +85 BW, got %+v", yI.BWBreakdown)
	}
	// Run Tick to trigger HealthRegenMonthly (70 -> >70).
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick failed: %v", err)
	}
	if actor.BaseStats[statHealth] <= 70 {
		t.Fatalf("expected HealthRegenMonthly to raise health above 70, got %f", actor.BaseStats[statHealth])
	}

	// 2. Living cost floors on tinyCity + HousingParents + emergency housing duplicate outreach rescue guard.
	tinyCity := city
	tinyCity.MedianFormalWage = 10
	aggTiny := modern.ItemAggregateEffects{FoodLivingDiscount: 0.25, UtilLivingDiscount: 0.25, HasEVDrivetrain: true}
	_, lPar, _ := EstimateMonthlyLivingCost(ws, city, cc, modern.PersonComponent{AgeYears: 25, HousingMode: modern.HousingParents}, false)
	if lPar <= 0 {
		t.Fatal("expected positive living cost for HousingParents")
	}
	_, lT1, _ := EstimateMonthlyLivingCostWithItems(ws, tinyCity, cc, modern.PersonComponent{AgeYears: 25, LifestyleTier: modern.LifestyleFrugal}, true, aggTiny)
	_, lT2, _ := EstimateMonthlyLivingCostWithItems(ws, tinyCity, cc, modern.PersonComponent{AgeYears: 25, LifestyleTier: modern.LifestyleFrugal}, false, aggTiny)
	rT3, _, _ := EstimateMonthlyLivingCostWithHousehold(ws, tinyCity, cc, modern.PersonComponent{AgeYears: 25, LifestyleTier: modern.LifestyleFrugal}, false, true, aggTiny)
	if lT1 != 50 || lT2 != 50 || rT3 != 50 {
		t.Fatalf("expected 50 floor clamps on tiny city, got %d %d %d", lT1, lT2, rT3)
	}
	ws.PendingInterrupts = []kernel.PendingInterrupt{{StoryletID: "emergency_outreach_rescue"}}
	actor.BaseStats[statHealth] = 15
	pcEm := modern.PersonComponent{HousingMode: modern.HousingEmergency}
	sys.tickEmergencyHousingConsequences(ctx, actor, &pcEm, cc)
	if len(ws.PendingInterrupts) != 1 {
		t.Fatal("expected duplicate emergency_outreach_rescue suppressed")
	}

	// 3. NLD social floor pension payout + Age-12 child secondary track interrupt + Age-18 non-active graduation +2 edu.
	pcSocFloor := modern.PersonComponent{AgeYears: 68, Retired: true, RetiredAtAge: 67, PensionClaimAge: 67, ResidenceCountryID: ctryID, ResidenceCityID: cityID}
	balSF := ws.Ledger.Balance(actor.ID, "eur")
	sys.tickPensionsAndRetirement(ctx, actor, &pcSocFloor, city, cc)
	if !pcSocFloor.StatePensionStarted || ws.Ledger.Balance(actor.ID, "eur") <= balSF {
		t.Fatal("expected NLD social floor pension paid and StatePensionStarted set")
	}
	ws.PendingInterrupts = nil
	ws.Clock.Tick = 12 * 12
	kid12 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statEducation: 40, statStress: 20}})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: kid12.ID, Kind: kernel.RelChild})
	pcK12 := modern.PersonComponent{AgeYears: 11, BirthTick: 0, ResidenceCountryID: ctryID, ResidenceCityID: cityID, PrimaryEnrolled: true}
	sys.applyAgingAndMortality(ctx, kid12, &pcK12, city, cc, true)
	if pcK12.SecondaryTrack == "" || len(ws.PendingInterrupts) == 0 {
		t.Fatalf("expected age-12 active child secondary track & interrupt, track=%q intrs=%d", pcK12.SecondaryTrack, len(ws.PendingInterrupts))
	}
	ws.Clock.Tick = 18 * 12
	npc18 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statEducation: 40, statStress: 20}})
	pcN18 := modern.PersonComponent{AgeYears: 17, BirthTick: 0, ResidenceCountryID: ctryID, ResidenceCityID: cityID, SecondaryEnrolled: true}
	sys.applyAgingAndMortality(ctx, npc18, &pcN18, city, cc, true)
	if npc18.BaseStats[statEducation] < 42 {
		t.Fatalf("expected non-active high-edu age-18 graduation +2 bonus, got %f", npc18.BaseStats[statEducation])
	}

	// 4. v2170 edges: LicenseAdaptation kept (>1m), military pension while serving & fallback to hasGeo, graduateMilitaryAcademy nil guard + firm in sibling city.
	city2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city2, reg, modern.CompCity, modern.CityComponent{CountryID: ctryID, MedianFormalWage: 300_000})
	sibFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(sibFirm, reg, modern.CompFirm, modern.FirmComponent{CityID: city2.ID, SectorID: "defense"})
	pcMilEdge := modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		LicenseAdaptations: []modern.LicenseAdaptationState{{ItemDefID: "bar", TargetISO3: "NLD", MonthsLeft: 3}},
		Military:           &modern.MilitaryCareerState{PensionVested: true, PensionBaseMonthlyReal: 100_000, PensionReplacementPct: 0.50},
	}
	// Still serving military -> pension does NOT start.
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: sibFirm.ID, TrackID: "military"})
	sys.tickV2170Monthly(ctx, actor, &pcMilEdge, city, cc, true)
	if len(pcMilEdge.LicenseAdaptations) != 1 || pcMilEdge.LicenseAdaptations[0].MonthsLeft != 2 || pcMilEdge.Military.PensionStarted {
		t.Fatalf("expected kept license adaptation and deferred military pension while serving, got %+v", pcMilEdge)
	}
	// Separated with ResidenceCountryID == 0 falls back to hasGeo cc.
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{})
	pcMilEdge.ResidenceCountryID = 0
	sys.tickV2170Monthly(ctx, actor, &pcMilEdge, city, cc, true)
	if !pcMilEdge.Military.PensionStarted {
		t.Fatal("expected military pension to fall back to hasGeo country and start")
	}
	sys.graduateMilitaryAcademy(ctx, actor, &modern.PersonComponent{}, city, cc, true) // nil Military guard
	pcSibGrad := modern.PersonComponent{AgeYears: 22, ResidenceCountryID: ctryID, ResidenceCityID: cityID, Military: &modern.MilitaryCareerState{AcademyActive: true, AcademyCountryISO3: "NLD"}}
	sys.graduateMilitaryAcademy(ctx, actor, &pcSibGrad, city, cc, true)

	// 5. parenting_elder_v130 & finances_v121 remaining branches: polygyny strain, orphan adult/living-parent guards, workforce crossroads, partner-supported actor default frac + dead supporter + unknown mode.
	sp2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: sp2.ID, Kind: kernel.RelSpouse, Strength: 70})
	if sys.v130ElderCareStressDelta(ws, reg, actor.ID, modern.PersonComponent{AgeYears: 40}) <= 0 {
		t.Fatal("expected polygyny household strain for >1 active spouse")
	}
	pcAdultOrph := modern.PersonComponent{AgeYears: 20}
	sys.routeOrphanMinorGuardian(ctx, actor, &pcAdultOrph)
	pcHasPar := modern.PersonComponent{AgeYears: 10}
	kWithP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: kWithP.ID, To: actor.ID, Kind: kernel.RelParent})
	sys.routeOrphanMinorGuardian(ctx, kWithP, &pcHasPar)
	chWork := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{statEducation: 65}})
	pcCW := modern.PersonComponent{AgeYears: 18, ChildDev: &modern.ChildDevState{CrossroadsChoice: modern.CrossroadsGapYear}}
	processActiveChildAge18Transition(ctx, chWork, &pcCW, city, cc)

	_ = ws.Ledger.Transfer(18*12, hhPoolID, actor.ID, "eur", 5_000_000, "fin_seed", true)
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 1, MonthlySalary: 5_000_000, Currency: "eur"})
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		HouseholdFinanceMode: modern.FinanceModePartnerSupported, FinanceSupporterID: actor.ID, DependentAllowanceFrac: 0,
	})
	_ = sys.applyActorHouseholdFinanceUpkeep(ctx, actor, city, cc, 50_000, 50_000_000)
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		HouseholdFinanceMode: modern.FinanceModePartnerSupported, FinanceSupporterID: 999999,
	})
	_ = sys.applyActorHouseholdFinanceUpkeep(ctx, actor, city, cc, 50_000, 50_000_000)
}
