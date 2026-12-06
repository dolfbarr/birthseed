package modern

import (
	"math"
	"slices"
	"strings"

	"worldline/internal/kernel"
)

// Closed 4 Household Finance schemes (v0.12.1 + Audit #2 Partner-Supported).
const (
	FinanceModeSeparate         = "separate"
	FinanceModeProportional     = "proportional_split"
	FinanceModeJointPool        = "joint_pool"
	FinanceModePartnerSupported = "partner_supported"
)

// DisputeState tracks one active relationship dispute for v0.12.1 reconciliation loop.
type DisputeState struct {
	ID                string          `json:"id"`
	PartnerID         kernel.EntityID `json:"partner_id"`
	Topic             string          `json:"topic"` // finances, neglect, values_traits, parenting, poly_jealousy, rushed_marriage, infidelity_aftermath
	Severity          int             `json:"severity"`
	CreatedTick       kernel.Tick     `json:"created_tick"`
	LastEscalatedTick kernel.Tick     `json:"last_escalated_tick,omitempty"`
}

// Canonical dispute topics.
const (
	DisputeTopicFinances            = "finances"
	DisputeTopicNeglect             = "neglect"
	DisputeTopicValuesTraits        = "values_traits"
	DisputeTopicParenting           = "parenting"
	DisputeTopicPolyJealousy        = "poly_jealousy"
	DisputeTopicRushedMarriage      = "rushed_marriage"
	DisputeTopicInfidelityAftermath = "infidelity_aftermath"
)

// Six interactive dispute resolution actions (`CmdResolveDispute`).
const (
	DisputeActTalkItOut       = "talk_it_out"
	DisputeActCompromise      = "compromise"
	DisputeActApologize       = "apologize"
	DisputeActCounseling      = "couples_counseling"
	DisputeActTrialSeparation = "trial_separation"
	DisputeActUltimatum       = "ultimatum_or_escalate"
)

// Personality trait strings referenced by v0.12.1 relationship odds & buffers.
const (
	TraitEmpathetic  = "empathetic"
	TraitCalculating = "calculating"
	TraitLoyal       = "loyal"
	TraitFrugal      = "frugal"
	TraitAmbitious   = "ambitious"
	TraitRiskTaker   = "risk_taker"
)

// MaritalPropertyRegime and DivorceAccessTier constants.
const (
	MaritalPropCommunity  = "community_marital_gain"
	MaritalPropEquitable  = "equitable_distribution"
	MaritalPropSeparation = "separation_religious_plural"

	DivorceNoFault     = "no_fault"
	DivorceFaultOrWait = "fault_or_wait"
	DivorceCivilBanned = "civil_banned"
)

// Programmatic v0.12.1 relationship crisis storylet IDs.
const (
	StoryletRomanceActiveDispute      = "romance_active_dispute"
	StoryletRomanceWorkaholicNeglect  = "romance_workaholic_neglect"
	StoryletRomanceLDRCrossroads      = "romance_ldr_crossroads"
	StoryletRomanceFinancialStrain    = "romance_financial_strain"
	StoryletRomanceTemptation         = "romance_temptation"
	StoryletRomanceBetrayalDiscovered = "romance_betrayal_discovered"
)

// Additional Relation.Meta keys for v0.12.1 conflicts, counseling, and LDR travel.
const (
	MetaCounselingUntil   = "counseling_until"
	MetaBetrayalScarUntil = "betrayal_scar_until"
	MetaLDRTravelActive   = "ldr_travel_active"
)

// MaritalLawProfile encodes a country's marital property and civil divorce rules.
type MaritalLawProfile struct {
	MaritalProp   string `json:"marital_prop"`
	DivorceAccess string `json:"divorce_access"`
}

