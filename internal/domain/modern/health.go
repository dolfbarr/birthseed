package modern

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"sync"

	"birthseed/internal/kernel"
)

// AcuteEpisode represents a time-bounded infectious, viral, or cardiac acute health crisis.
type AcuteEpisode struct {
	Kind          string      `json:"kind"`         // viral_uri, malaria_vector, enteric_infection, pneumonia, burnout_cardiac_flare
	Vector        string      `json:"vector"`       // cmnn | ncd
	Severity      string      `json:"severity"`     // mild | moderate | severe
	MonthsLeft    int         `json:"months_left"`  // remaining ticks
	TreatedTier   string      `json:"treated_tier"` // none | public | private
	StartedAtTick kernel.Tick `json:"started_at_tick"`
}

// InjuryCondition represents an active musculoskeletal trauma with temporary disability bounds.
type InjuryCondition struct {
	Kind          string      `json:"kind"`           // sprain_minor | fracture_moderate | severe_trauma
	Severity      string      `json:"severity"`       // minor | moderate | severe
	MonthsLeft    int         `json:"months_left"`    // remaining ticks
	BandwidthPen  int         `json:"bandwidth_pen"`  // 0, 10, 20
	EfficiencyPen float64     `json:"efficiency_pen"` // -0.10, -0.20, -0.35
	PausesSports  bool        `json:"pauses_sports"`
	StartedAtTick kernel.Tick `json:"started_at_tick"`
}

// ChronicCondition stores one chronic illness or granular mental health track and screening stage.
type ChronicCondition struct {
	Kind            string      `json:"kind"`  // hypertension, cardiovascular, copd, diabetes_t2, chronic_burnout, depression, anxiety, ptsd_grief, mental_health
	Stage           string      `json:"stage"` // undiagnosed | managed | uncontrolled
	Severity        float64     `json:"severity"`
	OnsetTick       kernel.Tick `json:"onset_tick"`
	DiagnosedAtTick kernel.Tick `json:"diagnosed_at_tick,omitempty"`
}

// PetSpecies constants, origin options, and lifecycle parameters across 5 companion species.
const (
	PetSpeciesDog      = "dog"
	PetSpeciesCat      = "cat"
	PetSpeciesBird     = "bird"
	PetSpeciesSmallPet = "small_pet"
	PetSpeciesHorse    = "horse"

	PetOriginShelter = "shelter"
	PetOriginBreeder = "breeder"
)

// PetSpec holds static adoption, upkeep, bandwidth, lifespan, and therapy attributes per species.
type PetSpec struct {
	Species         string
	ShelterFeeUSD   kernel.Amount
	BreederFeeUSD   kernel.Amount
	UpkeepUSD       kernel.Amount
	MinLifeMonths   int
	MaxLifeMonths   int
	BandwidthCost   int
	StressAtten     float64
	TherapyEligible bool
}

// AllPetSpecies returns the canonically ordered list of 5 supported companion animal species.
func AllPetSpecies() []string {
	return []string{PetSpeciesDog, PetSpeciesCat, PetSpeciesBird, PetSpeciesSmallPet, PetSpeciesHorse}
}

// IsValidPetSpecies reports whether s names one of the 5 canonical companion animal species.
func IsValidPetSpecies(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case PetSpeciesDog, PetSpeciesCat, PetSpeciesBird, PetSpeciesSmallPet, PetSpeciesHorse:
		return true
	default:
		return false
	}
}

