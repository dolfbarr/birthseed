package modern

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Canonical v2.13.0 Garage, Motorsport & Regulated Gambling constants (Wave D: C1-C3).
const (
	// MaxGarageVehicles enforces the anti-OOM ceiling on owned vehicles tracked in CompGarage.
	MaxGarageVehicles = 24

	// Vehicle kinds tracked in GarageComponent.
	VehicleKindCar       = "car"
	VehicleKindMotorbike = "motorbike"
	VehicleKindCollector = "collector"

	// Vehicle tuning & condition bounds.
	MaxVehicleTuningTier       = 3
	TradeInCreditBps     int64 = 6500 // 65% condition-adjusted depreciated value on car/motorbike trade-in

	// Circuit racing tiers.
	RaceTierAmateur = "amateur"
	RaceTierPro     = "pro"

	// Street race wager bounds (USD minor units: $500 .. $25,000).
	StreetRaceMinWagerUSD kernel.Amount = 50_000
	StreetRaceMaxWagerUSD kernel.Amount = 2_500_000

	// Regulated gambling session profiles (strictly negative EV: -2%, -5%, -8%).
	GambleProfileTableLowEdge  = "table_low_edge"
	GambleProfileSlotsStandard = "slots_standard"
	GambleProfileHighRoller    = "high_roller"

	// MaxMonthlyGamblingSessions caps abstract gambling sessions per monthly tick.
	MaxMonthlyGamblingSessions = 6

	// Casino regulatory compliance constants.
	CasinoLicenseFeeBps  int64         = 2500      // 25% upfront regulatory gaming license fee
	CasinoMinLicenseUSD  kernel.Amount = 5_000_000 // $50,000 minimum gaming license fee
	CasinoGamingTaxBps   int64         = 500       // 5% monthly gross gaming revenue regulatory tax
	StoryletCasinoAudit                = "v213_casino_compliance_audit"
	StoryletGamblingComp               = "v213_gambling_compulsion"
)

// VehicleRecord tracks one owned car, motorcycle, or collector vehicle in GarageComponent.
type VehicleRecord struct {
	ID                  string          `json:"id"`
	ItemEntityID        kernel.EntityID `json:"item_entity_id,omitempty"`
	ItemID              string          `json:"item_id"`
	Kind                string          `json:"kind"` // car | motorbike | collector
	Condition           float64         `json:"condition"`
	TuningTier          int             `json:"tuning_tier,omitempty"` // 0..3
	PurchaseTick        kernel.Tick     `json:"purchase_tick,omitempty"`
	BaseValueUSD        kernel.Amount   `json:"base_value_usd,omitempty"`
	ClassicAppreciation float64         `json:"classic_appreciation,omitempty"` // cumulative multiplier >= 0
	RacesEntered        int             `json:"races_entered,omitempty"`
	Wins                int             `json:"wins,omitempty"`
	SuspendedUntilTick  kernel.Tick     `json:"suspended_until_tick,omitempty"`
}

// GarageComponent stores the actor's owned vehicles, motorsport career telemetry, and suspension lock.
type GarageComponent struct {
	Vehicles              []VehicleRecord `json:"vehicles,omitempty"`
	NextSeq               int             `json:"next_seq,omitempty"`
	CircuitLicense        bool            `json:"circuit_license,omitempty"`
	LastRaceTick          kernel.Tick     `json:"last_race_tick,omitempty"`
	CareerCircuitWins     int             `json:"career_circuit_wins,omitempty"`
	CareerStreetWins      int             `json:"career_street_wins,omitempty"`
	TotalRacePursesUSD    kernel.Amount   `json:"total_race_purses_usd,omitempty"`
	LicenseSuspendedUntil kernel.Tick     `json:"license_suspended_until,omitempty"`
}

