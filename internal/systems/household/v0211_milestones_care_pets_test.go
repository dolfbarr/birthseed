package household_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/household"
)

func TestHouseholdV0211MilestonesGapYearParentCareAndPets(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(211, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 500_000_000, "init")

	country := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(country, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 80, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: country.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0, MonthlyDepthUSD: 10_000_000,
	})

	sys := household.New()
	bus := kernel.NewEventBus()

	// 1. Gap Year crossroads triggers for unenrolled 19yo past 18y+1m.
	gapActor := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":       85,
			"core:stat:stress":       25,
			"core:stat:education":    60,
			"core:stat:credit_score": 680,
		},
	})
	_ = kernel.SetComponent(gapActor, reg, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Gap Kid", BirthTick: -19 * 12, AgeYears: 19,
		ResidenceCountryID: country.ID, ResidenceCityID: city.ID, CitizenshipCountryID: country.ID,
		HousingMode: modern.HousingRent, HousingTier: modern.Tier1BR, LifestyleTier: modern.LifestyleModest,
		BandwidthCap: 100, LastBirthdayMilestoneAge: 18,
	})
	_ = ws.Ledger.Mint(0, gapActor.ID, "usd", 5_000_000, "seed")
	ws.ActiveActorID = gapActor.ID
	ws.Clock.Tick = 2
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("gap year tick failed: %v", err)
	}
	foundGap := false
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == modern.StoryletGapYearCrossroads {
			foundGap = true
		}
	}
	if !foundGap {
		t.Fatalf("expected StoryletGapYearCrossroads to fire, interrupts=%+v", ws.PendingInterrupts)
	}

	// 2. Milestone birthday 30, elderly RelParent caregiving trigger, paid upkeep, therapy pet & quarterly bonding.
	ws.PendingInterrupts = nil
	actor := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":       85,
			"core:stat:stress":       45,
			"core:stat:education":    75,
			"core:stat:credit_score": 720,
		},
	})
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 20_000_000, "seed")
	ws.ActiveActorID = actor.ID

	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parent, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 76, BirthTick: -76 * 12})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 75})

	spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(spouse, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, BirthTick: -30 * 12})
	spRel := ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 80})

	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(child, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 8, BirthTick: -8 * 12})
	chRel := ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 82})

	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
		Pets: []modern.PetRecord{
			{ID: "pet_horse", Species: modern.PetSpeciesHorse, Health: 90, TherapyCertified: true},
			{ID: "pet_bird", Species: modern.PetSpeciesBird, Health: 90},
		},
	})
	// BirthTick at -30*12+3 with Tick=3 crosses 29->30 birthday milestone cleanly on a quarterly tick.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Sandwich Adult", BirthTick: -30*12 + 3, AgeYears: 29,
		ResidenceCountryID: country.ID, ResidenceCityID: city.ID, CitizenshipCountryID: country.ID,
		HousingMode: modern.HousingRent, HousingTier: modern.Tier1BR, LifestyleTier: modern.LifestyleModest,
		BandwidthCap: 100, LastBirthdayMilestoneAge: 21, ParentCareMode: modern.ParentCareFacility,
	})

	ws.Clock.Tick = 3
	balBefore := ws.Ledger.Balance(actor.ID, "usd")
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("milestone/care tick failed: %v", err)
	}
	balAfter := ws.Ledger.Balance(actor.ID, "usd")
	if balAfter >= balBefore {
		t.Fatalf("expected living + assisted parent care upkeep deduction, before=%d after=%d", balBefore, balAfter)
	}

	var hasMilestone, hasCare bool
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == modern.StoryletMilestoneBirthday && intr.Amount == 30 {
			hasMilestone = true
		}
		if intr.StoryletID == modern.StoryletSandwichCaregiving && intr.TargetID == parent.ID {
			hasCare = true
		}
	}
	if !hasMilestone || !hasCare {
		t.Fatalf("expected milestone(30)=%v and sandwichCare=%v, intr=%+v", hasMilestone, hasCare, ws.PendingInterrupts)
	}
	if spRel.Strength <= 80 || chRel.Strength <= 82 {
		t.Fatalf("expected quarterly pet bonding to raise spouse/child strength: sp=%.2f ch=%.2f",
			spRel.Strength, chRel.Strength)
	}

	// Verify ParentCareHandsOn adds 8 BW + stress, and insufficient cash downgrades ParentCareFacility -> HandsOn.
	drainAmt := ws.Ledger.Balance(actor.ID, "usd")
	if drainAmt > 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, hh.ID, "usd", drainAmt, "drain", false)
	}
	ws.Clock.Tick = 4
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("shortfall tick failed: %v", err)
	}
	pc4, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pc4.ParentCareMode != modern.ParentCareHandsOn {
		t.Fatalf("expected unaffordable ParentCareFacility to downgrade to ParentCareHandsOn, got %q", pc4.ParentCareMode)
	}
	if pc4.BandwidthUsed < modern.ParentCareBandwidth(modern.ParentCareHandsOn)+modern.TotalPetsBandwidth(&modern.HealthComponent{Pets: []modern.PetRecord{{Species: modern.PetSpeciesHorse}, {Species: modern.PetSpeciesBird}}}) {
		t.Fatalf("expected BW to include hands-on parent care + horse+bird, got %d", pc4.BandwidthUsed)
	}

	// Verify ParentCareMode clears to none when all parents pass away.
	parent.Alive = false
	ws.Clock.Tick = 5
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("no-living-parent tick failed: %v", err)
	}
	pc5, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pc5.ParentCareMode != modern.ParentCareNone {
		t.Fatalf("expected ParentCareMode cleared after parent death, got %q", pc5.ParentCareMode)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation check failed: %v", err)
	}
}
