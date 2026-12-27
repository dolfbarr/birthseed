package modern

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"birthseed/internal/kernel"
)

// Structural caps & economic anti-exploit bounds for v2.23.0 (Wave N: Daily Agency, Wishes, Life Rhythm & Sanctuary Living).
const (
	MaxActiveWhims          = 4
	MaxRollingWishes        = 3
	MaxCustomGoals          = 12
	MaxLifeVows             = 12
	MaxMoodlets             = 8
	MaxActiveRituals        = 12
	MaxPassionProjects      = 12
	MaxCustomTitleRunes     = 80
	MaxInscriptionRunes     = 120
	WeeklyRhythmTotalBlocks = 40
	WeeklyRhythmMaxSlot     = 28

	// Collection resale is capped strictly below acquisition cost & inflation to guarantee zero flip arbitrage.
	CollectionResaleCapBps      int64   = 6500 // 65% of cost basis max
	MaxRoomAppraisalLiftPct     float64 = 0.08 // <= +8% total appraisal lift across all sanctuary rooms (always < renovation outlay)
	MaxHomesteadGroceryOffset   float64 = 0.28 // max 28% household food/living basket offset
	MaxHomesteadMarketShareWage float64 = 0.12 // farmers'-market micro-sales capped <= 12% of city median wage/mo
	MaxMoodletStressRelief      float64 = -4.0 // combined positive moodlets strictly bounded inside afterglow/buffer envelope
	MaxMoodletStressStrain      float64 = 5.0  // combined negative moodlets bounded
)

// 40-block weekly life rhythm slot indices.
const (
	RhythmSlotWorkStudy = 0
	RhythmSlotRestSleep = 1
	RhythmSlotFamilySoc = 2
	RhythmSlotHobbies   = 3
	RhythmSlotFitness   = 4
	RhythmSlotVentures  = 5
)

// Whim & Fear kinds.
const (
	WhimKindWish = "whim"
	WhimKindFear = "fear"
)

// Canonical custom goal metric kinds.
const (
	GoalMetricNetWorthUSD    = "net_worth_usd"
	GoalMetricEducation      = "education"
	GoalMetricHealth         = "health"
	GoalMetricReputation     = "reputation"
	GoalMetricCountriesVisit = "countries_visited"
	GoalMetricBooksRead      = "books_read"
	GoalMetricSavingsUSD     = "savings_usd"
	GoalMetricHobbySkill     = "hobby_skill"
	GoalMetricWhimsFulfilled = "whims_fulfilled"
	GoalMetricVowMonthsSust  = "vow_months"
)

// Canonical Personal Life Vow IDs.
const (
	VowZeroDebt         = "zero_debt"
	VowMinimalist4Items = "minimalist_4_items"
	VowZeroFlight       = "zero_flight_climate"
	VowRadicalGenerous  = "radical_generosity_10pct"
	VowLifelongLearner  = "lifelong_learner"
)

// Canonical Micro-Moodlet kinds.
const (
	MoodletCreativeFlow        = "creative_flow"
	MoodletFreshNest           = "fresh_nest"
	MoodletFirstHarvestJoy     = "first_harvest_joy"
	MoodletHomesick            = "homesick"
	MoodletSleepDeprivedParent = "sleep_deprived_parent"
	MoodletHeartbroken         = "heartbroken"
	MoodletPostConcertEuphoria = "post_concert_euphoria"
	MoodletCabinFever          = "cabin_fever"
	MoodletFirstSnow           = "first_snow"
	MoodletHeatwaveDrain       = "heatwave_drain"
	MoodletMonsoonGloom        = "monsoon_gloom"
	MoodletSpringAllergy       = "spring_allergy"
	MoodletWinterCozy          = "winter_cozy"
	MoodletWhimFulfilled       = "whim_fulfilled"
	MoodletFearConfronted      = "fear_confronted"
	MoodletVowSteadfast        = "vow_steadfast"
	MoodletGoalAchieved        = "goal_achieved"
	MoodletVowGuilt            = "vow_guilt"
	MoodletSanctuaryCalm       = "sanctuary_calm"
	MoodletMagnumOpusPride     = "magnum_opus_pride"
	MoodletYouthPocketJoy      = "youth_pocket_joy"
)

// Canonical Magnum Opus Passion Project kinds.
const (
	PassionWoodenSailboat  = "wooden_sailboat"
	PassionFamilyCookbook  = "family_cookbook"
	PassionHandbuiltViolin = "handbuilt_violin"
	PassionStoneCottage    = "stone_cottage"
	PassionBackyardObserv  = "backyard_observatory" //nolint:gosec // canonical passion project ID, not a credential
)

// Canonical Home Sanctuary Room upgrade kinds & DecorStyle values.
const (
	RoomHomeLibrary       = "home_library"
	RoomSoundproofStudio  = "soundproof_studio"
	RoomSunroomGreenhouse = "sunroom_greenhouse"
	RoomChefsKitchen      = "chefs_kitchen"
	RoomMakerWorkshop     = "maker_workshop"
	RoomHomeSaunaGym      = "home_sauna_gym"
	RoomGuestSuite        = "guest_suite"

	DecorMinimalist = "minimalist"
	DecorWarmRustic = "warm_rustic"
	DecorHeritage   = "heritage"
	DecorBohemian   = "bohemian"
)

// Canonical Homesteading / Smallholding kinds.
const (
	HomesteadPermaculture = "permaculture_garden"
	HomesteadVineyard     = "artisanal_vineyard"
	HomesteadOrchard      = "heritage_orchard"
	HomesteadApiary       = "apiary"
	HomesteadAnimalRescue = "animal_rescue_sanctuary"
)

// ActiveWhim stores one rolling short/medium-term character wish or active fear on PersonComponent (v2.23.0 O1).
type ActiveWhim struct {
	ID            string          `json:"id"`
	Kind          string          `json:"kind"` // "whim" | "fear"
	TemplateID    string          `json:"template_id"`
	TargetID      kernel.EntityID `json:"target_id,omitempty"`
	CreatedTick   kernel.Tick     `json:"created_tick"`
	ExpiresTick   kernel.Tick     `json:"expires_tick"`
	BaselineValue int64           `json:"baseline_value,omitempty"`
	Confronted    bool            `json:"confronted,omitempty"`
	Fulfilled     bool            `json:"fulfilled,omitempty"`
}

// CustomGoal stores a self-authored player goal with target metric and optional deadline (v2.23.0 O1).
type CustomGoal struct {
	ID           string      `json:"id"`
	Title        string      `json:"title,omitempty"`
	MetricKind   string      `json:"metric_kind"`
	TargetValue  int64       `json:"target_value"`
	CreatedTick  kernel.Tick `json:"created_tick"`
	DeadlineTick kernel.Tick `json:"deadline_tick,omitempty"`
	Completed    bool        `json:"completed,omitempty"`
	CompletedAt  kernel.Tick `json:"completed_at,omitempty"`
}

