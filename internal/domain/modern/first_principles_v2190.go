package modern

import (
	"math"

	"birthseed/internal/kernel"
)

// v2.19.0 I5: First-Principles Physiology, SEIR Epidemics, Mincer Human Capital,
// Cognitive Learning Efficiency & Social/Secret Graph Dynamics.

// --- 1. Vaupel (1979) Gamma Frailty & McEwen (1998) Allostatic Load ---

// SampleGammaFrailty samples an individual heterogeneity factor Z_i ~ Gamma(k=4, theta=0.25)
// (mean 1.0, variance 0.25) using exact Marsaglia-Tsang with deterministic kernel.RNG,
// clamped to [0.40, 2.25] so population WHO life-expectancy targets stay tightly calibrated.
func SampleGammaFrailty(rng *kernel.RNG) float64 {
	if rng == nil {
		return 1.0
	}
	// k = 4 is an integer: sum of 4 Exp(1) variates * 0.25 == exact Gamma(4, 0.25) without rejection loops!
	sum := 0.0
	for i := 0; i < 4; i++ {
		u := rng.Float64()
		if u < 1e-12 {
			u = 1e-12
		}
		sum += -math.Log(u)
	}
	return clampApt(0.25*sum, 0.40, 2.25)
}

// EffectiveFrailtyZ returns a person's Vaupel frailty Z_i, defaulting to 1.0 for legacy golden saves.
func EffectiveFrailtyZ(pc PersonComponent) float64 {
	if pc.FrailtyZ <= 0 || math.IsNaN(pc.FrailtyZ) || math.IsInf(pc.FrailtyZ, 0) {
		return 1.0
	}
	return clampApt(pc.FrailtyZ, 0.40, 2.25)
}

// StepAllostaticLoad updates McEwen (1998) cumulative physiological stress wear in [0, 100].
func StepAllostaticLoad(current, stress, sleepQuality float64, activeTraumas int, chronicBurnout bool) float64 {
	if math.IsNaN(current) || math.IsInf(current, 0) {
		current = 0
	}
	// Target equilibrium rises smoothly above stress=55 and poor sleep (<65).
	loadIn := 0.0
	if stress > 52 {
		loadIn += 0.045 * (stress - 52)
	}
	if sleepQuality > 0 && sleepQuality < 65 {
		loadIn += 0.03 * (65 - sleepQuality)
	}
	loadIn += 0.40 * float64(min(activeTraumas, 4))
	if chronicBurnout {
		loadIn += 0.90
	}
	// Natural recovery decay when stress is well-managed.
	decay := 0.035 * current
	if stress < 42 {
		decay += 0.45
	}
	return clampApt(current+loadIn-decay, 0, 100)
}

// AllostaticMortalityMult converts McEwen allostatic load [0..100] into a smooth mortality multiplier [1.0, 1.48].
func AllostaticMortalityMult(load float64) float64 {
	if load <= 0 || math.IsNaN(load) {
		return 1.0
	}
	return clampApt(1.0+0.0048*load, 1.0, 1.48)
}

// --- 2. City-Level SEIR Epidemic Waves (4 Weekly RK2 Substeps per Month) ---

// SEIRState tracks normalized compartmental city epidemic fractions (S + E + I + R == 1.0).
type SEIRState struct {
	S        float64 `json:"s"`
	E        float64 `json:"e"`
	I        float64 `json:"i"`
	R        float64 `json:"r"`
	R0       float64 `json:"r0,omitempty"`
	WaveKind string  `json:"wave_kind,omitempty"`
	Active   bool    `json:"active,omitempty"`
	PeakI    float64 `json:"peak_i,omitempty"`
}

// SeedCitySEIRWave initializes an active city epidemic wave with conservation S+E+I+R == 1.0.
func SeedCitySEIRWave(waveKind string, r0 float64) SEIRState {
	if r0 < 1.15 {
		r0 = 1.60
	}
	return SEIRState{
		S:        0.996,
		E:        0.003,
		I:        0.001,
		R:        0.0,
		R0:       clampApt(r0, 1.15, 4.50),
		WaveKind: waveKind,
		Active:   true,
		PeakI:    0.001,
	}
}

