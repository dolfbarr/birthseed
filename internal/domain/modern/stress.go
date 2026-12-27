package modern

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"birthseed/internal/kernel"
)

// CurrentLoad returns the decayed ambient stress load contributed by this trauma at tick.
func (t StressTrauma) CurrentLoad(tick kernel.Tick) float64 {
	if tick >= t.ExpiresTick || t.InitialLoad <= 0 {
		return 0
	}
	dt := float64(tick - t.StartTick)
	if dt < 0 {
		dt = 0
	}
	hl := t.HalfLifeMo
	if hl <= 0 {
		hl = 3.0
	}
	v := t.InitialLoad * math.Exp(-math.Ln2*dt/hl)
	if v < 0.5 {
		return 0
	}
	return v
}

// EffectiveTraumaLoad applies sub-linear exponential saturation (asymptote 42.0) across active traumas
// and aggregates acute temporary bandwidth penalties capped at 20.
func EffectiveTraumaLoad(traumas []StressTrauma, tick kernel.Tick) (ambient float64, bwPenalty int) {
	raw := 0.0
	for _, tr := range traumas {
		raw += tr.CurrentLoad(tick)
		if tr.BWPenalty > 0 && tick < tr.BWExpiresTick {
			bwPenalty += tr.BWPenalty
		}
	}
	if raw > 0 {
		ambient = 42.0 * (1.0 - math.Exp(-raw/42.0))
	}
	if bwPenalty > 20 {
		bwPenalty = 20
	}
	return ambient, bwPenalty
}

