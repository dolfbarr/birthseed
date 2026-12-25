package modern

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/kernel"
)

// Organized crime archetype identifiers (ORGANIZED_CRIME_SPEC §2.2).
const (
	SyndicateMafiaCamorra = "mafia_camorra"
	SyndicateCartel       = "cartel"
	SyndicateTriadYakuza  = "triad_yakuza"
	SyndicateBratva       = "bratva_eurasian"
	SyndicateCyber        = "cyber_syndicate"
	SyndicateWhiteCollar  = "white_collar_ring"
)

// Organized crime hierarchy tiers (0 = unaffiliated, 1..5 = Associate..Boss).
const (
	SyndRankNone      = 0
	SyndRankAssociate = 1
	SyndRankSoldier   = 2
	SyndRankCapo      = 3
	SyndRankUnderboss = 4
	SyndRankBoss      = 5

	MaxSyndicateCrew    = 32
	MaxCorruptOfficials = 12
)

// Front-bound recurring racket identifiers (ORGANIZED_CRIME_SPEC §4.1).
const (
	RacketProtectionExtortion = "protection_extortion"
	RacketSmugglingCorridor   = "smuggling_corridor"
	RacketBidRiggingWaste     = "bid_rigging_waste"
	RacketCyberFraudOps       = "cyber_fraud_ops"
	RacketIllicitFinanceSkim  = "illicit_finance_skim"
)

// Corrupt official retainer roles (ORGANIZED_CRIME_SPEC §6.1).
const (
	BribePoliceChief     = "police_chief"
	BribeProsecutorJudge = "prosecutor_judge"
	BribeCustomsPort     = "customs_port"
	BribeCivicPolitician = "civic_politician"
)

// Scalar syndicate crew role identifiers.
const (
	CrewRoleEnforcer   = "enforcer"
	CrewRoleSmuggler   = "smuggler"
	CrewRoleHacker     = "hacker"
	CrewRoleAccountant = "accountant"
)

// Investigation escalation stages synced with WiretapEvidence and PredicateCount.
const (
	CaseStageNone           = "none"
	CaseStagePreliminary    = "preliminary"
	CaseStageWiretapWarrant = "wiretap_warrant"
	CaseStageGrandJury      = "grand_jury"
)

// Programmatic v0.17.1 organized crime, RICO, WITSEC, and succession storylets.
const (
	StoryletSyndicateTurfConflict  = "syndicate_turf_conflict"
	StoryletSyndicateInformant     = "syndicate_informant_suspicion"
	StoryletSyndicateInternalAudit = "syndicate_internal_audit"
	StoryletRICOIndictment         = "rico_conspiracy_indictment"
	StoryletWitnessProtectionOffer = "witness_protection_offer"
	StoryletInheritSyndicate       = "inherit_syndicate_crossroads"
	StoryletWITSECRetaliation      = "witsec_retaliation_ambush" //nolint:gosec // narrative storylet identifier
)

// SyndicateArchetypeDef specifies empirical violence, laundering fee, sector affinity, and special modifiers.
type SyndicateArchetypeDef struct {
	ID                  string
	PreferredSectors    []string
	DominantRackets     []string
	ViolenceMult        float64
	LaunderFeeRate      float64
	SmuggleMarginMult   float64
	BribeDiscountMult   float64
	BankBlacklistAtCapo bool
}

var syndicateArchetypeCatalog = []SyndicateArchetypeDef{
	{
		ID:               SyndicateMafiaCamorra,
		PreferredSectors: []string{"real_estate", "consumer", "retail"},
		DominantRackets:  []string{RacketProtectionExtortion, RacketBidRiggingWaste, RacketSmugglingCorridor},
		ViolenceMult:     1.00,
		LaunderFeeRate:   0.14,
	},
	{
		ID:                SyndicateCartel,
		PreferredSectors:  []string{"consumer", "retail", "real_estate", "energy"},
		DominantRackets:   []string{RacketSmugglingCorridor, RacketProtectionExtortion},
		ViolenceMult:      2.20,
		LaunderFeeRate:    0.12,
		SmuggleMarginMult: 1.25,
	},
	{
		ID:                  SyndicateTriadYakuza,
		PreferredSectors:    []string{"real_estate", "consumer", "retail", "finance"},
		DominantRackets:     []string{RacketProtectionExtortion, RacketIllicitFinanceSkim, RacketSmugglingCorridor},
		ViolenceMult:        0.45,
		LaunderFeeRate:      0.15,
		BankBlacklistAtCapo: true,
	},
	{
		ID:                SyndicateBratva,
		PreferredSectors:  []string{"energy", "real_estate", "consumer", "retail"},
		DominantRackets:   []string{RacketSmugglingCorridor, RacketBidRiggingWaste, RacketProtectionExtortion},
		ViolenceMult:      1.25,
		LaunderFeeRate:    0.16,
		BribeDiscountMult: 0.80,
	},
	{
		ID:               SyndicateCyber,
		PreferredSectors: []string{"tech", "finance"},
		DominantRackets:  []string{RacketCyberFraudOps, RacketIllicitFinanceSkim},
		ViolenceMult:     0.15,
		LaunderFeeRate:   0.24,
	},
	{
		ID:               SyndicateWhiteCollar,
		PreferredSectors: []string{"finance", "legal", "real_estate"},
		DominantRackets:  []string{RacketIllicitFinanceSkim, RacketBidRiggingWaste},
		ViolenceMult:     0.05,
		LaunderFeeRate:   0.20,
	},
}