// StepCitySEIRMonthlyRK2 integrates city SEIR compartments over 1 month using 4 weekly RK2 substeps.
// Guarantees strict conservation S+E+I+R == 1.0 and zero NaN/negative compartments.
func StepCitySEIRMonthlyRK2(st SEIRState) SEIRState {
	if !st.Active {
		return st
	}
	r0 := st.R0
	if r0 <= 0 {
		r0 = 1.60
	}
	// Weekly epidemiological rates (1 week = dt = 1.0):
	// latent period ~ 5 days => sigma ~= 1.4/week; infectious period ~ 7 days => gamma ~= 1.0/week;
	// beta = R0 * gamma.
	const (
		sigma = 1.4
		gamma = 1.0
		dt    = 0.25 // 4 substeps per week (16 substeps/month) for unconditional RK2 positivity
	)
	beta := clampApt(r0, 0.5, 4.5) * gamma
	s, e, inf, r := st.S, st.E, st.I, st.R
	if s+e+inf+r <= 0 {
		return SEIRState{S: 1.0}
	}
	peak := st.PeakI
	for step := 0; step < 16; step++ {
		ds1 := -beta * s * inf
		de1 := beta*s*inf - sigma*e
		di1 := sigma*e - gamma*inf

		sm := math.Max(0, s+0.5*dt*ds1)
		em := math.Max(0, e+0.5*dt*de1)
		im := math.Max(0, inf+0.5*dt*di1)

		ds2 := -beta * sm * im
		de2 := beta*sm*im - sigma*em
		di2 := sigma*em - gamma*im
		dr2 := gamma * im

		s = math.Max(0, s+dt*ds2)
		e = math.Max(0, e+dt*de2)
		inf = math.Max(0, inf+dt*di2)
		r = math.Max(0, r+dt*dr2)

		tot := s + e + inf + r
		if tot > 0 {
			s /= tot
			e /= tot
			inf /= tot
			r /= tot
		}
		if inf > peak {
			peak = inf
		}
	}
	active := (e + inf) >= 0.0004
	if !active {
		r = clampApt(r+e+inf, 0, 1)
		s = clampApt(1.0-r, 0, 1)
		e = 0
		inf = 0
	}
	return SEIRState{
		S:        s,
		E:        e,
		I:        inf,
		R:        r,
		R0:       r0,
		WaveKind: st.WaveKind,
		Active:   active,
		PeakI:    peak,
	}
}

// SEIRMorbidityMult returns acute infectious morbidity hazard multiplier driven by active city I fraction.
func SEIRMorbidityMult(st *SEIRState) float64 {
	if st == nil || !st.Active || st.I <= 0 {
		return 1.0
	}
	return clampApt(1.0+14.0*st.I, 1.0, 2.80)
}

// SEIRConsumerDemandShock returns temporary consumer demand multiplier during high city epidemic prevalence.
func SEIRConsumerDemandShock(st *SEIRState) float64 {
	if st == nil || !st.Active || st.I <= 0 {
		return 1.0
	}
	return clampApt(1.0-1.60*st.I, 0.72, 1.0)
}

// SEIRRemoteWorkBoost returns additive remote-work acceptance probability lift during an epidemic wave.
func SEIRRemoteWorkBoost(st *SEIRState) float64 {
	if st == nil || !st.Active || st.I <= 0 {
		return 0
	}
	return clampApt(2.5*st.I, 0, 0.25)
}

// --- 3. Smooth Physiology, Recovery Hazard, Actuarial Term-Life & Pareto Disasters ---

// SmoothHealthMortalityMult replaces step jumps at HP=50/80 with a smooth monotonic curve in [0.85, 3.60].
func SmoothHealthMortalityMult(hp float64) float64 {
	h := clampApt(hp, 0, 100)
	// Calibrated so h=60..75 is near 1.00, high HP (>82) gives ~0.86 relief, low HP (<50) rises smoothly to ~2.8.
	lowBoost := 2.65 / (1.0 + math.Exp(0.11*(h-32.0)))
	highRelief := 0.15 / (1.0 + math.Exp(-0.18*(h-82.0)))
	return clampApt(1.0+lowBoost-highRelief, 0.85, 3.60)
}

// AgingHealthWearDisplayMin is the minimum monthly HP wear surfaced in the Vitals Inspector
// so sub-0.05 HP/mo wear on young adults does not render as "-0.0" (QA-28).
const AgingHealthWearDisplayMin = 0.05

