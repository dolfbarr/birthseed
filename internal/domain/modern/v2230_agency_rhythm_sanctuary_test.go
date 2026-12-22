package modern_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2230WhimsVowsGoalsAndSanitize(t *testing.T) {
	if len(modern.AllWhimTemplates()) < 10 {
		t.Fatalf("expected >= 10 whim/fear templates")
	}
	if _, ok := modern.LookupWhimTemplate("cook_for_parent"); !ok {
		t.Fatalf("missing cook_for_parent template")
	}
	if _, ok := modern.LookupWhimTemplate("nonexistent"); ok {
		t.Fatalf("unexpected match for nonexistent template")
	}
	for _, vid := range modern.AllLifeVowIDs() {
		if !modern.IsValidLifeVow(vid) || modern.VowMemoirTitleKey(vid) == "" {
			t.Fatalf("invalid life vow or missing memoir title key: %q", vid)
		}
	}
	if modern.IsValidLifeVow("unknown") || modern.VowMemoirTitleKey("unknown") != "" {
		t.Fatalf("expected unknown life vow to fail")
	}
	for _, mk := range modern.AllGoalMetricKinds() {
		if !modern.IsValidGoalMetricKind(mk) {
			t.Fatalf("expected valid goal metric %q", mk)
		}
	}
	if modern.IsValidGoalMetricKind("bad_metric") {
		t.Fatalf("expected bad_metric invalid")
	}
	san := modern.SanitizeFreeText("  Hello\t\nПривет мир!  ", 12)
	if san != "Hello Привет" {
		t.Fatalf("SanitizeFreeText rune truncation mismatch: %q", san)
	}

	// Deterministic rolling whims + 1 active fear
	if got := modern.RollWhimsAndFear(nil, 10, false, false, 0, [4]int8{}, 42, 10, 120); len(got) != 0 {
		t.Fatalf("age 10 should not roll whims")
	}
	w1 := modern.RollWhimsAndFear(nil, 28, true, true, 55, [4]int8{-40, 25, 45, 20}, 999, 10, 336)
	w2 := modern.RollWhimsAndFear(nil, 28, true, true, 55, [4]int8{-40, 25, 45, 20}, 999, 10, 336)
	if len(w1) < 3 || len(w1) > modern.MaxActiveWhims {
		t.Fatalf("expected 3..%d rolled whims+fear, got %d: %+v", modern.MaxActiveWhims, len(w1), w1)
	}
	if len(w1) != len(w2) || w1[0].ID != w2[0].ID {
		t.Fatalf("RollWhimsAndFear must be deterministic: %+v vs %+v", w1, w2)
	}
	fearCnt := 0
	for _, w := range w1 {
		if w.Kind == modern.WhimKindFear {
			fearCnt++
		}
	}
	if fearCnt != 1 {
		t.Fatalf("expected exactly 1 active fear for adult, got %d", fearCnt)
	}
	// Refresh keeps active unexpired entries and drops expired/fulfilled ones.
	w1[0].Fulfilled = true
	w3 := modern.RollWhimsAndFear(w1, 28, true, true, 55, [4]int8{}, 999, 10, 337)
	if len(w3) == 0 || len(w3) > modern.MaxActiveWhims {
		t.Fatalf("unexpected refreshed whims len=%d", len(w3))
	}
}