// AllSyndicateArchetypes returns all 6 regional syndicate archetype definitions.
func AllSyndicateArchetypes() []SyndicateArchetypeDef {
	out := make([]SyndicateArchetypeDef, len(syndicateArchetypeCatalog))
	copy(out, syndicateArchetypeCatalog)
	return out
}

// SyndicateArchetypeByID returns the definition matching id or false if unknown.
func SyndicateArchetypeByID(id string) (SyndicateArchetypeDef, bool) {
	for _, a := range syndicateArchetypeCatalog {
		if a.ID == id {
			return a, true
		}
	}
	return SyndicateArchetypeDef{}, false
}

// SyndicateRankSpec captures progression thresholds, BW burden, tribute/kickback splits, and USSG sentencing factor.
type SyndicateRankSpec struct {
	Rank           int
	BandwidthCost  int
	CrewCap        int
	TributeRate    float64
	KickbackRate   float64
	MinMonths      int
	MinBossTrust   float64
	MinRep         float64
	MinCrewLoyalty float64
	USSGMult       float64
}

var syndicateRankTable = []SyndicateRankSpec{
	{Rank: SyndRankNone, USSGMult: 1.00},
	{Rank: SyndRankAssociate, BandwidthCost: 8, CrewCap: 0, TributeRate: 0.25, KickbackRate: 0.00, USSGMult: 1.00},
	{Rank: SyndRankSoldier, BandwidthCost: 16, CrewCap: 0, TributeRate: 0.20, KickbackRate: 0.00, MinMonths: 6, MinBossTrust: 55, MinRep: 40, USSGMult: 1.15},
	{Rank: SyndRankCapo, BandwidthCost: 26, CrewCap: 6, TributeRate: 0.15, KickbackRate: 0.15, MinMonths: 12, MinBossTrust: 70, MinRep: 60, USSGMult: 1.35},
	{Rank: SyndRankUnderboss, BandwidthCost: 34, CrewCap: 10, TributeRate: 0.10, KickbackRate: 0.18, MinMonths: 18, MinBossTrust: 82, MinRep: 78, MinCrewLoyalty: 65, USSGMult: 1.60},
	{Rank: SyndRankBoss, BandwidthCost: 42, CrewCap: 12, TributeRate: 0.00, KickbackRate: 0.20, MinMonths: 24, MinBossTrust: 85, MinRep: 90, MinCrewLoyalty: 75, USSGMult: 1.85},
}

// GetSyndicateRankSpec returns calibrated parameters for rank [0..5].
func GetSyndicateRankSpec(rank int) SyndicateRankSpec {
	if rank < 0 || rank >= len(syndicateRankTable) {
		return syndicateRankTable[0]
	}
	return syndicateRankTable[rank]
}

// SyndicateRacketDef defines sector eligibility, monthly yield range, and heat/wiretap/compliance accruals.
type SyndicateRacketDef struct {
	ID                 string
	AllowedSectors     []string
	MinRank            int
	MinEdu             float64
	MinWageMult        float64
	MaxWageMult        float64
	HeatPerMonth       float64
	WiretapPerMonth    float64
	CompliancePerMonth float64
}

