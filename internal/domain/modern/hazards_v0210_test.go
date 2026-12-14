package modern_test

import (
	"math"
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestHazardCooldownTicksAndSeverityRoll(t *testing.T) {
	if got := modern.HazardCooldownTicks(modern.HazardSeismic); got != 24 {
		t.Fatalf("seismic cooldown = %d, want 24", got)
	}
	if got := modern.HazardCooldownTicks(modern.HazardDroughtHeat); got != 24 {
		t.Fatalf("drought_heat cooldown = %d, want 24", got)
	}
	if got := modern.HazardCooldownTicks(modern.HazardCyclone); got != 12 {
		t.Fatalf("cyclone cooldown = %d, want 12", got)
	}
	if got := modern.HazardCooldownTicks(modern.HazardFlood); got != 12 {
		t.Fatalf("flood cooldown = %d, want 12", got)
	}
	if got := modern.HazardCooldownTicks("other"); got != 12 {
		t.Fatalf("default cooldown = %d, want 12", got)
	}

	if got := modern.RollHazardSeverity(0.0); got != modern.HazardSeverityModerate {
		t.Fatalf("u=0.0 -> %q, want moderate", got)
	}
	if got := modern.RollHazardSeverity(math.NaN()); got != modern.HazardSeverityModerate {
		t.Fatalf("u=NaN -> %q, want moderate", got)
	}
	if got := modern.RollHazardSeverity(0.6499); got != modern.HazardSeverityModerate {
		t.Fatalf("u=0.6499 -> %q, want moderate", got)
	}
	if got := modern.RollHazardSeverity(0.65); got != modern.HazardSeverityMajor {
		t.Fatalf("u=0.65 -> %q, want major", got)
	}
	if got := modern.RollHazardSeverity(0.9299); got != modern.HazardSeverityMajor {
		t.Fatalf("u=0.9299 -> %q, want major", got)
	}
	if got := modern.RollHazardSeverity(0.93); got != modern.HazardSeverityCatastrophic {
		t.Fatalf("u=0.93 -> %q, want catastrophic", got)
	}
}

func TestSeasonalDisasterMultiplierMeansAndHemispheres(t *testing.T) {
	channels := []string{
		modern.HazardSeismic,
		modern.HazardCyclone,
		modern.HazardFlood,
		modern.HazardDroughtHeat,
		"unknown",
	}
	lats := []float64{35.68, -33.87, 1.35, math.NaN()}

	for _, ch := range channels {
		for _, lat := range lats {
			sum := 0.0
			for m := 1; m <= 12; m++ {
				w := modern.SeasonalDisasterMultiplier(ch, m, lat)
				if w <= 0 {
					t.Fatalf("non-positive multiplier for %s m=%d lat=%v: %v", ch, m, lat, w)
				}
				sum += w
			}
			mean := sum / 12.0
			if math.Abs(mean-1.0) > 1e-9 {
				t.Fatalf("channel %s lat=%v mean=%.12f, want 1.0", ch, lat, mean)
			}
		}
	}

	// Northern hemisphere cyclone peaks Aug-Oct; Southern hemisphere shifts by 6 months to Jan-Apr.
	nhAug := modern.SeasonalDisasterMultiplier(modern.HazardCyclone, 8, 25.7)
	nhJan := modern.SeasonalDisasterMultiplier(modern.HazardCyclone, 1, 25.7)
	if nhAug <= nhJan {
		t.Fatalf("expected NH cyclone Aug (%v) > Jan (%v)", nhAug, nhJan)
	}
	shJan := modern.SeasonalDisasterMultiplier(modern.HazardCyclone, 1, -18.0)
	shAug := modern.SeasonalDisasterMultiplier(modern.HazardCyclone, 8, -18.0)
	if shJan <= shAug {
		t.Fatalf("expected SH cyclone Jan (%v) > Aug (%v)", shJan, shAug)
	}

	// Out-of-range months wrap safely.
	if w := modern.SeasonalDisasterMultiplier(modern.HazardDroughtHeat, 0, 40.0); w <= 0 {
		t.Fatalf("wrapped month=0 gave invalid multiplier %v", w)
	}

	if p := modern.SeasonalDisasterTickProb(0, modern.HazardCyclone, 8, 25.0); p != 0 {
		t.Fatalf("zero annual prob gave %v", p)
	}
	if p := modern.SeasonalDisasterTickProb(math.NaN(), modern.HazardCyclone, 8, 25.0); p != 0 {
		t.Fatalf("NaN annual prob gave %v", p)
	}
	if p := modern.SeasonalDisasterTickProb(2.0, modern.HazardCyclone, 9, 25.0); p > 0.99 || p <= 0 {
		t.Fatalf("clamped annual prob out of range: %v", p)
	}
}

func TestComputeDisasterHealthLossAndConditionDrop(t *testing.T) {
	// High building resilience attenuates seismic health loss & property condition drop.
	lowResLoss, fatalLow := modern.ComputeDisasterHealthLoss(modern.HazardSeismic, modern.HazardSeverityMajor, 0.30, 80, 35, modern.LifestyleModest, false, false)
	highResLoss, fatalHigh := modern.ComputeDisasterHealthLoss(modern.HazardSeismic, modern.HazardSeverityMajor, 0.94, 80, 35, modern.LifestyleModest, false, false)
	if fatalLow || fatalHigh {
		t.Fatalf("unexpected fatality at health=80 Major")
	}
	if highResLoss >= lowResLoss {
		t.Fatalf("expected high resilience (%v) < low resilience (%v)", highResLoss, lowResLoss)
	}

	// Insta-death guardrail: preHealth > 30 cannot drop below 8.
	guardedLoss, fatalGuarded := modern.ComputeDisasterHealthLoss(modern.HazardSeismic, modern.HazardSeverityCatastrophic, 0.25, 31.0, 40, modern.LifestyleModest, false, false)
	if fatalGuarded {
		t.Fatalf("unexpected fatal flag when preHealth=31 > 25")
	}
	if postHealth := 31.0 - guardedLoss; postHealth < 8.0-1e-9 {
		t.Fatalf("post-hit health dropped to %.2f (< 8.0) violating guardrail", postHealth)
	}

	// Catastrophic fatality iff preHealth <= 25 && sev == Catastrophic.
	_, fatalCat25 := modern.ComputeDisasterHealthLoss(modern.HazardSeismic, modern.HazardSeverityCatastrophic, 0.25, 25.0, 40, modern.LifestyleModest, false, false)
	if !fatalCat25 {
		t.Fatalf("expected fatal=true for Catastrophic at preHealth=25")
	}
	_, fatalMaj25 := modern.ComputeDisasterHealthLoss(modern.HazardSeismic, modern.HazardSeverityMajor, 0.25, 25.0, 40, modern.LifestyleModest, false, false)
	if fatalMaj25 {
		t.Fatalf("expected fatal=false for Major even at preHealth=25")
	}

	// Drought/heat amplification & solar/HVAC attenuation.
	heatVulnerable, _ := modern.ComputeDisasterHealthLoss(modern.HazardDroughtHeat, modern.HazardSeverityMajor, 0.5, 90, 72, modern.LifestyleFrugal, false, false)
	youngFrugalHeat, _ := modern.ComputeDisasterHealthLoss(modern.HazardDroughtHeat, modern.HazardSeverityMajor, 0.5, 90, 35, modern.LifestyleFrugal, false, false)
	heatProtected, _ := modern.ComputeDisasterHealthLoss(modern.HazardDroughtHeat, modern.HazardSeverityMajor, 0.5, 90, 40, modern.LifestyleLuxury, true, true)
	if youngFrugalHeat >= heatVulnerable {
		t.Fatalf("expected young frugal heat loss (%v) < elderly vulnerable (%v)", youngFrugalHeat, heatVulnerable)
	}
	if heatVulnerable <= heatProtected {
		t.Fatalf("expected elderly frugal heat loss (%v) > comfortable solar/HVAC (%v)", heatVulnerable, heatProtected)
	}

	// Cyclone solar mitigation.
	cycPlain, _ := modern.ComputeDisasterHealthLoss(modern.HazardCyclone, modern.HazardSeverityMajor, 0.5, 90, 35, modern.LifestyleModest, false, false)
	cycSolar, _ := modern.ComputeDisasterHealthLoss(modern.HazardCyclone, modern.HazardSeverityMajor, 0.5, 90, 35, modern.LifestyleModest, true, false)
	if cycSolar >= cycPlain {
		t.Fatalf("expected cyclone solar loss (%v) < plain (%v)", cycSolar, cycPlain)
	}

	// Condition drops & repair ratios scale monotonically Mod < Maj < Cat and invert with resilience.
	for _, ch := range []string{modern.HazardSeismic, modern.HazardCyclone, modern.HazardFlood, modern.HazardDroughtHeat} {
		dMod := modern.ComputeDisasterConditionDrop(ch, modern.HazardSeverityModerate, 0.5)
		dMaj := modern.ComputeDisasterConditionDrop(ch, modern.HazardSeverityMajor, 0.5)
		dCat := modern.ComputeDisasterConditionDrop(ch, modern.HazardSeverityCatastrophic, 0.5)
		if !(dMod <= dMaj && dMaj <= dCat) {
			t.Fatalf("%s drop ordering invalid: %v <= %v <= %v", ch, dMod, dMaj, dCat)
		}
		rLow := modern.DisasterRepairCostRatio(ch, modern.HazardSeverityMajor, 0.30)
		rHigh := modern.DisasterRepairCostRatio(ch, modern.HazardSeverityMajor, 0.90)
		if rHigh >= rLow {
			t.Fatalf("%s repair ratio resilience scaling invalid: high=%v low=%v", ch, rHigh, rLow)
		}
	}
}

func TestComputeDisasterInsurancePayout(t *testing.T) {
	damage := kernel.Amount(100_000)
	if got := modern.ComputeDisasterInsurancePayout(0, true, false, true); got != 0 {
		t.Fatalf("zero damage payout = %d", got)
	}
	// Owner with property_insured && !lapsed: 80% above 5% deductible -> 95_000 * 0.80 = 76_000.
	if got := modern.ComputeDisasterInsurancePayout(damage, true, false, true); got != 76_000 {
		t.Fatalf("owner insured payout = %d, want 76000", got)
	}
	// Owner with !lapsed basic structural carry: 55% -> 55_000.
	if got := modern.ComputeDisasterInsurancePayout(damage, false, false, true); got != 55_000 {
		t.Fatalf("owner basic payout = %d, want 55000", got)
	}
	// Owner with lapsed building insurance -> 0.
	if got := modern.ComputeDisasterInsurancePayout(damage, true, true, true); got != 0 {
		t.Fatalf("lapsed owner payout = %d, want 0", got)
	}
	// Renter with renter_home_insurance -> 75% -> 75_000.
	if got := modern.ComputeDisasterInsurancePayout(damage, true, false, false); got != 75_000 {
		t.Fatalf("renter insured payout = %d, want 75000", got)
	}
	// Renter without renter_home_insurance -> 0.
	if got := modern.ComputeDisasterInsurancePayout(damage, false, false, false); got != 0 {
		t.Fatalf("renter uninsured payout = %d, want 0", got)
	}
	// Large amount overflow guard returns 0 gracefully rather than wrapping.
	if got := modern.ComputeDisasterInsurancePayout(math.MaxInt64, true, false, true); got < 0 {
		t.Fatalf("unexpected negative overflow payout: %d", got)
	}
}

func TestReliefShockForStoryletPresetAndTPSHelpers(t *testing.T) {
	presets := []string{
		"festival",
		"family_warmth",
		"milestone_joy",
		"civic_pride",
		"creative_flow",
		"community_bond",
		"nature_retreat",
	}
	for _, p := range presets {
		shock, ok := modern.ReliefShockForStoryletPreset(p)
		if !ok {
			t.Fatalf("expected preset %q to resolve", p)
		}
		if shock.ImmediateDelta >= 0 || shock.AfterglowPeak >= 0 {
			t.Fatalf("preset %q must produce negative relief deltas: %+v", p, shock)
		}
		if !strings.HasPrefix(shock.Source.Key, "modern.relief.story_") {
			t.Fatalf("unexpected source key %q for preset %q", shock.Source.Key, p)
		}
	}
	if _, ok := modern.ReliefShockForStoryletPreset("does_not_exist"); ok {
		t.Fatalf("expected unknown preset to return false")
	}

	// Asylum TPS eligibility & odds boost.
	pc := modern.PersonComponent{
		ClimateTPSUntilTick:  24,
		ClimateTPSOriginISO3: "PHL",
	}
	eligAt20, sog20, tps20, _ := modern.EligibleForAsylumPathwayAtTick("PHL", "manila", 70, 0.0, pc, kernel.Tick(20))
	if !eligAt20 || sog20 || !tps20 {
		t.Fatalf("expected TPS eligibility at tick 20 without SOGIESC boost: elig=%v sog=%v tps=%v", eligAt20, sog20, tps20)
	}
	eligAt25, _, tps25, _ := modern.EligibleForAsylumPathwayAtTick("PHL", "manila", 70, 0.0, pc, kernel.Tick(25))
	if eligAt25 || tps25 {
		t.Fatalf("expected TPS window to expire after tick 24: elig=%v tps=%v", eligAt25, tps25)
	}
	baseOdds := modern.ComputeAsylumRecognitionOddsWithTPS(60, 0.5, false, false, 0.0)
	tpsOdds := modern.ComputeAsylumRecognitionOddsWithTPS(60, 0.5, false, true, 0.0)
	if tpsOdds.FinalOdds <= baseOdds.FinalOdds {
		t.Fatalf("expected Climate TPS boost to increase asylum odds: base=%.3f tps=%.3f", baseOdds.FinalOdds, tpsOdds.FinalOdds)
	}

	// Congenital + AcquiredMobilityImpaired helper coverage.
	if !modern.HasCongenitalOrMobilityBlock([]string{"poor_eyesight"}, []string{"poor_eyesight"}, false) {
		t.Fatalf("expected poor_eyesight match")
	}
	if !modern.HasCongenitalOrMobilityBlock([]string{modern.CongLame}, nil, true) {
		t.Fatalf("expected CongLame match when AcquiredMobilityImpaired=true")
	}
	choice := modern.StoryletChoiceDef{
		BlocksCongenitalTraits: []string{modern.CongLame},
	}
	if choice.IsBlockedByMobilityOrCongenital(nil, &modern.HealthComponent{AcquiredMobilityImpaired: false}) {
		t.Fatalf("expected not blocked when mobility intact")
	}
	if !choice.IsBlockedByMobilityOrCongenital(nil, &modern.HealthComponent{AcquiredMobilityImpaired: true}) {
		t.Fatalf("expected blocked when AcquiredMobilityImpaired=true")
	}
}
