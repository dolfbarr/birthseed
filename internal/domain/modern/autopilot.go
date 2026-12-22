package modern

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// AutopilotPreset configures the whole-character decision temperament overlay.
type AutopilotPreset string

const (
	AutopilotPresetPersonality AutopilotPreset = "personality_driven" // default
	AutopilotPresetCautious    AutopilotPreset = "cautious"
	AutopilotPresetAmbitious   AutopilotPreset = "ambitious"
	AutopilotPresetBalanced    AutopilotPreset = "balanced"
	AutopilotPresetUnderworld  AutopilotPreset = "underworld"
)

// Milestone mode identifiers shared across domain logic and config defaults.
const (
	MilestoneModeAll      = "all"
	MilestoneModeStandard = "standard"
	MilestoneModeMinimal  = "minimal"
	MilestoneModeOff      = "off"
	MilestoneModeCustom   = "custom"
)

// MilestoneGuardrails specifies which life beats automatically pause Autopilot for player review.
type MilestoneGuardrails struct {
	MarriageOrProposal      bool `json:"marriage_or_proposal,omitempty"`
	ChildBirthOrAdoption    bool `json:"child_birth_or_adoption,omitempty"`
	UniversityGraduation    bool `json:"university_graduation,omitempty"`
	LayoffOrTermination     bool `json:"layoff_or_termination,omitempty"`
	ArrestIndictmentAudit   bool `json:"arrest_indictment_audit,omitempty"`
	InternationalRelocation bool `json:"international_relocation,omitempty"`
	ChronicIllnessOrCrisis  bool `json:"chronic_illness_or_crisis,omitempty"`
	DeathOrHeirSelection    bool `json:"death_or_heir_selection,omitempty"`
}

// AutopilotState persists active policy, cooldowns, and milestone pause state inside PersonComponent.
// Zero-valued when disabled so legacy snapshots omit it cleanly.
type AutopilotState struct {
	Enabled                 bool                   `json:"enabled,omitempty"`
	Preset                  AutopilotPreset        `json:"preset,omitempty"`
	Milestones              MilestoneGuardrails    `json:"milestones,omitempty"`
	ManualGuardrailsBackup  bool                   `json:"manual_guardrails_backup,omitempty"`
	PausedReasonKey         string                 `json:"paused_reason_key,omitempty"`
	PausedTick              kernel.Tick            `json:"paused_tick,omitempty"`
	PausedInterruptID       string                 `json:"paused_interrupt_id,omitempty"`
	LastJobApplyTick        kernel.Tick            `json:"last_job_apply_tick,omitempty"`
	LastHireTick            kernel.Tick            `json:"last_hire_tick,omitempty"`
	LastLifestyleSwitchTick kernel.Tick            `json:"last_lifestyle_switch_tick,omitempty"`
	LastAssetSellTick       kernel.Tick            `json:"last_asset_sell_tick,omitempty"`
	LastAutoDecisionTick    kernel.Tick            `json:"last_auto_decision_tick,omitempty"`
	LastSocialTicks         map[uint64]kernel.Tick `json:"last_social_ticks,omitempty"`
	LastItemSellTicks       map[string]kernel.Tick `json:"last_item_sell_ticks,omitempty"`
	EvaluatedOppTicks       map[string]kernel.Tick `json:"evaluated_opp_ticks,omitempty"`
	LastMilestoneTicks      map[string]kernel.Tick `json:"last_milestone_ticks,omitempty"`

	// v2.11.0 Per-Domain Autopilot toggles (omitempty; nil defaults to enabled).
	DomainCareer  *bool `json:"domain_career,omitempty"`
	DomainFinance *bool `json:"domain_finance,omitempty"`
	DomainRomance *bool `json:"domain_romance,omitempty"`
	DomainSocial  *bool `json:"domain_social,omitempty"`
	DomainHealth  *bool `json:"domain_health,omitempty"`
}

func (a AutopilotState) IsDomainCareerEnabled() bool { return a.DomainCareer == nil || *a.DomainCareer }

func (a AutopilotState) IsDomainFinanceEnabled() bool {
	return a.DomainFinance == nil || *a.DomainFinance
}

func (a AutopilotState) IsDomainRomanceEnabled() bool {
	return a.DomainRomance == nil || *a.DomainRomance
}

func (a AutopilotState) IsDomainSocialEnabled() bool { return a.DomainSocial == nil || *a.DomainSocial }

func (a AutopilotState) IsDomainHealthEnabled() bool { return a.DomainHealth == nil || *a.DomainHealth }

// AllAutopilotPresets returns canonical temperament presets in UI cycle order.
func AllAutopilotPresets() []AutopilotPreset {
	return []AutopilotPreset{
		AutopilotPresetPersonality,
		AutopilotPresetCautious,
		AutopilotPresetAmbitious,
		AutopilotPresetBalanced,
		AutopilotPresetUnderworld,
	}
}