var syndicateRacketCatalog = []SyndicateRacketDef{
	{
		ID:              RacketProtectionExtortion,
		AllowedSectors:  []string{"consumer", "retail", "real_estate"},
		MinRank:         SyndRankSoldier,
		MinWageMult:     1.10,
		MaxWageMult:     2.20,
		HeatPerMonth:    4.5,
		WiretapPerMonth: 2.5,
	},
	{
		ID:              RacketSmugglingCorridor,
		AllowedSectors:  []string{"consumer", "retail", "energy", "real_estate"},
		MinRank:         SyndRankSoldier,
		MinWageMult:     1.60,
		MaxWageMult:     3.20,
		HeatPerMonth:    5.5,
		WiretapPerMonth: 3.0,
	},
	{
		ID:              RacketBidRiggingWaste,
		AllowedSectors:  []string{"real_estate", "energy"},
		MinRank:         SyndRankCapo,
		MinWageMult:     2.00,
		MaxWageMult:     4.00,
		HeatPerMonth:    3.0,
		WiretapPerMonth: 3.5,
	},
	{
		ID:              RacketCyberFraudOps,
		AllowedSectors:  []string{"tech", "finance"},
		MinRank:         SyndRankSoldier,
		MinEdu:          50,
		MinWageMult:     1.80,
		MaxWageMult:     3.80,
		HeatPerMonth:    4.0,
		WiretapPerMonth: 3.2,
	},
	{
		ID:                 RacketIllicitFinanceSkim,
		AllowedSectors:     []string{"finance", "legal", "real_estate"},
		MinRank:            SyndRankCapo,
		MinWageMult:        2.40,
		MaxWageMult:        5.20,
		HeatPerMonth:       2.5,
		WiretapPerMonth:    4.2,
		CompliancePerMonth: 3.5,
	},
}

// AllSyndicateRackets returns all 5 canonical front-bound syndicate rackets.
func AllSyndicateRackets() []SyndicateRacketDef {
	out := make([]SyndicateRacketDef, len(syndicateRacketCatalog))
	copy(out, syndicateRacketCatalog)
	return out
}

// SyndicateRacketByID returns the racket definition matching id or false.
func SyndicateRacketByID(id string) (SyndicateRacketDef, bool) {
	for _, r := range syndicateRacketCatalog {
		if r.ID == id {
			return r, true
		}
	}
	return SyndicateRacketDef{}, false
}

// AllowsSector checks whether sectorID is eligible to host this racket.
func (r SyndicateRacketDef) AllowsSector(sectorID string) bool {
	return slices.Contains(r.AllowedSectors, sectorID)
}

// BribeRoleDef defines monthly retainer baseline (city median wage multiple) and RuleOfLaw sting risk multiplier.
type BribeRoleDef struct {
	ID                   string
	BaseRetainerWageMult float64
	DetRiskMult          float64
}

var bribeRoleCatalog = []BribeRoleDef{
	{ID: BribePoliceChief, BaseRetainerWageMult: 1.20, DetRiskMult: 1.00},
	{ID: BribeProsecutorJudge, BaseRetainerWageMult: 2.00, DetRiskMult: 1.25},
	{ID: BribeCustomsPort, BaseRetainerWageMult: 1.50, DetRiskMult: 0.90},
	{ID: BribeCivicPolitician, BaseRetainerWageMult: 1.80, DetRiskMult: 1.15},
}

// AllBribeRoles returns all 4 corrupt official bribe target roles.
func AllBribeRoles() []BribeRoleDef {
	out := make([]BribeRoleDef, len(bribeRoleCatalog))
	copy(out, bribeRoleCatalog)
	return out
}

// BribeRoleByID looks up a bribe role definition by canonical ID.
func BribeRoleByID(id string) (BribeRoleDef, bool) {
	for _, b := range bribeRoleCatalog {
		if b.ID == id {
			return b, true
		}
	}
	return BribeRoleDef{}, false
}

// AllCrewRoles returns the 4 supported syndicate subordinate roles.
func AllCrewRoles() []string {
	return []string{CrewRoleEnforcer, CrewRoleSmuggler, CrewRoleHacker, CrewRoleAccountant}
}

// SectorWashRatio returns the maximum monthly launder-to-legit-revenue ratio per KindBusiness sector (FATF / EU-SOCTA).
func SectorWashRatio(sectorID string) float64 {
	switch sectorID {
	case "consumer", "retail":
		return 0.45
	case "real_estate":
		return 0.35
	case "tech", "finance":
		return 0.25
	case "legal":
		return 0.20
	case "energy":
		return 0.15
	default:
		return 0.10
	}
}

// LaunderHaircutRate returns the FATF-calibrated structuring haircut in [0.06, 0.30].
func LaunderHaircutRate(sectorID, archetype string, launderEffBonus float64) float64 {
	base := 0.22
	if arch, ok := SyndicateArchetypeByID(archetype); ok && arch.LaunderFeeRate > 0 {
		base = arch.LaunderFeeRate
	} else {
		switch sectorID {
		case "consumer", "retail":
			base = 0.14
		case "real_estate":
			base = 0.16
		case "tech", "finance":
			base = 0.20
		}
	}
	return clampApt(base-launderEffBonus*0.50, 0.06, 0.30)
}

