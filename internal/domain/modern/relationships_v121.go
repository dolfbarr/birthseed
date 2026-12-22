package modern

import (
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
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

var maritalLawByISO3 = map[string]MaritalLawProfile{
	// 6.1 North America (4)
	"CAN": {MaritalPropEquitable, DivorceNoFault},
	"MEX": {MaritalPropCommunity, DivorceNoFault},
	"PRI": {MaritalPropCommunity, DivorceNoFault},
	"USA": {MaritalPropEquitable, DivorceNoFault},

	// 6.2 Europe (47)
	"ALB": {MaritalPropCommunity, DivorceNoFault},
	"AND": {MaritalPropCommunity, DivorceNoFault},
	"ARM": {MaritalPropCommunity, DivorceNoFault},
	"AUT": {MaritalPropEquitable, DivorceNoFault},
	"AZE": {MaritalPropCommunity, DivorceNoFault},
	"BEL": {MaritalPropCommunity, DivorceNoFault},
	"BGR": {MaritalPropCommunity, DivorceNoFault},
	"BIH": {MaritalPropCommunity, DivorceNoFault},
	"BLR": {MaritalPropCommunity, DivorceNoFault},
	"CHE": {MaritalPropCommunity, DivorceNoFault},
	"CYP": {MaritalPropCommunity, DivorceNoFault},
	"CZE": {MaritalPropCommunity, DivorceNoFault},
	"DEU": {MaritalPropCommunity, DivorceNoFault},
	"DNK": {MaritalPropCommunity, DivorceNoFault},
	"ESP": {MaritalPropCommunity, DivorceNoFault},
	"EST": {MaritalPropCommunity, DivorceNoFault},
	"FIN": {MaritalPropCommunity, DivorceNoFault},
	"FRA": {MaritalPropCommunity, DivorceNoFault},
	"GBR": {MaritalPropEquitable, DivorceNoFault},
	"GEO": {MaritalPropCommunity, DivorceNoFault},
	"GRC": {MaritalPropCommunity, DivorceNoFault},
	"HRV": {MaritalPropCommunity, DivorceNoFault},
	"HUN": {MaritalPropCommunity, DivorceNoFault},
	"IRL": {MaritalPropEquitable, DivorceFaultOrWait},
	"ISL": {MaritalPropCommunity, DivorceNoFault},
	"ITA": {MaritalPropCommunity, DivorceNoFault},
	"LIE": {MaritalPropEquitable, DivorceNoFault},
	"LTU": {MaritalPropCommunity, DivorceNoFault},
	"LUX": {MaritalPropCommunity, DivorceNoFault},
	"LVA": {MaritalPropCommunity, DivorceNoFault},
	"MCO": {MaritalPropCommunity, DivorceNoFault},
	"MDA": {MaritalPropCommunity, DivorceNoFault},
	"MKD": {MaritalPropCommunity, DivorceNoFault},
	"MLT": {MaritalPropCommunity, DivorceFaultOrWait},
	"MNE": {MaritalPropCommunity, DivorceNoFault},
	"NLD": {MaritalPropCommunity, DivorceNoFault},
	"NOR": {MaritalPropCommunity, DivorceNoFault},
	"POL": {MaritalPropCommunity, DivorceFaultOrWait},
	"PRT": {MaritalPropCommunity, DivorceNoFault},
	"ROU": {MaritalPropCommunity, DivorceNoFault},
	"RUS": {MaritalPropCommunity, DivorceNoFault},
	"SMR": {MaritalPropCommunity, DivorceNoFault},
	"SRB": {MaritalPropCommunity, DivorceNoFault},
	"SVK": {MaritalPropCommunity, DivorceNoFault},
	"SVN": {MaritalPropCommunity, DivorceNoFault},
	"SWE": {MaritalPropCommunity, DivorceNoFault},
	"UKR": {MaritalPropCommunity, DivorceNoFault},

	// 6.3 East & Central Asia (13)
	"CHN": {MaritalPropCommunity, DivorceNoFault},
	"HKG": {MaritalPropEquitable, DivorceNoFault},
	"JPN": {MaritalPropEquitable, DivorceNoFault},
	"KAZ": {MaritalPropCommunity, DivorceNoFault},
	"KGZ": {MaritalPropCommunity, DivorceNoFault},
	"KOR": {MaritalPropEquitable, DivorceNoFault},
	"MAC": {MaritalPropCommunity, DivorceNoFault},
	"MNG": {MaritalPropCommunity, DivorceNoFault},
	"PRK": {MaritalPropCommunity, DivorceFaultOrWait},
	"TJK": {MaritalPropCommunity, DivorceNoFault},
	"TKM": {MaritalPropCommunity, DivorceNoFault},
	"TWN": {MaritalPropCommunity, DivorceNoFault},
	"UZB": {MaritalPropCommunity, DivorceNoFault},

	// 6.4 South & Southeast Asia (19)
	"AFG": {MaritalPropSeparation, DivorceFaultOrWait},
	"BGD": {MaritalPropSeparation, DivorceFaultOrWait},
	"BRN": {MaritalPropSeparation, DivorceFaultOrWait},
	"BTN": {MaritalPropEquitable, DivorceNoFault},
	"IDN": {MaritalPropCommunity, DivorceFaultOrWait},
	"IND": {MaritalPropEquitable, DivorceFaultOrWait},
	"KHM": {MaritalPropCommunity, DivorceNoFault},
	"LAO": {MaritalPropCommunity, DivorceNoFault},
	"LKA": {MaritalPropEquitable, DivorceFaultOrWait},
	"MDV": {MaritalPropSeparation, DivorceFaultOrWait},
	"MMR": {MaritalPropSeparation, DivorceFaultOrWait},
	"MYS": {MaritalPropEquitable, DivorceFaultOrWait},
	"NPL": {MaritalPropEquitable, DivorceNoFault},
	"PAK": {MaritalPropSeparation, DivorceFaultOrWait},
	"PHL": {MaritalPropCommunity, DivorceCivilBanned},
	"SGP": {MaritalPropEquitable, DivorceFaultOrWait},
	"THA": {MaritalPropCommunity, DivorceNoFault},
	"TLS": {MaritalPropCommunity, DivorceFaultOrWait},
	"VNM": {MaritalPropCommunity, DivorceNoFault},

	// 6.5 Middle East & North Africa (22)
	"ARE": {MaritalPropSeparation, DivorceFaultOrWait},
	"BHR": {MaritalPropSeparation, DivorceFaultOrWait},
	"DZA": {MaritalPropSeparation, DivorceFaultOrWait},
	"EGY": {MaritalPropSeparation, DivorceFaultOrWait},
	"IRN": {MaritalPropSeparation, DivorceFaultOrWait},
	"IRQ": {MaritalPropSeparation, DivorceFaultOrWait},
	"ISR": {MaritalPropEquitable, DivorceFaultOrWait},
	"JOR": {MaritalPropSeparation, DivorceFaultOrWait},
	"KWT": {MaritalPropSeparation, DivorceFaultOrWait},
	"LBN": {MaritalPropSeparation, DivorceFaultOrWait},
	"LBY": {MaritalPropSeparation, DivorceFaultOrWait},
	"MAR": {MaritalPropSeparation, DivorceFaultOrWait},
	"MRT": {MaritalPropSeparation, DivorceFaultOrWait},
	"OMN": {MaritalPropSeparation, DivorceFaultOrWait},
	"PSE": {MaritalPropSeparation, DivorceFaultOrWait},
	"QAT": {MaritalPropSeparation, DivorceFaultOrWait},
	"SAU": {MaritalPropSeparation, DivorceFaultOrWait},
	"SDN": {MaritalPropSeparation, DivorceFaultOrWait},
	"SYR": {MaritalPropSeparation, DivorceFaultOrWait},
	"TUN": {MaritalPropSeparation, DivorceNoFault},
	"TUR": {MaritalPropCommunity, DivorceNoFault},
	"YEM": {MaritalPropSeparation, DivorceFaultOrWait},

	// 6.6 Latin America, Caribbean & Oceania (40)
	"ARG": {MaritalPropCommunity, DivorceNoFault},
	"ATG": {MaritalPropEquitable, DivorceFaultOrWait},
	"AUS": {MaritalPropEquitable, DivorceNoFault},
	"BHS": {MaritalPropEquitable, DivorceFaultOrWait},
	"BLZ": {MaritalPropEquitable, DivorceFaultOrWait},
	"BOL": {MaritalPropCommunity, DivorceNoFault},
	"BRA": {MaritalPropCommunity, DivorceNoFault},
	"BRB": {MaritalPropEquitable, DivorceNoFault},
	"CHL": {MaritalPropCommunity, DivorceNoFault},
	"COL": {MaritalPropCommunity, DivorceNoFault},
	"CRI": {MaritalPropCommunity, DivorceNoFault},
	"CUB": {MaritalPropCommunity, DivorceNoFault},
	"DMA": {MaritalPropEquitable, DivorceFaultOrWait},
	"DOM": {MaritalPropCommunity, DivorceNoFault},
	"ECU": {MaritalPropCommunity, DivorceNoFault},
	"FJI": {MaritalPropEquitable, DivorceNoFault},
	"GRD": {MaritalPropEquitable, DivorceFaultOrWait},
	"GTM": {MaritalPropCommunity, DivorceNoFault},
	"GUY": {MaritalPropEquitable, DivorceFaultOrWait},
	"HND": {MaritalPropCommunity, DivorceNoFault},
	"HTI": {MaritalPropCommunity, DivorceFaultOrWait},
	"JAM": {MaritalPropEquitable, DivorceNoFault},
	"KNA": {MaritalPropEquitable, DivorceFaultOrWait},
	"LCA": {MaritalPropEquitable, DivorceFaultOrWait},
	"NIC": {MaritalPropCommunity, DivorceNoFault},
	"NZL": {MaritalPropEquitable, DivorceNoFault},
	"PAN": {MaritalPropCommunity, DivorceNoFault},
	"PER": {MaritalPropCommunity, DivorceNoFault},
	"PNG": {MaritalPropEquitable, DivorceFaultOrWait},
	"PRY": {MaritalPropCommunity, DivorceNoFault},
	"SLB": {MaritalPropEquitable, DivorceFaultOrWait},
	"SLV": {MaritalPropCommunity, DivorceNoFault},
	"SUR": {MaritalPropEquitable, DivorceNoFault},
	"TON": {MaritalPropEquitable, DivorceFaultOrWait},
	"TTO": {MaritalPropEquitable, DivorceNoFault},
	"URY": {MaritalPropCommunity, DivorceNoFault},
	"VCT": {MaritalPropEquitable, DivorceFaultOrWait},
	"VEN": {MaritalPropCommunity, DivorceNoFault},
	"VUT": {MaritalPropEquitable, DivorceFaultOrWait},
	"WSM": {MaritalPropEquitable, DivorceFaultOrWait},

	// 6.7 Sub-Saharan Africa (41)
	"AGO": {MaritalPropCommunity, DivorceNoFault},
	"BDI": {MaritalPropCommunity, DivorceFaultOrWait},
	"BEN": {MaritalPropSeparation, DivorceNoFault},
	"BFA": {MaritalPropSeparation, DivorceFaultOrWait},
	"BWA": {MaritalPropEquitable, DivorceNoFault},
	"CIV": {MaritalPropCommunity, DivorceFaultOrWait},
	"CMR": {MaritalPropCommunity, DivorceFaultOrWait},
	"COD": {MaritalPropCommunity, DivorceFaultOrWait},
	"COG": {MaritalPropCommunity, DivorceFaultOrWait},
	"CPV": {MaritalPropCommunity, DivorceNoFault},
	"DJI": {MaritalPropSeparation, DivorceFaultOrWait},
	"ETH": {MaritalPropCommunity, DivorceNoFault},
	"GAB": {MaritalPropCommunity, DivorceFaultOrWait},
	"GHA": {MaritalPropEquitable, DivorceFaultOrWait},
	"GIN": {MaritalPropSeparation, DivorceFaultOrWait},
	"GMB": {MaritalPropEquitable, DivorceFaultOrWait},
	"KEN": {MaritalPropEquitable, DivorceFaultOrWait},
	"LBR": {MaritalPropEquitable, DivorceFaultOrWait},
	"LSO": {MaritalPropCommunity, DivorceFaultOrWait},
	"MDG": {MaritalPropCommunity, DivorceFaultOrWait},
	"MLI": {MaritalPropSeparation, DivorceFaultOrWait},
	"MOZ": {MaritalPropCommunity, DivorceNoFault},
	"MUS": {MaritalPropEquitable, DivorceNoFault},
	"MWI": {MaritalPropEquitable, DivorceFaultOrWait},
	"NAM": {MaritalPropCommunity, DivorceFaultOrWait},
	"NER": {MaritalPropSeparation, DivorceFaultOrWait},
	"NGA": {MaritalPropEquitable, DivorceFaultOrWait},
	"RWA": {MaritalPropCommunity, DivorceFaultOrWait},
	"SEN": {MaritalPropCommunity, DivorceFaultOrWait},
	"SLE": {MaritalPropEquitable, DivorceFaultOrWait},
	"SOM": {MaritalPropSeparation, DivorceFaultOrWait},
	"SSD": {MaritalPropSeparation, DivorceFaultOrWait},
	"SWZ": {MaritalPropCommunity, DivorceFaultOrWait},
	"SYC": {MaritalPropEquitable, DivorceNoFault},
	"TCD": {MaritalPropSeparation, DivorceFaultOrWait},
	"TGO": {MaritalPropSeparation, DivorceFaultOrWait},
	"TZA": {MaritalPropEquitable, DivorceFaultOrWait},
	"UGA": {MaritalPropEquitable, DivorceFaultOrWait},
	"ZAF": {MaritalPropCommunity, DivorceNoFault},
	"ZMB": {MaritalPropEquitable, DivorceFaultOrWait},
	"ZWE": {MaritalPropEquitable, DivorceFaultOrWait},
}

// MaritalLawProfileForISO returns deterministic World Bank WBL-grounded marital property & divorce rules for any ISO3 nation.
func MaritalLawProfileForISO(iso3 string) MaritalLawProfile {
	upper := strings.ToUpper(strings.TrimSpace(iso3))
	if rec, ok := maritalLawByISO3[upper]; ok {
		return rec
	}
	return MaritalLawProfile{
		MaritalProp:   MaritalPropCommunity,
		DivorceAccess: DivorceNoFault,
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

// ComputeMonthlyInfidelityHazard returns smooth log-odds per-tick hazard; guaranteed 0 when relationship is healthy (v2.19.0 I5).
func ComputeMonthlyInfidelityHazard(strain, romance, trust float64, ldrMonths int, traits []string, ticksPerYear int) float64 {
	if strain < 45 && romance > 45 && trust > 60 {
		return 0
	}
	if ticksPerYear <= 0 {
		ticksPerYear = 12
	}
	var factors []LogOddsFactor
	if strain > 40 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.strain", LogOddsDelta: clampApt(0.038*(strain-40.0), 0, 1.60)})
	}
	if romance < 50 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.romance", LogOddsDelta: clampApt(0.024*(50.0-romance), 0, 0.95)})
	}
	if trust < 55 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.trust", LogOddsDelta: clampApt(0.018*(55.0-trust), 0, 0.75)})
	}
	if ldrMonths > 3 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.strain", LogOddsDelta: clampApt(0.065*float64(ldrMonths-3), 0, 0.85)})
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
