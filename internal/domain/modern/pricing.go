package modern

import (
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Canonical healthcare funding regimes used by PPP insurance pricing and medical copays.
const (
	HealthcareRegimeUniversal     = "universal"
	HealthcareRegimeMixedEmployer = "mixed_employer"
	HealthcareRegimeOutOfPocket   = "out_of_pocket"
)

// ItemAggregateEffects summarizes active deduplicated functional capabilities across
// an actor's live, paid items and recurring subscriptions.
type ItemAggregateEffects struct {
	StudyRateBonus        float64
	WorkPerfMonthly       float64
	FreelanceYieldBonus   float64
	RemoteInterviewAdd    float64
	CommuteBWSave         int
	RemoteBWSave          int
	DomesticBWSave        int
	AmbientStressOffset   float64 // strictly clamped within [MaxItemStressModifier, 0.0]
	FoodLivingDiscount    float64
	UtilLivingDiscount    float64
	MedicalCostDiscount   float64
	HealthRegenMonthly    float64
	FriendDecayDiscount   float64
	ResearchOddsBonus     float64
	NetworkingBonus       float64
	StartupCostDiscount   float64
	AuditPenaltyDiscount  float64
	HobbySpeedBonus       float64
	HobbySpeedByDomain    map[string]float64
	InjuryRiskLogOdds     float64
	CrimeHazardDiscount   float64
	WealthYieldBonusBps   int64
	TravelLDRStressExempt bool
	HasRemoteReady        bool
	HasVehicle            bool
	HasProGear            bool
	HasActiveCommute      bool
	HasErgonomicSetup     bool
	HasConnectedMobile    bool
	HasEVDrivetrain       bool
	HasHomeCooking        bool
	HasGridResilient      bool
	HasClimateControlled  bool
	HasStatus             bool
	HasTransitPass        bool
	HasFitnessGear        bool
	HasArtsGear           bool
	HasMakerGear          bool
	HasHomeMedical        bool
	HasAssistiveMobility  bool
	HasAssistiveHearing   bool
	HasAssistiveVision    bool
	HasAssistiveAAC       bool
}

// HobbySpeedMultiplier returns the clamped skill-gain multiplier (1.0..1.35) for a hobby domain and discipline.
func (e ItemAggregateEffects) HobbySpeedMultiplier(domain, discipline string) float64 {
	bonus := 0.0
	if len(e.HobbySpeedByDomain) > 0 {
		if domain != "" {
			bonus += e.HobbySpeedByDomain[domain]
		}
		if discipline != "" && discipline != domain {
			bonus += e.HobbySpeedByDomain[discipline]
		}
	}
	return 1.0 + clampApt(bonus, 0.0, 0.35)
}

// CountryHealthcareRegime classifies national healthcare financing into universal,
// mixed employer-linked, or primarily out-of-pocket regimes via the country health financing table.
func CountryHealthcareRegime(iso3 string, gdpPerCapitaUSD int64) string {
	prof := HealthProfileForISO(strings.ToUpper(strings.TrimSpace(iso3)), "", float64(gdpPerCapitaUSD), 75)
	return HealthRegimePricingTier(prof.Regime)
}

// HardwareImportMult returns VAT/sales-tax/import-tariff price multipliers for globally
// traded physical hardware based on Core-6 empirical schedules and 186-country income tiers.
func HardwareImportMult(iso3, slot string, tags []string, gdpPerCapitaUSD int64) float64 {
	isVehicle := slices.Contains(tags, "vehicle")
	isUtility := slot == "utility"

	switch iso3 {
	case "USA":
		return 1.08
	case "DEU":
		return 1.19
	case "JPN":
		return 1.10
	case "SGP":
		if isVehicle {
			return 2.40
		}
		return 1.09
	case "TUR":
		if isVehicle {
			return 1.55
		}
		return 1.24
	case "NGA":
		if isUtility {
			return 1.12
		}
		return 1.18
	case "FRA", "ITA", "ESP", "NLD", "BEL", "AUT", "POL", "SWE", "NOR", "DNK", "FIN", "PRT", "IRL", "CZE", "GRC":
		return 1.21
	}

	if gdpPerCapitaUSD >= 22_000 {
		return 1.10
	}
	if gdpPerCapitaUSD >= 7_000 {
		if isVehicle {
			return 1.32
		}
		return 1.18
	}
	return 1.20
}

// PPPScale computes Balassa-Samuelson local Purchasing Power Parity wage/CoL scaling in [0.12, 1.40].
func PPPScale(city *CityComponent, cc *CountryComponent, usCPI, fx float64) float64 {
	return pppScaleWithRedenom(city, cc, usCPI, fx, 1.0)
}

// ScaleUSD2026LocalPPP scales a 2026 USD minor-unit service/ritual cost into local currency
// using US CPI, live FX, and local PPPScale (UP-17).
func ScaleUSD2026LocalPPP(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	city *CityComponent,
	cc *CountryComponent,
	baseUSDMinor kernel.Amount,
) kernel.Amount {
	if baseUSDMinor <= 0 {
		return 0
	}
	usCPI := usCPIIndexFromState(ws, comps)
	fx := 1.0
	redenom := 1.0
	if cc != nil && ws != nil {
		if ws.Ledger != nil && ws.Ledger.FXRates[cc.Currency] > 0 {
			fx = ws.Ledger.FXRates[cc.Currency]
		}
		if ws.RedenomFactor != nil && ws.RedenomFactor[cc.Currency] > 0 {
			redenom = ws.RedenomFactor[cc.Currency]
		}
	}
	ppp := pppScaleWithRedenom(city, cc, usCPI, fx, redenom)
	return roundNonZeroAmount(float64(baseUSDMinor) * usCPI * fx * ppp)
}

func pppScaleWithRedenom(city *CityComponent, cc *CountryComponent, usCPI, fx, redenom float64) float64 {
	if city == nil {
		return 1.0
	}
	if usCPI <= 0 || math.IsNaN(usCPI) || math.IsInf(usCPI, 0) {
		usCPI = 1.0
	}
	if fx <= 0 || math.IsNaN(fx) || math.IsInf(fx, 0) {
		fx = 1.0
	}
	cpi := 1.0
	if cc != nil && cc.CPIIndex > 0 && !math.IsNaN(cc.CPIIndex) && !math.IsInf(cc.CPIIndex, 0) {
		cpi = cc.CPIIndex
	}
	nominalMedian := ScaledNominalAmount(city.MedianFormalWage, cpi, redenom)
	wageUSD := float64(nominalMedian) / fx
	wageAnchor := 600_000.0
	if cc != nil && cc.PPPAnchorMinor > 0 {
		wageAnchor = cc.PPPAnchorMinor
	}
	wageRatio := clampApt(wageUSD/(wageAnchor*usCPI), 0.08, 1.45)
	col := clampApt(city.CostOfLivingMult, 0.30, 1.80)
	return clampApt(0.65*wageRatio+0.35*col, 0.12, 1.40)
}

func usCPIIndexFromState(ws *kernel.WorldState, comps *kernel.ComponentRegistry) float64 {
	return USCPIIndex(ws, comps)
}

func roundNonZeroAmount(raw float64) kernel.Amount {
	if raw <= 0 || math.IsNaN(raw) || math.IsInf(raw, 0) {
		return 0
	}
	amt := kernel.Amount(math.Round(raw))
	if amt < 100 {
		return 100
	}
	return amt
}

// ComputeItemPricing returns localized acquisition price (or 0 for subscriptions whose first
// month upkeep bills immediately) and localized monthly upkeep in cc.Currency minor units.
func ComputeItemPricing(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	city *CityComponent,
	cc *CountryComponent,
	career *CareerComponent,
	def kernel.ItemDef,
	nwUSD kernel.Amount,
) (priceLocal, upkeepLocal kernel.Amount) {
	return ComputeItemPricingWithShock(ws, comps, city, cc, career, def, nwUSD, false)
}

// ComputeItemPricingWithShock computes localized pricing including optional Trade War tariff surcharge
// (+18% on PricingGlobalHardware and PricingRegionalIndexed durables).
func ComputeItemPricingWithShock(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	city *CityComponent,
	cc *CountryComponent,
	career *CareerComponent,
	def kernel.ItemDef,
	nwUSD kernel.Amount,
	tradeWarActive bool,
) (priceLocal, upkeepLocal kernel.Amount) {
	usCPI := usCPIIndexFromState(ws, comps)
	fx := 1.0
	redenom := 1.0
	iso3 := ""
	var gdpPC int64
	if cc != nil {
		iso3 = cc.ISO3
		gdpPC = int64(cc.GDPPerCapitaUSD)
		if ws != nil && ws.Ledger != nil && ws.Ledger.FXRates[cc.Currency] > 0 {
			fx = ws.Ledger.FXRates[cc.Currency]
		}
		if ws != nil && ws.RedenomFactor != nil && ws.RedenomFactor[cc.Currency] > 0 {
			redenom = ws.RedenomFactor[cc.Currency]
		}
	}

	ppp := pppScaleWithRedenom(city, cc, usCPI, fx, redenom)
	surface := def.EffectiveSurface()
	model := def.PricingModel
	if model == "" {
		switch surface {
		case kernel.SurfaceCredential:
			model = kernel.PricingExamFee
		case kernel.SurfaceSubscription:
			model = kernel.PricingLocalPPP
		default:
			model = kernel.PricingGlobalHardware
		}
	}

	switch model {
	case kernel.PricingLocalPPP:
		regMult := 1.0
		effPPP := ppp
		switch def.ID {
		case "health_plan_plus":
			switch CountryHealthcareRegime(iso3, gdpPC) {
			case HealthcareRegimeUniversal:
				regMult = 0.35
			case HealthcareRegimeOutOfPocket:
				// UP-17: prevent low-COL PPP floor from pricing health insurance at 35% of median wage (e.g. Mumbai/Lagos).
				regMult = 0.55
				if city != nil && cc != nil {
					nomMed := ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, redenom)
					wageAnchor := 600_000.0
					if cc.PPPAnchorMinor > 0 {
						wageAnchor = cc.PPPAnchorMinor
					}
					if wageAnchor > 0 && usCPI > 0 && fx > 0 {
						rawWageRatio := (float64(nomMed) / fx) / (wageAnchor * usCPI)
						if rawWageRatio < effPPP {
							effPPP = clampApt(rawWageRatio, 0.03, effPPP)
						}
					}
				}
			case HealthcareRegimeMixedEmployer:
				if career != nil && career.CareerDefID != "" && career.Rung >= 2 {
					regMult = 0.42
				}
			}
		case "basic_health_plan":
			switch CountryHealthcareRegime(iso3, gdpPC) {
			case HealthcareRegimeUniversal:
				regMult = 0.35
			case HealthcareRegimeOutOfPocket:
				regMult = 0.45
				if city != nil && cc != nil {
					nomMed := ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, redenom)
					wageAnchor := 600_000.0
					if cc.PPPAnchorMinor > 0 {
						wageAnchor = cc.PPPAnchorMinor
					}
					if wageAnchor > 0 && usCPI > 0 && fx > 0 {
						rawWageRatio := (float64(nomMed) / fx) / (wageAnchor * usCPI)
						if rawWageRatio < effPPP {
							effPPP = clampApt(rawWageRatio, 0.03, effPPP)
						}
					}
				}
			}
		case "tax_legal_retainer":
			if nwUSD >= 1_000_000_000 { // >= $10M family office tier
				regMult = 2.50
			}
		}
		if surface != kernel.SurfaceSubscription && def.BasePrice > 0 {
			priceLocal = roundNonZeroAmount(float64(def.BasePrice) * usCPI * fx * effPPP * regMult)
		}
		if def.UpkeepPerMonth > 0 {
			upkeepLocal = roundNonZeroAmount(float64(def.UpkeepPerMonth) * usCPI * fx * effPPP * regMult)
		}

	case kernel.PricingExamFee:
		scope := def.ExamFeeScope
		if scope == "" {
			if def.JurisdictionScoped {
				scope = "domestic"
			} else {
				scope = "global"
			}
		}
		if scope == "global" {
			priceLocal = roundNonZeroAmount(float64(def.BasePrice) * usCPI * fx * (0.85 + 0.15*ppp))
		} else {
			priceLocal = roundNonZeroAmount(float64(def.BasePrice) * usCPI * fx * (0.85*ppp + 0.15))
		}
		upkeepLocal = 0

	case kernel.PricingRegionalIndexed:
		hwMult := HardwareImportMult(iso3, def.Slot, def.GrantedTags, gdpPC)
		regScale := 0.55*ppp + 0.45*hwMult
		if surface != kernel.SurfaceSubscription && def.BasePrice > 0 {
			priceLocal = roundNonZeroAmount(float64(def.BasePrice) * usCPI * fx * regScale)
		}
		if def.UpkeepPerMonth > 0 {
			if def.Slot == "transport" || def.Slot == "micro_mobility" {
				upkeepLocal = roundNonZeroAmount(float64(def.UpkeepPerMonth) * usCPI * fx * (0.50*ppp + 0.50*hwMult))
			} else {
				upkeepLocal = roundNonZeroAmount(float64(def.UpkeepPerMonth) * usCPI * fx * ppp)
			}
		}

	case kernel.PricingAssetTier:
		hwMult := HardwareImportMult(iso3, def.Slot, def.GrantedTags, gdpPC)
		if surface != kernel.SurfaceSubscription && def.BasePrice > 0 {
			priceLocal = roundNonZeroAmount(float64(def.BasePrice) * usCPI * fx * hwMult)
		}
		if def.UpkeepPerMonth > 0 {
			upkeepLocal = roundNonZeroAmount(float64(def.UpkeepPerMonth) * usCPI * fx * (0.45*ppp + 0.55*hwMult))
		}

	default: // PricingGlobalHardware
		hwMult := HardwareImportMult(iso3, def.Slot, def.GrantedTags, gdpPC)
		if surface != kernel.SurfaceSubscription && def.BasePrice > 0 {
			priceLocal = roundNonZeroAmount(float64(def.BasePrice) * usCPI * fx * hwMult)
		}
		if def.UpkeepPerMonth > 0 {
			if def.Slot == "transport" || def.Slot == "micro_mobility" {
				upkeepLocal = roundNonZeroAmount(float64(def.UpkeepPerMonth) * usCPI * fx * (0.50*ppp + 0.50*hwMult))
			} else {
				upkeepLocal = roundNonZeroAmount(float64(def.UpkeepPerMonth) * usCPI * fx * ppp)
			}
		}
	}

	if upkeepLocal > 0 && slices.Contains(def.GrantedTags, "ev_drivetrain") && cc != nil && cc.CPIIndex > 1.25 {
		if shielded, err := kernel.MulDiv(upkeepLocal, 85, 100); err == nil && shielded > 0 {
			upkeepLocal = shielded
		}
	}

	if tradeWarActive && priceLocal > 0 && (model == kernel.PricingGlobalHardware || model == kernel.PricingRegionalIndexed) {
		if tariffed, err := kernel.MulDiv(priceLocal, 118, 100); err == nil && tariffed > 0 {
			priceLocal = tariffed
		}
	}

	return priceLocal, upkeepLocal
}