// PetSpeciesSpec returns species lifecycle attributes, defaulting safely to PetSpeciesDog.
func PetSpeciesSpec(species string) PetSpec {
	switch strings.ToLower(strings.TrimSpace(species)) {
	case PetSpeciesCat:
		return PetSpec{
			Species: PetSpeciesCat, ShelterFeeUSD: 15_000, BreederFeeUSD: 65_000, UpkeepUSD: 6_000,
			MinLifeMonths: 144, MaxLifeMonths: 192, BandwidthCost: 2, StressAtten: 0.05, TherapyEligible: true,
		}
	case PetSpeciesBird:
		return PetSpec{
			Species: PetSpeciesBird, ShelterFeeUSD: 8_000, BreederFeeUSD: 35_000, UpkeepUSD: 3_000,
			MinLifeMonths: 120, MaxLifeMonths: 240, BandwidthCost: 1, StressAtten: 0.03, TherapyEligible: false,
		}
	case PetSpeciesSmallPet:
		return PetSpec{
			Species: PetSpeciesSmallPet, ShelterFeeUSD: 5_000, BreederFeeUSD: 18_000, UpkeepUSD: 2_500,
			MinLifeMonths: 36, MaxLifeMonths: 72, BandwidthCost: 1, StressAtten: 0.03, TherapyEligible: false,
		}
	case PetSpeciesHorse:
		return PetSpec{
			Species: PetSpeciesHorse, ShelterFeeUSD: 250_000, BreederFeeUSD: 850_000, UpkeepUSD: 45_000,
			MinLifeMonths: 240, MaxLifeMonths: 360, BandwidthCost: 6, StressAtten: 0.07, TherapyEligible: true,
		}
	default:
		return PetSpec{
			Species: PetSpeciesDog, ShelterFeeUSD: 25_000, BreederFeeUSD: 90_000, UpkeepUSD: 9_500,
			MinLifeMonths: 120, MaxLifeMonths: 168, BandwidthCost: 3, StressAtten: 0.05, TherapyEligible: true,
		}
	}
}

// MaxPetNameRunes bounds custom user-assigned pet names (v2.14.0).
const MaxPetNameRunes = 32

// PetRecord stores a companion animal lifecycle state (stored under CompHealth to keep EntityStore lean).
type PetRecord struct {
	ID               string      `json:"id"`      // deterministic pet_<tick>_<seq>
	Species          string      `json:"species"` // dog | cat | bird | small_pet | horse
	NameKey          string      `json:"name_key"`
	CustomName       string      `json:"custom_name,omitempty"`
	Breed            string      `json:"breed,omitempty"`
	CoatColor        string      `json:"coat_color,omitempty"`
	AgeMonths        int         `json:"age_months"`
	LifespanMonths   int         `json:"lifespan_months"` // dog: 120..168, cat: 144..192, bird: 120..240, small_pet: 36..72, horse: 240..360
	Health           float64     `json:"health"`
	AdoptedAtTick    kernel.Tick `json:"adopted_at_tick"`
	LastVetEventTick kernel.Tick `json:"last_vet_event_tick,omitempty"`
	ShortfallMonths  int         `json:"shortfall_months,omitempty"`
	Origin           string      `json:"origin,omitempty"` // shelter | breeder | litter
	TrainingSkill    float64     `json:"training_skill,omitempty"`
	TherapyCertified bool        `json:"therapy_certified,omitempty"`
	ShowAwards       int         `json:"show_awards,omitempty"`
	LastTrainTick    kernel.Tick `json:"last_train_tick,omitempty"`
	IsLost           bool        `json:"is_lost,omitempty"`
	LitterBorn       bool        `json:"litter_born,omitempty"`
}

// SamplePetAppearance deterministically picks a species-appropriate breed, coat color, and starting age in months.
func SamplePetAppearance(species, origin string, rng *kernel.RNG) (breed, coat string, ageMonths int) {
	breeds := map[string][]string{
		PetSpeciesDog:      {"mixed_shepherd", "labrador", "shiba", "terrier", "poodle", "beagle"},
		PetSpeciesCat:      {"domestic_shorthair", "tabby", "siamese", "maine_coon", "british_shorthair", "calico"},
		PetSpeciesBird:     {"budgie", "cockatiel", "canary", "lovebird"},
		PetSpeciesSmallPet: {"dwarf_rabbit", "guinea_pig", "hamster", "ferret"},
		PetSpeciesHorse:    {"warmblood", "quarter_horse", "arabian", "fjord"},
	}
	coats := []string{"amber", "slate", "snow", "chestnut", "brindle", "silver", "sable"}
	bList := breeds[species]
	if len(bList) == 0 {
		bList = breeds[PetSpeciesDog]
	}
	if rng == nil {
		return bList[0], coats[0], 12
	}
	breed = bList[rng.IntN(len(bList))]
	coat = coats[rng.IntN(len(coats))]
	switch origin {
	case "breeder":
		ageMonths = 3 + rng.IntN(4) // 3..6 months puppy/kitten/juvenile
	case "litter":
		ageMonths = 2
	default: // shelter: varied puppy/young, adult, or senior rescue ages
		roll := rng.IntN(100)
		switch {
		case roll < 30: // puppy / young (4..12m)
			ageMonths = 4 + rng.IntN(9)
		case roll < 75: // adult (14..60m, clamped for small_pet)
			maxAdult := 60
			if species == PetSpeciesSmallPet {
				maxAdult = 24
			}
			ageMonths = 14 + rng.IntN(max(1, maxAdult-13))
		default: // senior rescue (66..108m, clamped for small_pet)
			if species == PetSpeciesSmallPet {
				ageMonths = 24 + rng.IntN(12)
			} else {
				ageMonths = 66 + rng.IntN(42)
			}
		}
	}
	return breed, coat, ageMonths
}

