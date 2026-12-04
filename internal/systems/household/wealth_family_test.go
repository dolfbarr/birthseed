package household_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/household"
)

func TestFamilyWealthHelpersAllowancesTrustsPovertyAndRetirement(t *testing.T) {
	t.Parallel()

	if shUS, shNG := household.ComputeWelfareShield(82_000, 0.85), household.ComputeWelfareShield(2_100, 0.82); shUS <= shNG {
		t.Fatalf("expected USA welfare shield > NGA, got %.3f vs %.3f", shUS, shNG)
	}

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(717, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 10_000_000_000, "hh")
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 10_000_000_000, "tr")

	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cc := modern.CountryComponent{
		ISO3: "NGA", Currency: "usd", CPIIndex: 1.0, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
		GDPPerCapitaUSD: 2_100, WealthGini: 0.82, ChildLabourRate: 0.35,
	}
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, cc)
	city := modern.CityComponent{CountryID: ctry.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0, RentIndex: 1.0}

	mother := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	father := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(mother, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 66, ResidenceCityID: 1})
	_ = kernel.SetComponent(father, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 62, ResidenceCityID: 1})
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{CityID: 1, Currency: "usd", IsPrimary: true})
	ws.Graph.Add(kernel.Relation{From: mother.ID, To: father.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 80})
	ws.Graph.Add(kernel.Relation{From: mother.ID, To: prop.ID, Kind: kernel.RelOwns})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mother.ID, Kind: kernel.RelParent, Strength: 85})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: father.ID, Kind: kernel.RelParent, Strength: 82})

	hasSpouse, spOwnsHome := household.HasCoParentSpouseInCity(ws, reg, father.ID, 1)
	if !hasSpouse || !spOwnsHome {
		t.Fatalf("expected co-parent spouse in city owning primary home, got spouse=%v home=%v", hasSpouse, spOwnsHome)
	}

	// Parental retirement at Age 66 adds pension contract and clears RelEmployedBy.
	_ = kernel.SetComponent(mother, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 99, MonthlySalary: 500_000})
	ws.Graph.Add(kernel.Relation{From: mother.ID, To: 99, Kind: kernel.RelEmployedBy})
	momPC, _, _ := kernel.GetComponent[modern.PersonComponent](mother, reg, modern.CompPerson)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	if !household.ProcessParentalRetirement(ctx, mother, &momPC, city, cc) || !momPC.Retired {
		t.Fatal("expected Age 66 RelParent to retire cleanly")
	}
	if len(ws.Graph.Outgoing(mother.ID, kernel.RelEmployedBy)) != 0 || len(ws.Contracts.Items) != 1 {
		t.Fatalf("expected RelEmployedBy cleared and pension contract added, contracts=%d", len(ws.Contracts.Items))
	}

	// Extreme poverty Age 14 actor hits CheckPovertyWorkPressure across 120 ticks.
	pc := modern.PersonComponent{AgeYears: 14, FamilyWealthClass: modern.FamilyClassExtremePoverty}
	fired := false
	for tick := kernel.Tick(1); tick <= 120 && !fired; tick++ {
		ws.Clock.Tick = tick
		if household.CheckPovertyWorkPressure(ctx, actor, &pc, city, cc) {
			fired = true
		}
	}
	if !fired || len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != modern.StoryletFamilyPovertyWorkPressure {
		t.Fatalf("expected family_poverty_work_pressure to fire cleanly, fired=%v intr=%+v", fired, ws.PendingInterrupts)
	}
	ws.PendingInterrupts = nil

	// Youth & student allowances + ComingOfAge gift even when teen has non-zero cash!
	_ = ws.Ledger.Mint(0, mother.ID, "usd", 20_000_000, "parent_seed")
	_ = ws.Ledger.Mint(0, father.ID, "usd", 20_000_000, "parent_seed")
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 500, "teen_pocket")
	pc.FamilyWealthClass = modern.FamilyClassAffluent
	ws.Clock.Tick = 10
	youthPaid := household.ProcessYouthAndStudentAllowances(ctx, actor, &pc, city, cc)
	if youthPaid <= 0 {
		t.Fatalf("expected affluent Age 14 youth allowance > 0, got %d", youthPaid)
	}
	pc.AgeYears = 18
	giftPaid := household.ProcessComingOfAgeGiftV0102(ctx, actor, &pc, city, cc)
	if giftPaid <= 0 || !pc.ComingOfAgeGiftPaid {
		t.Fatalf("expected Age 18 coming-of-age gift despite non-zero teen balance, paid=%d flag=%v", giftPaid, pc.ComingOfAgeGiftPaid)
	}

	// Enrolled student Age 19 receives living allowance until employed full-time (>= 0.70x wage).
	pc.AgeYears = 19
	pc.EnrolledDegree = modern.DegreeBachelors
	pc.DegreeMonthsLeft = 36
	stuPaid := household.ProcessYouthAndStudentAllowances(ctx, actor, &pc, city, cc)
	if stuPaid <= 0 || pc.StudentAllowancePaused {
		t.Fatalf("expected active student living allowance, paid=%d paused=%v", stuPaid, pc.StudentAllowancePaused)
	}
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 99, MonthlySalary: 450_000})
	stuPaused := household.ProcessYouthAndStudentAllowances(ctx, actor, &pc, city, cc)
	if stuPaused != 0 || !pc.StudentAllowancePaused {
		t.Fatalf("expected student allowance paused on full-time job, paid=%d paused=%v", stuPaused, pc.StudentAllowancePaused)
	}

	// Trust Fund lifecycle: Age-16 reveal -> Age-21 bachelor stipulation_pending -> Age-30 50/50 failsafe + unlocked trust.
	esc1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	esc2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, esc1.ID, "usd", 1_000_000, "trust1")
	_ = ws.Ledger.Mint(0, esc2.ID, "usd", 2_000_000, "trust2")
	pc.TrustFunds = []modern.TrustFundAccount{
		{ID: "t1", Kind: modern.TrustKindFamilyEndowment, EscrowEntityID: esc1.ID, GrantorID: father.ID, Currency: "usd", InitialPrincipal: 1_000_000, UnlockAge: 18, Stipulation: modern.TrustStipNone, Status: modern.TrustStatusLocked},
		{ID: "t2", Kind: modern.TrustKindFamilyEndowment, EscrowEntityID: esc2.ID, GrantorID: father.ID, Currency: "usd", InitialPrincipal: 2_000_000, UnlockAge: 21, Stipulation: modern.TrustStipBachelorsDegree, Status: modern.TrustStatusLocked},
	}
	pc.AgeYears = 16
	household.ProcessTrustFundsTick(ctx, actor, &pc, 15, cc)
	pc.AgeYears = 21
	if !household.ProcessTrustFundsTick(ctx, actor, &pc, 20, cc) ||
		pc.TrustFunds[0].Status != modern.TrustStatusDisbursed ||
		pc.TrustFunds[1].Status != modern.TrustStatusStipulationPending {
		t.Fatalf("expected t1 disbursed & t2 stipulation_pending at 21, got %+v", pc.TrustFunds)
	}
	fatherBefore := ws.Ledger.Balance(father.ID, "usd")
	pc.AgeYears = 30
	if !household.ProcessTrustFundsTick(ctx, actor, &pc, 29, cc) ||
		pc.TrustFunds[1].Status != modern.TrustStatusForfeitedPartial ||
		ws.Ledger.Balance(father.ID, "usd") != fatherBefore+1_000_000 {
		t.Fatalf("expected Age-30 50/50 failsafe return to grantor, trusts=%+v fatherAfter=%d",
			pc.TrustFunds, ws.Ledger.Balance(father.ID, "usd"))
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation: %v", err)
	}
}