// EstimateItemResaleValue computes age-depreciated resale proceeds for physical durables,
// returning 0 for credentials, subscriptions, or illiquid contracts.
func EstimateItemResaleValue(ic ItemComponent, currentTick kernel.Tick) kernel.Amount {
	if ic.Liquidity <= 0 || ic.PurchasePrice <= 0 {
		return 0
	}
	if ic.Surface == string(kernel.SurfaceCredential) || ic.Surface == string(kernel.SurfaceSubscription) {
		return 0
	}
	months := 0
	if currentTick > ic.AcquiredTick {
		months = int(currentTick - ic.AcquiredTick)
	}
	factor := 1.0
	if ic.AppreciationPerMonth > 0 && months > 0 {
		factor = math.Pow(1.0+ic.AppreciationPerMonth, float64(months))
		if factor > 4.0 {
			factor = 4.0
		}
	} else if ic.DepreciationPerMonth > 0 && ic.DepreciationPerMonth < 1.0 && months > 0 {
		factor = math.Pow(1.0-ic.DepreciationPerMonth, float64(months))
		if factor < 0.15 {
			factor = 0.15
		}
	}
	resale := kernel.Amount(math.Round(float64(ic.PurchasePrice) * ic.Liquidity * factor))
	if ic.IsHeirloom && ic.HeirloomGenCount > 1 {
		if boosted, err := kernel.MulDiv(resale, 10_000+HeirloomResaleBonusBps(ic.HeirloomGenCount), 10_000); err == nil && boosted > 0 {
			resale = boosted
		}
	}
	if resale <= 0 && ic.PurchasePrice > 0 {
		return 1
	}
	return resale
}