// NormalizeAutopilotPreset maps unknown strings safely to AutopilotPresetPersonality.
func NormalizeAutopilotPreset(s string) AutopilotPreset {
	switch AutopilotPreset(strings.ToLower(strings.TrimSpace(s))) {
	case AutopilotPresetCautious:
		return AutopilotPresetCautious
	case AutopilotPresetAmbitious:
		return AutopilotPresetAmbitious
	case AutopilotPresetBalanced:
		return AutopilotPresetBalanced
	case AutopilotPresetUnderworld:
		return AutopilotPresetUnderworld
	default:
		return AutopilotPresetPersonality
	}
}

// MilestoneGuardrailsForMode returns canonical guardrails for all | standard | minimal | off.
func MilestoneGuardrailsForMode(mode string) MilestoneGuardrails {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case MilestoneModeAll:
		return MilestoneGuardrails{
			MarriageOrProposal:      true,
			ChildBirthOrAdoption:    true,
			UniversityGraduation:    true,
			LayoffOrTermination:     true,
			ArrestIndictmentAudit:   true,
			InternationalRelocation: true,
			ChronicIllnessOrCrisis:  true,
			DeathOrHeirSelection:    true,
		}
	case MilestoneModeMinimal:
		return MilestoneGuardrails{
			ArrestIndictmentAudit:  true,
			ChronicIllnessOrCrisis: true,
			DeathOrHeirSelection:   true,
		}
	case MilestoneModeOff:
		return MilestoneGuardrails{}
	default: // MilestoneModeStandard
		return MilestoneGuardrails{
			MarriageOrProposal:      true,
			ChildBirthOrAdoption:    true,
			UniversityGraduation:    false,
			LayoffOrTermination:     true,
			ArrestIndictmentAudit:   true,
			InternationalRelocation: true,
			ChronicIllnessOrCrisis:  true,
			DeathOrHeirSelection:    true,
		}
	}
}

// InferMilestoneMode matches g against canonical presets or returns "custom".
func InferMilestoneMode(g MilestoneGuardrails) string {
	for _, m := range []string{MilestoneModeAll, MilestoneModeStandard, MilestoneModeMinimal, MilestoneModeOff} {
		if g == MilestoneGuardrailsForMode(m) {
			return m
		}
	}
	return MilestoneModeCustom
}

// CharacterProfileInput supplies strictly read-only simulation inputs for BuildCharacterProfile.
type CharacterProfileInput struct {
	CurrentTick              kernel.Tick
	Person                   PersonComponent
	WelfareEligible          bool
	Health                   float64
	Stress                   float64
	Education                float64
	Reputation               float64
	CreditScore              float64
	TraumaLoad               float64
	Employed                 bool
	CurrentRung              int
	TenureMonths             int
	Performance              float64
	MonthlySalaryUSD         kernel.Amount
	EmployerDistress         int
	HighestDegreeRank        int
	HasSpouse                bool
	MinorChildrenCount       int
	FamilyStrain             float64
	ContactCount             int
	AvgStrength              float64
	LiquidCashUSD            kernel.Amount
	MonthlyOutflowUSD        kernel.Amount
	NetWorthUSD              kernel.Amount
	ArrearsUSD               kernel.Amount
	MonthlyDebtServiceUSD    kernel.Amount
	MonthlyNetIncomeUSD      kernel.Amount
	OwnsPrimaryHome          bool
	BusinessCount            int
	SelfManagedBusinessCount int
	EquityShare              float64
	BondShare                float64
	Inflation                float64
	PolicyRate               float64
	Unemployment             float64
	StabilityIndex           float64
	EffectiveTaxRate         float64
	MedianWageUSD            kernel.Amount
}

