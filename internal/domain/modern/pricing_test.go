package modern_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

type pricingCatalog map[string]kernel.ItemDef

func (c pricingCatalog) StatDef(kernel.StatID) (kernel.StatDef, bool) { return kernel.StatDef{}, false }

func (c pricingCatalog) ItemDef(id string) (kernel.ItemDef, bool) {
	v, ok := c[id]
	return v, ok
}

func (c pricingCatalog) ResourceDef(kernel.ResourceID) (kernel.ResourceDef, bool) {
	return kernel.ResourceDef{}, false
}
func (c pricingCatalog) SimPackHash() string { return "pricing-test" }

func newPricingWorld() (*kernel.WorldState, *kernel.ComponentRegistry, kernel.EntityID, *modern.CountryComponent, *modern.CityComponent) {
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)

	res := []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0},
		{ID: "eur", Name: "EUR", Symbol: "€", Kind: "currency", BaseFX: 0.92},
		{ID: "ngn", Name: "NGN", Symbol: "₦", Kind: "currency", BaseFX: 1550.0},
		{ID: "sgd", Name: "SGD", Symbol: "S$", Kind: "currency", BaseFX: 1.34},
	}
	ws := kernel.NewWorldState(105, kernel.DefaultMonthlyCalendar(), res, 901, 902, 903)
	ws.Ledger.FXRates = map[kernel.ResourceID]float64{
		kernel.ReserveCurrency: 1.0,
		"eur":                  0.92,
		"ngn":                  1550.0,
		"sgd":                  1.34,
	}

	usaEnt := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindCountry,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"modern:stat:stability": 75},
	})
	usaCC := modern.CountryComponent{ISO3: "USA", Currency: kernel.ReserveCurrency, CPIIndex: 1.0, GDPPerCapitaUSD: 82_000}
	_ = kernel.SetComponent(usaEnt, reg, modern.CompCountry, usaCC)

	nycCity := modern.CityComponent{CountryID: usaEnt.ID, Population: 19_000_000, CostOfLivingMult: 1.50, MedianFormalWage: 695_300}
	_ = kernel.SetComponent(ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true}), reg, modern.CompCity, nycCity)

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 28, ResidenceCountryID: usaEnt.ID, BandwidthUsed: 60})
	return ws, reg, actor.ID, &usaCC, &nycCity
}