func ownsPrimaryHome(ws *kernel.WorldState, comps *kernel.ComponentRegistry, actorID kernel.EntityID) bool {
	if ws == nil || ws.Graph == nil || ws.Entities == nil || comps == nil {
		return false
	}
	found := false
	ws.Graph.ForEachOutgoing(actorID, kernel.RelOwns, func(edge *kernel.Relation) bool {
		propEnt := ws.Entities.Get(edge.To)
		if propEnt == nil || !propEnt.Alive || propEnt.Kind != kernel.KindProperty {
			return true
		}
		if prop, ok, _ := kernel.BorrowComponent[PropertyComponent](propEnt, comps, CompProperty); ok && prop.IsPrimary {
			found = true
			return false
		}
		return true
	})
	return found
}

// AggregateActorItemEffects computes slot-deduplicated, context-gated mechanical effects across
// an actor's owned live paid items, enforcing the global item stress cap [-5.0, 0.0].
func AggregateActorItemEffects(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	cat kernel.WorldCatalog,
	actorID kernel.EntityID,
	city *CityComponent,
	cc *CountryComponent,
	pc *PersonComponent,
	career *CareerComponent,
) ItemAggregateEffects {
	var out ItemAggregateEffects
	if ws == nil || ws.Entities == nil || ws.Graph == nil || comps == nil || cat == nil {
		return out
	}
	if !ws.Graph.HasOutgoingKind(actorID, kernel.RelOwns) {
		return out
	}

	workISO3 := ""
	if cc != nil {
		workISO3 = cc.ISO3
	}
	type activeItem struct {
		entID kernel.EntityID
		ic    ItemComponent
		def   kernel.ItemDef
	}
	var (
		activeCreds    []string
		loadedCredTags bool
		bestBySlot     map[string]activeItem
		unslotted      []activeItem
	)

	ws.Graph.ForEachOutgoing(actorID, kernel.RelOwns, func(edge *kernel.Relation) bool {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive || ent.Kind != kernel.KindItem {
			return true
		}
		ic, ok, _ := kernel.BorrowComponent[ItemComponent](ent, comps, CompItem)
		if !ok || !ic.IsActivePaid() {
			return true
		}
		def, hasDef := cat.ItemDef(ic.DefID)
		if !hasDef {
			return true
		}
		if def.JurisdictionScoped && cc != nil && cc.ISO3 != "" && ic.JurisdictionISO3 != "" && !EvaluateLicenseReciprocity(ic.JurisdictionISO3, cc.ISO3, def.ID).AutomaticRecognition {
			return true
		}
		if def.EffectiveSurface() == kernel.SurfaceStore && workISO3 != "" && len(def.RequiredCredTags) > 0 {
			if !loadedCredTags {
				activeCreds = ActiveCredTags(ws, comps, cat, ws.Entities.Get(actorID), workISO3)
				loadedCredTags = true
			}
			for _, reqTag := range def.RequiredCredTags {
				if !slices.Contains(activeCreds, reqTag) {
					return true
				}
			}
		}
		cand := activeItem{entID: ent.ID, ic: *ic, def: def}
		if def.Slot != "" {
			if bestBySlot == nil {
				bestBySlot = make(map[string]activeItem, 4)
			}
			if prev, exists := bestBySlot[def.Slot]; exists {
				if def.BasePrice < prev.def.BasePrice ||
					(def.BasePrice == prev.def.BasePrice && (ic.AcquiredTick < prev.ic.AcquiredTick ||
						(ic.AcquiredTick == prev.ic.AcquiredTick && ent.ID < prev.entID))) {
					return true
				}
			}
			bestBySlot[def.Slot] = cand
		} else {
			unslotted = append(unslotted, cand)
		}
		return true
	})
	if len(bestBySlot) == 0 && len(unslotted) == 0 {
		return out
	}

	var slotKeys []string
	if len(bestBySlot) > 0 {
		slotKeys = make([]string, 0, len(bestBySlot))
		for k := range bestBySlot {
			slotKeys = append(slotKeys, k)
		}
		slices.Sort(slotKeys)
	}

	selected := make([]activeItem, 0, len(slotKeys)+len(unslotted))
	for _, k := range slotKeys {
		selected = append(selected, bestBySlot[k])
	}
	selected = append(selected, unslotted...)

	countryStability := 100.0
	var countryID kernel.EntityID
	if pc != nil && pc.ResidenceCountryID != 0 {
		countryID = pc.ResidenceCountryID
	} else if city != nil && city.CountryID != 0 {
		countryID = city.CountryID
	}
	if countryID != 0 {
		if cEnt := ws.Entities.Get(countryID); cEnt != nil && cEnt.BaseStats != nil {
			if stab, ok := cEnt.BaseStats["modern:stat:stability"]; ok {
				countryStability = stab
			}
		}
	}

	hasPrimary := ownsPrimaryHome(ws, comps, actorID)
	highOutageGrid := cc != nil && (countryStability < 62 || cc.GDPPerCapitaUSD < 10_000)
	denseTransitHub := city != nil && city.Population >= 5_000_000 && cc != nil && cc.GDPPerCapitaUSD >= 30_000
	extremeClimate := (cc != nil && cc.GDPPerCapitaUSD < 15_000) || (ws.Clock.Tick%12 >= 5 && ws.Clock.Tick%12 <= 7)
	hasActiveSportsHobby := false
	if actorEnt := ws.Entities.Get(actorID); actorEnt != nil {
		if hob, okH, _ := kernel.GetComponent[HobbiesComponent](actorEnt, comps, CompHobbies); okH {
			for _, hr := range hob.Hobbies {
				if hr.Active && !hr.InjuryPaused && hr.Domain == HobbyDomainSports {
					hasActiveSportsHobby = true
					break
				}
			}
		}
	}

	for _, item := range selected {
		def := item.def
		ef := def.Effects
		out.StudyRateBonus += ef.StudyRateBonus
		out.WorkPerfMonthly += ef.WorkPerfMonthly
		out.FreelanceYieldBonus += ef.FreelanceYieldBonus
		out.RemoteInterviewAdd += ef.RemoteInterviewAdd
		out.RemoteBWSave += ef.RemoteBWSave
		out.DomesticBWSave += ef.DomesticBWSave
		out.FoodLivingDiscount += ef.FoodLivingDiscount
		out.HealthRegenMonthly += ef.HealthRegenMonthly
		out.FriendDecayDiscount += ef.FriendDecayDiscount
		out.ResearchOddsBonus += ef.ResearchOddsBonus
		out.NetworkingBonus += ef.NetworkingBonus
		out.StartupCostDiscount += ef.StartupCostDiscount
		out.AuditPenaltyDiscount += ef.AuditPenaltyDiscount
		if ef.CrimeHazardDiscount > out.CrimeHazardDiscount {
			out.CrimeHazardDiscount = ef.CrimeHazardDiscount
		}
		if ef.TravelLDRStressExempt {
			out.TravelLDRStressExempt = true
		}
		if ef.WealthYieldBonusBps > out.WealthYieldBonusBps {
			out.WealthYieldBonusBps = ef.WealthYieldBonusBps
		}
		out.HobbySpeedBonus += ef.HobbySpeedBonus
		if ef.HobbySpeedBonus > 0 {
			if out.HobbySpeedByDomain == nil {
				out.HobbySpeedByDomain = make(map[string]float64)
			}
			if len(ef.HobbyDomains) == 0 {
				for _, d := range []string{HobbyDomainSports, HobbyDomainArts, HobbyDomainTech, HobbyDomainCivicLifestyle} {
					out.HobbySpeedByDomain[d] += ef.HobbySpeedBonus
				}
			} else {
				hasDom := make(map[string]bool)
				for _, k := range ef.HobbyDomains {
					if k == HobbyDomainSports || k == HobbyDomainArts || k == HobbyDomainTech || k == HobbyDomainCivicLifestyle {
						hasDom[k] = true
					}
				}
				for _, k := range ef.HobbyDomains {
					if sp, okSp := HobbySpecFor(k); okSp && hasDom[sp.Domain] {
						continue
					}
					out.HobbySpeedByDomain[k] += ef.HobbySpeedBonus
				}
			}
		}
		out.InjuryRiskLogOdds += ef.InjuryRiskLogOdds

		if ef.MedicalCostDiscount > out.MedicalCostDiscount {
			out.MedicalCostDiscount = ef.MedicalCostDiscount
		}
		if ef.CommuteBWSave > 0 {
			save := ef.CommuteBWSave
			if denseTransitHub && slices.Contains(def.GrantedTags, "vehicle") {
				save = max(1, save/2)
			}
			out.CommuteBWSave += save
		}

		if def.ID == "solar_backup" {
			if highOutageGrid {
				out.UtilLivingDiscount += 0.12
			} else if hasPrimary {
				out.UtilLivingDiscount += 0.10
			} else {
				out.UtilLivingDiscount += ef.UtilLivingDiscount
			}
		} else {
			out.UtilLivingDiscount += ef.UtilLivingDiscount
		}

		if ef.AmbientStressOffset < 0 {
			active := false
			switch ef.AmbientStressCond {
			case "":
				active = true
			case "onsite_job":
				active = career != nil && career.CareerDefID != "" && career.RemoteTier == RemoteOnsite
			case "high_bw_work":
				active = pc != nil && pc.BandwidthUsed >= 50 && ((career != nil && career.CareerDefID != "") || pc.EnrolledDegree != "")
			case "high_outage_grid":
				active = highOutageGrid
			case "extreme_climate":
				active = extremeClimate
			case "active_sports_hobby":
				active = hasActiveSportsHobby
			}
			if active {
				out.AmbientStressOffset += ef.AmbientStressOffset
			}
		}

		for _, tg := range def.GrantedTags {
			switch tg {
			case "remote_ready":
				out.HasRemoteReady = true
			case "vehicle":
				out.HasVehicle = true
			case "pro_gear":
				out.HasProGear = true
			case "active_commute":
				out.HasActiveCommute = true
			case "ergonomic_setup":
				out.HasErgonomicSetup = true
			case "connected_mobile":
				out.HasConnectedMobile = true
			case "ev_drivetrain":
				out.HasEVDrivetrain = true
			case "home_cooking":
				out.HasHomeCooking = true
			case "grid_resilient":
				out.HasGridResilient = true
			case "climate_controlled":
				out.HasClimateControlled = true
			case "status":
				out.HasStatus = true
			case "transit_pass":
				out.HasTransitPass = true
			case "fitness_gear":
				out.HasFitnessGear = true
			case "arts_gear":
				out.HasArtsGear = true
			case "maker_gear":
				out.HasMakerGear = true
			case "home_medical":
				out.HasHomeMedical = true
			case TagAssistiveMobility:
				out.HasAssistiveMobility = true
			case TagAssistiveHearing:
				out.HasAssistiveHearing = true
			case TagAssistiveVision:
				out.HasAssistiveVision = true
			case TagAssistiveAAC:
				out.HasAssistiveAAC = true
			}
		}
	}

	if out.CommuteBWSave > 5 {
		out.CommuteBWSave = 5
	}
	if out.DomesticBWSave > 8 {
		out.DomesticBWSave = 8
	}
	if out.WealthYieldBonusBps > 250 {
		out.WealthYieldBonusBps = 250
	}

	out.AmbientStressOffset = clampApt(out.AmbientStressOffset, MaxItemStressModifier, 0.0)
	out.FoodLivingDiscount = clampApt(out.FoodLivingDiscount, 0.0, 0.25)
	out.UtilLivingDiscount = clampApt(out.UtilLivingDiscount, 0.0, 0.25)
	out.MedicalCostDiscount = clampApt(out.MedicalCostDiscount, 0.0, 0.85)
	out.FriendDecayDiscount = clampApt(out.FriendDecayDiscount, 0.0, 0.50)
	out.CrimeHazardDiscount = clampApt(out.CrimeHazardDiscount, 0.0, 0.85)
	out.InjuryRiskLogOdds = clampApt(out.InjuryRiskLogOdds, -0.80, 0.80)
	return out
}