// CharacterProfile captures the full 6-dimension state vector Phi(s) evaluated by Autopilot.
type CharacterProfile struct {
	Preset   AutopilotPreset
	Innate   InnateAttributes
	AgeYears int
	Horizon  float64

	// 1. Centered innate biases & opposing personality axes.
	IntellectBias float64
	PhysiqueBias  float64
	CharismaBias  float64
	WillpowerBias float64
	LuckBias      float64

	AxAmb   float64
	AxRisk  float64
	AxDil   float64
	AxCur   float64
	AxEmp   float64
	AxSoc   float64
	IsLoyal bool

	Traits           []string
	CongenitalTraits []string
	EarnedTraits     []string
	CopingTraits     []string

	// 2. Vitals, allostatic load & bandwidth.
	Health         float64
	HealthDeficit  float64
	Stress         float64
	StressPressure float64
	ChronicBurnout bool
	TraumaLoad     float64
	BandwidthUsed  int
	BandwidthCap   int
	BWHeadroom     int

	// 3. Education, licenses & career.
	Education          float64
	EnrolledDegree     string
	EarnedDegreesCount int
	HighestDegreeRank  int
	Employed           bool
	CurrentRung        int
	TenureMonths       int
	Performance        float64
	MonthlySalaryUSD   kernel.Amount
	EmployerDistress   int
	UnemployedMonths   int
	Retired            bool

	// 4. Family & social network.
	HasSpouse          bool
	MinorChildrenCount int
	FamilyStrain       float64
	ContactCount       int
	AvgStrength        float64

	// 5. Balance sheet, liquidity & portfolio.
	LiquidCashUSD            kernel.Amount
	MonthlyOutflowUSD        kernel.Amount
	RunwayMonths             float64
	ReserveBufferMonths      float64
	ReserveTargetUSD         kernel.Amount
	ExcessLiquidityUSD       kernel.Amount
	NetWorthUSD              kernel.Amount
	ArrearsUSD               kernel.Amount
	DTI                      float64
	CreditScore              float64
	Bankrupt                 bool
	EmergencyHousing         bool
	WelfareEligible          bool
	OwnsPrimaryHome          bool
	BusinessCount            int
	SelfManagedBusinessCount int
	EquityShare              float64
	BondShare                float64

	// 6. Macro, legal & geography.
	Inflation        float64
	PolicyRate       float64
	Unemployment     float64
	StabilityIndex   float64
	EffectiveTaxRate float64
	MedianWageUSD    kernel.Amount
	ComplianceRisk   float64
	LegalStatus      string

	// Preset parameters derived deterministically from Preset & axes.
	Tau                float64
	BurnoutGuardStress float64
	BWCapEffective     int
	WageRefUSD         float64
}

func axisSign(traits []string, pos, neg string) float64 {
	if HasTrait(traits, pos) {
		return 1.0
	}
	if HasTrait(traits, neg) {
		return -1.0
	}
	return 0.0
}

// PresetParams returns (reserveBufferMonths, tau, burnoutGuardStress, bwCapOffset) for preset & prof.
func PresetParams(preset AutopilotPreset, axRisk float64, axCur float64, axDil float64, hasDependents bool) (reserveMo, tau, burnoutGuard float64, bwOffset int) {
	switch NormalizeAutopilotPreset(string(preset)) {
	case AutopilotPresetCautious:
		return 6.0, 0.22, 50.0, -4
	case AutopilotPresetAmbitious:
		return 2.0, 0.40, 72.0, 4
	case AutopilotPresetBalanced:
		return 3.5, 0.35, 62.0, 0
	case AutopilotPresetUnderworld:
		return 2.0, 0.38, 72.0, 4
	default: // AutopilotPresetPersonality
		dep := 0.0
		if hasDependents {
			dep = 0.5
		}
		reserveMo = clampApt(3.5-1.25*axRisk+dep, 1.5, 6.0)
		tau = clampApt(0.35+0.12*axRisk+0.10*axCur-0.10*axDil, 0.18, 0.65)
		burnoutGuard = clampApt(52.0+4.0*axDil-4.0*axRisk, 44.0, 60.0)
		return reserveMo, tau, burnoutGuard, -2
	}
}

