package modern_test

import (
	"math"
	"testing"

	"pgregory.net/rapid"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestPropertyAnnualToTickHazardInvariants(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(rt *rapid.T) {
		p1 := rapid.Float64Range(-2.0, 2.0).Draw(rt, "p1")
		p2 := rapid.Float64Range(-2.0, 2.0).Draw(rt, "p2")
		tpy := rapid.Int64Range(-5, 365).Draw(rt, "ticksPerYear")

		h1 := modern.AnnualToTickHazard(p1, tpy)
		h2 := modern.AnnualToTickHazard(p2, tpy)
		if math.IsNaN(h1) || math.IsInf(h1, 0) || h1 < 0 || h1 > 1 {
			rt.Fatalf("AnnualToTickHazard(%v, %d) = %v out of [0,1]", p1, tpy, h1)
		}
		if tpy <= 0 {
			if h1 != 0 {
				rt.Fatalf("AnnualToTickHazard(%v, %d) = %v, want 0 for non-positive ticksPerYear", p1, tpy, h1)
			}
			return
		}
		if p1 <= 0 && h1 != 0 {
			rt.Fatalf("AnnualToTickHazard(%v, %d) = %v, want 0", p1, tpy, h1)
		}
		if p1 >= 1 && h1 != 1 {
			rt.Fatalf("AnnualToTickHazard(%v, %d) = %v, want 1", p1, tpy, h1)
		}
		// Monotonicity in annual hazard rate.
		if p1 <= p2 && h1 > h2+1e-15 {
			rt.Fatalf("AnnualToTickHazard not monotonic: p1=%v (h=%v) <= p2=%v (h=%v)", p1, h1, p2, h2)
		}
		// Compound probability identity: 1 - (1 - h)^tpy == p for p in (0, 1).
		if p1 > 1e-9 && p1 < 1.0-1e-9 {
			reconstructed := 1.0 - math.Pow(1.0-h1, float64(tpy))
			if math.Abs(reconstructed-p1) > 1e-9 {
				rt.Fatalf("compound hazard drift: p=%v tpy=%d h=%v reconstructed=%v", p1, tpy, h1, reconstructed)
			}
		}
	})
}

func TestPropertyComputeLogOddsInvariants(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(rt *rapid.T) {
		base1 := rapid.Float64Range(-0.5, 1.5).Draw(rt, "base1")
		base2 := rapid.Float64Range(-0.5, 1.5).Draw(rt, "base2")
		minP := rapid.Float64Range(0.0, 0.5).Draw(rt, "minP")
		maxP := rapid.Float64Range(minP, 1.0).Draw(rt, "maxP")

		nFactors := rapid.IntRange(0, 8).Draw(rt, "nFactors")
		factors := make([]modern.LogOddsFactor, 0, nFactors)
		for i := 0; i < nFactors; i++ {
			delta := rapid.Float64Range(-20.0, 20.0).Draw(rt, "delta")
			factors = append(factors, modern.LogOddsFactor{
				LabelKey:     "prop.factor",
				LogOddsDelta: delta,
			})
		}

		p1 := modern.ComputeLogOddsProb(base1, factors, minP, maxP)
		res1 := modern.ComputeLogOdds(base1, factors, minP, maxP)
		if math.IsNaN(p1) || math.IsInf(p1, 0) || p1 < minP || p1 > maxP || p1 < 0 || p1 > 1 {
			rt.Fatalf("ComputeLogOddsProb = %v out of [%v, %v]", p1, minP, maxP)
		}
		if math.Abs(res1.FinalOdds-p1) > 1e-12 {
			rt.Fatalf("ComputeLogOdds.FinalOdds (%v) != ComputeLogOddsProb (%v)", res1.FinalOdds, p1)
		}

		// Monotonicity in base rate.
		p2 := modern.ComputeLogOddsProb(base2, factors, minP, maxP)
		if base1 <= base2 && p1 > p2+1e-12 {
			rt.Fatalf("ComputeLogOddsProb not monotonic in baseRate: base1=%v (p=%v) <= base2=%v (p=%v)", base1, p1, base2, p2)
		}

		// Monotonicity when adding a positive log-odds delta.
		posDelta := rapid.Float64Range(0.0, 10.0).Draw(rt, "posDelta")
		withPos := append(append([]modern.LogOddsFactor(nil), factors...), modern.LogOddsFactor{
			LabelKey:     "prop.pos",
			LogOddsDelta: posDelta,
		})
		pPos := modern.ComputeLogOddsProb(base1, withPos, minP, maxP)
		if pPos < p1-1e-12 {
			rt.Fatalf("ComputeLogOddsProb decreased after positive delta %v: %v -> %v", posDelta, p1, pPos)
		}

		// Non-finite factor deltas must be ignored without corrupting output.
		withNonFinite := append(append([]modern.LogOddsFactor(nil), factors...),
			modern.LogOddsFactor{LabelKey: "nan", LogOddsDelta: math.NaN()},
			modern.LogOddsFactor{LabelKey: "inf", LogOddsDelta: math.Inf(1)},
		)
		pNF := modern.ComputeLogOddsProb(base1, withNonFinite, minP, maxP)
		if math.Abs(pNF-p1) > 1e-12 {
			rt.Fatalf("non-finite factor delta altered probability: %v -> %v", p1, pNF)
		}
	})
}

