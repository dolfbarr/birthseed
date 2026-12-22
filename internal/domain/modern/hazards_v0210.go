package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// Schema v3 natural disaster channels, severities, and Climate TPS window constants.
const (
	HazardSeismic     = "seismic"
	HazardCyclone     = "cyclone"
	HazardFlood       = "flood"
	HazardDroughtHeat = "drought_heat"
	HazardWildfire    = "wildfire"

	HazardSeverityModerate     = "moderate"
	HazardSeverityMajor        = "major"
	HazardSeverityCatastrophic = "catastrophic"

	// ClimateTPSWindowTicks defines the 12-month Temporary Protected Status asylum window
	// granted after a Major or Catastrophic Schema v3 natural disaster hits the actor's city.
	ClimateTPSWindowTicks kernel.Tick = 12
)

var (
	// Monthly weights sum strictly to 12.0 so SeasonalDisasterMultiplier averages 1.0 over a year.
	// NH cyclone peak runs Jul–Nov; SH mirrors by +6 months (Jan–May).
	cycloneMonthlyWeightsNH = [12]float64{
		0.2, 0.2, 0.2, 0.2, 0.2, 0.9,
		1.7, 2.1, 2.4, 2.0, 1.3, 0.6,
	}
	// NH flood combines spring snowmelt and summer/autumn monsoon rains.
	floodMonthlyWeightsNH = [12]float64{
		0.6, 0.6, 0.9, 1.1, 1.1, 1.3,
		1.5, 1.5, 1.3, 0.9, 0.6, 0.6,
	}
	// NH extreme heat / drought peaks Jun–Sep.
	droughtHeatMonthlyWeightsNH = [12]float64{
		0.3, 0.3, 0.5, 0.7, 1.1, 1.7,
		2.2, 2.2, 1.6, 0.8, 0.3, 0.3,
	}
	// NH wildfire season peaks Jul–Oct (sums strictly to 12.0).
	wildfireMonthlyWeightsNH = [12]float64{
		0.2, 0.2, 0.4, 0.6, 0.9, 1.5,
		2.2, 2.4, 2.0, 1.0, 0.4, 0.2,
	}
)

// HazardCooldownTicks returns per-city per-channel cooldown ticks before another disaster
// in the same hazard channel can trigger in that city.
func HazardCooldownTicks(channel string) kernel.Tick {
	switch channel {
	case HazardSeismic, HazardDroughtHeat:
		return 24
	case HazardCyclone, HazardFlood, HazardWildfire:
		return 12
	default:
		return 12
	}
}

// SeasonalDisasterMultiplier returns the seasonal hazard multiplier for channel, calendar month
// (1..12), and city latitude. For any fixed channel and latitude, the average across months 1..12
// equals 1.0 exactly.
func SeasonalDisasterMultiplier(channel string, month int, lat float64) float64 {
	if math.IsNaN(lat) {
		lat = 0
	}
	if channel == HazardSeismic {
		return 1.0
	}
	// Equatorial band within +/- 2 degrees exhibits minimal hemisphere summer/winter skew.
	if math.Abs(lat) < 2.0 {
		switch channel {
		case HazardCyclone, HazardFlood, HazardDroughtHeat:
			return 1.0
		default:
			return 1.0
		}
	}

	// Normalize month cleanly into 0..11; southern hemisphere shifts peak seasons by 6 months.
	idx := ((month-1)%12 + 12) % 12
	if lat < -2.0 {
		idx = (idx + 6) % 12
	}

	switch channel {
	case HazardCyclone:
		return cycloneMonthlyWeightsNH[idx]
	case HazardFlood:
		return floodMonthlyWeightsNH[idx]
	case HazardDroughtHeat:
		return droughtHeatMonthlyWeightsNH[idx]
	case HazardWildfire:
		return wildfireMonthlyWeightsNH[idx]
	default:
		return 1.0
	}
}

// SeasonalDisasterTickProb combines annualized city probability pAnnual with the monthly
// seasonal multiplier via AnnualToTickHazard, clamped safely inside [0, 0.99].
func SeasonalDisasterTickProb(pAnnual float64, channel string, month int, lat float64) float64 {
	if math.IsNaN(pAnnual) || pAnnual <= 0 {
		return 0
	}
	if pAnnual > 0.9999 {
		pAnnual = 0.9999
	}
	baseTick := AnnualToTickHazard(pAnnual, 12)
	mult := SeasonalDisasterMultiplier(channel, month, lat)
	p := baseTick * mult
	if p < 0 {
		return 0
	}
	if p > 0.99 {
		return 0.99
	}
	return p
}

