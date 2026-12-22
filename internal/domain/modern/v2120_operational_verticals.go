package modern

import (
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// --- v2.12.0 Operational Verticals: Hospitality/Retail Ops, Inventor's Lab & Pro/Combat Sports ---

const (
	// Menu tiers for hands-on hospitality venues & specialty cafes.
	MenuTierCasual     = "casual"
	MenuTierBistro     = "bistro"
	MenuTierFineDining = "fine_dining"

	// Hygiene maintenance budget tiers.
	HygieneBudgetMinimal  = "minimal"
	HygieneBudgetStandard = "standard"
	HygieneBudgetStrict   = "strict"

	// Multi-unit SMB venue expansion bounds (<30 staff cap).
	MaxSMBVenueCount          = 8
	VenueExpansionMaxStaffCap = 30

	// Programmatic v2.12.0 business & retirement disposition interrupts.
	StoryletHospitalityInspection = "v212_hospitality_inspection"
	StoryletHospitalityFoodCritic = "v212_hospitality_food_critic"
	StoryletRetireBizDisposition  = "v212_retire_biz_disposition"

	// Inventor's Lab soft caps & stages.
	MaxPrototypes       = 16
	MaxActivePrototypes = 2
	PrototypeBWPerUnit  = 8

	ProtoDomainHardware    = "hardware_device"
	ProtoDomainSoftware    = "software_tool"
	ProtoDomainBiotech     = "biotech_kit"
	ProtoDomainCleanEnergy = "clean_energy"

	ProtoStagePrototyping    = "prototyping"
	ProtoStageRegulatoryTest = "regulatory_testing"
	ProtoStageReady          = "ready"
	ProtoStageCommercialized = "commercialized"
	ProtoStageFailed         = "failed"

	ProtoCommercialLicense       = "license"
	ProtoCommercialProductLaunch = "product_launch"

	// Pro & Combat Sports disciplines (extensible for v2.21.0 Pro Team Leagues/Olympics).
	SportDisciplineCombatMMA   = "pro_combat_mma"
	SportDisciplineBoxing      = "pro_boxing"
	SportDisciplineTeamCircuit = "pro_team_circuit"
	SportDisciplineTrackField  = "pro_track_athletics"

	SportLeagueRegional = "regional_circuit"
	SportLeagueNational = "national_premier"
	SportLeagueWorld    = "world_championship"

	SportEndorseNone     = "none"
	SportEndorseRegional = "regional"
	SportEndorseNational = "national"
	SportEndorseGlobal   = "global"

	SportSuspendMedical    = "medical_concussion"
	SportSuspendAntiDoping = "anti_doping"

	SportPostRoleCoach       = "coach"
	SportPostRoleCommentator = "commentator"

	SportsActiveBWCost = 10
)

// HospitalityOpsState tracks hands-on restaurant/cafe/retail menu, origin cuisine, staffing,
// hygiene/inspection ratings, star awards, and multi-venue count on FirmComponent.
type HospitalityOpsState struct {
	MenuTier           string      `json:"menu_tier,omitempty"`           // casual | bistro | fine_dining
	OriginCuisineISO3  string      `json:"origin_cuisine_iso3,omitempty"` // ISO3 or "local"
	KitchenFOHRatio    float64     `json:"kitchen_foh_ratio,omitempty"`   // 0.25..0.75 kitchen staff share
	HygieneBudgetTier  string      `json:"hygiene_budget_tier,omitempty"` // minimal | standard | strict
	HygieneScore       float64     `json:"hygiene_score,omitempty"`       // 0..100
	StarRating         int         `json:"star_rating,omitempty"`         // 0..3
	ReputationScore    float64     `json:"reputation_score,omitempty"`    // 0..100
	ReviewTrend        float64     `json:"review_trend,omitempty"`        // -10..+10
	VenueCount         int         `json:"venue_count,omitempty"`         // 1..8
	LastInspectionTick kernel.Tick `json:"last_inspection_tick,omitempty"`
	LastCriticTick     kernel.Tick `json:"last_critic_tick,omitempty"`
}

// DefaultHospitalityOps returns a normalized baseline HospitalityOpsState for a newly configured venue.
func DefaultHospitalityOps(originISO3 string) HospitalityOpsState {
	orig := strings.ToUpper(strings.TrimSpace(originISO3))
	if orig == "" {
		orig = "LOCAL"
	}
	return HospitalityOpsState{
		MenuTier:          MenuTierCasual,
		OriginCuisineISO3: orig,
		KitchenFOHRatio:   0.45,
		HygieneBudgetTier: HygieneBudgetStandard,
		HygieneScore:      78.0,
		StarRating:        0,
		ReputationScore:   55.0,
		ReviewTrend:       0.0,
		VenueCount:        1,
	}
}

// NormalizeHospitalityOps fills zero defaults and clamps ratios/scores deterministically.
func NormalizeHospitalityOps(ops *HospitalityOpsState) HospitalityOpsState {
	if ops == nil {
		return DefaultHospitalityOps("LOCAL")
	}
	out := *ops
	switch out.MenuTier {
	case MenuTierCasual, MenuTierBistro, MenuTierFineDining:
	default:
		out.MenuTier = MenuTierCasual
	}
	switch out.HygieneBudgetTier {
	case HygieneBudgetMinimal, HygieneBudgetStandard, HygieneBudgetStrict:
	default:
		out.HygieneBudgetTier = HygieneBudgetStandard
	}
	out.OriginCuisineISO3 = strings.ToUpper(strings.TrimSpace(out.OriginCuisineISO3))
	if out.OriginCuisineISO3 == "" {
		out.OriginCuisineISO3 = "LOCAL"
	}
	if out.KitchenFOHRatio <= 0 {
		out.KitchenFOHRatio = 0.45
	}
	out.KitchenFOHRatio = clampApt(out.KitchenFOHRatio, 0.25, 0.75)
	if out.HygieneScore <= 0 {
		out.HygieneScore = 78.0
	}
	out.HygieneScore = clampApt(out.HygieneScore, 0, 100)
	if out.StarRating < 0 {
		out.StarRating = 0
	}
	if out.StarRating > 3 {
		out.StarRating = 3
	}
	if out.ReputationScore <= 0 {
		out.ReputationScore = 55.0
	}
	out.ReputationScore = clampApt(out.ReputationScore, 0, 100)
	out.ReviewTrend = clampApt(out.ReviewTrend, -10, 10)
	if out.VenueCount < 1 {
		out.VenueCount = 1
	}
	if out.VenueCount > MaxSMBVenueCount {
		out.VenueCount = MaxSMBVenueCount
	}
	return out
}

// OptimalKitchenFOHRatio returns the target kitchen staff share for a hospitality menu tier.
func OptimalKitchenFOHRatio(menuTier string) float64 {
	switch menuTier {
	case MenuTierBistro:
		return 0.50
	case MenuTierFineDining:
		return 0.60
	default:
		return 0.40
	}
}

// HygieneMonthlyCostPctBps returns monthly hygiene maintenance cost as basis points of scaled median wage per venue.
func HygieneMonthlyCostPctBps(tier string) int64 {
	switch tier {
	case HygieneBudgetMinimal:
		return 600 // 6% of scaled median wage per venue
	case HygieneBudgetStrict:
		return 2800 // 28% of scaled median wage per venue
	default:
		return 1500 // 15% of scaled median wage per venue
	}
}

// ComputeOriginCuisineDemandMult computes authentic ethnic/origin cuisine local & diaspora demand multiplier
// linking the founder's birth country, lived/visited countries, and heritage to the venue's host country.
func ComputeOriginCuisineDemandMult(originISO3, hostISO3, birthISO3 string, visitedISO3s []string, heritage []HeritageShare) float64 {
	orig := strings.ToUpper(strings.TrimSpace(originISO3))
	host := strings.ToUpper(strings.TrimSpace(hostISO3))
	birth := strings.ToUpper(strings.TrimSpace(birthISO3))
	if orig == "" || orig == "LOCAL" || orig == host {
		return 1.00
	}
	hasAuthenticity := orig == birth
	if !hasAuthenticity {
		for _, v := range visitedISO3s {
			if strings.EqualFold(v, orig) {
				hasAuthenticity = true
				break
			}
		}
	}
	if !hasAuthenticity {
		origLower := strings.ToLower(orig)
		for _, h := range heritage {
			if strings.Contains(strings.ToLower(h.EthnicityID), origLower) && h.WeightBPS >= 2000 {
				hasAuthenticity = true
				break
			}
		}
	}
	if hasAuthenticity {
		// Authentic diaspora / origin specialty cuisine earns a distinct niche demand lift abroad.
		return 1.12
	}
	// Unfamiliar foreign concept without lived/heritage authenticity carries mild execution drag.
	return 0.94
}

// ComputeHospitalityRevenueMult returns the net revenue multiplier from menu tier, origin cuisine,
// kitchen/FOH balance, hygiene score, star rating, and reputation trend.
func ComputeHospitalityRevenueMult(
	ops HospitalityOpsState,
	hostISO3, birthISO3 string,
	visitedISO3s []string,
	heritage []HeritageShare,
) float64 {
	n := NormalizeHospitalityOps(&ops)
	mult := 1.0
	switch n.MenuTier {
	case MenuTierBistro:
		mult *= 1.06
	case MenuTierFineDining:
		mult *= 1.14
	}
	mult *= ComputeOriginCuisineDemandMult(n.OriginCuisineISO3, hostISO3, birthISO3, visitedISO3s, heritage)
	optRatio := OptimalKitchenFOHRatio(n.MenuTier)
	ratioMismatch := math.Abs(n.KitchenFOHRatio - optRatio)
	mult *= 1.0 - clampApt(ratioMismatch*0.45, 0, 0.16)
	if n.HygieneScore < 55.0 {
		mult *= 0.80 + (n.HygieneScore/55.0)*0.15
	} else if n.HygieneScore >= 85.0 {
		mult *= 1.05
	}
	mult *= 1.0 + float64(n.StarRating)*0.09
	mult *= 1.0 + clampApt((n.ReputationScore-55.0)/220.0, -0.15, 0.18)
	return clampApt(mult, 0.65, 1.55)
}

// ComputeVenueExpansionCost returns the SFC capital outlay required to open the next venue location
// for a <30-staff small/mid-size hospitality, retail, or franchise firm.
func ComputeVenueExpansionCost(scaledWage kernel.Amount, currentVenues int, archID string) kernel.Amount {
	if scaledWage <= 0 {
		scaledWage = 400_000
	}
	if currentVenues < 1 {
		currentVenues = 1
	}
	spec, ok := LookupBusinessArchetype(archID)
	baseMult := 1.8
	if ok && spec.MinSeedMult > 0 {
		baseMult = spec.MinSeedMult * 0.90
	}
	scaleStep := 1.0 + 0.15*float64(currentVenues-1)
	bps := int64(math.Round(baseMult * scaleStep * 10_000))
	amt, err := kernel.MulDiv(scaledWage, bps, 10_000)
	if err != nil || amt < 50_000 {
		return 50_000
	}
	return amt
}

// VenueMultiUnitRevenueFactor applies diminishing-return multi-unit revenue scaling and
// cannibalization/coordination drag as venueCount increases from 1..8.
func VenueMultiUnitRevenueFactor(venueCount int) float64 {
	if venueCount <= 1 {
		return 1.0
	}
	if venueCount > MaxSMBVenueCount {
		venueCount = MaxSMBVenueCount
	}
	// Concave multi-unit lift: 2 venues -> ~1.58x, 4 venues -> ~2.45x, 8 venues -> ~3.60x.
	return 1.0 + math.Pow(float64(venueCount-1), 0.72)*0.58
}

// --- B2: Inventor's Lab (Prototypes -> Commercialized Products) ---

// PrototypeProject tracks one personal R&D invention from prototyping through regulatory testing to royalties.
type PrototypeProject struct {
	ID                 string        `json:"id"`
	Domain             string        `json:"domain"` // hardware_device | software_tool | biotech_kit | clean_energy
	SectorID           string        `json:"sector_id"`
	TechWaveID         string        `json:"tech_wave_id,omitempty"`
	Stage              string        `json:"stage"` // prototyping | regulatory_testing | ready | commercialized | failed
	BudgetUSD          kernel.Amount `json:"budget_usd"`
	MonthsTotal        int           `json:"months_total"`
	MonthsDone         int           `json:"months_done"`
	QualityScore       float64       `json:"quality_score"`
	RegulatoryPassed   bool          `json:"regulatory_passed,omitempty"`
	PatentLinked       bool          `json:"patent_linked,omitempty"`
	CommercialMode     string        `json:"commercial_mode,omitempty"` // license | product_launch
	MonthlyRoyaltyUSD  kernel.Amount `json:"monthly_royalty_usd,omitempty"`
	LifetimeRevenueUSD kernel.Amount `json:"lifetime_revenue_usd,omitempty"`
	StartedTick        kernel.Tick   `json:"started_tick"`
	CommercializedTick kernel.Tick   `json:"commercialized_tick,omitempty"`
}

// PrototypeDomainSpec defines prototyping costs, timelines, regulatory difficulty, and bounded royalty caps.
type PrototypeDomainSpec struct {
	Domain         string
	SectorID       string
	MinBudgetUSD   kernel.Amount
	MaxBudgetUSD   kernel.Amount
	Months         int
	MinEducation   float64
	RegPassBase    float64
	MaxMonthlyCap  kernel.Amount
	BandwidthCost  int
	NeedsRegReview bool
}

var canonicalPrototypeDomains = []PrototypeDomainSpec{
	{
		Domain:         ProtoDomainSoftware,
		SectorID:       "tech",
		MinBudgetUSD:   200_000,   // $2,000 dev infrastructure
		MaxBudgetUSD:   5_000_000, // $50,000
		Months:         5,
		MinEducation:   45,
		RegPassBase:    0.88,
		MaxMonthlyCap:  1_800_000, // $18,000/mo ceiling
		BandwidthCost:  PrototypeBWPerUnit,
		NeedsRegReview: false,
	},
	{
		Domain:         ProtoDomainHardware,
		SectorID:       "consumer",
		MinBudgetUSD:   600_000,    // $6,000 tooling/PCB
		MaxBudgetUSD:   15_000_000, // $150,000
		Months:         8,
		MinEducation:   50,
		RegPassBase:    0.78,
		MaxMonthlyCap:  2_600_000, // $26,000/mo ceiling
		BandwidthCost:  PrototypeBWPerUnit,
		NeedsRegReview: true,
	},
	{
		Domain:         ProtoDomainCleanEnergy,
		SectorID:       "energy",
		MinBudgetUSD:   1_000_000,  // $10,000 lab bench & materials
		MaxBudgetUSD:   20_000_000, // $200,000
		Months:         9,
		MinEducation:   58,
		RegPassBase:    0.72,
		MaxMonthlyCap:  3_200_000, // $32,000/mo ceiling
		BandwidthCost:  PrototypeBWPerUnit,
		NeedsRegReview: true,
	},
	{
		Domain:         ProtoDomainBiotech,
		SectorID:       "healthcare",
		MinBudgetUSD:   1_500_000,  // $15,000 wet-lab & assay
		MaxBudgetUSD:   25_000_000, // $250,000
		Months:         11,
		MinEducation:   68,
		RegPassBase:    0.62,
		MaxMonthlyCap:  3_500_000, // $35,000/mo ceiling
		BandwidthCost:  PrototypeBWPerUnit,
		NeedsRegReview: true,
	},
}

// CanonicalPrototypeDomains returns a defensive copy of all Inventor's Lab prototype domains.
func CanonicalPrototypeDomains() []PrototypeDomainSpec {
	out := make([]PrototypeDomainSpec, len(canonicalPrototypeDomains))
	copy(out, canonicalPrototypeDomains)
	return out
}

// LookupPrototypeDomainSpec returns the spec for a canonical prototype domain.
func LookupPrototypeDomainSpec(domain string) (PrototypeDomainSpec, bool) {
	for _, s := range canonicalPrototypeDomains {
		if s.Domain == domain {
			return s, true
		}
	}
	return PrototypeDomainSpec{}, false
}

// ActivePrototypeCount counts prototypes currently in prototyping or regulatory testing stages.
func ActivePrototypeCount(protos []PrototypeProject) int {
	n := 0
	for _, p := range protos {
		if p.Stage == ProtoStagePrototyping || p.Stage == ProtoStageRegulatoryTest {
			n++
		}
	}
	return n
}

// ActiveInventorBandwidth returns total monthly bandwidth consumed by active prototypes.
func ActiveInventorBandwidth(protos []PrototypeProject) int {
	return ActivePrototypeCount(protos) * PrototypeBWPerUnit
}

// ComputePrototypeCommercialReturn computes bounded Pareto upfront and monthly royalty payouts
// (in USD minor units) when commercializing a ready prototype via licensing or direct product launch.
func ComputePrototypeCommercialReturn(
	proto PrototypeProject,
	mode string,
	techWaveBoost float64,
	patentCount int,
	u float64,
) (upfrontUSD, monthlyRoyaltyUSD kernel.Amount) {
	spec, ok := LookupPrototypeDomainSpec(proto.Domain)
	if !ok {
		return 0, 0
	}
	u = clampApt(u, 0, 1)
	qualMult := clampApt(0.45+proto.QualityScore/100.0, 0.45, 1.55)
	waveMult := 1.0 + clampApt(techWaveBoost, -0.15, 0.35)
	patentMult := 1.0
	if proto.PatentLinked || patentCount > 0 {
		patentMult = 1.0 + math.Min(0.25, 0.12+float64(patentCount)*0.03)
	}
	// Realistic Pareto return curve: median modest, top 2% strong breakout, capped below ArchOptimizerBot exploit ceiling.
	pareto := 0.55
	switch {
	case u > 0.98:
		pareto = 3.20
	case u > 0.90:
		pareto = 1.75
	case u > 0.65:
		pareto = 1.05
	case u < 0.25:
		pareto = 0.25
	}
	baseMonthly := float64(proto.BudgetUSD) * 0.055 * qualMult * waveMult * patentMult * pareto
	if mode == ProtoCommercialProductLaunch {
		// Direct product launch sacrifices immediate licensing lump sum for higher recurring margin.
		upfrontUSD = kernel.Amount(math.Round(float64(proto.BudgetUSD) * 0.18 * qualMult * math.Min(pareto, 1.8)))
		monthlyRoyaltyUSD = kernel.Amount(math.Round(baseMonthly * 1.25))
	} else {
		// Licensing deal yields higher immediate upfront cash with steadier, lower monthly royalty.
		upfrontUSD = kernel.Amount(math.Round(float64(proto.BudgetUSD) * 0.65 * qualMult * math.Min(pareto, 2.0)))
		monthlyRoyaltyUSD = kernel.Amount(math.Round(baseMonthly * 0.72))
	}
	if upfrontUSD > spec.MaxMonthlyCap*6 {
		upfrontUSD = spec.MaxMonthlyCap * 6
	}
	if monthlyRoyaltyUSD > spec.MaxMonthlyCap {
		monthlyRoyaltyUSD = spec.MaxMonthlyCap
	}
	if monthlyRoyaltyUSD < 0 {
		monthlyRoyaltyUSD = 0
	}
	if upfrontUSD < 0 {
		upfrontUSD = 0
	}
	return upfrontUSD, monthlyRoyaltyUSD
}

// --- B3: Pro & Combat Sports Career Loop ---

// SportsCareerState tracks an active or retired pro-athlete / combat-sports competitor profile.
// Includes upfront LeagueID & DisciplineID slots for v2.21.0 Pro Team Leagues/Olympics extensibility.
type SportsCareerState struct {
	Active                bool          `json:"active"`
	Retired               bool          `json:"retired,omitempty"`
	LeagueID              string        `json:"league_id,omitempty"`
	DisciplineID          string        `json:"discipline_id,omitempty"`
	DivisionRank          int           `json:"division_rank,omitempty"` // 1..100 (1 = Champion)
	Wins                  int           `json:"wins,omitempty"`
	Losses                int           `json:"losses,omitempty"`
	Draws                 int           `json:"draws,omitempty"`
	ChampionshipTitles    int           `json:"championship_titles,omitempty"`
	PeakWear              float64       `json:"peak_wear,omitempty"` // 0..100 cumulative concussion/joint wear
	SuspendedUntilTick    kernel.Tick   `json:"suspended_until_tick,omitempty"`
	SuspensionReason      string        `json:"suspension_reason,omitempty"`
	EndorsementTier       string        `json:"endorsement_tier,omitempty"`
	EndorsementMonthlyUSD kernel.Amount `json:"endorsement_monthly_usd,omitempty"`
	EndorsementUntilTick  kernel.Tick   `json:"endorsement_until_tick,omitempty"`
	NextEventReadyTick    kernel.Tick   `json:"next_event_ready_tick,omitempty"`
	LifetimePurseUSD      kernel.Amount `json:"lifetime_purse_usd,omitempty"`
	PostCareerRole        string        `json:"post_career_role,omitempty"`

	// v2.21.0 Wave L: Regional Pro Team Leagues, Martial Arts Belt/Dan, Olympics/Paralympics & Lifetime Medallist Pensions (omitempty).
	ProTeamLeagueID          string        `json:"pro_team_league_id,omitempty"`
	TeamClubID               string        `json:"team_club_id,omitempty"`
	ContractYearsLeft        int           `json:"contract_years_left,omitempty"`
	ContractAnnualUSD        kernel.Amount `json:"contract_annual_usd,omitempty"`
	PyramidTier              int           `json:"pyramid_tier,omitempty"` // 1..3 for soccer promotion-relegation
	PlayoffRuns              int           `json:"playoff_runs,omitempty"`
	FranchiseLegend          bool          `json:"franchise_legend,omitempty"`
	MartialArtDiscipline     string        `json:"martial_art_discipline,omitempty"` // judo | karate | taekwondo | kendo | sambo
	BeltDanGrade             int           `json:"belt_dan_grade,omitempty"`         // 0=kyu, 1..10=dan
	OlympicGold              int           `json:"olympic_gold,omitempty"`
	OlympicSilver            int           `json:"olympic_silver,omitempty"`
	OlympicBronze            int           `json:"olympic_bronze,omitempty"`
	ParalympicMedals         int           `json:"paralympic_medals,omitempty"`
	OlympicPensionPoints     int           `json:"olympic_pension_points,omitempty"`
	OlympicPensionMonthlyUSD kernel.Amount `json:"olympic_pension_monthly_usd,omitempty"`
	LastOlympicsCycle        int           `json:"last_olympics_cycle,omitempty"`
}

// SportsDisciplineSpec defines camp fees, cooldown cadence, injury/concussion risk, and purse bounds.
type SportsDisciplineSpec struct {
	ID              string
	DefaultLeagueID string
	CampFeeUSD      kernel.Amount
	CooldownMonths  int
	BaseInjuryProb  float64
	WearPerEvent    float64
	BasePurseUSD    kernel.Amount
	MaxPurseUSD     kernel.Amount
	IsCombat        bool
}

var canonicalSportsDisciplines = []SportsDisciplineSpec{
	{
		ID:              SportDisciplineCombatMMA,
		DefaultLeagueID: SportLeagueRegional,
		CampFeeUSD:      180_000, // $1,800 fight camp
		CooldownMonths:  4,
		BaseInjuryProb:  0.18,
		WearPerEvent:    7.5,
		BasePurseUSD:    750_000,    // $7,500 undercard
		MaxPurseUSD:     55_000_000, // $550,000 title purse cap
		IsCombat:        true,
	},
	{
		ID:              SportDisciplineBoxing,
		DefaultLeagueID: SportLeagueRegional,
		CampFeeUSD:      200_000, // $2,000 camp & sparring
		CooldownMonths:  4,
		BaseInjuryProb:  0.16,
		WearPerEvent:    8.0,
		BasePurseUSD:    850_000,    // $8,500
		MaxPurseUSD:     65_000_000, // $650,000 world title cap
		IsCombat:        true,
	},
	{
		ID:              SportDisciplineTeamCircuit,
		DefaultLeagueID: SportLeagueNational,
		CampFeeUSD:      120_000, // $1,200 seasonal conditioning
		CooldownMonths:  6,
		BaseInjuryProb:  0.10,
		WearPerEvent:    4.5,
		BasePurseUSD:    1_100_000,  // $11,000 seasonal bonus
		MaxPurseUSD:     40_000_000, // $400,000 championship bonus cap
		IsCombat:        false,
	},
	{
		ID:              SportDisciplineTrackField,
		DefaultLeagueID: SportLeagueNational,
		CampFeeUSD:      100_000, // $1,000 travel & coaching
		CooldownMonths:  5,
		BaseInjuryProb:  0.08,
		WearPerEvent:    4.0,
		BasePurseUSD:    550_000,    // $5,500 meet purse
		MaxPurseUSD:     25_000_000, // $250,000 grand-prix cap
		IsCombat:        false,
	},
	// v2.21.0 K3: Competitive Swimming, Figure Skating, Track & Field, and 5 Distinct Martial Arts.
	{
		ID:              SportDisciplineSwimming,
		DefaultLeagueID: SportLeagueNational,
		CampFeeUSD:      110_000,
		CooldownMonths:  5,
		BaseInjuryProb:  0.06,
		WearPerEvent:    3.5,
		BasePurseUSD:    600_000,
		MaxPurseUSD:     28_000_000,
		IsCombat:        false,
	},
	{
		ID:              SportDisciplineFigureSkating,
		DefaultLeagueID: SportLeagueNational,
		CampFeeUSD:      160_000,
		CooldownMonths:  5,
		BaseInjuryProb:  0.11,
		WearPerEvent:    5.5,
		BasePurseUSD:    700_000,
		MaxPurseUSD:     32_000_000,
		IsCombat:        false,
	},
	{
		ID:              SportDisciplineTrackAndField,
		DefaultLeagueID: SportLeagueNational,
		CampFeeUSD:      100_000,
		CooldownMonths:  5,
		BaseInjuryProb:  0.08,
		WearPerEvent:    4.0,
		BasePurseUSD:    580_000,
		MaxPurseUSD:     26_000_000,
		IsCombat:        false,
	},
	{
		ID:              SportDisciplineJudo,
		DefaultLeagueID: SportLeagueRegional,
		CampFeeUSD:      120_000,
		CooldownMonths:  4,
		BaseInjuryProb:  0.12,
		WearPerEvent:    5.0,
		BasePurseUSD:    620_000,
		MaxPurseUSD:     24_000_000,
		IsCombat:        true,
	},
	{
		ID:              SportDisciplineKarate,
		DefaultLeagueID: SportLeagueRegional,
		CampFeeUSD:      110_000,
		CooldownMonths:  4,
		BaseInjuryProb:  0.11,
		WearPerEvent:    4.5,
		BasePurseUSD:    560_000,
		MaxPurseUSD:     20_000_000,
		IsCombat:        true,
	},
	{
		ID:              SportDisciplineTaekwondo,
		DefaultLeagueID: SportLeagueRegional,
		CampFeeUSD:      115_000,
		CooldownMonths:  4,
		BaseInjuryProb:  0.12,
		WearPerEvent:    5.0,
		BasePurseUSD:    590_000,
		MaxPurseUSD:     22_000_000,
		IsCombat:        true,
	},
	{
		ID:              SportDisciplineKendo,
		DefaultLeagueID: SportLeagueRegional,
		CampFeeUSD:      105_000,
		CooldownMonths:  5,
		BaseInjuryProb:  0.07,
		WearPerEvent:    3.0,
		BasePurseUSD:    520_000,
		MaxPurseUSD:     18_000_000,
		IsCombat:        true,
	},
	{
		ID:              SportDisciplineSambo,
		DefaultLeagueID: SportLeagueRegional,
		CampFeeUSD:      120_000,
		CooldownMonths:  4,
		BaseInjuryProb:  0.14,
		WearPerEvent:    5.5,
		BasePurseUSD:    640_000,
		MaxPurseUSD:     26_000_000,
		IsCombat:        true,
	},
}

// CanonicalSportsDisciplines returns a defensive copy of all pro/combat sports disciplines.
func CanonicalSportsDisciplines() []SportsDisciplineSpec {
	out := make([]SportsDisciplineSpec, len(canonicalSportsDisciplines))
	copy(out, canonicalSportsDisciplines)
	return out
}

// LookupSportsDiscipline returns the spec for a canonical discipline ID.
func LookupSportsDiscipline(id string) (SportsDisciplineSpec, bool) {
	for _, s := range canonicalSportsDisciplines {
		if s.ID == id {
			return s, true
		}
	}
	return SportsDisciplineSpec{}, false
}

// ActiveSportsBandwidth returns monthly bandwidth consumed by an active pro/combat sports career.
func ActiveSportsBandwidth(sp *SportsCareerState) int {
	if sp == nil || !sp.Active || sp.Retired {
		return 0
	}
	return SportsActiveBWCost
}

// ComputeAthleticPeakFactor models the empirical athletic peak curve (peak ages 22-29,
// age-30..35 physical attrition, steep 36+ decline, and cumulative concussion/joint wear drag).
func ComputeAthleticPeakFactor(ageYears int, physique float64, peakWear float64) float64 {
	var ageCurve float64
	switch {
	case ageYears < 21:
		ageCurve = 0.84 + float64(max(ageYears-16, 0))*0.03
	case ageYears <= 29:
		ageCurve = 1.00
	case ageYears <= 35:
		// Steady age-30..35 physical attrition curve (-4.5% per year past 29).
		ageCurve = 1.00 - float64(ageYears-29)*0.045
	default:
		// Steep decline beyond age 35.
		ageCurve = 0.73 - float64(ageYears-35)*0.075
	}
	physMult := 0.80 + clampApt(physique, 1, 20)*0.02
	wearDrag := 1.0 - clampApt(peakWear, 0, 100)*0.0055
	return clampApt(ageCurve*physMult*wearDrag, 0.20, 1.30)
}

// ComputeSportsBoutWinOdds computes transparent win probability for the next bout or season fixture.
func ComputeSportsBoutWinOdds(ageYears int, physique, health, peakWear float64, divisionRank int, isTitleBout bool) float64 {
	peak := ComputeAthleticPeakFactor(ageYears, physique, peakWear)
	healthMult := clampApt(health/80.0, 0.45, 1.15)
	// Higher rankings face tougher opposition.
	oppDifficulty := 0.0
	if divisionRank <= 5 {
		oppDifficulty = 0.14
	} else if divisionRank <= 15 {
		oppDifficulty = 0.08
	} else if divisionRank <= 35 {
		oppDifficulty = 0.03
	}
	if isTitleBout {
		oppDifficulty += 0.08
	}
	odds := 0.44 + (peak-0.85)*0.55 + (healthMult-0.90)*0.22 - oppDifficulty
	return clampApt(odds, 0.12, 0.86)
}

// ComputeSportsPurseUSD computes bounded Pareto purse payout for a bout or seasonal competition.
func ComputeSportsPurseUSD(disciplineID string, divisionRank int, won, isTitleBout bool, reputation float64) kernel.Amount {
	spec, ok := LookupSportsDiscipline(disciplineID)
	if !ok {
		return 0
	}
	var rankFactor float64
	switch {
	case divisionRank <= 1:
		rankFactor = 22.0
	case divisionRank <= 5:
		rankFactor = 11.0
	case divisionRank <= 15:
		rankFactor = 4.5
	case divisionRank <= 35:
		rankFactor = 2.0
	default:
		rankFactor = 1.0
	}
	outcomeMult := 0.55
	if won {
		outcomeMult = 1.35
	}
	titleMult := 1.0
	if isTitleBout {
		titleMult = 1.65
	}
	repMult := 1.0 + clampApt(reputation, 0, 100)*0.004
	raw := float64(spec.BasePurseUSD) * rankFactor * outcomeMult * titleMult * repMult
	amt := kernel.Amount(math.Round(raw))
	if amt > spec.MaxPurseUSD {
		amt = spec.MaxPurseUSD
	}
	if amt < 100_000 {
		amt = 100_000
	}
	return amt
}

// ComputeSportsEndorsementOffer computes the eligible endorsement contract tier and monthly payout.
func ComputeSportsEndorsementOffer(sp *SportsCareerState, reputation float64, curTick kernel.Tick) (tier string, monthlyUSD kernel.Amount, durationMonths int) {
	if sp == nil || !sp.Active || sp.Retired || sp.SuspendedUntilTick > curTick {
		return SportEndorseNone, 0, 0
	}
	rank := sp.DivisionRank
	if rank <= 0 {
		rank = 60
	}
	repBoost := 1.0 + clampApt(reputation, 0, 100)*0.005
	switch {
	case (rank <= 3 || sp.ChampionshipTitles >= 1) && reputation >= 40:
		amt := kernel.Amount(math.Round(1_450_000 * repBoost)) // ~$14.5k-$21.7k/mo
		if amt > 2_200_000 {
			amt = 2_200_000
		}
		return SportEndorseGlobal, amt, 12
	case rank <= 15 && reputation >= 15:
		amt := kernel.Amount(math.Round(550_000 * repBoost)) // ~$5.5k-$8.2k/mo
		return SportEndorseNational, amt, 12
	case rank <= 50 || sp.Wins >= 2:
		amt := kernel.Amount(math.Round(180_000 * repBoost)) // ~$1.8k-$2.7k/mo
		return SportEndorseRegional, amt, 9
	default:
		return SportEndorseNone, 0, 0
	}
}

// LeagueForDivisionRank resolves progressive league promotion as an athlete climbs the rankings.
func LeagueForDivisionRank(rank int, defaultLeague string) string {
	switch {
	case rank > 0 && rank <= 10:
		return SportLeagueWorld
	case rank > 0 && rank <= 35:
		return SportLeagueNational
	default:
		if defaultLeague != "" {
			return defaultLeague
		}
		return SportLeagueRegional
	}
}

// IsValidOriginCuisineChoice reports whether iso3 is a valid non-empty origin cuisine selector.
func IsValidOriginCuisineChoice(iso3 string, allowed []string) bool {
	u := strings.ToUpper(strings.TrimSpace(iso3))
	if u == "" || u == "LOCAL" {
		return true
	}
	if len(u) != 3 {
		return false
	}
	if len(allowed) == 0 {
		return true
	}
	return slices.Contains(allowed, u)
}
