package main

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/storage"
	"birthseed/internal/systems/health"
	"birthseed/internal/systems/household"
	"birthseed/packs"
)

// EmpiricalMomentResult captures one population-moment verification check at sample size N.
type EmpiricalMomentResult struct {
	Name       string
	Source     string
	SampleSize int
	Measured   float64
	TargetMin  float64
	TargetMax  float64
	Unit       string
	Passed     bool
	Detail     string
}

// EmpiricalCISummary holds all 13 empirical population-moment calibration gate results.
type EmpiricalCISummary struct {
	SampleSize int
	Workers    int
	Elapsed    time.Duration
	Moments    []EmpiricalMomentResult
}

type empCore6Spec struct {
	iso  string
	le   float64
	reg  string
	irm  float64
	mean float64
	med  float64
}

// RunEmpiricalCalibrationCI runs N-sample stochastic Monte Carlo cohorts across all 13
// calibrated population moments using deterministic SplitRNG seeds.
func RunEmpiricalCalibrationCI(bundle *packs.LoadedBundle, n, workers int) EmpiricalCISummary {
	if n < 100 {
		n = 100
	}
	if workers < 1 {
		workers = 1
	}
	start := time.Now()

	sim.HydratePackTables(bundle)
	_ = sim.EnsureEmbeddedModernHydrated()
	wdCountries, _, _, _ := storage.DefaultFullEarthDataset()
	wdByISO := make(map[string]storage.WorldCountryRecord, len(wdCountries))
	for _, c := range wdCountries {
		wdByISO[c.ISO3] = c
	}

	// 1 & 2. BLS BED Startup 1-year and 5-year survival rates.
	surv1yCnt, surv5yCnt := parallelIntPairReduce(n, workers, func(lo, hi int) (int, int) {
		inn := modern.DefaultInnateAttributes()
		c1, c5 := 0, 0
		for i := lo; i < hi; i++ {
			rng := kernel.SplitRNG(910_001, "emp_biz_surv", seedEntity(i), 0)
			alive := true
			for m := 0; m < 60 && alive; m++ {
				h := modern.MonthlyBusinessFailureHazard(m, "consumer", 0.02, false, 1.0, 50, inn, nil, 0, false, 2.5)
				if rng.Float64() < h {
					alive = false
					break
				}
				if m == 11 {
					c1++
				}
			}
			if alive {
				c5++
			}
		}
		return c1, c5
	})
	surv1yPct := 100.0 * float64(surv1yCnt) / float64(n)
	surv5yPct := 100.0 * float64(surv5yCnt) / float64(n)

	// 3. BLS JOLTS US healthy-firm annual involuntary layoff incidence (epl = 0.45).
	usLayoffCnt := parallelIntReduce(n, workers, func(lo, hi int) int {
		inn := modern.DefaultInnateAttributes()
		cnt := 0
		for i := lo; i < hi; i++ {
			rng := kernel.SplitRNG(910_002, "emp_us_layoff", seedEntity(i), 0)
			for m := 0; m < 12; m++ {
				h := modern.LayoffHazardWithRoleAndEPL(0.04, 0, 2, 0.03, 0.45, 68, inn, nil)
				if rng.Float64() < h {
					cnt++
					break
				}
			}
		}
		return cnt
	})
	usLayoffPct := 100.0 * float64(usLayoffCnt) / float64(n)

	// 4. OECD EPL inverse strictness ordering across a 20-year career window per worker (DEU < JPN < GBR < USA).
	eplSpecs := []struct {
		iso string
		epl float64
	}{
		{"DEU", wdEPL(wdByISO, "DEU", 1.45)},
		{"JPN", wdEPL(wdByISO, "JPN", 1.35)},
		{"GBR", wdEPL(wdByISO, "GBR", 0.75)},
		{"USA", wdEPL(wdByISO, "USA", 0.45)},
	}
	eplRates := make([]float64, len(eplSpecs))
	for idx, es := range eplSpecs {
		events := parallelIntReduce(n, workers, func(lo, hi int) int {
			inn := modern.DefaultInnateAttributes()
			total := 0
			for i := lo; i < hi; i++ {
				rng := kernel.SplitRNG(910_003+seedOffset(idx), "emp_epl", seedEntity(i), 0)
				h := modern.LayoffHazardWithRoleAndEPL(0.04, 0, 2, 0.03, es.epl, 68, inn, nil)
				for m := 0; m < 240; m++ {
					if rng.Float64() < h {
						total++
					}
				}
			}
			return total
		})
		eplRates[idx] = 100.0 * float64(events) / float64(n*20)
	}
	eplOrdered := eplRates[0] < eplRates[1] && eplRates[1] < eplRates[2] && eplRates[2] < eplRates[3]

	type degreeCompletionSpec struct {
		seed         uint64
		stream       string
		degree       string
		innBase      int
		eduMean      float64
		eduMin       float64
		eduMax       float64
		stressMean   float64
		stressSD     float64
		stressMin    float64
		stressMax    float64
		fullTimeProb float64
		focusedProb  float64
		gradTier     bool
	}
	evalDegreeCompletionPct := func(spec degreeCompletionSpec) float64 {
		compCnt := parallelIntReduce(n, workers, func(lo, hi int) int {
			cnt := 0
			for i := lo; i < hi; i++ {
				rng := kernel.SplitRNG(spec.seed, spec.stream, seedEntity(i), 0)
				inn := modern.InnateAttributes{
					Intellect: spec.innBase + rng.IntN(5),
					Willpower: spec.innBase + rng.IntN(5),
					Charisma:  10,
					Physique:  10,
					Luck:      10,
				}
				edu := kernel.Clamp(spec.eduMean+rng.NormFloat64()*6.0, spec.eduMin, spec.eduMax)
				stress := kernel.Clamp(spec.stressMean+rng.NormFloat64()*spec.stressSD, spec.stressMin, spec.stressMax)
				fullTime := rng.Float64() < spec.fullTimeProb
				focused := rng.Float64() < spec.focusedProb
				tier := sampleUniTier(rng.Float64(), spec.gradTier)
				ann := modern.AnnualDegreeDropoutHazard(spec.degree, edu, stress, inn, nil, fullTime, tier, focused)
				pCheck := kernel.Clamp(1.0-math.Pow(1.0-ann, 4.0/3.0), 0.01, 0.65)
				grad := true
				for chk := 0; chk < 3; chk++ {
					if rng.Float64() < pCheck {
						grad = false
						break
					}
				}
				if grad {
					cnt++
				}
			}
			return cnt
		})
		return 100.0 * float64(compCnt) / float64(n)
	}

	// 5. NCES/OECD 4-year Bachelor's completion rate (matching household 3 interior annual checkpoints).
	bsCompPct := evalDegreeCompletionPct(degreeCompletionSpec{
		seed: 910_010, stream: "emp_bs_comp", degree: modern.DegreeBachelors,
		innBase: 8, eduMean: 43.0, eduMin: 30.0, eduMax: 68.0,
		stressMean: 42.0, stressSD: 14.0, stressMin: 10.0, stressMax: 92.0,
		fullTimeProb: 0.25, focusedProb: 0.35, gradTier: false,
	})

	// 6. CGS 4-year PhD completion rate.
	phdCompPct := evalDegreeCompletionPct(degreeCompletionSpec{
		seed: 910_011, stream: "emp_phd_comp", degree: modern.DegreePhD,
		innBase: 9, eduMean: 64.0, eduMin: 52.0, eduMax: 86.0,
		stressMean: 56.0, stressSD: 15.0, stressMin: 15.0, stressMax: 95.0,
		fullTimeProb: 0.22, focusedProb: 0.30, gradTier: true,
	})

	// 7. BLS / LinkedIn monotonic annual promotion rate decay across Rungs L1 -> L4.
	promoRates := make([]float64, 4)
	for rIdx := range 4 {
		rung := rIdx + 1
		promoCnt := parallelIntReduce(n, workers, func(lo, hi int) int {
			cnt := 0
			for i := lo; i < hi; i++ {
				rng := kernel.SplitRNG(910_020+seedOffset(rIdx), "emp_promo", seedEntity(i), 0)
				perf := kernel.Clamp(78.0+rng.NormFloat64()*6.0, 72.0, 98.0)
				tenure := 24 + rng.IntN(48)
				inn := modern.InnateAttributes{
					Intellect: 8 + rng.IntN(5),
					Charisma:  8 + rng.IntN(5),
					Physique:  10,
					Willpower: 10,
					Luck:      8 + rng.IntN(5),
				}
				degMatch := rng.Float64() < 0.70
				prob := modern.PromotionChanceForRung(rung, perf, tenure, inn, nil, 0, degMatch)
				if rng.Float64() < prob {
					cnt++
				}
			}
			return cnt
		})
		promoRates[rIdx] = 100.0 * float64(promoCnt) / float64(n)
	}
	promoOrdered := promoRates[0] > promoRates[1] && promoRates[1] > promoRates[2] && promoRates[2] > promoRates[3] && promoRates[3] > 0

	// 8. OECD / Eurostat / NCES low-wealth primary enrollment across USA, DEU, JPN, SGP (>= 95%).
	oecdISOs := []string{"USA", "DEU", "JPN", "SGP"}
	oecdPrimCnt := parallelIntReduce(n, workers, func(lo, hi int) int {
		cnt := 0
		for i := lo; i < hi; i++ {
			iso := oecdISOs[i%len(oecdISOs)]
			primRate, chLabour := lookupSchoolCountry(bundle, wdByISO, iso)
			rng := kernel.SplitRNG(910_030, "emp_oecd_prim", seedEntity(i), 0)
			if rng.Float64() < modern.PrimaryEnrollChance(primRate, modern.FamilyClassExtremePoverty, chLabour, modern.ChildSchoolPublic) {
				cnt++
			}
		}
		return cnt
	})
	oecdPrimPct := 100.0 * float64(oecdPrimCnt) / float64(n)

	// 9. Clean-room NGA primary wealth gradient: Extreme Poverty < 45% vs Affluent > 85%.
	ngaPrimRate, ngaChildLab := lookupSchoolCountry(bundle, wdByISO, "NGA")
	ngaExtCnt, ngaAffCnt := parallelIntPairReduce(n, workers, func(lo, hi int) (int, int) {
		pExt := modern.PrimaryEnrollChance(ngaPrimRate, modern.FamilyClassExtremePoverty, ngaChildLab, modern.ChildSchoolPublic)
		pAff := modern.PrimaryEnrollChance(ngaPrimRate, modern.FamilyClassAffluent, ngaChildLab, modern.ChildSchoolPublic)
		ce, ca := 0, 0
		for i := lo; i < hi; i++ {
			rng := kernel.SplitRNG(910_031, "emp_nga_prim", seedEntity(i), 0)
			if rng.Float64() < pExt {
				ce++
			}
			if rng.Float64() < pAff {
				ca++
			}
		}
		return ce, ca
	})
	ngaExtPct := 100.0 * float64(ngaExtCnt) / float64(n)
	ngaAffPct := 100.0 * float64(ngaAffCnt) / float64(n)

	// 10. UN WPP 2024 Core-6 Gompertz-Makeham cohort lifespan fidelity (max |mean - LifeExpectancy| <= 2.0y).
	coreOrder := []string{"USA", "DEU", "JPN", "SGP", "TUR", "NGA"}
	core6 := make([]empCore6Spec, 0, len(coreOrder))
	maxLEDiff := 0.0
	for cIdx, iso := range coreOrder {
		cdef, okC := lookupCountryDefByISO(bundle, iso)
		var spec empCore6Spec
		spec.iso = iso
		if okC {
			spec.le = cdef.LifeExpectancy
			spec.reg = cdef.Region
			spec.irm = cdef.IllnessRiskMult
		} else if wd, okW := wdByISO[iso]; okW {
			spec.le = wd.LifeExpectancy
			spec.reg = wd.Region
			spec.irm = wd.IllnessRiskMult
		}
		cc := modern.CountryComponent{
			ISO3:            spec.iso,
			LifeExpectancy:  spec.le,
			Region:          spec.reg,
			IllnessRiskMult: spec.irm,
		}
		prof := modern.HealthProfileFor(cc)
		lambda, alpha := modern.SolveGompertzParams(cc.LifeExpectancy, prof.IllnessRiskMult)

		ages := make([]float64, n)
		type spanRange struct{ lo, hi int }
		ch := make(chan spanRange, workers)
		for w := 0; w < workers; w++ {
			lo := (w * n) / workers
			hi := ((w + 1) * n) / workers
			if lo < hi {
				ch <- spanRange{lo: lo, hi: hi}
			}
		}
		close(ch)
		var wg sync.WaitGroup
		wg.Add(workers)
		for w := 0; w < workers; w++ {
			go func() {
				defer wg.Done()
				for sr := range ch {
					for i := sr.lo; i < sr.hi; i++ {
						ages[i] = health.SimulateWHOCohortLifespanYears(cc, lambda, alpha, 910_100+seedOffset(cIdx)*100_000+seedOffset(i), seedEntity(i))
					}
				}
			}()
		}
		wg.Wait()

		sum := 0.0
		for _, a := range ages {
			sum += a
		}
		spec.mean = sum / float64(n)
		_, spec.med, _ = quantiles105090(ages)
		if d := math.Abs(spec.mean - spec.le); d > maxLEDiff {
			maxLEDiff = d
		}
		core6 = append(core6, spec)
	}

	// 11. US Census HVS rental vacancy rate over 10-year monthly leasing Markov chain ([5.5%, 8.5%]).
	vacMonthsSum, totalPropMonths := parallelIntPairReduce(n, workers, func(lo, hi int) (int, int) {
		unemp := 0.04
		fillHazard := kernel.Clamp(0.85-unemp*0.8, 0.20, 0.96)
		vacantTotal, obsTotal := 0, 0
		for i := lo; i < hi; i++ {
			rng := kernel.SplitRNG(910_040, "emp_hvs_vac", seedEntity(i), 0)
			leaseLeft := (i % 12) + 1
			vacantLeft := 0
			for m := 0; m < 120; m++ {
				isVac := false
				if vacantLeft > 0 {
					isVac = true
					vacantLeft--
					if vacantLeft == 0 {
						if rng.Float64() < fillHazard {
							leaseLeft = 12
						} else {
							vacantLeft = 1
						}
					}
				} else if leaseLeft > 0 {
					leaseLeft--
				} else {
					vacProb := modern.ComputeLeaseTurnoverProb(unemp, 1.0, 90, modern.PropClassResidential, false, false)
					if rng.Float64() < vacProb {
						isVac = true
						vacantLeft = 2
					} else {
						leaseLeft = 12
					}
				}
				if m >= 24 {
					obsTotal++
					if isVac {
						vacantTotal++
					}
				}
			}
		}
		return vacantTotal, obsTotal
	})
	vacancyPct := 100.0 * float64(vacMonthsSum) / float64(totalPropMonths)

	// 12. IRS TY2021 tiered annual wealth audit incidence ($1M / $5M / $10M net worth).
	auditTiers := []struct {
		label string
		nwUSD kernel.Amount
		lo    float64
		hi    float64
	}{
		{"$1M", 100_000_000, 0.5, 1.5},
		{"$5M", 500_000_000, 3.0, 5.0},
		{"$10M", 1_000_000_000, 5.5, 7.8},
	}
	auditRates := make([]float64, len(auditTiers))
	auditOK := true
	for idx, tier := range auditTiers {
		monthlyH := household.MonthlyAuditHazardForNetWorth(tier.nwUSD)
		cnt := parallelIntReduce(n, workers, func(lo, hi int) int {
			audited := 0
			for i := lo; i < hi; i++ {
				rng := kernel.SplitRNG(910_050+seedOffset(idx), "emp_irs_audit", seedEntity(i), 0)
				for m := 0; m < 12; m++ {
					if rng.Float64() < monthlyH {
						audited++
						break
					}
				}
			}
			return audited
		})
		pct := 100.0 * float64(cnt) / float64(n)
		auditRates[idx] = pct
		if pct < tier.lo || pct > tier.hi {
			auditOK = false
		}
	}

	// 13. BLS CPS / Shimer cyclical monthly job-finding rate (apply_job: expansion Unemp=4% vs recession Unemp=10.5%).
	empNeutralRole := modern.CareerDef{
		ID: "empirical_neutral_role", SectorID: "consumer", MinEducation: 40, RemoteTier: modern.RemoteOnsite,
	}
	expHireProb := modern.ComputeInterviewOdds(modern.InterviewOddsInput{
		Edu: 40, Rep: 0, Unemp: 0.04, Career: empNeutralRole,
	}).FinalOdds
	recHireProb := modern.ComputeInterviewOdds(modern.InterviewOddsInput{
		Edu: 40, Rep: 0, Unemp: 0.105, Career: empNeutralRole,
	}).FinalOdds
	expHireCnt, recHireCnt := parallelIntPairReduce(n, workers, func(lo, hi int) (int, int) {
		cExp, cRec := 0, 0
		for i := lo; i < hi; i++ {
			rng := kernel.SplitRNG(910_060, "emp_apply_job", seedEntity(i), 0)
			if rng.Float64() < expHireProb {
				cExp++
			}
			if rng.Float64() < recHireProb {
				cRec++
			}
		}
		return cExp, cRec
	})
	expHirePct := 100.0 * float64(expHireCnt) / float64(n)
	recHirePct := 100.0 * float64(recHireCnt) / float64(n)
	hireGapPP := expHirePct - recHirePct
	hireOK := expHirePct >= 40.0 && expHirePct <= 46.0 && recHirePct >= 10.0 && recHirePct <= 25.0 && hireGapPP >= 15.0

	coreDetail := fmt.Sprintf("USA=%.1f(%.1fy) DEU=%.1f(%.1fy) JPN=%.1f(%.1fy) SGP=%.1f(%.1fy) TUR=%.1f(%.1fy) NGA=%.1f(%.1fy)",
		core6[0].mean, core6[0].le, core6[1].mean, core6[1].le, core6[2].mean, core6[2].le,
		core6[3].mean, core6[3].le, core6[4].mean, core6[4].le, core6[5].mean, core6[5].le)

	moments := []EmpiricalMomentResult{
		{
			Name: "startup_survival_1y", Source: "BLS BED", SampleSize: n,
			Measured: surv1yPct, TargetMin: 72.0, TargetMax: 85.0, Unit: "%",
			Passed: surv1yPct >= 72.0 && surv1yPct <= 85.0,
			Detail: fmt.Sprintf("12m cohort survival %.2f%%", surv1yPct),
		},
		{
			Name: "startup_survival_5y", Source: "BLS BED", SampleSize: n,
			Measured: surv5yPct, TargetMin: 42.0, TargetMax: 56.0, Unit: "%",
			Passed: surv5yPct >= 42.0 && surv5yPct <= 56.0,
			Detail: fmt.Sprintf("60m cohort survival %.2f%%", surv5yPct),
		},
		{
			Name: "us_healthy_annual_layoffs", Source: "BLS JOLTS", SampleSize: n,
			Measured: usLayoffPct, TargetMin: 8.0, TargetMax: 16.0, Unit: "%",
			Passed: usLayoffPct >= 8.0 && usLayoffPct <= 16.0,
			Detail: fmt.Sprintf("USA epl=0.45 annual incidence %.2f%%", usLayoffPct),
		},
		{
			Name: "oecd_epl_layoff_ordering", Source: "OECD EPL", SampleSize: n,
			Measured: eplRates[3] - eplRates[0], TargetMin: 0.01, TargetMax: 30.0, Unit: "pp",
			Passed: eplOrdered,
			Detail: fmt.Sprintf("DEU=%.2f%% < JPN=%.2f%% < GBR=%.2f%% < USA=%.2f%%", eplRates[0], eplRates[1], eplRates[2], eplRates[3]),
		},
		{
			Name: "bachelors_4y_completion", Source: "NCES / OECD", SampleSize: n,
			Measured: bsCompPct, TargetMin: 58.0, TargetMax: 75.0, Unit: "%",
			Passed: bsCompPct >= 58.0 && bsCompPct <= 75.0,
			Detail: fmt.Sprintf("BS 4y cohort completion %.2f%%", bsCompPct),
		},
		{
			Name: "phd_4y_completion", Source: "CGS", SampleSize: n,
			Measured: phdCompPct, TargetMin: 50.0, TargetMax: 65.0, Unit: "%",
			Passed: phdCompPct >= 50.0 && phdCompPct <= 65.0,
			Detail: fmt.Sprintf("PhD 4y cohort completion %.2f%%", phdCompPct),
		},
		{
			Name: "promotion_monotonic_decay", Source: "BLS / LinkedIn", SampleSize: n,
			Measured: promoRates[0] - promoRates[3], TargetMin: 0.01, TargetMax: 90.0, Unit: "pp",
			Passed: promoOrdered,
			Detail: fmt.Sprintf("L1=%.2f%% > L2=%.2f%% > L3=%.2f%% > L4=%.2f%%", promoRates[0], promoRates[1], promoRates[2], promoRates[3]),
		},
		{
			Name: "oecd_low_wealth_primary", Source: "OECD / Eurostat / NCES", SampleSize: n,
			Measured: oecdPrimPct, TargetMin: 95.0, TargetMax: 100.0, Unit: "%",
			Passed: oecdPrimPct >= 95.0 && oecdPrimPct <= 100.0,
			Detail: fmt.Sprintf("USA/DEU/JPN/SGP extreme-poverty public %.2f%%", oecdPrimPct),
		},
		{
			Name: "nga_primary_wealth_gradient", Source: "World Bank WDI / DHS", SampleSize: n,
			Measured: ngaAffPct - ngaExtPct, TargetMin: 40.0, TargetMax: 90.0, Unit: "pp",
			Passed: ngaExtPct < 45.0 && ngaAffPct > 85.0,
			Detail: fmt.Sprintf("NGA ext_pov=%.2f%% (<45%%) vs affluent=%.2f%% (>85%%)", ngaExtPct, ngaAffPct),
		},
		{
			Name: "core6_wpp_lifespan", Source: "UN WPP 2024", SampleSize: n,
			Measured: maxLEDiff, TargetMin: 0.0, TargetMax: 2.0, Unit: "y",
			Passed: maxLEDiff <= 2.0,
			Detail: coreDetail,
		},
		{
			Name: "us_rental_vacancy_rate", Source: "US Census HVS", SampleSize: n,
			Measured: vacancyPct, TargetMin: 5.5, TargetMax: 8.5, Unit: "%",
			Passed: vacancyPct >= 5.5 && vacancyPct <= 8.5,
			Detail: fmt.Sprintf("10y steady-state rental vacancy %.2f%%", vacancyPct),
		},
		{
			Name: "irs_tiered_audit_rates", Source: "IRS TY2021", SampleSize: n,
			Measured: auditRates[2], TargetMin: 5.5, TargetMax: 7.8, Unit: "%",
			Passed: auditOK,
			Detail: fmt.Sprintf("$1M=%.2f%% [0.5-1.5], $5M=%.2f%% [3.0-5.0], $10M=%.2f%% [5.5-7.8]", auditRates[0], auditRates[1], auditRates[2]),
		},
		{
			Name: "us_job_finding_cyclicality", Source: "BLS CPS / Shimer", SampleSize: n,
			Measured: hireGapPP, TargetMin: 15.0, TargetMax: 35.0, Unit: "pp",
			Passed: hireOK,
			Detail: fmt.Sprintf("exp(4%%)=%.2f%% [40-46], rec(10.5%%)=%.2f%% [10-25], gap=%.2fpp", expHirePct, recHirePct, hireGapPP),
		},
	}

	// 14. Equity-over-Bond ERP calibration (v2.2.0 B1): simulated US500/WRLD 30y annualized total return
	// vs US 10Y sovereign bond yield must deliver positive geometric equity risk premium [+1.5%, +7.5%]/yr.
	erpSpreadPct, erpDetail := measureEquityOverBondERP()
	moments = append(moments, EmpiricalMomentResult{
		Name: "equity_over_bond_erp", Source: "DMS / Shiller ERP", SampleSize: 360,
		Measured: erpSpreadPct, TargetMin: 1.5, TargetMax: 7.5, Unit: "pp",
		Passed: erpSpreadPct >= 1.5 && erpSpreadPct <= 7.5,
		Detail: erpDetail,
	})

	// 15. Urban entry Frugal solvency (v2.2.0 B5): entry (0.72x) progressive-PIT net wage exceeds
	// Frugal living cost across NYC, Frankfurt, Singapore, and Berlin.
	minSurplusUSD, solvDetail := measureUrbanEntryFrugalSolvency()
	moments = append(moments, EmpiricalMomentResult{
		Name: "urban_entry_frugal_solvency", Source: "OECD Taxing Wages / CoL", SampleSize: 4,
		Measured: minSurplusUSD, TargetMin: 20.0, TargetMax: 2000.0, Unit: "$/mo",
		Passed: minSurplusUSD >= 20.0,
		Detail: solvDetail,
	})

	return EmpiricalCISummary{
		SampleSize: n,
		Workers:    workers,
		Elapsed:    time.Since(start),
		Moments:    moments,
	}
}