// HealthComponent tracks morbidity channels, biological aging, wellness, sabbaticals, and pets.
type HealthComponent struct {
	Acute                    *AcuteEpisode          `json:"acute,omitempty"`
	Injury                   *InjuryCondition       `json:"injury,omitempty"`
	Chronics                 []ChronicCondition     `json:"chronics,omitempty"`
	Habits                   []HabitTrackState      `json:"habits,omitempty"`
	YouthConduct             YouthConductState      `json:"youth_conduct,omitempty"`
	Pets                     []PetRecord            `json:"pets,omitempty"`
	RehabUntilTick           kernel.Tick            `json:"rehab_until_tick,omitempty"`
	RehabInpatient           bool                   `json:"rehab_inpatient,omitempty"`
	AcquiredMobilityImpaired bool                   `json:"acquired_mobility_impaired,omitempty"`
	HabitBioAgeYears         float64                `json:"habit_bio_age_years,omitempty"`
	ChronicBioAgeYears       float64                `json:"chronic_bio_age_years,omitempty"`
	TherapyActive            bool                   `json:"therapy_active,omitempty"`
	TherapyStreakMonths      int                    `json:"therapy_streak_months,omitempty"`
	MedicalLeaveUntilTick    kernel.Tick            `json:"medical_leave_until_tick,omitempty"`
	MedicalLeaveStartedTick  kernel.Tick            `json:"medical_leave_started_tick,omitempty"`
	MedicalLeavePayRatio     float64                `json:"medical_leave_pay_ratio,omitempty"`
	SabbaticalUntilTick      kernel.Tick            `json:"sabbatical_until_tick,omitempty"`
	SabbaticalStartedTick    kernel.Tick            `json:"sabbatical_started_tick,omitempty"`
	SabbaticalAbroad         bool                   `json:"sabbatical_abroad,omitempty"`
	LastSabbaticalEndTick    kernel.Tick            `json:"last_sabbatical_end_tick,omitempty"`
	LastScreeningTick        kernel.Tick            `json:"last_screening_tick,omitempty"`
	LastVacationTick         kernel.Tick            `json:"last_vacation_tick,omitempty"`
	MorbidityDamperUntilTick kernel.Tick            `json:"morbidity_damper_until_tick,omitempty"`
	PetSeq                   int                    `json:"pet_seq,omitempty"`
	PsychMedActive           bool                   `json:"psych_med_active,omitempty"`
	PsychMedStreakMonths     int                    `json:"psych_med_streak_months,omitempty"`
	SocialIsolationMonths    int                    `json:"social_isolation_months,omitempty"`
	ElderAutonomy            *ElderAutonomyState    `json:"elder_autonomy,omitempty"`
	Gambling                 *GamblingState         `json:"gambling,omitempty"`
	ActiveSymptoms           []SymptomCue           `json:"active_symptoms,omitempty"`
	CardiacRehab             *CardiacRehabState     `json:"cardiac_rehab,omitempty"`
	Oncology                 *OncologyState         `json:"oncology,omitempty"`
	OrganDonorStatus         string                 `json:"organ_donor_status,omitempty"`
	OrganFailure             *OrganFailureState     `json:"organ_failure,omitempty"`
	Palliative               *PalliativeCareState   `json:"palliative,omitempty"`
	RoutineHabits            *RoutineHealthHabits   `json:"routine_habits,omitempty"`
	AllostaticLoad           float64                `json:"allostatic_load,omitempty"`
	LastCancerScreenTick     map[string]kernel.Tick `json:"last_cancer_screen_tick,omitempty"`
}