// BuildCharacterProfile constructs the immutable 6-dimension CharacterProfile deterministically.
func BuildCharacterProfile(in CharacterProfileInput) CharacterProfile {
	pc := in.Person
	inn := pc.Innate.Normalized()
	preset := NormalizeAutopilotPreset(string(pc.Autopilot.Preset))

	axAmb := axisSign(pc.Traits, "ambitious", "content")
	axRisk := axisSign(pc.Traits, "risk_taker", "cautious")
	axDil := axisSign(pc.Traits, "diligent", "relaxed")
	axCur := axisSign(pc.Traits, "curious", "practical")
	axEmp := axisSign(pc.Traits, "empathetic", "calculating")
	axSoc := axisSign(pc.Traits, "gregarious", "introverted")

	hpDef := math.Max(0, (72.0-in.Health)/72.0)
	hpDef = hpDef * hpDef

	stPress := clampApt((in.Stress-35.0)/65.0, 0.0, 1.5)
	stPress = stPress * stPress

	bwCap := pc.BandwidthCap
	if bwCap <= 0 {
		bwCap = 100
	}

	outflow := in.MonthlyOutflowUSD
	if outflow < 40_000 {
		outflow = 40_000 // $400 USD floor
	}
	cashUSD := in.LiquidCashUSD
	if cashUSD < 0 {
		cashUSD = 0
	}
	runway := float64(cashUSD) / float64(outflow)

	hasDep := in.HasSpouse || in.MinorChildrenCount > 0
	resMo, tau, guardStress, bwOff := PresetParams(preset, axRisk, axCur, axDil, hasDep)
	resTarget := kernel.Amount(math.Round(resMo * float64(outflow)))
	if resTarget < 100_000 {
		resTarget = 100_000 // $1,000 USD minimum reserve floor
	}
	excessLiq := cashUSD - resTarget
	if excessLiq < 0 {
		excessLiq = 0
	}

	netInc := float64(in.MonthlyNetIncomeUSD)
	if netInc < 100 {
		netInc = 100
	}
	dti := 0.0
	if in.MonthlyDebtServiceUSD > 0 {
		dti = clampApt(float64(in.MonthlyDebtServiceUSD)/netInc, 0.0, 2.0)
	}

	medWage := in.MedianWageUSD
	if medWage <= 0 {
		medWage = 100_000 // $1,000/mo fallback
	}
	wageRef := math.Max(12.0*float64(medWage), 1_200_000.0) // >= $12,000 USD minor

	stab := in.StabilityIndex
	if stab <= 0 {
		stab = 0.65
	}
	legal := pc.LegalStatus
	if legal == "" {
		legal = LegalStatusClean
	}

	horizon := clampApt(float64(68-pc.AgeYears)/50.0, 0.05, 1.0)
	credit := in.CreditScore
	if credit <= 0 {
		credit = 660
	}

	return CharacterProfile{
		Preset:                   preset,
		Innate:                   inn,
		AgeYears:                 pc.AgeYears,
		Horizon:                  horizon,
		IntellectBias:            float64(inn.Intellect-10) / 10.0,
		PhysiqueBias:             float64(inn.Physique-10) / 10.0,
		CharismaBias:             float64(inn.Charisma-10) / 10.0,
		WillpowerBias:            float64(inn.Willpower-10) / 10.0,
		LuckBias:                 float64(inn.Luck-10) / 10.0,
		AxAmb:                    axAmb,
		AxRisk:                   axRisk,
		AxDil:                    axDil,
		AxCur:                    axCur,
		AxEmp:                    axEmp,
		AxSoc:                    axSoc,
		IsLoyal:                  HasTrait(pc.Traits, "loyal"),
		Traits:                   slices.Clone(pc.Traits),
		CongenitalTraits:         slices.Clone(pc.CongenitalTraits),
		EarnedTraits:             slices.Clone(pc.EarnedTraits),
		CopingTraits:             slices.Clone(pc.CopingTraits),
		Health:                   in.Health,
		HealthDeficit:            hpDef,
		Stress:                   in.Stress,
		StressPressure:           stPress,
		ChronicBurnout:           pc.ChronicBurnout,
		TraumaLoad:               in.TraumaLoad,
		BandwidthUsed:            pc.BandwidthUsed,
		BandwidthCap:             bwCap,
		BWHeadroom:               bwCap - pc.BandwidthUsed,
		Education:                in.Education,
		EnrolledDegree:           pc.EnrolledDegree,
		EarnedDegreesCount:       len(pc.EarnedDegrees),
		HighestDegreeRank:        in.HighestDegreeRank,
		Employed:                 in.Employed,
		CurrentRung:              in.CurrentRung,
		TenureMonths:             in.TenureMonths,
		Performance:              in.Performance,
		MonthlySalaryUSD:         in.MonthlySalaryUSD,
		EmployerDistress:         in.EmployerDistress,
		UnemployedMonths:         pc.UnemployedMonths,
		Retired:                  pc.Retired,
		HasSpouse:                in.HasSpouse,
		MinorChildrenCount:       in.MinorChildrenCount,
		FamilyStrain:             in.FamilyStrain,
		ContactCount:             in.ContactCount,
		AvgStrength:              in.AvgStrength,
		LiquidCashUSD:            cashUSD,
		MonthlyOutflowUSD:        outflow,
		RunwayMonths:             runway,
		ReserveBufferMonths:      resMo,
		ReserveTargetUSD:         resTarget,
		ExcessLiquidityUSD:       excessLiq,
		NetWorthUSD:              in.NetWorthUSD,
		ArrearsUSD:               in.ArrearsUSD,
		DTI:                      dti,
		CreditScore:              credit,
		Bankrupt:                 in.CurrentTick < in.Person.BankruptUntilTick,
		EmergencyHousing:         pc.HousingMode == HousingEmergency,
		WelfareEligible:          in.WelfareEligible,
		OwnsPrimaryHome:          in.OwnsPrimaryHome,
		BusinessCount:            in.BusinessCount,
		SelfManagedBusinessCount: in.SelfManagedBusinessCount,
		EquityShare:              in.EquityShare,
		BondShare:                in.BondShare,
		Inflation:                in.Inflation,
		PolicyRate:               in.PolicyRate,
		Unemployment:             in.Unemployment,
		StabilityIndex:           stab,
		EffectiveTaxRate:         in.EffectiveTaxRate,
		MedianWageUSD:            medWage,
		ComplianceRisk:           pc.ComplianceRisk,
		LegalStatus:              legal,
		Tau:                      tau,
		BurnoutGuardStress:       guardStress,
		BWCapEffective:           bwCap + bwOff,
		WageRefUSD:               wageRef,
	}
}