func measureEquityOverBondERP() (float64, string) {
	// Evaluate geometric 30y annualized total return (price + dividends) of US500/WRLD under
	// steady-state US macro (2.2% GDP, 2.3% CPI) vs 10Y US Treasury bond yield (B1).
	const months = 360
	const runs = 16
	const gdp = 0.022
	const cpi = 0.023
	const beta = 1.05
	const inflPass = 0.60
	const vol = 0.036
	const divYield = 0.015
	erpMonthly := modern.AssetClassAnnualERP(modern.AssetClassIndexETF) / 12.0

	var sumGeom float64
	for r := range runs {
		rng := kernel.NewRNG(22010+uint64(r)*37, 991)
		wealth := 1.0
		for range months {
			noise := kernel.Clamp(vol*rng.NormFloat64(), -0.16, 0.16)
			ret := erpMonthly + (gdp*beta)/12.0 + (inflPass*cpi)/12.0 + divYield/12.0 + noise
			wealth *= 1.0 + kernel.Clamp(ret, -0.28, 0.25)
		}
		annGeom := math.Pow(wealth, 1.0/30.0) - 1.0
		sumGeom += annGeom
	}
	eqAnn := (sumGeom / float64(runs)) * 100.0
	bondAnn := modern.SovereignBondYield(0.042, 76.0, cpi, 120) * 100.0
	spread := eqAnn - bondAnn
	return spread, fmt.Sprintf("US500 30y geom=%.2f%%/yr vs US10Y=%.2f%%/yr (ERP=%+.2fpp)", eqAnn, bondAnn, spread)
}