// HasMobilityLimitation returns true if the actor has either congenital, trauma-acquired, or homebound geriatric mobility impairment.
func HasMobilityLimitation(congenital []string, hc *HealthComponent) bool {
	if HasTrait(congenital, CongLame) {
		return true
	}
	if hc == nil {
		return false
	}
	return hc.AcquiredMobilityImpaired || (hc.ElderAutonomy != nil && hc.ElderAutonomy.MobilityTier >= MobilityHomebound)
}

// HasMobilityLimitationForPerson checks both legacy congenital/acquired flags and v2.19.0 graded GMFCS mobility.
func HasMobilityLimitationForPerson(pc PersonComponent, hc *HealthComponent) bool {
	if pc.Disability != nil && pc.Disability.MobilityGMFCS >= 2 {
		return true
	}
	return HasMobilityLimitation(pc.CongenitalTraits, hc)
}

// EffectiveBioAge computes chronological age shifted by biotech offset, habits, and chronic disease burden.
func EffectiveBioAge(ageYears int, pc PersonComponent, hc *HealthComponent) float64 {
	eff := float64(ageYears) - pc.BioAgeOffsetYears
	if hc != nil {
		eff += hc.HabitBioAgeYears + hc.ChronicBioAgeYears
	}
	if eff < 0 {
		return 0
	}
	return eff
}

// RecomputeChronicBioAge returns total accelerated biological aging [0..14] years across chronic conditions.
func RecomputeChronicBioAge(chronics []ChronicCondition) float64 {
	total := 0.0
	for _, c := range chronics {
		var unm, mgd float64
		switch c.Kind {
		case "hypertension":
			unm, mgd = 2.0, 0.5
		case "cardiovascular":
			unm, mgd = 5.5, 1.8
		case "copd":
			unm, mgd = 4.0, 1.5
		case "diabetes_t2":
			unm, mgd = 3.5, 1.0
		}
		if c.Stage == "managed" {
			total += mgd
		} else {
			total += unm
		}
	}
	return clampApt(total, 0.0, 14.0)
}

// UpsertChronic inserts or updates one chronic condition and keeps the slice canonically sorted by Kind.
func upsertSortedByKey[T any, K cmp.Ordered](items []T, next T, key func(T) K) []T {
	out := make([]T, 0, len(items)+1)
	nextKey := key(next)
	replaced := false
	for _, item := range items {
		if key(item) == nextKey {
			out = append(out, next)
			replaced = true
		} else {
			out = append(out, item)
		}
	}
	if !replaced {
		out = append(out, next)
	}
	slices.SortFunc(out, func(a, b T) int {
		return cmp.Compare(key(a), key(b))
	})
	return out
}

func UpsertChronic(chronics []ChronicCondition, next ChronicCondition) []ChronicCondition {
	return upsertSortedByKey(chronics, next, func(c ChronicCondition) string { return c.Kind })
}

// HasChronic reports whether the actor holds a condition of kind (and optionally checks stage).
func HasChronic(hc *HealthComponent, kind string) (ChronicCondition, bool) {
	if hc == nil {
		return ChronicCondition{}, false
	}
	for _, c := range hc.Chronics {
		if c.Kind == kind {
			return c, true
		}
	}
	return ChronicCondition{}, false
}

// HasActivePaidPet reports whether at least one pet has current upkeep (< 2 shortfall months).
func HasActivePaidPet(hc *HealthComponent) bool {
	if hc == nil {
		return false
	}
	for _, p := range hc.Pets {
		if p.ShortfallMonths < 2 {
			return true
		}
	}
	return false
}

// HasTherapyPet reports whether at least one paid companion animal is therapy-certified.
func HasTherapyPet(hc *HealthComponent) bool {
	if hc == nil {
		return false
	}
	for _, p := range hc.Pets {
		if p.ShortfallMonths < 2 && p.TherapyCertified {
			return true
		}
	}
	return false
}

// TotalPetsBandwidth returns total monthly bandwidth consumed by all pets in the household,
// applying convex care bandwidth beyond 2 companion pets (v2.11.0 N1).
func TotalPetsBandwidth(hc *HealthComponent) int {
	if hc == nil {
		return 0
	}
	total := 0
	for i, p := range hc.Pets {
		base := PetSpeciesSpec(p.Species).BandwidthCost
		if i >= 2 {
			extra := i - 1
			base = int(math.Round(float64(base)*(1.0+0.25*float64(extra)))) + extra
		}
		total += base
	}
	return total
}

const (
	gompertzBeta = 0.090
	eulerGamma   = 0.5772156649
)

