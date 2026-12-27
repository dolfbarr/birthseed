package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// =============================================================================
// 1. Incremental Rural / Owner Self-Build (4 Mortgage-Free Cash Stages) [H4]
// =============================================================================

// SelfBuildStageCount is the number of incremental cash stages in self-build housing.
const SelfBuildStageCount = 4

// SelfBuildStageSpec defines cost share and value ratio for each self-build stage.
type SelfBuildStageSpec struct {
	Stage         int
	Key           string
	CostShareFrac float64
	Livability    bool // Stage 2+ provides usable shelter!
	Condition     float64
}

var selfBuildStages = [SelfBuildStageCount]SelfBuildStageSpec{
	{Stage: 1, Key: "modern.self_build.stage_1", CostShareFrac: 0.22, Livability: false, Condition: 40.0},
	{Stage: 2, Key: "modern.self_build.stage_2", CostShareFrac: 0.30, Livability: true, Condition: 62.0},
	{Stage: 3, Key: "modern.self_build.stage_3", CostShareFrac: 0.26, Livability: true, Condition: 82.0},
	{Stage: 4, Key: "modern.self_build.stage_4", CostShareFrac: 0.22, Livability: true, Condition: 98.0},
}

// SelfBuildStageInfo returns stage metadata for stage 1..4.
func SelfBuildStageInfo(stage int) SelfBuildStageSpec {
	if stage < 1 {
		return selfBuildStages[0]
	}
	if stage > SelfBuildStageCount {
		return selfBuildStages[SelfBuildStageCount-1]
	}
	return selfBuildStages[stage-1]
}

// ComputeSelfBuildTargetValue estimates total mortgage-free self-build target home value in local currency.
// Rural/peri-urban plots cost significantly less than metro turnkey houses (~52% of 1BR market quote).
func ComputeSelfBuildTargetValue(scaledMedianWage kernel.Amount, settlementTier string, propertyIndex float64) kernel.Amount {
	if scaledMedianWage <= 0 {
		scaledMedianWage = 200_000
	}
	if propertyIndex <= 0 {
		propertyIndex = 1.0
	}
	mult := 38.0 // ~3.1 years of median wage for owner-built rural shell + finish
	switch strings.ToLower(strings.TrimSpace(settlementTier)) {
	case "rural":
		mult = 30.0
	case "peri_urban":
		mult = 36.0
	case "urban":
		mult = 44.0
	case "metro":
		mult = 54.0
	}
	return kernel.Amount(math.Round(float64(scaledMedianWage) * mult * kernel.Clamp(propertyIndex, 0.5, 4.0)))
}

// ComputeSelfBuildStageCost returns the cash outlay required to complete stage (1..4).
func ComputeSelfBuildStageCost(targetValue kernel.Amount, stage int) kernel.Amount {
	spec := SelfBuildStageInfo(stage)
	amt := kernel.Amount(math.Round(float64(targetValue) * spec.CostShareFrac))
	if amt < 10_000 {
		amt = 10_000
	}
	return amt
}

// =============================================================================
// 2. Historical Housing Privatization (1991 ex-USSR & 1998 China Danwei) [H4]
// =============================================================================

var postSovietISO3s = map[string]bool{
	"RUS": true, "UKR": true, "BLR": true, "KAZ": true, "UZB": true,
	"GEO": true, "ARM": true, "AZE": true, "MDA": true, "KGZ": true,
	"TJK": true, "TKM": true, "EST": true, "LVA": true, "LTU": true,
}

// HistoricalPrivatizationKind returns "ussr_1991", "china_1998", or "" if not eligible.
func HistoricalPrivatizationKind(iso3 string, calendarYear, startYear int, settlementTier string) string {
	if startYear >= 2000 {
		return ""
	}
	iso := strings.ToUpper(strings.TrimSpace(iso3))
	if postSovietISO3s[iso] && calendarYear >= 1991 && calendarYear <= 1996 {
		return "ussr_1991"
	}
	if iso == "CHN" && calendarYear >= 1998 && calendarYear <= 2002 {
		tier := strings.ToLower(strings.TrimSpace(settlementTier))
		if tier != "rural" {
			return "china_1998"
		}
	}
	return ""
}

// =============================================================================
// 3. Homelessness Shelter Tiers [H4]
// =============================================================================

// Canonical homelessness shelter recovery stages (when HousingMode == HousingEmergency).
const (
	ShelterRoughSleeping = "rough_sleeping"
	ShelterPublic        = "public_shelter"
	ShelterTransitional  = "transitional_housing"
)

// NormalizeShelterStage returns the canonical shelter stage, defaulting to rough_sleeping during emergency housing.
func NormalizeShelterStage(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case ShelterPublic:
		return ShelterPublic
	case ShelterTransitional:
		return ShelterTransitional
	default:
		return ShelterRoughSleeping
	}
}

// ShelterStageModifiers returns (healthDecayMult, stressFloorDelta, jobPenalty) for each emergency shelter stage.
func ShelterStageModifiers(stage string) (healthDecayMult, stressFloorDelta, jobPenalty float64) {
	switch NormalizeShelterStage(stage) {
	case ShelterTransitional:
		return 0.30, 3.5, 0.03
	case ShelterPublic:
		return 0.60, 6.0, 0.07
	default: // rough_sleeping
		return 1.00, 9.0, 0.12
	}
}