func measureUrbanEntryFrugalSolvency() (float64, string) {
	b, err := packs.LoadEmbeddedModern()
	if err != nil {
		return -999, fmt.Sprintf("load pack error: %v", err)
	}
	metrics := computeCityMetrics(b)
	targets := map[string]bool{
		"modern:city:nyc":       true,
		"modern:city:frankfurt": true,
		"modern:city:singapore": true,
		"modern:city:berlin":    true,
	}
	minSurplus := 1e9
	var parts []string
	for _, m := range metrics {
		if !targets[m.City.ID] {
			continue
		}
		surplus := m.EntryNetUSD - m.FrugalUSD
		if surplus < minSurplus {
			minSurplus = surplus
		}
		parts = append(parts, fmt.Sprintf("%s=%+.0f", m.ShortLabel, surplus))
	}
	if len(parts) < 4 {
		return -999, "missing core urban targets"
	}
	return minSurplus, strings.Join(parts, ", ")
}

// EvaluateEmpiricalCIStrict returns strict invariant failure strings for any failing population moment.
func EvaluateEmpiricalCIStrict(s EmpiricalCISummary) []string {
	var failures []string
	if len(s.Moments) < 15 {
		failures = append(failures, fmt.Sprintf("expected 15 empirical calibration moments, got %d", len(s.Moments)))
	}
	for _, m := range s.Moments {
		if !m.Passed {
			failures = append(failures, fmt.Sprintf("empirical moment %s (%s) failed: measured=%.2f%s target=[%.2f, %.2f]%s (%s)",
				m.Name, m.Source, m.Measured, m.Unit, m.TargetMin, m.TargetMax, m.Unit, m.Detail))
		}
	}
	return failures
}