func TestPropertyComputeProgressivePITInvariants(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(rt *rapid.T) {
		g1 := kernel.Amount(rapid.Int64Range(0, 500_000_000).Draw(rt, "g1"))
		g2 := g1 + kernel.Amount(rapid.Int64Range(0, 500_000_000).Draw(rt, "deltaG"))
		median := kernel.Amount(rapid.Int64Range(0, 50_000_000).Draw(rt, "median"))
		baseRate := rapid.Float64Range(-0.1, 0.9).Draw(rt, "baseRate")
		regime := rapid.SampledFrom([]string{"", "progressive", "flat_tax", "zero_pit"}).Draw(rt, "regime")

		tax1, eff1 := modern.ComputeProgressivePIT(g1, median, baseRate, regime)
		tax2, eff2 := modern.ComputeProgressivePIT(g2, median, baseRate, regime)

		// Tax bounds and non-negative net income.
		if tax1 < 0 || tax1 > g1 {
			rt.Fatalf("tax1=%d out of [0, %d] (regime=%q rate=%v)", tax1, g1, regime, baseRate)
		}
		if tax2 < 0 || tax2 > g2 {
			rt.Fatalf("tax2=%d out of [0, %d] (regime=%q rate=%v)", tax2, g2, regime, baseRate)
		}
		if math.IsNaN(eff1) || eff1 < 0 || eff1 > 0.65+1e-6 {
			rt.Fatalf("eff1=%v out of [0, 0.65]", eff1)
		}
		if math.IsNaN(eff2) || eff2 < 0 || eff2 > 0.65+1e-6 {
			rt.Fatalf("eff2=%v out of [0, 0.65]", eff2)
		}

		// Zero PIT invariant.
		if regime == "zero_pit" && (tax1 != 0 || tax2 != 0 || eff1 != 0 || eff2 != 0) {
			rt.Fatalf("zero_pit produced non-zero tax: (%d, %v), (%d, %v)", tax1, eff1, tax2, eff2)
		}

		// Monotonic tax AND monotonic net income (no >100% marginal tax cliffs).
		if tax2 < tax1 {
			rt.Fatalf("tax decreased as gross increased: g1=%d (tax=%d) -> g2=%d (tax=%d)", g1, tax1, g2, tax2)
		}
		net1 := g1 - tax1
		net2 := g2 - tax2
		if net2 < net1 {
			rt.Fatalf("net income decreased as gross increased: g1=%d (net=%d) -> g2=%d (net=%d)", g1, net1, g2, net2)
		}
	})
}