// GamblingState tracks regulated gambling telemetry, compulsion risk, self-exclusion, and therapy.
type GamblingState struct {
	TotalWageredUSD       kernel.Amount `json:"total_wagered_usd,omitempty"`
	TotalWonUSD           kernel.Amount `json:"total_won_usd,omitempty"`
	MonthlySessions       int           `json:"monthly_sessions,omitempty"`
	LastSessionTick       kernel.Tick   `json:"last_session_tick,omitempty"`
	CompulsionRisk        float64       `json:"compulsion_risk,omitempty"` // 0..100
	CompulsionActive      bool          `json:"compulsion_active,omitempty"`
	SelfExcludedUntilTick kernel.Tick   `json:"self_excluded_until_tick,omitempty"`
	InTherapy             bool          `json:"in_therapy,omitempty"`
	MonthlyLossLimitUSD   kernel.Amount `json:"monthly_loss_limit_usd,omitempty"`
	MonthlyNetLossUSD     kernel.Amount `json:"monthly_net_loss_usd,omitempty"`
	LastLossResetTick     kernel.Tick   `json:"last_loss_reset_tick,omitempty"`
}

// CasinoComplianceState tracks gaming license, audit score, and regulatory suspensions on a casino firm.
type CasinoComplianceState struct {
	LicenseActive      bool          `json:"license_active,omitempty"`
	LicenseFeePaidUSD  kernel.Amount `json:"license_fee_paid_usd,omitempty"`
	ComplianceScore    float64       `json:"compliance_score,omitempty"` // 0..100
	LastAuditTick      kernel.Tick   `json:"last_audit_tick,omitempty"`
	AuditViolations    int           `json:"audit_violations,omitempty"`
	SuspendedUntilTick kernel.Tick   `json:"suspended_until_tick,omitempty"`
}

// MinCarLicenseAge returns the deterministic minimum passenger-car driving license age (16-18) for iso3.
func MinCarLicenseAge(iso3 string) int {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "USA", "CAN", "NZL":
		return 16
	case "AUS", "IRL", "ISR", "MYS", "ZAF":
		return 17
	default:
		// DEU, GBR, JPN, KOR, RUS, FRA and global baseline.
		return 18
	}
}

// MinMopedLicenseAge returns the deterministic minimum moped/scooter AM-class licensing age (15-16) for iso3.
func MinMopedLicenseAge(iso3 string) int {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "USA", "CAN", "NZL", "DEU", "FRA", "AUT", "SWE", "FIN", "CZE", "ESP", "POL", "CHE":
		return 15
	default:
		// GBR, JPN, KOR, RUS, AUS and global baseline.
		return 16
	}
}

// MinGamblingAge returns the deterministic legal gambling age for iso3 (21 in USA/SGP/MYS, 18 elsewhere).
func MinGamblingAge(iso3 string) int {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "USA", "SGP", "MYS", "EGY":
		return 21
	default:
		return 18
	}
}

// IsCasinoJurisdictionLegal reports whether regulated casino gambling is legally permitted in iso3.
func IsCasinoJurisdictionLegal(iso3 string) bool {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "SAU", "ARE", "QAT", "KWT", "OMN", "BHR", "IRN", "PAK", "IDN", "BRN",
		"PRK", "AFG", "SDN", "YEM", "LBY", "SOM", "DZA", "IRQ", "SYR", "JOR",
		"TUR", "ISR", "THA", "CHN", "CUB":
		return false
	default:
		return true
	}
}

// VehicleKindForItemDef classifies a store item as a garage vehicle ("car", "motorbike", "collector"),
// returning ok=false for non-vehicle items (bicycles, aircraft, yachts, gear).
func VehicleKindForItemDef(def kernel.ItemDef) (string, bool) {
	if def.EffectiveSurface() != kernel.SurfaceStore {
		return "", false
	}
	switch def.ID {
	case "commuter_scooter_moto":
		return VehicleKindMotorbike, true
	case "classic_collector_car", "hypercar":
		return VehicleKindCollector, true
	case "used_economy_car", "commuter_car", "ev_crossover", "luxury_suv", "sports_coupe", "chauffeur_limo":
		return VehicleKindCar, true
	}
	if slices.Contains(def.GrantedTags, "classic_car") {
		return VehicleKindCollector, true
	}
	if slices.Contains(def.GrantedTags, "vehicle") {
		if def.Slot == "micro_mobility" {
			return VehicleKindMotorbike, true
		}
		if def.AppreciationPerMonth > 0 {
			return VehicleKindCollector, true
		}
		return VehicleKindCar, true
	}
	return "", false
}