// FormatEmpiricalCIMarkdown renders Section 11 of BALANCE_CURVES_AND_CEILINGS.md.
func FormatEmpiricalCIMarkdown(s EmpiricalCISummary) string {
	var b bytes.Buffer
	b.WriteString("## 11. Empirical Population-Moment Calibration Gate (N = 10,000)\n\n")
	_, _ = fmt.Fprintf(&b, "- **Sample Size**: `N = %d` cohorts/workers per check in `%s` (`workers=%d`)\n\n",
		s.SampleSize, s.Elapsed.Round(time.Millisecond), s.Workers)
	b.WriteString("| Moment | Primary Source | Measured | Target Band | Status | Detail |\n")
	b.WriteString("| --- | --- | ---: | --- | :---: | --- |\n")
	for _, m := range s.Moments {
		status := "PASS"
		if !m.Passed {
			status = "FAIL"
		}
		_, _ = fmt.Fprintf(&b, "| `%s` | %s | %.2f%s | [%.2f, %.2f]%s | %s | %s |\n",
			m.Name, m.Source, m.Measured, m.Unit, m.TargetMin, m.TargetMax, m.Unit, status, m.Detail)
	}
	b.WriteString("\n")
	return b.String()
}

func parallelIntReduce(n, workers int, fn func(lo, hi int) int) int {
	type span struct{ lo, hi int }
	ch := make(chan span, workers)
	for w := 0; w < workers; w++ {
		lo := (w * n) / workers
		hi := ((w + 1) * n) / workers
		if lo < hi {
			ch <- span{lo: lo, hi: hi}
		}
	}
	close(ch)
	var mu sync.Mutex
	total := 0
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			loc := 0
			for s := range ch {
				loc += fn(s.lo, s.hi)
			}
			mu.Lock()
			total += loc
			mu.Unlock()
		}()
	}
	wg.Wait()
	return total
}

