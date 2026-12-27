package modern

import (
	"fmt"
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// Offense tiers and identifiers (T1–T3, CRIME_JUSTICE_HAZARDS_SPEC §1.2).
const (
	OffensePettyTheft     = "petty_theft"
	OffenseBurglary       = "burglary"
	OffenseAutoTheft      = "auto_theft"
	OffenseStreetRobbery  = "street_robbery"
	OffenseFenceGoods     = "fence_goods"
	OffenseSmugglingRun   = "smuggling_run"
	OffenseUndergroundRkt = "underground_racket"
	OffenseEmbezzlement   = "corporate_embezzlement"
	OffenseInsiderTrading = "insider_trading"
	OffenseShellTaxFraud  = "shell_tax_fraud"
)

// Offense classification buckets governing sentencing ranges and collateral bans.
const (
	OffenseClassMisdemeanor  = "misdemeanor"
	OffenseClassFelProperty  = "felony_property"
	OffenseClassFelViolent   = "felony_violent"
	OffenseClassFelOrganized = "felony_organized"
	OffenseClassFelWhiteCol  = "felony_white_collar"
)

// Evidence strength anchors in criminal trials.
const (
	EvidenceWeak     = "weak"
	EvidenceModerate = "moderate"
	EvidenceStrong   = "strong"
)

// Standing custodial routines while incarcerated.
const (
	PrisonRoutineGEDStudy = "prison_ged_study"
	PrisonRoutineWorkshop = "prison_workshop"
	PrisonRoutineYardPT   = "prison_yard_pt"
	PrisonRoutineHustle   = "prison_hustle"
)

// Criminal justice and prison networking interrupt storylets (v0.17.0).
const (
	StoryletCriminalArrestBooking    = "criminal_arrest_booking"
	StoryletCriminalCourtHearing     = "criminal_court_hearing"
	StoryletPrisonParoleHearing      = "prison_parole_hearing"
	StoryletPrisonYardConflict       = "prison_yard_conflict"
	StoryletPrisonLegalClinic        = "prison_legal_clinic"
	StoryletPrisonInfirmaryCheck     = "prison_infirmary_check"
	StoryletGuardContrabandProp      = "prison_guard_contraband_proposition"
	StoryletGuardParolePull          = "prison_guard_parole_pull"
	StoryletInmateWhiteCollarCell    = "prison_inmate_white_collar_cellmate"
	StoryletInmateSyndicateLt        = "prison_inmate_syndicate_lieutenant"
	StoryletPublicExpressionCitation = "public_expression_citation"
)

// OffenseDef captures calibrated parameters for one T1–T3 criminal operation.
type OffenseDef struct {
	ID              string
	Tier            int
	Class           string
	MinAge          int
	CooldownMonths  int
	BandwidthCost   int
	MinWageMult     float64
	MaxWageMult     float64
	FixedMinStake   kernel.Amount // USD minor units when >= 0 (insider_trading etc.)
	FixedMaxStake   kernel.Amount
	BaseSuccessOdds float64
	BaseArrestOdds  float64
	DelayedHazardYr float64
	LookbackMonths  int
	HeatDelta       float64
	UnderworldDelta float64
	RepDelta        float64
	ComplianceDelta float64
	RequiresStake   bool
	IsToggleRacket  bool
}

var offenseCatalog = []OffenseDef{
	{
		ID: OffensePettyTheft, Tier: 1, Class: OffenseClassMisdemeanor, MinAge: 16,
		CooldownMonths: 3, BandwidthCost: 10, MinWageMult: 0.15, MaxWageMult: 0.35,
		BaseSuccessOdds: 0.74, BaseArrestOdds: 0.12, HeatDelta: 8, RepDelta: -2,
	},
	{
		ID: OffenseBurglary, Tier: 1, Class: OffenseClassFelProperty, MinAge: 18,
		CooldownMonths: 3, BandwidthCost: 14, MinWageMult: 0.60, MaxWageMult: 1.40,
		BaseSuccessOdds: 0.62, BaseArrestOdds: 0.14, HeatDelta: 14, RepDelta: -4,
	},
	{
		ID: OffenseAutoTheft, Tier: 1, Class: OffenseClassFelProperty, MinAge: 18,
		CooldownMonths: 4, BandwidthCost: 16, MinWageMult: 1.00, MaxWageMult: 2.20,
		BaseSuccessOdds: 0.56, BaseArrestOdds: 0.10, HeatDelta: 16, RepDelta: -4,
	},
	{
		ID: OffenseStreetRobbery, Tier: 1, Class: OffenseClassFelViolent, MinAge: 18,
		CooldownMonths: 4, BandwidthCost: 14, MinWageMult: 0.45, MaxWageMult: 1.10,
		BaseSuccessOdds: 0.64, BaseArrestOdds: 0.24, HeatDelta: 22, RepDelta: -12,
	},
	{
		ID: OffenseFenceGoods, Tier: 2, Class: OffenseClassFelProperty, MinAge: 18,
		CooldownMonths: 6, BandwidthCost: 20, MinWageMult: 1.50, MaxWageMult: 3.00,
		BaseSuccessOdds: 0.68, BaseArrestOdds: 0.15, DelayedHazardYr: 0.18, LookbackMonths: 6,
		HeatDelta: 15, UnderworldDelta: 4, RequiresStake: true,
	},
	{
		ID: OffenseSmugglingRun, Tier: 2, Class: OffenseClassFelOrganized, MinAge: 18,
		CooldownMonths: 6, BandwidthCost: 24, MinWageMult: 4.00, MaxWageMult: 10.0,
		BaseSuccessOdds: 0.58, BaseArrestOdds: 0.18, HeatDelta: 22, UnderworldDelta: 6, RequiresStake: true,
	},
	{
		ID: OffenseUndergroundRkt, Tier: 2, Class: OffenseClassFelOrganized, MinAge: 21,
		CooldownMonths: 1, BandwidthCost: 22, MinWageMult: 1.20, MaxWageMult: 2.50,
		BaseSuccessOdds: 1.00, BaseArrestOdds: 0.00, DelayedHazardYr: 0.22,
		HeatDelta: 5, UnderworldDelta: 2, IsToggleRacket: true,
	},
	{
		ID: OffenseEmbezzlement, Tier: 3, Class: OffenseClassFelWhiteCol, MinAge: 21,
		CooldownMonths: 6, BandwidthCost: 12, MinWageMult: 0.50, MaxWageMult: 1.80,
		BaseSuccessOdds: 0.78, BaseArrestOdds: 0.06, DelayedHazardYr: 0.50, LookbackMonths: 24,
		HeatDelta: 14, ComplianceDelta: 10,
	},
	{
		ID: OffenseInsiderTrading, Tier: 3, Class: OffenseClassFelWhiteCol, MinAge: 21,
		CooldownMonths: 12, BandwidthCost: 10, FixedMinStake: 1_000_000, FixedMaxStake: 50_000_000,
		BaseSuccessOdds: 0.82, BaseArrestOdds: 0.14, DelayedHazardYr: 0.24, LookbackMonths: 24,
		HeatDelta: 16, ComplianceDelta: 15, RequiresStake: true,
	},
	{
		ID: OffenseShellTaxFraud, Tier: 3, Class: OffenseClassFelWhiteCol, MinAge: 21,
		CooldownMonths: 12, BandwidthCost: 14, MinWageMult: 1.00, MaxWageMult: 3.00,
		BaseSuccessOdds: 0.85, BaseArrestOdds: 0.05, DelayedHazardYr: 0.28, LookbackMonths: 24,
		ComplianceDelta: 22,
	},
	// v2.19.0 I3: Everyday minor infractions (T0).
	{
		ID: OffenseDUIReckless, Tier: 0, Class: OffenseClassMisdemeanor, MinAge: 18,
		CooldownMonths: 3, BandwidthCost: 4, MinWageMult: 0.00, MaxWageMult: 0.00,
		BaseSuccessOdds: 0.72, BaseArrestOdds: 0.28, HeatDelta: 5, RepDelta: -3,
	},
	{
		ID: OffenseTransitFareEvasion, Tier: 0, Class: OffenseClassMisdemeanor, MinAge: 16,
		CooldownMonths: 1, BandwidthCost: 2, MinWageMult: 0.01, MaxWageMult: 0.03,
		BaseSuccessOdds: 0.86, BaseArrestOdds: 0.14, HeatDelta: 2, RepDelta: -1,
	},
	{
		ID: OffenseNoiseTrespass, Tier: 0, Class: OffenseClassMisdemeanor, MinAge: 16,
		CooldownMonths: 2, BandwidthCost: 3, MinWageMult: 0.00, MaxWageMult: 0.00,
		BaseSuccessOdds: 0.80, BaseArrestOdds: 0.20, HeatDelta: 3, RepDelta: -2,
	},
	{
		ID: OffenseModestTaxUnderreprt, Tier: 0, Class: OffenseClassMisdemeanor, MinAge: 18,
		CooldownMonths: 12, BandwidthCost: 4, MinWageMult: 0.08, MaxWageMult: 0.22,
		BaseSuccessOdds: 0.88, BaseArrestOdds: 0.05, DelayedHazardYr: 0.14, LookbackMonths: 18,
		ComplianceDelta: 9,
	},
}

// AllOffenseDefs returns a copy of all canonical T1–T3 criminal operations.
func AllOffenseDefs() []OffenseDef {
	out := make([]OffenseDef, len(offenseCatalog))
	copy(out, offenseCatalog)
	return out
}

// OffenseDefByID looks up an OffenseDef by canonical ID.
func OffenseDefByID(id string) (OffenseDef, bool) {
	for _, d := range offenseCatalog {
		if d.ID == id {
			return d, true
		}
	}
	return OffenseDef{}, false
}

// AllPrisonRoutines returns all 6 standing prison routine identifiers (v2.19.0 adds library & vocational trade cert).
func AllPrisonRoutines() []string {
	return []string{
		PrisonRoutineGEDStudy, PrisonRoutineWorkshop, PrisonRoutineYardPT,
		PrisonRoutineHustle, PrisonRoutineLibrary, PrisonRoutineVocational,
	}
}

// NormalizePrisonRoutine guarantees a valid standing routine fallback.
func NormalizePrisonRoutine(r string) string {
	switch r {
	case PrisonRoutineGEDStudy, PrisonRoutineWorkshop, PrisonRoutineYardPT,
		PrisonRoutineHustle, PrisonRoutineLibrary, PrisonRoutineVocational:
		return r
	default:
		return PrisonRoutineYardPT
	}
}

// OffenseSuccessInput holds context parameters for ComputeOffenseSuccessOdds.
type OffenseSuccessInput struct {
	Def            OffenseDef
	Innate         InnateAttributes
	Stress         float64
	Education      float64
	UnderworldRep  float64
	CareerRung     int
	ComplianceRisk float64
	HasBizFront    bool
	GDPPerCapita   float64
}

// ComputeOffenseSuccessOdds evaluates transparent execution success probability clamped [0.10, 0.92].
func ComputeOffenseSuccessOdds(in OffenseSuccessInput) LogOddsResult {
	if in.Def.IsToggleRacket {
		return LogOddsResult{BaseRate: 1.0, FinalOdds: 1.0}
	}
	inn := in.Innate.Normalized()
	var factors []LogOddsFactor

	switch in.Def.Tier {
	case 1:
		if phy := float64(inn.Physique-10) * 0.08; math.Abs(phy) >= 0.01 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.physique", LogOddsDelta: phy})
		}
		if lck := float64(inn.Luck-10) * 0.05; math.Abs(lck) >= 0.01 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.luck", LogOddsDelta: lck})
		}
		if in.Stress >= 70 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.high_stress", LogOddsDelta: -0.35})
		}
		if in.GDPPerCapita >= 40_000 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.target_hardening", LogOddsDelta: -0.25})
		}
	case 2:
		if cha := float64(inn.Charisma-10) * 0.07; math.Abs(cha) >= 0.01 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.charisma", LogOddsDelta: cha})
		}
		if iq := float64(inn.Intellect-10) * 0.06; math.Abs(iq) >= 0.01 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.intellect", LogOddsDelta: iq})
		}
		if in.UnderworldRep > 0 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.underworld_rep", LogOddsDelta: math.Min(in.UnderworldRep*0.015, 0.90)})
		}
		if in.HasBizFront {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.biz_front", LogOddsDelta: 0.30})
		}
	default: // Tier 3 White-Collar
		if iq := float64(inn.Intellect-10) * 0.10; math.Abs(iq) >= 0.01 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.intellect", LogOddsDelta: iq})
		}
		if ed := (in.Education - 50.0) * 0.015; math.Abs(ed) >= 0.02 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.education", LogOddsDelta: clampApt(ed, -0.45, 0.75)})
		}
		if in.CareerRung > 2 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.seniority", LogOddsDelta: float64(in.CareerRung-2) * 0.20})
		}
		if in.ComplianceRisk >= 40 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.compliance_scrutiny", LogOddsDelta: -0.40})
		}
	}

	return ComputeLogOdds(in.Def.BaseSuccessOdds, factors, 0.10, 0.92)
}