// MaritalLawProfileForISO returns deterministic World Bank WBL-grounded marital property & divorce rules for any ISO3 nation.
func MaritalLawProfileForISO(iso3 string) MaritalLawProfile {
	upper := strings.ToUpper(strings.TrimSpace(iso3))
	prop := MaritalPropCommunity
	switch upper {
	case "USA", "GBR", "CAN", "AUS", "NZL", "IRL", "SGP", "HKG", "IND", "JPN", "KOR", "ISR", "AUT", "NGA", "ZAF", "KEN", "GHA":
		prop = MaritalPropEquitable
	case "SAU", "ARE", "EGY", "PAK", "IRN", "IDN", "MYS", "QAT", "KWT", "OMN", "BHR", "JOR", "MAR", "DZA", "TUN":
		prop = MaritalPropSeparation
	}

	divAccess := DivorceNoFault
	switch upper {
	case "PHL":
		divAccess = DivorceCivilBanned
	case "SGP", "IRL", "POL", "ISR", "SAU", "ARE", "EGY", "PAK", "IRN", "IDN", "MYS", "IND", "NGA", "TUR":
		divAccess = DivorceFaultOrWait
	}
	return MaritalLawProfile{
		MaritalProp:   prop,
		DivorceAccess: divAccess,
	}
}

// NormalizeFinanceMode returns a valid canonical HouseholdFinanceMode.
func NormalizeFinanceMode(mode string) string {
	switch mode {
	case FinanceModeProportional, FinanceModeJointPool, FinanceModePartnerSupported:
		return mode
	default:
		return FinanceModeSeparate
	}
}

// SeparationStressLoad returns monthly ambient stress contribution when a spouse union is separated.
func SeparationStressLoad(stage string) float64 {
	if stage == StageSeparated {
		return 0.80
	}
	return 0.0
}

// HasDisputeForPartner reports whether partnerID currently has an active unresolved DisputeState.
func HasDisputeForPartner(disputes []DisputeState, partnerID kernel.EntityID) bool {
	for _, d := range disputes {
		if d.PartnerID == partnerID {
			return true
		}
	}
	return false
}

// GetDisputeForPartner finds the active DisputeState for partnerID, if any.
func GetDisputeForPartner(disputes []DisputeState, partnerID kernel.EntityID) (DisputeState, bool) {
	for _, d := range disputes {
		if d.PartnerID == partnerID {
			return d, true
		}
	}
	return DisputeState{}, false
}

