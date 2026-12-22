package modern

import (
	"math"
	"testing"

	"birthseed/internal/kernel"
)

func TestV2130CountryDrivingAndGamblingAges(t *testing.T) {
	t.Parallel()

	// Country-varied car driving ages (16-18).
	for _, tc := range []struct {
		iso3    string
		wantCar int
		wantMop int
		wantGam int
		wantLeg bool
	}{
		{"USA", 16, 15, 21, true},
		{"CAN", 16, 15, 18, true},
		{"NZL", 16, 15, 18, true},
		{"AUS", 17, 16, 18, true},
		{"DEU", 18, 15, 18, true},
		{"GBR", 18, 16, 18, true},
		{"JPN", 18, 16, 18, true},
		{"KOR", 18, 16, 18, true},
		{"RUS", 18, 16, 18, true},
		{"FRA", 18, 15, 18, true},
		{"SAU", 18, 16, 18, false},
		{"ARE", 18, 16, 18, false},
		{"CHN", 18, 16, 18, false},
		{"SGP", 18, 16, 21, true},
	} {
		if got := MinCarLicenseAge(tc.iso3); got != tc.wantCar {
			t.Errorf("MinCarLicenseAge(%s) = %d, want %d", tc.iso3, got, tc.wantCar)
		}
		if got := MinMopedLicenseAge(tc.iso3); got != tc.wantMop {
			t.Errorf("MinMopedLicenseAge(%s) = %d, want %d", tc.iso3, got, tc.wantMop)
		}
		if got := MinGamblingAge(tc.iso3); got != tc.wantGam {
			t.Errorf("MinGamblingAge(%s) = %d, want %d", tc.iso3, got, tc.wantGam)
		}
		if got := IsCasinoJurisdictionLegal(tc.iso3); got != tc.wantLeg {
			t.Errorf("IsCasinoJurisdictionLegal(%s) = %v, want %v", tc.iso3, got, tc.wantLeg)
		}
	}
}

func TestV2130GarageSyncTradeInAndCosts(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(2130, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}, 1, 2, 3)
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	carEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "commuter_car", Alive: true})
	_ = kernel.SetComponent(carEnt, reg, CompItem, ItemComponent{
		DefID:         "commuter_car",
		Surface:       string(kernel.SurfaceStore),
		Slot:          "transport",
		Currency:      "usd",
		PurchasePrice: 1_750_000,
		AcquiredTick:  10,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: carEnt.ID, Kind: kernel.RelOwns})

	motoEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "commuter_scooter_moto", Alive: true})
	_ = kernel.SetComponent(motoEnt, reg, CompItem, ItemComponent{
		DefID:         "commuter_scooter_moto",
		Surface:       string(kernel.SurfaceStore),
		Slot:          "micro_mobility",
		Currency:      "usd",
		PurchasePrice: 600_000,
		AcquiredTick:  12,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: motoEnt.ID, Kind: kernel.RelOwns})

	colEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "classic_collector_car", Alive: true})
	_ = kernel.SetComponent(colEnt, reg, CompItem, ItemComponent{
		DefID:                "classic_collector_car",
		Surface:              string(kernel.SurfaceStore),
		Slot:                 "collector_car",
		Currency:             "usd",
		PurchasePrice:        95_000_000,
		AppreciationPerMonth: 0.005,
		AcquiredTick:         12,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: colEnt.ID, Kind: kernel.RelOwns})

	// Non-vehicle item should not be synced into garage.
	phoneEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "flagship_phone", Alive: true})
	_ = kernel.SetComponent(phoneEnt, reg, CompItem, ItemComponent{
		DefID: "flagship_phone", Surface: string(kernel.SurfaceStore), Slot: "phone", Currency: "usd",
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: phoneEnt.ID, Kind: kernel.RelOwns})

	gc, changed := SyncGarageFromItems(ws, reg, nil, actor)
	if !changed || len(gc.Vehicles) != 3 {
		t.Fatalf("expected 3 vehicles synced, got len=%d changed=%v", len(gc.Vehicles), changed)
	}
	if gc.Vehicles[0].Kind != VehicleKindCar || gc.Vehicles[1].Kind != VehicleKindMotorbike || gc.Vehicles[2].Kind != VehicleKindCollector {
		t.Fatalf("unexpected vehicle kinds: %+v", gc.Vehicles)
	}

	// Verify trade-in credit is exact 65% of condition-adjusted depreciated value.
	v := gc.Vehicles[0]
	v.Condition = 80
	cur := EstimateVehicleCurrentValueUSD(v, 34)
	ti := EstimateVehicleTradeInValueUSD(v, 34)
	wantTI, _ := kernel.MulDiv(cur, TradeInCreditBps, 10_000)
	if ti != wantTI || ti <= 0 {
		t.Fatalf("trade-in credit mismatch: got %d, want %d (cur=%d)", ti, wantTI, cur)
	}

	// Verify collector appreciation lifts value above base when condition is high.
	cv := gc.Vehicles[2]
	cv.ClassicAppreciation = 0.25
	if est := EstimateVehicleCurrentValueUSD(cv, 60); est <= cv.BaseValueUSD {
		t.Fatalf("expected appreciated collector car > base (%d), got %d", cv.BaseValueUSD, est)
	}

	// Verify storage upkeep, tune cost, maintain cost, racing odds.
	if up := GarageMonthlyStorageUpkeepUSD(gc); up <= 0 || up > 250_000 {
		t.Fatalf("unexpected garage monthly upkeep: %d", up)
	}
	if up1 := GarageMonthlyStorageUpkeepUSD(GarageComponent{Vehicles: gc.Vehicles[:1]}); up1 != 0 {
		t.Fatalf("expected 0 extra storage upkeep for 1 vehicle, got %d", up1)
	}
	if tc := VehicleTuneCostUSD(v, 1); tc <= 0 {
		t.Fatalf("expected positive tune cost, got %d", tc)
	}
	if tc0 := VehicleTuneCostUSD(v, 0); tc0 != 0 {
		t.Fatalf("expected 0 tune cost for tier 0, got %d", tc0)
	}
	if mc := VehicleMaintainCostUSD(v); mc <= 0 {
		t.Fatalf("expected positive maintain cost for cond=80, got %d", mc)
	}
	vFull := v
	vFull.Condition = 100
	if mcFull := VehicleMaintainCostUSD(vFull); mcFull != 0 {
		t.Fatalf("expected 0 maintain cost for cond=100, got %d", mcFull)
	}

	amSpec, okAm := LookupCircuitRaceSpec(RaceTierAmateur)
	proSpec, okPro := LookupCircuitRaceSpec(RaceTierPro)
	if !okAm || !okPro || amSpec.EntryFeeUSD >= proSpec.EntryFeeUSD {
		t.Fatalf("invalid circuit race specs: am=%+v pro=%+v", amSpec, proSpec)
	}
	if _, ok := LookupCircuitRaceSpec("bogus"); ok {
		t.Fatal("expected unknown race tier to fail lookup")
	}
	wOdds, pOdds := ComputeCircuitRaceOdds(amSpec, v, 14, 12)
	if wOdds <= 0 || pOdds <= wOdds || pOdds >= 1 {
		t.Fatalf("unexpected circuit odds: win=%v podium=%v", wOdds, pOdds)
	}
	sw, sb, sc := ComputeStreetRaceProfile(v, 14, 30, 12)
	if sw <= 0 || sw >= 1 || sb <= 0 || sc <= 0 {
		t.Fatalf("unexpected street race profile: win=%v bust=%v crash=%v", sw, sb, sc)
	}

	// Selling an item removes it from garage on re-sync.
	carEnt.Alive = false
	gc2, changed2 := SyncGarageFromItems(ws, reg, nil, actor)
	if !changed2 || len(gc2.Vehicles) != 2 {
		t.Fatalf("expected dead vehicle pruned from garage, len=%d changed=%v", len(gc2.Vehicles), changed2)
	}
	if _, _, found := FindGarageVehicle(gc2, gc.Vehicles[0].ID); found {
		t.Fatal("expected pruned vehicle not found")
	}
	if _, _, found := FindGarageVehicle(gc2, gc2.Vehicles[0].ID); !found {
		t.Fatal("expected remaining vehicle found")
	}
}