// SyncGarageFromItems reconciles an actor's CompGarage with owned KindItem vehicle entities.
// Legacy saves with owned vehicle items automatically populate CompGarage; sold items are pruned cleanly.
func SyncGarageFromItems(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	catalog kernel.WorldCatalog,
	actor *kernel.Entity,
) (GarageComponent, bool) {
	if ws == nil || comps == nil || actor == nil {
		return GarageComponent{}, false
	}
	gc, hasGC, _ := kernel.GetComponent[GarageComponent](actor, comps, CompGarage)
	changed := false

	// Collect currently alive owned vehicle KindItem entities in deterministic sorted EntityID order.
	type ownedVeh struct {
		entID kernel.EntityID
		ic    ItemComponent
		def   kernel.ItemDef
		kind  string
	}
	var owned []ownedVeh
	ownedSet := make(map[kernel.EntityID]bool)
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		itEnt := ws.Entities.Get(edge.To)
		if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem {
			continue
		}
		ic, okIC, _ := kernel.GetComponent[ItemComponent](itEnt, comps, CompItem)
		if !okIC {
			continue
		}
		var def kernel.ItemDef
		if catalog != nil {
			if d, okD := catalog.ItemDef(ic.DefID); okD {
				def = d
			}
		}
		if def.ID == "" {
			def = kernel.ItemDef{
				ID:                   ic.DefID,
				Surface:              kernel.ItemSurface(ic.Surface),
				Slot:                 ic.Slot,
				AppreciationPerMonth: ic.AppreciationPerMonth,
			}
		}
		kind, isVeh := VehicleKindForItemDef(def)
		if !isVeh {
			continue
		}
		ownedSet[itEnt.ID] = true
		owned = append(owned, ownedVeh{entID: itEnt.ID, ic: ic, def: def, kind: kind})
	}
	slices.SortFunc(owned, func(a, b ownedVeh) int {
		if a.entID < b.entID {
			return -1
		}
		if a.entID > b.entID {
			return 1
		}
		return 0
	})

	// Prune garage records whose linked KindItem entity was sold/removed.
	kept := make([]VehicleRecord, 0, len(gc.Vehicles))
	existingByItem := make(map[kernel.EntityID]bool, len(gc.Vehicles))
	for _, v := range gc.Vehicles {
		if v.ItemEntityID != 0 && !ownedSet[v.ItemEntityID] {
			changed = true
			continue
		}
		if v.ItemEntityID != 0 {
			existingByItem[v.ItemEntityID] = true
		}
		kept = append(kept, v)
	}
	gc.Vehicles = kept

	// Add any owned vehicle KindItem not yet represented in CompGarage (up to MaxGarageVehicles).
	resCcy := ws.ReserveCurrency()
	for _, ov := range owned {
		if existingByItem[ov.entID] || len(gc.Vehicles) >= MaxGarageVehicles {
			continue
		}
		gc.NextSeq++
		baseUSD := ov.ic.PurchasePrice
		if baseUSD <= 0 {
			baseUSD = ov.def.BasePrice
		}
		if ov.ic.Currency != "" && ov.ic.Currency != resCcy {
			baseUSD = ConvertCurrencyFX(ws, baseUSD, ov.ic.Currency, resCcy)
		}
		if baseUSD < 100_000 {
			baseUSD = 100_000
		}
		gc.Vehicles = append(gc.Vehicles, VehicleRecord{
			ID:           fmt.Sprintf("veh_%d", gc.NextSeq),
			ItemEntityID: ov.entID,
			ItemID:       ov.ic.DefID,
			Kind:         ov.kind,
			Condition:    100.0,
			TuningTier:   0,
			PurchaseTick: ov.ic.AcquiredTick,
			BaseValueUSD: baseUSD,
		})
		existingByItem[ov.entID] = true
		changed = true
	}

	if changed && (hasGC || len(gc.Vehicles) > 0) {
		_ = kernel.SetComponent(actor, comps, CompGarage, gc)
	}
	return gc, changed
}