func TestEmpiricalPricingAndHealthcareRegimes(t *testing.T) {
	t.Parallel()

	if modern.CountryHealthcareRegime("USA", 82_000) != modern.HealthcareRegimeMixedEmployer {
		t.Fatal("expected USA mixed_employer regime")
	}
	if modern.CountryHealthcareRegime("DEU", 55_000) != modern.HealthcareRegimeUniversal {
		t.Fatal("expected DEU universal regime")
	}
	if modern.CountryHealthcareRegime("NGA", 2_200) != modern.HealthcareRegimeOutOfPocket {
		t.Fatal("expected NGA out_of_pocket regime")
	}

	ws, reg, _, usaCC, nycCity := newPricingWorld()
	pppNYC := modern.PPPScale(nycCity, usaCC, 1.0, 1.0)
	if math.Abs(pppNYC-1.278) > 0.02 {
		t.Fatalf("expected NYC PPP ~1.28, got %.3f", pppNYC)
	}

	ngaCC := &modern.CountryComponent{ISO3: "NGA", Currency: "ngn", CPIIndex: 1.0, GDPPerCapitaUSD: 2_200}
	lagosCity := &modern.CityComponent{Population: 16_000_000, CostOfLivingMult: 0.42, MedianFormalWage: 45_000_000} // ~290 USD/mo

	laptopDef := kernel.ItemDef{
		ID: "used_laptop", Surface: kernel.SurfaceStore, StoreAisle: "tech_office", Slot: "computer",
		PricingModel: kernel.PricingGlobalHardware, BasePrice: 38_000, DepreciationPerMonth: 0.022, Liquidity: 0.50,
	}
	carDef := kernel.ItemDef{
		ID: "commuter_car", Surface: kernel.SurfaceStore, StoreAisle: "mobility", Slot: "transport",
		PricingModel: kernel.PricingGlobalHardware, BasePrice: 1_750_000, UpkeepPerMonth: 24_000, GrantedTags: []string{"vehicle"},
	}
	teachDef := kernel.ItemDef{
		ID: "teaching_license", Surface: kernel.SurfaceCredential, PricingModel: kernel.PricingExamFee,
		ExamFeeScope: "domestic", JurisdictionScoped: true, BasePrice: 38_000,
	}
	healthDef := kernel.ItemDef{
		ID: "health_plan_plus", Surface: kernel.SurfaceSubscription, Slot: "health_plan",
		PricingModel: kernel.PricingLocalPPP, BasePrice: 0, UpkeepPerMonth: 38_000,
	}
	retainerDef := kernel.ItemDef{
		ID: "tax_legal_retainer", Surface: kernel.SurfaceSubscription, Slot: "legal_retainer",
		PricingModel: kernel.PricingLocalPPP, BasePrice: 0, UpkeepPerMonth: 32_000,
	}

	lagosLap, _ := modern.ComputeItemPricing(ws, reg, lagosCity, ngaCC, nil, laptopDef, 0)
	lagosLapUSD := float64(lagosLap) / ws.Ledger.FXRates["ngn"]
	if lagosLapUSD < 400_00 || lagosLapUSD > 500_00 {
		t.Fatalf("expected Lagos laptop global hardware USD ~$448, got %.2f cents", lagosLapUSD)
	}

	lagosTeach, _ := modern.ComputeItemPricing(ws, reg, lagosCity, ngaCC, nil, teachDef, 0)
	lagosTeachUSD := float64(lagosTeach) / ws.Ledger.FXRates["ngn"]
	if lagosTeachUSD > 160_00 || lagosTeachUSD < 80_00 {
		t.Fatalf("expected Lagos domestic teaching exam scaled <= $160 USD, got %.2f cents", lagosTeachUSD)
	}

	sgpCC := &modern.CountryComponent{ISO3: "SGP", Currency: "sgd", CPIIndex: 1.0, GDPPerCapitaUSD: 85_000}
	sgpCity := &modern.CityComponent{Population: 5_900_000, CostOfLivingMult: 1.35, MedianFormalWage: 550_000}
	sgpCar, _ := modern.ComputeItemPricing(ws, reg, sgpCity, sgpCC, nil, carDef, 0)
	if float64(sgpCar) < float64(carDef.BasePrice)*1.34*2.2 {
		t.Fatalf("expected Singapore car COE >= 2.2x base*fx, got %d", sgpCar)
	}

	_, usaHPUnemp := modern.ComputeItemPricing(ws, reg, nycCity, usaCC, nil, healthDef, 0)
	_, usaHPEmp := modern.ComputeItemPricing(ws, reg, nycCity, usaCC, &modern.CareerComponent{CareerDefID: "swe", Rung: 3}, healthDef, 0)
	if usaHPEmp >= usaHPUnemp/2 {
		t.Fatalf("expected employer Rung>=2 health discount (<50%% of %d), got %d", usaHPUnemp, usaHPEmp)
	}

	_, retStd := modern.ComputeItemPricing(ws, reg, nycCity, usaCC, nil, retainerDef, 100_000_00)
	_, retUHNW := modern.ComputeItemPricing(ws, reg, nycCity, usaCC, nil, retainerDef, 1_500_000_000)
	if float64(retUHNW) < float64(retStd)*2.4 {
		t.Fatalf("expected UHNW $10M+ 2.5x retainer tier: std=%d uhnw=%d", retStd, retUHNW)
	}
}

