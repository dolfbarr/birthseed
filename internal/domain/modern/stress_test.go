package modern_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestTraumaExponentialDecaySaturationAndUpsert(t *testing.T) {
	t.Parallel()

	tr := modern.StressTrauma{
		ID:            "grief:spouse:42",
		Kind:          "bereavement",
		InitialLoad:   22.0,
		HalfLifeMo:    6.0,
		StartTick:     10,
		ExpiresTick:   28,
		BWPenalty:     8,
		BWExpiresTick: 13,
	}
	if got := tr.CurrentLoad(10); math.Abs(got-22.0) > 1e-6 {
		t.Fatalf("expected full InitialLoad at StartTick, got %.4f", got)
	}
	if got := tr.CurrentLoad(16); math.Abs(got-11.0) > 1e-3 {
		t.Fatalf("expected half-life decay to 11.0 at StartTick+6, got %.4f", got)
	}
	if got := tr.CurrentLoad(28); got != 0 {
		t.Fatalf("expected 0 at ExpiresTick, got %.4f", got)
	}

	// 4 simultaneous heavy traumas must saturate strictly below 42.0 and cap BW penalty at 20.
	heavy := []modern.StressTrauma{
		{ID: "z", InitialLoad: 26, HalfLifeMo: 9, StartTick: 1, ExpiresTick: 25, BWPenalty: 10, BWExpiresTick: 5},
		{ID: "a", InitialLoad: 22, HalfLifeMo: 6, StartTick: 1, ExpiresTick: 19, BWPenalty: 8, BWExpiresTick: 5},
		{ID: "b", InitialLoad: 16, HalfLifeMo: 4, StartTick: 1, ExpiresTick: 13, BWPenalty: 8, BWExpiresTick: 5},
		{ID: "c", InitialLoad: 16, HalfLifeMo: 5, StartTick: 1, ExpiresTick: 16, BWPenalty: 6, BWExpiresTick: 5},
	}
	amb, bwPen := modern.EffectiveTraumaLoad(heavy, 2)
	if amb <= 30.0 || amb >= 42.0 {
		t.Fatalf("expected saturated trauma ambient in (30, 42), got %.3f", amb)
	}
	if bwPen != 20 {
		t.Fatalf("expected trauma BW penalty capped at 20, got %d", bwPen)
	}

	// UpsertTrauma sorts by ID and prunes expired items.
	upserted := modern.UpsertTrauma(heavy, modern.StressTrauma{ID: "a", InitialLoad: 5, StartTick: 15, ExpiresTick: 25}, 18)
	if len(upserted) != 2 || upserted[0].ID != "a" || upserted[1].ID != "z" {
		t.Fatalf("expected pruned & sorted traumas [a, z], got %+v", upserted)
	}
}

func TestCrisisAdaptationAndConvexOverload(t *testing.T) {
	t.Parallel()

	inn := modern.DefaultInnateAttributes()
	if got := modern.BandwidthOverloadStress(100, 100, inn, nil, 0); got != 0 {
		t.Fatalf("expected 0 overload at BWUsed == BWCap, got %.3f", got)
	}
	s5 := modern.BandwidthOverloadStress(105, 100, inn, nil, 0)
	s30 := modern.BandwidthOverloadStress(130, 100, inn, nil, 0)
	s90 := modern.BandwidthOverloadStress(190, 100, inn, nil, 0)
	if s5 <= 1.5 || s30 <= 6.0 || s90 != 14.5 {
		t.Fatalf("unexpected convex overload curve values: e5=%.3f e30=%.3f e90=%.3f", s5, s30, s90)
	}
	dampShock := modern.StressEventShock(32.0, inn, nil, 0.35)
	if math.Abs(dampShock-20.8) > 1e-6 {
		t.Fatalf("expected 35%% dampened +32 shock = 20.8, got %.3f", dampShock)
	}
	if got := modern.StressEventShock(-5.0, inn, nil, 0.5); got != -5.0 {
		t.Fatalf("expected negative shock passed through unchanged, got %.3f", got)
	}
}