// ActiveSyndicateRacketCount counts active non-paused front-bound rackets on syn.
func ActiveSyndicateRacketCount(syn SyndicateProfileComponent) int {
	n := 0
	for _, r := range syn.Rackets {
		if r.Active {
			n++
		}
	}
	return n
}

// IsFirmSyndicateFrontBound reports whether firmID currently hosts an active racket on syn.
func IsFirmSyndicateFrontBound(syn SyndicateProfileComponent, firmID kernel.EntityID) bool {
	if firmID == 0 {
		return false
	}
	for _, r := range syn.Rackets {
		if r.Active && r.FrontFirmID == firmID {
			return true
		}
	}
	return false
}

// HasActiveBribeRole reports whether syn currently retains a bribed official in role.
func HasActiveBribeRole(syn SyndicateProfileComponent, role string) bool {
	for _, b := range syn.Bribes {
		if b.Role == role {
			return true
		}
	}
	return false
}

// CaseStageForEvidence derives InvestigationState.CaseStage cleanly from WiretapEvidence and predicates.
func CaseStageForEvidence(wiretap float64, predicates int, cleanTail bool) string {
	switch {
	case wiretap >= 75 && predicates >= 2, wiretap >= 90:
		return CaseStageGrandJury
	case wiretap >= 45 || predicates >= 2:
		return CaseStageWiretapWarrant
	case wiretap >= 18 || predicates >= 1 || cleanTail:
		return CaseStagePreliminary
	default:
		return CaseStageNone
	}
}

// SyndicateBandwidthCost returns the monthly BW burden added by syndicate operations when out of custody.
func SyndicateBandwidthCost(syn SyndicateProfileComponent, legalStatus string) int {
	if syn.Rank <= SyndRankNone || legalStatus == LegalStatusIncarcerated {
		return 0
	}
	return GetSyndicateRankSpec(syn.Rank).BandwidthCost
}

// JoinSyndicateInput holds parameters for ComputeJoinSyndicateOdds.
type JoinSyndicateInput struct {
	UnderworldRep    float64
	Innate           InnateAttributes
	HasPrisonSponsor bool
	RuleOfLaw        float64
	HeatSuspicion    float64
}

// ComputeJoinSyndicateOdds evaluates cold or prison-sponsored syndicate entry probability clamped [0.12, 0.94].
func ComputeJoinSyndicateOdds(in JoinSyndicateInput) LogOddsResult {
	inn := in.Innate.Normalized()
	var factors []LogOddsFactor
	if d := (in.UnderworldRep - 30.0) * 0.03; math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.underworld_rep", LogOddsDelta: clampApt(d, -0.60, 1.20)})
	}
	if cha := float64(inn.Charisma-10) * 0.08; math.Abs(cha) >= 0.01 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.charisma", LogOddsDelta: cha})
	}
	if in.HasPrisonSponsor {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.prison_sponsor", LogOddsDelta: 0.45})
	}
	if in.RuleOfLaw >= 80 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.rule_of_law", LogOddsDelta: -0.25})
	}
	if in.HeatSuspicion >= 40 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.heat_suspicion", LogOddsDelta: -0.50})
	}
	return ComputeLogOdds(0.48, factors, 0.12, 0.94)
}

// PromoteSyndicateInput holds parameters for ComputePromoteSyndicateOdds.
type PromoteSyndicateInput struct {
	BossTrust       float64
	UnderworldRep   float64
	Innate          InnateAttributes
	WiretapEvidence float64
}

// ComputePromoteSyndicateOdds evaluates rank advancement odds clamped [0.15, 0.92].
func ComputePromoteSyndicateOdds(in PromoteSyndicateInput) LogOddsResult {
	inn := in.Innate.Normalized()
	var factors []LogOddsFactor
	if d := (in.BossTrust - 60.0) * 0.03; math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.boss_trust", LogOddsDelta: clampApt(d, -0.60, 0.90)})
	}
	if r := (in.UnderworldRep - 45.0) * 0.025; math.Abs(r) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.underworld_rep", LogOddsDelta: clampApt(r, -0.50, 0.90)})
	}
	if iq := float64(inn.Intellect-10) * 0.06; math.Abs(iq) >= 0.01 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.intellect", LogOddsDelta: iq})
	}
	if cha := float64(inn.Charisma-10) * 0.06; math.Abs(cha) >= 0.01 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.charisma", LogOddsDelta: cha})
	}
	if in.WiretapEvidence >= 45 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.wiretap_exposure", LogOddsDelta: -0.40})
	}
	return ComputeLogOdds(0.55, factors, 0.15, 0.92)
}

