package household

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV130HouseholdParentingElderCareAndAge18Transitions(t *testing.T) {
	t.Parallel()

	ws := kernel.NewWorldState(13055, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}, 1, 2, 3)
	ws.Clock.Tick = 12
	comps := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(comps)

	pool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	treasury := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(ctry, comps, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, TertiaryEnrollRate: 0.85,
		HouseholdPoolID: pool.ID, TreasuryID: treasury.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, comps, modern.CompCity, modern.CityComponent{
		CountryID: ctry.ID, MedianFormalWage: 600_000, MonthlyDepthUSD: 1_000_000_000,
	})
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ctry, comps, modern.CompCountry)
	ci, _, _ := kernel.GetComponent[modern.CityComponent](city, comps, modern.CompCity)

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 20, "core:stat:education": 75},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Transfer(ws.Clock.Tick, pool.ID, actor.ID, "usd", 50_000_000, "test:seed", true)

	// Add 2 minor children (with extracurriculars) and 1 elderly parent + 1 adult child for reciprocal care.
	child1 := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 95, "core:stat:education": 80},
	})
	_ = kernel.SetComponent(child1, comps, modern.CompPerson, modern.PersonComponent{
		AgeYears: 11, ResidenceCityID: city.ID, ResidenceCountryID: ctry.ID,
		ChildSchoolPlan: modern.ChildSchoolPrivate, SecondaryCompleted: true,
		ChildDev: &modern.ChildDevState{
			Focus: modern.ChildFocusSTEMCraft, Extracurriculars: []string{modern.ExtraRoboticsCoding, modern.ExtraMusicArts},
			CrossroadsChoice: modern.CrossroadsUniPrep, CoFundUniMode: modern.CoFundFull,
		},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child1.ID, Kind: kernel.RelChild, Strength: 85})

	childTrade := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 95, "core:stat:education": 55},
	})
	_ = kernel.SetComponent(childTrade, comps, modern.CompPerson, modern.PersonComponent{
		AgeYears: 17, ResidenceCityID: city.ID, ResidenceCountryID: ctry.ID,
		SecondaryCompleted: true,
		ChildDev:           &modern.ChildDevState{CrossroadsChoice: modern.CrossroadsTradeApp},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: childTrade.ID, Kind: kernel.RelChild, Strength: 75})

	adultChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(adultChild, comps, modern.CompPerson, modern.PersonComponent{AgeYears: 32, ResidenceCityID: city.ID, ResidenceCountryID: ctry.ID})
	_ = ws.Ledger.Transfer(ws.Clock.Tick, pool.ID, adultChild.ID, "usd", 10_000_000, "test:seed", true)
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: adultChild.ID, Kind: kernel.RelChild, Strength: 88})

	parent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parent, comps, modern.CompPerson, modern.PersonComponent{AgeYears: 79, ResidenceCityID: city.ID, ResidenceCountryID: ctry.ID})
	_ = kernel.SetComponent(parent, comps, modern.CompHealth, modern.HealthComponent{
		ElderAutonomy: &modern.ElderAutonomyState{MobilityTier: modern.MobilityAssisted, CognitiveTier: modern.CognitiveMild},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 75})

	actorPC := modern.PersonComponent{
		AgeYears: 68, ResidenceCityID: city.ID, ResidenceCountryID: ctry.ID,
		SelfElderCareMode: modern.SelfElderCareInHomeAide,
		ReciprocalCare: &modern.ReciprocalCareOffer{
			ChildID: adultChild.ID, Mode: modern.ReciprocalModeCostAide, CostSharePct: 40, Accepted: true,
		},
	}
	modern.SetParentCarePlan(&actorPC, modern.ParentCarePlan{ParentID: parent.ID, Mode: modern.ParentCareInHomeAide})
	_ = kernel.SetComponent(actor, comps, modern.CompPerson, actorPC)
	_ = kernel.SetComponent(actor, comps, modern.CompHealth, modern.HealthComponent{
		ElderAutonomy: &modern.ElderAutonomyState{MobilityTier: modern.MobilityAssisted, PhysioActive: true},
	})

	sys := New()
	ctx := &kernel.TickContext{State: ws, Components: comps}

	// 1. BW & Stress helpers.
	if bw := sys.v130ParentCareAndExtrasBW(ws, comps, actor.ID, actorPC); bw < 7 {
		t.Fatalf("expected >=7 BW (parent care + 2 extras), got %d", bw)
	}
	_ = sys.v130ElderCareStressDelta(ws, comps, actor.ID, actorPC)

	// 2. Apply upkeep: per-parent care + self elder care with reciprocal split-pay + physio.
	sys.applyV130ElderCareUpkeep(ctx, actor, &actorPC, ci, cc, 1_000_000_000)
	phcAfter, _, _ := kernel.GetComponent[modern.HealthComponent](parent, comps, modern.CompHealth)
	if phcAfter.ElderAutonomy == nil || phcAfter.ElderAutonomy.ActiveCareQuality < 0.80 {
		t.Fatalf("expected parent ActiveCareQuality >= 0.80, got %+v", phcAfter.ElderAutonomy)
	}
	// Family co-residence bond lift branch.
	actorPC.SelfElderCareMode = modern.SelfElderCareFamilyHome
	sys.applyV130ElderCareUpkeep(ctx, actor, &actorPC, ci, cc, 1_000_000_000)

	// 3. Interrupt emitters & Age 18 transitions (uni_prep + cofund, apprenticeship, workforce).
	enqueueChildSecondaryTrackInterrupt(ctx, child1.ID)
	enqueueChildTeenCrossroadsInterrupt(ctx, child1.ID)
	if len(ws.PendingInterrupts) != 2 {
		t.Fatalf("expected 2 queued parenting milestone interrupts, got %d", len(ws.PendingInterrupts))
	}

	c1PC, _, _ := kernel.GetComponent[modern.PersonComponent](child1, comps, modern.CompPerson)
	processActiveChildAge18Transition(ctx, child1, &c1PC, ci, cc)
	if c1PC.EnrolledDegree != modern.DegreeBachelors || c1PC.EnrolledMajor == "" {
		t.Fatalf("expected Bachelors + major for high-edu uni_prep child, got deg=%q major=%q", c1PC.EnrolledDegree, c1PC.EnrolledMajor)
	}

	cTradePC, _, _ := kernel.GetComponent[modern.PersonComponent](childTrade, comps, modern.CompPerson)
	processActiveChildAge18Transition(ctx, childTrade, &cTradePC, ci, cc)
	if cTradePC.EnrolledDegree != modern.DegreeVocational {
		t.Fatalf("expected vocational enrollment for trade apprenticeship child, got %q", cTradePC.EnrolledDegree)
	}

	cWorkPC := modern.PersonComponent{ChildDev: &modern.ChildDevState{CrossroadsChoice: modern.CrossroadsWorkforce}}
	processActiveChildAge18Transition(ctx, childTrade, &cWorkPC, ci, cc)
	if cWorkPC.EnrolledDegree != "" {
		t.Fatalf("expected no uni enrollment for workforce_entry child, got %q", cWorkPC.EnrolledDegree)
	}

	// Shortfall fallback when actor cash is depleted.
	remBal := ws.Ledger.Balance(actor.ID, "usd")
	if remBal > 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, pool.ID, "usd", remBal, "test:drain", false)
	}
	actorPC.SelfElderCareMode = modern.SelfElderCareAssisted
	actorPC.ReciprocalCare = nil
	sys.applyV130ElderCareUpkeep(ctx, actor, &actorPC, ci, cc, 1_000_000_000)
	if modern.GetParentCareMode(actorPC, parent.ID) != modern.ParentCareHandsOn || actorPC.SelfElderCareMode != modern.SelfElderCareIndependent {
		t.Fatalf("expected shortfall fallback to hands_on/independent, got parent=%q self=%q",
			modern.GetParentCareMode(actorPC, parent.ID), actorPC.SelfElderCareMode)
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}