func TestV2230LifeRhythmMoodletsWeatherAndRituals(t *testing.T) {
	// Preset mapping & validation
	for _, fm := range []kernel.FocusMode{
		kernel.FocusGrindCareer, kernel.FocusUpskill, kernel.FocusNetwork, kernel.FocusScoutDeals, kernel.FocusRecover,
	} {
		alloc := modern.FocusModeToRoutineAlloc(fm)
		if !modern.ValidateRoutineAlloc(alloc) {
			t.Fatalf("preset for %q failed ValidateRoutineAlloc: %v", fm, alloc)
		}
		bw := modern.RoutineAllocBandwidth(&alloc)
		if bw < 5 || bw > 26 {
			t.Fatalf("preset %q bw out of range: %d", fm, bw)
		}
		amb := modern.RoutineAllocStressAmbient(&alloc)
		if amb < 0 || amb > 11.0 {
			t.Fatalf("preset %q ambient stress out of range: %v", fm, amb)
		}
		_ = modern.RoutineAllocHealthDelta(&alloc)
	}
	if modern.ValidateRoutineAlloc([6]uint8{30, 10, 0, 0, 0, 0}) {
		t.Fatalf("slot > 28 must fail ValidateRoutineAlloc")
	}
	if modern.ValidateRoutineAlloc([6]uint8{10, 10, 10, 5, 0, 0}) {
		t.Fatalf("sum != 40 must fail ValidateRoutineAlloc")
	}
	rec := modern.FocusModeToRoutineAlloc(kernel.FocusRecover)
	if !modern.RoutineAllocIsRecoveryMode(&rec) {
		t.Fatalf("recover preset should satisfy RoutineAllocIsRecoveryMode")
	}
	grind := [6]uint8{22, 3, 2, 2, 2, 9}
	if hd := modern.RoutineAllocHealthDelta(&grind); hd >= 0 {
		t.Fatalf("sleep-deprived rhythm should incur negative health delta, got %v", hd)
	}

	// nil RoutineAlloc preserves exact legacy FocusMode stress output
	outLegacy := modern.OngoingStressLoad(modern.OngoingStressInput{AgeYears: 30, Focus: kernel.FocusGrindCareer})
	outWithNil := modern.OngoingStressLoad(modern.OngoingStressInput{AgeYears: 30, Focus: kernel.FocusGrindCareer, RoutineAlloc: nil})
	if outLegacy.EffectiveTarget != outWithNil.EffectiveTarget {
		t.Fatalf("nil RoutineAlloc must match legacy FocusMode exactly")
	}
	outCustom := modern.OngoingStressLoad(modern.OngoingStressInput{AgeYears: 30, Focus: kernel.FocusGrindCareer, RoutineAlloc: &rec})
	if outCustom.EffectiveTarget >= outLegacy.EffectiveTarget {
		t.Fatalf("custom restful RoutineAlloc should lower stress target below GrindCareer (%v vs %v)", outCustom.EffectiveTarget, outLegacy.EffectiveTarget)
	}

	// Moodlets cap & clamping
	var moodlets []modern.Moodlet
	for i := 0; i < 12; i++ {
		moodlets = modern.UpsertMoodlet(moodlets, modern.Moodlet{
			Kind:        "test_m_" + string(rune('a'+i)),
			Valence:     1,
			StressNudge: -2.5,
			HealthNudge: 0.3,
			CreatedTick: kernel.Tick(10 + i),
			ExpiresTick: kernel.Tick(20 + i),
		}, kernel.Tick(10+i))
	}
	if len(moodlets) != modern.MaxMoodlets {
		t.Fatalf("moodlets must cap at %d, got %d", modern.MaxMoodlets, len(moodlets))
	}
	kept, sSum, hSum := modern.PruneAndSumMoodlets(moodlets, 21)
	if len(kept) == 0 || sSum < modern.MaxMoodletStressRelief || hSum > 0.5 {
		t.Fatalf("PruneAndSumMoodlets bounds violated: len=%d sSum=%v hSum=%v", len(kept), sSum, hSum)
	}

	// Hemisphere seasonal weather atmosphere
	wNorthWinter := modern.ComputeSeasonalWeatherAtmosphere(59.9, 0, "", 101, 5, 12)
	wSouthSummer := modern.ComputeSeasonalWeatherAtmosphere(-33.9, 0, "", 101, 5, 12)
	wTrop := modern.ComputeSeasonalWeatherAtmosphere(1.3, 6, "", 101, 5, 12)
	wHeat := modern.ComputeSeasonalWeatherAtmosphere(35.0, 6, "drought_heatwave", 101, 5, 12)
	if wNorthWinter.SeasonKey != "winter" || wNorthWinter.UtilitySpikeBps <= 0 {
		t.Fatalf("expected northern winter heating spike, got %+v", wNorthWinter)
	}
	if wSouthSummer.SeasonKey != "summer" {
		t.Fatalf("expected southern hemisphere flip in Jan, got %+v", wSouthSummer)
	}
	if wTrop.ClimateTag != "tropical" || wHeat.MoodletKind != modern.MoodletHeatwaveDrain {
		t.Fatalf("unexpected tropical/heatwave weather: %+v / %+v", wTrop, wHeat)
	}

	// Rituals soft-cap BW
	defs := map[string]modern.RitualDef{
		"a": {ID: "a", BandwidthCost: 1},
		"b": {ID: "b", BandwidthCost: 2},
		"c": {ID: "c", BandwidthCost: 1},
	}
	if bw := modern.ComputeRitualsBandwidth([]string{"a", "b", "c"}, defs); bw != 5 {
		t.Fatalf("expected soft-capped rituals BW=5 (1+2+(1+1)), got %d", bw)
	}
}