// OffenseDetectionInput holds parameters for ComputeOffenseDetectionOdds.
type OffenseDetectionInput struct {
	Def               OffenseDef
	Innate            InnateAttributes
	ClearanceMult     float64
	IllicitHeat       float64
	ActiveConvictions int
	StakeUSD          kernel.Amount
	HasBizFront       bool
	LegalDefenseTier  int
	OffshoreCustodyOK bool
}

// ComputeOffenseDetectionOdds evaluates immediate detection / arrest probability clamped [0.03, 0.85].
func ComputeOffenseDetectionOdds(in OffenseDetectionInput) LogOddsResult {
	baseRate := in.Def.BaseArrestOdds
	if in.Def.IsToggleRacket {
		baseRate = AnnualToTickHazard(in.Def.DelayedHazardYr, 12)
	}
	clearMult := in.ClearanceMult
	if clearMult <= 0 {
		clearMult = 1.0
	}
	baseRate = clampApt(baseRate*clearMult, 0.02, 0.75)

	inn := in.Innate.Normalized()
	var factors []LogOddsFactor

	if in.IllicitHeat > 0 {
		factors = append(factors, LogOddsFactor{
			LabelKey:     "modern.odds.illicit_heat",
			LogOddsDelta: clampApt(0.025*in.IllicitHeat, 0, 2.50),
		})
	}
	if in.ActiveConvictions > 0 {
		factors = append(factors, LogOddsFactor{
			LabelKey:     "modern.odds.prior_convictions",
			LogOddsDelta: math.Min(float64(in.ActiveConvictions)*0.30, 1.20),
		})
	}
	if in.Def.Tier >= 2 && in.StakeUSD > 5_000_000 {
		stakeRatio := float64(in.StakeUSD) / 5_000_000.0
		factors = append(factors, LogOddsFactor{
			LabelKey:     "modern.odds.stake_exposure",
			LogOddsDelta: clampApt(0.45*math.Log10(math.Max(1.0, stakeRatio)), 0, 1.35),
		})
	}
	if opSec := -0.06 * float64(inn.Intellect-10); math.Abs(opSec) >= 0.01 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.opsec", LogOddsDelta: opSec})
	}
	if lck := -0.04 * float64(inn.Luck-10); math.Abs(lck) >= 0.01 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.luck", LogOddsDelta: lck})
	}
	if in.HasBizFront || (in.Def.Tier == 3 && in.LegalDefenseTier >= 2) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.cover_shield", LogOddsDelta: -0.25})
	}

	return ComputeLogOdds(baseRate, factors, 0.03, 0.85)
}