func TestResaleDepreciationSlotDeduplicationAndTagRebuild(t *testing.T) {
	t.Parallel()

	icCar := modern.ItemComponent{
		DefID: "commuter_car", Surface: string(kernel.SurfaceStore), Currency: kernel.ReserveCurrency,
		PurchasePrice: 1_750_000, Liquidity: 0.68, DepreciationPerMonth: 0.013, AcquiredTick: 0,
	}
	res0 := modern.EstimateItemResaleValue(icCar, 0)
	res36 := modern.EstimateItemResaleValue(icCar, 36)
	res600 := modern.EstimateItemResaleValue(icCar, 600)
	if res0 != 1_190_000 || res36 >= res0 || res36 < 700_000 || res36 > 760_000 {
		t.Fatalf("unexpected car depreciation curve: res0=%d res36=%d", res0, res36)
	}
	if res600 != kernel.Amount(math.Round(1_750_000*0.68*0.15)) {
		t.Fatalf("expected 15%% wear floor on ancient item, got %d", res600)
	}
	if subRes := modern.EstimateItemResaleValue(modern.ItemComponent{Surface: string(kernel.SurfaceSubscription), PurchasePrice: 100_000, Liquidity: 0.5}, 0); subRes != 0 {
		t.Fatalf("expected 0 resale on subscription, got %d", subRes)
	}

	ws, reg, actorID, usaCC, nycCity := newPricingWorld()
	cat := pricingCatalog{
		"used_laptop": {
			ID: "used_laptop", Surface: kernel.SurfaceStore, Slot: "computer", BasePrice: 38_000, Liquidity: 0.5,
			GrantedTags: []string{"remote_ready"},
			Effects:     kernel.ItemFunctionalEffects{StudyRateBonus: 0.06, RemoteInterviewAdd: 0.04, RemoteBWSave: 1},
		},
		"workstation_pro": {
			ID: "workstation_pro", Surface: kernel.SurfaceStore, Slot: "computer", BasePrice: 260_000, Liquidity: 0.62,
			GrantedTags: []string{"remote_ready", "pro_gear"},
			Effects:     kernel.ItemFunctionalEffects{StudyRateBonus: 0.12, WorkPerfMonthly: 0.6, FreelanceYieldBonus: 0.20, ResearchOddsBonus: 0.05},
		},
		"solar_backup": {
			ID: "solar_backup", Surface: kernel.SurfaceStore, Slot: "utility", BasePrice: 180_000, Liquidity: 0.45,
			GrantedTags: []string{"grid_resilient"},
			Effects:     kernel.ItemFunctionalEffects{AmbientStressOffset: -2.5, AmbientStressCond: "high_outage_grid", UtilLivingDiscount: 0.05},
		},
	}

	lapEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "used_laptop", Alive: true})
	_ = kernel.SetComponent(lapEnt, reg, modern.CompItem, modern.ItemComponent{DefID: "used_laptop", Surface: "store", Slot: "computer", PurchasePrice: 38_000, Liquidity: 0.5})
	ws.Graph.Add(kernel.Relation{From: actorID, To: lapEnt.ID, Kind: kernel.RelOwns, Strength: 100})

	wsEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "workstation_pro", Alive: true})
	_ = kernel.SetComponent(wsEnt, reg, modern.CompItem, modern.ItemComponent{DefID: "workstation_pro", Surface: "store", Slot: "computer", PurchasePrice: 260_000, Liquidity: 0.62})
	ws.Graph.Add(kernel.Relation{From: actorID, To: wsEnt.ID, Kind: kernel.RelOwns, Strength: 100})

	solEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "solar_backup", Alive: true})
	_ = kernel.SetComponent(solEnt, reg, modern.CompItem, modern.ItemComponent{DefID: "solar_backup", Surface: "store", Slot: "utility", PurchasePrice: 180_000, Liquidity: 0.45})
	ws.Graph.Add(kernel.Relation{From: actorID, To: solEnt.ID, Kind: kernel.RelOwns, Strength: 100})

	actor := ws.Entities.Get(actorID)
	actor.Tags["sandbox"] = true
	modern.RebuildActorItemTags(ws, reg, cat, actor)
	if !actor.Tags["remote_ready"] || !actor.Tags["pro_gear"] || !actor.Tags["sandbox"] {
		t.Fatalf("expected active tags + non-item tag preserved: %+v", actor.Tags)
	}

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	aggUSA := modern.AggregateActorItemEffects(ws, reg, cat, actorID, nycCity, usaCC, &pc, nil)
	if math.Abs(aggUSA.StudyRateBonus-0.12) > 1e-6 {
		t.Fatalf("expected slot dedup picking workstation 0.12 study rate (not 0.18), got %.3f", aggUSA.StudyRateBonus)
	}
	if aggUSA.AmbientStressOffset != 0 {
		t.Fatalf("expected 0 routine solar stress offset in USA grid, got %.2f", aggUSA.AmbientStressOffset)
	}

	ngaEnt := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindCountry,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"modern:stat:stability": 45},
	})
	ngaCC := &modern.CountryComponent{ISO3: "NGA", GDPPerCapitaUSD: 2_200}
	_ = kernel.SetComponent(ngaEnt, reg, modern.CompCountry, *ngaCC)
	ngaPC := pc
	ngaPC.ResidenceCountryID = ngaEnt.ID
	aggNGA := modern.AggregateActorItemEffects(ws, reg, cat, actorID, nycCity, ngaCC, &ngaPC, nil)
	if math.Abs(aggNGA.AmbientStressOffset-(-2.5)) > 1e-6 || math.Abs(aggNGA.UtilLivingDiscount-0.12) > 1e-6 {
		t.Fatalf("expected solar outage relief in NGA (-2.5 stress, 0.12 util), got %+v", aggNGA)
	}

	// Simulate selling both computers and verify tag cleanup preserves unrelated "sandbox".
	lapEnt.Alive = false
	wsEnt.Alive = false
	modern.RebuildActorItemTags(ws, reg, cat, actor)
	if actor.Tags["remote_ready"] || actor.Tags["pro_gear"] || !actor.Tags["sandbox"] {
		t.Fatalf("expected sold item tags stripped while preserving sandbox: %+v", actor.Tags)
	}
}