type gompertzKey struct {
	le  float64
	irm float64
}

type gompertzVal struct {
	lambda float64
	alpha  float64
}

var gompertzParamCache sync.Map

// SolveGompertzParams solves national Makeham background mortality (lambda) and Gompertz senescence scale (alpha)
// calibrated to UN WPP 2024 LifeExpectancy and IllnessRiskMult via deterministic 24-iteration bisection (pure-memoized).
func SolveGompertzParams(lifeExp, illnessRiskMult float64) (lambda, alpha float64) {
	if lifeExp < 45 {
		lifeExp = 45
	}
	if lifeExp > 95 {
		lifeExp = 95
	}
	if illnessRiskMult <= 0 {
		illnessRiskMult = 1.0
	}
	key := gompertzKey{le: lifeExp, irm: illnessRiskMult}
	if cached, ok := gompertzParamCache.Load(key); ok {
		v := cached.(gompertzVal)
		return v.lambda, v.alpha
	}
	// Monotonic LE-scaled morbidity wear offset ensures both low-e0 (lambda-dominated) and high-e0
	// (chronic NCD + post-45 wear) cohorts converge within +/- 1.5y of target life expectancy.
	morbOffset := 0.8 + clampApt((lifeExp-52.0)*0.105, 0.0, 4.4)
	targetLE := lifeExp + morbOffset
	lambda = clampApt(0.00038*math.Pow(illnessRiskMult, 2.1), 0.00020, 0.00420)
	alpha0 := gompertzBeta * math.Exp(-gompertzBeta*targetLE-eulerGamma)
	lo := alpha0 * 0.05
	hi := alpha0 * 8.0

	evalLE := func(a float64) float64 {
		sum := 0.0
		surv := 1.0
		for age := 0; age <= 115; age++ {
			sum += surv
			mu := lambda + a*math.Exp(gompertzBeta*float64(age))
			surv *= math.Exp(-mu)
		}
		return sum - 0.5
	}

	for iter := 0; iter < 24; iter++ {
		mid := 0.5 * (lo + hi)
		if evalLE(mid) > targetLE {
			lo = mid
		} else {
			hi = mid
		}
	}
	alpha = 0.5 * (lo + hi)
	gompertzParamCache.Store(key, gompertzVal{lambda: lambda, alpha: alpha})
	return lambda, alpha
}

// ComputeMonthlyMortalityHazard computes the raw Gompertz-Makeham per-tick mortality probability q_tick (H1, Age 0+).
func ComputeMonthlyMortalityHazard(
	cc CountryComponent,
	ent *kernel.Entity,
	pc PersonComponent,
	hc *HealthComponent,
	extRiskMult, ticksPerYear float64,
) float64 {
	if ent == nil || !ent.Alive || ticksPerYear <= 0 {
		return 0
	}
	prof := HealthProfileFor(cc)
	le := cc.LifeExpectancy
	if le <= 40 {
		le = 78.0
	}
	lambda, alpha := SolveGompertzParams(le, prof.IllnessRiskMult)
	hp := 75.0
	if ent.BaseStats != nil {
		if h, ok := ent.BaseStats["core:stat:health"]; ok {
			hp = h
		}
	}
	return ComputeMonthlyMortalityHazardPrecomputed(lambda, alpha, hp, pc, hc, extRiskMult, ticksPerYear)
}

