package social_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestAffairDiscoveryAndCivicScandalInterrupts(t *testing.T) {
	t.Parallel()

	ws, reg, sys, actorID, spouseID, cityA, _ := setupSocialConflictFixture(t, 78122)
	actor := ws.Entities.Get(actorID)
	actor.BaseStats["core:stat:stress"] = 85
	actor.BaseStats["core:stat:reputation"] = 78
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	apc.BandwidthUsed = 125
	apc.BandwidthCap = 100
	apc.LifestyleTier = modern.LifestyleLuxury
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, apc)

	// Spouse with high suspicion risk & active strain.
	spouse := ws.Entities.Get(spouseID)
	spc, _, _ := kernel.GetComponent[modern.PersonComponent](spouse, reg, modern.CompPerson)
	spc.Traits = []string{modern.TraitCurious}
	_ = kernel.SetComponent(spouse, reg, modern.CompPerson, spc)
	ws.Graph.Add(kernel.Relation{
		From: actorID, To: spouseID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 60,
		Tags: []string{modern.StageMarried},
		Meta: map[string]float64{modern.MetaRomance: 40, modern.MetaStrain: 72, modern.MetaCompatibility: 60},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		HouseholdFinanceMode: modern.FinanceModeJointPool,
	})

	// Secret affair with workplace contact who is pregnant.
	lover := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 20}})
	_ = kernel.SetComponent(lover, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 27, ResidenceCountryID: apc.ResidenceCountryID, ResidenceCityID: cityA,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
		PregnancyMonthsLeft: 4, PregnancyPartnerID: actorID, PregnancyFetusCount: 1, PregnancyConfirmed: true,
	})
	ws.Graph.Add(kernel.Relation{
		From: actorID, To: lover.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 65,
		Tags: []string{modern.StageSteadyNonMarital, "rel_mode:" + modern.RelModeAffairSecret, "origin:" + modern.OriginWorkplace},
		Meta: map[string]float64{modern.MetaRomance: 72, modern.MetaSuspicionActive: 1},
	})

	bus := kernel.NewEventBus()
	foundDiscovery := false
	foundScandal := false
	for tick := kernel.Tick(1); tick <= 60; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
			t.Fatalf("social tick %d: %v", tick, err)
		}
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == modern.StoryletAffairDiscovery {
				foundDiscovery = true
				if intr.SecondaryTargetID != lover.ID {
					t.Fatalf("expected SecondaryTargetID=%d, got %d", lover.ID, intr.SecondaryTargetID)
				}
			}
			if intr.StoryletID == modern.StoryletCivicAffairScandal {
				foundScandal = true
			}
		}
		if foundDiscovery && foundScandal {
			break
		}
	}
	if !foundDiscovery || !foundScandal {
		t.Fatalf("expected both affair discovery (%v) and civic scandal (%v) within 60 ticks", foundDiscovery, foundScandal)
	}
}