// ComputeCriminalTrialOdds evaluates BJS-recalibrated contested trial acquittal odds clamped [0.04, 0.55].
// Anchors: Tier 0 Public Defender = 12%, Tier 1 Boutique = 22%, Tier 2 Elite = 35%.
func ComputeCriminalTrialOdds(defenseTier int, evidence string, priorFelonies int, rep float64, cha int, hasTaxRetainer bool) LogOddsResult {
	return ComputeCriminalTrialOddsForISO("", defenseTier, evidence, priorFelonies, rep, cha, hasTaxRetainer)
}

// ComputeCriminalTrialOddsForISO evaluates country-specific contested trial acquittal odds in pure log-odds space.
// Accounts for prosecutorial pre-indictment screening regimes (e.g., JPN ~99.5-99.8% indicted conviction rate,
// CHN/RUS/SGP high conviction rates vs adversarial US/GBR/DEU systems).
func ComputeCriminalTrialOddsForISO(iso3 string, defenseTier int, evidence string, priorFelonies int, rep float64, cha int, hasTaxRetainer bool) LogOddsResult {
	baseRate := 0.12
	switch defenseTier {
	case 1:
		baseRate = 0.22
	case 2:
		baseRate = 0.35
	}
	var factors []LogOddsFactor
	minP, maxP := 0.04, 0.55
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "JPN":
		// Japan Ministry of Justice: ~99.8% indicted conviction rate due to strict pre-indictment screening.
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.jurisdiction_screening", LogOddsDelta: -3.40})
		minP, maxP = 0.002, 0.08
	case "CHN", "RUS", "BLR", "PRK", "IRN", "SAU":
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.jurisdiction_screening", LogOddsDelta: -2.20})
		minP, maxP = 0.005, 0.15
	case "KOR", "SGP":
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.jurisdiction_screening", LogOddsDelta: -1.10})
		minP, maxP = 0.02, 0.30
	case "DEU", "GBR", "CAN", "AUS":
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.jurisdiction_screening", LogOddsDelta: -0.15})
	}
	switch evidence {
	case EvidenceWeak:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.evidence_weak", LogOddsDelta: 0.40})
	case EvidenceStrong:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.evidence_strong", LogOddsDelta: -0.60})
	}
	if priorFelonies > 0 {
		factors = append(factors, LogOddsFactor{
			LabelKey:     "modern.odds.prior_convictions",
			LogOddsDelta: -math.Min(float64(priorFelonies)*0.25, 0.75),
		})
	}
	witnessDelta := clampApt(rep*0.003+float64(cha-10)*0.025, -0.20, 0.25)
	if math.Abs(witnessDelta) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.char_witness", LogOddsDelta: witnessDelta})
	}
	if hasTaxRetainer {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.tax_retainer", LogOddsDelta: 0.25})
	}
	return ComputeLogOdds(baseRate, factors, minP, maxP)
}