// OutcomeVector represents dimensionless-ready projected outcomes for one evaluated candidate.
type OutcomeVector struct {
	NetWorthDeltaUSD   float64
	MonthlyIncomeDelta float64
	EducationDelta     float64
	CareerLiftScore    float64
	HealthDelta        float64
	StressDelta        float64
	SocialDelta        float64
	RiskExposure       float64
	BandwidthDelta     int
	CashCostUSD        kernel.Amount
	TrackFit           float64
	IsIrreversible     bool
	LegalHazard        bool
	MortalityHazard    float64
	AffinityTraits     []string
	ConflictTraits     []string
	DriverHint         kernel.TextRef
}

// DecisionCandidate wraps a selectable choice across any of the 4 Autopilot surfaces.
type DecisionCandidate struct {
	ID                  string
	Label               kernel.TextRef
	Outcome             OutcomeVector
	Hysteresis          float64
	IsEssential         bool
	IsInflationHedge    bool
	IsNominalCashDrag   bool
	IsDebtFinanced      bool
	IsRateSensitiveSafe bool
	IsJobRetention      bool
	IsSpeculativeQuit   bool
	IsLegalCompliance   bool
	IsRiskyCapital      bool
}

// DriverContribution captures one named utility term's absolute contribution for Chronicle explainability.
type DriverContribution struct {
	Family    string
	Magnitude float64
	Ref       kernel.TextRef
}

// ScoredCandidate holds the computed multi-factor utility and contributing driver breakdown.
type ScoredCandidate struct {
	Candidate DecisionCandidate
	Score     float64
	Drivers   []DriverContribution
}

// OverloadPenalty computes convex workload overload drag when exceeding effective BWCap.
func OverloadPenalty(prof CharacterProfile, deltaBW int) float64 {
	if deltaBW <= 0 {
		return 0
	}
	nextBW := prof.BandwidthUsed + deltaBW
	if nextBW <= prof.BWCapEffective {
		return 0
	}
	over := float64(nextBW - prof.BWCapEffective)
	return 0.18 * math.Pow(over, 1.5)
}

// IsHardExcludedCandidate enforces AUTOPILOT_SPEC.md §5.2 criminal/fatal risk gates.
func IsHardExcludedCandidate(prof CharacterProfile, cand DecisionCandidate) bool {
	o := cand.Outcome
	if prof.Preset == AutopilotPresetUnderworld {
		return o.MortalityHazard > 0.15
	}
	risky := o.LegalHazard || o.MortalityHazard > 0.02 || o.HealthDelta <= -15.0
	if !risky {
		return false
	}
	if prof.Preset == AutopilotPresetCautious || prof.Preset == AutopilotPresetBalanced {
		return true
	}
	highRiskOrCalc := prof.AxRisk > 0 || prof.AxEmp < 0
	acuteInsolvency := prof.RunwayMonths < 0.5 && prof.UnemployedMonths >= 6
	return !highRiskOrCalc || !acuteInsolvency
}