// FindGarageVehicle returns the index and pointer copy for vehicleID in gc.
func FindGarageVehicle(gc GarageComponent, vehicleID string) (int, VehicleRecord, bool) {
	for i, v := range gc.Vehicles {
		if v.ID == vehicleID {
			return i, v, true
		}
	}
	return -1, VehicleRecord{}, false
}

// EstimateVehicleCurrentValueUSD returns the condition-adjusted depreciated (or appreciated collector)
// market value of v in reserve USD minor units at currentTick.
func EstimateVehicleCurrentValueUSD(v VehicleRecord, currentTick kernel.Tick) kernel.Amount {
	base := v.BaseValueUSD
	if base <= 0 {
		base = 500_000
	}
	months := int64(0)
	if currentTick > v.PurchaseTick {
		months = int64(currentTick - v.PurchaseTick)
	}
	var val float64
	if v.Kind == VehicleKindCollector {
		app := kernel.Clamp(v.ClassicAppreciation, 0, 1.50)
		val = float64(base) * (1.0 + app)
	} else {
		depRate := 0.012
		if v.Kind == VehicleKindMotorbike {
			depRate = 0.011
		}
		factor := math.Pow(1.0-depRate, float64(months))
		if factor < 0.22 {
			factor = 0.22
		}
		val = float64(base) * factor
	}
	// Condition adjustment: 0.40 at condition 0 .. 1.00 at condition 100.
	cond := kernel.Clamp(v.Condition, 0, 100)
	condFactor := 0.40 + 0.60*(cond/100.0)
	// Modest aftermarket tuning value retention (+6% per tier, capped at tier 3).
	tuneTier := min(max(v.TuningTier, 0), MaxVehicleTuningTier)
	tuneFactor := 1.0 + 0.06*float64(tuneTier)
	res := kernel.Amount(math.Round(val * condFactor * tuneFactor))
	if res < 10_000 {
		res = 10_000
	}
	return res
}

// EstimateVehicleTradeInValueUSD returns the deterministic 65% condition-adjusted trade-in credit
// in USD minor units using 128-bit kernel.MulDiv.
func EstimateVehicleTradeInValueUSD(v VehicleRecord, currentTick kernel.Tick) kernel.Amount {
	curVal := EstimateVehicleCurrentValueUSD(v, currentTick)
	credit, err := kernel.MulDiv(curVal, TradeInCreditBps, 10_000)
	if err != nil || credit < 5_000 {
		return 5_000
	}
	return credit
}

// GarageMonthlyStorageUpkeepUSD returns soft-capped monthly garage storage/insurance overhead
// for collections with >1 vehicle (first vehicle is covered by standard item upkeep).
func GarageMonthlyStorageUpkeepUSD(gc GarageComponent) kernel.Amount {
	n := len(gc.Vehicles)
	if n <= 1 {
		return 0
	}
	extra := int64(n - 1)
	// Progressive but soft-capped: $85/mo per extra slot for slots 2..6, $60/mo above that, capped at $1,600/mo.
	var total kernel.Amount
	if extra <= 5 {
		total = kernel.Amount(extra * 8_500)
	} else {
		total = kernel.Amount(5*8_500 + (extra-5)*6_000)
	}
	for _, v := range gc.Vehicles {
		if v.Kind == VehicleKindCollector {
			total += 12_000 // climate-controlled collector bay insurance
		}
	}
	if total > 250_000 {
		total = 250_000 // hard monthly storage cap ($2,500/mo)
	}
	return total
}