// ComputeMonthlyMortalityHazardPrecomputed evaluates Gompertz-Makeham per-tick mortality using pre-solved (lambda, alpha).
func ComputeMonthlyMortalityHazardPrecomputed(
	lambda, alpha, hp float64,
	pc PersonComponent,
	hc *HealthComponent,
	extRiskMult, ticksPerYear float64,
) float64 {
	if ticksPerYear <= 0 {
		return 0
	}
	xEff := EffectiveBioAge(pc.AgeYears, pc, hc)

	mHealth := SmoothHealthMortalityMult(hp)

	mChronic := 1.0
	mAcute := 1.0
	mAllostatic := 1.0
	mOncology := 1.0
	if hc != nil {
		for _, c := range hc.Chronics {
			switch c.Kind {
			case "cardiovascular", "copd", "diabetes_t2", ChronicSickleCell:
				if c.Stage == "managed" {
					mChronic += 0.18
				} else {
					mChronic += 0.55
				}
			}
		}
		mChronic = clampApt(mChronic, 1.0, 2.60)
		if (hc.Acute != nil && hc.Acute.Severity == "severe" && hc.Acute.TreatedTier == "none") ||
			(hc.Injury != nil && hc.Injury.Severity == "severe") {
			mAcute = 2.20
		}
		mAllostatic = AllostaticMortalityMult(hc.AllostaticLoad)
		mOncology = OncologyMonthlyMortalityMult(hc.Oncology)
	}

	if extRiskMult <= 0 {
		extRiskMult = 1.0
	}
	if HasTrait(pc.Traits, "cautious") {
		extRiskMult *= 0.85
	}

	frailty := EffectiveFrailtyZ(pc)
	mu := lambda*extRiskMult + alpha*math.Exp(gompertzBeta*xEff)*mHealth*mChronic*mAcute*mAllostatic*mOncology*frailty
	q := 1.0 - math.Exp(-mu/ticksPerYear)
	return clampApt(q, 0, 1.0)
}

// MonthlyAgingHealthWear returns smooth Strehler-Mildvan physiological health wear scaled by genetic robustness.
func MonthlyAgingHealthWear(effBioAge float64, innate InnateAttributes, cong []string) float64 {
	return SmoothStrehlerMildvanWear(effBioAge, innate, cong)
}

// PickDeathCauseKey resolves the most clinically specific canonical DeathCause* key for a mortality event.
func PickDeathCauseKey(ageYears int, effLifeExp, stress float64, burnout bool, hc *HealthComponent) string {
	if hc != nil {
		if hc.Injury != nil && hc.Injury.Severity == "severe" {
			return DeathCauseInjuryTrauma
		}
		if hc.Acute != nil && hc.Acute.Severity == "severe" {
			if hc.Acute.Kind == "burnout_cardiac_flare" {
				return DeathCauseCardiovascular
			}
			if hc.Acute.Vector == "cmnn" || hc.Acute.Kind == "pneumonia" || hc.Acute.Kind == "malaria_vector" || hc.Acute.Kind == "enteric_infection" {
				return DeathCauseInfectiousDisease
			}
			return DeathCauseHealthFailure
		}
		if _, ok := HasChronic(hc, "cardiovascular"); ok {
			return DeathCauseCardiovascular
		}
		if _, ok := HasChronic(hc, "copd"); ok {
			return DeathCauseRespiratoryNCD
		}
		isElderly := float64(ageYears) >= effLifeExp-6.0
		if !isElderly {
			if HasActiveHabitStage(hc, HabitSubstance, HabitStageDependent) {
				return DeathCauseSubstanceOverdose
			}
			if HasActiveHabitStage(hc, HabitAlcohol, HabitStageDependent) {
				return DeathCauseLiverFailure
			}
		}
	}
	if burnout || stress >= 85 {
		return DeathCauseChronicBurnout
	}
	if float64(ageYears) >= effLifeExp-6.0 {
		return DeathCauseOldAge
	}
	return DeathCauseHealthFailure
}

// ComputeHealthServiceCostLocal converts a 2026 USD clinical/wellness/pet service fee into local minor units
// scaled by national US CPI, Balassa-Samuelson PPP, exchange rate, and patient OOP fraction.
func ComputeHealthServiceCostLocal(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	city *CityComponent,
	cc *CountryComponent,
	baseUSD kernel.Amount,
	oopFrac float64,
) kernel.Amount {
	if baseUSD <= 0 {
		return 0
	}
	if oopFrac <= 0 || math.IsNaN(oopFrac) || math.IsInf(oopFrac, 0) {
		oopFrac = 1.0
	}
	usCPI := usCPIIndexFromState(ws, comps)
	fx := 1.0
	redenom := 1.0
	if cc != nil {
		if ws != nil && ws.Ledger != nil && ws.Ledger.FXRates[cc.Currency] > 0 {
			fx = ws.Ledger.FXRates[cc.Currency]
		}
		if ws != nil && ws.RedenomFactor != nil && ws.RedenomFactor[cc.Currency] > 0 {
			redenom = ws.RedenomFactor[cc.Currency]
		}
	}
	ppp := pppScaleWithRedenom(city, cc, usCPI, fx, redenom)
	return roundNonZeroAmount(float64(baseUSD) * usCPI * fx * ppp * oopFrac)
}