// SmoothStrehlerMildvanWear computes smooth adult physiological vitality wear (replacing the hard age-45 cliff).
func SmoothStrehlerMildvanWear(effBioAge float64, innate InnateAttributes, cong []string) float64 {
	if effBioAge < 25 {
		return 0
	}
	// Smooth Gompertz-Strehler-Mildvan exponential vitality wear calibrated to WHO WPP cohort e0 targets.
	wear := 0.0022 * math.Exp(0.072*(effBioAge-25.0))
	if effBioAge > 58 {
		over58 := effBioAge - 58.0
		wear += 0.00018 * over58 * over58
	}
	return wear * HealthWearMult(innate, cong)
}

// ComputeMonthlyRecoveryHazard computes physiological monthly recovery probability for acute illnesses/injuries
// (replacing flat integer MonthsLeft countdowns while still guaranteeing eventual resolution).
func ComputeMonthlyRecoveryHazard(severity, treatedTier string, hp, bioAge, allostaticLoad float64, monthsElapsed int) float64 {
	var base float64
	switch severity {
	case "minor", "mild":
		base = 0.72
	case "moderate":
		base = 0.42
	default: // severe
		base = 0.24
	}
	switch treatedTier {
	case "private":
		base += 0.20
	case "public":
		base += 0.12
	}
	base += 0.003 * clampApt(hp-60, -35, 35)
	if bioAge > 55 {
		base -= 0.003 * (bioAge - 55)
	}
	base -= 0.0015 * clampApt(allostaticLoad, 0, 100)
	// Progressive recovery ramp with elapsed months so episodes resolve reliably.
	base += 0.10 * float64(max(0, monthsElapsed-1))
	return clampApt(base, 0.12, 0.96)
}

// ComputeActuarialTermLifePremium prices monthly term-life insurance directly from Birthseed's live
// ComputeMonthlyMortalityHazard with an actuarial expense/margin loading factor (default 1.38x).
func ComputeActuarialTermLifePremium(faceLocal kernel.Amount, monthlyMortalityHazard float64, smoker, chronicUncontrolled bool) kernel.Amount {
	if faceLocal <= 0 {
		return 0
	}
	q := clampApt(monthlyMortalityHazard, 0.00004, 0.03)
	loading := 1.38
	if smoker {
		loading *= 1.45
	}
	if chronicUncontrolled {
		loading *= 1.28
	}
	// Expected monthly claim = faceLocal * q * loading, floored at 100 minor units ($1).
	ratePerMillion := int64(math.Round(q * loading * 1_000_000.0))
	if ratePerMillion < 40 {
		ratePerMillion = 40
	}
	prem, err := kernel.MulDiv(faceLocal, ratePerMillion, 1_000_000)
	if err != nil {
		prem = kernel.Amount(math.Round(float64(faceLocal) * q * loading))
	}
	if prem < 100 {
		prem = 100
	}
	return prem
}

// SampleParetoDisasterIntensity samples continuous bounded Pareto intensity in [1.0, 5.0]
// replacing discrete 65/28/7 severity buckets while mapping cleanly to severity tiers.
func SampleParetoDisasterIntensity(alpha float64, rng *kernel.RNG) float64 {
	if rng == nil {
		return 1.5
	}
	if alpha <= 1.0 {
		alpha = 2.4
	}
	u := clampApt(rng.Float64(), 0.001, 0.9999)
	raw := math.Pow(1.0-u, -1.0/alpha)
	return clampApt(raw, 1.0, 5.0)
}

// ParetoDisasterConditionDrop couples continuous Pareto disaster intensity to current PropertyComponent.Condition
// and city building-code resilience (poorer condition structures suffer steeper damage).
func ParetoDisasterConditionDrop(intensity, currentCondition, buildingCodeResilience float64) float64 {
	res := clampApt(buildingCodeResilience, 0.20, 0.95)
	cond := clampApt(currentCondition, 10.0, 100.0)
	// Fragility increases smoothly when building condition < 80.
	fragility := 1.0 + 0.45*clampApt((80.0-cond)/70.0, 0, 1.0)
	drop := 6.5 * clampApt(intensity, 1.0, 5.0) * (1.25 - 0.65*res) * fragility
	return clampApt(drop, 3.0, 62.0)
}

// SmoothWeibullMHRemissionHazard computes smooth Weibull/logistic mental-health monthly remission probability.
func SmoothWeibullMHRemissionHazard(therapyActive, psychMedActive bool, stress, allostaticLoad float64, monthsActive int) float64 {
	// Weibull shape k=1.25: modest duration lift during treatment, depressed by high stress/allostatic load.
	base := 0.045
	if therapyActive {
		base += 0.085
	}
	if psychMedActive {
		base += 0.065
	}
	durMult := math.Pow(float64(max(1, monthsActive))/6.0, 0.25)
	stressFactor := 1.0 / (1.0 + math.Exp(0.075*(stress-64.0)))
	loadPenalty := 1.0 - 0.0035*clampApt(allostaticLoad, 0, 100)
	return clampApt(base*durMult*(0.45+0.90*stressFactor)*loadPenalty, 0.01, 0.42)
}