// RollHazardSeverity maps a uniform draw u in [0, 1) to disaster severity:
// 65% Moderate, 28% Major, 7% Catastrophic.
func RollHazardSeverity(u float64) string {
	if math.IsNaN(u) || u < 0 {
		u = 0
	}
	if u < 0.65 {
		return HazardSeverityModerate
	}
	if u < 0.93 {
		return HazardSeverityMajor
	}
	return HazardSeverityCatastrophic
}

// clampDisasterResilience constrains city building_code_resilience into [0.0, 0.95].
func clampDisasterResilience(resilience float64) float64 {
	if math.IsNaN(resilience) || resilience < 0 {
		return 0
	}
	if resilience > 0.95 {
		return 0.95
	}
	return resilience
}

func severityIndex(sev string) int {
	switch sev {
	case HazardSeverityMajor:
		return 1
	case HazardSeverityCatastrophic:
		return 2
	default:
		return 0
	}
}

// ComputeDisasterHealthLoss computes protagonist health loss and catastrophe fatality flag.
// Building resilience attenuates injury by (1 - 0.65*R). Actors with preHealth > 30 are guarded
// against single-hit insta-death (post-hit health >= 8.0); fatal is true iff sev is Catastrophic
// and preHealth <= 25.0.
func ComputeDisasterHealthLoss(
	channel, sev string,
	resilience, preHealth float64,
	age int,
	lifestyle string,
	hasSolar, hasHVAC bool,
) (loss float64, fatal bool) {
	r := clampDisasterResilience(resilience)
	att := 1.0 - 0.65*r

	idx := severityIndex(sev)
	var baseTable [3]float64
	switch channel {
	case HazardSeismic:
		baseTable = [3]float64{3.5, 11.0, 24.0}
	case HazardCyclone:
		baseTable = [3]float64{2.5, 7.5, 15.0}
	case HazardFlood:
		baseTable = [3]float64{2.0, 6.0, 12.0}
	case HazardDroughtHeat:
		baseTable = [3]float64{2.5, 7.5, 14.0}
	case HazardWildfire:
		baseTable = [3]float64{3.0, 8.5, 16.0}
	default:
		baseTable = [3]float64{2.0, 6.0, 12.0}
	}

	raw := baseTable[idx] * att
	if channel == HazardDroughtHeat {
		if age >= 65 {
			raw *= 1.35
		} else if lifestyle == LifestyleFrugal {
			raw *= 1.15
		}
		if hasSolar || hasHVAC ||
			lifestyle == LifestyleComfortable ||
			lifestyle == LifestyleLuxury ||
			lifestyle == LifestyleUltra {
			raw *= 0.40
		}
	} else if channel == HazardCyclone && hasSolar {
		raw *= 0.85
	}

	if math.IsNaN(preHealth) || preHealth < 0 {
		preHealth = 0
	}
	loss = raw
	if loss < 0 {
		loss = 0
	}
	if preHealth > 30.0 && loss > preHealth-8.0 {
		loss = preHealth - 8.0
		if loss < 0 {
			loss = 0
		}
	}
	if loss > preHealth && preHealth > 0 {
		loss = preHealth
	}
	fatal = sev == HazardSeverityCatastrophic && preHealth <= 25.0
	return loss, fatal
}

// ComputeDisasterConditionDrop returns property structural condition points dropped (0..100 scale),
// attenuated by city building resilience via (1 - 0.50*R).
func ComputeDisasterConditionDrop(channel, sev string, resilience float64) float64 {
	r := clampDisasterResilience(resilience)
	att := 1.0 - 0.50*r
	idx := severityIndex(sev)
	var baseTable [3]float64
	switch channel {
	case HazardSeismic:
		baseTable = [3]float64{6.0, 16.0, 32.0}
	case HazardCyclone:
		baseTable = [3]float64{4.0, 12.0, 24.0}
	case HazardFlood:
		baseTable = [3]float64{3.0, 10.0, 20.0}
	case HazardDroughtHeat:
		baseTable = [3]float64{0.0, 3.0, 6.0}
	case HazardWildfire:
		baseTable = [3]float64{5.0, 14.0, 28.0}
	default:
		baseTable = [3]float64{3.0, 9.0, 18.0}
	}
	drop := baseTable[idx] * att
	if drop < 0 {
		return 0
	}
	return drop
}

// DisasterRepairCostRatio returns fractional repair shock relative to asset value,
// attenuated by building resilience (1 - 0.50*R).
func DisasterRepairCostRatio(channel, sev string, resilience float64) float64 {
	r := clampDisasterResilience(resilience)
	att := 1.0 - 0.50*r
	idx := severityIndex(sev)
	var baseTable [3]float64
	switch channel {
	case HazardSeismic:
		baseTable = [3]float64{0.04, 0.12, 0.28}
	case HazardCyclone:
		baseTable = [3]float64{0.03, 0.10, 0.22}
	case HazardFlood:
		baseTable = [3]float64{0.03, 0.09, 0.18}
	case HazardDroughtHeat:
		baseTable = [3]float64{0.00, 0.02, 0.04}
	default:
		baseTable = [3]float64{0.03, 0.08, 0.16}
	}
	ratio := baseTable[idx] * att
	if ratio < 0 {
		return 0
	}
	return ratio
}

