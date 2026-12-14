package modern_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestDiminishingReturnsAfterglowsAndMonthlyCaps(t *testing.T) {
	t.Parallel()

	// 1. Monotonic diminishing returns with floor.
	prev := modern.DiminishingReturnsFactor(0, 0.45, 1.25, 0.15)
	if prev != 1.0 {
		t.Fatalf("expected DR(0)=1.0, got %.4f", prev)
	}
	for load := 1.0; load <= 8.0; load++ {
		cur := modern.DiminishingReturnsFactor(load, 0.45, 1.25, 0.15)
		if cur > prev || cur < 0.15 {
			t.Fatalf("DR non-monotonic or below floor at load %.0f: cur=%.4f prev=%.4f", load, cur, prev)
		}
		prev = cur
	}
	if floor := modern.DiminishingReturnsFactor(50, 0.45, 1.25, 0.15); floor != 0.15 {
		t.Fatalf("expected DR floor 0.15 at extreme load, got %.4f", floor)
	}

	// 2. Per-tick repeatable (10.0) & global (22.0) caps.
	repRes := modern.ComputeEffectiveRelief(modern.ReliefEventShock{
		ID:             "social:deepen",
		Channel:        "social_bond",
		ImmediateDelta: -8.0,
		AfterglowPeak:  -6.0,
	}, 0, 7.0, 7.0)
	if math.Abs(repRes.AppliedImmediate-(-3.0)) > 1e-6 {
		t.Fatalf("expected repeatable cap to clamp remaining relief to -3.0, got %.3f", repRes.AppliedImmediate)
	}

	milRes := modern.ComputeEffectiveRelief(modern.ReliefShockMarriage(false), 0, 0, 20.0)
	if math.Abs(milRes.AppliedImmediate-(-2.0)) > 1e-6 {
		t.Fatalf("expected global cap to clamp remaining relief to -2.0, got %.3f", milRes.AppliedImmediate)
	}

	// 3. Afterglow exponential decay, pruning < 0.25, and MaxStackedAfterglow (-16.0) cap.
	glows := []modern.ActiveAfterglow{
		{ID: "a", CurrentOffset: -10.0, HalfLifeMonths: 2.0, ExpiresAt: 10},
		{ID: "b", CurrentOffset: -10.0, HalfLifeMonths: 2.0, ExpiresAt: 10},
		{ID: "c", CurrentOffset: -10.0, HalfLifeMonths: 2.0, ExpiresAt: 10},
		{ID: "tiny", CurrentOffset: -0.20, HalfLifeMonths: 2.0, ExpiresAt: 10},
		{ID: "exp", CurrentOffset: -8.0, HalfLifeMonths: 2.0, ExpiresAt: 5},
	}
	nextGlows, netOff := modern.DecayAfterglows(glows, 5)
	if len(nextGlows) != 3 {
		t.Fatalf("expected 3 surviving afterglows after pruning tiny & expired, got %d (%+v)", len(nextGlows), nextGlows)
	}
	if netOff != modern.MaxStackedAfterglow {
		t.Fatalf("expected stacked afterglow capped at %.1f, got %.3f", modern.MaxStackedAfterglow, netOff)
	}
}