func TestChildBurdenUpkeepAndOngoingStressLoad(t *testing.T) {
	t.Parallel()

	// USDA sibling discounts & preschool OECD subsidies.
	nycWage := kernel.Amount(680_000) // $6,800/mo
	infCost := modern.ComputeChildUpkeepMonthly(nycWage, []int{6}, "USA", modern.ChildCareFamily)
	// 0.22 * 6800 = $1,496 = 149_600
	if infCost != 149_600 {
		t.Fatalf("expected NYC 1 infant upkeep 149600, got %d", infCost)
	}
	deuInf := modern.ComputeChildUpkeepMonthly(kernel.Amount(410_000), []int{6}, "DEU", modern.ChildCareFamily)
	// 0.22 * 0.65 * 4100 = 586.30 => 58630
	if deuInf != 58_630 {
		t.Fatalf("expected Berlin 0.65x subsidized infant upkeep 58630, got %d", deuInf)
	}
	// Multi-child + nanny check
	twoKids := modern.ComputeChildUpkeepMonthly(nycWage, []int{48, 12}, "USA", modern.ChildCareDaycare)
	if twoKids <= infCost {
		t.Fatalf("expected two kids + daycare > single infant, got %d vs %d", twoKids, infCost)
	}

	// Child parenting BW/stress: newborn peak, single-parent amplification, grandparent/daycare/nanny mitigation.
	dualBW, dualStr := modern.ComputeChildBurden([]int{2}, false, false, modern.ChildCareFamily)
	if dualBW != 18 || math.Abs(dualStr-11.0) > 1e-6 {
		t.Fatalf("expected newborn dual-parent (18 BW, 11.0 stress), got (%d, %.2f)", dualBW, dualStr)
	}
	spBW, spStr := modern.ComputeChildBurden([]int{2}, true, false, modern.ChildCareFamily)
	if spBW <= dualBW || spStr <= dualStr {
		t.Fatalf("expected single parent > dual parent burden: (%d,%.2f) vs (%d,%.2f)", spBW, spStr, dualBW, dualStr)
	}
	gpBW, gpStr := modern.ComputeChildBurden([]int{2, 48}, false, true, modern.ChildCareNanny)
	if gpBW >= dualBW || gpStr > 36.0 {
		t.Fatalf("expected grandparent+nanny mitigation: bw=%d str=%.2f", gpBW, gpStr)
	}

	// OngoingStressLoad: Hybrid FT job + self-managed biz + FocusRecover still overloads BWCap=100.
	out := modern.OngoingStressLoad(modern.OngoingStressInput{
		AgeYears:            32,
		Employed:            true,
		CareerRung:          3,
		SelfManagedBizCount: 1,
		LifestyleTier:       modern.LifestyleModest,
		Focus:               kernel.FocusRecover,
	})
	// BW sum in household = 15 (base) + 46 (job) + 5 (modest) + 5 (recover) + 32 (biz) + 10 (switch) = 113 BW!
	totalAux := out.BusinessBW + out.ConcurrentSwitchBW
	if out.BusinessBW != 32 || out.ConcurrentSwitchBW != 10 {
		t.Fatalf("expected BusinessBW=32 SwitchBW=10, got (%d, %d) total=%d", out.BusinessBW, out.ConcurrentSwitchBW, totalAux)
	}
	if out.WorkLifeAmbient < 45.0 {
		t.Fatalf("expected high WorkLifeAmbient for Job+SelfBiz, got %.2f", out.WorkLifeAmbient)
	}

	// Prison non-suppressible floor >= 62.0 even with FocusRecover.
	prisonOut := modern.OngoingStressLoad(modern.OngoingStressInput{
		AgeYears:      35,
		LegalStatus:   modern.LegalStatusIncarcerated,
		LifestyleTier: modern.LifestyleFrugal,
		Focus:         kernel.FocusRecover,
	})
	if prisonOut.NonSuppressibleFloor < 62.0 || prisonOut.EffectiveTarget < 62.0 {
		t.Fatalf("expected prison floor >= 62.0, got floor=%.2f target=%.2f", prisonOut.NonSuppressibleFloor, prisonOut.EffectiveTarget)
	}

	// Bereavement bond scaling for spouse vs weak friend.
	acuteSp, trSp := modern.BereavementShockParams(kernel.RelSpouse, 40, 40, 20, 10, 5)
	if math.Abs(acuteSp-32*0.70) > 1e-6 || trSp.ExpiresTick != 28 {
		t.Fatalf("expected RelSpouse floor bondFactor=0.70 => 22.4, got %.3f tr=%+v", acuteSp, trSp)
	}
	acuteWeak, _ := modern.BereavementShockParams(kernel.RelFriend, 30, 30, 35, 10, 6)
	if acuteWeak != 0 {
		t.Fatalf("expected casual friend (<50 strength) 0 bereavement shock, got %.2f", acuteWeak)
	}
}