// =============================================================================
// 4. Daily Commute Mode & Suburb-vs-Downtown Trade-Off [H4]
// =============================================================================

const (
	CommuteWalk    = "walk"
	CommuteTransit = "transit"
	CommuteCar     = "car"
	CommuteRemote  = "remote"

	ZoneDowntown = "downtown"
	ZoneSuburb   = "suburb"
)

// NormalizeCommuteMode canonicalizes a commute mode string.
func NormalizeCommuteMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case CommuteWalk:
		return CommuteWalk
	case CommuteTransit:
		return CommuteTransit
	case CommuteCar:
		return CommuteCar
	case CommuteRemote:
		return CommuteRemote
	default:
		return CommuteTransit
	}
}

// NormalizeCommuteZone canonicalizes downtown vs suburb location preference.
func NormalizeCommuteZone(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case ZoneSuburb:
		return ZoneSuburb
	default:
		return ZoneDowntown
	}
}

// CommuteEffects holds monthly BW, stress, and cost modifiers for commute mode + residential zone.
type CommuteEffects struct {
	BandwidthDelta float64
	StressDelta    float64
	RentMult       float64
	CostWageFrac   float64 // monthly transport cost as fraction of scaledMedianWage
}

// ComputeCommuteEffects computes the realistic commute trade-offs (walk/transit/car/remote × downtown/suburb).
func ComputeCommuteEffects(mode, zone string, transitStrike bool) CommuteEffects {
	m := NormalizeCommuteMode(mode)
	z := NormalizeCommuteZone(zone)
	var eff CommuteEffects
	if z == ZoneSuburb {
		eff.RentMult = 0.84 // suburbs are ~16% cheaper rent
	} else {
		eff.RentMult = 1.10 // downtown premium +10%
	}
	switch m {
	case CommuteWalk:
		eff.BandwidthDelta = 2.0
		eff.StressDelta = -1.2
		eff.CostWageFrac = 0.005
		if z == ZoneSuburb {
			eff.BandwidthDelta = 7.0
			eff.StressDelta = 1.5
		}
	case CommuteTransit:
		eff.BandwidthDelta = 4.5
		eff.StressDelta = 0.6
		eff.CostWageFrac = 0.035
		if z == ZoneSuburb {
			eff.BandwidthDelta += 3.5
			eff.StressDelta += 1.2
		}
		if transitStrike {
			eff.BandwidthDelta += 5.0
			eff.StressDelta += 3.5
			eff.CostWageFrac += 0.025
		}
	case CommuteCar:
		eff.BandwidthDelta = 3.5
		eff.StressDelta = 1.0
		eff.CostWageFrac = 0.075
		if z == ZoneSuburb {
			eff.BandwidthDelta += 2.0
			eff.StressDelta += 0.8
		}
	case CommuteRemote:
		eff.BandwidthDelta = 0.0
		eff.StressDelta = -1.8
		eff.CostWageFrac = 0.005
	}
	return eff
}

// =============================================================================
// 5. Everyday Owner-Occupied Home Emergencies [H4]
// =============================================================================

// Canonical everyday homeowner emergency event kinds.
const (
	HomeEmergencyBoiler  = "boiler_failure"
	HomeEmergencyRoof    = "roof_leak"
	HomeEmergencyMold    = "mold_remediation"
	HomeEmergencyBreakIn = "home_break_in"
	HomeEmergencyHOA     = "hoa_special_assessment"
)

// OwnerHomeEmergencySpec defines repair cost ratio, condition hit, and stress delta.
type OwnerHomeEmergencySpec struct {
	Kind         string
	StoryletID   string
	CostFracVal  float64 // fraction of property value
	ConditionHit float64
	StressHit    float64
	Insurable    bool
}

var ownerHomeEmergencies = [5]OwnerHomeEmergencySpec{
	{Kind: HomeEmergencyBoiler, StoryletID: "v2180_home_emergency_boiler", CostFracVal: 0.014, ConditionHit: 7.0, StressHit: 3.5, Insurable: false},
	{Kind: HomeEmergencyRoof, StoryletID: "v2180_home_emergency_roof", CostFracVal: 0.024, ConditionHit: 11.0, StressHit: 4.5, Insurable: true},
	{Kind: HomeEmergencyMold, StoryletID: "v2180_home_emergency_mold", CostFracVal: 0.018, ConditionHit: 9.0, StressHit: 4.0, Insurable: false},
	{Kind: HomeEmergencyBreakIn, StoryletID: "v2180_home_emergency_breakin", CostFracVal: 0.012, ConditionHit: 4.0, StressHit: 5.5, Insurable: true},
	{Kind: HomeEmergencyHOA, StoryletID: "v2180_home_emergency_hoa", CostFracVal: 0.016, ConditionHit: 0.0, StressHit: 3.0, Insurable: false},
}

// PickOwnerHomeEmergency deterministically selects one everyday homeowner emergency.
func PickOwnerHomeEmergency(rng *kernel.RNG) OwnerHomeEmergencySpec {
	if rng == nil {
		return ownerHomeEmergencies[0]
	}
	idx := rng.IntN(len(ownerHomeEmergencies))
	return ownerHomeEmergencies[idx]
}