// UpsertDispute replaces or appends a partner dispute deterministically in ascending PartnerID order.
func UpsertDispute(disputes []DisputeState, d DisputeState) []DisputeState {
	out := make([]DisputeState, 0, len(disputes)+1)
	replaced := false
	for _, cur := range disputes {
		if cur.PartnerID == d.PartnerID {
			if !replaced {
				out = append(out, d)
				replaced = true
			}
			continue
		}
		out = append(out, cur)
	}
	if !replaced {
		out = append(out, d)
	}
	slices.SortFunc(out, func(a, b DisputeState) int {
		if a.PartnerID < b.PartnerID {
			return -1
		}
		if a.PartnerID > b.PartnerID {
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out
}

// RemoveDispute deletes any active dispute targeting partnerID.
func RemoveDispute(disputes []DisputeState, partnerID kernel.EntityID) []DisputeState {
	out := make([]DisputeState, 0, len(disputes))
	for _, cur := range disputes {
		if cur.PartnerID != partnerID {
			out = append(out, cur)
		}
	}
	return out
}

// ComputeDisputeResolutionOdds returns transparent ComputeLogOdds probabilities for stochastic dispute actions.
func ComputeDisputeResolutionOdds(actionKind string, trust, strain, charismaBias float64, actorTraits []string, repeatedTopic bool) LogOddsResult {
	var factors []LogOddsFactor
	switch actionKind {
	case DisputeActTalkItOut:
		factors = append(factors,
			LogOddsFactor{LabelKey: "modern.odds.trust", LogOddsDelta: (trust - 50.0) * 0.025},
			LogOddsFactor{LabelKey: "modern.odds.strain", LogOddsDelta: -(strain - 40.0) * 0.020},
			LogOddsFactor{LabelKey: "modern.odds.charisma", LogOddsDelta: charismaBias * 4.0},
		)
		if HasTrait(actorTraits, TraitEmpathetic) {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.empathetic", LogOddsDelta: 0.45})
		}
		if HasTrait(actorTraits, TraitCalculating) {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.calculating", LogOddsDelta: -0.35})
		}
		return ComputeLogOdds(0.52, factors, 0.12, 0.92)
	case DisputeActApologize:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.charisma", LogOddsDelta: charismaBias * 3.0})
		if trust >= 55 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.trust", LogOddsDelta: 0.30})
		}
		if repeatedTopic {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.strain", LogOddsDelta: -0.35})
		}
		return ComputeLogOdds(0.60, factors, 0.15, 0.92)
	case DisputeActUltimatum:
		factors = append(factors,
			LogOddsFactor{LabelKey: "modern.odds.trust", LogOddsDelta: (trust - 50.0) * 0.022},
			LogOddsFactor{LabelKey: "modern.odds.strain", LogOddsDelta: -(strain - 50.0) * 0.028},
			LogOddsFactor{LabelKey: "modern.odds.charisma", LogOddsDelta: charismaBias * 2.5},
		)
		return ComputeLogOdds(0.40, factors, 0.08, 0.85)
	default:
		return LogOddsResult{BaseRate: 1.0, FinalOdds: 1.0}
	}
}

// ComputePartnerSupportedConsentOdds evaluates partner willingness for FinanceModePartnerSupported.
func ComputePartnerSupportedConsentOdds(trust float64, supporterTraits []string, justifiedNeed bool) LogOddsResult {
	factors := []LogOddsFactor{
		{LabelKey: "modern.odds.trust", LogOddsDelta: (trust - 55.0) * 0.020},
	}
	if HasTrait(supporterTraits, TraitEmpathetic) || HasTrait(supporterTraits, TraitLoyal) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.loyal", LogOddsDelta: 0.55})
	}
	if HasTrait(supporterTraits, TraitCalculating) || HasTrait(supporterTraits, TraitFrugal) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.frugal", LogOddsDelta: -0.65})
	}
	if justifiedNeed {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.intent", LogOddsDelta: 0.65})
	} else {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lifestyle", LogOddsDelta: -0.45})
	}
	return ComputeLogOdds(0.45, factors, 0.10, 0.95)
}

// ComputePartnerRelocateOdds evaluates whether an engaged/married/cohabiting partner moves with the actor.
func ComputePartnerRelocateOdds(stage string, trust, wageRatio float64, partnerRung int, partnerTraits []string) LogOddsResult {
	base := 0.35
	switch stage {
	case StageMarried, StageCivilUnion:
		base = 0.65
	case StageEngaged, StageCohabiting:
		base = 0.50
	}
	factors := []LogOddsFactor{
		{LabelKey: "modern.odds.trust", LogOddsDelta: (trust - 60.0) * 0.030},
	}
	if wageRatio > 1.15 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lifestyle", LogOddsDelta: math.Min(0.60, (wageRatio-1.0)*0.40)})
	} else if wageRatio < 0.85 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lifestyle", LogOddsDelta: -0.40})
	}
	if partnerRung >= 3 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.ambition", LogOddsDelta: -float64(partnerRung-2) * 0.25})
	}
	if HasTrait(partnerTraits, TraitLoyal) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.loyal", LogOddsDelta: 0.45})
	}
	if HasTrait(partnerTraits, TraitAmbitious) && partnerRung >= 2 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.ambitious", LogOddsDelta: -0.35})
	}
	return ComputeLogOdds(base, factors, 0.10, 0.94)
}