// ActiveVow stores one opt-in Personal Life Vow checked deterministically each tick (v2.23.0 O1).
type ActiveVow struct {
	ID                string      `json:"id"`
	StartedTick       kernel.Tick `json:"started_tick"`
	SustainedMonths   int         `json:"sustained_months,omitempty"`
	Breached          bool        `json:"breached,omitempty"`
	BreachCount       int         `json:"breach_count,omitempty"`
	PendingCrossroads bool        `json:"pending_crossroads,omitempty"`
	AmendsCount       int         `json:"amends_count,omitempty"`
}

// Moodlet stores one short-lived (1-6m) emotional weather chip on PersonComponent (v2.23.0 O2).
type Moodlet struct {
	ID          string      `json:"id"`
	Kind        string      `json:"kind"`
	Valence     int8        `json:"valence"` // +1 positive, -1 negative
	StressNudge float64     `json:"stress_nudge"`
	HealthNudge float64     `json:"health_nudge,omitempty"`
	CreatedTick kernel.Tick `json:"created_tick"`
	ExpiresTick kernel.Tick `json:"expires_tick"`
}

// RitualDef defines one pack-loaded signature personal ritual from packs/modern-2026/rituals.yaml (v2.23.0 O2).
type RitualDef struct {
	ID             string        `yaml:"id" json:"id"`
	NameKey        string        `yaml:"name_key" json:"name_key"`
	DescKey        string        `yaml:"desc_key" json:"desc_key"`
	MemoirKey      string        `yaml:"memoir_key" json:"memoir_key"`
	BandwidthCost  int           `yaml:"bandwidth_cost" json:"bandwidth_cost"`
	MonthlyCostUSD kernel.Amount `yaml:"monthly_cost_usd" json:"monthly_cost_usd"`
	StressAtten    float64       `yaml:"stress_atten" json:"stress_atten"`
	HealthDelta    float64       `yaml:"health_delta,omitempty" json:"health_delta,omitempty"`
	SocialDelta    float64       `yaml:"social_delta,omitempty" json:"social_delta,omitempty"`
	SpawnsContact  bool          `yaml:"spawns_contact,omitempty" json:"spawns_contact,omitempty"`
	EnrichesMemoir bool          `yaml:"enriches_memoir,omitempty" json:"enriches_memoir,omitempty"`
	MinAge         int           `yaml:"min_age,omitempty" json:"min_age,omitempty"`
}

// PassionProject tracks a multi-year non-commercial Magnum Opus build & its inheritable Crafted Artifact (v2.23.0 O3).
type PassionProject struct {
	ID             string          `json:"id"`
	Kind           string          `json:"kind"`
	Title          string          `json:"title,omitempty"`
	Inscription    string          `json:"inscription,omitempty"`
	CoBuilderID    kernel.EntityID `json:"co_builder_id,omitempty"`
	ProgressMonths int             `json:"progress_months"`
	TargetMonths   int             `json:"target_months"`
	BandwidthCost  int             `json:"bandwidth_cost"`
	TotalSpentUSD  kernel.Amount   `json:"total_spent_usd"`
	StartedTick    kernel.Tick     `json:"started_tick"`
	Completed      bool            `json:"completed,omitempty"`
	CompletedTick  kernel.Tick     `json:"completed_tick,omitempty"`
	ArtifactTitle  string          `json:"artifact_title,omitempty"`
	InheritedGen   int             `json:"inherited_gen,omitempty"`
}

// RoomUpgrade records one renovated sanctuary room on an owned PropertyComponent (v2.23.0 O3).
type RoomUpgrade struct {
	Kind          string        `json:"kind"`
	CompletedTick kernel.Tick   `json:"completed_tick"`
	CostUSD       kernel.Amount `json:"cost_usd"`
}

// CollectionPieceDef defines one piece inside a themed 5-piece collection from packs/modern-2026/collections.yaml.
type CollectionPieceDef struct {
	ID           string        `yaml:"id" json:"id"`
	NameKey      string        `yaml:"name_key" json:"name_key"`
	Source       string        `yaml:"source" json:"source"` // "flea_market" | "travel" | "auction" | "npc_gift"
	RegionHint   string        `yaml:"region_hint,omitempty" json:"region_hint,omitempty"`
	BasePriceUSD kernel.Amount `yaml:"base_price_usd" json:"base_price_usd"`
}

// CollectionDef defines one themed 5-piece collection set from packs/modern-2026/collections.yaml (v2.23.0 O3).
type CollectionDef struct {
	ID      string               `yaml:"id" json:"id"`
	NameKey string               `yaml:"name_key" json:"name_key"`
	DescKey string               `yaml:"desc_key" json:"desc_key"`
	Tier    string               `yaml:"tier" json:"tier"` // "affordable" | "mid" | "luxury"
	Pieces  []CollectionPieceDef `yaml:"pieces" json:"pieces"`
}

// OwnedCollectionPiece tracks one acquired collectible piece on PersonComponent (v2.23.0 O3).
type OwnedCollectionPiece struct {
	CollectionID string        `json:"collection_id"`
	PieceID      string        `json:"piece_id"`
	AcquiredTick kernel.Tick   `json:"acquired_tick"`
	CostBasisUSD kernel.Amount `json:"cost_basis_usd"`
	Source       string        `json:"source,omitempty"`
	InheritedGen int           `json:"inherited_gen,omitempty"`
}

// HomesteadState tracks an active rural/suburban smallholding or animal sanctuary on PersonComponent (v2.23.0 O3).
type HomesteadState struct {
	Kind                 string          `json:"kind"`
	PropertyID           kernel.EntityID `json:"property_id"`
	StartedTick          kernel.Tick     `json:"started_tick"`
	TendedThisSeason     bool            `json:"tended_this_season,omitempty"`
	LastSeasonTended     string          `json:"last_season_tended,omitempty"`
	MaturityMonths       int             `json:"maturity_months,omitempty"`
	SoilHealth           float64         `json:"soil_health,omitempty"` // 0..100
	TotalHarvests        int             `json:"total_harvests,omitempty"`
	LastHarvestTick      kernel.Tick     `json:"last_harvest_tick,omitempty"`
	LastMarketRevenueUSD kernel.Amount   `json:"last_market_revenue_usd,omitempty"`
	LifetimeMarketRevUSD kernel.Amount   `json:"lifetime_market_rev_usd,omitempty"`
}