// TurfEnforceInput holds parameters for ComputeTurfEnforceOdds.
type TurfEnforceInput struct {
	Innate               InnateAttributes
	CrewCount            int
	CrewLoyalty          float64
	RegionalViolenceMult float64
}

// ComputeTurfEnforceOdds evaluates armed/coercive turf defense odds clamped [0.15, 0.90].
func ComputeTurfEnforceOdds(in TurfEnforceInput) LogOddsResult {
	inn := in.Innate.Normalized()
	var factors []LogOddsFactor
	if phy := float64(inn.Physique-10) * 0.08; math.Abs(phy) >= 0.01 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.physique", LogOddsDelta: phy})
	}
	if wil := float64(inn.Willpower-10) * 0.05; math.Abs(wil) >= 0.01 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.willpower", LogOddsDelta: wil})
	}
	if in.CrewCount > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.crew_strength", LogOddsDelta: math.Min(float64(in.CrewCount)*0.07, 0.65)})
	}
	if d := (in.CrewLoyalty - 55.0) * 0.015; math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.crew_loyalty", LogOddsDelta: clampApt(d, -0.45, 0.45)})
	}
	if in.RegionalViolenceMult > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.turf_violence", LogOddsDelta: -0.18 * in.RegionalViolenceMult})
	}
	return ComputeLogOdds(0.52, factors, 0.15, 0.90)
}

// BribeOfficialInput holds parameters for ComputeBribeOfficialOdds.
type BribeOfficialInput struct {
	BriberyEfficacyMult float64
	Innate              InnateAttributes
	RetainerRatio       float64
	CaseActive          bool
}

// ComputeBribeOfficialOdds evaluates corrupt official recruitment odds clamped [0.12, 0.92].
func ComputeBribeOfficialOdds(in BribeOfficialInput) LogOddsResult {
	inn := in.Innate.Normalized()
	eff := in.BriberyEfficacyMult
	if eff <= 0 {
		eff = 1.0
	}
	ratio := in.RetainerRatio
	if ratio < 1.0 {
		ratio = 1.0
	}
	var factors []LogOddsFactor
	if d := 1.10 * (eff - 1.0); math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.corruption_climate", LogOddsDelta: d})
	}
	if cha := float64(inn.Charisma-10) * 0.08; math.Abs(cha) >= 0.01 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.charisma", LogOddsDelta: cha})
	}
	if r := 0.25 * math.Log10(ratio); r >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.retainer_size", LogOddsDelta: r})
	}
	if in.CaseActive {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.wiretap_exposure", LogOddsDelta: -0.35})
	}
	return ComputeLogOdds(0.58, factors, 0.12, 0.92)
}

// RICOTrialInput holds parameters for ComputeRICOTrialAcquittalOdds (BJS 75%-92% conviction benchmark).
type RICOTrialInput struct {
	LegalDefenseTier    int
	PredicateCount      int
	InformantTestifying bool
	HasProsecutorBribe  bool
	RuleOfLaw           float64
}

// ComputeRICOTrialAcquittalOdds evaluates RICO trial acquittal odds clamped [0.04, 0.45].
func ComputeRICOTrialAcquittalOdds(in RICOTrialInput) LogOddsResult {
	baseRate := 0.12
	if in.LegalDefenseTier == 1 {
		baseRate = 0.22
	} else if in.LegalDefenseTier >= 2 {
		baseRate = 0.35
	}
	var factors []LogOddsFactor
	if in.PredicateCount > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.predicate_count", LogOddsDelta: -0.12 * float64(in.PredicateCount)})
	}
	if in.InformantTestifying {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.informant_witness", LogOddsDelta: -0.85})
	}
	if in.HasProsecutorBribe {
		delta := 0.25
		if in.RuleOfLaw < 50 {
			delta = 0.35
		}
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.bribed_official", LogOddsDelta: delta})
	}
	if rol := -0.01 * (in.RuleOfLaw - 50.0); math.Abs(rol) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.rule_of_law", LogOddsDelta: rol})
	}
	return ComputeLogOdds(baseRate, factors, 0.04, 0.45)
}

// ComputeRICOSentenceMonths computes USSG §2E1.1 / §3B1.1 scaled custodial term (48..180m base * SentencingMult).
func ComputeRICOSentenceMonths(rank, predicates int, sentMult float64, rng *kernel.RNG) int {
	base := 64.0 + float64(clampInt(predicates, 0, 8))*8.0
	if rng != nil {
		base += rng.Float64() * 28.0
	} else {
		base += 14.0
	}
	base = clampApt(base, 48.0, 120.0)
	mult := GetSyndicateRankSpec(rank).USSGMult
	if sentMult <= 0 {
		sentMult = 1.0
	}
	mo := int(math.Round(base * mult * clampApt(sentMult, 0.65, 1.60)))
	return clampInt(mo, 36, 240)
}