// EnergyShockVehicleUpkeepScale returns rational vehicle upkeep surge factors during an active
// ShockEnergy regime (+35% ICE fuel shock, mitigated to +5% on ev_drivetrain vehicles).
func EnergyShockVehicleUpkeepScale(ws *kernel.WorldState, comps *kernel.ComponentRegistry, countryID kernel.EntityID, grantedTags []string) (num, den int64) {
	if !slices.Contains(grantedTags, "vehicle") {
		return 1, 1
	}
	_, mr, ok := FindMacroRegime(ws, comps)
	if !ok {
		return 1, 1
	}
	if _, has := HasActiveShock(mr, ShockEnergy, countryID); !has {
		return 1, 1
	}
	if slices.Contains(grantedTags, "ev_drivetrain") {
		return 105, 100
	}
	return 135, 100
}

// PrivateJetUpkeepScale grants a -30% pilot-owner crew cost discount on private_jet
// upkeep when the actor holds an active atpl_pilot credential tag.
func PrivateJetUpkeepScale(ws *kernel.WorldState, actorID kernel.EntityID, itemDefID string) (num, den int64) {
	if itemDefID != "private_jet" || ws == nil || ws.Entities == nil {
		return 1, 1
	}
	actor := ws.Entities.Get(actorID)
	if actor == nil || !actor.Tags["atpl_pilot"] {
		return 1, 1
	}
	return 70, 100
}

