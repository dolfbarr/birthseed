package household_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/household"
)

func TestApplyV0102StressTickOverloadPrisonFloorBreaksAndItemCap(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(55, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 30},
	})
	ws.ActiveActorID = actor.ID

	// Add commuter_car (-4) + solar_backup (-6) = -10 raw item stress -> capped at -5.0.
	_ = ws.Modifiers.Add(kernel.Modifier{ID: "item:car", EntityID: actor.ID, Stat: "core:stat:stress", Op: kernel.ModAdd, Value: -4})
	_ = ws.Modifiers.Add(kernel.Modifier{ID: "item:solar", EntityID: actor.ID, Stat: "core:stat:stress", Op: kernel.ModAdd, Value: -6})

	pc := modern.PersonComponent{
		AgeYears: 30, BandwidthCap: 100, BandwidthUsed: 130, StrainLevel: 2,
		LifestyleTier: modern.LifestyleModest,
	}
	in := modern.OngoingStressInput{
		AgeYears: 30, Employed: true, CareerRung: 3, LifestyleTier: modern.LifestyleModest, Focus: kernel.FocusGrindCareer,
	}
	ws.Clock.Tick = 1
	if err := household.ApplyV0102StressTick(
		&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg},
		actor, &pc, in, modern.PassiveStressBuffer{},
	); err != nil {
		t.Fatalf("ApplyV0102StressTick overload: %v", err)
	}
	if !pc.ChronicBurnout || pc.StrainLevel != 3 {
		t.Fatalf("expected ChronicBurnout triggered at StrainLevel 3, pc=%+v", pc)
	}
	effStress := ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:stress", actor.BaseStats["core:stat:stress"], 0, 100, true)
	diff := actor.BaseStats["core:stat:stress"] - effStress
	if diff < 4.99 || diff > 5.01 {
		t.Fatalf("expected item stress capped at -5.0 offset (base=%.2f eff=%.2f)", actor.BaseStats["core:stat:stress"], effStress)
	}

	// Tier 3 Crisis Collapse (>= 95): drops Stress -30, -8 HP, switches FocusRecover, adds CrisisAdaptation +0.35.
	ws.Modifiers.RemoveByID("item:car")
	ws.Modifiers.RemoveByID("item:solar")
	actor.BaseStats["core:stat:stress"] = 97
	actor.BaseStats["core:stat:health"] = 80
	pc.BandwidthUsed = 80
	ws.Clock.Tick = 2
	ws.Focus = kernel.FocusGrindCareer
	if err := household.ApplyV0102StressTick(
		&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg},
		actor, &pc, in, modern.PassiveStressBuffer{},
	); err != nil {
		t.Fatalf("ApplyV0102StressTick tier 3 break: %v", err)
	}
	if pc.LastStressBreakTier != 3 || ws.Focus != kernel.FocusRecover || pc.CrisisAdaptation < 0.30 || len(ws.PendingInterrupts) != 1 {
		t.Fatalf("expected Tier 3 crisis stabilization, tier=%d focus=%v adapt=%.2f intr=%+v", pc.LastStressBreakTier, ws.Focus, pc.CrisisAdaptation, ws.PendingInterrupts)
	}
	ws.PendingInterrupts = nil

	// Prison floor blocks FocusRecover from dropping stress below 62.0.
	actor.BaseStats["core:stat:stress"] = 63
	in.LegalStatus = modern.LegalStatusIncarcerated
	in.Focus = kernel.FocusRecover
	ws.Focus = kernel.FocusRecover
	for tick := kernel.Tick(3); tick <= 8; tick++ {
		ws.Clock.Tick = tick
		_ = household.ApplyV0102StressTick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}, actor, &pc, in, modern.PassiveStressBuffer{})
		if actor.BaseStats["core:stat:stress"] < 62.0 {
			t.Fatalf("expected prison non-suppressible floor >= 62.0 at tick %d, got %.2f", tick, actor.BaseStats["core:stat:stress"])
		}
	}
}