func TestPolyJealousyCommonLawUpgradeAndFlingFade(t *testing.T) {
	t.Parallel()

	ws, reg, sys, actorID, partnerID, cityA, _ := setupSocialConflictFixture(t, 78222)
	actor := ws.Entities.Get(actorID)
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	// Switch country to CAN (common-law recognized).
	coEnt := ws.Entities.Get(apc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](coEnt, reg, modern.CompCountry)
	cc.ISO3 = "CAN"
	_ = kernel.SetComponent(coEnt, reg, modern.CompCountry, cc)

	// Partner A: cohabiting since tick 1, neglected quality time -> poly primary.
	relA := ws.Graph.Add(kernel.Relation{
		From: actorID, To: partnerID, Kind: kernel.RelPartner, Symmetric: true, Strength: 70,
		CreatedAt: 1,
		Tags:      []string{modern.StageCohabiting, "rel_mode:" + modern.RelModePolyPrimary},
		Meta: map[string]float64{
			modern.MetaStageSince:      1,
			modern.MetaStrain:          44,
			modern.MetaLastQualityTick: 1,
			modern.MetaPolyComfort:     40,
		},
	})

	// Partner B: poly secondary recently pampered.
	partnerB := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 15}})
	_ = kernel.SetComponent(partnerB, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, ResidenceCountryID: apc.ResidenceCountryID, ResidenceCityID: cityA,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
	})
	ws.Graph.Add(kernel.Relation{
		From: actorID, To: partnerB.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 75,
		CreatedAt: 1,
		Tags:      []string{modern.StageSteadyNonMarital, "rel_mode:" + modern.RelModePolyPartner},
		Meta: map[string]float64{
			modern.MetaLastQualityTick: 22,
			modern.MetaPolyComfort:     70,
		},
	})

	// Two casual flings: one childless old fling (should fade on quarterly check), one protected by pregnancy (must survive).
	flingOld := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(flingOld, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 25, ResidenceCountryID: apc.ResidenceCountryID, ResidenceCityID: cityA, BiologicalSex: modern.BioSexFemale,
	})
	ws.Graph.Add(kernel.Relation{
		From: actorID, To: flingOld.ID, Kind: kernel.RelFling, Symmetric: true, Strength: 35, CreatedAt: 1,
		Meta: map[string]float64{modern.MetaLastInteractTick: 1},
	})
	flingProtected := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(flingProtected, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 26, ResidenceCountryID: apc.ResidenceCountryID, ResidenceCityID: cityA, BiologicalSex: modern.BioSexFemale,
		PregnancyMonthsLeft: 5, PregnancyPartnerID: actorID, PregnancyFetusCount: 1, PregnancyConfirmed: true,
	})
	ws.Graph.Add(kernel.Relation{
		From: actorID, To: flingProtected.ID, Kind: kernel.RelFling, Symmetric: true, Strength: 40, CreatedAt: 1,
		Meta: map[string]float64{modern.MetaLastInteractTick: 1},
	})

	bus := kernel.NewEventBus()
	// Run tick 24: triggers poly jealousy check-in while common-law threshold is 25.
	ws.Clock.Tick = 24
	ws.PendingInterrupts = nil
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("tick 24: %v", err)
	}
	foundPolyJealousy := false
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == modern.StoryletPolyJealousyCheckin {
			foundPolyJealousy = true
		}
	}
	if !foundPolyJealousy {
		t.Fatalf("expected StoryletPolyJealousyCheckin at tick 24, got %+v", ws.PendingInterrupts)
	}
	if len(ws.Graph.FindBetween(actorID, flingOld.ID, kernel.RelFling)) != 0 {
		t.Fatalf("expected childless idle RelFling to be pruned on quarterly boundary tick 24")
	}
	if len(ws.Graph.FindBetween(actorID, flingProtected.ID, kernel.RelFling)) != 1 {
		t.Fatalf("expected pregnant RelFling NOT to be pruned")
	}

	// Advance to tick 25 (with strain cooled below dispute threshold): triggers >= 24m common-law recognition upgrade in CAN.
	ws.Graph.Get(relA.ID).Meta[modern.MetaStrain] = 10
	ws.Clock.Tick = 25
	ws.PendingInterrupts = nil
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("tick 25: %v", err)
	}
	updatedRelA := ws.Graph.Get(relA.ID)
	if modern.RelationStage(updatedRelA) != modern.StageCohabitingCommon || !modern.HasRelationTag(updatedRelA, "common_law_recognized") {
		t.Fatalf("expected common_law upgrade & tag at tick 25, got stage=%s tags=%v", modern.RelationStage(updatedRelA), updatedRelA.Tags)
	}
	foundCommonLawNote := false
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == modern.StoryletCommonLawRecognition {
			foundCommonLawNote = true
		}
	}
	if !foundCommonLawNote {
		t.Fatalf("expected StoryletCommonLawRecognition interrupt at tick 25, got %+v", ws.PendingInterrupts)
	}
}