func TestV2230SanctuaryRoomsCollectionsHomesteadAndAltDwellings(t *testing.T) {
	if len(modern.AllPassionProjectSpecs()) != 5 {
		t.Fatalf("expected 5 passion project specs")
	}
	if _, ok := modern.LookupPassionProjectSpec(modern.PassionWoodenSailboat); !ok {
		t.Fatalf("missing wooden_sailboat spec")
	}
	if len(modern.AllRoomUpgradeSpecs()) != 7 {
		t.Fatalf("expected 7 sanctuary room upgrade specs")
	}
	if modern.MaxSanctuaryRoomsForProperty(modern.TierStudio) >= modern.MaxSanctuaryRoomsForProperty(modern.TierPenthouse) {
		t.Fatalf("penthouse should allow more sanctuary rooms than studio")
	}
	allRooms := make([]modern.RoomUpgrade, 0, 7)
	for _, rs := range modern.AllRoomUpgradeSpecs() {
		allRooms = append(allRooms, modern.RoomUpgrade{Kind: rs.Kind, CostUSD: rs.CostUSD})
	}
	if lift := modern.PropertyRoomsAppraisalLift(allRooms); lift > modern.MaxRoomAppraisalLiftPct+1e-9 || lift <= 0 {
		t.Fatalf("room appraisal lift out of bounds: %v", lift)
	}
	if att := modern.PropertySanctuaryStressAtten(allRooms, modern.DecorWarmRustic); att > 0.06+1e-9 || att <= 0 {
		t.Fatalf("room sanctuary stress atten out of bounds: %v", att)
	}
	if !modern.IsValidDecorStyle(modern.DecorBohemian) || modern.IsValidDecorStyle("neon_void") {
		t.Fatalf("unexpected IsValidDecorStyle result")
	}

	// PropertyCurrentValue includes modest room appraisal lift
	propBase := modern.PropertyComponent{PurchasePrice: 20_000_000, CurrentValue: 20_000_000, Condition: 100, BaselinePropertyIndex: 1.0, BaselineCPIIndex: 1.0}
	propUp := propBase
	propUp.Rooms = []modern.RoomUpgrade{{Kind: modern.RoomHomeLibrary, CostUSD: 1_200_000}}
	v0 := modern.ComputePropertyCurrentValueWithCPI(propBase, 1.0, 1.0)
	v1 := modern.ComputePropertyCurrentValueWithCPI(propUp, 1.0, 1.0)
	if v1 <= v0 || v1-v0 >= 1_200_000 {
		t.Fatalf("room lift must be positive and strictly below renovation cost to prevent flip arbitrage: v0=%d v1=%d", v0, v1)
	}

	// Collections sub-inflation resale cap
	piece := modern.OwnedCollectionPiece{CollectionID: "vinyl_records", PieceID: "p1", CostBasisUSD: 100_000, AcquiredTick: 10, InheritedGen: 3}
	resale := modern.EstimateCollectionPieceResaleUSD(piece, 120)
	if resale <= 0 || resale > 65_000 {
		t.Fatalf("collection resale must be <= 65%% of cost basis, got %d", resale)
	}
	if modern.CountOwnedPiecesInCollection([]modern.OwnedCollectionPiece{piece, piece}, "vinyl_records") != 1 {
		t.Fatalf("CountOwnedPiecesInCollection must deduplicate piece IDs")
	}
	if !modern.HasOwnedCollectionPiece([]modern.OwnedCollectionPiece{piece}, "vinyl_records", "p1") {
		t.Fatalf("HasOwnedCollectionPiece should find p1")
	}

	// Homestead grocery offset & capped farmers'-market micro-sales
	hs := &modern.HomesteadState{Kind: modern.HomesteadVineyard, SoilHealth: 90, TendedThisSeason: true, MaturityMonths: 30}
	gOff := modern.HomesteadGroceryOffsetFraction(hs, "autumn")
	if gOff <= 0 || gOff > modern.MaxHomesteadGroceryOffset {
		t.Fatalf("grocery offset out of bounds: %v", gOff)
	}
	medWage := kernel.Amount(500_000)
	saleAut := modern.HomesteadHarvestMicroSaleLocal(hs, medWage, "autumn", false)
	saleWin := modern.HomesteadHarvestMicroSaleLocal(hs, medWage, "winter", false)
	saleHaz := modern.HomesteadHarvestMicroSaleLocal(hs, medWage, "autumn", true)
	if saleAut <= 0 || saleAut > kernel.Amount(float64(medWage)*modern.MaxHomesteadMarketShareWage)+1 {
		t.Fatalf("harvest micro-sale must be >0 and <=12%% median wage, got %d", saleAut)
	}
	if saleWin != 0 || saleHaz >= saleAut {
		t.Fatalf("expected 0 winter sale and lower hazard sale: win=%d haz=%d aut=%d", saleWin, saleHaz, saleAut)
	}

	// Alternative dwellings
	for _, spec := range modern.AllAlternativeDwellingSpecs() {
		if !modern.IsAlternativeHousingMode(spec.Mode) {
			t.Fatalf("expected alternative mode %q valid", spec.Mode)
		}
		if modern.NormalizeHousingMode(spec.Mode) != spec.Mode {
			t.Fatalf("NormalizeHousingMode dropped %q", spec.Mode)
		}
		rent := modern.ComputeHousingMonthlyRent(400_000, 1.0, spec.Mode, "", true, false)
		if rent <= 0 {
			t.Fatalf("expected positive mooring/lot/cohousing monthly cost for %q, got %d", spec.Mode, rent)
		}
		_ = modern.ComputeOvercrowdedSlots(spec.Mode, "", 2)
		_ = modern.OngoingStressLoad(modern.OngoingStressInput{AgeYears: 30, HousingMode: spec.Mode})
	}
}