// ComputeSentencingMonths computes USSG-scaled statutory trial sentence and discounted plea term in months.
func ComputeSentencingMonths(class string, illicitUSD kernel.Amount, priorFelonies int, sentencingMult float64, victimInjured bool) (trialMonths, pleaMonths int) {
	if sentencingMult <= 0 {
		sentencingMult = 1.0
	}
	illicitDollars := float64(illicitUSD) / 100.0
	var base float64
	switch class {
	case OffenseClassMisdemeanor:
		base = 6.0
		if priorFelonies > 0 {
			base = 9.0
		}
	case OffenseClassFelProperty:
		base = 12.0 + 8.0*math.Log10(math.Max(1.0, illicitDollars/5_000.0))
	case OffenseClassFelViolent:
		base = 48.0
		if victimInjured {
			base += 18.0
		}
	case OffenseClassFelOrganized:
		base = 36.0 + 24.0*math.Log10(math.Max(1.0, illicitDollars/25_000.0))
	default: // OffenseClassFelWhiteCol
		base = 12.0 + 38.0*math.Log10(math.Max(1.0, illicitDollars/25_000.0))
	}

	priorsMult := 1.0 + 0.25*math.Min(float64(max(priorFelonies, 0)), 3.0)
	rawTrial := math.Round(base * priorsMult * sentencingMult)
	trialMonths = int(clampApt(rawTrial, 6, 180))

	if class == OffenseClassMisdemeanor && priorFelonies == 0 {
		return trialMonths, 0
	}
	pleaMonths = int(math.Round(float64(trialMonths) * 0.60))
	if pleaMonths < 6 {
		pleaMonths = 6
	}
	return trialMonths, pleaMonths
}