// ComputeMonthlyInfidelityHazard returns per-tick hazard; guaranteed 0 when relationship is healthy.
func ComputeMonthlyInfidelityHazard(strain, romance, trust float64, ldrMonths int, traits []string, ticksPerYear int) float64 {
	if strain < 45 && romance > 45 && trust > 60 {
		return 0
	}
	if ticksPerYear <= 0 {
		ticksPerYear = 12
	}
	var factors []LogOddsFactor
	if strain >= 55 {
		d := 0.80
		if strain >= 75 {
			d = 1.40
		}
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.strain", LogOddsDelta: d})
	}
	if romance <= 35 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.romance", LogOddsDelta: 0.70})
	}
	if trust < 40 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.trust", LogOddsDelta: 0.50})
	}
	if ldrMonths >= 9 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.strain", LogOddsDelta: 0.65})
	}
	if HasTrait(traits, TraitRiskTaker) || HasTrait(traits, TraitCalculating) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.risk_taker", LogOddsDelta: 0.55})
	}
	damper := 1.0
	if HasTrait(traits, TraitLoyal) || HasTrait(traits, TraitEmpathetic) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.loyal", LogOddsDelta: -1.20})
		damper = 0.30
	}
	res := ComputeLogOdds(0.04, factors, 0.005, 0.45)
	pAnnual := math.Min(0.95, res.FinalOdds*damper)
	return AnnualToTickHazard(pAnnual, int64(ticksPerYear))
}

// ComputeDivorceAssetShareFrac computes spouse asset share fraction over marital net-worth gains.
func ComputeDivorceAssetShareFrac(law MaritalLawProfile, hasPrenup, voluntaryIdleDependent bool) float64 {
	if hasPrenup {
		return 0.25
	}
	switch law.MaritalProp {
	case MaritalPropSeparation:
		return 0.15
	case MaritalPropEquitable:
		if voluntaryIdleDependent {
			return 0.35
		}
		return 0.50
	default:
		return 0.50
	}
}

// ComputeDivorceLegalFee calculates SFC divorce legal filing fees in local currency mitigated by LegalDefenseTier.
func ComputeDivorceLegalFee(mode string, maritalGainsLocal, scaledWage kernel.Amount, legalDefenseTier int) kernel.Amount {
	if scaledWage < 500 {
		scaledWage = 500
	}
	var rawFee kernel.Amount
	switch mode {
	case "amicable":
		f, _ := kernel.MulDiv(scaledWage, 50, 100)
		rawFee = f
	case "annulment":
		f, _ := kernel.MulDiv(scaledWage, 200, 100)
		rawFee = f
	default: // "contested"
		minFee, _ := kernel.MulDiv(scaledWage, 150, 100)
		pctFee := kernel.Amount(0)
		if maritalGainsLocal > 0 {
			pctFee, _ = kernel.MulDiv(maritalGainsLocal, 5, 100)
		}
		maxCap := scaledWage * 30 // 30x monthly formal wage cap (scales uniformly across currencies)
		if maxCap < minFee {
			maxCap = minFee
		}
		rawFee = pctFee
		if rawFee < minFee {
			rawFee = minFee
		}
		if rawFee > maxCap {
			rawFee = maxCap
		}
	}
	mitBps := int64(100)
	switch {
	case legalDefenseTier >= 3:
		mitBps = 55
	case legalDefenseTier == 2:
		mitBps = 70
	case legalDefenseTier == 1:
		mitBps = 85
	}
	if adj, err := kernel.MulDiv(rawFee, mitBps, 100); err == nil && adj >= 200 {
		rawFee = adj
	}
	if rawFee < 200 {
		rawFee = 200
	}
	return rawFee
}

// ComputeAlimonyMonthly computes time-limited spousal support for long marriages (`>=5y`) with large earning gaps (`>2.5x`).
func ComputeAlimonyMonthly(marriageMonths int, payerIncome, recipientIncome kernel.Amount, recipientPausedForChild bool) (amount kernel.Amount, durationMonths int) {
	if marriageMonths < 60 {
		return 0, 0
	}
	if !recipientPausedForChild && payerIncome*10 <= recipientIncome*25 {
		return 0, 0
	}
	diff := payerIncome - recipientIncome
	if diff <= 0 {
		return 0, 0
	}
	amt, err := kernel.MulDiv(diff, 18, 100)
	if err != nil || amt <= 0 {
		return 0, 0
	}
	dur := marriageMonths / 3
	if dur > 60 {
		dur = 60
	}
	if dur < 6 {
		dur = 6
	}
	return amt, dur
}