// DwellingMeta stores ownership/maintenance metadata for alternative & nomadic dwellings (v2.23.0 O3).
type DwellingMeta struct {
	Name            string          `json:"name,omitempty"`
	AcquiredTick    kernel.Tick     `json:"acquired_tick,omitempty"`
	PurchaseCostUSD kernel.Amount   `json:"purchase_cost_usd,omitempty"`
	Condition       float64         `json:"condition,omitempty"` // 0..100
	MooringCityID   kernel.EntityID `json:"mooring_city_id,omitempty"`
	SolarOffGrid    bool            `json:"solar_off_grid,omitempty"`
	SharedMealPool  bool            `json:"shared_meal_pool,omitempty"`
}

// WhimTemplate describes a deterministic character-voiced wish or fear template.
type WhimTemplate struct {
	ID            string
	Kind          string // "whim" | "fear"
	MinAge        int
	MaxAge        int
	DurationMinMo int
	DurationMaxMo int
	NeedsContact  bool
	NeedsEmployed bool
	NeedsHobby    bool
	MoodletOnDone string
}

var canonicalWhimTemplates = []WhimTemplate{
	{ID: "cook_for_parent", Kind: WhimKindWish, MinAge: 14, MaxAge: 75, DurationMinMo: 3, DurationMaxMo: 9, NeedsContact: true, MoodletOnDone: MoodletWhimFulfilled},
	{ID: "learn_a_song", Kind: WhimKindWish, MinAge: 12, MaxAge: 95, DurationMinMo: 3, DurationMaxMo: 12, MoodletOnDone: MoodletCreativeFlow},
	{ID: "apologize_to_rival", Kind: WhimKindWish, MinAge: 16, MaxAge: 85, DurationMinMo: 4, DurationMaxMo: 10, NeedsContact: true, MoodletOnDone: MoodletWhimFulfilled},
	{ID: "stargaze_night", Kind: WhimKindWish, MinAge: 12, MaxAge: 95, DurationMinMo: 3, DurationMaxMo: 6, MoodletOnDone: MoodletSanctuaryCalm},
	{ID: "bake_sourdough", Kind: WhimKindWish, MinAge: 15, MaxAge: 95, DurationMinMo: 3, DurationMaxMo: 8, MoodletOnDone: MoodletFreshNest},
	{ID: "handwrite_letter", Kind: WhimKindWish, MinAge: 14, MaxAge: 95, DurationMinMo: 3, DurationMaxMo: 9, MoodletOnDone: MoodletWhimFulfilled},
	{ID: "visit_botanical_garden", Kind: WhimKindWish, MinAge: 12, MaxAge: 95, DurationMinMo: 3, DurationMaxMo: 9, MoodletOnDone: MoodletSanctuaryCalm},
	{ID: "read_classic_novel", Kind: WhimKindWish, MinAge: 12, MaxAge: 95, DurationMinMo: 4, DurationMaxMo: 12, MoodletOnDone: MoodletCreativeFlow},
	{ID: "host_sunday_table", Kind: WhimKindWish, MinAge: 18, MaxAge: 90, DurationMinMo: 3, DurationMaxMo: 9, NeedsContact: true, MoodletOnDone: MoodletWhimFulfilled},
	{ID: "explore_neighbor_town", Kind: WhimKindWish, MinAge: 16, MaxAge: 85, DurationMinMo: 4, DurationMaxMo: 12, MoodletOnDone: MoodletPostConcertEuphoria},
	// Fears (confrontable via CmdConfrontFear)
	{ID: "fear_stagnant_career", Kind: WhimKindFear, MinAge: 22, MaxAge: 62, DurationMinMo: 6, DurationMaxMo: 12, NeedsEmployed: true, MoodletOnDone: MoodletFearConfronted},
	{ID: "fear_outliving_friends", Kind: WhimKindFear, MinAge: 52, MaxAge: 110, DurationMinMo: 6, DurationMaxMo: 12, MoodletOnDone: MoodletFearConfronted},
	{ID: "fear_unfulfilled_craft", Kind: WhimKindFear, MinAge: 18, MaxAge: 85, DurationMinMo: 6, DurationMaxMo: 12, MoodletOnDone: MoodletFearConfronted},
	{ID: "fear_losing_roots", Kind: WhimKindFear, MinAge: 18, MaxAge: 85, DurationMinMo: 6, DurationMaxMo: 12, MoodletOnDone: MoodletFearConfronted},
	{ID: "fear_financial_cliff", Kind: WhimKindFear, MinAge: 20, MaxAge: 75, DurationMinMo: 6, DurationMaxMo: 12, MoodletOnDone: MoodletFearConfronted},
}

// FearRealizationInput captures live actor state used to evaluate whether active unconfronted Fears
// are currently being realized (v4.0.0 Tier 1: Fear realization stress penalties).
type FearRealizationInput struct {
	Employed              bool
	CareerTenureMonths    int
	UnemployedMonths      int
	SocialIsolationMonths int
	HasLivingContacts     bool
	HasActiveCraftOrHobby bool
	AbroadMonths          int
	HasHeritageRitual     bool
	UpkeepShortfall       bool
	LiquidRunwayMonths    float64
}

// EvaluateFearRealizationStress returns bounded ambient stress (>0) when an active unconfronted Fear
// in whims is currently realized by the actor's life state (capped <= 5.0).
func EvaluateFearRealizationStress(whims []ActiveWhim, tick kernel.Tick, in FearRealizationInput) float64 {
	var pen float64
	for _, w := range whims {
		if w.Kind != WhimKindFear || w.Confronted || w.Fulfilled {
			continue
		}
		if w.ExpiresTick > 0 && tick > w.ExpiresTick {
			continue
		}
		switch w.TemplateID {
		case "fear_stagnant_career":
			if (!in.Employed && in.UnemployedMonths >= 6) || (in.Employed && in.CareerTenureMonths >= 36) {
				pen += 2.5
			}
		case "fear_outliving_friends":
			if in.SocialIsolationMonths >= 6 || !in.HasLivingContacts {
				pen += 3.0
			}
		case "fear_unfulfilled_craft":
			if !in.HasActiveCraftOrHobby {
				pen += 2.0
			}
		case "fear_losing_roots":
			if in.AbroadMonths >= 24 && !in.HasHeritageRitual {
				pen += 2.0
			}
		case "fear_financial_cliff":
			if in.UpkeepShortfall || in.LiquidRunwayMonths < 2.0 {
				pen += 3.5
			}
		}
	}
	return clampApt(pen, 0, 5.0)
}

// AllWhimTemplates returns the sorted canonical list of whim & fear templates.
func AllWhimTemplates() []WhimTemplate {
	return slices.Clone(canonicalWhimTemplates)
}