func parallelIntPairReduce(n, workers int, fn func(lo, hi int) (int, int)) (int, int) {
	type span struct{ lo, hi int }
	ch := make(chan span, workers)
	for w := 0; w < workers; w++ {
		lo := (w * n) / workers
		hi := ((w + 1) * n) / workers
		if lo < hi {
			ch <- span{lo: lo, hi: hi}
		}
	}
	close(ch)
	var mu sync.Mutex
	t1, t2 := 0, 0
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			l1, l2 := 0, 0
			for s := range ch {
				a, b := fn(s.lo, s.hi)
				l1 += a
				l2 += b
			}
			mu.Lock()
			t1 += l1
			t2 += l2
			mu.Unlock()
		}()
	}
	wg.Wait()
	return t1, t2
}

func sampleUniTier(u float64, isPhD bool) modern.InstitutionTier {
	if isPhD {
		switch {
		case u < 0.15:
			return modern.UniTier1GlobalElite
		case u < 0.45:
			return modern.UniTier2NationalFlagship
		case u < 0.90:
			return modern.UniTier3StandardRegional
		default:
			return modern.UniTier4OpenUnderresourced
		}
	}
	switch {
	case u < 0.10:
		return modern.UniTier1GlobalElite
	case u < 0.35:
		return modern.UniTier2NationalFlagship
	case u < 0.80:
		return modern.UniTier3StandardRegional
	default:
		return modern.UniTier4OpenUnderresourced
	}
}