// ComputeTurfConflictHazard returns the monthly probability of a turf conflict escalation event.
func ComputeTurfConflictHazard(activeRackets int, violenceMult float64, hasPoliceBribe bool) float64 {
	if activeRackets <= 0 {
		return 0
	}
	if violenceMult <= 0 {
		violenceMult = 0.15
	}
	pYr := (0.14 + 0.08*float64(activeRackets)) * violenceMult
	if hasPoliceBribe {
		pYr *= 0.65
	}
	pYr = clampApt(pYr, 0.02, 0.55)
	return AnnualToTickHazard(pYr, 12)
}

// ComputeInformantFlipHazard returns the monthly probability that a crew slot turns confidential informant.
func ComputeInformantFlipHazard(wiretap, crewLoyalty, ruleOfLaw float64, arrested bool) float64 {
	var factors []LogOddsFactor
	if d := 0.035 * (wiretap - 35.0); math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LogOddsDelta: d})
	}
	if d := -0.04 * (crewLoyalty - 50.0); math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LogOddsDelta: d})
	}
	if d := 0.015 * (ruleOfLaw - 50.0); math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LogOddsDelta: d})
	}
	if arrested {
		factors = append(factors, LogOddsFactor{LogOddsDelta: 1.10})
	}
	pYr := ComputeLogOdds(0.06, factors, 0.01, 0.65).FinalOdds
	return AnnualToTickHazard(pYr, 12)
}

// ComputeBribeStingHazard returns the monthly sting/discovery hazard for an active corrupt official hook.
func ComputeBribeStingHazard(ruleOfLaw, wiretap float64, role string) float64 {
	base := BribeDetectionRisk(ruleOfLaw)
	mult := 1.0
	if bDef, ok := BribeRoleByID(role); ok {
		mult = bDef.DetRiskMult
	}
	pYr := base * mult * (1.0 + 0.012*clampApt(wiretap, 0, 100))
	pYr = clampApt(pYr, 0.03, 0.42)
	return AnnualToTickHazard(pYr, 12)
}

// ComputeFrontGMLeakHazard returns the monthly insider leak hazard for GM-managed tainted front firms.
func ComputeFrontGMLeakHazard(isFront, hasGM bool, bossTrust float64) float64 {
	if !isFront || !hasGM {
		return 0
	}
	pYr := 0.12
	if bossTrust >= 75 {
		pYr *= 0.50
	}
	pYr = clampApt(pYr, 0.00, 0.15)
	return AnnualToTickHazard(pYr, 12)
}

// BuildTurfConflictInterrupt builds the 3-choice rival syndicate turf escalation interrupt ($0 safe fallback #1).
func BuildTurfConflictInterrupt(now kernel.Tick, bribeFeeText string, enforceOdds float64) kernel.PendingInterrupt {
	pct := int(math.Round(clampApt(enforceOdds, 0.05, 0.95) * 100))
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", StoryletSyndicateTurfConflict, now),
		StoryletID: StoryletSyndicateTurfConflict,
		Tick:       now,
		PhaseOrder: int(kernel.PhasePlayer),
		Title:      kernel.NewTextRef("modern.story.turf_conflict.title", nil),
		Body: kernel.NewTextRef("modern.story.turf_conflict.body", map[string]kernel.ParamValue{
			"Fee":  kernel.StrParam(bribeFeeText),
			"Odds": kernel.IntParam(int64(pct)),
		}),
		Choices: []kernel.InterruptChoice{
			{ID: "negotiate_split", Label: kernel.NewTextRef("modern.story.turf_conflict.negotiate", nil)},
			{ID: "payoff_rival", Label: kernel.NewTextRef("modern.story.turf_conflict.payoff", map[string]kernel.ParamValue{"Fee": kernel.StrParam(bribeFeeText)})},
			{ID: "enforce_turf", Label: kernel.NewTextRef("modern.story.turf_conflict.enforce", map[string]kernel.ParamValue{"Odds": kernel.IntParam(int64(pct))})},
		},
	}
}

// BuildInformantSuspicionInterrupt builds the 3-choice suspected crew informant interrupt ($0 safe fallback #1).
func BuildInformantSuspicionInterrupt(now kernel.Tick, memberName string) kernel.PendingInterrupt {
	return BuildInformantSuspicionInterruptParam(now, kernel.StrParam(memberName))
}

