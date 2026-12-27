package modern

import (
	"slices"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450GarageMotorsportAndGamblingCompliance(t *testing.T) {
	t.Parallel()

	// Licensing & jurisdiction helpers.
	if MinCarLicenseAge("USA") != 16 || MinCarLicenseAge("AUS") != 17 || MinCarLicenseAge("DEU") != 18 {
		t.Fatal("MinCarLicenseAge mismatch")
	}
	if MinMopedLicenseAge("DEU") != 15 || MinMopedLicenseAge("GBR") != 16 {
		t.Fatal("MinMopedLicenseAge mismatch")
	}
	if MinGamblingAge("USA") != 21 || MinGamblingAge("DEU") != 18 {
		t.Fatal("MinGamblingAge mismatch")
	}
	if IsCasinoJurisdictionLegal("SAU") || !IsCasinoJurisdictionLegal("USA") {
		t.Fatal("IsCasinoJurisdictionLegal mismatch")
	}

	// VehicleKindForItemDef every branch.
	for _, tc := range []struct {
		def      kernel.ItemDef
		wantKind string
		wantOK   bool
	}{
		{kernel.ItemDef{ID: "x", Surface: kernel.SurfaceCredential}, "", false},
		{kernel.ItemDef{ID: "commuter_scooter_moto"}, VehicleKindMotorbike, true},
		{kernel.ItemDef{ID: "hypercar"}, VehicleKindCollector, true},
		{kernel.ItemDef{ID: "sports_coupe"}, VehicleKindCar, true},
		{kernel.ItemDef{ID: "custom_classic", GrantedTags: []string{"classic_car"}}, VehicleKindCollector, true},
		{kernel.ItemDef{ID: "ebike_moto", Slot: "micro_mobility", GrantedTags: []string{"vehicle"}}, VehicleKindMotorbike, true},
		{kernel.ItemDef{ID: "rare_car", AppreciationPerMonth: 0.005, GrantedTags: []string{"vehicle"}}, VehicleKindCollector, true},
		{kernel.ItemDef{ID: "sedan", GrantedTags: []string{"vehicle"}}, VehicleKindCar, true},
		{kernel.ItemDef{ID: "laptop"}, "", false},
	} {
		k, ok := VehicleKindForItemDef(tc.def)
		if ok != tc.wantOK || k != tc.wantKind {
			t.Fatalf("VehicleKindForItemDef(%s) = (%q,%v), want (%q,%v)", tc.def.ID, k, ok, tc.wantKind, tc.wantOK)
		}
	}

	// SyncGarageFromItems: nil guard, populate from owned KindItems, prune sold, currency conversion, cap enforcement.
	if _, ch := SyncGarageFromItems(nil, nil, nil, nil); ch {
		t.Fatal("nil SyncGarageFromItems must return false")
	}
	comps := kernel.NewComponentRegistry()
	_ = RegisterAll(comps)
	ws := kernel.NewWorldState(4511, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "E", BaseFX: 0.80},
	}, 1, 2, 3)
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	// Pre-seed stale vehicle record that should be pruned.
	_ = kernel.SetComponent(actor, comps, CompGarage, GarageComponent{
		Vehicles: []VehicleRecord{{ID: "veh_old", ItemEntityID: 9999, ItemID: "commuter_car", Kind: VehicleKindCar}},
		NextSeq:  1,
	})
	carEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(carEnt, comps, CompItem, ItemComponent{DefID: "sports_coupe", Currency: "eur", PurchasePrice: 800_000, AcquiredTick: 2})
	motoEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(motoEnt, comps, CompItem, ItemComponent{DefID: "commuter_scooter_moto", Currency: "usd", PurchasePrice: 50_000})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: carEnt.ID, Kind: kernel.RelOwns})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: motoEnt.ID, Kind: kernel.RelOwns})

	gc, changed := SyncGarageFromItems(ws, comps, nil, actor)
	if !changed || len(gc.Vehicles) != 2 {
		t.Fatalf("SyncGarageFromItems got changed=%v len=%d", changed, len(gc.Vehicles))
	}
	if _, _, ok := FindGarageVehicle(gc, gc.Vehicles[0].ID); !ok {
		t.Fatal("FindGarageVehicle failed to find synced vehicle")
	}
	if _, _, ok := FindGarageVehicle(gc, "missing"); ok {
		t.Fatal("FindGarageVehicle found nonexistent vehicle")
	}

	// Valuation, Trade-in, Storage upkeep (>6 vehicles + collector bay + cap), Tuning & Maintenance costs.
	vColl := VehicleRecord{ItemID: "hypercar", Kind: VehicleKindCollector, BaseValueUSD: 100_000_000, Condition: 80, TuningTier: 3, ClassicAppreciation: 0.50}
	vMoto := VehicleRecord{ItemID: "commuter_scooter_moto", Kind: VehicleKindMotorbike, BaseValueUSD: 0, Condition: 50, PurchaseTick: 0}
	if EstimateVehicleCurrentValueUSD(vColl, 100) <= 100_000_000 || EstimateVehicleTradeInValueUSD(vMoto, 300) <= 0 {
		t.Fatal("vehicle valuation / trade-in failed")
	}
	if GarageMonthlyStorageUpkeepUSD(GarageComponent{}) != 0 {
		t.Fatal("empty garage storage must be 0")
	}
	bigGarage := GarageComponent{Vehicles: make([]VehicleRecord, 0, 24)}
	for i := 0; i < 24; i++ {
		bigGarage.Vehicles = append(bigGarage.Vehicles, VehicleRecord{Kind: VehicleKindCollector})
	}
	if up := GarageMonthlyStorageUpkeepUSD(bigGarage); up != 250_000 {
		t.Fatalf("capped big garage storage = %d, want 250000", up)
	}
	smallGarage := GarageComponent{Vehicles: []VehicleRecord{{Kind: VehicleKindCar}, {Kind: VehicleKindCar}, {Kind: VehicleKindCar}}}
	if up := GarageMonthlyStorageUpkeepUSD(smallGarage); up != 17_000 {
		t.Fatalf("3-car storage = %d, want 17000", up)
	}
	if VehicleTuneCostUSD(vColl, 0) != 0 || VehicleTuneCostUSD(vColl, 4) != 0 ||
		VehicleTuneCostUSD(vColl, 3) != 15_000_000 || VehicleTuneCostUSD(vMoto, 1) != 80_000 || VehicleTuneCostUSD(vMoto, 2) != 80_000 {
		t.Fatal("VehicleTuneCostUSD bounds failed")
	}
	if VehicleMaintainCostUSD(VehicleRecord{Condition: 99.8}) != 0 ||
		VehicleMaintainCostUSD(VehicleRecord{BaseValueUSD: 50_000_000, Condition: 10}) != 2_500_000 ||
		VehicleMaintainCostUSD(VehicleRecord{BaseValueUSD: 100_000, Condition: 98}) != 15_000 {
		t.Fatal("VehicleMaintainCostUSD bounds failed")
	}

	// Circuit & street race specs + odds.
	if _, ok := LookupCircuitRaceSpec("bogus"); ok {
		t.Fatal("bogus circuit tier must fail")
	}
	am, okA := LookupCircuitRaceSpec(RaceTierAmateur)
	pr, okP := LookupCircuitRaceSpec(RaceTierPro)
	if !okA || !okP {
		t.Fatal("expected amateur and pro specs")
	}
	for _, id := range []string{"sports_coupe", "hypercar", "classic_collector_car"} {
		w, pod := ComputeCircuitRaceOdds(pr, VehicleRecord{ItemID: id, TuningTier: 3, Condition: 95, RacesEntered: 8}, 16, 15)
		if w <= 0 || pod <= w {
			t.Fatalf("circuit odds invalid for %s: w=%f pod=%f", id, w, pod)
		}
		sw, bust, crash := ComputeStreetRaceProfile(VehicleRecord{ItemID: id, TuningTier: 2, Condition: 40}, 15, 50, 14)
		if sw <= 0 || bust <= 0 || crash <= 0 {
			t.Fatalf("street race profile invalid for %s: %f %f %f", id, sw, bust, crash)
		}
	}
	_ = am

	// Gambling compliance: strictly negative EV, non-interactive posture, zero positive stress buff.
	if _, ok := LookupGamblingProfile("bogus"); ok {
		t.Fatal("bogus gambling profile must fail")
	}
	if g, won := ResolveGamblingPayout(GambleProfileSlotsStandard, 0, 0.5); g != 0 || won {
		t.Fatal("zero stake must return 0,false")
	}
	if g, won := ResolveGamblingPayout("bogus", 10_000, 0.5); g != 0 || won {
		t.Fatal("bogus profile must return 0,false")
	}
	for _, pid := range []string{GambleProfileTableLowEdge, GambleProfileSlotsStandard, GambleProfileHighRoller} {
		sp, ok := LookupGamblingProfile(pid)
		if !ok || !sp.NonInteractiveRiskOnly || sp.ExpectedROI >= 0 {
			t.Fatalf("gambling profile %s violates non-gambling compliance: %+v", pid, sp)
		}
		gross, won := ResolveGamblingPayout(pid, 100_000, 0.99)
		if won || gross >= 100_000 || gross <= 0 {
			t.Fatalf("ResolveGamblingPayout(%s) = (%d,%v), want strictly < stake and won=false", pid, gross, won)
		}
		rd, sd := ComputeGamblingCompulsionDelta(sp, 50_000, 200_000, 4, false)
		if rd <= sp.CompulsionDelta || sd <= 0 {
			t.Fatalf("compulsion/stress delta invalid for %s: rd=%f sd=%f", pid, rd, sd)
		}
	}
}

