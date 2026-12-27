package modern

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestV450VerticalsRhythmSanctuaryHealthAndIDLaw(t *testing.T) {
	// v2120_operational_verticals.go: HospitalityOps, OriginCuisine, RevenueMult, VenueExpansion, Prototypes, Sports.
	normH := NormalizeHospitalityOps(&HospitalityOpsState{
		MenuTier: "bogus", HygieneBudgetTier: "bogus", KitchenFOHRatio: -1,
		HygieneScore: 0, StarRating: 9, ReputationScore: 0, VenueCount: 99,
	})
	if normH.MenuTier != MenuTierCasual || normH.HygieneBudgetTier != HygieneBudgetStandard ||
		normH.OriginCuisineISO3 != "LOCAL" || normH.StarRating != 3 || normH.VenueCount != MaxSMBVenueCount {
		t.Fatalf("NormalizeHospitalityOps mismatch: %+v", normH)
	}
	if NormalizeHospitalityOps(&HospitalityOpsState{StarRating: -2}).StarRating != 0 {
		t.Fatal("negative star rating must clamp to 0")
	}
	if OptimalKitchenFOHRatio(MenuTierBistro) != 0.50 || OptimalKitchenFOHRatio(MenuTierFineDining) != 0.60 || OptimalKitchenFOHRatio(MenuTierCasual) != 0.40 ||
		HygieneMonthlyCostPctBps(HygieneBudgetMinimal) != 600 || HygieneMonthlyCostPctBps(HygieneBudgetStrict) != 2800 || HygieneMonthlyCostPctBps(HygieneBudgetStandard) != 1500 {
		t.Fatal("hospitality ratio / hygiene cost mismatch")
	}
	if ComputeOriginCuisineDemandMult("JPN", "USA", "USA", []string{"JPN"}, nil) != 1.12 ||
		ComputeOriginCuisineDemandMult("JPN", "USA", "USA", nil, []HeritageShare{{EthnicityID: "jpn_yamato", WeightBPS: 3000}}) != 1.12 ||
		ComputeOriginCuisineDemandMult("JPN", "USA", "USA", nil, nil) != 0.94 ||
		ComputeOriginCuisineDemandMult("LOCAL", "USA", "USA", nil, nil) != 1.0 {
		t.Fatal("ComputeOriginCuisineDemandMult mismatch")
	}
	if ComputeHospitalityRevenueMult(HospitalityOpsState{MenuTier: MenuTierFineDining, HygieneScore: 40, StarRating: 2, ReputationScore: 80}, "USA", "USA", nil, nil) <= 0 ||
		ComputeHospitalityRevenueMult(HospitalityOpsState{MenuTier: MenuTierBistro, HygieneScore: 92}, "USA", "USA", nil, nil) <= 0 {
		t.Fatal("ComputeHospitalityRevenueMult invalid")
	}
	if ComputeVenueExpansionCost(0, 0, "unknown") < 50_000 || VenueMultiUnitRevenueFactor(1) != 1.0 || VenueMultiUnitRevenueFactor(99) <= 3.0 {
		t.Fatal("venue expansion / multi-unit factor mismatch")
	}
	if len(CanonicalPrototypeDomains()) != 4 || ActiveInventorBandwidth([]PrototypeProject{{Stage: ProtoStagePrototyping}, {Stage: ProtoStageRegulatoryTest}, {Stage: ProtoStageReady}}) != 2*PrototypeBWPerUnit {
		t.Fatal("prototype domain / bandwidth mismatch")
	}
	if u0, m0 := ComputePrototypeCommercialReturn(PrototypeProject{Domain: "bogus"}, ProtoCommercialLicense, 0, 0, 0.5); u0 != 0 || m0 != 0 {
		t.Fatal("unknown prototype domain must return 0")
	}
	for _, u := range []float64{0.10, 0.50, 0.80, 0.95, 0.995} {
		for _, mode := range []string{ProtoCommercialLicense, ProtoCommercialProductLaunch} {
			up, mo := ComputePrototypeCommercialReturn(PrototypeProject{
				Domain: ProtoDomainBiotech, BudgetUSD: 10_000_000, QualityScore: 85, PatentLinked: true,
			}, mode, 0.25, 2, u)
			if up <= 0 || mo <= 0 {
				t.Fatalf("prototype return invalid for u=%f mode=%s: %d %d", u, mode, up, mo)
			}
		}
	}
	// Sports bout win odds, purse, endorsements, leagues, cuisine validator.
	for _, rk := range []int{1, 3, 12, 25, 60} {
		if ComputeSportsBoutWinOdds(26, 16, 85, 10, rk, rk == 1) <= 0 {
			t.Fatalf("bout win odds invalid at rank %d", rk)
		}
		if ComputeSportsPurseUSD(SportDisciplineBoxing, rk, true, rk == 1, 70) < 100_000 {
			t.Fatalf("sports purse invalid at rank %d", rk)
		}
	}
	if ComputeSportsPurseUSD("unknown_sport", 1, true, true, 50) != 0 {
		t.Fatal("unknown sport purse must be 0")
	}
	if tier, _, _ := ComputeSportsEndorsementOffer(nil, 80, 10); tier != SportEndorseNone {
		t.Fatal("nil sports state must yield no endorsement")
	}
	if tier, amt, dur := ComputeSportsEndorsementOffer(&SportsCareerState{Active: true, DivisionRank: 1, ChampionshipTitles: 1}, 80, 10); tier != SportEndorseGlobal || amt <= 0 || dur != 12 {
		t.Fatalf("global endorsement mismatch: %s %d %d", tier, amt, dur)
	}
	if tier, _, _ := ComputeSportsEndorsementOffer(&SportsCareerState{Active: true, DivisionRank: 10}, 20, 10); tier != SportEndorseNational {
		t.Fatalf("national endorsement mismatch: %s", tier)
	}
	if tier, _, _ := ComputeSportsEndorsementOffer(&SportsCareerState{Active: true, DivisionRank: 45, Wins: 3}, 5, 10); tier != SportEndorseRegional {
		t.Fatalf("regional endorsement mismatch: %s", tier)
	}
	if tier, _, _ := ComputeSportsEndorsementOffer(&SportsCareerState{Active: true, DivisionRank: 0}, 5, 10); tier != SportEndorseNone {
		t.Fatalf("rank 60 / 0 wins should yield no endorsement, got %s", tier)
	}
	if LeagueForDivisionRank(5, "") != SportLeagueWorld || LeagueForDivisionRank(20, "") != SportLeagueNational ||
		LeagueForDivisionRank(50, "custom") != "custom" || LeagueForDivisionRank(50, "") != SportLeagueRegional {
		t.Fatal("LeagueForDivisionRank mismatch")
	}
	if !IsValidOriginCuisineChoice("", nil) || IsValidOriginCuisineChoice("US", nil) ||
		!IsValidOriginCuisineChoice("JPN", nil) || IsValidOriginCuisineChoice("JPN", []string{"FRA"}) {
		t.Fatal("IsValidOriginCuisineChoice mismatch")
	}

	// agency_rhythm_sanctuary_v2230.go: SanitizeFreeText, RollWhimsAndFear, seasons, rituals, passion projects, sanctuary rooms, collections, homesteading.
	if SanitizeFreeText("hello\x00\tworld  extra", 5) != "hello" {
		t.Fatal("SanitizeFreeText truncation mismatch")
	}
	if RollWhimsAndFear(nil, 10, false, false, 0, [4]int8{}, 1, 1, 10) != nil {
		t.Fatal("age < 12 whims must be nil")
	}
	whims := RollWhimsAndFear(
		[]ActiveWhim{
			{ID: "done", Fulfilled: true},
			{ID: "exp", ExpiresTick: 5},
		},
		28, true, true, 55, [4]int8{-40, 30, 50, 30}, 4550, 7, 20,
	)
	if len(whims) == 0 {
		t.Fatal("RollWhimsAndFear returned empty for adult")
	}
	for tk := kernel.Tick(1); tk <= 24; tk++ {
		_ = RollWhimsAndFear(nil, 30, true, true, 55, [4]int8{-50, 20, 60, 20}, 4550, 7, tk)
	}
	for _, month := range []int{0, 1, 3, 6, 9, 11} {
		for _, lat := range []float64{62.0, 35.0, 15.0, -35.0} {
			for tk := kernel.Tick(1); tk <= 12; tk++ {
				_ = ComputeSeasonalWeatherAtmosphere(lat, month, "drought_heatwave", 4551, 3, tk)
				_ = ComputeSeasonalWeatherAtmosphere(lat, month, "", 4551, 3, tk)
			}
		}
	}
	if ComputeRitualsBandwidth(nil, nil) != 0 || ComputeRitualsBandwidth([]string{"r1", "r2", "r3"}, map[string]RitualDef{"r1": {BandwidthCost: 2}}) != 5 {
		t.Fatal("ComputeRitualsBandwidth mismatch")
	}
	if len(AllPassionProjectSpecs()) != 5 || len(AllRoomUpgradeSpecs()) != 7 || len(AllHomesteadSpecs()) != 5 {
		t.Fatal("sanctuary spec counts mismatch")
	}
	if _, ok := LookupPassionProjectSpec("bogus"); ok {
		t.Fatal("unknown passion project must return false")
	}
	if _, ok := LookupRoomUpgradeSpec("bogus"); ok {
		t.Fatal("unknown room upgrade must return false")
	}
	if _, ok := LookupHomesteadSpec("bogus"); ok {
		t.Fatal("unknown homestead must return false")
	}
	if MaxSanctuaryRoomsForProperty("studio") < 1 || MaxSanctuaryRoomsForProperty("mansion") > len(roomUpgradeSpecs) {
		t.Fatal("MaxSanctuaryRoomsForProperty bounds mismatch")
	}
	rooms := []RoomUpgrade{{Kind: RoomHomeLibrary}, {Kind: RoomHomeSaunaGym}, {Kind: RoomSunroomGreenhouse}, {Kind: RoomChefsKitchen}}
	if PropertyRoomsAppraisalLift(rooms) <= 0 || PropertySanctuaryStressAtten(rooms, DecorHeritage) <= 0 {
		t.Fatal("PropertyRoomsAppraisalLift / SanctuaryStressAtten mismatch")
	}
	if EstimateCollectionPieceResaleUSD(OwnedCollectionPiece{CostBasisUSD: 0}, 100) != 0 ||
		EstimateCollectionPieceResaleUSD(OwnedCollectionPiece{CostBasisUSD: 1_000_000, InheritedGen: 5, AcquiredTick: 1}, 200) != 650_000 {
		t.Fatal("EstimateCollectionPieceResaleUSD cap mismatch")
	}
	pieces := []OwnedCollectionPiece{{CollectionID: "stamps", PieceID: "p1"}, {CollectionID: "stamps", PieceID: "p2"}}
	if CountOwnedPiecesInCollection(pieces, "stamps") != 2 || !HasOwnedCollectionPiece(pieces, "stamps", "p1") || HasOwnedCollectionPiece(pieces, "stamps", "p9") {
		t.Fatal("collection ownership helpers mismatch")
	}
	hs := &HomesteadState{Kind: HomesteadVineyard, SoilHealth: 85, TendedThisSeason: true, MaturityMonths: 30}
	if HomesteadGroceryOffsetFraction(nil, "summer") != 0 ||
		HomesteadGroceryOffsetFraction(&HomesteadState{Kind: "bogus"}, "summer") != 0 ||
		HomesteadGroceryOffsetFraction(hs, "spring") <= 0 ||
		HomesteadGroceryOffsetFraction(hs, "winter") <= 0 ||
		HomesteadGroceryOffsetFraction(hs, "autumn") <= 0 {
		t.Fatal("HomesteadGroceryOffsetFraction mismatch")
	}
	if HomesteadHarvestMicroSaleLocal(nil, 400_000, "autumn", false) != 0 ||
		HomesteadHarvestMicroSaleLocal(hs, 400_000, "winter", false) != 0 ||
		HomesteadHarvestMicroSaleLocal(&HomesteadState{Kind: "bogus"}, 400_000, "autumn", false) != 0 ||
		HomesteadHarvestMicroSaleLocal(hs, 400_000, "autumn", true) >= HomesteadHarvestMicroSaleLocal(hs, 400_000, "autumn", false) {
		t.Fatal("HomesteadHarvestMicroSaleLocal mismatch")
	}

	// health.go: pets, Gompertz, mortality hazard, PickDeathCauseKey, ComputeHealthServiceCostLocal.
	if HasActivePaidPet(nil) || HasTherapyPet(nil) || TotalPetsBandwidth(nil) != 0 {
		t.Fatal("nil HealthComponent pet helpers must return false/0")
	}
	hcPets := &HealthComponent{
		Pets: []PetRecord{
			{Species: PetSpeciesDog, TherapyCertified: true},
			{Species: PetSpeciesCat},
			{Species: PetSpeciesHorse},
		},
	}
	if !HasActivePaidPet(hcPets) || !HasTherapyPet(hcPets) || TotalPetsBandwidth(hcPets) <= 6 {
		t.Fatal("pet helpers mismatch")
	}
	lLo, aLo := SolveGompertzParams(30, 0)
	lHi, aHi := SolveGompertzParams(110, 1.5)
	if lLo <= 0 || aLo <= 0 || lHi <= 0 || aHi <= 0 {
		t.Fatal("SolveGompertzParams invalid")
	}
	entDead := &kernel.Entity{Alive: false}
	if ComputeMonthlyMortalityHazard(CountryComponent{}, entDead, PersonComponent{}, nil, 1, 12) != 0 ||
		ComputeMonthlyMortalityHazardPrecomputed(lHi, aHi, 80, PersonComponent{AgeYears: 40}, nil, 1, 0) != 0 {
		t.Fatal("dead / zero-ticks mortality must be 0")
	}
	entLive := &kernel.Entity{Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 60}}
	qLive := ComputeMonthlyMortalityHazard(
		CountryComponent{LifeExpectancy: 35}, entLive,
		PersonComponent{AgeYears: 65, Traits: []string{"cautious"}},
		&HealthComponent{
			Chronics:       []ChronicCondition{{Kind: "cardiovascular", Stage: "managed"}, {Kind: "copd", Stage: "uncontrolled"}},
			Acute:          &AcuteEpisode{Severity: "severe", TreatedTier: "none"},
			AllostaticLoad: 60,
		}, 0, 12,
	)
	if qLive <= 0 || MonthlyAgingHealthWear(70, InnateAttributes{Physique: 10}, nil) <= 0 {
		t.Fatal("mortality / aging wear invalid")
	}
	// PickDeathCauseKey across every branch.
	if PickDeathCauseKey(50, 80, 20, false, &HealthComponent{Injury: &InjuryCondition{Severity: "severe"}}) != DeathCauseInjuryTrauma ||
		PickDeathCauseKey(50, 80, 20, false, &HealthComponent{Acute: &AcuteEpisode{Severity: "severe", Kind: "burnout_cardiac_flare"}}) != DeathCauseCardiovascular ||
		PickDeathCauseKey(50, 80, 20, false, &HealthComponent{Acute: &AcuteEpisode{Severity: "severe", Vector: "cmnn"}}) != DeathCauseInfectiousDisease ||
		PickDeathCauseKey(50, 80, 20, false, &HealthComponent{Acute: &AcuteEpisode{Severity: "severe", Kind: "other"}}) != DeathCauseHealthFailure ||
		PickDeathCauseKey(50, 80, 20, false, &HealthComponent{Chronics: []ChronicCondition{{Kind: "cardiovascular"}}}) != DeathCauseCardiovascular ||
		PickDeathCauseKey(50, 80, 20, false, &HealthComponent{Chronics: []ChronicCondition{{Kind: "copd"}}}) != DeathCauseRespiratoryNCD ||
		PickDeathCauseKey(40, 80, 20, false, &HealthComponent{Habits: []HabitTrackState{{Kind: HabitSubstance, Stage: HabitStageDependent}}}) != DeathCauseSubstanceOverdose ||
		PickDeathCauseKey(40, 80, 20, false, &HealthComponent{Habits: []HabitTrackState{{Kind: HabitAlcohol, Stage: HabitStageDependent}}}) != DeathCauseLiverFailure ||
		PickDeathCauseKey(40, 80, 90, true, nil) != DeathCauseChronicBurnout ||
		PickDeathCauseKey(80, 80, 10, false, nil) != DeathCauseOldAge ||
		PickDeathCauseKey(40, 80, 10, false, nil) != DeathCauseHealthFailure {
		t.Fatal("PickDeathCauseKey branch mismatch")
	}
	comps := kernel.NewComponentRegistry()
	_ = RegisterAll(comps)
	ws := kernel.NewWorldState(4552, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "eur", Symbol: "E", BaseFX: 0.90}}, 1, 2, 3)
	ws.RedenomFactor = map[kernel.ResourceID]float64{"eur": 1.0}
	if ComputeHealthServiceCostLocal(ws, comps, &CityComponent{}, &CountryComponent{Currency: "eur", GDPPerCapitaUSD: 45_000}, 0, 0.5) != 0 ||
		ComputeHealthServiceCostLocal(ws, comps, &CityComponent{}, &CountryComponent{Currency: "eur", GDPPerCapitaUSD: 45_000}, 100_000, -1) <= 0 {
		t.Fatal("ComputeHealthServiceCostLocal mismatch")
	}

	// identity_family_law.go: EffectiveUnionTierForCity, CanEnterSameSexUnion, NormalizedGender, IsSameSexCouple, EvaluateForeignUnionOnRelocation, CanAccessSurrogacy, EligibleForSOGIESCAsylum, IdentitySocialStressDelta.
	if EffectiveUnionTierForCity("ZZZ", "") != UnionUnrecognizedLegal {
		t.Fatal("unknown ISO union tier must default to unrecognized_legal")
	}
	if m, cu := CanEnterSameSexUnion("ZZZ"); m || cu {
		t.Fatal("unknown ISO cannot enter same-sex union")
	}
	if m, cu := CanEnterSameSexUnion("ITA"); m || !cu {
		t.Fatal("ITA should allow civil union")
	}
	if NormalizedGender(PersonComponent{BiologicalSex: BioSexFemale}) != GenderWoman ||
		!IsSameSexCouple(PersonComponent{GenderIdentity: GenderNonBinary}, PersonComponent{BiologicalSex: BioSexMale}) {
		t.Fatal("NormalizedGender / IsSameSexCouple mismatch")
	}
	if st, vis := EvaluateForeignUnionOnRelocation("ZZZ", true, true); st != "unrecognized" || vis {
		t.Fatal("unknown ISO foreign union mismatch")
	}
	for _, iso := range []string{"USA", "ITA", "POL", "ROU", "SAU"} {
		_, _ = EvaluateForeignUnionOnRelocation(iso, true, true)
		_, _ = EvaluateForeignUnionOnRelocation(iso, true, false)
	}
	if ok, _, _ := CanAccessSurrogacy("ZZZ", false, true, true); ok {
		t.Fatal("unknown ISO surrogacy must be false")
	}
	if ok, _, key := CanAccessSurrogacy("RUS", true, true, true); ok || key != "modern.err.surrogacy_hetero_only" {
		t.Fatalf("RUS same-sex surrogacy = (%v,%s)", ok, key)
	}
	if ok, _, key := CanAccessSurrogacy("RUS", false, false, true); ok || key != "modern.err.surrogacy_married_required" {
		t.Fatalf("RUS unmarried surrogacy = (%v,%s)", ok, key)
	}
	if ok, _, key := CanAccessSurrogacy("RUS", false, true, false); ok || key != "modern.err.surrogacy_citizen_required" {
		t.Fatalf("RUS non-citizen surrogacy = (%v,%s)", ok, key)
	}
	if ok, _, _ := CanAccessSurrogacy("RUS", false, true, true); !ok {
		t.Fatal("RUS married hetero citizen surrogacy should pass")
	}
	if ok, _, _ := CanAccessSurrogacy("GBR", false, true, true); !ok {
		t.Fatal("GBR altruistic surrogacy should pass")
	}
	if ok, _, _ := CanAccessSurrogacy("DEU", false, true, true); ok {
		t.Fatal("DEU banned surrogacy must be false")
	}
	// SOGIESC asylum across capital, prison, LGR-restricted, documented persecution, and unknown ISO.
	if el, _ := EligibleForSOGIESCAsylum("ZZZ", "", BioSexMale, GenderMan, OrientHomo, true); el {
		t.Fatal("unknown ISO SOGIESC asylum must be false")
	}
	if el, b := EligibleForSOGIESCAsylum("IRN", "", BioSexFemale, GenderMan, OrientHomo, true); !el || b < 2.0 {
		t.Fatalf("IRN SOGIESC asylum mismatch: %v %f", el, b)
	}
	if el, b := EligibleForSOGIESCAsylum("RUS", "", BioSexMale, GenderWoman, OrientHomo, true); !el || b <= 0 {
		t.Fatalf("RUS SOGIESC asylum mismatch: %v %f", el, b)
	}
	// IdentitySocialStressDelta across bands 1..5, discreet vs open, metro vs non-metro.
	if IdentitySocialStressDelta("ZZZ", "", true, false, false) != 0 ||
		IdentitySocialStressDelta("USA", "", false, false, false) != 0 {
		t.Fatal("IdentitySocialStressDelta guard mismatch")
	}
	for _, iso := range []string{"IRN", "RUS", "POL", "JPN", "NLD"} {
		_ = IdentitySocialStressDelta(iso, "modern:city:tokyo", true, true, false)
		_ = IdentitySocialStressDelta(iso, "rural_town", true, false, false)
		_ = IdentitySocialStressDelta(iso, "modern:city:london", true, false, false)
	}
}