func TestHandlePersonDiedReliefEventsAndAutoDowngrade(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(66, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:stress": 35}})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 35, LifestyleTier: modern.LifestyleLuxury})

	spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Strength: 90, Symmetric: true})

	ws.Clock.Tick = 10
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	if err := household.HandlePersonDied(ctx, kernel.Event{
		Type:    modern.EventPersonDied,
		Payload: modern.PersonDiedPayload{PersonID: spouse.ID, AgeYears: 34, DeathCauseKey: modern.DeathCauseHealthFailure},
	}); err != nil {
		t.Fatalf("HandlePersonDied: %v", err)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if actor.BaseStats["core:stat:stress"] <= 50 || len(pc.ActiveTraumas) != 1 || len(ws.PendingInterrupts) != 1 {
		t.Fatalf("expected bereavement shock, trauma & mourning interrupt: stress=%.2f pc=%+v intr=%+v", actor.BaseStats["core:stat:stress"], pc, ws.PendingInterrupts)
	}

	// Contract payoff and EventReliefShock reduce stress cleanly & register afterglow.
	if err := household.HandleContractPaidOff(ctx, kernel.Event{
		Type:    modern.EventContractPaidOff,
		Payload: modern.ContractPaidOffPayload{ContractID: 1, PayerID: actor.ID, Kind: "mortgage", Resource: "usd"},
	}); err != nil {
		t.Fatalf("HandleContractPaidOff: %v", err)
	}
	if err := household.HandleReliefShock(ctx, kernel.Event{
		Type:    modern.EventReliefShock,
		Payload: modern.ReliefShockPayload{PersonID: actor.ID, Key: "promo", Shock: modern.ReliefShockPromotion()},
	}); err != nil {
		t.Fatalf("HandleReliefShock: %v", err)
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if len(pc.ActiveAfterglows) != 2 {
		t.Fatalf("expected 2 afterglows from mortgage payoff & promotion, got %+v", pc.ActiveAfterglows)
	}

	// Lifestyle auto-downgrade after 2 consecutive shortfalls: Ultra -> Luxury -> Comfortable -> Modest -> Frugal.
	pc.LifestyleTier = modern.LifestyleUltra
	pc.UpkeepShortfallStreak = 0
	if household.ApplyLifestyleShortfallAutoDowngrade(&pc) {
		t.Fatal("did not expect downgrade on 1st ultra shortfall")
	}
	if !household.ApplyLifestyleShortfallAutoDowngrade(&pc) || pc.LifestyleTier != modern.LifestyleLuxury {
		t.Fatalf("expected downgrade Ultra -> Luxury on 2nd shortfall, got %q", pc.LifestyleTier)
	}
	if household.ApplyLifestyleShortfallAutoDowngrade(&pc) {
		t.Fatal("did not expect downgrade on 1st shortfall")
	}
	if !household.ApplyLifestyleShortfallAutoDowngrade(&pc) || pc.LifestyleTier != modern.LifestyleComfortable {
		t.Fatalf("expected downgrade Luxury -> Comfortable on 2nd shortfall, got %q", pc.LifestyleTier)
	}
	household.ApplyLifestyleShortfallAutoDowngrade(&pc)
	household.ApplyLifestyleShortfallAutoDowngrade(&pc)
	if pc.LifestyleTier != modern.LifestyleModest {
		t.Fatalf("expected downgrade Comfortable -> Modest, got %q", pc.LifestyleTier)
	}
	household.ApplyLifestyleShortfallAutoDowngrade(&pc)
	household.ApplyLifestyleShortfallAutoDowngrade(&pc)
	if pc.LifestyleTier != modern.LifestyleFrugal {
		t.Fatalf("expected downgrade Modest -> Frugal, got %q", pc.LifestyleTier)
	}
	if household.ApplyLifestyleShortfallAutoDowngrade(&pc) {
		t.Fatal("expected already-frugal lifestyle not to downgrade on first shortfall")
	}
	if household.ApplyLifestyleShortfallAutoDowngrade(&pc) {
		t.Fatal("expected already-frugal lifestyle not to downgrade further")
	}
}

func TestV0102StressBreaksRecoveryNeglectAndGuardPaths(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(77, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 80, "core:stat:stress": 5, "modern:stat:efficiency": 1.0},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Modifiers.Add(kernel.Modifier{
		ID:       "burnout_debuff:2",
		EntityID: actor.ID,
		Stat:     "modern:stat:efficiency",
		Op:       kernel.ModAdd,
		Value:    -0.25,
	})

	pc := modern.PersonComponent{
		AgeYears:               30,
		BandwidthCap:           100,
		BandwidthUsed:          80,
		StrainLevel:            1,
		ChronicBurnout:         true,
		HealthNeglectUntilTick: 5,
		LifestyleTier:          modern.LifestyleModest,
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)

	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	// Non-recover with stress < EffectiveTarget rises upward, neglect decays health, and ChronicBurnout clears at StrainLevel 0 & effStress < 40.
	ws.Clock.Tick = 1
	ws.Focus = kernel.FocusGrindCareer
	inGrind := modern.OngoingStressInput{
		AgeYears: 30, Employed: true, CareerRung: 4, LifestyleTier: modern.LifestyleModest, Focus: kernel.FocusGrindCareer,
	}
	if err := household.ApplyV0102StressTick(ctx, actor, &pc, inGrind, modern.PassiveStressBuffer{}); err != nil {
		t.Fatalf("ApplyV0102StressTick upward OU + neglect: %v", err)
	}
	if actor.BaseStats["core:stat:stress"] <= 5.0 {
		t.Fatalf("expected stress to rise toward higher target, got %.2f", actor.BaseStats["core:stat:stress"])
	}
	if actor.BaseStats["core:stat:health"] >= 80.0 {
		t.Fatalf("expected HealthNeglectUntilTick to decay health, got %.2f", actor.BaseStats["core:stat:health"])
	}
	if pc.ChronicBurnout || pc.StrainLevel != 0 {
		t.Fatalf("expected ChronicBurnout cleared when StrainLevel==0 & effStress<40, burnout=%v strain=%d", pc.ChronicBurnout, pc.StrainLevel)
	}

	// FocusRecover with non-incarcerated stress = 50 > recoverFloor reduces stress cleanly and recovers health.
	actor.BaseStats["core:stat:stress"] = 50
	actor.BaseStats["core:stat:health"] = 75
	pc.HealthNeglectUntilTick = 0
	ws.Clock.Tick = 2
	ws.Focus = kernel.FocusRecover
	inRec := modern.OngoingStressInput{AgeYears: 30, Employed: true, LifestyleTier: modern.LifestyleModest, Focus: kernel.FocusRecover}
	if err := household.ApplyV0102StressTick(ctx, actor, &pc, inRec, modern.PassiveStressBuffer{}); err != nil {
		t.Fatalf("ApplyV0102StressTick recover: %v", err)
	}
	if actor.BaseStats["core:stat:stress"] >= 50.0 || actor.BaseStats["core:stat:health"] <= 75.0 {
		t.Fatalf("expected FocusRecover to reduce stress and recover health: stress=%.2f health=%.2f",
			actor.BaseStats["core:stat:stress"], actor.BaseStats["core:stat:health"])
	}

	// Non-recover with prison non-suppressible floor (62.0) clamps stress = 50 up to >= 62.0.
	actor.BaseStats["core:stat:stress"] = 50
	ws.Clock.Tick = 3
	ws.Focus = kernel.FocusGrindCareer
	inPrison := modern.OngoingStressInput{
		AgeYears: 30, LegalStatus: modern.LegalStatusIncarcerated, LifestyleTier: modern.LifestyleModest, Focus: kernel.FocusGrindCareer,
	}
	if err := household.ApplyV0102StressTick(ctx, actor, &pc, inPrison, modern.PassiveStressBuffer{}); err != nil {
		t.Fatalf("ApplyV0102StressTick prison floor: %v", err)
	}
	if actor.BaseStats["core:stat:stress"] < 62.0 {
		t.Fatalf("expected incarceration floor clamp >= 62.0, got %.2f", actor.BaseStats["core:stat:stress"])
	}

	// Stress Break Tier 1 (>= 55), pending-interrupt guard, and Tier 2 escalation (>= 78).
	actor.BaseStats["core:stat:stress"] = 60
	pc.LastStressBreakTick = 0
	pc.LastStressBreakTier = 0
	ws.PendingInterrupts = nil
	ws.Clock.Tick = 4
	inClean := modern.OngoingStressInput{AgeYears: 30, Employed: true, LifestyleTier: modern.LifestyleModest, Focus: kernel.FocusGrindCareer}
	if err := household.ApplyV0102StressTick(ctx, actor, &pc, inClean, modern.PassiveStressBuffer{}); err != nil {
		t.Fatalf("ApplyV0102StressTick tier 1 break: %v", err)
	}
	if pc.LastStressBreakTier != 1 || len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != modern.StoryletStressBreakTier1 {
		t.Fatalf("expected Tier 1 stress break interrupt, tier=%d intr=%+v", pc.LastStressBreakTier, ws.PendingInterrupts)
	}

	// Pending stress break guard suppresses duplicate interrupt on consecutive tick.
	ws.Clock.Tick = 5
	actor.BaseStats["core:stat:stress"] = 85
	_ = household.ApplyV0102StressTick(ctx, actor, &pc, inClean, modern.PassiveStressBuffer{})
	if len(ws.PendingInterrupts) != 1 || pc.LastStressBreakTier != 1 {
		t.Fatalf("expected pending stress break guard to skip duplicate evaluation, intr=%d tier=%d", len(ws.PendingInterrupts), pc.LastStressBreakTier)
	}

	// Clearing pending interrupt allows escalation to Tier 2 (>= 78).
	ws.PendingInterrupts = nil
	actor.BaseStats["core:stat:stress"] = 82
	ws.Clock.Tick = 6
	_ = household.ApplyV0102StressTick(ctx, actor, &pc, inClean, modern.PassiveStressBuffer{})
	if pc.LastStressBreakTier != 2 || len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != modern.StoryletStressBreakTier2 {
		t.Fatalf("expected Tier 2 escalation, tier=%d intr=%+v", pc.LastStressBreakTier, ws.PendingInterrupts)
	}
	ws.PendingInterrupts = nil

	// HandlePersonDied guard paths + non-primary kin RelFriend (records chronicle & trauma without mourning interrupt).
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
	if err := household.HandlePersonDied(ctx, kernel.Event{Type: modern.EventPersonDied, Payload: "invalid"}); err != nil {
		t.Fatalf("HandlePersonDied bad payload: %v", err)
	}
	if err := household.HandlePersonDied(ctx, kernel.Event{Type: modern.EventPersonDied, Payload: modern.PersonDiedPayload{PersonID: actor.ID, AgeYears: 30}}); err != nil {
		t.Fatalf("HandlePersonDied self: %v", err)
	}
	stranger := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	if err := household.HandlePersonDied(ctx, kernel.Event{Type: modern.EventPersonDied, Payload: modern.PersonDiedPayload{PersonID: stranger.ID, AgeYears: 30}}); err != nil {
		t.Fatalf("HandlePersonDied stranger: %v", err)
	}
	friend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: friend.ID, Kind: kernel.RelFriend, Strength: 75, Symmetric: true})
	stressBeforeFriend := actor.BaseStats["core:stat:stress"]
	ws.Clock.Tick = 7
	if err := household.HandlePersonDied(ctx, kernel.Event{Type: modern.EventPersonDied, Payload: modern.PersonDiedPayload{PersonID: friend.ID, AgeYears: 30}}); err != nil {
		t.Fatalf("HandlePersonDied friend: %v", err)
	}
	if actor.BaseStats["core:stat:stress"] <= stressBeforeFriend || len(ws.PendingInterrupts) != 0 {
		t.Fatalf("expected friend bereavement stress without mourning interrupt: before=%.2f after=%.2f intr=%d",
			stressBeforeFriend, actor.BaseStats["core:stat:stress"], len(ws.PendingInterrupts))
	}

	// Guard paths on HandleContractPaidOff & HandleReliefShock.
	_ = household.HandleContractPaidOff(ctx, kernel.Event{Type: modern.EventContractPaidOff, Payload: "bad"})
	_ = household.HandleContractPaidOff(ctx, kernel.Event{Type: modern.EventContractPaidOff, Payload: modern.ContractPaidOffPayload{PayerID: 99999}})
	_ = household.HandleReliefShock(ctx, kernel.Event{Type: modern.EventReliefShock, Payload: "bad"})
	_ = household.HandleReliefShock(ctx, kernel.Event{Type: modern.EventReliefShock, Payload: modern.ReliefShockPayload{PersonID: 0}})
	_ = household.HandleReliefShock(ctx, kernel.Event{Type: modern.EventReliefShock, Payload: modern.ReliefShockPayload{PersonID: 99999}})

	// Repeatable-channel ApplyReliefShock exercises IncrementReliefUsage, HalfLife <= 0 fallback, and afterglow clamping.
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	actor.BaseStats["core:stat:stress"] = 50
	hobbyShock := modern.ReliefEventShock{
		ID:             "hobby_break",
		Channel:        "hobby",
		ImmediateDelta: -8.0,
		AfterglowPeak:  -10.0,
		HalfLifeMonths: 0,
		MaxMonths:      4,
		DRAlpha:        0.4,
		DRGamma:        1.2,
		DRFloor:        0.35,
		Source:         kernel.NewTextRef("modern.delta.stress", nil),
	}
	household.ApplyReliefShock(ctx, actor, &pc, hobbyShock)
	bigAfterglowShock := hobbyShock
	bigAfterglowShock.ID = "retreat_break"
	bigAfterglowShock.AfterglowPeak = -10.0
	household.ApplyReliefShock(ctx, actor, &pc, bigAfterglowShock)
	if pc.MonthlyRepeatableReliefUsed <= 0 || len(pc.ReliefUsage) == 0 || len(pc.ActiveAfterglows) != 2 {
		t.Fatalf("expected repeatable relief usage and stacked afterglows, used=%.2f usage=%+v afterglows=%+v",
			pc.MonthlyRepeatableReliefUsed, pc.ReliefUsage, pc.ActiveAfterglows)
	}
}