// --- 4. Mincer (1974) Human Capital, Compa-Ratio Merit, Sigmoid Promotions, Phillips COLA & Learning Efficiency ---

// MincerEarningsMultiplier implements Mincer (1974) concave experience-earnings + TechWave skill obsolescence:
// M = exp(0.022*exp - 0.00048*exp^2 - obsolescence), clamped to [0.82, 1.38] for macroeconomic calibration.
func MincerEarningsMultiplier(expYears, techObsolescence float64) float64 {
	x := clampApt(expYears, 0, 45)
	obs := clampApt(techObsolescence, 0, 0.35)
	raw := math.Exp(0.022*x - 0.00048*x*x - obs)
	return clampApt(raw, 0.82, 1.38)
}

// SmoothCompaRatioMeritRaise computes smooth annual merit raise percentage replacing discrete 5%/3%/2% step tiers.
func SmoothCompaRatioMeritRaise(perf, compaRatio float64) float64 {
	if compaRatio <= 0 {
		compaRatio = 1.0
	}
	// Smooth performance sigmoid centered at perf=68; compa-ratio compression above 1.15.
	perfSig := 1.0 / (1.0 + math.Exp(-0.14*(perf-68.0)))
	compaDamp := clampApt(1.25-0.45*compaRatio, 0.25, 1.15)
	return clampApt(0.055*perfSig*compaDamp, 0.0, 0.065)
}

// PhillipsCurveCOLAPassThrough implements Phillips-curve wage-pressure COLA explicitly wiring UnionActive.
func PhillipsCurveCOLAPassThrough(unemp, naturalUnemp, perf float64, unionActive, firmDistress bool) float64 {
	if naturalUnemp <= 0 {
		naturalUnemp = 0.05
	}
	// Tight labor market (unemp < naturalUnemp) raises wage pass-through via nonlinear Phillips slope.
	slack := unemp - naturalUnemp
	pass := 0.62 - 2.4*slack + 0.003*(perf-65.0)
	if unionActive {
		pass += 0.12 // collective bargaining COLA clause
	}
	if firmDistress {
		pass -= 0.16
	}
	return clampApt(pass, 0.25, 0.92)
}

// AthleticRosterCutHazard computes smooth bio-age & performance roster-cut hazard
// replacing hard age 37 (pro athlete) / age 29 (esports) termination cliffs.
func AthleticRosterCutHazard(isEsports bool, bioAge, perf, peakWear float64) float64 {
	midAge := 34.5
	if isEsports {
		midAge = 26.5
	}
	ageTerm := 0.28 * (bioAge - midAge)
	perfTerm := 0.065 * (48.0 - perf)
	wearTerm := 0.025 * clampApt(peakWear-40.0, 0, 60.0)
	z := -3.4 + ageTerm + perfTerm + wearTerm
	return clampApt(1.0/(1.0+math.Exp(-z)), 0.004, 0.65)
}

// CognitiveLearningEfficiency returns inverted-U / fatigue learning efficiency multiplier [0.30, 1.12]
// on study and hobby XP, closing the 95-stress / 140%-BW grind exploit while rewarding sustainable pace.
func CognitiveLearningEfficiency(stress float64, bwUsed, bwCap int, sleepQuality float64) float64 {
	if bwCap <= 0 {
		bwCap = 100
	}
	bwRatio := float64(bwUsed) / float64(bwCap)
	// Stress penalty above 62; steep drop above 80.
	stressMult := 1.0 / (1.0 + math.Exp(0.095*(stress-78.0)))
	// Bandwidth overload penalty above 100% cap.
	bwMult := 1.0
	if bwRatio > 1.0 {
		bwMult = math.Exp(-1.35 * (bwRatio - 1.0))
	}
	sleep := sleepQuality
	if sleep <= 0 {
		sleep = 72.0
	}
	sleepMult := clampApt(0.84+0.003*(sleep-40.0), 0.78, 1.08)
	return clampApt((0.35+0.72*stressMult)*bwMult*sleepMult, 0.28, 1.12)
}

// --- 5. Social Networks (Jackson-Rogers, Granovetter, Dunbar, SIR Secrets, Demographic NPC Autonomy) ---