func TestUnplannedConceptionPregnancyLockAndDeliveryV122(t *testing.T) {
	t.Parallel()

	ws, reg, sys, actorID, partnerID, cityA, _ := setupSocialConflictFixture(t, 78322)
	// Make actor fertile BioSexFemale (age 24) with LARC expired at tick 1 -> cleared cleanly!
	actor := ws.Entities.Get(actorID)
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	apc.AgeYears = 24
	apc.BiologicalSex = modern.BioSexFemale
	apc.GenderIdentity = modern.GenderWoman
	apc.ContraceptionStance = modern.ContraceptionLARC
	apc.ContraceptionExpiresTick = 1
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, apc)
	_ = ws.Ledger.Mint(0, actorID, "usd", 5_000_000, "actor_delivery_cash")

	// Partner A is fertile BioSexMale fling.
	partnerA := ws.Entities.Get(partnerID)
	ppc, _, _ := kernel.GetComponent[modern.PersonComponent](partnerA, reg, modern.CompPerson)
	ppc.AgeYears = 26
	ppc.BiologicalSex = modern.BioSexMale
	ppc.GenderIdentity = modern.GenderMan
	ppc.ContraceptionStance = modern.ContraceptionNone
	_ = kernel.SetComponent(partnerA, reg, modern.CompPerson, ppc)
	_ = kernel.SetComponent(partnerA, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 99, MonthlySalary: 600_000})

	ws.Graph.Add(kernel.Relation{
		From: actorID, To: partnerID, Kind: kernel.RelFling, Symmetric: true, Strength: 55, CreatedAt: 1,
		Tags: []string{modern.StageCasual},
	})

	// Second fertile male partner (to test pregnancy lock preventing superfetation).
	partnerB := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(partnerB, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 27, ResidenceCountryID: apc.ResidenceCountryID, ResidenceCityID: cityA,
		BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, ContraceptionStance: modern.ContraceptionNone,
	})
	ws.Graph.Add(kernel.Relation{
		From: actorID, To: partnerB.ID, Kind: kernel.RelFling, Symmetric: true, Strength: 50, CreatedAt: 1,
		Tags: []string{modern.StageCasual},
	})

	bus := kernel.NewEventBus()
	// Run until unplanned conception happens (explicit ContraceptionNone after tick 1 resets LARC).
	var conceivedTick kernel.Tick
	var firstFather kernel.EntityID
	for tick := kernel.Tick(1); tick <= 120; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		curAPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if curAPC.ContraceptionStance != modern.ContraceptionNone {
			t.Fatalf("expected expired LARC cleared on tick %d, got %s", tick, curAPC.ContraceptionStance)
		}
		if curAPC.PregnancyMonthsLeft > 0 {
			conceivedTick = tick
			firstFather = curAPC.PregnancyPartnerID
			break
		}
	}
	if conceivedTick == 0 || firstFather == 0 {
		t.Fatalf("expected unplanned conception within 120 ticks with ContraceptionNone")
	}

	// Next tick = Month 2 confirmation -> PregnancyConfirmed & casual_pregnancy_crossroads.
	ws.Clock.Tick = conceivedTick + 1
	ws.PendingInterrupts = nil
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("month 2 tick: %v", err)
	}
	curAPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if !curAPC.PregnancyConfirmed || curAPC.PregnancyMonthsLeft != 8 || curAPC.PregnancyPartnerID != firstFather {
		t.Fatalf("expected confirmed month-2 pregnancy with father %d, got %+v", firstFather, curAPC)
	}
	foundCrossroads := false
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == modern.StoryletCasualPregnancyCrossroads {
			foundCrossroads = true
		}
	}
	if !foundCrossroads {
		t.Fatalf("expected StoryletCasualPregnancyCrossroads at Month 2, got %+v", ws.PendingInterrupts)
	}

	// Mark pending_child_support & custody:joint on father edge, verify lock across remaining ticks -> birth + support contract!
	for _, eid := range ws.Graph.FindBetween(actorID, firstFather, kernel.RelFling) {
		rel := ws.Graph.Get(eid)
		modern.SetRelationTag(rel, "pending_child_support")
		modern.SetRelationTag(rel, "custody:joint")
	}
	cashBefore := ws.Ledger.Balance(actorID, "usd")
	var deliveryTick kernel.Tick
	for tick := conceivedTick + 2; tick <= conceivedTick+15; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
			t.Fatalf("gestation tick %d: %v", tick, err)
		}
		afterPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if afterPC.PregnancyPartnerID != 0 && afterPC.PregnancyPartnerID != firstFather {
			t.Fatalf("superfetation bug: pregnancy partner changed from %d to %d", firstFather, afterPC.PregnancyPartnerID)
		}
		if afterPC.PregnancyMonthsLeft == 0 {
			deliveryTick = tick
			break
		}
	}
	if deliveryTick == 0 {
		t.Fatalf("expected delivery within 9 months")
	}
	afterBirthPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if afterBirthPC.PostpartumCooldownUntilTick != deliveryTick+3 {
		t.Fatalf("expected PostpartumCooldownUntilTick=%d, got %d", deliveryTick+3, afterBirthPC.PostpartumCooldownUntilTick)
	}
	if len(ws.Graph.Outgoing(actorID, kernel.RelChild)) == 0 {
		t.Fatalf("expected at least 1 newborn RelChild edge after delivery")
	}
	if ws.Ledger.Balance(actorID, "usd") >= cashBefore {
		t.Fatalf("expected hospital delivery OOP fee deducted from actor cash")
	}
	hasChildSupport := false
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Kind == "child_support" && c.Active && c.Payer == firstFather && c.Payee == actorID {
			hasChildSupport = true
		}
	}
	if !hasChildSupport {
		t.Fatalf("expected active child_support contract with father=%d payee=%d", firstFather, actorID)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed after delivery: %v", err)
	}

	// Early mid-pregnancy marriage friction interrupt check.
	midSpouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(midSpouse, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 29, ResidenceCountryID: apc.ResidenceCountryID, ResidenceCityID: cityA,
	})
	ws.Graph.Add(kernel.Relation{
		From: actorID, To: midSpouse.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 60,
		CreatedAt: deliveryTick + 1,
		Tags:      []string{modern.StageMarried, "origin:mid_pregnancy"},
		Meta:      map[string]float64{modern.MetaStageSince: float64(deliveryTick + 1), modern.MetaStrain: 30},
	})
	ws.Clock.Tick = deliveryTick + 2
	ws.PendingInterrupts = nil
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
		t.Fatalf("early marriage friction tick: %v", err)
	}
	foundEarlyFriction := false
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == modern.StoryletRomanceEarlyMarriageFriction {
			foundEarlyFriction = true
		}
	}
	if !foundEarlyFriction {
		t.Fatalf("expected StoryletRomanceEarlyMarriageFriction for origin:mid_pregnancy spouse")
	}

	// Non-actor female fling pregnancy (male actor) delivery & child_support check (covers gid != actor.ID).
	wsMale, regM, sysM, mActorID, mPartnerID, _, _ := setupSocialConflictFixture(t, 78422)
	mActor := wsMale.Entities.Get(mActorID)
	_ = kernel.SetComponent(mActor, regM, modern.CompCareer, modern.CareerComponent{EmployerID: 99, MonthlySalary: 500_000})
	_ = wsMale.Ledger.Mint(0, mActorID, "usd", 5_000_000, "male_actor_init")
	mPartner := wsMale.Entities.Get(mPartnerID)
	mpc, _, _ := kernel.GetComponent[modern.PersonComponent](mPartner, regM, modern.CompPerson)
	mpc.PregnancyMonthsLeft = 1
	mpc.PregnancyPartnerID = mActorID
	mpc.PregnancyFetusCount = 1
	mpc.PregnancyConfirmed = true
	_ = kernel.SetComponent(mPartner, regM, modern.CompPerson, mpc)
	wsMale.Graph.Add(kernel.Relation{
		From: mActorID, To: mPartnerID, Kind: kernel.RelFling, Symmetric: true, Strength: 50,
		Tags: []string{modern.StageCasual, "pending_child_support"},
	})
	wsMale.Clock.Tick = 1
	if err := sysM.Tick(&kernel.TickContext{State: wsMale, Bus: kernel.NewEventBus(), Components: regM}); err != nil {
		t.Fatalf("non-actor delivery tick: %v", err)
	}
	hasPayerSupport := false
	for _, c := range wsMale.Contracts.ActiveOutflows() {
		if c.Kind == "child_support" && c.Active && c.Payer == mActorID && c.Payee == mPartnerID {
			hasPayerSupport = true
		}
	}
	if !hasPayerSupport {
		t.Fatalf("expected male actor to owe child_support when pregnant fling partner delivers")
	}
}