// LookupWhimTemplate finds a template by ID.
func LookupWhimTemplate(id string) (WhimTemplate, bool) {
	for _, t := range canonicalWhimTemplates {
		if t.ID == id {
			return t, true
		}
	}
	return WhimTemplate{}, false
}

// AllLifeVowIDs returns all canonical Personal Life Vow identifiers in deterministic order.
func AllLifeVowIDs() []string {
	return []string{
		VowZeroDebt,
		VowMinimalist4Items,
		VowZeroFlight,
		VowRadicalGenerous,
		VowLifelongLearner,
	}
}

// IsValidLifeVow reports whether vowID is a canonical Life Vow.
func IsValidLifeVow(vowID string) bool {
	return slices.Contains(AllLifeVowIDs(), vowID)
}

// VowMemoirTitleKey returns the unique localized Memoir honorific/title key earned by sustaining vowID >= 24 months.
func VowMemoirTitleKey(vowID string) string {
	switch vowID {
	case VowZeroDebt:
		return "modern.v2230.vow_title.zero_debt"
	case VowMinimalist4Items:
		return "modern.v2230.vow_title.minimalist_4_items"
	case VowZeroFlight:
		return "modern.v2230.vow_title.zero_flight_climate"
	case VowRadicalGenerous:
		return "modern.v2230.vow_title.radical_generosity_10pct"
	case VowLifelongLearner:
		return "modern.v2230.vow_title.lifelong_learner"
	default:
		return ""
	}
}

// AllGoalMetricKinds returns all valid Custom Goal metric kinds.
func AllGoalMetricKinds() []string {
	return []string{
		GoalMetricNetWorthUSD,
		GoalMetricEducation,
		GoalMetricHealth,
		GoalMetricReputation,
		GoalMetricCountriesVisit,
		GoalMetricBooksRead,
		GoalMetricSavingsUSD,
		GoalMetricHobbySkill,
		GoalMetricWhimsFulfilled,
		GoalMetricVowMonthsSust,
	}
}

// IsValidGoalMetricKind reports whether kind is supported by CmdAddCustomGoal.
func IsValidGoalMetricKind(kind string) bool {
	return slices.Contains(AllGoalMetricKinds(), kind)
}

// SanitizeFreeText trims whitespace, strips control chars, collapses spaces, and truncates cleanly by UTF-8 runes.
func SanitizeFreeText(raw string, maxRunes int) string {
	cleaned := strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, raw)
	cleaned = strings.Join(strings.Fields(cleaned), " ")
	if maxRunes <= 0 || utf8.RuneCountInString(cleaned) <= maxRunes {
		return cleaned
	}
	var b strings.Builder
	count := 0
	for _, r := range cleaned {
		if count >= maxRunes {
			break
		}
		b.WriteRune(r)
		count++
	}
	return strings.TrimSpace(b.String())
}

// RollWhimsAndFear deterministically refreshes rolling character-voiced wishes (2-3) and 1 active fear
// using kernel.SplitRNG derived from traits, v2.22 typology, contacts, and age.
func RollWhimsAndFear(
	existing []ActiveWhim,
	ageYears int,
	employed bool,
	hasContacts bool,
	contactID kernel.EntityID,
	typology [4]int8,
	worldSeed uint64,
	cityID kernel.EntityID,
	tick kernel.Tick,
) []ActiveWhim {
	if ageYears < 12 {
		return nil
	}
	kept := make([]ActiveWhim, 0, MaxActiveWhims)
	seenTpl := make(map[string]bool, MaxActiveWhims)
	wishCount := 0
	hasFear := false
	for _, w := range existing {
		if w.Fulfilled || w.Confronted {
			continue
		}
		if w.ExpiresTick > 0 && tick >= w.ExpiresTick {
			continue
		}
		kept = append(kept, w)
		seenTpl[w.TemplateID] = true
		if w.Kind == WhimKindFear {
			hasFear = true
		} else {
			wishCount++
		}
	}

	rng := kernel.SplitRNG(worldSeed, "v2230:whims", cityID, tick)

	// Target 2-3 wishes depending on Horizon/Venture typology curiosity.
	targetWishes := 2
	if int(typology[1]) >= 15 || int(typology[3]) >= 15 {
		targetWishes = 3
	}
	if targetWishes > MaxRollingWishes {
		targetWishes = MaxRollingWishes
	}

	// Fill wishes up to targetWishes (respecting MaxActiveWhims cap).
	if wishCount < targetWishes && len(kept) < MaxActiveWhims {
		var cands []WhimTemplate
		for _, tpl := range canonicalWhimTemplates {
			if tpl.Kind != WhimKindWish || seenTpl[tpl.ID] {
				continue
			}
			if ageYears < tpl.MinAge || ageYears > tpl.MaxAge {
				continue
			}
			if tpl.NeedsContact && !hasContacts {
				continue
			}
			cands = append(cands, tpl)
		}
		for wishCount < targetWishes && len(cands) > 0 && len(kept) < MaxActiveWhims {
			idx := rng.IntN(len(cands))
			tpl := cands[idx]
			cands = append(cands[:idx], cands[idx+1:]...)
			durSpan := max(1, tpl.DurationMaxMo-tpl.DurationMinMo+1)
			dur := tpl.DurationMinMo + rng.IntN(durSpan)
			var tgt kernel.EntityID
			if tpl.NeedsContact {
				tgt = contactID
			}
			kept = append(kept, ActiveWhim{
				ID:          tpl.ID + ":" + formatTickSuffix(tick),
				Kind:        WhimKindWish,
				TemplateID:  tpl.ID,
				TargetID:    tgt,
				CreatedTick: tick,
				ExpiresTick: tick + kernel.Tick(dur),
			})
			seenTpl[tpl.ID] = true
			wishCount++
		}
	}

	// Ensure at most 1 active Fear for age >= 18 when slot permits.
	if !hasFear && ageYears >= 18 && len(kept) < MaxActiveWhims {
		var fearCands []WhimTemplate
		for _, tpl := range canonicalWhimTemplates {
			if tpl.Kind != WhimKindFear || seenTpl[tpl.ID] {
				continue
			}
			if ageYears < tpl.MinAge || ageYears > tpl.MaxAge {
				continue
			}
			if tpl.NeedsEmployed && !employed {
				continue
			}
			fearCands = append(fearCands, tpl)
		}
		if len(fearCands) > 0 {
			// Bias fear choice slightly by typology (e.g., Ambition -> stagnant career, Rooted -> losing roots).
			pickIdx := rng.IntN(len(fearCands))
			for i, fc := range fearCands {
				if fc.ID == "fear_stagnant_career" && typology[2] > 30 && rng.Float64() < 0.5 {
					pickIdx = i
					break
				}
				if fc.ID == "fear_losing_roots" && typology[0] < -25 && rng.Float64() < 0.5 {
					pickIdx = i
					break
				}
			}
			tpl := fearCands[pickIdx]
			durSpan := max(1, tpl.DurationMaxMo-tpl.DurationMinMo+1)
			dur := tpl.DurationMinMo + rng.IntN(durSpan)
			kept = append(kept, ActiveWhim{
				ID:          tpl.ID + ":" + formatTickSuffix(tick),
				Kind:        WhimKindFear,
				TemplateID:  tpl.ID,
				CreatedTick: tick,
				ExpiresTick: tick + kernel.Tick(dur),
			})
		}
	}

	slices.SortFunc(kept, func(a, b ActiveWhim) int {
		return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.CreatedTick, b.CreatedTick), cmp.Compare(a.ID, b.ID))
	})
	if len(kept) > MaxActiveWhims {
		kept = kept[:MaxActiveWhims]
	}
	return kept
}