func TestPropertyEstateAndPropertyCarryInvariants(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(rt *rapid.T) {
		g1 := kernel.Amount(rapid.Int64Range(0, 10_000_000_000).Draw(rt, "g1"))
		g2 := g1 + kernel.Amount(rapid.Int64Range(0, 10_000_000_000).Draw(rt, "deltaG"))
		rate := rapid.Float64Range(-0.1, 0.8).Draw(rt, "rate")
		iso3 := rapid.SampledFrom([]string{"USA", "DEU", "JPN", "GBR", "SGP", "FRA", "BRA"}).Draw(rt, "iso3")
		fx := rapid.Float64Range(0.01, 500.0).Draw(rt, "fx")

		t1 := modern.ComputeEstateTaxLocal(g1, rate, iso3, fx)
		t2 := modern.ComputeEstateTaxLocal(g2, rate, iso3, fx)
		if t1 < 0 || t1 > g1 || t2 < 0 || t2 > g2 || t2 < t1 {
			rt.Fatalf("ComputeEstateTaxLocal invariant violated: g1=%d->%d, g2=%d->%d", g1, t1, g2, t2)
		}

		used := kernel.Amount(rapid.Int64Range(0, 500_000_000).Draw(rt, "used"))
		living := rapid.Bool().Draw(rt, "living")
		cpi := rapid.Float64Range(0.5, 3.0).Draw(rt, "cpi")
		u1, nu1 := modern.ComputeUnifiedEstateOrGiftTaxUSD(g1, math.Max(0, math.Min(0.55, rate)), iso3, used, living, cpi)
		u2, nu2 := modern.ComputeUnifiedEstateOrGiftTaxUSD(g2, math.Max(0, math.Min(0.55, rate)), iso3, used, living, cpi)
		if u1 < 0 || u1 > g1 || u2 < 0 || u2 > g2 || u2 < u1 || nu1 < used || nu2 < nu1 {
			rt.Fatalf("ComputeUnifiedEstateOrGiftTaxUSD violated: u1=%d u2=%d nu1=%d nu2=%d", u1, u2, nu1, nu2)
		}

		propClass := rapid.SampledFrom([]string{"condo", "single_family", "multifamily", "commercial", "farmland"}).Draw(rt, "propClass")
		pt1, ic1 := modern.ComputeMonthlyPropertyCarry(g1, rate, propClass)
		pt2, ic2 := modern.ComputeMonthlyPropertyCarry(g2, rate, propClass)
		if pt1 < 0 || ic1 < 0 || pt2 < pt1 || ic2 < ic1 {
			rt.Fatalf("ComputeMonthlyPropertyCarry violated: (%d,%d) -> (%d,%d)", pt1, ic1, pt2, ic2)
		}
	})
}

func TestPropertyAptitudeClampingAndSoftCapInvariants(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(rt *rapid.T) {
		raw := modern.InnateAttributes{
			Intellect: rapid.IntRange(-50, 100).Draw(rt, "int"),
			Physique:  rapid.IntRange(-50, 100).Draw(rt, "phy"),
			Charisma:  rapid.IntRange(-50, 100).Draw(rt, "cha"),
			Willpower: rapid.IntRange(-50, 100).Draw(rt, "wil"),
			Luck:      rapid.IntRange(-50, 100).Draw(rt, "lck"),
		}
		norm := raw.Normalized()
		for _, v := range []int{norm.Intellect, norm.Physique, norm.Charisma, norm.Willpower, norm.Luck} {
			if v < 1 || v > 20 {
				rt.Fatalf("Normalized attribute %d out of [1, 20]: %+v", v, norm)
			}
		}
		if norm.Normalized() != norm {
			rt.Fatalf("Normalized not idempotent: %+v", norm)
		}

		a1 := rapid.IntRange(1, 20).Draw(rt, "a1")
		a2 := rapid.IntRange(a1, 20).Draw(rt, "a2")
		c1 := modern.SoftCapFor(a1)
		c2 := modern.SoftCapFor(a2)
		if c1 < 35 || c1 > 94 || c2 < 35 || c2 > 94 || c2 < c1 {
			rt.Fatalf("SoftCapFor invalid/non-monotonic: a1=%d->%v, a2=%d->%v", a1, c1, a2, c2)
		}

		cur1 := rapid.Float64Range(0, 120).Draw(rt, "cur1")
		cur2 := rapid.Float64Range(cur1, 120).Draw(rt, "cur2")
		m1 := modern.SoftCapGainMultiplier(cur1, c1)
		m2 := modern.SoftCapGainMultiplier(cur2, c1)
		if m1 < 0.08 || m1 > 1.0 || m2 < 0.08 || m2 > 1.0 || m2 > m1+1e-12 {
			rt.Fatalf("SoftCapGainMultiplier invalid/non-monotonic: cur1=%v->%v, cur2=%v->%v (cap=%v)", cur1, m1, cur2, m2, c1)
		}

		baseDelta := rapid.Float64Range(0.01, 25.0).Draw(rt, "baseDelta")
		rateMult := rapid.Float64Range(0.5, 1.5).Draw(rt, "rateMult")
		gain := modern.ApplySoftCapGain(cur1, baseDelta, rateMult, c1)
		if gain <= 0 || gain > baseDelta*rateMult+1e-12 {
			rt.Fatalf("ApplySoftCapGain(%v, %v, %v, %v) = %v out of (0, base*rate]", cur1, baseDelta, rateMult, c1, gain)
		}
	})
}