func TestCountryRegimesImportMultAndEstimateMonthlyUpkeep(t *testing.T) {
	t.Parallel()

	regimeCases := []struct {
		iso  string
		gdp  int64
		want string
	}{
		{"USA", 80_000, modern.HealthcareRegimeMixedEmployer},
		{"NGA", 2_000, modern.HealthcareRegimeOutOfPocket},
		{"DEU", 55_000, modern.HealthcareRegimeUniversal},
		{"ISL", 75_000, modern.HealthcareRegimeUniversal},
		{"MYS", 12_000, modern.HealthcareRegimeMixedEmployer},
		{"TZA", 1_200, modern.HealthcareRegimeOutOfPocket},
	}
	for _, tc := range regimeCases {
		if got := modern.CountryHealthcareRegime(tc.iso, tc.gdp); got != tc.want {
			t.Fatalf("CountryHealthcareRegime(%q, %d) = %q, want %q", tc.iso, tc.gdp, got, tc.want)
		}
	}

	multCases := []struct {
		iso  string
		slot string
		tags []string
		gdp  int64
		want float64
	}{
		{"USA", "computer", nil, 80_000, 1.08},
		{"DEU", "computer", nil, 55_000, 1.19},
		{"JPN", "computer", nil, 35_000, 1.10},
		{"SGP", "transport", []string{"vehicle"}, 85_000, 2.40},
		{"SGP", "computer", nil, 85_000, 1.09},
		{"TUR", "transport", []string{"vehicle"}, 12_000, 1.55},
		{"TUR", "computer", nil, 12_000, 1.24},
		{"NGA", "utility", nil, 2_000, 1.12},
		{"NGA", "computer", nil, 2_000, 1.18},
		{"FRA", "computer", nil, 45_000, 1.21},
		{"LUX", "computer", nil, 120_000, 1.10},
		{"COL", "transport", []string{"vehicle"}, 8_000, 1.32},
		{"COL", "computer", nil, 8_000, 1.18},
		{"TZA", "computer", nil, 1_200, 1.20},
	}
	for _, tc := range multCases {
		if got := modern.HardwareImportMult(tc.iso, tc.slot, tc.tags, tc.gdp); math.Abs(got-tc.want) > 1e-6 {
			t.Fatalf("HardwareImportMult(%q, %q, %v, %d) = %.2f, want %.2f", tc.iso, tc.slot, tc.tags, tc.gdp, got, tc.want)
		}
	}

	if got := modern.EstimateMonthlyItemUpkeep(nil, nil, nil, 0, nil, nil, nil, 0); got != 0 {
		t.Fatalf("expected 0 upkeep on nil ws, got %d", got)
	}
	ws, reg, actorID, usaCC, nycCity := newPricingWorld()
	cat := pricingCatalog{
		"smartphone_mid": {
			ID:             "smartphone_mid",
			Surface:        kernel.SurfaceStore,
			Slot:           "phone",
			PricingModel:   kernel.PricingGlobalHardware,
			BasePrice:      60_000,
			UpkeepPerMonth: 2_500,
		},
		"health_plan_plus": {
			ID:             "health_plan_plus",
			Surface:        kernel.SurfaceSubscription,
			Slot:           "health_plan",
			PricingModel:   kernel.PricingLocalPPP,
			UpkeepPerMonth: 38_000,
		},
	}
	phoneEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "smartphone_mid", Alive: true})
	_ = kernel.SetComponent(phoneEnt, reg, modern.CompItem, modern.ItemComponent{
		DefID: "smartphone_mid", Surface: "store", Slot: "phone", Currency: "usd", UpkeepMonthly: 2_500,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: phoneEnt.ID, Kind: kernel.RelOwns, Strength: 100})

	planEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "health_plan_plus", Alive: true})
	_ = kernel.SetComponent(planEnt, reg, modern.CompItem, modern.ItemComponent{
		DefID: "health_plan_plus", Surface: "subscription", SubscriptionActive: true, Currency: "usd", UpkeepMonthly: 38_000,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: planEnt.ID, Kind: kernel.RelOwns, Strength: 100})

	lapsedEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "smartphone_mid", Alive: true})
	_ = kernel.SetComponent(lapsedEnt, reg, modern.CompItem, modern.ItemComponent{
		DefID: "smartphone_mid", Surface: "store", Currency: "usd", UpkeepMonthly: 2_500, UpkeepLapsed: true,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: lapsedEnt.ID, Kind: kernel.RelOwns, Strength: 100})

	withCat := modern.EstimateMonthlyItemUpkeep(ws, reg, cat, actorID, nycCity, usaCC, nil, 0)
	withoutCat := modern.EstimateMonthlyItemUpkeep(ws, reg, nil, actorID, nycCity, usaCC, nil, 0)
	if withCat <= 0 || withoutCat != 40_500 {
		t.Fatalf("unexpected EstimateMonthlyItemUpkeep results: withCat=%d withoutCat=%d", withCat, withoutCat)
	}
}