// ScaledLegalDefenseCostUSD returns CPI/offense-class-scaled private or elite legal defense retainer in USD minor units.
// Keeps canonical high-wealth tax retainers ($25K/$120K) when no active Tier 1/Tier 2 PendingCase applies.
func ScaledLegalDefenseCostUSD(tier int, pending *LegalCase) kernel.Amount {
	switch tier {
	case 1:
		if pending != nil {
			switch pending.Class {
			case OffenseClassMisdemeanor, OffenseClassFelProperty, OffenseClassFelViolent:
				return 350_000 // $3,500
			case OffenseClassFelOrganized:
				return 1_000_000 // $10,000
			}
		}
		return 2_500_000 // $25,000
	case 2:
		if pending != nil {
			switch pending.Class {
			case OffenseClassMisdemeanor, OffenseClassFelProperty, OffenseClassFelViolent:
				return 2_000_000 // $20,000
			case OffenseClassFelOrganized:
				return 4_500_000 // $45,000
			}
		}
		return 12_000_000 // $120,000
	default:
		return 0
	}
}

// ComputeParoleOdds evaluates parole board release probability anchored at BJS 40% base.
func ComputeParoleOdds(goodBehavior float64, prisonEdu bool, firstOffender bool, defenseTier int, infractions int, guardPullBonus float64) LogOddsResult {
	var factors []LogOddsFactor
	if delta := (goodBehavior - 50.0) * 0.025; math.Abs(delta) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.good_behavior", LogOddsDelta: clampApt(delta, -1.0, 1.25)})
	}
	if prisonEdu {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.prison_edu", LogOddsDelta: 0.50})
	}
	if firstOffender {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.first_offender", LogOddsDelta: 0.40})
	}
	if defenseTier == 1 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.legal_counsel", LogOddsDelta: 0.35})
	} else if defenseTier >= 2 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.legal_counsel", LogOddsDelta: 0.60})
	}
	if infractions > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.infractions", LogOddsDelta: -float64(infractions) * 0.75})
	}
	if guardPullBonus > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.guard_pull", LogOddsDelta: guardPullBonus})
	}
	return ComputeLogOdds(0.40, factors, 0.08, 0.90)
}

// ExpungementWaitAndFee returns mandatory clean wait ticks and filing fee USD minor units by offense class.
func ExpungementWaitAndFee(class string) (waitMonths int, feeUSD kernel.Amount, baseOdds float64) {
	switch class {
	case OffenseClassMisdemeanor:
		return 36, 100_000, 0.78
	case OffenseClassFelProperty, OffenseClassFelWhiteCol:
		return 60, 350_000, 0.60
	default: // violent / organized
		return 120, 800_000, 0.35
	}
}

// ComputeExpungementOdds computes criminal record expungement/pardon approval odds.
func ComputeExpungementOdds(rec ConvictionRecord, defenseTier int, rep float64, employed, hasEduOrGED bool, unexpungedCount int) LogOddsResult {
	_, _, baseRate := ExpungementWaitAndFee(rec.Class)
	var factors []LogOddsFactor
	if defenseTier == 1 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.legal_counsel", LogOddsDelta: 0.35})
	} else if defenseTier >= 2 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.legal_counsel", LogOddsDelta: 0.70})
	}
	if rep >= 40 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.reputation", LogOddsDelta: 0.35})
	} else if rep < 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.reputation", LogOddsDelta: -0.35})
	}
	if employed {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.steady_employment", LogOddsDelta: 0.30})
	}
	if hasEduOrGED {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.prison_edu", LogOddsDelta: 0.25})
	}
	if unexpungedCount > 1 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.prior_convictions", LogOddsDelta: -0.30 * float64(unexpungedCount-1)})
	}
	return ComputeLogOdds(baseRate, factors, 0.10, 0.95)
}

// EvaluateCriminalCareerImpact evaluates hiring hard-blocks and log-odds penalties from unexpunged convictions.
func EvaluateCriminalCareerImpact(record []ConvictionRecord, sectorID string, rung int, prisonEdu bool) (blocked bool, logOddsDelta float64) {
	return EvaluateCriminalCareerImpactForTrack(record, sectorID, "", rung, prisonEdu)
}