func TestV450SchoolAndCareersExamsV2170FullCoverage(t *testing.T) {
	t.Parallel()

	// SchoolCalendarCutoffMonth, IsBorderBirthMonth, RelativeAgeAdvantage, ShouldEnterPrimarySchoolAtTick.
	if SchoolCalendarCutoffMonth("JPN") != 4 || SchoolCalendarCutoffMonth("KOR") != 3 ||
		SchoolCalendarCutoffMonth("AUS") != 1 || SchoolCalendarCutoffMonth("USA") != 9 {
		t.Fatal("SchoolCalendarCutoffMonth mismatch")
	}
	if IsBorderBirthMonth("USA", 0) || !IsBorderBirthMonth("AUS", 12) || !IsBorderBirthMonth("USA", 9) || IsBorderBirthMonth("USA", 3) {
		t.Fatal("IsBorderBirthMonth mismatch")
	}
	if RelativeAgeAdvantage("USA", 0, "") != 0 ||
		RelativeAgeAdvantage("USA", 9, SchoolEntryRedshirt) <= RelativeAgeAdvantage("USA", 8, SchoolEntryEarly) {
		t.Fatal("RelativeAgeAdvantage ordering failed")
	}
	if ShouldEnterPrimarySchoolAtTick(PersonComponent{PrimaryEnrolled: true}, 5, 6, "USA", 9) {
		t.Fatal("already enrolled child must return false")
	}
	if !ShouldEnterPrimarySchoolAtTick(PersonComponent{BirthMonth: 0}, 5, 6, "USA", 1) {
		t.Fatal("legacy BirthMonth=0 age-6 transition must return true")
	}
	if !ShouldEnterPrimarySchoolAtTick(PersonComponent{BirthMonth: 5, SchoolEntryChoice: SchoolEntryRedshirt}, 6, 7, "USA", 9) ||
		!ShouldEnterPrimarySchoolAtTick(PersonComponent{BirthMonth: 5, SchoolEntryChoice: SchoolEntryEarly}, 4, 5, "USA", 10) ||
		!ShouldEnterPrimarySchoolAtTick(PersonComponent{BirthMonth: 5}, 7, 8, "USA", 2) ||
		ShouldEnterPrimarySchoolAtTick(PersonComponent{BirthMonth: 5}, 5, 5, "USA", 3) {
		t.Fatal("ShouldEnterPrimarySchoolAtTick edge cases failed")
	}

	// Country secondary tracks, odds delta, Abendgymnasium bridge.
	innHi := InnateAttributes{Intellect: 17, Physique: 16, Charisma: 16, Willpower: 16, Luck: 12}
	innLo := InnateAttributes{Intellect: 6, Physique: 8, Charisma: 8, Willpower: 8, Luck: 8}
	for _, iso := range []string{"DEU", "GBR", "FRA", "JPN", "USA"} {
		hi := AssignCountrySecondaryTrack(iso, 32, innHi, FamilyClassAffluent, ChildSchoolPrivate)
		mid := AssignCountrySecondaryTrack(iso, 22, DefaultInnateAttributes(), FamilyClassMiddleClass, ChildSchoolTutored)
		lo := AssignCountrySecondaryTrack(iso, 10, innLo, FamilyClassExtremePoverty, "")
		if !IsValidSecondaryTrackID(hi) || !IsValidSecondaryTrackID(mid) || !IsValidSecondaryTrackID(lo) {
			t.Fatalf("invalid assigned tracks for %s: %q %q %q", iso, hi, mid, lo)
		}
		if SecondaryTrackUniOddsDelta(hi) <= SecondaryTrackUniOddsDelta(lo) {
			t.Fatalf("secondary track odds ordering failed for %s", iso)
		}
	}
	if IsValidSecondaryTrackID("bogus") || SecondaryTrackUniOddsDelta("bogus") != 0 {
		t.Fatal("bogus track check failed")
	}
	if CanEnrollAbendgymnasium("DEU", SecTrackDACHRealschule, 15) ||
		!CanEnrollAbendgymnasium("DEU", SecTrackDACHRealschule, 18) ||
		!CanEnrollAbendgymnasium("FRA", SecTrackFRALyceePro, 18) ||
		CanEnrollAbendgymnasium("DEU", SecTrackDACHGymnasium, 18) {
		t.Fatal("CanEnrollAbendgymnasium mismatch")
	}

	// Magnet schools.
	if IsValidMagnetSchool("bogus") || MagnetAdmissionOdds("bogus", 50, 80, innHi, nil, "") != 0 {
		t.Fatal("bogus magnet school must fail")
	}
	for _, tc := range []struct {
		kind, act, cong string
	}{
		{MagnetGiftedScience, ChildActOlympiad, CongProdigy},
		{MagnetArts, ChildActArts, ""},
		{MagnetSports, ChildActSports, CongSportsTalent},
	} {
		if !IsValidMagnetSchool(tc.kind) || MagnetAdmissionOdds(tc.kind, 35, 85, innHi, []string{tc.cong}, tc.act) <= 0 {
			t.Fatalf("magnet school %s failed", tc.kind)
		}
		em, hm, _ := MagnetMonthlyBonuses(tc.kind)
		if em <= 1.0 || hm <= 1.0 {
			t.Fatalf("magnet bonuses for %s invalid", tc.kind)
		}
	}
	if em, hm, uw := MagnetMonthlyBonuses("none"); em != 1.0 || hm != 1.0 || uw != 0 {
		t.Fatal("unknown magnet bonus fallback failed")
	}

	// National exams, scores, tiers, deltas.
	for _, iso := range []string{"CHN", "KOR", "JPN", "RUS", "FRA", "GBR", "USA", "BRA"} {
		ex := NationalExamForISO(iso)
		scHi := ComputeNationalExamScore(60, 40, innHi, []string{CongProdigy}, MagnetGiftedScience, SecTrackDACHGymnasium, 2, 0.05, 0.5)
		scLo := ComputeNationalExamScore(15, 85, innLo, []string{CongQuick}, MagnetArts, SecTrackDACHHauptschule, 0, -0.05, -0.5)
		if scHi <= scLo || MaxUniTierForExamScore(ex, 95) != UniTier1GlobalElite ||
			MaxUniTierForExamScore(ex, 72) != UniTier2NationalFlagship ||
			MaxUniTierForExamScore(ex, 55) != UniTier3StandardRegional ||
			MaxUniTierForExamScore(ex, 20) != UniTier4OpenUnderresourced {
			t.Fatalf("exam scoring/tiers failed for %s", iso)
		}
		if ExamScoreUniOddsDelta(ex, 0, UniTier1GlobalElite) != 0 {
			t.Fatal("zero exam score must return 0 delta")
		}
		for _, tier := range []InstitutionTier{UniTier1GlobalElite, UniTier2NationalFlagship, UniTier3StandardRegional, UniTier4OpenUnderresourced} {
			_ = ExamScoreUniOddsDelta(ex, 80, tier)
		}
	}

	// Club tournaments, homeschooling, futoko, bullying, quirks.
	if ClubTournamentLabelKey("JPN", ChildActSports) != "modern.tournament.koshien_interhigh" ||
		ClubTournamentLabelKey("USA", ChildActOlympiad) != "modern.tournament.academic_olympiad" ||
		ClubTournamentLabelKey("USA", ChildActArts) != "modern.tournament.arts_showcase" ||
		ClubTournamentLabelKey("USA", ChildActSports) != "modern.tournament.varsity_nationals" {
		t.Fatal("ClubTournamentLabelKey mismatch")
	}
	for _, tc := range []struct{ act, mag string }{
		{ChildActSports, MagnetSports}, {ChildActCoding, MagnetGiftedScience}, {ChildActArts, MagnetArts},
	} {
		if ClubTournamentAdvanceOdds(2, tc.act, 50, 80, innHi, 40, tc.mag) <= 0 {
			t.Fatalf("ClubTournamentAdvanceOdds failed for %s", tc.act)
		}
	}
	if CanHomeschool("DEU", false) || !CanHomeschool("DEU", true) || !CanHomeschool("USA", false) {
		t.Fatal("CanHomeschool mismatch")
	}
	if FutokoTriggerHazard(40, false, "USA") != 0 || FutokoTriggerHazard(80, true, "JPN") <= FutokoTriggerHazard(80, false, "USA") {
		t.Fatal("FutokoTriggerHazard mismatch")
	}
	for _, path := range []string{BullyPathReportPrincipal, BullyPathTellParents, BullyPathSchoolCounselor, BullyPathBystanderSolid, BullyPathRequestTransfer, "other"} {
		if BullyingResolutionOdds(path, 0.8, ChildSchoolPrivate, 14) <= 0 || BullyingResolutionOdds(path, 0.5, ChildSchoolTutored, 10) <= 0 {
			t.Fatalf("BullyingResolutionOdds failed for %s", path)
		}
	}
	if len(AllPersonalQuirkTags()) != 6 || SampleYouthQuirkTags("USA", nil, nil) != nil {
		t.Fatal("quirk helpers failed")
	}
	rng := kernel.NewRNG(4512, 1)
	for _, iso := range []string{"JPN", "USA"} {
		qs := SampleYouthQuirkTags(iso, []string{"disciplined", "curious", "frugal"}, rng)
		if len(qs) == 0 || !slices.Contains(AllPersonalQuirkTags(), qs[0]) {
			t.Fatalf("SampleYouthQuirkTags(%s) invalid: %v", iso, qs)
		}
	}

	// careers_exams_v2170.go: LocalizedLicenseExamKey, CivilServiceExamForISO, CommodityCycleMultiplier, ForeignRelicensingAdaptationPolicy.
	for _, lic := range []string{"medical_board_license", "bar_exam_license", "teaching_license", "other_cert"} {
		for _, iso := range []string{"USA", "CAN", "GBR", "DEU", "JPN", "FRA", "RUS", "BRA"} {
			if LocalizedLicenseExamKey(lic, iso) == "" {
				t.Fatalf("empty LocalizedLicenseExamKey(%s,%s)", lic, iso)
			}
		}
	}
	for _, iso := range []string{"CHN", "IND", "KOR", "FRA", "USA", "JPN", "BRA"} {
		ex := CivilServiceExamForISO(iso)
		if ex.ID == "" || ex.BaseOdds <= 0 || CivilServiceTagForISO(iso) == "" {
			t.Fatalf("CivilServiceExamForISO(%s) invalid: %+v", iso, ex)
		}
	}
	if !IsCommodityIndexedTrack("mining", "tech") || !IsCommodityIndexedTrack("other", "energy") || IsCommodityIndexedTrack("swe", "tech") {
		t.Fatal("IsCommodityIndexedTrack mismatch")
	}
	comps := kernel.NewComponentRegistry()
	_ = RegisterAll(comps)
	ws := kernel.NewWorldState(4513, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
	if CommodityCycleMultiplier(nil, nil, 0) != 1.0 {
		t.Fatal("nil ws CommodityCycleMultiplier must be 1.0")
	}
	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, comps, CompMarket, MarketComponent{AssetClass: AssetClassCommodity, Price: 12_000})
	mr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: MacroRegimePoolDefID, Alive: true})
	_ = kernel.SetComponent(mr, comps, CompMacroRegime, MacroRegimeComponent{ActiveShocks: []ActiveMacroShock{{Kind: ShockEnergy, Severity: 1.0}}})
	mult := CommodityCycleMultiplier(ws, comps, cty.ID)
	if mult <= 1.10 || mult > 1.25 {
		t.Fatalf("CommodityCycleMultiplier with high price + energy shock = %f", mult)
	}
	if ApplyCommodityCycleToAmount(0, 1.2) != 0 || ApplyCommodityCycleToAmount(100_000, 1.0) != 100_000 || ApplyCommodityCycleToAmount(100_000, mult) <= 110_000 {
		t.Fatal("ApplyCommodityCycleToAmount mismatch")
	}
	if !HasHostLanguageB2(map[string]float64{LangEnglish: 65}, "USA") || HasHostLanguageB2(map[string]float64{LangJapanese: 20}, "JPN") {
		t.Fatal("HasHostLanguageB2 mismatch")
	}
	if reqB2, mo := ForeignRelicensingAdaptationPolicy("USA", "USA", "medical_board_license"); reqB2 || mo != 0 {
		t.Fatal("same-country relicensing must need 0 months")
	}
	if reqB2, mo := ForeignRelicensingAdaptationPolicy("JPN", "USA", "medical_board_license"); !reqB2 || mo != 12 {
		t.Fatalf("cross-system medical adaptation got (%v,%d), want (true,12)", reqB2, mo)
	}
	if reqB2, mo := ForeignRelicensingAdaptationPolicy("JPN", "USA", "bar_exam_license"); !reqB2 || mo != 6 {
		t.Fatalf("cross-system legal adaptation got (%v,%d), want (true,6)", reqB2, mo)
	}
	if reqB2, mo := ForeignRelicensingAdaptationPolicy("USA", "GBR", "bar_exam_license"); !reqB2 || (mo != 3 && mo != 6) {
		t.Fatalf("USA->GBR legal adaptation got (%v,%d), want (true,3|6)", reqB2, mo)
	}
	if reqB2, mo := ForeignRelicensingAdaptationPolicy("DEU", "AUT", "bar_exam_license"); reqB2 || mo != 3 {
		t.Fatalf("EU bloc DEU->AUT legal adaptation got (%v,%d), want (false,3)", reqB2, mo)
	}
	if reqB2, mo := ForeignRelicensingAdaptationPolicy("DEU", "BRA", "bar_exam_license"); !reqB2 || (mo != 3 && mo != 6) {
		t.Fatalf("same-family civil law DEU->BRA legal adaptation got (%v,%d)", reqB2, mo)
	}
	if reqB2, mo := ForeignRelicensingAdaptationPolicy("USA", "CAN", "medical_board_license"); reqB2 || mo != 3 {
		t.Fatalf("MRA medical adaptation got (%v,%d), want (false,3)", reqB2, mo)
	}
	if reqB2, mo := ForeignRelicensingAdaptationPolicy("JPN", "USA", "other_license"); reqB2 || mo != 0 {
		t.Fatal("non-medical/legal license must not require adaptation")
	}
}