// EstimateMonthlyItemUpkeep computes total localized monthly upkeep across live paid owned items
// and active subscriptions converted into cc.Currency minor units.
func EstimateMonthlyItemUpkeep(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	cat kernel.WorldCatalog,
	actorID kernel.EntityID,
	city *CityComponent,
	cc *CountryComponent,
	career *CareerComponent,
	nwUSD kernel.Amount,
) kernel.Amount {
	if ws == nil || ws.Entities == nil || ws.Graph == nil || comps == nil {
		return 0
	}
	var resCountryID kernel.EntityID
	if actorEnt := ws.Entities.Get(actorID); actorEnt != nil {
		if pc, okP, _ := kernel.GetComponent[PersonComponent](actorEnt, comps, CompPerson); okP && pc.ResidenceCountryID != 0 {
			resCountryID = pc.ResidenceCountryID
		}
	}
	if resCountryID == 0 && city != nil {
		resCountryID = city.CountryID
	}
	targetCcy := kernel.ReserveCurrency
	if cc != nil && cc.Currency != "" {
		targetCcy = cc.Currency
	}
	var total kernel.Amount
	for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive || ent.Kind != kernel.KindItem {
			continue
		}
		ic, ok, _ := kernel.GetComponent[ItemComponent](ent, comps, CompItem)
		if !ok || !ic.IsActivePaid() {
			continue
		}
		upkeep := ic.UpkeepMonthly
		ccy := ic.Currency
		if cat != nil {
			if def, exists := cat.ItemDef(ic.DefID); exists {
				_, up := ComputeItemPricing(ws, comps, city, cc, career, def, nwUSD)
				if num, den := EnergyShockVehicleUpkeepScale(ws, comps, resCountryID, def.GrantedTags); num != den && up > 0 {
					if adj, errAdj := kernel.MulDiv(up, num, den); errAdj == nil && adj > 0 {
						up = adj
					}
				}
				if num, den := PrivateJetUpkeepScale(ws, actorID, def.ID); num != den && up > 0 {
					if adj, errAdj := kernel.MulDiv(up, num, den); errAdj == nil && adj > 0 {
						up = adj
					}
				}
				upkeep = up
				ccy = targetCcy
			}
		}
		if upkeep <= 0 {
			continue
		}
		total += ConvertCurrencyFX(ws, upkeep, ccy, targetCcy)
	}
	return total
}