func TestV0151RegionalAssetTierPricingHobbyCapAndLocalDriverGate(t *testing.T) {
	t.Parallel()

	ws, reg, actorID, usaCC, nycCity := newPricingWorld()
	ngaCC := &modern.CountryComponent{ISO3: "NGA", Currency: "ngn", CPIIndex: 1.0, GDPPerCapitaUSD: 2_200}
	lagosCity := &modern.CityComponent{Population: 16_000_000, CostOfLivingMult: 0.42, MedianFormalWage: 45_000_000}

	kitDef := kernel.ItemDef{
		ID: "athletic_training_kit", Surface: kernel.SurfaceStore, StoreAisle: "hobby_fitness",
		Slot: "fitness_gear", PricingModel: kernel.PricingRegionalIndexed, BasePrice: 22_000, UpkeepPerMonth: 800,
		GrantedTags: []string{"fitness_gear"},
		Effects: kernel.ItemFunctionalEffects{
			HobbySpeedBonus: 0.12, HobbyDomains: []string{"sports"},
			AmbientStressOffset: -1.0, AmbientStressCond: "active_sports_hobby",
		},
	}
	artDef := kernel.ItemDef{
		ID: "collector_art_piece", Surface: kernel.SurfaceStore, StoreAisle: "personal_luxury",
		Slot: "art_collection", PricingModel: kernel.PricingAssetTier, BasePrice: 3_500_000, UpkeepPerMonth: 4_000,
		GrantedTags: []string{"status"},
	}
	evDef := kernel.ItemDef{
		ID: "ev_crossover", Surface: kernel.SurfaceStore, StoreAisle: "mobility",
		Slot: "transport", PricingModel: kernel.PricingGlobalHardware, BasePrice: 3_400_000, UpkeepPerMonth: 15_500,
		RequiredCredTags: []string{"drivers_license"},
		GrantedTags:      []string{"vehicle", "ev_drivetrain"},
		Effects:          kernel.ItemFunctionalEffects{CommuteBWSave: 4},
	}
	dlDef := kernel.ItemDef{
		ID: "drivers_license", Category: "credential", Surface: kernel.SurfaceCredential,
		JurisdictionScoped: true, GrantedTags: []string{"drivers_license"},
	}
	bikeDef := kernel.ItemDef{
		ID: "city_bicycle", Surface: kernel.SurfaceStore, StoreAisle: "mobility",
		Slot: "micro_mobility", PricingModel: kernel.PricingRegionalIndexed, BasePrice: 35_000, UpkeepPerMonth: 500,
		GrantedTags: []string{"active_commute"},
		Effects:     kernel.ItemFunctionalEffects{CommuteBWSave: 2},
	}
	makerDef := kernel.ItemDef{
		ID: "robotics_maker_kit", Surface: kernel.SurfaceStore, StoreAisle: "hobby_fitness",
		Slot: "maker_gear", PricingModel: kernel.PricingGlobalHardware, BasePrice: 36_000,
		GrantedTags: []string{"maker_gear"},
		Effects:     kernel.ItemFunctionalEffects{HobbySpeedBonus: 0.14, HobbyDomains: []string{"tech", "robotics", "coding"}},
	}

	kitNYC, _ := modern.ComputeItemPricing(ws, reg, nycCity, usaCC, nil, kitDef, 0)
	kitLagos, _ := modern.ComputeItemPricing(ws, reg, lagosCity, ngaCC, nil, kitDef, 0)
	kitLagosUSD := float64(kitLagos) / ws.Ledger.FXRates["ngn"]
	if kitNYC <= 20_000 || kitLagosUSD >= float64(kitNYC) {
		t.Fatalf("expected regional_indexed lagos USD %.0f < nyc %d", kitLagosUSD, kitNYC)
	}

	artNYC, artUpNYC := modern.ComputeItemPricing(ws, reg, nycCity, usaCC, nil, artDef, 0)
	artLagos, _ := modern.ComputeItemPricing(ws, reg, lagosCity, ngaCC, nil, artDef, 0)
	artLagosUSD := float64(artLagos) / ws.Ledger.FXRates["ngn"]
	if artUpNYC <= 0 || artLagosUSD < float64(artDef.BasePrice)*1.10 {
		t.Fatalf("expected asset_tier art anchored internationally: nyc=%d up=%d lagosUSD=%.0f", artNYC, artUpNYC, artLagosUSD)
	}

	_, evBaseUp := modern.ComputeItemPricing(ws, reg, nycCity, usaCC, nil, evDef, 0)
	highCPICC := *usaCC
	highCPICC.CPIIndex = 1.60
	_, evHighCPIUp := modern.ComputeItemPricing(ws, reg, nycCity, &highCPICC, nil, evDef, 0)
	expectedUnshielded := math.Round(float64(evBaseUp) * 1.60)
	if float64(evHighCPIUp) >= expectedUnshielded*0.90 {
		t.Fatalf("expected ev_drivetrain -15%% high-CPI upkeep shield: base=%d got=%d unshielded=%.0f", evBaseUp, evHighCPIUp, expectedUnshielded)
	}

	cat := pricingCatalog{
		"athletic_training_kit": kitDef,
		"ev_crossover":          evDef,
		"drivers_license":       dlDef,
		"city_bicycle":          bikeDef,
		"robotics_maker_kit":    makerDef,
	}
	addItem := func(id, iso string) {
		it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: id, Alive: true})
		_ = kernel.SetComponent(it, reg, modern.CompItem, modern.ItemComponent{
			DefID: id, Surface: string(cat[id].EffectiveSurface()), Slot: cat[id].Slot, JurisdictionISO3: iso,
		})
		ws.Graph.Add(kernel.Relation{From: actorID, To: it.ID, Kind: kernel.RelOwns, Strength: 100})
	}
	addItem("athletic_training_kit", "USA")
	addItem("city_bicycle", "USA")
	addItem("ev_crossover", "USA")
	addItem("drivers_license", "USA")
	addItem("robotics_maker_kit", "USA")

	actor := ws.Entities.Get(actorID)
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports, Active: true}},
	})
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)

	aggUS := modern.AggregateActorItemEffects(ws, reg, cat, actorID, nycCity, usaCC, &pc, nil)
	if !aggUS.HasVehicle || !aggUS.HasEVDrivetrain || !aggUS.HasActiveCommute || !aggUS.HasFitnessGear || !aggUS.HasMakerGear {
		t.Fatalf("expected active US vehicle + bike + fitness + maker flags, got %+v", aggUS)
	}
	// In dense transit hub (NYC >= 5M & >= $30K), ev_crossover 4 -> 2 BW, plus city_bicycle 2 BW = 4 BW.
	if aggUS.CommuteBWSave != 4 {
		t.Fatalf("expected CommuteBWSave=4 in NYC transit hub, got %d", aggUS.CommuteBWSave)
	}
	// In non-hub city (<5M pop), ev_crossover 4 + city_bicycle 2 = 6 -> capped at 5.
	austinCity := &modern.CityComponent{Population: 2_000_000, CostOfLivingMult: 1.05, MedianFormalWage: 560_000}
	aggNonHub := modern.AggregateActorItemEffects(ws, reg, cat, actorID, austinCity, usaCC, &pc, nil)
	if aggNonHub.CommuteBWSave != 5 {
		t.Fatalf("expected CommuteBWSave capped at 5 (4+2->5), got %d", aggNonHub.CommuteBWSave)
	}
	if math.Abs(aggUS.AmbientStressOffset-(-1.0)) > 1e-6 {
		t.Fatalf("expected active_sports_hobby stress -1.0, got %.2f", aggUS.AmbientStressOffset)
	}
	if got := aggUS.HobbySpeedMultiplier(modern.HobbyDomainSports, modern.HobbyBasketball); math.Abs(got-1.12) > 1e-6 {
		t.Fatalf("expected sports multiplier 1.12, got %.3f", got)
	}
	// Deduplicated domain+discipline check: robotics_maker_kit defines ["tech", "robotics", "coding"] -> 1.14 once (not 1.28).
	if got := aggUS.HobbySpeedMultiplier(modern.HobbyDomainTech, modern.HobbyRobotics); math.Abs(got-1.14) > 1e-6 {
		t.Fatalf("expected non-doubled robotics multiplier 1.14, got %.3f", got)
	}

	// Emigrate to DEU without local drivers_license: car effects MUST disable while bicycle & gear stay active.
	deuCC := &modern.CountryComponent{ISO3: "DEU", Currency: "eur", CPIIndex: 1.0, GDPPerCapitaUSD: 55_000}
	aggDE := modern.AggregateActorItemEffects(ws, reg, cat, actorID, nycCity, deuCC, &pc, nil)
	if aggDE.HasVehicle || aggDE.HasEVDrivetrain {
		t.Fatalf("expected US drivers_license gated car disabled in DEU without local license, got %+v", aggDE)
	}
	if !aggDE.HasActiveCommute || aggDE.CommuteBWSave != 2 {
		t.Fatalf("expected unlicensed city_bicycle (+2 BW commute) active in DEU, got %+v", aggDE)
	}
}