// VehicleTuneCostUSD computes the deterministic aftermarket tuning upgrade cost to targetTier (1..3).
func VehicleTuneCostUSD(v VehicleRecord, targetTier int) kernel.Amount {
	if targetTier < 1 || targetTier > MaxVehicleTuningTier {
		return 0
	}
	base := v.BaseValueUSD
	if base < 300_000 {
		base = 300_000
	}
	bps := int64(800) // Tier 1: 8%
	switch targetTier {
	case 2:
		bps = 1400 // Tier 2: 14%
	case 3:
		bps = 2200 // Tier 3: 22%
	}
	cost, err := kernel.MulDiv(base, bps, 10_000)
	if err != nil {
		return 150_000
	}
	if cost < 80_000 {
		cost = 80_000
	}
	if cost > 15_000_000 {
		cost = 15_000_000 // cap tuning cost at $150k even for hypercars
	}
	return cost
}

// VehicleMaintainCostUSD computes the deterministic workshop restoration cost to bring Condition to 100.
func VehicleMaintainCostUSD(v VehicleRecord) kernel.Amount {
	missing := kernel.Clamp(100.0-v.Condition, 0, 100)
	if missing <= 0.5 {
		return 0
	}
	base := v.BaseValueUSD
	if base < 250_000 {
		base = 250_000
	}
	// Up to 12% of base value for a full 100-point restoration, capped at $25,000.
	bps := int64(math.Round(missing * 12.0)) // 100 missing => 1200 bps (12%)
	cost, err := kernel.MulDiv(base, bps, 10_000)
	if err != nil {
		return 25_000
	}
	if cost < 15_000 {
		cost = 15_000
	}
	if cost > 2_500_000 {
		cost = 2_500_000
	}
	return cost
}

// CircuitRaceSpec defines entry fee, purse ceiling, condition wear, and win probability inputs for legal circuit racing.
type CircuitRaceSpec struct {
	Tier             string
	EntryFeeUSD      kernel.Amount
	MinTuningTier    int
	MinCondition     float64
	WinPurseUSD      kernel.Amount
	PodiumPurseUSD   kernel.Amount
	ConditionWear    float64
	BaseWinOdds      float64
	BasePodiumOdds   float64
	RepRewardWin     float64
	StressDeltaTrack float64
}

// LookupCircuitRaceSpec returns deterministic parameters for amateur or pro legal circuit racing.
func LookupCircuitRaceSpec(tier string) (CircuitRaceSpec, bool) {
	switch tier {
	case RaceTierAmateur:
		return CircuitRaceSpec{
			Tier:             RaceTierAmateur,
			EntryFeeUSD:      120_000, // $1,200 track weekend entry
			MinTuningTier:    0,
			MinCondition:     35,
			WinPurseUSD:      280_000, // $2,800 bounded winner purse
			PodiumPurseUSD:   130_000, // $1,300 podium purse
			ConditionWear:    9.0,
			BaseWinOdds:      0.16,
			BasePodiumOdds:   0.38,
			RepRewardWin:     1.5,
			StressDeltaTrack: -1.5, // legal motorsport hobby outlet
		}, true
	case RaceTierPro:
		return CircuitRaceSpec{
			Tier:             RaceTierPro,
			EntryFeeUSD:      650_000, // $6,500 pro GT/superbike event fee
			MinTuningTier:    2,
			MinCondition:     55,
			WinPurseUSD:      1_650_000, // $16,500 bounded pro purse (never infinite-money exploitable)
			PodiumPurseUSD:   700_000,   // $7,000 podium purse
			ConditionWear:    14.0,
			BaseWinOdds:      0.12,
			BasePodiumOdds:   0.30,
			RepRewardWin:     3.0,
			StressDeltaTrack: 1.0,
		}, true
	default:
		return CircuitRaceSpec{}, false
	}
}