var knownNonJurisdictionItemTags = []string{
	"remote_ready",
	"pro_gear",
	"vehicle",
	"active_commute",
	"ergonomic_setup",
	"connected_mobile",
	"ev_drivetrain",
	"home_cooking",
	"grid_resilient",
	"climate_controlled",
	"executive_polish",
	"status",
	"insured",
	"basic_insured",
	"leadership",
	"retained_counsel",
	"property_insured",
	"term_life_insured",
	"certified_tech",
	"finance_certified",
	"cpa_certified",
	"pmp_certified",
	"trade_certified",
	"board_specialist",
	"fitness_gear",
	"arts_gear",
	"maker_gear",
	"transit_pass",
	"chauffeur_driven",
	"health_wellness",
	"home_security",
	"biometric_sleep",
	"home_medical",
	"ev_charging",
	"appreciating_collectible",
	"fine_watches",
	"wine_cellar",
	"blue_chip_art",
	"classic_car",
	"marine_vessel",
	"private_aviation",
	"gym_club",
	"personal_trainer",
	"domestic_staff",
	"concierge_medicine",
	"private_security",
	"wealth_manager",
}

// RebuildActorItemTags recomputes all non-jurisdictional item/subscription/cert tags on actor.Tags
// deterministically from live, paid owned items, eliminating sell-time tag leaks and unpaid buffs.
func RebuildActorItemTags(ws *kernel.WorldState, comps *kernel.ComponentRegistry, cat kernel.WorldCatalog, actor *kernel.Entity) {
	if ws == nil || ws.Entities == nil || ws.Graph == nil || actor == nil {
		return
	}
	if actor.Tags == nil {
		actor.Tags = make(map[string]bool)
	}
	for _, t := range knownNonJurisdictionItemTags {
		delete(actor.Tags, t)
	}
	if cat != nil {
		for _, id := range ws.Entities.ByKind(kernel.KindItem) {
			itEnt := ws.Entities.Get(id)
			if itEnt == nil || comps == nil {
				continue
			}
			ic, ok, _ := kernel.GetComponent[ItemComponent](itEnt, comps, CompItem)
			if !ok {
				continue
			}
			if def, exists := cat.ItemDef(ic.DefID); exists && !def.JurisdictionScoped {
				for _, t := range def.GrantedTags {
					delete(actor.Tags, t)
				}
			}
		}
	}

	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		itEnt := ws.Entities.Get(edge.To)
		if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem || comps == nil || cat == nil {
			continue
		}
		ic, ok, _ := kernel.GetComponent[ItemComponent](itEnt, comps, CompItem)
		if !ok || !ic.IsActivePaid() {
			continue
		}
		def, exists := cat.ItemDef(ic.DefID)
		if !exists || def.JurisdictionScoped {
			continue
		}
		for _, t := range def.GrantedTags {
			actor.Tags[t] = true
		}
	}

	if comps != nil {
		if pc, ok, err := kernel.GetComponent[PersonComponent](actor, comps, CompPerson); err == nil && ok {
			hasRetainer := actor.Tags["retained_counsel"]
			if pc.TaxRetainerActive != hasRetainer {
				pc.TaxRetainerActive = hasRetainer
				_ = kernel.SetComponent(actor, comps, CompPerson, pc)
			}
		}
	}
}