func formatTickSuffix(t kernel.Tick) string {
	return strconv.FormatInt(int64(t), 10)
}

// --- O2: 40-Block Weekly Life-Rhythm Sliders ---

// ValidateRoutineAlloc enforces that all 6 weekly rhythm slots sum to exactly 40 blocks with each slot <= 28.
func ValidateRoutineAlloc(alloc [6]uint8) bool {
	sum := 0
	for _, b := range alloc {
		if b > WeeklyRhythmMaxSlot {
			return false
		}
		sum += int(b)
	}
	return sum == WeeklyRhythmTotalBlocks
}

// FocusModeToRoutineAlloc maps a legacy kernel.FocusMode onto its canonical 1-click 40-block preset template.
func FocusModeToRoutineAlloc(focus kernel.FocusMode) [6]uint8 {
	switch focus {
	case kernel.FocusGrindCareer:
		return [6]uint8{18, 6, 4, 3, 4, 5}
	case kernel.FocusUpskill:
		return [6]uint8{16, 8, 4, 6, 4, 2}
	case kernel.FocusNetwork:
		return [6]uint8{10, 8, 12, 4, 4, 2}
	case kernel.FocusScoutDeals:
		return [6]uint8{10, 7, 5, 3, 3, 12}
	default: // FocusRecover
		return [6]uint8{6, 14, 7, 6, 6, 1}
	}
}

// RoutineAllocBandwidth computes the monthly Focus-slot bandwidth cost (5..26 BW) when RoutineAlloc != nil.
// Mirrors legacy FocusMode bandwidth bounds [5..25] so neither exploits nor overflows occur.
func RoutineAllocBandwidth(alloc *[6]uint8) int {
	if alloc == nil || !ValidateRoutineAlloc(*alloc) {
		return 0
	}
	work := int(alloc[RhythmSlotWorkStudy])
	vent := int(alloc[RhythmSlotVentures])
	rest := int(alloc[RhythmSlotRestSleep])
	bw := 10 + (work+vent)/2 - rest/2
	if bw < 5 {
		bw = 5
	}
	if bw > 26 {
		bw = 26
	}
	return bw
}

// RoutineAllocStressAmbient computes the monthly ambient stress offset in [0.0, 11.0] when RoutineAlloc != nil.
func RoutineAllocStressAmbient(alloc *[6]uint8) float64 {
	if alloc == nil || !ValidateRoutineAlloc(*alloc) {
		return 0
	}
	work := float64(alloc[RhythmSlotWorkStudy])
	vent := float64(alloc[RhythmSlotVentures])
	rest := float64(alloc[RhythmSlotRestSleep])
	fit := float64(alloc[RhythmSlotFitness])
	// High work+ventures raises ambient strain up to ~11 (matching FocusGrindCareer=10); high rest+fitness keeps it near 0.
	raw := 0.55*(work+vent) - 0.50*rest - 0.25*fit
	return clampApt(raw, 0.0, 11.0)
}

// RoutineAllocHealthDelta computes gentle monthly health recovery/wear nudge from Rest + Fitness blocks.
func RoutineAllocHealthDelta(alloc *[6]uint8) float64 {
	if alloc == nil || !ValidateRoutineAlloc(*alloc) {
		return 0
	}
	rest := float64(alloc[RhythmSlotRestSleep])
	fit := float64(alloc[RhythmSlotFitness])
	if rest <= 4 {
		return -0.35
	}
	return clampApt(0.03*(fit-3.0)+0.02*(rest-7.0), -0.30, 0.45)
}

// RoutineAllocIsRecoveryMode reports whether a custom RoutineAlloc allocates enough rest (>= 12 blocks) to trigger active stress recovery.
func RoutineAllocIsRecoveryMode(alloc *[6]uint8) bool {
	return alloc != nil && ValidateRoutineAlloc(*alloc) && alloc[RhythmSlotRestSleep] >= 12
}

// --- O2: Micro-Moodlets & Seasonal Weather Atmosphere ---

// UpsertMoodlet inserts or refreshes a moodlet by Kind, pruning expired entries and capping at MaxMoodlets (8).
func UpsertMoodlet(moodlets []Moodlet, m Moodlet, now kernel.Tick) []Moodlet {
	kept := make([]Moodlet, 0, len(moodlets)+1)
	for _, ex := range moodlets {
		if ex.ExpiresTick > 0 && now >= ex.ExpiresTick {
			continue
		}
		if ex.Kind == m.Kind {
			continue
		}
		kept = append(kept, ex)
	}
	if m.Kind != "" && (m.ExpiresTick == 0 || m.ExpiresTick > now) {
		m.StressNudge = clampApt(m.StressNudge, -2.5, 3.0)
		m.HealthNudge = clampApt(m.HealthNudge, -0.3, 0.3)
		if m.ID == "" {
			m.ID = m.Kind + ":" + formatTickSuffix(now)
		}
		kept = append(kept, m)
	}
	slices.SortFunc(kept, func(a, b Moodlet) int {
		return cmp.Or(cmp.Compare(b.CreatedTick, a.CreatedTick), cmp.Compare(a.Kind, b.Kind))
	})
	if len(kept) > MaxMoodlets {
		kept = kept[:MaxMoodlets]
	}
	return kept
}