func TestV2130GamblingMonteCarloStrictlyNegativeEV(t *testing.T) {
	t.Parallel()

	const sessions = 10_000
	const stake kernel.Amount = 10_000 // $100 per session

	for _, profileID := range []string{
		GambleProfileTableLowEdge,
		GambleProfileSlotsStandard,
		GambleProfileHighRoller,
	} {
		spec, ok := LookupGamblingProfile(profileID)
		if !ok {
			t.Fatalf("missing gambling profile %q", profileID)
		}
		if spec.ExpectedROI >= 0 {
			t.Fatalf("profile %q ExpectedROI = %v, must be strictly < 0", profileID, spec.ExpectedROI)
		}
		rng := kernel.SplitRNG(20262130, "mc_gamble_"+profileID, 1, 0)
		var totalWagered, totalReturned int64
		for i := 0; i < sessions; i++ {
			gross, won := ResolveGamblingPayout(profileID, stake, rng.Float64())
			totalWagered += int64(stake)
			totalReturned += int64(gross)
			_, stressDelta := ComputeGamblingCompulsionDelta(spec, stake, 1_000_000, 1, won)
			if stressDelta < 0 {
				t.Fatalf("profile %q produced negative stress delta %v (zero positive stress buffs invariant violated)", profileID, stressDelta)
			}
		}
		meanROI := float64(totalReturned-totalWagered) / float64(totalWagered)
		if meanROI >= 0 {
			t.Fatalf("profile %q 10,000-session Monte Carlo mean ROI = %.4f (must be strictly < 0; theoretical %.4f)", profileID, meanROI, spec.ExpectedROI)
		}
		// Allow reasonable statistical variance around theoretical EV (slots has higher variance due to 133x tail).
		tol := 0.045
		if profileID == GambleProfileSlotsStandard {
			tol = 0.075
		}
		if math.Abs(meanROI-spec.ExpectedROI) > tol {
			t.Fatalf("profile %q mean ROI %.4f drifted far from theoretical %.4f (tol %.3f)", profileID, meanROI, spec.ExpectedROI, tol)
		}
	}

	if _, ok := LookupGamblingProfile("invalid"); ok {
		t.Fatal("expected invalid profile to fail lookup")
	}
	if !IsCasinoArchetype(BizArchetypeCasino) || IsCasinoArchetype(BizArchetypeStandard) {
		t.Fatal("IsCasinoArchetype mismatch")
	}
}