// ComputeCircuitRaceOdds computes deterministic win and podium probabilities given vehicle & driver state.
func ComputeCircuitRaceOdds(spec CircuitRaceSpec, v VehicleRecord, physique, luck float64) (winOdds, podiumOdds float64) {
	tuneBonus := float64(min(max(v.TuningTier, 0), MaxVehicleTuningTier)) * 0.045
	condBonus := (kernel.Clamp(v.Condition, 0, 100) - 70.0) * 0.0015
	vehTierBonus := 0.0
	switch v.ItemID {
	case "sports_coupe":
		vehTierBonus = 0.04
	case "hypercar":
		vehTierBonus = 0.08
	case "classic_collector_car":
		vehTierBonus = 0.03
	}
	physBonus := (kernel.Clamp(physique, 1, 20) - 10.0) * 0.008
	luckBonus := (kernel.Clamp(luck, 1, 20) - 10.0) * 0.004
	expBonus := math.Min(0.06, float64(v.RacesEntered)*0.006)
	delta := tuneBonus + condBonus + vehTierBonus + physBonus + luckBonus + expBonus
	winOdds = kernel.Clamp(spec.BaseWinOdds+delta, 0.05, 0.42)
	podiumOdds = kernel.Clamp(spec.BasePodiumOdds+delta*1.25, winOdds+0.08, 0.68)
	return winOdds, podiumOdds
}

// ComputeStreetRaceProfile computes deterministic win odds, police bust risk, and crash injury risk for underground racing.
func ComputeStreetRaceProfile(v VehicleRecord, physique, heat, luck float64) (winOdds, bustRisk, crashRisk float64) {
	tuneBonus := float64(min(max(v.TuningTier, 0), MaxVehicleTuningTier)) * 0.06
	condPenalty := 0.0
	if v.Condition < 65 {
		condPenalty = (65.0 - v.Condition) * 0.003
	}
	vehBonus := 0.0
	switch v.ItemID {
	case "sports_coupe":
		vehBonus = 0.05
	case "hypercar":
		vehBonus = 0.08
	}
	skillDelta := (kernel.Clamp(physique, 1, 20)-10.0)*0.009 + (kernel.Clamp(luck, 1, 20)-10.0)*0.005
	winOdds = kernel.Clamp(0.42+tuneBonus+vehBonus+skillDelta-condPenalty, 0.15, 0.65)
	bustRisk = kernel.Clamp(0.14+kernel.Clamp(heat, 0, 100)*0.0035, 0.12, 0.55)
	crashRisk = kernel.Clamp(0.08+condPenalty*1.4+float64(v.TuningTier)*0.015, 0.06, 0.35)
	return winOdds, bustRisk, crashRisk
}

// GamblingProfileSpec describes an abstract regulated gambling session with strictly negative EV.
type GamblingProfileSpec struct {
	ID              string
	HouseEdgePct    float64 // 2.0, 5.0, 8.0 (strictly negative player EV: -2%, -5%, -8%)
	ExpectedROI     float64 // -0.02, -0.05, -0.08
	MinStakeUSD     kernel.Amount
	MaxStakeUSD     kernel.Amount
	WinOdds         float64 // probability of positive net payout
	CompulsionDelta float64 // baseline compulsion risk increase per session
}

// LookupGamblingProfile returns the canonical strictly negative-EV gambling profile.
func LookupGamblingProfile(profileID string) (GamblingProfileSpec, bool) {
	switch profileID {
	case GambleProfileTableLowEdge:
		return GamblingProfileSpec{
			ID:              GambleProfileTableLowEdge,
			HouseEdgePct:    2.0,
			ExpectedROI:     -0.02, // 49% win 2.0x gross => E[gross] = 0.98 => EV = -2.0%
			MinStakeUSD:     2_500, // $25
			MaxStakeUSD:     500_000,
			WinOdds:         0.49,
			CompulsionDelta: 3.5,
		}, true
	case GambleProfileSlotsStandard:
		return GamblingProfileSpec{
			ID:              GambleProfileSlotsStandard,
			HouseEdgePct:    5.0,
			ExpectedROI:     -0.05, // E[gross] = 0.22*1.2 + 0.08*3.0 + 0.018*10.0 + 0.002*133.0 = 0.95 => EV = -5.0%
			MinStakeUSD:     1_000, // $10
			MaxStakeUSD:     250_000,
			WinOdds:         0.32,
			CompulsionDelta: 5.5,
		}, true
	case GambleProfileHighRoller:
		return GamblingProfileSpec{
			ID:              GambleProfileHighRoller,
			HouseEdgePct:    8.0,
			ExpectedROI:     -0.08, // 46% win 2.0x gross => E[gross] = 0.92 => EV = -8.0%
			MinStakeUSD:     100_000,
			MaxStakeUSD:     5_000_000,
			WinOdds:         0.46,
			CompulsionDelta: 8.0,
		}, true
	default:
		return GamblingProfileSpec{}, false
	}
}