// ComputeDisasterInsurancePayout computes insurance indemnification in local minor units using exact
// 128-bit MulDiv arithmetic:
// - Owner with renter_home_insurance subscription & active building carry: 80% above a 5% deductible
// - Owner with active mandatory building carry only: 55% basic structural coverage
// - Owner with lapsed building carry: 0 payout
// - Renter with renter_home_insurance subscription: 75% contents & relocation coverage
func ComputeDisasterInsurancePayout(damageLocal kernel.Amount, hasRenterHomeSub, buildingInsLapsed, isOwner bool) kernel.Amount {
	if damageLocal <= 0 {
		return 0
	}
	if isOwner {
		if buildingInsLapsed {
			return 0
		}
		if hasRenterHomeSub {
			deductible, err := kernel.MulDiv(damageLocal, 5, 100)
			if err != nil {
				return 0
			}
			eligible := damageLocal - deductible
			if eligible <= 0 {
				return 0
			}
			payout, err := kernel.MulDiv(eligible, 80, 100)
			if err != nil {
				return 0
			}
			return payout
		}
		payout, err := kernel.MulDiv(damageLocal, 55, 100)
		if err != nil {
			return 0
		}
		return payout
	}
	if !hasRenterHomeSub {
		return 0
	}
	payout, err := kernel.MulDiv(damageLocal, 75, 100)
	if err != nil {
		return 0
	}
	return payout
}

// ReliefShockForStoryletPreset returns a calibrated ReliefEventShock template for a storylet choice
// hook key. Returns false if preset is empty or unknown.
func ReliefShockForStoryletPreset(key string) (ReliefEventShock, bool) {
	preset := strings.TrimSpace(key)
	switch preset {
	case "festival":
		return ReliefEventShock{
			ID:             "story:festival",
			Channel:        "festival",
			ImmediateDelta: -4.0,
			AfterglowPeak:  -4.5,
			HalfLifeMonths: 3.0,
			MaxMonths:      6,
			Source:         kernel.NewTextRef("modern.relief.story_festival", nil),
		}, true
	case "family_warmth":
		return ReliefEventShock{
			ID:             "story:family_warmth",
			Channel:        "family_warmth",
			ImmediateDelta: -5.0,
			AfterglowPeak:  -5.5,
			HalfLifeMonths: 4.0,
			MaxMonths:      8,
			Source:         kernel.NewTextRef("modern.relief.story_family_warmth", nil),
		}, true
	case "milestone_joy":
		return ReliefEventShock{
			ID:             "story:milestone_joy",
			Channel:        "milestone_joy",
			ImmediateDelta: -6.0,
			AfterglowPeak:  -7.0,
			HalfLifeMonths: 6.0,
			MaxMonths:      12,
			Source:         kernel.NewTextRef("modern.relief.story_milestone_joy", nil),
		}, true
	case "civic_pride":
		return ReliefEventShock{
			ID:             "story:civic_pride",
			Channel:        "civic_pride",
			ImmediateDelta: -3.5,
			AfterglowPeak:  -4.0,
			HalfLifeMonths: 3.0,
			MaxMonths:      6,
			Source:         kernel.NewTextRef("modern.relief.story_civic_pride", nil),
		}, true
	case "creative_flow":
		return ReliefEventShock{
			ID:             "story:creative_flow",
			Channel:        "creative_flow",
			ImmediateDelta: -4.0,
			AfterglowPeak:  -5.0,
			HalfLifeMonths: 4.0,
			MaxMonths:      8,
			Source:         kernel.NewTextRef("modern.relief.story_creative_flow", nil),
		}, true
	case "community_bond":
		return ReliefEventShock{
			ID:             "story:community_bond",
			Channel:        "community_bond",
			ImmediateDelta: -4.0,
			AfterglowPeak:  -4.5,
			HalfLifeMonths: 3.0,
			MaxMonths:      6,
			Source:         kernel.NewTextRef("modern.relief.story_community_bond", nil),
		}, true
	case "nature_retreat":
		return ReliefEventShock{
			ID:             "story:nature_retreat",
			Channel:        "nature_retreat",
			ImmediateDelta: -5.5,
			AfterglowPeak:  -5.0,
			HalfLifeMonths: 2.5,
			MaxMonths:      5,
			Source:         kernel.NewTextRef("modern.relief.story_nature_retreat", nil),
		}, true
	default:
		return ReliefEventShock{}, false
	}
}