// ScoreCandidate evaluates U(o | Phi) cleanly across all 6 character dimensions and active regime overlays.
func ScoreCandidate(prof CharacterProfile, cand DecisionCandidate) ScoredCandidate {
	o := cand.Outcome
	wRef := prof.WageRefUSD
	if wRef < 1_200_000.0 {
		wRef = 1_200_000.0
	}

	// Step 1: Dimensionless Outcome Normalization.
	nwSign := 0.0
	if o.NetWorthDeltaUSD > 0 {
		nwSign = 1.0
	} else if o.NetWorthDeltaUSD < 0 {
		nwSign = -1.0
	}
	uWealth := nwSign*math.Log1p(math.Abs(o.NetWorthDeltaUSD)/(0.25*wRef)) + 1.15*(o.MonthlyIncomeDelta*12.0)/wRef
	uEdu := o.EducationDelta / 12.0
	uCareer := o.CareerLiftScore * (0.55 + 0.45*clampApt(o.TrackFit, 0.0, 1.0))
	uHealth := o.HealthDelta / 10.0
	uStress := -o.StressDelta / 10.0
	uSocial := o.SocialDelta / 12.0

	// Preset weight deltas (AUTOPILOT_SPEC.md §2.3).
	var dwWealth, dwEdu, dwCareer, dwHealth, dwStress, dwSocial, dwRisk float64
	switch prof.Preset {
	case AutopilotPresetPersonality:
	case AutopilotPresetCautious:
		dwHealth = 0.60
		dwStress = 0.55
		dwRisk = 0.80
		dwCareer = -0.40
	case AutopilotPresetAmbitious:
		dwCareer = 0.65
		dwWealth = 0.50
		dwEdu = 0.40
		dwRisk = -0.45
	case AutopilotPresetBalanced:
		dwSocial = 0.25
		dwHealth = 0.20
		dwEdu = 0.20
		dwWealth = 0.15
	case AutopilotPresetUnderworld:
		dwWealth = 0.70
		dwRisk = -0.60
		dwCareer = -0.20
	}

	hasInv := HasTrait(prof.EarnedTraits, EarnedInvestor)
	hasProdigyOrScholar := HasTrait(prof.CongenitalTraits, CongProdigy) || HasTrait(prof.EarnedTraits, EarnedScholar)
	hasLazy := HasTrait(prof.EarnedTraits, EarnedLazy)
	hasRobustOrAth := HasTrait(prof.CongenitalTraits, CongRobust) || HasTrait(prof.EarnedTraits, EarnedAthletic)
	hasAnxOrHS := HasTrait(prof.EarnedTraits, EarnedAnxious) || HasTrait(prof.CongenitalTraits, CongHighStrung)
	hasResil := HasTrait(prof.EarnedTraits, EarnedResilient)

	boolF := func(b bool) float64 {
		if b {
			return 1.0
		}
		return 0.0
	}

	// Step 2: Whole-Character Dynamic Weights.
	wWealth := 0.90 + 0.70*math.Max(0, 1.0-prof.RunwayMonths/3.0) + 0.25*prof.AxAmb + 0.18*boolF(hasInv) - 0.15*prof.AxEmp + dwWealth
	eduUrgencyMult := 1.0 - 0.45*boolF(prof.RunwayMonths < 2.0 && !prof.Employed)
	wEdu := (0.85*prof.Horizon+0.45*prof.AxCur+0.35*boolF(hasProdigyOrScholar)-0.25*boolF(hasLazy))*eduUrgencyMult + dwEdu
	highUnemp := boolF(prof.Unemployment >= 0.08)
	wCareer := 0.95 + 0.45*prof.AxAmb + 0.30*prof.AxDil + 0.75*boolF(!prof.Employed && prof.AgeYears >= 18 && prof.AgeYears <= 64) + 0.25*highUnemp - 0.80*boolF(prof.Retired) + dwCareer
	wHealth := 0.85 + 2.80*prof.HealthDeficit + 0.40*boolF(prof.AgeYears >= 55) + 0.25*boolF(hasRobustOrAth) + dwHealth
	wStress := 0.65 + 2.50*prof.StressPressure + 1.60*boolF(prof.ChronicBurnout) + 0.35*boolF(hasAnxOrHS) - 0.20*prof.AxDil - 0.20*boolF(hasResil) + dwStress
	wSocial := 0.55 + 0.45*prof.AxSoc + 0.35*prof.AxEmp + 0.80*prof.FamilyStrain + 0.35*boolF(prof.HasSpouse || prof.MinorChildrenCount > 0) + 0.25*boolF(prof.IsLoyal) + dwSocial
	wRisk := clampApt(1.00-0.50*prof.AxRisk-0.30*prof.LuckBias+0.45*boolF(prof.MinorChildrenCount > 0)+0.65*prof.DTI+dwRisk, 0.30, 2.80)

	wWealth = math.Max(0.10, wWealth)
	wEdu = math.Max(0.10, wEdu)
	wCareer = math.Max(0.10, wCareer)
	wHealth = math.Max(0.10, wHealth)
	wStress = math.Max(0.10, wStress)
	wSocial = math.Max(0.10, wSocial)

	// Step 3: Trait Affinity, Macro Regime & Constraint Penalties.
	tTrait := 0.0
	var matchedTrait string
	for _, a := range o.AffinityTraits {
		if HasTrait(prof.Traits, a) || HasTrait(prof.CongenitalTraits, a) || HasTrait(prof.EarnedTraits, a) {
			tTrait += 0.55
			if matchedTrait == "" {
				matchedTrait = a
			}
		}
	}
	for _, c := range o.ConflictTraits {
		if HasTrait(prof.Traits, c) || HasTrait(prof.CongenitalTraits, c) || HasTrait(prof.EarnedTraits, c) {
			tTrait -= 0.65
		}
	}

	mMacro := 0.0
	if prof.Inflation >= 0.06 {
		if cand.IsInflationHedge {
			mMacro += 0.35 * (prof.Inflation - 0.04) / 0.04
		}
		if cand.IsNominalCashDrag {
			mMacro -= 0.30
		}
	}
	if prof.PolicyRate >= 0.06 {
		if cand.IsDebtFinanced {
			mMacro -= 0.40
		}
		if cand.IsRateSensitiveSafe {
			mMacro += 0.35
		}
	}
	if prof.Unemployment >= 0.09 {
		if cand.IsJobRetention {
			mMacro += 0.55
		}
		if cand.IsSpeculativeQuit {
			mMacro -= 1.20
		}
	}
	if prof.StabilityIndex < 0.45 || prof.ComplianceRisk >= 45.0 {
		if cand.IsLegalCompliance {
			mMacro += 0.70
		}
		if cand.IsRiskyCapital {
			mMacro -= 1.50
		}
	}

	pBuf := 0.0
	if o.CashCostUSD > 0 {
		afterCash := prof.LiquidCashUSD - o.CashCostUSD
		if afterCash < prof.ReserveTargetUSD {
			denom := math.Max(float64(prof.ReserveTargetUSD), 100_000.0)
			deficit := float64(prof.ReserveTargetUSD - afterCash)
			pBuf = 2.20 * (deficit / denom)
			if !cand.IsEssential {
				pBuf *= 2.0
			}
		}
	}
	pBW := OverloadPenalty(prof, o.BandwidthDelta)

	score := wWealth*uWealth + wEdu*uEdu + wCareer*uCareer + wHealth*uHealth + wStress*uStress + wSocial*uSocial -
		wRisk*o.RiskExposure + tTrait + mMacro - (pBuf + pBW) + cand.Hysteresis

	// Collect named drivers for Chronicle explainability.
	var drivers []DriverContribution
	addDriver := func(family string, mag float64, key string, params map[string]kernel.ParamValue) {
		if mag <= 0.05 {
			return
		}
		drivers = append(drivers, DriverContribution{
			Family:    family,
			Magnitude: mag,
			Ref:       kernel.NewTextRef(key, params),
		})
	}

	switch prof.Preset {
	case AutopilotPresetPersonality:
	case AutopilotPresetCautious:
		addDriver("preset", 0.45+0.25*math.Max(uHealth, uStress), "modern.autopilot.driver.cautious_preset", nil)
	case AutopilotPresetAmbitious:
		addDriver("preset", 0.45+0.25*math.Max(uCareer, uWealth), "modern.autopilot.driver.ambitious_preset", nil)
	case AutopilotPresetBalanced:
		addDriver("preset", 0.30, "modern.autopilot.driver.balanced_preset", nil)
	case AutopilotPresetUnderworld:
		addDriver("preset", 0.45+0.25*uWealth, "modern.autopilot.driver.underworld_preset", nil)
	}

	if matchedTrait != "" && isKnownDriverTrait(matchedTrait) {
		addDriver("trait", math.Abs(tTrait), "modern.autopilot.driver.trait_"+matchedTrait, nil)
	} else {
		switch {
		case prof.AxRisk < 0 && (uStress > 0.2 || uHealth > 0.2 || o.RiskExposure == 0):
			addDriver("trait", 0.35, "modern.autopilot.driver.trait_cautious", nil)
		case prof.AxRisk > 0 && uWealth > 0.2:
			addDriver("trait", 0.35, "modern.autopilot.driver.trait_risk_taker", nil)
		case prof.AxAmb > 0 && uCareer > 0.2:
			addDriver("trait", 0.35, "modern.autopilot.driver.trait_ambitious", nil)
		case prof.AxCur > 0 && uEdu > 0.2:
			addDriver("trait", 0.35, "modern.autopilot.driver.trait_curious", nil)
		case prof.AxDil > 0 && (uCareer > 0.2 || uEdu > 0.2):
			addDriver("trait", 0.35, "modern.autopilot.driver.trait_diligent", nil)
		case prof.AxEmp > 0 && uSocial > 0.2:
			addDriver("trait", 0.35, "modern.autopilot.driver.trait_empathetic", nil)
		case prof.AxSoc > 0 && uSocial > 0.2:
			addDriver("trait", 0.35, "modern.autopilot.driver.trait_gregarious", nil)
		}
	}

	if prof.Stress >= 50.0 && wStress*uStress > 0.15 {
		addDriver("stress", wStress*uStress, "modern.autopilot.driver.high_stress", map[string]kernel.ParamValue{
			"Val": kernel.StrParam(fmt.Sprintf("%.0f", prof.Stress)),
		})
	}
	if prof.Health < 70.0 && wHealth*uHealth > 0.15 {
		addDriver("health", wHealth*uHealth, "modern.autopilot.driver.low_health", map[string]kernel.ParamValue{
			"Val": kernel.StrParam(fmt.Sprintf("%.0f", prof.Health)),
		})
	}
	if prof.BandwidthUsed > prof.BandwidthCap && o.BandwidthDelta < 0 {
		addDriver("bandwidth", 0.55, "modern.autopilot.driver.bandwidth_strain", nil)
	}
	if prof.RunwayMonths < 3.0 && wWealth*uWealth > 0.15 {
		addDriver("runway", wWealth*uWealth, "modern.autopilot.driver.low_runway", map[string]kernel.ParamValue{
			"Months": kernel.StrParam(fmt.Sprintf("%.1f", prof.RunwayMonths)),
		})
	} else if prof.ExcessLiquidityUSD >= 100_000 && o.CashCostUSD > 0 {
		addDriver("surplus", 0.45, "modern.autopilot.driver.cash_surplus", nil)
	}
	if o.TrackFit >= 0.55 && uCareer > 0.15 {
		addDriver("career_fit", uCareer, "modern.autopilot.driver.career_fit", nil)
	}
	if !prof.Employed && prof.AgeYears >= 18 && prof.AgeYears <= 64 && uCareer > 0.2 {
		addDriver("unemployed", 0.70, "modern.autopilot.driver.unemployed_urgency", nil)
	}
	if (prof.HasSpouse || prof.MinorChildrenCount > 0) && wSocial*uSocial > 0.15 {
		addDriver("dependents", wSocial*uSocial, "modern.autopilot.driver.dependents", nil)
	}
	if prof.Inflation >= 0.06 && cand.IsInflationHedge {
		addDriver("macro", math.Max(mMacro, 0.30), "modern.autopilot.driver.high_inflation", nil)
	}
	if (prof.ComplianceRisk >= 35.0 || prof.LegalStatus != LegalStatusClean) && cand.IsLegalCompliance {
		addDriver("legal", math.Max(mMacro, 0.65), "modern.autopilot.driver.legal_risk", nil)
	}
	if o.DriverHint.Key != "" {
		addDriver("hint", 0.20, o.DriverHint.Key, o.DriverHint.Params)
	}

	return ScoredCandidate{
		Candidate: cand,
		Score:     score,
		Drivers:   drivers,
	}
}