func lookupCountryDefByISO(bundle *packs.LoadedBundle, iso string) (packs.CountryDef, bool) {
	if bundle == nil {
		return packs.CountryDef{}, false
	}
	for _, c := range bundle.CountryList() {
		if c.ISO3 == iso {
			return c, true
		}
	}
	return packs.CountryDef{}, false
}

func lookupSchoolCountry(bundle *packs.LoadedBundle, wdByISO map[string]storage.WorldCountryRecord, iso string) (prim, childLab float64) {
	if c, ok := lookupCountryDefByISO(bundle, iso); ok && c.PrimaryEnrollRate > 0 {
		return c.PrimaryEnrollRate, c.ChildLabourRate
	}
	if wd, ok := wdByISO[iso]; ok && wd.PrimaryEnrollRate > 0 {
		return wd.PrimaryEnrollRate, wd.ChildLabourRate
	}
	return 0.92, 0.01
}

func wdEPL(wdByISO map[string]storage.WorldCountryRecord, iso string, fallback float64) float64 {
	if wd, ok := wdByISO[iso]; ok && wd.LayoffEPLMult > 0 {
		return wd.LayoffEPLMult
	}
	return fallback
}

func seedOffset(i int) uint64 {
	if i <= 0 {
		return 0
	}
	return uint64(i) // #nosec G115 -- guarded strictly non-negative above
}

func seedEntity(i int) kernel.EntityID {
	return kernel.EntityID(seedOffset(i + 1)) // #nosec G115 -- bounded non-negative worker index + 1
}

func sortedMomentNames(s EmpiricalCISummary) []string {
	out := make([]string, 0, len(s.Moments))
	for _, m := range s.Moments {
		out = append(out, m.Name)
	}
	slices.Sort(out)
	return out
}