func TestV2230EdgeCasesAndSeasonalAtmosphereCoverage(t *testing.T) {
	t.Parallel()

	// AllHomesteadSpecs and unknown lookup edge cases
	if len(modern.AllHomesteadSpecs()) != 5 {
		t.Fatalf("expected 5 homestead specs")
	}
	if _, ok := modern.LookupHomesteadSpec("unknown"); ok {
		t.Fatalf("expected unknown homestead lookup false")
	}
	if _, ok := modern.LookupPassionProjectSpec("unknown"); ok {
		t.Fatalf("expected unknown passion project lookup false")
	}
	if _, ok := modern.LookupRoomUpgradeSpec("unknown"); ok {
		t.Fatalf("expected unknown room upgrade lookup false")
	}
	if _, ok := modern.LookupAlternativeDwellingSpec("unknown"); ok {
		t.Fatalf("expected unknown alternative dwelling lookup false")
	}
	if modern.HasOwnedCollectionPiece(nil, "vinyl_records", "p1") {
		t.Fatalf("expected false on empty collection slice")
	}
	if modern.EstimateCollectionPieceResaleUSD(modern.OwnedCollectionPiece{CostBasisUSD: 0}, 10) != 0 {
		t.Fatalf("expected 0 resale on zero cost basis")
	}
	if modern.EstimateCollectionPieceResaleUSD(modern.OwnedCollectionPiece{CostBasisUSD: 100_000, AcquiredTick: 50}, 10) <= 0 {
		t.Fatalf("expected positive resale even when tick < acquiredTick")
	}
	if modern.HomesteadGroceryOffsetFraction(nil, "summer") != 0 {
		t.Fatalf("expected 0 grocery offset for nil homestead")
	}
	if modern.HomesteadGroceryOffsetFraction(&modern.HomesteadState{Kind: "unknown"}, "summer") != 0 {
		t.Fatalf("expected 0 grocery offset for unknown homestead")
	}
	if modern.HomesteadHarvestMicroSaleLocal(nil, 500_000, "autumn", false) != 0 {
		t.Fatalf("expected 0 micro-sale for nil homestead")
	}
	if modern.MaxSanctuaryRoomsForProperty(modern.TierStudio) < 1 || modern.MaxSanctuaryRoomsForProperty(modern.TierPrivateIsland) < 4 {
		t.Fatalf("unexpected MaxSanctuaryRoomsForProperty bounds")
	}

	// Nil / invalid RoutineAlloc fallbacks
	if modern.RoutineAllocBandwidth(nil) != 0 || modern.RoutineAllocStressAmbient(nil) != 0 || modern.RoutineAllocHealthDelta(nil) != 0 {
		t.Fatalf("expected zero deltas for nil RoutineAlloc")
	}
	highWork := [6]uint8{28, 0, 0, 0, 0, 12}
	if modern.RoutineAllocBandwidth(&highWork) != 26 || modern.RoutineAllocStressAmbient(&highWork) <= 0 || modern.RoutineAllocHealthDelta(&highWork) >= 0 {
		t.Fatalf("expected extreme-work routine to hit BW ceiling 26, raise stress, and harm health")
	}
	highRest := [6]uint8{4, 22, 4, 4, 6, 0}
	if modern.RoutineAllocBandwidth(&highRest) != 5 || modern.RoutineAllocHealthDelta(&highRest) <= 0 {
		t.Fatalf("expected high-rest/fitness routine to hit BW floor 5 and add health delta")
	}

	// Seasonal weather atmosphere across northern, southern, tropical latitudes + disasters + all 12 months
	lats := []float64{62.0, 42.0, 12.0, -34.0}
	hazards := []string{"", "drought_heatwave", "flood"}
	for _, lat := range lats {
		for _, haz := range hazards {
			for m := 0; m < 12; m++ {
				for tick := kernel.Tick(0); tick < 6; tick++ {
					atm := modern.ComputeSeasonalWeatherAtmosphere(lat, m, haz, 22307, 1, tick)
					if atm.SeasonKey == "" {
						t.Fatalf("empty SeasonKey for lat=%.1f m=%d", lat, m)
					}
					if atm.UtilitySpikeBps < 0 || atm.UtilitySpikeBps > 2000 {
						t.Fatalf("out-of-bounds UtilitySpikeBps=%d", atm.UtilitySpikeBps)
					}
				}
			}
		}
	}

	// SanitizeFreeText truncation & control chars
	long := modern.SanitizeFreeText("Hello\x00\x1f  world   with   many   spaces   and   very   long   suffix   beyond   forty   runes", 20)
	if len([]rune(long)) > 20 {
		t.Fatalf("expected SanitizeFreeText <= 20 runes, got %q", long)
	}
}