func isKnownDriverTrait(t string) bool {
	switch t {
	case "cautious", "risk_taker", "ambitious", "content", "curious", "practical",
		"diligent", "relaxed", "empathetic", "calculating", "gregarious", "introverted":
		return true
	default:
		return false
	}
}

// SelectSoftmax deterministically selects a candidate via log-sum-exp temperature-controlled softmax.
// Input slice is canonically sorted by Candidate.ID, severely dominated candidates (< uMax - 6*tau) are pruned,
// and uniform draw comes from caller's SplitRNG.
func SelectSoftmax(rng *kernel.RNG, scored []ScoredCandidate, tau float64) (ScoredCandidate, bool) {
	if len(scored) == 0 {
		return ScoredCandidate{}, false
	}
	sorted := slices.Clone(scored)
	slices.SortFunc(sorted, func(a, b ScoredCandidate) int {
		return cmp.Compare(a.Candidate.ID, b.Candidate.ID)
	})
	if len(sorted) == 1 || rng == nil {
		return sorted[0], true
	}
	if tau < 0.05 || math.IsNaN(tau) || math.IsInf(tau, 0) {
		tau = 0.05
	}

	uMax := sorted[0].Score
	for _, sc := range sorted[1:] {
		if sc.Score > uMax {
			uMax = sc.Score
		}
	}
	cutoff := uMax - 6.0*tau
	kept := make([]ScoredCandidate, 0, len(sorted))
	for _, sc := range sorted {
		if math.IsNaN(sc.Score) || math.IsInf(sc.Score, 0) {
			continue
		}
		if sc.Score >= cutoff {
			kept = append(kept, sc)
		}
	}
	if len(kept) == 0 {
		return sorted[0], true
	}
	if len(kept) == 1 {
		return kept[0], true
	}

	weights := make([]float64, len(kept))
	totalW := 0.0
	for i, sc := range kept {
		w := math.Exp((sc.Score - uMax) / tau)
		if w < 0 || math.IsNaN(w) || math.IsInf(w, 0) {
			w = 0
		}
		weights[i] = w
		totalW += w
	}
	if totalW <= 0 || math.IsNaN(totalW) || math.IsInf(totalW, 0) {
		return kept[0], true
	}

	r := rng.Float64() * totalW
	cum := 0.0
	for i, w := range weights {
		cum += w
		if cum >= r {
			return kept[i], true
		}
	}
	return kept[len(kept)-1], true
}