const (
	// JacksonRogersTriadicClosureProb is the 45% probability of forming a 2-hop friend-of-friend / alumni edge.
	JacksonRogersTriadicClosureProb = 0.45
	// GranovetterWeakTieReferralLift is the 2.2x cross-firm job referral lift for weak ties (strength 25..65).
	GranovetterWeakTieReferralLift = 2.20
)

// GranovetterJobReferralLift returns Granovetter (1973) cross-firm referral strength multiplier:
// weak ties (strength 25..65 at a different employer) bridge structural holes at 2.2x vs strong ties (1.0x).
func GranovetterJobReferralLift(strength float64, sameEmployer bool) float64 {
	if sameEmployer {
		return 1.0
	}
	if strength >= 25 && strength <= 65 {
		return GranovetterWeakTieReferralLift
	}
	if strength > 65 {
		return 1.25 // strong ties still help, especially for mutual aid
	}
	return 0.60
}

// DunbarSilenceDecay computes smooth silence-duration friendship decay replacing constant 0.25/mo decay.
func DunbarSilenceDecay(monthsSilent int, baseDecay float64) float64 {
	if baseDecay <= 0 {
		baseDecay = 0.25
	}
	if monthsSilent <= 1 {
		return baseDecay * 0.45
	}
	// Logarithmic Dunbar decay acceleration with months of zero interaction.
	mult := 0.55 + 0.42*math.Log1p(float64(monthsSilent))
	return clampApt(baseDecay*mult, 0.08, 1.80)
}

// StepSecretSIR advances discrete-time SIR rumor/secret diffusion over WitnessIDs and contact edge strengths.
// Returns (newSpreadCount, publicExposed).
func StepSecretSIR(severity float64, activeWitnesses int, avgEdgeStrength float64, rng *kernel.RNG) (int, bool) {
	if rng == nil || activeWitnesses <= 0 {
		return 0, false
	}
	// Transmission probability beta scales with severity and tie connectivity.
	beta := clampApt(0.015+0.0008*severity+0.0004*avgEdgeStrength, 0.01, 0.18)
	spread := 0
	for i := 0; i < min(activeWitnesses, 8); i++ {
		if rng.Float64() < beta {
			spread++
		}
	}
	// Public exposure occurs once active rumor cascade reaches critical mass or high-severity jump.
	exposed := (activeWitnesses+spread >= 5 && rng.Float64() < 0.22) || (spread >= 2 && severity >= 70 && rng.Float64() < 0.30)
	return spread, exposed
}

// NPCMarriageHazard replaces flat 6% NPC marriage roll with an age- and relationship-calibrated demographic curve.
func NPCMarriageHazard(ageYears int, partnerStrength float64) float64 {
	if ageYears < 18 || ageYears > 75 {
		return 0
	}
	// Peak marriage formation hazard around age 28-32, tapering smoothly.
	ageCurve := math.Exp(-0.5 * math.Pow((float64(ageYears)-29.5)/8.5, 2))
	strMult := clampApt(0.45+0.01*partnerStrength, 0.45, 1.45)
	return clampApt(0.095*ageCurve*strMult, 0.005, 0.16)
}

// NPCBirthHazard replaces flat 5.5% NPC birth roll with an empirical age-fecundability and parity curve.
func NPCBirthHazard(ageYears, existingChildren int, partnered bool) float64 {
	if !partnered || ageYears < 18 || ageYears > 46 || existingChildren >= 4 {
		return 0
	}
	ageCurve := math.Exp(-0.5 * math.Pow((float64(ageYears)-28.0)/6.2, 2))
	parityMult := math.Pow(0.62, float64(max(0, existingChildren)))
	return clampApt(0.09*ageCurve*parityMult, 0.002, 0.12)
}

// NPCPromotionHazard replaces flat 12% NPC promotion roll with an age-, rung-, and skill-derived curve.
func NPCPromotionHazard(ageYears, currentRung int, intellect float64) float64 {
	if ageYears < 20 || ageYears > 64 || currentRung >= 5 {
		return 0
	}
	rungBase := 0.22 / float64(max(1, currentRung))
	agePeak := math.Exp(-0.5 * math.Pow((float64(ageYears)-36.0)/14.0, 2))
	skillMult := clampApt(0.75+0.035*(intellect-10.0), 0.55, 1.45)
	return clampApt(rungBase*(0.55+0.65*agePeak)*skillMult, 0.02, 0.30)
}