// EvaluateCriminalCareerImpactForTrack evaluates hiring hard-blocks and log-odds penalties across both sector and career track.
func EvaluateCriminalCareerImpactForTrack(record []ConvictionRecord, sectorID, trackID string, rung int, prisonEdu bool) (blocked bool, logOddsDelta float64) {
	if len(record) == 0 {
		return false, 0
	}
	hasMisd := false
	hasFel := false
	hasWhiteCol := false
	for _, r := range record {
		if r.Expunged {
			continue
		}
		switch r.Class {
		case OffenseClassMisdemeanor:
			hasMisd = true
		case OffenseClassFelWhiteCol:
			hasFel = true
			hasWhiteCol = true
		default:
			hasFel = true
		}
	}
	if !hasMisd && !hasFel {
		return false, 0
	}

	if hasWhiteCol && (sectorID == "finance" || rung >= 4) {
		return true, -2.5
	}
	if hasFel {
		isScienceTrack := trackID == "science" || (trackID == "" && sectorID == "science")
		if sectorID == "defense" || (sectorID == "finance" && rung >= 2) || (isScienceTrack && rung >= 3) {
			return true, -2.5
		}
		pen := -0.25
		if rung >= 2 {
			pen = -0.85
		}
		if prisonEdu {
			pen += 0.35 // RAND correctional education offset
		}
		return false, pen
	}
	if hasMisd && rung >= 2 {
		return false, -0.25
	}
	return false, 0
}

// EvaluateCriminalVisaImpact computes country-authentic visa inadmissibility and log-odds penalties.
// Strict regimes (INA §212 / IRPA) retain felony bars until 5y/10y post-completion even if expunged domestically;
// moderate regimes (EU/Schengen) clear once legally expunged.
func EvaluateCriminalVisaImpact(record []ConvictionRecord, visaStrictness string, nowTick kernel.Tick) (hardBlocked bool, logOddsDelta float64) {
	if len(record) == 0 {
		return false, 0
	}
	if visaStrictness == "" {
		visaStrictness = VisaCrimModerate
	}

	for _, r := range record {
		isMisd := r.Class == OffenseClassMisdemeanor
		isSevere := r.Class == OffenseClassFelViolent || r.Class == OffenseClassFelOrganized
		doneTick := r.CompletedTick
		if doneTick == 0 {
			doneTick = r.ConvictedTick + kernel.Tick(r.SentenceMonths)
		}
		waiverMonths := kernel.Tick(60)
		if isSevere {
			waiverMonths = 120
		}
		withinWaiver := nowTick < doneTick+waiverMonths

		switch visaStrictness {
		case VisaCrimStrict:
			if isMisd {
				if !r.Expunged && r.SentenceMonths <= 6 {
					logOddsDelta = math.Min(logOddsDelta, -0.35)
				} else if !r.Expunged {
					logOddsDelta = math.Min(logOddsDelta, -1.10)
				}
				continue
			}
			// Felony under strict jurisdiction: domestic expungement does NOT waive within 5y/10y wait.
			if !r.Expunged || withinWaiver {
				return true, -2.80
			}
			logOddsDelta = math.Min(logOddsDelta, -0.90)
		case VisaCrimModerate:
			if r.Expunged {
				continue
			}
			if isSevere {
				return true, -2.20
			}
			if isMisd {
				logOddsDelta = math.Min(logOddsDelta, -0.25)
			} else {
				logOddsDelta = math.Min(logOddsDelta, -1.10)
			}
		default: // VisaCrimLenient
			if !r.Expunged && isSevere {
				logOddsDelta = math.Min(logOddsDelta, -0.60)
			}
		}
	}
	return false, logOddsDelta
}

// RegionalSyndicateArchetype derives the syndicate archetype code for v0.17.1 bridge tagging.
func RegionalSyndicateArchetype(iso, region string) string {
	u := strings.ToUpper(strings.TrimSpace(iso))
	switch u {
	case "MEX", "COL", "BRA", "PER", "VEN", "ECU", "SLV":
		return "cartel"
	case "RUS", "UKR", "BLR", "KAZ", "GEO", "ARM", "AZE":
		return "bratva_eurasian"
	case "CHN", "HKG", "MAC", "TWN", "JPN", "SGP", "KOR":
		return "triad_yakuza"
	case "EST", "LVA", "LTU", "NLD", "SWE":
		return "cyber_syndicate"
	case "CHE", "LUX", "CYM", "USA", "GBR":
		return "white_collar_ring"
	}
	if strings.Contains(strings.ToLower(region), "latin") {
		return "cartel"
	}
	if strings.Contains(strings.ToLower(region), "east_asia") {
		return "triad_yakuza"
	}
	return "mafia_camorra"
}

// PrisonDailyWear computes country-calibrated monthly institutional health wear in [-0.80, -0.25].
func PrisonDailyWear(ruleOfLaw float64) float64 {
	if ruleOfLaw >= 75 {
		return -0.25
	}
	if ruleOfLaw >= 45 {
		return -0.45
	}
	return -0.80
}