// UpsertTrauma prunes expired traumas at tick, inserts or replaces tr by ID, and returns a canonically sorted slice.
func UpsertTrauma(traumas []StressTrauma, tr StressTrauma, tick kernel.Tick) []StressTrauma {
	out := make([]StressTrauma, 0, len(traumas)+1)
	for _, existing := range traumas {
		if existing.ID == tr.ID {
			continue
		}
		if existing.ExpiresTick > 0 && tick >= existing.ExpiresTick {
			continue
		}
		out = append(out, existing)
	}
	if tr.ID != "" && tr.InitialLoad > 0 && (tr.ExpiresTick == 0 || tick < tr.ExpiresTick) {
		out = append(out, tr)
	}
	slices.SortFunc(out, func(a, b StressTrauma) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return out
}

// StressEventShock scales an immediate acute stress shock by innate resilience and post-crisis adaptation dampening.
func StressEventShock(baseShock float64, inn InnateAttributes, cong []string, crisisAdaptation float64) float64 {
	if baseShock <= 0 {
		return baseShock
	}
	damp := 1.0 - clampApt(crisisAdaptation, 0.0, 0.65)
	return baseShock * StressGainMult(inn, cong) * damp
}

// StressEventShockWithEarned scales an acute stress shock including earned survivor resilience (-10%).
func StressEventShockWithEarned(baseShock float64, inn InnateAttributes, cong, earned []string, crisisAdaptation float64) float64 {
	out := StressEventShock(baseShock, inn, cong, crisisAdaptation)
	if out > 0 && HasTrait(earned, EarnedResilientSurvivor) {
		out *= 0.90
	}
	return out
}

// BandwidthOverloadStress computes monthly stress accumulation along the OECD/ILO-calibrated convex curve.
func BandwidthOverloadStress(bwUsed, bwCap int, inn InnateAttributes, cong []string, crisisAdaptation float64) float64 {
	if bwUsed <= bwCap {
		return 0
	}
	e := math.Min(float64(bwUsed-bwCap), 75.0)
	raw := (1.4 + 0.11*e + 0.0018*e*e) * StressGainMult(inn, cong)
	if raw > 14.5 {
		raw = 14.5
	}
	damp := 1.0 - 0.50*clampApt(crisisAdaptation, 0.0, 1.0)
	return raw * damp
}

// SelfManagedBusinessBW returns monthly bandwidth consumed by the rank-th (1-indexed) self-managed player firm.
func SelfManagedBusinessBW(headcount, rank1Indexed int) int {
	hc := headcount
	if hc < 1 {
		hc = 1
	} else if hc > 100 {
		hc = 100
	}
	rank := rank1Indexed
	if rank < 1 {
		rank = 1
	}
	return int(math.Round(float64(32+hc/10) * (1.0 + 0.35*float64(rank-1))))
}

// GMManagedBusinessBW returns fiduciary/oversight bandwidth consumed by the rank-th (1-indexed) delegated player firm.
func GMManagedBusinessBW(rank1Indexed int) int {
	rank := rank1Indexed
	if rank < 1 {
		rank = 1
	}
	return 8 + 2*(rank-1)
}

var (
	highSubsidyOECDCountries = map[string]bool{
		"DEU": true, "FRA": true, "SWE": true, "NOR": true, "DNK": true, "FIN": true,
		"AUT": true, "BEL": true, "ISL": true, "LUX": true, "EST": true, "SVN": true,
	}
	highOOPOECDCountries = map[string]bool{
		"USA": true, "GBR": true, "CHE": true, "AUS": true, "NZL": true,
		"CAN": true, "SGP": true, "JPN": true, "KOR": true, "IRL": true,
	}
)

func childBandBWAndStress(ageMo int) (float64, float64) {
	switch {
	case ageMo <= 3:
		return 18.0, 11.0
	case ageMo <= 35:
		return 14.0, 8.0
	case ageMo <= 71:
		return 10.0, 5.5
	case ageMo <= 155:
		return 7.0, 3.5
	default:
		return 5.0, 4.5
	}
}

func childPreschoolSubsidy(iso3 string) float64 {
	if highSubsidyOECDCountries[iso3] {
		return 0.65
	}
	if highOOPOECDCountries[iso3] {
		return 1.00
	}
	return 0.75
}

// ComputeChildBurden calculates total minor-child parenting bandwidth (capped at 40) and super-linear ambient stress (capped at 36).
func ComputeChildBurden(agesMonths []int, singleParent, grandparentSupport bool, careTier string) (bw int, ambientStress float64) {
	sorted := make([]int, 0, len(agesMonths))
	for _, m := range agesMonths {
		if m >= 0 && m < 216 {
			sorted = append(sorted, m)
		}
	}
	if len(sorted) == 0 {
		return 0, 0
	}
	slices.Sort(sorted)

	weights := [4]float64{1.00, 0.75, 0.65, 0.55}
	var bwF, sumCS float64
	for i, ageMo := range sorted {
		cbw, cs := childBandBWAndStress(ageMo)
		switch careTier {
		case ChildCareDaycare:
			if ageMo < 72 {
				cbw *= 0.60
				cs *= 0.75
			}
		case ChildCareNanny:
			cbw *= 0.35
			cs *= 0.60
		}
		wIdx := i
		if wIdx > 3 {
			wIdx = 3
		}
		bwF += cbw * weights[wIdx]
		sumCS += cs
	}

	ambientStress = math.Min(36.0, sumCS*(1.0+0.12*float64(len(sorted)-1)))
	if singleParent {
		bwF *= 1.45
		ambientStress *= 1.40
	}
	if grandparentSupport {
		bwF *= 0.85
		ambientStress *= 0.85
	}
	bw = int(math.Round(bwF))
	if bw > 40 {
		bw = 40
	}
	ambientStress = math.Min(ambientStress, 36.0)
	return bw, ambientStress
}

// ComputeChildUpkeepMonthly calculates age-banded, OECD-subsidized, USDA sibling-discounted monthly child upkeep.
func ComputeChildUpkeepMonthly(scaledMedianWage kernel.Amount, agesMonths []int, countryISO3, careTier string) kernel.Amount {
	return ComputeChildUpkeepMonthlyWithLifestyle(scaledMedianWage, agesMonths, countryISO3, careTier, LifestyleModest, 1.0)
}

// ComputeChildUpkeepMonthlyWithLifestyle computes smooth lifestyle- and CoL-scaled child upkeep (v2.18.0 H5).
func ComputeChildUpkeepMonthlyWithLifestyle(scaledMedianWage kernel.Amount, agesMonths []int, countryISO3, careTier, lifestyleTier string, colMult float64) kernel.Amount {
	if scaledMedianWage <= 0 {
		return 0
	}
	sorted := make([]int, 0, len(agesMonths))
	for _, m := range agesMonths {
		if m >= 0 && m < 216 {
			sorted = append(sorted, m)
		}
	}
	if len(sorted) == 0 {
		return 0
	}
	// Oldest child is Rank 1 (1.00x); younger siblings receive USDA economies-of-scale goods discounts.
	slices.SortFunc(sorted, func(a, b int) int { return cmp.Compare(b, a) })

	sibDiscounts := [4]float64{1.00, 0.78, 0.68, 0.62}
	subsidy := childPreschoolSubsidy(countryISO3)

	var total kernel.Amount
	for i, ageMo := range sorted {
		dIdx := i
		if dIdx > 3 {
			dIdx = 3
		}
		frac := SmoothChildUpkeepFraction(ageMo, lifestyleTier, colMult) * sibDiscounts[dIdx]
		if ageMo < 72 {
			frac *= subsidy
			if careTier == ChildCareDaycare {
				frac += 0.14 * subsidy
			}
		}
		bps := int64(math.Round(frac * 10_000))
		if amt, err := kernel.MulDiv(scaledMedianWage, bps, 10_000); err == nil && amt > 0 {
			total += amt
		}
	}
	if careTier == ChildCareNanny {
		if nannyFee, err := kernel.MulDiv(scaledMedianWage, 3500, 10_000); err == nil && nannyFee > 0 {
			total += nannyFee
		}
	}
	return total
}

// OngoingStressInput captures deterministic monthly stressor inputs evaluated in OngoingStressLoad.
type OngoingStressInput struct {
	AgeYears                   int
	Retired                    bool
	SchoolStatus               string
	EnrolledDegree             string
	ShelterStage               string
	CommuteMode                string
	CommuteZone                string
	TransitStrikeActive        bool
	HasMinor                   bool
	Employed                   bool
	CareerRung                 int
	CareerBranch               string
	JobSearchActive            bool
	UnemployedMonths           int
	LiquidRunwayMonths         float64
	SelfManagedBizCount        int
	SelfManagedHeadcounts      []int
	SelfManagedCofounderRelief []float64
	GMManagedBizCount          int
	BizDistressCount           int
	BizRivalReactionCount      int
	BizDebtCount               int
	ActiveSideHustle           bool
	SideHustleAmbientStress    float64
	SelfRentalCount            int
	VacantRentalCount          int
	AgencyRentalCount          int
	MinorChildAgesMonths       []int
	SingleParent               bool
	GrandparentSupport         bool
	ChildCareTier              string
	LifestyleTier              string
	HousingMode                string
	HousingTier                string
	OvercrowdedSlots           int
	UpkeepShortfall            bool
	HasArrears                 bool
	LegalStatus                string
	EmergencyHousing           bool
	Conscripted                bool
	LDRActive                  bool
	SocialSupportContacts      int
	ItemStressOffset           float64
	ErgonomicOverloadRelief    bool
	ActiveTraumas              []StressTrauma
	Focus                      kernel.FocusMode
	RoutineAlloc               *[6]uint8
	Tick                       kernel.Tick
	OnSabbatical               bool
	OnMedicalLeave             bool
	OnParentalLeave            bool
	OnServicePause             bool
	ConscriptionHarshness      float64
	ConscriptionCivilian       bool
	ConscriptionWeekend        bool
	HealthAmbientStressOffset  float64
}

// OngoingStressOutput separates suppressible work/life ambient stress, non-suppressible trauma floors, and auxiliary BW.
type OngoingStressOutput struct {
	WorkLifeAmbient      float64
	NonSuppressibleFloor float64
	TraumaBWPenalty      int
	ChildBW              int
	BusinessBW           int
	ConcurrentSwitchBW   int
	EffectiveTarget      float64
}

// VitalDriver represents a single localized causal driver of Health, Stress, Bandwidth, or Efficiency.
type VitalDriver struct {
	Key      string         `json:"key"`
	Label    kernel.TextRef `json:"label"`
	Delta    float64        `json:"delta"`
	Category string         `json:"category"` // "health" | "stress" | "bandwidth" | "efficiency"
	Unit     string         `json:"unit"`     // "hp/mo" | "stress" | "bw" | "mult"
	Severity string         `json:"severity"` // "positive" | "warning" | "negative" | "neutral"
}

// OngoingStressBreakdown decomposes OngoingStressOutput into itemized deterministic drivers.
type OngoingStressBreakdown struct {
	Output        OngoingStressOutput
	StressDrivers []VitalDriver
	FloorDrivers  []VitalDriver
	BWDrivers     []VitalDriver
	SocialBuffer  float64
	ItemOffset    float64
	TraumaLoad    float64
}

func stressDriverSeverity(delta float64) string {
	switch {
	case delta < -0.01:
		return "positive"
	case delta >= 10.0:
		return "negative"
	case delta > 0.01:
		return "warning"
	default:
		return "neutral"
	}
}

func appendStressDriver(list *[]VitalDriver, key, labelKey string, delta float64) {
	if math.Abs(delta) < 1e-9 {
		return
	}
	*list = append(*list, VitalDriver{
		Key:      key,
		Label:    kernel.NewTextRef(labelKey, nil),
		Delta:    delta,
		Category: "stress",
		Unit:     "stress",
		Severity: stressDriverSeverity(delta),
	})
}

func appendBWDriver(list *[]VitalDriver, key, labelKey string, bw int) {
	if bw == 0 {
		return
	}
	sev := "neutral"
	if bw >= 12 {
		sev = "warning"
	}
	*list = append(*list, VitalDriver{
		Key:      key,
		Label:    kernel.NewTextRef(labelKey, nil),
		Delta:    float64(bw),
		Category: "bandwidth",
		Unit:     "bw",
		Severity: sev,
	})
}

// OngoingStressLoad computes exact deterministic monthly ambient stress and auxiliary bandwidth components.
func OngoingStressLoad(in OngoingStressInput) OngoingStressOutput {
	return OngoingStressLoadWithBreakdown(in).Output
}

// OngoingStressLoadWithBreakdown computes OngoingStressOutput plus itemized driver rows for diagnostics parity.
func OngoingStressLoadWithBreakdown(in OngoingStressInput) OngoingStressBreakdown {
	var bd OngoingStressBreakdown
	out := &bd.Output

	effTrauma, traumaBW := EffectiveTraumaLoad(in.ActiveTraumas, in.Tick)
	bd.TraumaLoad = effTrauma
	out.TraumaBWPenalty = traumaBW
	appendBWDriver(&bd.BWDrivers, "bw_trauma", "modern.vital.driver.bw_trauma", traumaBW)

	if in.LegalStatus == LegalStatusIncarcerated {
		out.NonSuppressibleFloor = math.Max(62.0, effTrauma)
		if effTrauma > 62.0 {
			bd.FloorDrivers = append(bd.FloorDrivers, VitalDriver{
				Key:      "trauma_floor",
				Label:    kernel.NewTextRef("modern.vital.driver.trauma_floor", nil),
				Delta:    effTrauma,
				Category: "stress",
				Unit:     "stress",
				Severity: "negative",
			})
		} else {
			bd.FloorDrivers = append(bd.FloorDrivers, VitalDriver{
				Key:      "incarcerated_floor",
				Label:    kernel.NewTextRef("modern.vital.driver.incarcerated_floor", nil),
				Delta:    62.0,
				Category: "stress",
				Unit:     "stress",
				Severity: "negative",
			})
		}
	} else {
		out.NonSuppressibleFloor = effTrauma
		if effTrauma > 0 {
			bd.FloorDrivers = append(bd.FloorDrivers, VitalDriver{
				Key:      "trauma_floor",
				Label:    kernel.NewTextRef("modern.vital.driver.trauma_floor", nil),
				Delta:    effTrauma,
				Category: "stress",
				Unit:     "stress",
				Severity: "negative",
			})
		}
	}
	if in.EmergencyHousing {
		_, floorDelta, _ := ShelterStageModifiers(in.ShelterStage)
		out.NonSuppressibleFloor += floorDelta
		bd.FloorDrivers = append(bd.FloorDrivers, VitalDriver{
			Key:      "emergency_housing_floor",
			Label:    kernel.NewTextRef("modern.vital.driver.emergency_housing_floor", nil),
			Delta:    floorDelta,
			Category: "stress",
			Unit:     "stress",
			Severity: "negative",
		})
	}

	if in.AgeYears < 18 {
		switch {
		case in.AgeYears < 6:
			out.WorkLifeAmbient = 4.0
			appendStressDriver(&bd.StressDrivers, "childhood_base", "modern.vital.driver.childhood_base", 4.0)
		case in.SchoolStatus != SchoolStatusNotEnrolled:
			schoolBase := 16.0
			if in.AgeYears < 12 {
				schoolBase = 10.0
			}
			out.WorkLifeAmbient = schoolBase
			appendStressDriver(&bd.StressDrivers, "school_load", "modern.vital.driver.school_load", schoolBase)
			if in.Focus != kernel.FocusRecover {
				out.WorkLifeAmbient += 4.0
				appendStressDriver(&bd.StressDrivers, "focus", "modern.vital.driver.focus", 4.0)
			}
		default:
			out.WorkLifeAmbient = 6.0
			appendStressDriver(&bd.StressDrivers, "childhood_base", "modern.vital.driver.childhood_base", 6.0)
		}
		if in.ActiveSideHustle {
			out.WorkLifeAmbient += 6.0
			appendStressDriver(&bd.StressDrivers, "side_hustle", "modern.vital.driver.side_hustle", 6.0)
		}
		socialBuf := -0.75 * float64(min(max(in.SocialSupportContacts, 0), 4))
		bd.SocialBuffer = socialBuf
		appendStressDriver(&bd.StressDrivers, "social_support", "modern.vital.driver.social_support", socialBuf)
		out.EffectiveTarget = clampApt(out.WorkLifeAmbient+out.NonSuppressibleFloor+socialBuf, out.NonSuppressibleFloor, 92.0)
		return bd
	}

	// Adult baseline life admin & retirement floor.
	workAmb := 12.0
	if in.Retired {
		if in.LiquidRunwayMonths >= 120 {
			workAmb = 18.0
		} else {
			workAmb = 30.0
		}
		appendStressDriver(&bd.StressDrivers, "retirement_baseline", "modern.vital.driver.retirement_baseline", workAmb)
	} else {
		appendStressDriver(&bd.StressDrivers, "adult_baseline", "modern.vital.driver.adult_baseline", workAmb)
	}

	if in.Employed && !in.OnSabbatical && !in.OnParentalLeave && !in.OnServicePause {
		var jobLoad float64
		switch {
		case in.CareerRung >= 6:
			jobLoad = 30.0
		case in.CareerRung == 5:
			jobLoad = 26.0
		case in.CareerRung == 4:
			jobLoad = 22.0
		case in.CareerRung == 3:
			jobLoad = 18.0
		default:
			jobLoad = 14.0
		}
		workAmb += jobLoad
		appendStressDriver(&bd.StressDrivers, "career_load", "modern.vital.driver.career_load", jobLoad)
		if in.CareerBranch == BranchManagement {
			workAmb += 3.0
			appendStressDriver(&bd.StressDrivers, "mgmt_load", "modern.vital.driver.mgmt_load", 3.0)
		}
	}

	// Businesses (self-managed and GM-managed) + concurrent hybrid switch penalties.
	var selfBizAmb float64
	for k := 1; k <= in.SelfManagedBizCount; k++ {
		hc := 4
		if k-1 < len(in.SelfManagedHeadcounts) && in.SelfManagedHeadcounts[k-1] > 0 {
			hc = in.SelfManagedHeadcounts[k-1]
		}
		bw := SelfManagedBusinessBW(hc, k)
		amb := 16.0 * (1.0 + 0.50*float64(k-1))
		if k-1 < len(in.SelfManagedCofounderRelief) && in.SelfManagedCofounderRelief[k-1] > 0 {
			rel := clampApt(in.SelfManagedCofounderRelief[k-1], 0.0, 0.50)
			reducedBW := int(math.Round(float64(bw) * (1.0 - rel)))
			floorBW := GMManagedBusinessBW(k)
			if reducedBW < floorBW {
				reducedBW = floorBW
			}
			bw = reducedBW
			amb *= 1.0 - 0.70*rel
		}
		out.BusinessBW += bw
		workAmb += amb
		selfBizAmb += amb
	}
	appendStressDriver(&bd.StressDrivers, "self_business", "modern.vital.driver.self_business", selfBizAmb)

	var gmBizAmb float64
	for j := 1; j <= in.GMManagedBizCount; j++ {
		out.BusinessBW += GMManagedBusinessBW(j)
		step := j - 1
		if step > 6 {
			step = 6
		}
		amb := 5.0 + 1.5*float64(step)
		workAmb += amb
		gmBizAmb += amb
	}
	appendStressDriver(&bd.StressDrivers, "gm_business", "modern.vital.driver.gm_business", gmBizAmb)
	appendBWDriver(&bd.BWDrivers, "bw_businesses", "modern.vital.driver.bw_businesses", out.BusinessBW)

	var bizDisRivAmb float64
	if in.SelfManagedBizCount > 0 {
		bizDisRivAmb = 4.0*float64(max(in.BizDistressCount, 0)) + 5.0*float64(max(in.BizRivalReactionCount, 0))
	} else if in.GMManagedBizCount > 0 {
		bizDisRivAmb = 3.0*float64(max(in.BizDistressCount, 0)) + 3.0*float64(max(in.BizRivalReactionCount, 0))
	}
	workAmb += bizDisRivAmb
	appendStressDriver(&bd.StressDrivers, "biz_distress_rivals", "modern.vital.driver.biz_distress_rivals", bizDisRivAmb)

	bizDebtAmb := 3.0 * float64(max(in.BizDebtCount, 0))
	workAmb += bizDebtAmb
	appendStressDriver(&bd.StressDrivers, "biz_debt", "modern.vital.driver.biz_debt", bizDebtAmb)

	var switchAmb float64
	if in.Employed && !in.OnSabbatical && !in.OnParentalLeave && !in.OnServicePause {
		switch {
		case in.SelfManagedBizCount >= 2:
			out.ConcurrentSwitchBW += 16
			switchAmb = 8.0
		case in.SelfManagedBizCount == 1:
			out.ConcurrentSwitchBW += 10
			switchAmb = 8.0
		case in.GMManagedBizCount >= 3:
			out.ConcurrentSwitchBW += 6
			switchAmb = 4.0
		case in.GMManagedBizCount >= 1:
			out.ConcurrentSwitchBW += 4
			switchAmb = 4.0
		}
	}
	workAmb += switchAmb
	appendStressDriver(&bd.StressDrivers, "concurrent_switch", "modern.vital.driver.concurrent_switch", switchAmb)

	if in.ActiveSideHustle {
		add := in.SideHustleAmbientStress
		if add <= 0 {
			add = 7.0
		}
		workAmb += add
		appendStressDriver(&bd.StressDrivers, "side_hustle", "modern.vital.driver.side_hustle", add)
		if in.Employed {
			out.ConcurrentSwitchBW += 4
		}
	}
	if in.EnrolledDegree != "" && !in.OnServicePause {
		degAmb := 12.0
		if in.HasMinor {
			degAmb += 2.0
		}
		workAmb += degAmb
		appendStressDriver(&bd.StressDrivers, "enrolled_degree", "modern.vital.driver.enrolled_degree", degAmb)
		if in.Employed {
			out.ConcurrentSwitchBW += 6
		}
	}
	appendBWDriver(&bd.BWDrivers, "bw_concurrent_switch", "modern.vital.driver.bw_concurrent_switch", out.ConcurrentSwitchBW)

	if in.JobSearchActive {
		jsAmb := 4.0
		if in.Employed {
			jsAmb = 6.0
		}
		workAmb += jsAmb
		appendStressDriver(&bd.StressDrivers, "job_search", "modern.vital.driver.job_search", jsAmb)
	}
	if !in.Retired && !in.OnServicePause && in.EnrolledDegree == "" && !in.Employed && in.SelfManagedBizCount == 0 && in.GMManagedBizCount == 0 && in.UnemployedMonths > 0 {
		var stigma float64
		switch {
		case in.UnemployedMonths >= 12:
			stigma = 16.0
		case in.UnemployedMonths >= 6:
			stigma = 12.0
		case in.UnemployedMonths >= 3:
			stigma = 7.0
		default:
			stigma = 3.0
		}
		if in.LiquidRunwayMonths >= 12.0 {
			stigma *= 0.50
		}
		workAmb += stigma
		appendStressDriver(&bd.StressDrivers, "unemployment_stigma", "modern.vital.driver.unemployment_stigma", stigma)
	}

	rentalAmb := 3.0*float64(max(in.SelfRentalCount, 0)) + 2.0*float64(max(in.VacantRentalCount, 0)) + 1.0*float64(max(in.AgencyRentalCount, 0))
	workAmb += rentalAmb
	appendStressDriver(&bd.StressDrivers, "rentals", "modern.vital.driver.rentals", rentalAmb)

	var lifeAmb float64
	switch in.LifestyleTier {
	case LifestyleFrugal:
		lifeAmb = 3.0
	case LifestyleComfortable:
		if !in.UpkeepShortfall {
			lifeAmb = -2.0
		}
	case LifestyleLuxury:
		if !in.UpkeepShortfall {
			lifeAmb = -3.5
		}
	case LifestyleUltra:
		if !in.UpkeepShortfall {
			lifeAmb = -4.5
		}
	}
	workAmb += lifeAmb
	appendStressDriver(&bd.StressDrivers, "lifestyle", "modern.vital.driver.lifestyle", lifeAmb)

	var housingAmb float64
	switch in.HousingMode {
	case HousingParents:
		if in.AgeYears >= 25 {
			housingAmb = 0.8
		}
	case HousingRoommates:
		housingAmb = 2.5
	case HousingRent, HousingOwnedPrimary:
		switch in.HousingTier {
		case TierFamily, TierSuburban:
			housingAmb = -1.0
		case TierPenthouse:
			housingAmb = -3.0
		}
	case HousingCamperVan, HousingLiveaboardSailboat, HousingOffGridCabin, HousingIntentionalCohousing:
		if altSpec, okAlt := LookupAlternativeDwellingSpec(in.HousingMode); okAlt {
			housingAmb = altSpec.StressOffset
		}
	}
	workAmb += housingAmb
	appendStressDriver(&bd.StressDrivers, "housing", "modern.vital.driver.housing", housingAmb)

	if in.OvercrowdedSlots > 0 {
		overRate := 2.0
		if in.HousingMode == HousingRoommates {
			overRate = 4.0
		} else if in.HousingTier == TierStudio {
			overRate = 3.0
		}
		crowdAmb := overRate * float64(in.OvercrowdedSlots)
		workAmb += crowdAmb
		appendStressDriver(&bd.StressDrivers, "overcrowding", "modern.vital.driver.overcrowding", crowdAmb)
	}

	var focusAmb float64
	if in.RoutineAlloc != nil && ValidateRoutineAlloc(*in.RoutineAlloc) {
		focusAmb = RoutineAllocStressAmbient(in.RoutineAlloc)
	} else {
		switch in.Focus {
		case kernel.FocusGrindCareer:
			focusAmb = 10.0
		case kernel.FocusUpskill:
			focusAmb = 6.0
		case kernel.FocusNetwork:
			focusAmb = 4.0
		case kernel.FocusScoutDeals:
			focusAmb = 6.0
		case kernel.FocusRecover:
			// Recovery focus imposes zero work-life strain bonus.
		}
	}
	workAmb += focusAmb
	appendStressDriver(&bd.StressDrivers, "focus", "modern.vital.driver.focus", focusAmb)

	if in.UpkeepShortfall {
		workAmb += 8.0
		appendStressDriver(&bd.StressDrivers, "upkeep_shortfall", "modern.vital.driver.upkeep_shortfall", 8.0)
	}
	if in.HasArrears {
		workAmb += 10.0
		appendStressDriver(&bd.StressDrivers, "arrears", "modern.vital.driver.arrears", 10.0)
	}
	if in.LegalStatus == LegalStatusIndicted {
		workAmb += 12.0
		appendStressDriver(&bd.StressDrivers, "indicted", "modern.vital.driver.indicted", 12.0)
	}
	if in.Conscripted {
		var conAmb float64
		switch {
		case in.ConscriptionWeekend:
			conAmb = 3.0
		case in.ConscriptionCivilian:
			conAmb = 5.0
		case in.ConscriptionHarshness > 0:
			conAmb = clampApt(8.0+(in.ConscriptionHarshness-0.6)*8.0, 8.0, 18.0)
		default:
			conAmb = 14.0
		}
		workAmb += conAmb
		appendStressDriver(&bd.StressDrivers, "conscription", "modern.vital.driver.conscription", conAmb)
	}
	if in.LDRActive {
		workAmb += 5.0
		appendStressDriver(&bd.StressDrivers, "ldr", "modern.vital.driver.ldr", 5.0)
	}

	childBW, childAmb := ComputeChildBurden(in.MinorChildAgesMonths, in.SingleParent, in.GrandparentSupport, in.ChildCareTier)
	out.ChildBW = childBW
	workAmb += childAmb
	appendBWDriver(&bd.BWDrivers, "bw_children", "modern.vital.driver.bw_children", childBW)
	appendStressDriver(&bd.StressDrivers, "childcare", "modern.vital.driver.childcare", childAmb)

	workAmb += in.HealthAmbientStressOffset
	appendStressDriver(&bd.StressDrivers, "health_ambient", "modern.vital.driver.health_ambient", in.HealthAmbientStressOffset)

	if workAmb < 0 {
		workAmb = 0
	}
	out.WorkLifeAmbient = workAmb

	socialBuf := -0.75 * float64(min(max(in.SocialSupportContacts, 0), 4))
	itemOff := clampApt(in.ItemStressOffset, MaxItemStressModifier, 0.0)
	bd.SocialBuffer = socialBuf
	bd.ItemOffset = itemOff
	appendStressDriver(&bd.StressDrivers, "social_support", "modern.vital.driver.social_support", socialBuf)
	appendStressDriver(&bd.StressDrivers, "item_ambient", "modern.vital.driver.item_ambient", itemOff)

	out.EffectiveTarget = clampApt(out.WorkLifeAmbient+out.NonSuppressibleFloor+socialBuf+itemOff, out.NonSuppressibleFloor, 92.0)
	return bd
}

// ComputeRecoveryFloor returns the stress floor achievable in Recovery mode, clamped so it never
// exceeds EffectiveTarget (QA-16: prevents Target < Minimum contradictions and recovery floor traps).
func ComputeRecoveryFloor(out OngoingStressOutput) float64 {
	raw := math.Min(28.0, math.Max(out.WorkLifeAmbient*0.60, 4.0)) + out.NonSuppressibleFloor
	if raw > out.EffectiveTarget {
		raw = out.EffectiveTarget
	}
	if raw < out.NonSuppressibleFloor {
		raw = out.NonSuppressibleFloor
	}
	return raw
}

// ComputeStressHealthWear returns the monthly health change (<= 0) caused by high stress and
// Chronic Burnout, floored at 25.0 HP (shared by household simulation and vitals inspector; QA-17).
func ComputeStressHealthWear(health, stress float64, chronicBurnout bool, wearMult float64) float64 {
	if health <= 25.0 || wearMult <= 0 {
		return 0
	}
	var wear float64
	switch {
	case stress >= 95:
		wear = 2.2
		if chronicBurnout {
			wear += 0.8
		}
	case stress >= 85:
		wear = 1.4
		if chronicBurnout {
			wear += 0.6
		}
	case chronicBurnout:
		wear = 0.9
	case stress >= 70:
		wear = 0.5
	default:
		return 0
	}
	next := math.Max(25.0, health-wear*wearMult)
	return next - health
}

// ComputeEmergencyHousingHealthWear returns the monthly health change (<= 0) caused by emergency
// housing, incorporating shelter-stage multiplier, welfare cushion, low-HP damping, and 12.0 HP
// floor (shared by household simulation and vitals inspector; QA-17).
func ComputeEmergencyHousingHealthWear(health float64, shelterStage, welfareTier string) float64 {
	if health <= 12.0 {
		return 0
	}
	if shelterStage == "" {
		shelterStage = ShelterRoughSleeping
	}
	healthStageMult, _, _ := ShelterStageModifiers(shelterStage)
	policy := WelfarePolicyFor(welfareTier)
	wear := 0.8 * healthStageMult * (1.0 - policy.HealthDecayCushion)
	if health <= 25.0 {
		wear *= 0.5
	}
	if wear <= 0 {
		return 0
	}
	next := math.Max(12.0, health-wear)
	return next - health
}

// BereavementShockParams computes acute stress shock and decaying StressTrauma parameters per kin bond.
func BereavementShockParams(relKind string, targetAgeYears, actorAgeYears int, strength float64, tick kernel.Tick, targetID kernel.EntityID) (float64, StressTrauma) {
	bondFactor := clampApt(0.45+0.55*(clampApt(strength, 0, 100)/100.0), 0.45, 1.00)

	var acute, l0, hl float64
	var dMax, bw, bwMo int

	switch relKind {
	case kernel.RelChild:
		if bondFactor < 0.70 {
			bondFactor = 0.70
		}
		if targetAgeYears < 18 {
			acute, l0, hl, dMax, bw, bwMo = 38, 26, 9, 24, 10, 3
		} else {
			acute, l0, hl, dMax, bw, bwMo = 34, 23, 8, 24, 8, 3
		}
	case kernel.RelSpouse:
		if bondFactor < 0.70 {
			bondFactor = 0.70
		}
		acute, l0, hl, dMax, bw, bwMo = 32, 22, 6, 18, 8, 3
	case kernel.RelParent:
		if actorAgeYears < 18 {
			acute, l0, hl, dMax, bw, bwMo = 28, 18, 6, 18, 6, 3
		} else {
			acute, l0, hl, dMax, bw, bwMo = 22, 14, 4, 12, 6, 2
		}
	case kernel.RelSibling:
		acute, l0, hl, dMax, bw, bwMo = 18, 12, 4, 12, 4, 2
	case kernel.RelGrandparent, kernel.RelGrandchild:
		acute, l0, hl, dMax, bw, bwMo = 12, 7, 3, 8, 2, 1
	case kernel.RelFriend, kernel.RelMentor:
		if strength < 50 {
			return 0, StressTrauma{}
		}
		acute, l0, hl, dMax, bw, bwMo = 12, 7, 3, 6, 2, 1
	case kernel.RelAuntUncle, kernel.RelNieceNephew:
		acute, l0, hl, dMax, bw, bwMo = 8, 4, 2, 5, 0, 0
	case kernel.RelCousin, kernel.RelInLaw:
		acute, l0, hl, dMax, bw, bwMo = 6, 3, 2, 4, 0, 0
	default:
		return 0, StressTrauma{}
	}

	return acute * bondFactor, StressTrauma{
		ID:            fmt.Sprintf("grief:%s:%d", relKind, targetID),
		Kind:          "bereavement",
		SourceKey:     "modern.chron.relative_died",
		TargetID:      targetID,
		InitialLoad:   l0 * bondFactor,
		HalfLifeMo:    hl,
		StartTick:     tick,
		ExpiresTick:   tick + kernel.Tick(dMax),
		BWPenalty:     bw,
		BWExpiresTick: tick + kernel.Tick(bwMo),
	}
}
