package modern

import (
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Conscription tiers, eligibility rules, status values, storylets, and entity tags (v0.14.3).
type ConscriptionTier uint8

const (
	ConscriptionTierVolunteerOrNone  ConscriptionTier = iota // Tier 4 (99 states; 16 NoStandingArmy)
	ConscriptionTierDeJureSuspended                          // Tier 3 (26 states; registration/backstop)
	ConscriptionTierSelectiveLottery                         // Tier 2 (21 states; quota/lottery)
	ConscriptionTierUniversalActive                          // Tier 1 (40 states; universal/high-enforcement)
)

// ConscriptionGender identifies biological-sex scope under statutory military conscription law.
type ConscriptionGender uint8

const (
	ConscriptNone ConscriptionGender = iota
	ConscriptMaleOnly
	ConscriptGenderNeutral
)

// ConscriptionStatus records the protagonist's current national-service obligation state.
type ConscriptionStatus string

const (
	ConscriptionStatusNone          ConscriptionStatus = ""
	ConscriptionStatusDeferred      ConscriptionStatus = "deferred"
	ConscriptionStatusActive        ConscriptionStatus = "active"
	ConscriptionStatusCivilian      ConscriptionStatus = "civilian"
	ConscriptionStatusCompleted     ConscriptionStatus = "completed"
	ConscriptionStatusExemptMedical ConscriptionStatus = "exempt_medical"
	ConscriptionStatusExemptQuota   ConscriptionStatus = "exempt_quota"
	ConscriptionStatusEvaded        ConscriptionStatus = "evaded"
)

const (
	StoryletConscriptionCallup        = "conscription_callup_notice"
	StoryletConscriptionEvasionArrest = "conscription_evasion_arrest"

	TagConscripted    = "conscripted"
	TagVeteranService = "veteran_service"

	// MaxConscriptionGameplayMonths caps extreme multi-year drafts (e.g. PRK/MOZ) at 36m for pacing.
	MaxConscriptionGameplayMonths = 36
)

// CountryConscriptionPolicy encodes calibrated 186-country national service terms.
type CountryConscriptionPolicy struct {
	ISO3                     string             `json:"iso3"`
	Tier                     ConscriptionTier   `json:"tier"`
	Gender                   ConscriptionGender `json:"gender"`
	NoStandingArmy           bool               `json:"no_standing_army,omitempty"`
	HasPeacetimeRegistration bool               `json:"has_peacetime_registration,omitempty"`
	MinAge                   int                `json:"min_age"`
	MaxAge                   int                `json:"max_age"`
	MaxDeferAge              int                `json:"max_defer_age"`
	CallUpRate               float64            `json:"call_up_rate"`          // 0.00..0.95
	ServiceMonths            int                `json:"service_months"`        // standard male term
	FemaleServiceMonths      int                `json:"female_service_months"` // 0 => same as ServiceMonths
	GradServiceMonths        int                `json:"grad_service_months"`   // reduced BA+ term
	CivilianAltMonths        int                `json:"civilian_alt_months"`   // 0 => no civilian alternative
	AllowsUniDeferment       bool               `json:"allows_uni_deferment"`
	WeekendOnly              bool               `json:"weekend_only"`        // MEX SMN (no job/uni pause)
	BuyoutUSD                kernel.Amount      `json:"buyout_usd"`          // 2026 real USD minor units (cents)
	BuyoutShortMonths        int                `json:"buyout_short_months"` // e.g. 1m basic training (TUR/UZB/TJK)
	BuyoutIsDeferOnly        bool               `json:"buyout_is_defer_only"`
	ExemptionTaxRate         float64            `json:"exemption_tax_rate"` // CHE 0.03 Wehrpflichtersatzabgabe
	StipendWageFrac          float64            `json:"stipend_wage_frac"`  // TreasuryID -> ActorID monthly allowance
	HarshnessMult            float64            `json:"harshness_mult"`     // 0.6..1.8 stress/discipline scaler
	PrestigeVeteranTag       bool               `json:"prestige_veteran_tag"`
}

// ConscriptionState embeds directly into PersonComponent (omitempty for snapshot compat).
type ConscriptionState struct {
	Status                   ConscriptionStatus `json:"status,omitempty"`
	CountryISO3              string             `json:"country_iso3,omitempty"`
	MonthsLeft               int                `json:"months_left,omitempty"`
	DeferredUntilTick        kernel.Tick        `json:"deferred_until_tick,omitempty"`
	JobPausedForService      bool               `json:"job_paused_for_service,omitempty"`
	WeekendOnlyActive        bool               `json:"weekend_only_active,omitempty"`
	Tier3Registered          bool               `json:"tier3_registered,omitempty"`
	BuyoutDeferCount         int                `json:"buyout_defer_count,omitempty"`
	PendingNoticeCountryISO3 string             `json:"pending_notice_country_iso3,omitempty"`
	FitnessAccum             float64            `json:"fitness_accum,omitempty"`
	FitnessGained            int                `json:"fitness_gained,omitempty"`
	EvaderISO3               []string           `json:"evader_iso3,omitempty"`
	ExemptionTaxUntil        int                `json:"exemption_tax_until_age,omitempty"`
	LastReserveICTTick       kernel.Tick        `json:"last_reserve_ict_tick,omitempty"`
	ReserveICTCount          int                `json:"reserve_ict_count,omitempty"`
}

var countryConscriptionPolicies = buildCountryConscriptionPolicies()

func buildCountryConscriptionPolicies() map[string]CountryConscriptionPolicy {
	out := make(map[string]CountryConscriptionPolicy, 186)

	add := func(p CountryConscriptionPolicy) {
		p.ISO3 = strings.ToUpper(strings.TrimSpace(p.ISO3))
		out[p.ISO3] = p
	}

	// Tier 1: Active Universal / High-Enforcement Conscription (40 countries).
	tier1 := []CountryConscriptionPolicy{
		{ISO3: "SGP", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 26, CallUpRate: 0.95, ServiceMonths: 24, AllowsUniDeferment: false, StipendWageFrac: 0.30, HarshnessMult: 1.0, PrestigeVeteranTag: true},
		{ISO3: "KOR", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 28, MaxDeferAge: 28, CallUpRate: 0.92, ServiceMonths: 18, CivilianAltMonths: 24, AllowsUniDeferment: true, StipendWageFrac: 0.30, HarshnessMult: 1.0, PrestigeVeteranTag: true},
		{ISO3: "ISR", Tier: ConscriptionTierUniversalActive, Gender: ConscriptGenderNeutral, MinAge: 18, MaxAge: 26, CallUpRate: 0.85, ServiceMonths: 32, FemaleServiceMonths: 24, CivilianAltMonths: 24, AllowsUniDeferment: false, StipendWageFrac: 0.30, HarshnessMult: 1.2, PrestigeVeteranTag: true},
		{ISO3: "RUS", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 30, MaxDeferAge: 27, CallUpRate: 0.78, ServiceMonths: 12, CivilianAltMonths: 21, AllowsUniDeferment: true, StipendWageFrac: 0.22, HarshnessMult: 1.8},
		{ISO3: "TUR", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 20, MaxAge: 27, MaxDeferAge: 28, CallUpRate: 0.90, ServiceMonths: 6, AllowsUniDeferment: true, BuyoutUSD: 1_250_000, BuyoutShortMonths: 1, StipendWageFrac: 0.22, HarshnessMult: 1.0},
		{ISO3: "FIN", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 29, MaxDeferAge: 28, CallUpRate: 0.85, ServiceMonths: 9, CivilianAltMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.38, HarshnessMult: 0.6, PrestigeVeteranTag: true},
		{ISO3: "CHE", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 19, MaxAge: 25, MaxDeferAge: 24, CallUpRate: 0.75, ServiceMonths: 9, CivilianAltMonths: 14, AllowsUniDeferment: false, ExemptionTaxRate: 0.03, StipendWageFrac: 0.38, HarshnessMult: 0.6, PrestigeVeteranTag: true},
		{ISO3: "AUT", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 35, MaxDeferAge: 25, CallUpRate: 0.85, ServiceMonths: 6, CivilianAltMonths: 9, AllowsUniDeferment: true, StipendWageFrac: 0.38, HarshnessMult: 0.6},
		{ISO3: "GRC", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 19, MaxAge: 27, MaxDeferAge: 27, CallUpRate: 0.88, ServiceMonths: 12, CivilianAltMonths: 15, AllowsUniDeferment: true, BuyoutUSD: 950_000, BuyoutShortMonths: 1, StipendWageFrac: 0.22, HarshnessMult: 1.0},
		{ISO3: "CYP", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 27, MaxDeferAge: 25, CallUpRate: 0.90, ServiceMonths: 14, CivilianAltMonths: 19, AllowsUniDeferment: true, StipendWageFrac: 0.22, HarshnessMult: 1.0},
		{ISO3: "EST", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 27, MaxDeferAge: 23, CallUpRate: 0.70, ServiceMonths: 11, CivilianAltMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.25, HarshnessMult: 0.8, PrestigeVeteranTag: true},
		{ISO3: "HRV", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 19, MaxAge: 27, MaxDeferAge: 27, CallUpRate: 0.82, ServiceMonths: 2, CivilianAltMonths: 3, AllowsUniDeferment: true, StipendWageFrac: 0.38, HarshnessMult: 0.6},
		{ISO3: "TWN", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 30, MaxDeferAge: 28, CallUpRate: 0.88, ServiceMonths: 12, CivilianAltMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.30, HarshnessMult: 1.0},
		{ISO3: "UKR", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 25, MaxAge: 35, MaxDeferAge: 30, CallUpRate: 0.80, ServiceMonths: 24, AllowsUniDeferment: true, StipendWageFrac: 0.22, HarshnessMult: 1.8},
		{ISO3: "BLR", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 27, MaxDeferAge: 25, CallUpRate: 0.82, ServiceMonths: 18, GradServiceMonths: 12, CivilianAltMonths: 24, AllowsUniDeferment: true, StipendWageFrac: 0.20, HarshnessMult: 1.4},
		{ISO3: "ARM", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 27, CallUpRate: 0.85, ServiceMonths: 18, CivilianAltMonths: 36, AllowsUniDeferment: false, BuyoutUSD: 2_500_000, BuyoutShortMonths: 0, StipendWageFrac: 0.20, HarshnessMult: 1.2},
		{ISO3: "AZE", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 30, MaxDeferAge: 26, CallUpRate: 0.85, ServiceMonths: 18, GradServiceMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.20, HarshnessMult: 1.2},
		{ISO3: "KAZ", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 27, MaxDeferAge: 25, CallUpRate: 0.68, ServiceMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.22, HarshnessMult: 1.2},
		{ISO3: "UZB", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 27, MaxDeferAge: 25, CallUpRate: 0.65, ServiceMonths: 12, AllowsUniDeferment: true, BuyoutUSD: 100_000, BuyoutShortMonths: 1, StipendWageFrac: 0.20, HarshnessMult: 1.2},
		{ISO3: "KGZ", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 27, MaxDeferAge: 25, CallUpRate: 0.65, ServiceMonths: 12, CivilianAltMonths: 18, AllowsUniDeferment: true, BuyoutUSD: 80_000, BuyoutShortMonths: 0, StipendWageFrac: 0.20, HarshnessMult: 1.2},
		{ISO3: "TJK", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 27, MaxDeferAge: 25, CallUpRate: 0.72, ServiceMonths: 24, GradServiceMonths: 12, AllowsUniDeferment: true, BuyoutUSD: 260_000, BuyoutShortMonths: 1, StipendWageFrac: 0.18, HarshnessMult: 1.4},
		{ISO3: "TKM", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 27, CallUpRate: 0.88, ServiceMonths: 24, AllowsUniDeferment: false, StipendWageFrac: 0.18, HarshnessMult: 1.4},
		{ISO3: "MDA", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 27, MaxDeferAge: 25, CallUpRate: 0.55, ServiceMonths: 12, CivilianAltMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.20, HarshnessMult: 1.0},
		{ISO3: "EGY", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 30, MaxDeferAge: 28, CallUpRate: 0.85, ServiceMonths: 36, GradServiceMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.18, HarshnessMult: 1.4},
		{ISO3: "IRN", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 19, MaxAge: 30, MaxDeferAge: 28, CallUpRate: 0.85, ServiceMonths: 24, AllowsUniDeferment: true, StipendWageFrac: 0.18, HarshnessMult: 1.4},
		{ISO3: "DZA", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 19, MaxAge: 30, MaxDeferAge: 28, CallUpRate: 0.75, ServiceMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.22, HarshnessMult: 1.4},
		{ISO3: "ARE", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 30, MaxDeferAge: 26, CallUpRate: 0.85, ServiceMonths: 16, GradServiceMonths: 11, AllowsUniDeferment: true, StipendWageFrac: 0.35, HarshnessMult: 1.0},
		{ISO3: "QAT", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 35, MaxDeferAge: 28, CallUpRate: 0.82, ServiceMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.35, HarshnessMult: 1.0},
		{ISO3: "KWT", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 35, MaxDeferAge: 28, CallUpRate: 0.80, ServiceMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.35, HarshnessMult: 1.0},
		{ISO3: "JOR", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 25, MaxDeferAge: 24, CallUpRate: 0.75, ServiceMonths: 3, AllowsUniDeferment: true, StipendWageFrac: 0.25, HarshnessMult: 0.8},
		{ISO3: "VNM", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 25, MaxDeferAge: 27, CallUpRate: 0.65, ServiceMonths: 24, AllowsUniDeferment: true, StipendWageFrac: 0.20, HarshnessMult: 1.4},
		{ISO3: "LAO", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 27, MaxDeferAge: 25, CallUpRate: 0.60, ServiceMonths: 18, AllowsUniDeferment: true, StipendWageFrac: 0.18, HarshnessMult: 1.2},
		{ISO3: "MMR", Tier: ConscriptionTierUniversalActive, Gender: ConscriptGenderNeutral, MinAge: 18, MaxAge: 35, CallUpRate: 0.70, ServiceMonths: 24, AllowsUniDeferment: false, StipendWageFrac: 0.18, HarshnessMult: 1.8},
		{ISO3: "MNG", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 25, MaxDeferAge: 24, CallUpRate: 0.60, ServiceMonths: 12, CivilianAltMonths: 12, AllowsUniDeferment: true, BuyoutUSD: 180_000, BuyoutShortMonths: 0, StipendWageFrac: 0.20, HarshnessMult: 1.0},
		{ISO3: "BTN", Tier: ConscriptionTierUniversalActive, Gender: ConscriptGenderNeutral, MinAge: 18, MaxAge: 22, MaxDeferAge: 21, CallUpRate: 0.90, ServiceMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.25, HarshnessMult: 0.6},
		{ISO3: "PRK", Tier: ConscriptionTierUniversalActive, Gender: ConscriptGenderNeutral, MinAge: 17, MaxAge: 28, CallUpRate: 0.95, ServiceMonths: 36, FemaleServiceMonths: 36, AllowsUniDeferment: false, StipendWageFrac: 0.18, HarshnessMult: 1.8},
		{ISO3: "CUB", Tier: ConscriptionTierUniversalActive, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 28, MaxDeferAge: 24, CallUpRate: 0.85, ServiceMonths: 24, GradServiceMonths: 12, CivilianAltMonths: 24, AllowsUniDeferment: true, StipendWageFrac: 0.18, HarshnessMult: 1.4},
		{ISO3: "SDN", Tier: ConscriptionTierUniversalActive, Gender: ConscriptGenderNeutral, MinAge: 18, MaxAge: 33, MaxDeferAge: 26, CallUpRate: 0.65, ServiceMonths: 24, GradServiceMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.18, HarshnessMult: 1.8},
		{ISO3: "MOZ", Tier: ConscriptionTierUniversalActive, Gender: ConscriptGenderNeutral, MinAge: 18, MaxAge: 35, MaxDeferAge: 28, CallUpRate: 0.55, ServiceMonths: 36, AllowsUniDeferment: true, StipendWageFrac: 0.18, HarshnessMult: 1.8},
		{ISO3: "TCD", Tier: ConscriptionTierUniversalActive, Gender: ConscriptGenderNeutral, MinAge: 20, MaxAge: 30, MaxDeferAge: 26, CallUpRate: 0.55, ServiceMonths: 36, FemaleServiceMonths: 12, CivilianAltMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.18, HarshnessMult: 1.8},
	}
	for _, p := range tier1 {
		add(p)
	}

	// Tier 2: Active Selective / Quota / Lottery Conscription (21 countries).
	tier2 := []CountryConscriptionPolicy{
		{ISO3: "NOR", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptGenderNeutral, MinAge: 18, MaxAge: 24, MaxDeferAge: 24, CallUpRate: 0.15, ServiceMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.38, HarshnessMult: 0.6, PrestigeVeteranTag: true},
		{ISO3: "SWE", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptGenderNeutral, MinAge: 18, MaxAge: 24, MaxDeferAge: 24, CallUpRate: 0.10, ServiceMonths: 11, CivilianAltMonths: 11, AllowsUniDeferment: true, StipendWageFrac: 0.38, HarshnessMult: 0.6, PrestigeVeteranTag: true},
		{ISO3: "DNK", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptGenderNeutral, MinAge: 18, MaxAge: 24, MaxDeferAge: 24, CallUpRate: 0.18, ServiceMonths: 11, CivilianAltMonths: 11, AllowsUniDeferment: true, StipendWageFrac: 0.38, HarshnessMult: 0.6},
		{ISO3: "LVA", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 27, MaxDeferAge: 25, CallUpRate: 0.20, ServiceMonths: 11, CivilianAltMonths: 11, AllowsUniDeferment: true, StipendWageFrac: 0.30, HarshnessMult: 0.8},
		{ISO3: "LTU", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 23, MaxDeferAge: 23, CallUpRate: 0.22, ServiceMonths: 9, CivilianAltMonths: 10, AllowsUniDeferment: true, StipendWageFrac: 0.30, HarshnessMult: 0.8},
		{ISO3: "GEO", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 27, MaxDeferAge: 25, CallUpRate: 0.25, ServiceMonths: 8, CivilianAltMonths: 12, AllowsUniDeferment: true, BuyoutUSD: 370_000, BuyoutIsDeferOnly: true, StipendWageFrac: 0.22, HarshnessMult: 1.0},
		{ISO3: "THA", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptMaleOnly, MinAge: 21, MaxAge: 26, MaxDeferAge: 26, CallUpRate: 0.18, ServiceMonths: 24, GradServiceMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.22, HarshnessMult: 1.2},
		{ISO3: "BRA", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 24, MaxDeferAge: 24, CallUpRate: 0.07, ServiceMonths: 12, CivilianAltMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.22, HarshnessMult: 0.9},
		{ISO3: "MEX", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 22, CallUpRate: 0.25, ServiceMonths: 12, AllowsUniDeferment: false, WeekendOnly: true, StipendWageFrac: 0.0, HarshnessMult: 0.6},
		{ISO3: "COL", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 24, MaxDeferAge: 24, CallUpRate: 0.22, ServiceMonths: 18, GradServiceMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.20, HarshnessMult: 1.2},
		{ISO3: "BOL", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 22, MaxDeferAge: 22, CallUpRate: 0.25, ServiceMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.18, HarshnessMult: 1.2},
		{ISO3: "PRY", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 26, MaxDeferAge: 25, CallUpRate: 0.15, ServiceMonths: 12, CivilianAltMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.18, HarshnessMult: 1.0},
		{ISO3: "MAR", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptGenderNeutral, MinAge: 19, MaxAge: 25, MaxDeferAge: 25, CallUpRate: 0.12, ServiceMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.22, HarshnessMult: 1.0},
		{ISO3: "TUN", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptGenderNeutral, MinAge: 20, MaxAge: 25, MaxDeferAge: 25, CallUpRate: 0.15, ServiceMonths: 12, AllowsUniDeferment: true, StipendWageFrac: 0.20, HarshnessMult: 1.0},
		{ISO3: "AGO", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptMaleOnly, MinAge: 20, MaxAge: 30, MaxDeferAge: 26, CallUpRate: 0.18, ServiceMonths: 24, AllowsUniDeferment: true, StipendWageFrac: 0.18, HarshnessMult: 1.3},
		{ISO3: "SEN", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptMaleOnly, MinAge: 20, MaxAge: 25, MaxDeferAge: 25, CallUpRate: 0.10, ServiceMonths: 24, CivilianAltMonths: 24, AllowsUniDeferment: true, StipendWageFrac: 0.20, HarshnessMult: 1.0},
		{ISO3: "BEN", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptGenderNeutral, MinAge: 18, MaxAge: 30, MaxDeferAge: 26, CallUpRate: 0.08, ServiceMonths: 18, CivilianAltMonths: 18, AllowsUniDeferment: true, StipendWageFrac: 0.18, HarshnessMult: 1.0},
		{ISO3: "CPV", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 30, MaxDeferAge: 26, CallUpRate: 0.15, ServiceMonths: 24, AllowsUniDeferment: true, StipendWageFrac: 0.20, HarshnessMult: 1.0},
		{ISO3: "MLI", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptGenderNeutral, MinAge: 18, MaxAge: 28, MaxDeferAge: 26, CallUpRate: 0.18, ServiceMonths: 24, AllowsUniDeferment: true, StipendWageFrac: 0.18, HarshnessMult: 1.8},
		{ISO3: "NER", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptGenderNeutral, MinAge: 18, MaxAge: 28, MaxDeferAge: 26, CallUpRate: 0.18, ServiceMonths: 24, AllowsUniDeferment: true, StipendWageFrac: 0.18, HarshnessMult: 1.8},
		{ISO3: "BFA", Tier: ConscriptionTierSelectiveLottery, Gender: ConscriptMaleOnly, MinAge: 18, MaxAge: 30, MaxDeferAge: 26, CallUpRate: 0.20, ServiceMonths: 18, AllowsUniDeferment: true, StipendWageFrac: 0.18, HarshnessMult: 1.8},
	}
	for _, p := range tier2 {
		add(p)
	}

	// Tier 3: De Jure / Suspended / Registration-Only (26 countries = 9 active registration + 17 suspended).
	tier3RegMale := []string{"USA", "PRI", "DEU", "POL", "CHN", "SRB"}
	for _, iso := range tier3RegMale {
		add(CountryConscriptionPolicy{
			ISO3:                     iso,
			Tier:                     ConscriptionTierDeJureSuspended,
			Gender:                   ConscriptMaleOnly,
			HasPeacetimeRegistration: true,
			MinAge:                   18,
			MaxAge:                   25,
		})
	}
	tier3RegNeutral := []string{"FRA", "NLD", "PRT"}
	for _, iso := range tier3RegNeutral {
		add(CountryConscriptionPolicy{
			ISO3:                     iso,
			Tier:                     ConscriptionTierDeJureSuspended,
			Gender:                   ConscriptGenderNeutral,
			HasPeacetimeRegistration: true,
			MinAge:                   18,
			MaxAge:                   25,
		})
	}
	tier3Silent := []string{
		"ARG", "CHL", "COD", "ECU", "ESP", "ETH", "GIN", "GTM", "ITA",
		"KHM", "LBY", "PER", "ROU", "SLV", "SOM", "SYR", "VEN",
	}
	for _, iso := range tier3Silent {
		add(CountryConscriptionPolicy{
			ISO3:   iso,
			Tier:   ConscriptionTierDeJureSuspended,
			Gender: ConscriptNone,
		})
	}

	// Tier 4: All-Volunteer Professional & Non-Militarized States (99 countries = 83 volunteer + 16 NoStandingArmy).
	tier4Volunteer := []string{
		"AFG", "ALB", "ATG", "AUS", "BDI", "BEL", "BGD", "BGR", "BHR", "BHS",
		"BIH", "BLZ", "BRB", "BRN", "BWA", "CAN", "CIV", "CMR", "COG", "CZE",
		"DJI", "DOM", "FJI", "GAB", "GBR", "GHA", "GMB", "GUY", "HKG", "HND",
		"HTI", "HUN", "IDN", "IND", "IRL", "IRQ", "JAM", "JPN", "KEN", "KNA",
		"LBN", "LBR", "LKA", "LSO", "LUX", "MAC", "MDG", "MDV", "MKD", "MLT",
		"MNE", "MRT", "MWI", "MYS", "NAM", "NGA", "NIC", "NPL", "NZL", "OMN",
		"PAK", "PHL", "PNG", "RWA", "SAU", "SLE", "SSD", "SUR", "SVK", "SVN",
		"SWZ", "SYC", "TGO", "TLS", "TON", "TTO", "TZA", "UGA", "URY", "YEM",
		"ZAF", "ZMB", "ZWE",
	}
	for _, iso := range tier4Volunteer {
		add(CountryConscriptionPolicy{
			ISO3:   iso,
			Tier:   ConscriptionTierVolunteerOrNone,
			Gender: ConscriptNone,
		})
	}
	tier4NoArmy := []string{
		"AND", "CRI", "DMA", "GRD", "ISL", "LCA", "LIE", "MCO",
		"MUS", "PAN", "PSE", "SLB", "SMR", "VCT", "VUT", "WSM",
	}
	for _, iso := range tier4NoArmy {
		add(CountryConscriptionPolicy{
			ISO3:           iso,
			Tier:           ConscriptionTierVolunteerOrNone,
			Gender:         ConscriptNone,
			NoStandingArmy: true,
		})
	}

	return out
}

// LookupCountryConscriptionPolicy returns the policy for iso3 and whether it was explicitly cataloged.
func LookupCountryConscriptionPolicy(iso3 string) (CountryConscriptionPolicy, bool) {
	key := strings.ToUpper(strings.TrimSpace(iso3))
	p, ok := countryConscriptionPolicies[key]
	return p, ok
}

// CountryConscriptionPolicyFor returns the conscription policy for iso3, or a volunteer fallback.
func CountryConscriptionPolicyFor(iso3 string) CountryConscriptionPolicy {
	key := strings.ToUpper(strings.TrimSpace(iso3))
	if p, ok := countryConscriptionPolicies[key]; ok {
		return p
	}
	return CountryConscriptionPolicy{
		ISO3:   key,
		Tier:   ConscriptionTierVolunteerOrNone,
		Gender: ConscriptNone,
	}
}

// AllConscriptionPolicyISO3s returns all cataloged ISO3 country codes sorted lexicographically.
func AllConscriptionPolicyISO3s() []string {
	out := make([]string, 0, len(countryConscriptionPolicies))
	for k := range countryConscriptionPolicies {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// IsConscriptionEligibleGender reports whether bioSex is subject to call-up under policy.
// Empty bioSex (legacy fixtures) deterministically defaults to BioSexMale for backwards compatibility.
func IsConscriptionEligibleGender(policy CountryConscriptionPolicy, bioSex string) bool {
	if policy.Gender == ConscriptNone || policy.NoStandingArmy {
		return false
	}
	if policy.Gender == ConscriptGenderNeutral {
		return true
	}
	sex := strings.ToLower(strings.TrimSpace(bioSex))
	if sex == "" {
		sex = BioSexMale
	}
	return sex == BioSexMale
}

// IsMedicallyExemptFromConscription reports whether severe congenital or health conditions grant medical exemption.
func IsMedicallyExemptFromConscription(congenital []string, hc *HealthComponent, health float64) bool {
	if HasTrait(congenital, CongFrail) || HasMobilityLimitation(congenital, hc) {
		return true
	}
	return health < 45.0
}

// EffectiveConscriptionMonths computes the statutory active-duty term for bioSex and university status, capped at 36m.
func EffectiveConscriptionMonths(policy CountryConscriptionPolicy, bioSex string, hasBachelors bool) int {
	m := policy.ServiceMonths
	sex := strings.ToLower(strings.TrimSpace(bioSex))
	if sex == BioSexFemale && policy.FemaleServiceMonths > 0 {
		m = policy.FemaleServiceMonths
	}
	if hasBachelors && policy.GradServiceMonths > 0 && policy.GradServiceMonths < m {
		m = policy.GradServiceMonths
	}
	if m < 1 {
		m = 1
	}
	if m > MaxConscriptionGameplayMonths {
		m = MaxConscriptionGameplayMonths
	}
	return m
}

// IsInFullTimeConscription reports whether the actor is actively serving a job/study-pausing full-time tour.
func IsInFullTimeConscription(cs ConscriptionState) bool {
	return (cs.Status == ConscriptionStatusActive || cs.Status == ConscriptionStatusCivilian) &&
		cs.MonthsLeft > 0 &&
		!cs.WeekendOnlyActive
}

// IsInAnyActiveConscription reports whether any active or civilian service term (including weekend-only) is running.
func IsInAnyActiveConscription(cs ConscriptionState) bool {
	return (cs.Status == ConscriptionStatusActive || cs.Status == ConscriptionStatusCivilian) &&
		cs.MonthsLeft > 0
}

// HasDraftEvasionWarrant reports whether iso3 still enforces an active evasion warrant for ageYears.
func HasDraftEvasionWarrant(cs ConscriptionState, iso3 string, ageYears int) bool {
	key := strings.ToUpper(strings.TrimSpace(iso3))
	if key == "" || !slices.Contains(cs.EvaderISO3, key) {
		return false
	}
	pol := CountryConscriptionPolicyFor(key)
	limit := pol.MaxAge + 10
	if pol.MaxAge <= 0 {
		limit = 40
	}
	return ageYears <= limit
}

// AddDraftEvaderISO3 appends iso3 to the actor's active draft-evasion list in canonical sorted order.
func AddDraftEvaderISO3(cs *ConscriptionState, iso3 string) {
	if cs == nil {
		return
	}
	key := strings.ToUpper(strings.TrimSpace(iso3))
	if key == "" || slices.Contains(cs.EvaderISO3, key) {
		return
	}
	cs.EvaderISO3 = append(cs.EvaderISO3, key)
	slices.Sort(cs.EvaderISO3)
}

// RemoveDraftEvaderISO3 removes iso3 from the actor's active draft-evasion list (e.g. served or renounced).
func RemoveDraftEvaderISO3(cs *ConscriptionState, iso3 string) {
	if cs == nil || len(cs.EvaderISO3) == 0 {
		return
	}
	key := strings.ToUpper(strings.TrimSpace(iso3))
	out := cs.EvaderISO3[:0]
	for _, v := range cs.EvaderISO3 {
		if v != key {
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		cs.EvaderISO3 = nil
		return
	}
	cs.EvaderISO3 = out
}

// ConscriptionEvasionFineLocal returns the statutory draft-evasion fine (3x..12x scaled monthly median wage).
func ConscriptionEvasionFineLocal(scaledMedianWage kernel.Amount, harshness float64) kernel.Amount {
	if scaledMedianWage <= 0 {
		scaledMedianWage = 100_000
	}
	h := math.Max(harshness, 0.6)
	mult := clampApt(3.0+(h-0.6)*7.5, 3.0, 12.0)
	bps := int64(math.Round(mult * 10_000))
	fine, err := kernel.MulDiv(scaledMedianWage, bps, 10_000)
	if err != nil || fine <= 0 {
		return scaledMedianWage * 3
	}
	return fine
}

// ConscriptionEvasionSentenceMonths returns deterministic incarceration months (3..24) when indictment fails.
func ConscriptionEvasionSentenceMonths(harshness float64) int {
	h := clampApt(harshness, 0.6, 1.8)
	m := int(math.Round(3.0 + (h-0.6)/1.2*21.0))
	if m < 3 {
		return 3
	}
	if m > 24 {
		return 24
	}
	return m
}

// VeteranInterviewBonus returns universal veteran preference on military/public_safety tracks and
// +5% hiring boost in prestige-veteran countries for defense/public/logistics/management tracks.
func VeteranInterviewBonus(entTags map[string]bool, countryISO3, careerTrack string) float64 {
	if len(entTags) == 0 || !entTags[TagVeteranService] {
		return 0
	}
	switch careerTrack {
	case "military":
		return 0.10
	case "public_safety":
		return 0.06
	}
	if !CountryConscriptionPolicyFor(countryISO3).PrestigeVeteranTag {
		return 0
	}
	switch careerTrack {
	case "defense", "policy", "law", "legal", "public_policy", "transport", "logistics", "management", "aviation", "strategy":
		return 0.05
	default:
		return 0
	}
}