// PruneAndSumMoodlets removes expired moodlets and returns strictly bounded (stressNudge, healthNudge) totals.
// Positive stress relief is clamped to [MaxMoodletStressRelief, 0] and routed through the passive stress buffer envelope.
func PruneAndSumMoodlets(moodlets []Moodlet, now kernel.Tick) ([]Moodlet, float64, float64) {
	kept := make([]Moodlet, 0, len(moodlets))
	var stressSum, healthSum float64
	for _, m := range moodlets {
		if m.ExpiresTick > 0 && now >= m.ExpiresTick {
			continue
		}
		kept = append(kept, m)
		stressSum += m.StressNudge
		healthSum += m.HealthNudge
	}
	slices.SortFunc(kept, func(a, b Moodlet) int {
		return cmp.Or(cmp.Compare(b.CreatedTick, a.CreatedTick), cmp.Compare(a.Kind, b.Kind))
	})
	return kept, clampApt(stressSum, MaxMoodletStressRelief, MaxMoodletStressStrain), clampApt(healthSum, -0.5, 0.5)
}

// SeasonalWeatherAtmosphere captures hemisphere/latitude seasonal utility costs and emotional weather chips.
type SeasonalWeatherAtmosphere struct {
	SeasonKey       string // "winter" | "spring" | "summer" | "autumn"
	ClimateTag      string // "cold" | "temperate" | "warm" | "tropical"
	UtilitySpikeBps int64  // 0..1800 (+0%..+18% seasonal heating/AC cost multiplier)
	MoodletKind     string // optional emotional weather chip triggered this month
	MoodletValence  int8
	MoodletStress   float64
	MoodletDuration int
}

// ComputeSeasonalWeatherAtmosphere derives deterministic hemisphere/latitude seasonal weather effects from
// CityComponent.Latitude, Clock month (tick%12), and active hazards.
func ComputeSeasonalWeatherAtmosphere(latitude float64, month0 int, activeDisaster string, seed uint64, cityID kernel.EntityID, tick kernel.Tick) SeasonalWeatherAtmosphere {
	m := ((month0 % 12) + 12) % 12
	absLat := math.Abs(latitude)
	rng := kernel.SplitRNG(seed, "v2230:weather", cityID, tick)

	var out SeasonalWeatherAtmosphere
	if absLat < 15.0 {
		out.ClimateTag = "tropical"
		if m >= 4 && m <= 9 {
			out.SeasonKey = "summer"
			out.UtilitySpikeBps = 700 // tropical humidity / cooling
			if rng.Float64() < 0.22 {
				out.MoodletKind = MoodletMonsoonGloom
				out.MoodletValence = -1
				out.MoodletStress = 1.0
				out.MoodletDuration = 2
			}
		} else {
			out.SeasonKey = "spring"
			out.UtilitySpikeBps = 300
		}
		return out
	}

	effMonth := m
	if latitude < 0 {
		effMonth = (m + 6) % 12
	}
	switch {
	case effMonth == 11 || effMonth <= 1:
		out.SeasonKey = "winter"
	case effMonth >= 2 && effMonth <= 4:
		out.SeasonKey = "spring"
	case effMonth >= 5 && effMonth <= 7:
		out.SeasonKey = "summer"
	default:
		out.SeasonKey = "autumn"
	}
	switch {
	case absLat >= 55:
		out.ClimateTag = "cold"
	case absLat <= 28:
		out.ClimateTag = "warm"
	default:
		out.ClimateTag = "temperate"
	}

	switch out.SeasonKey {
	case "winter":
		if absLat >= 45 {
			out.UtilitySpikeBps = 1400
			if absLat >= 55 {
				out.UtilitySpikeBps = 1800
			}
			if effMonth == 11 && rng.Float64() < 0.45 {
				out.MoodletKind = MoodletFirstSnow
				out.MoodletValence = 1
				out.MoodletStress = -1.0
				out.MoodletDuration = 2
			} else if effMonth == 1 && rng.Float64() < 0.25 {
				out.MoodletKind = MoodletCabinFever
				out.MoodletValence = -1
				out.MoodletStress = 1.2
				out.MoodletDuration = 2
			}
		} else {
			out.UtilitySpikeBps = 500
		}
	case "summer":
		if absLat <= 40 || activeDisaster == "drought_heatwave" {
			out.UtilitySpikeBps = 1200
			if activeDisaster == "drought_heatwave" {
				out.UtilitySpikeBps = 1800
			}
			if rng.Float64() < 0.25 || activeDisaster == "drought_heatwave" {
				out.MoodletKind = MoodletHeatwaveDrain
				out.MoodletValence = -1
				out.MoodletStress = 1.2
				out.MoodletDuration = 2
			}
		}
	case "spring":
		if rng.Float64() < 0.18 {
			out.MoodletKind = MoodletSpringAllergy
			out.MoodletValence = -1
			out.MoodletStress = 0.8
			out.MoodletDuration = 2
		}
	}
	return out
}

// ComputeRitualsBandwidth computes total soft-capped BW for active personal rituals (1-2 BW each, gentle +1 soft-cap above 2).
func ComputeRitualsBandwidth(activeIDs []string, defs map[string]RitualDef) int {
	if len(activeIDs) == 0 {
		return 0
	}
	total := 0
	for i, id := range activeIDs {
		bw := 1
		if def, ok := defs[id]; ok && def.BandwidthCost > 0 {
			bw = def.BandwidthCost
		}
		if i >= 2 {
			bw++ // organic soft-cap friction for stacking > 2 rituals
		}
		total += bw
	}
	return total
}

// --- O3: Passion Projects ("Magnum Opus"), Sanctuary Rooms & Decor, Collections, Homesteading & Alternative Dwellings ---

// PassionProjectSpec defines baseline parameters for a Magnum Opus project kind.
type PassionProjectSpec struct {
	Kind               string
	TargetMonths       int
	BandwidthCost      int
	MonthlyMaterialUSD kernel.Amount
	UpfrontMaterialUSD kernel.Amount
}

var passionProjectSpecs = []PassionProjectSpec{
	{Kind: PassionWoodenSailboat, TargetMonths: 36, BandwidthCost: 5, MonthlyMaterialUSD: 45_000, UpfrontMaterialUSD: 250_000},
	{Kind: PassionFamilyCookbook, TargetMonths: 18, BandwidthCost: 2, MonthlyMaterialUSD: 8_000, UpfrontMaterialUSD: 30_000},
	{Kind: PassionHandbuiltViolin, TargetMonths: 24, BandwidthCost: 4, MonthlyMaterialUSD: 25_000, UpfrontMaterialUSD: 120_000},
	{Kind: PassionStoneCottage, TargetMonths: 48, BandwidthCost: 6, MonthlyMaterialUSD: 70_000, UpfrontMaterialUSD: 450_000},
	{Kind: PassionBackyardObserv, TargetMonths: 30, BandwidthCost: 4, MonthlyMaterialUSD: 40_000, UpfrontMaterialUSD: 220_000},
}