func TestPassiveStressBufferFloorAndTraitModifiers(t *testing.T) {
	t.Parallel()

	buf := modern.PassiveStressBuffer{
		PartnerAtten:  0.10,
		SocialAtten:   0.08,
		HobbyAtten:    0.11,
		PetAtten:      0.05,
		HousingAtten:  0.04,
		TherapyAtten:  0.10,
		TraitAtten:    0.15,
		MainEffectSum: 2.40,
	}
	if mult := buf.BufferMult(); mult != modern.MinStressorBufferMult {
		t.Fatalf("expected BufferMult hard-floored at %.2f, got %.4f", modern.MinStressorBufferMult, mult)
	}
	if main := buf.CappedMainEffect(); main != modern.MaxMonthlyPassiveMainEffect {
		t.Fatalf("expected CappedMainEffect capped at %.2f, got %.4f", modern.MaxMonthlyPassiveMainEffect, main)
	}

	rec := modern.EffectiveStressRecoverMult(
		modern.InnateAttributes{Willpower: 16},
		[]string{modern.CongCalm},
		[]string{modern.EarnedResilient, modern.EarnedDisciplined},
		[]string{modern.CopingJournaling, modern.CopingExerciseOutlet},
	)
	if rec < 1.35 || rec > 1.50 {
		t.Fatalf("expected boosted recovery mult within [1.35, 1.50], got %.3f", rec)
	}
	att := modern.TraitStressAttenuation(
		[]string{modern.EarnedResilient, modern.EarnedAthletic},
		[]string{modern.CopingConfidant},
		true,
	)
	if math.Abs(att-0.17) > 1e-6 {
		t.Fatalf("expected TraitStressAttenuation=0.17, got %.4f", att)
	}

	// Relief usage decay/increment canonical sort.
	usage, prev := modern.IncrementReliefUsage(nil, "vacation")
	if prev != 0 || modern.ChannelLoad(usage, "vacation") != 1.0 {
		t.Fatalf("unexpected IncrementReliefUsage initial result: prev=%.2f usage=%+v", prev, usage)
	}
	decayed := modern.DecayReliefUsage(usage, 0.80)
	if math.Abs(modern.ChannelLoad(decayed, "vacation")-0.80) > 1e-6 {
		t.Fatalf("expected decayed load 0.80, got %+v", decayed)
	}

	// Smoke check all milestone constructors return valid negative deltas and sources.
	shocks := []modern.ReliefEventShock{
		modern.ReliefShockMarriage(true),
		modern.ReliefShockChildBirth(3),
		modern.ReliefShockReEmployment(8, false),
		modern.ReliefShockReEmployment(0, true),
		modern.ReliefShockPromotion(),
		modern.ReliefShockDegreeGraduated(modern.DegreePhD),
		modern.ReliefShockDebtPaidOff("mortgage"),
		modern.ReliefShockBizProfitMilestone(),
		modern.ReliefShockBizSuccessfulExit(true),
		modern.ReliefShockTrialAcquittal(),
		modern.ReliefShockTrustUnlocked(),
	}
	for _, s := range shocks {
		if s.ImmediateDelta >= 0 || s.Source.Key == "" {
			t.Fatalf("invalid shock constructor %+v", s)
		}
	}
}

func TestReliefUsageMultipleChannelsAndUpsertAfterglow(t *testing.T) {
	t.Parallel()

	var usage []modern.ReliefChannelUsage
	usage, _ = modern.IncrementReliefUsage(usage, "z_chan")
	usage, _ = modern.IncrementReliefUsage(usage, "a_chan")
	if len(usage) != 2 || usage[0].Channel != "a_chan" || usage[1].Channel != "z_chan" {
		t.Fatalf("expected canonically sorted ReliefUsage, got %+v", usage)
	}
	glows := modern.UpsertAfterglow(nil, modern.ActiveAfterglow{
		ID:             "g2",
		CurrentOffset:  -4.0,
		HalfLifeMonths: 3,
		ExpiresAt:      kernel.Tick(12),
		Source:         kernel.NewTextRef("modern.chron.promoted", nil),
	})
	glows = modern.UpsertAfterglow(glows, modern.ActiveAfterglow{
		ID:             "g1",
		CurrentOffset:  -5.0,
		HalfLifeMonths: 4,
		ExpiresAt:      kernel.Tick(16),
		Source:         kernel.NewTextRef("modern.chron.married", nil),
	})
	if len(glows) != 2 || glows[0].ID != "g1" || glows[1].ID != "g2" {
		t.Fatalf("expected canonically sorted ActiveAfterglows, got %+v", glows)
	}
}