// BuildInformantSuspicionInterruptEntity builds the informant suspicion interrupt with a localized NPC target.
func BuildInformantSuspicionInterruptEntity(now kernel.Tick, entityID kernel.EntityID, nameEN, nameRU string) kernel.PendingInterrupt {
	if entityID != 0 {
		return BuildInformantSuspicionInterruptParam(now, kernel.EntityParam(entityID))
	}
	if nameRU != "" && nameRU != nameEN {
		return BuildInformantSuspicionInterruptParam(now, kernel.RefParam(kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(nameEN),
			"ru": kernel.StrParam(nameRU),
		})))
	}
	return BuildInformantSuspicionInterruptParam(now, kernel.StrParam(nameEN))
}

// BuildInformantSuspicionInterruptParam builds the informant suspicion interrupt with an explicit Target param.
func BuildInformantSuspicionInterruptParam(now kernel.Tick, target kernel.ParamValue) kernel.PendingInterrupt {
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", StoryletSyndicateInformant, now),
		StoryletID: StoryletSyndicateInformant,
		Tick:       now,
		PhaseOrder: int(kernel.PhasePlayer),
		Title:      kernel.NewTextRef("modern.story.informant_suspicion.title", nil),
		Body: kernel.NewTextRef("modern.story.informant_suspicion.body", map[string]kernel.ParamValue{
			"Target": target,
		}),
		Choices: []kernel.InterruptChoice{
			{ID: "cut_ties", Label: kernel.NewTextRef("modern.story.informant_suspicion.cut_ties", nil)},
			{ID: "counter_surveil", Label: kernel.NewTextRef("modern.story.informant_suspicion.confront", nil)},
			{ID: "silence_leak", Label: kernel.NewTextRef("modern.story.informant_suspicion.silence", nil)},
		},
	}
}

// BuildInternalAuditInterrupt builds the HeatSuspicion >= 75 loyalty test interrupt ($0 safe fallback #1).
func BuildInternalAuditInterrupt(now kernel.Tick, auditFeeText string) kernel.PendingInterrupt {
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", StoryletSyndicateInternalAudit, now),
		StoryletID: StoryletSyndicateInternalAudit,
		Tick:       now,
		PhaseOrder: int(kernel.PhasePlayer),
		Title:      kernel.NewTextRef("modern.story.syndicate_audit.title", nil),
		Body:       kernel.NewTextRef("modern.story.syndicate_audit.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "pledge_omerta", Label: kernel.NewTextRef("modern.story.syndicate_audit.omerta", nil)},
			{ID: "pay_tribute_fix", Label: kernel.NewTextRef("modern.story.syndicate_audit.tribute", map[string]kernel.ParamValue{"Fee": kernel.StrParam(auditFeeText)})},
			{ID: "step_down", Label: kernel.NewTextRef("modern.story.syndicate_audit.step_down", nil)},
		},
	}
}

// BuildRICOIndictmentInterrupt builds the 4-choice RICO Conspiracy Indictment interrupt ($0 safe fallback #4).
func BuildRICOIndictmentInterrupt(now kernel.Tick, lc LegalCase, acquittalOdds float64) kernel.PendingInterrupt {
	bailStr := FormatUSDDisplay(lc.BailUSD)
	oddsPct := int(math.Round(clampApt(acquittalOdds, 0.01, 0.99) * 100))
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", StoryletRICOIndictment, now),
		StoryletID: StoryletRICOIndictment,
		Tick:       now,
		PhaseOrder: int(kernel.PhaseEvents),
		Title:      kernel.NewTextRef("modern.story.rico_indictment.title", nil),
		Body: kernel.NewTextRef("modern.story.rico_indictment.body", map[string]kernel.ParamValue{
			"Bail":        kernel.StrParam(bailStr),
			"TrialMonths": kernel.IntParam(int64(lc.TrialMonths)),
			"PleaMonths":  kernel.IntParam(int64(lc.PleaMonths)),
			"Odds":        kernel.IntParam(int64(oddsPct)),
		}),
		Amount: lc.BailUSD,
		Choices: []kernel.InterruptChoice{
			{
				ID: "rico_trial_bail",
				Label: kernel.NewTextRef("modern.story.rico_indictment.choice_trial", map[string]kernel.ParamValue{
					"Bail": kernel.StrParam(bailStr),
					"Odds": kernel.IntParam(int64(oddsPct)),
				}),
			},
			{
				ID: "rico_plea",
				Label: kernel.NewTextRef("modern.story.rico_indictment.choice_plea", map[string]kernel.ParamValue{
					"PleaMonths": kernel.IntParam(int64(lc.PleaMonths)),
				}),
			},
			{
				ID:    "rico_cooperate_5k1",
				Label: kernel.NewTextRef("modern.story.rico_indictment.choice_coop", nil),
			},
			{
				ID:    "rico_detained",
				Label: kernel.NewTextRef("modern.story.rico_indictment.choice_detained", nil),
			},
		},
	}
}