// AllPassionProjectSpecs returns all canonical Magnum Opus specs.
func AllPassionProjectSpecs() []PassionProjectSpec {
	return slices.Clone(passionProjectSpecs)
}

// LookupPassionProjectSpec finds spec metadata for kind.
func LookupPassionProjectSpec(kind string) (PassionProjectSpec, bool) {
	for _, s := range passionProjectSpecs {
		if s.Kind == kind {
			return s, true
		}
	}
	return PassionProjectSpec{}, false
}

// RoomUpgradeSpec defines cost, appraisal lift (always < cost to prevent arbitrage), and perks per sanctuary room.
type RoomUpgradeSpec struct {
	Kind             string
	CostUSD          kernel.Amount
	AppraisalLiftPct float64 // modest 1.2%..2.2%, total capped at MaxRoomAppraisalLiftPct (8%)
	StressAtten      float64 // strictly routed through PassiveStressBuffer (capped)
	MinAreaSqm       float64
	PerkTag          string // "study" | "creative" | "health" | "hosting" | "craft" | "fitness" | "social"
}

var roomUpgradeSpecs = []RoomUpgradeSpec{
	{Kind: RoomHomeLibrary, CostUSD: 1_200_000, AppraisalLiftPct: 0.015, StressAtten: 0.02, MinAreaSqm: 45, PerkTag: "study"},
	{Kind: RoomSoundproofStudio, CostUSD: 1_800_000, AppraisalLiftPct: 0.015, StressAtten: 0.02, MinAreaSqm: 50, PerkTag: "creative"},
	{Kind: RoomSunroomGreenhouse, CostUSD: 2_200_000, AppraisalLiftPct: 0.020, StressAtten: 0.025, MinAreaSqm: 75, PerkTag: "health"},
	{Kind: RoomChefsKitchen, CostUSD: 2_800_000, AppraisalLiftPct: 0.022, StressAtten: 0.015, MinAreaSqm: 60, PerkTag: "hosting"},
	{Kind: RoomMakerWorkshop, CostUSD: 1_600_000, AppraisalLiftPct: 0.014, StressAtten: 0.02, MinAreaSqm: 65, PerkTag: "craft"},
	{Kind: RoomHomeSaunaGym, CostUSD: 2_400_000, AppraisalLiftPct: 0.018, StressAtten: 0.025, MinAreaSqm: 85, PerkTag: "fitness"},
	{Kind: RoomGuestSuite, CostUSD: 2_600_000, AppraisalLiftPct: 0.020, StressAtten: 0.015, MinAreaSqm: 100, PerkTag: "social"},
}

// AllRoomUpgradeSpecs returns all canonical home sanctuary room upgrade definitions.
func AllRoomUpgradeSpecs() []RoomUpgradeSpec {
	return slices.Clone(roomUpgradeSpecs)
}

// LookupRoomUpgradeSpec resolves room upgrade metadata by kind.
func LookupRoomUpgradeSpec(kind string) (RoomUpgradeSpec, bool) {
	for _, s := range roomUpgradeSpecs {
		if s.Kind == kind {
			return s, true
		}
	}
	return RoomUpgradeSpec{}, false
}

// AllDecorStyles returns all canonical property interior decor styles.
func AllDecorStyles() []string {
	return []string{DecorMinimalist, DecorWarmRustic, DecorHeritage, DecorBohemian}
}

// IsValidDecorStyle reports whether style is a canonical PropertyComponent.DecorStyle.
func IsValidDecorStyle(style string) bool {
	return slices.Contains(AllDecorStyles(), style)
}

// MaxSanctuaryRoomsForProperty computes maximum upgrade rooms scaled by BaseAreaSqm.
func MaxSanctuaryRoomsForProperty(tier string) int {
	spec := LookupResidentialTier(tier)
	capRooms := int(math.Floor(spec.BaseAreaSqm / 35.0))
	if capRooms < 1 {
		capRooms = 1
	}
	if capRooms > len(roomUpgradeSpecs) {
		capRooms = len(roomUpgradeSpecs)
	}
	return capRooms
}

// PropertyRoomsAppraisalLift returns total modest appraisal lift fraction from installed Rooms, capped at MaxRoomAppraisalLiftPct.
func PropertyRoomsAppraisalLift(rooms []RoomUpgrade) float64 {
	var lift float64
	for _, r := range rooms {
		if spec, ok := LookupRoomUpgradeSpec(r.Kind); ok {
			lift += spec.AppraisalLiftPct
		}
	}
	return clampApt(lift, 0.0, MaxRoomAppraisalLiftPct)
}

// PropertySanctuaryStressAtten computes capped PassiveStressBuffer housing attenuation from rooms + decor (<= 0.06 extra).
func PropertySanctuaryStressAtten(rooms []RoomUpgrade, decorStyle string) float64 {
	var att float64
	for _, r := range rooms {
		if spec, ok := LookupRoomUpgradeSpec(r.Kind); ok {
			att += spec.StressAtten
		}
	}
	if IsValidDecorStyle(decorStyle) {
		att += 0.01
	}
	return clampApt(att, 0.0, 0.06)
}

// EstimateCollectionPieceResaleUSD computes strictly sub-inflation resale value preventing collection flip arbitrage.
func EstimateCollectionPieceResaleUSD(piece OwnedCollectionPiece, now kernel.Tick) kernel.Amount {
	if piece.CostBasisUSD <= 0 {
		return 0
	}
	// Base resale = 55% of cost basis; heirloom provenance nudges up slightly (+2%/gen), hard-capped at 65% (CollectionResaleCapBps).
	bps := int64(5500) + int64(min(piece.InheritedGen, 4))*200
	if piece.AcquiredTick > 0 && now > piece.AcquiredTick+60 {
		bps += 200
	}
	if bps > CollectionResaleCapBps {
		bps = CollectionResaleCapBps
	}
	val, err := kernel.MulDiv(piece.CostBasisUSD, bps, 10_000)
	if err != nil || val < 0 {
		return 0
	}
	return val
}

// CountOwnedPiecesInCollection returns how many unique pieces of colID are owned.
func CountOwnedPiecesInCollection(pieces []OwnedCollectionPiece, colID string) int {
	seen := make(map[string]bool, 5)
	for _, p := range pieces {
		if p.CollectionID == colID {
			seen[p.PieceID] = true
		}
	}
	return len(seen)
}

// HasOwnedCollectionPiece reports whether (colID, pieceID) is already owned.
func HasOwnedCollectionPiece(pieces []OwnedCollectionPiece, colID, pieceID string) bool {
	for _, p := range pieces {
		if p.CollectionID == colID && p.PieceID == pieceID {
			return true
		}
	}
	return false
}