// IsPublicExpressionExposed reports whether an adult's visible non-cis/non-hetero identity triggers public morality enforcement in iso3.
func IsPublicExpressionExposed(iso3, cityDefID, bioSex, genderID, orientation string, discreetMode bool) bool {
	if discreetMode {
		return false
	}
	law, ok := IdentityFamilyLawFor(iso3)
	if !ok {
		return false
	}
	effTier := EffectiveUnionTierForCity(iso3, cityDefID)
	restricted := law.PublicExpressionRestricted || effTier == UnionCriminalizedPrison || effTier == UnionCriminalizedCapital
	if !restricted {
		return false
	}
	defGender := GenderMan
	if bioSex == BioSexFemale {
		defGender = GenderWoman
	}
	transOrNB := genderID != "" && genderID != defGender
	nonHetero := orientation == OrientHomo || orientation == OrientBi
	return transOrNB || nonHetero
}

// CountActiveConvictions returns counts of unexpunged total convictions and unexpunged felonies.
func CountActiveConvictions(record []ConvictionRecord) (total, felonies int) {
	for _, r := range record {
		if r.Expunged {
			continue
		}
		total++
		if r.Class != OffenseClassMisdemeanor {
			felonies++
		}
	}
	return total, felonies
}

// HasPendingInterruptStorylet reports whether ws already queues a PendingInterrupt matching storyletID.
func HasPendingInterruptStorylet(ws *kernel.WorldState, storyletID string) bool {
	if ws == nil || storyletID == "" {
		return false
	}
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == storyletID {
			return true
		}
	}
	return false
}

// FormatUSDDisplay renders integer USD minor units as a readable USD currency string without external imports.
func FormatUSDDisplay(minor kernel.Amount) string {
	neg := minor < 0
	abs := minor
	if neg {
		abs = -abs
	}
	dollars := int64(abs) / 100
	s := fmt.Sprintf("%d", dollars)
	n := len(s)
	if n > 3 {
		var parts []string
		for n > 3 {
			parts = append(parts, s[n-3:n])
			n -= 3
		}
		parts = append(parts, s[:n])
		for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
			parts[i], parts[j] = parts[j], parts[i]
		}
		s = strings.Join(parts, ",")
	}
	if neg {
		return "-$" + s
	}
	return "$" + s
}

// BuildLegalCase constructs a country- and prior-record-calibrated pretrial criminal case.
func BuildLegalCase(
	rng *kernel.RNG,
	now kernel.Tick,
	offenseID, class, iso3 string,
	illicitUSD kernel.Amount,
	priorFelonies int,
	gov CountryGovernanceProfile,
	victimInjured bool,
) LegalCase {
	if class == "" {
		class = OffenseClassFelProperty
	}
	if illicitUSD < 0 {
		illicitUSD = 0
	}
	trialMo, pleaMo := ComputeSentencingMonths(class, illicitUSD, priorFelonies, gov.SentencingMult, victimInjured)

	ev := EvidenceModerate
	if rng != nil {
		roll := rng.Float64()
		strongThresh := clampApt(0.28*gov.EnforcementClearanceMult, 0.15, 0.55)
		if roll < strongThresh {
			ev = EvidenceStrong
		} else if roll > 0.72 {
			ev = EvidenceWeak
		}
	}

	var bailUSD kernel.Amount
	switch class {
	case OffenseClassMisdemeanor:
		bailUSD = 150_000 // $1,500
	case OffenseClassFelProperty:
		bailUSD = maxAmtLocal(800_000, illicitUSD/3)
		if bailUSD > 10_000_000 {
			bailUSD = 10_000_000
		}
	case OffenseClassFelViolent, OffenseClassFelOrganized:
		bailUSD = maxAmtLocal(2_500_000, illicitUSD/2)
		if bailUSD > 25_000_000 {
			bailUSD = 25_000_000
		}
	default: // OffenseClassFelWhiteCol
		bailUSD = maxAmtLocal(1_500_000, illicitUSD/3)
		if bailUSD > 50_000_000 {
			bailUSD = 50_000_000
		}
	}

	pleaFine := maxAmtLocal(100_000, illicitUSD/2)
	trialFine := maxAmtLocal(250_000, illicitUSD+illicitUSD/2)
	if class == OffenseClassMisdemeanor && illicitUSD < 200_000 {
		pleaFine = 50_000
		trialFine = 150_000
	}

	return LegalCase{
		CaseID:           fmt.Sprintf("case_%s_%d", offenseID, now),
		OffenseID:        offenseID,
		Class:            class,
		CountryISO3:      strings.ToUpper(strings.TrimSpace(iso3)),
		IllicitUSD:       illicitUSD,
		EvidenceStrength: ev,
		BailUSD:          bailUSD,
		PleaMonths:       pleaMo,
		PleaFineUSD:      pleaFine,
		TrialMonths:      trialMo,
		TrialFineUSD:     trialFine,
		ArrestedTick:     now,
		TrialTick:        now + 2,
		VictimInjured:    victimInjured,
	}
}