// ResolveGamblingPayout resolves one abstract gambling session deterministically from uniform u in [0, 1).
// Returns grossReturnMinor (0 on loss; >= stake on win) using exact 128-bit MulDiv.
// Mathematical expectation E[(grossReturn - stake) / stake] == spec.ExpectedROI strictly < 0.
func ResolveGamblingPayout(profileID string, stake kernel.Amount, u float64) (grossReturn kernel.Amount, won bool) {
	if stake <= 0 {
		return 0, false
	}
	u = kernel.Clamp(u, 0, 0.999999999999)
	switch profileID {
	case GambleProfileTableLowEdge:
		// 49% chance to double stake (gross = 2.0x stake) => E[gross] = 0.98 * stake (EV = -2%).
		if u < 0.49 {
			g, err := kernel.MulDiv(stake, 2, 1)
			if err != nil {
				return stake, true
			}
			return g, true
		}
		return 0, false
	case GambleProfileSlotsStandard:
		// Multi-tier slots return table:
		//   [0.000, 0.002): 133.0x (0.002 * 133.0 = 0.266)
		//   [0.002, 0.020):  10.0x (0.018 *  10.0 = 0.180)
		//   [0.020, 0.100):   3.0x (0.080 *   3.0 = 0.240)
		//   [0.100, 0.320):   1.2x (0.220 *   1.2 = 0.264)
		//   [0.320, 1.000):   0.0x
		// Total E[gross] = 0.266 + 0.180 + 0.240 + 0.264 = 0.950 * stake (EV = -5.0% exact).
		var num, den int64
		switch {
		case u < 0.002:
			num, den = 133, 1
		case u < 0.020:
			num, den = 10, 1
		case u < 0.100:
			num, den = 3, 1
		case u < 0.320:
			num, den = 12, 10
		default:
			return 0, false
		}
		g, err := kernel.MulDiv(stake, num, den)
		if err != nil {
			return stake, true
		}
		return g, g > 0
	case GambleProfileHighRoller:
		// 46% chance to double stake (gross = 2.0x stake) => E[gross] = 0.92 * stake (EV = -8%).
		if u < 0.46 {
			g, err := kernel.MulDiv(stake, 2, 1)
			if err != nil {
				return stake, true
			}
			return g, true
		}
		return 0, false
	default:
		return 0, false
	}
}

// ComputeGamblingCompulsionDelta calculates the monthly behavioral compulsion risk escalation for a session.
// Note: Gambling NEVER grants positive stress relief (stress delta is strictly >= 0).
func ComputeGamblingCompulsionDelta(spec GamblingProfileSpec, stakeUSD, netWorthUSD kernel.Amount, sessionsThisMonth int, won bool) (riskDelta, stressDelta float64) {
	riskDelta = spec.CompulsionDelta
	if sessionsThisMonth >= 3 {
		riskDelta += float64(sessionsThisMonth-2) * 2.5
	}
	if netWorthUSD > 0 {
		ratio := float64(stakeUSD) / float64(max(netWorthUSD, 100_000))
		if ratio >= 0.05 {
			riskDelta += math.Min(12.0, ratio*40.0)
		}
	}
	// Strictly zero positive stress buffs: winning gives 0 stress change; losing adds real stress.
	if !won {
		stressDelta = 1.5 + math.Min(4.0, spec.HouseEdgePct*0.35)
		if sessionsThisMonth >= 3 {
			stressDelta += 1.0
		}
	}
	return riskDelta, stressDelta
}