// HomesteadSpec defines establishment cost, BW, grocery offset, and farmers'-market micro-sale cap.
type HomesteadSpec struct {
	Kind              string
	SetupCostUSD      kernel.Amount
	BandwidthCost     int
	GroceryOffsetBase float64 // fraction of base living cost offset during harvest
	MarketYieldMult   float64 // fraction of city median wage at harvest (strictly <= MaxHomesteadMarketShareWage)
}

var homesteadSpecs = []HomesteadSpec{
	{Kind: HomesteadPermaculture, SetupCostUSD: 450_000, BandwidthCost: 4, GroceryOffsetBase: 0.22, MarketYieldMult: 0.06},
	{Kind: HomesteadVineyard, SetupCostUSD: 1_800_000, BandwidthCost: 5, GroceryOffsetBase: 0.10, MarketYieldMult: 0.11},
	{Kind: HomesteadOrchard, SetupCostUSD: 1_100_000, BandwidthCost: 4, GroceryOffsetBase: 0.18, MarketYieldMult: 0.09},
	{Kind: HomesteadApiary, SetupCostUSD: 350_000, BandwidthCost: 2, GroceryOffsetBase: 0.10, MarketYieldMult: 0.05},
	{Kind: HomesteadAnimalRescue, SetupCostUSD: 900_000, BandwidthCost: 6, GroceryOffsetBase: 0.08, MarketYieldMult: 0.02},
}

// AllHomesteadSpecs returns all canonical homesteading/smallholding definitions.
func AllHomesteadSpecs() []HomesteadSpec {
	return slices.Clone(homesteadSpecs)
}

// LookupHomesteadSpec resolves homestead metadata by kind.
func LookupHomesteadSpec(kind string) (HomesteadSpec, bool) {
	for _, s := range homesteadSpecs {
		if s.Kind == kind {
			return s, true
		}
	}
	return HomesteadSpec{}, false
}

// HomesteadGroceryOffsetFraction computes direct household grocery offset in [0, MaxHomesteadGroceryOffset].
func HomesteadGroceryOffsetFraction(hs *HomesteadState, seasonKey string) float64 {
	if hs == nil {
		return 0
	}
	spec, ok := LookupHomesteadSpec(hs.Kind)
	if !ok {
		return 0
	}
	soilFactor := clampApt(hs.SoilHealth/100.0, 0.35, 1.10)
	seasonMult := 0.70
	switch seasonKey {
	case "summer", "autumn":
		seasonMult = 1.15
	case "spring":
		seasonMult = 0.85
	case "winter":
		seasonMult = 0.45
	}
	if hs.TendedThisSeason {
		seasonMult *= 1.15
	}
	return clampApt(spec.GroceryOffsetBase*soilFactor*seasonMult, 0.0, MaxHomesteadGroceryOffset)
}

// HomesteadHarvestMicroSaleLocal computes capped farmers'-market micro-sales in local currency during harvest months.
// Strictly capped at <= MaxHomesteadMarketShareWage (12%) of city median wage to eliminate money-printer exploits.
func HomesteadHarvestMicroSaleLocal(hs *HomesteadState, scaledMedianWage kernel.Amount, seasonKey string, hazardActive bool) kernel.Amount {
	if hs == nil || scaledMedianWage <= 0 {
		return 0
	}
	if seasonKey != "autumn" && seasonKey != "summer" {
		return 0
	}
	spec, ok := LookupHomesteadSpec(hs.Kind)
	if !ok {
		return 0
	}
	mult := spec.MarketYieldMult
	if hs.TendedThisSeason {
		mult *= 1.15
	}
	if hs.MaturityMonths >= 24 {
		mult *= 1.10
	}
	if hazardActive {
		mult *= 0.35
	}
	mult = clampApt(mult, 0.0, MaxHomesteadMarketShareWage)
	bps := int64(math.Round(mult * 10_000))
	amt, err := kernel.MulDiv(scaledMedianWage, bps, 10_000)
	if err != nil || amt < 0 {
		return 0
	}
	return amt
}

// AlternativeDwellingSpec defines setup price, monthly rent/mooring factor, utility mult, and trade-offs.
type AlternativeDwellingSpec struct {
	Mode              string
	PurchaseCostUSD   kernel.Amount
	RentFactorOf1BR   float64 // mooring/lot/co-housing fee as fraction of base 1BR rent
	LivingCostMult    float64 // multiplier on non-shelter base living cost (e.g. shared meals / solar off-grid)
	StressOffset      float64 // ambient stress adjustment
	StressAtten       float64 // passive stress buffer contribution (clamped)
	CommuteFrictionBW int     // extra BW for off-grid commute when employed onsite
	RequiresCoastal   bool
}

var alternativeDwellingSpecs = []AlternativeDwellingSpec{
	{Mode: HousingCamperVan, PurchaseCostUSD: 3_500_000, RentFactorOf1BR: 0.28, LivingCostMult: 0.85, StressOffset: 0.5, StressAtten: 0.02, CommuteFrictionBW: 0},
	{Mode: HousingLiveaboardSailboat, PurchaseCostUSD: 6_500_000, RentFactorOf1BR: 0.42, LivingCostMult: 0.90, StressOffset: -0.5, StressAtten: 0.03, CommuteFrictionBW: 1, RequiresCoastal: true},
	{Mode: HousingOffGridCabin, PurchaseCostUSD: 5_000_000, RentFactorOf1BR: 0.16, LivingCostMult: 0.72, StressOffset: -1.5, StressAtten: 0.04, CommuteFrictionBW: 4},
	{Mode: HousingIntentionalCohousing, PurchaseCostUSD: 0, RentFactorOf1BR: 0.58, LivingCostMult: 0.78, StressOffset: 0.8, StressAtten: 0.03, CommuteFrictionBW: 0},
}

// AllAlternativeDwellingSpecs returns all 4 canonical alternative/nomadic housing modes.
func AllAlternativeDwellingSpecs() []AlternativeDwellingSpec {
	return slices.Clone(alternativeDwellingSpecs)
}

// LookupAlternativeDwellingSpec resolves metadata for one of the 4 alternative dwelling modes.
func LookupAlternativeDwellingSpec(mode string) (AlternativeDwellingSpec, bool) {
	for _, s := range alternativeDwellingSpecs {
		if s.Mode == mode {
			return s, true
		}
	}
	return AlternativeDwellingSpec{}, false
}

// IsAlternativeHousingMode reports whether mode is one of the 4 v2.23.0 alternative/nomadic living modes.
func IsAlternativeHousingMode(mode string) bool {
	_, ok := LookupAlternativeDwellingSpec(mode)
	return ok
}