// BuildWitnessProtectionInterrupt builds the USMS WITSEC relocation vs refusal offer interrupt.
func BuildWitnessProtectionInterrupt(now kernel.Tick, safeCityName string) kernel.PendingInterrupt {
	return BuildWitnessProtectionInterruptForCity(now, 0, safeCityName)
}

// BuildWitnessProtectionInterruptForCity builds the localized USMS WITSEC relocation vs refusal offer interrupt.
func BuildWitnessProtectionInterruptForCity(now kernel.Tick, safeCityID kernel.EntityID, fallbackName string) kernel.PendingInterrupt {
	cityParam := kernel.StrParam(fallbackName)
	if safeCityID != 0 {
		cityParam = kernel.EntityParam(safeCityID)
	}
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", StoryletWitnessProtectionOffer, now),
		StoryletID: StoryletWitnessProtectionOffer,
		Tick:       now,
		PhaseOrder: int(kernel.PhaseEvents),
		Title:      kernel.NewTextRef("modern.story.witness_protection.title", nil),
		Body: kernel.NewTextRef("modern.story.witness_protection.body", map[string]kernel.ParamValue{
			"City": cityParam,
		}),
		Choices: []kernel.InterruptChoice{
			{ID: "enter_witsec_family", Label: kernel.NewTextRef("modern.story.witness_protection.enter_family", map[string]kernel.ParamValue{"City": cityParam})},
			{ID: "enter_witsec_solo", Label: kernel.NewTextRef("modern.story.witness_protection.enter_solo", map[string]kernel.ParamValue{"City": cityParam})},
			{ID: "decline_witsec", Label: kernel.NewTextRef("modern.story.witness_protection.decline", nil)},
		},
	}
}

// BuildInheritSyndicateInterrupt builds the adult-heir syndicate legacy crossroads interrupt.
func BuildInheritSyndicateInterrupt(now kernel.Tick, archID string) kernel.PendingInterrupt {
	archRef := kernel.NewTextRef("modern.syndicate.arch."+archID, nil)
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", StoryletInheritSyndicate, now),
		StoryletID: StoryletInheritSyndicate,
		Tick:       now,
		PhaseOrder: int(kernel.PhasePlayer),
		Title:      kernel.NewTextRef("modern.story.inherit_syndicate.title", nil),
		Body: kernel.NewTextRef("modern.story.inherit_syndicate.body", map[string]kernel.ParamValue{
			"Syndicate": kernel.RefParam(archRef),
		}),
		Choices: []kernel.InterruptChoice{
			{ID: "dismantle_clean", Label: kernel.NewTextRef("modern.story.inherit_syndicate.dismantle", nil)},
			{ID: "claim_mantle", Label: kernel.NewTextRef("modern.story.inherit_syndicate.claim", nil)},
		},
	}
}

// BuildWITSECRetaliationInterrupt builds the retaliation ambush fired only when WITSEC protocol is broken.
func BuildWITSECRetaliationInterrupt(now kernel.Tick) kernel.PendingInterrupt {
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", StoryletWITSECRetaliation, now),
		StoryletID: StoryletWITSECRetaliation,
		Tick:       now,
		PhaseOrder: int(kernel.PhaseEvents),
		Title:      kernel.NewTextRef("modern.story.witsec_retaliation.title", nil),
		Body:       kernel.NewTextRef("modern.story.witsec_retaliation.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "evade_ambush", Label: kernel.NewTextRef("modern.story.witsec_retaliation.evade", nil)},
			{ID: "stand_ground", Label: kernel.NewTextRef("modern.story.witsec_retaliation.fight", nil)},
		},
	}
}

// SyndicateTurfBribeCostLocal returns the canonical local-currency rival payoff fee for StoryletSyndicateTurfConflict.
func SyndicateTurfBribeCostLocal(scaledWage kernel.Amount, fx float64) kernel.Amount {
	if fx <= 0 {
		fx = 1.0
	}
	floorLocal := USDToLocalRounded(100_000, fx)
	return maxAmtLocal(floorLocal, kernel.Amount(math.Round(float64(scaledWage)*0.80)))
}

// SyndicateAuditBuyoutCostLocal returns the canonical local-currency internal audit tribute for StoryletSyndicateInternalAudit.
func SyndicateAuditBuyoutCostLocal(scaledWage kernel.Amount, fx float64) kernel.Amount {
	if fx <= 0 {
		fx = 1.0
	}
	floorLocal := USDToLocalRounded(150_000, fx)
	return maxAmtLocal(floorLocal, scaledWage*2)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