// TopTwoDrivers returns the 2 strongest distinct-family DriverContribution TextRefs
// (filtering Magnitude > 0.05, deterministic tie-breaking, balanced_baseline fallback).
func TopTwoDrivers(contribs []DriverContribution) (kernel.TextRef, kernel.TextRef) {
	byFamily := make(map[string]DriverContribution, len(contribs))
	for _, d := range contribs {
		if d.Magnitude <= 0.05 || d.Ref.Key == "" {
			continue
		}
		prev, ok := byFamily[d.Family]
		if !ok || d.Magnitude > prev.Magnitude || (d.Magnitude == prev.Magnitude && d.Ref.Key < prev.Ref.Key) {
			byFamily[d.Family] = d
		}
	}
	list := make([]DriverContribution, 0, len(byFamily))
	for _, d := range byFamily {
		list = append(list, d)
	}
	slices.SortFunc(list, func(a, b DriverContribution) int {
		if n := cmp.Compare(b.Magnitude, a.Magnitude); n != 0 {
			return n
		}
		return cmp.Compare(a.Ref.Key, b.Ref.Key)
	})
	fallback1 := kernel.NewTextRef("modern.autopilot.driver.balanced_baseline", nil)
	fallback2 := kernel.NewTextRef("modern.autopilot.driver.situational_fit", nil)
	switch len(list) {
	case 0:
		return fallback1, fallback2
	case 1:
		if list[0].Ref.Key == fallback1.Key {
			return list[0].Ref, fallback2
		}
		return list[0].Ref, fallback1
	default:
		return list[0].Ref, list[1].Ref
	}
}