func maxAmtLocal(a, b kernel.Amount) kernel.Amount {
	if a >= b {
		return a
	}
	return b
}

// BuildArrestBookingInterrupt creates the blocking arrest & bail pretrial interrupt.
func BuildArrestBookingInterrupt(now kernel.Tick, lc LegalCase) kernel.PendingInterrupt {
	bailStr := FormatUSDDisplay(lc.BailUSD)
	bondFee := maxAmtLocal(15_000, lc.BailUSD/10)
	bondStr := FormatUSDDisplay(bondFee)
	opRef := kernel.NewTextRef("modern.crime.offense."+lc.OffenseID, nil)
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", StoryletCriminalArrestBooking, now),
		StoryletID: StoryletCriminalArrestBooking,
		Tick:       now,
		PhaseOrder: int(kernel.PhasePlayer),
		Title:      kernel.NewTextRef("modern.story.criminal_arrest_booking.title", nil),
		Body: kernel.NewTextRef("modern.story.criminal_arrest_booking.body", map[string]kernel.ParamValue{
			"Op":   kernel.RefParam(opRef),
			"Bail": kernel.StrParam(bailStr),
		}),
		Amount: lc.BailUSD,
		Choices: []kernel.InterruptChoice{
			{
				ID: "post_bail",
				Label: kernel.NewTextRef("modern.story.criminal_arrest_booking.bail", map[string]kernel.ParamValue{
					"Bail": kernel.StrParam(bailStr),
				}),
			},
			{
				ID: "use_bondsman",
				Label: kernel.NewTextRef("modern.story.criminal_arrest_booking.bondsman", map[string]kernel.ParamValue{
					"BondFee": kernel.StrParam(bondStr),
				}),
			},
			{
				ID:    "wait_detained",
				Label: kernel.NewTextRef("modern.story.criminal_arrest_booking.detained", nil),
			},
		},
	}
}

// BuildCriminalCourtInterrupt creates the blocking court arraignment & trial interrupt.
func BuildCriminalCourtInterrupt(now kernel.Tick, lc LegalCase, trialAcquittalOdds float64) kernel.PendingInterrupt {
	pleaFineStr := FormatUSDDisplay(lc.PleaFineUSD)
	oddsPct := int(math.Round(clampApt(trialAcquittalOdds, 0.01, 0.99) * 100))
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", StoryletCriminalCourtHearing, now),
		StoryletID: StoryletCriminalCourtHearing,
		Tick:       now,
		PhaseOrder: int(kernel.PhasePlayer),
		Title:      kernel.NewTextRef("modern.story.criminal_court_hearing.title", nil),
		Body: kernel.NewTextRef("modern.story.criminal_court_hearing.body", map[string]kernel.ParamValue{
			"PleaMonths":  kernel.IntParam(int64(lc.PleaMonths)),
			"PleaFine":    kernel.StrParam(pleaFineStr),
			"TrialOdds":   kernel.IntParam(int64(oddsPct)),
			"TrialMonths": kernel.IntParam(int64(lc.TrialMonths)),
		}),
		Choices: []kernel.InterruptChoice{
			{
				ID: "accept_plea",
				Label: kernel.NewTextRef("modern.story.criminal_court_hearing.plea", map[string]kernel.ParamValue{
					"PleaMonths": kernel.IntParam(int64(lc.PleaMonths)),
				}),
			},
			{
				ID: "contest_trial",
				Label: kernel.NewTextRef("modern.story.criminal_court_hearing.trial", map[string]kernel.ParamValue{
					"TrialOdds":   kernel.IntParam(int64(oddsPct)),
					"TrialMonths": kernel.IntParam(int64(lc.TrialMonths)),
				}),
			},
		},
	}
}

// BuildPrisonParoleInterrupt creates the blocking parole review interrupt.
func BuildPrisonParoleInterrupt(now kernel.Tick, servedMonths int, paroleOdds float64) kernel.PendingInterrupt {
	oddsPct := int(math.Round(clampApt(paroleOdds, 0.01, 0.99) * 100))
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", StoryletPrisonParoleHearing, now),
		StoryletID: StoryletPrisonParoleHearing,
		Tick:       now,
		PhaseOrder: int(kernel.PhaseEvents),
		Title:      kernel.NewTextRef("modern.story.prison_parole_hearing.title", nil),
		Body: kernel.NewTextRef("modern.story.prison_parole_hearing.body", map[string]kernel.ParamValue{
			"Served": kernel.IntParam(int64(servedMonths)),
			"Odds":   kernel.IntParam(int64(oddsPct)),
		}),
		Choices: []kernel.InterruptChoice{
			{
				ID:    "argue_rehab",
				Label: kernel.NewTextRef("modern.story.prison_parole_hearing.argue", nil),
			},
			{
				ID:    "retain_counsel",
				Label: kernel.NewTextRef("modern.story.prison_parole_hearing.counsel", nil),
			},
		},
	}
}
