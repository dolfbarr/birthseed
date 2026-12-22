package modern

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestV2120BusinessArchetypesAndHospitalityMath(t *testing.T) {
	t.Parallel()

	for _, id := range []string{BizArchetypeSmallRetailShop, BizArchetypeConvenienceMiniMart, BizArchetypeSpecialtyCafeChain} {
		spec, ok := LookupBusinessArchetype(id)
		if !ok || spec.ID != id {
			t.Fatalf("expected canonical archetype %q, got %+v ok=%v", id, spec, ok)
		}
		if !ArchetypeSupportsSector(id, "consumer") {
			t.Fatalf("expected %q to support consumer sector", id)
		}
		if !IsVenueExpandableArchetype(id) {
			t.Fatalf("expected %q to be venue expandable", id)
		}
		if !IsBusinessCompatibleWithCRE("consumer", id, PropClassRetail) {
			t.Fatalf("expected %q compatible with PropClassRetail", id)
		}
	}
	if !IsFranchiseArchetype(BizArchetypeConvenienceMiniMart) || !IsFranchiseArchetype(BizArchetypeSpecialtyCafeChain) || IsFranchiseArchetype(BizArchetypeSmallRetailShop) {
		t.Fatal("unexpected IsFranchiseArchetype results")
	}
	if !IsHospitalityArchetype(BizArchetypeHospitalityVenue) || !IsHospitalityArchetype(BizArchetypeSpecialtyCafeChain) || IsHospitalityArchetype(BizArchetypeSmallRetailShop) {
		t.Fatal("unexpected IsHospitalityArchetype results")
	}

	mKOR, extraKOR := RegionalFranchiseSaturationFactor("KOR", BizArchetypeConvenienceMiniMart)
	mKORCafe, extraKORCafe := RegionalFranchiseSaturationFactor("KOR", BizArchetypeSpecialtyCafeChain)
	mJPN, extraJPN := RegionalFranchiseSaturationFactor("JPN", BizArchetypeConvenienceMiniMart)
	mJPNCafe, _ := RegionalFranchiseSaturationFactor("JPN", BizArchetypeSpecialtyCafeChain)
	mUSA, extraUSA := RegionalFranchiseSaturationFactor("USA", BizArchetypeConvenienceMiniMart)
	mOther, _ := RegionalFranchiseSaturationFactor("KOR", BizArchetypeStandard)
	if mKOR >= 1.0 || extraKOR <= 0 || mKORCafe >= 1.0 || extraKORCafe <= 0 || mJPN >= 1.0 || extraJPN <= 0 || mJPNCafe >= 1.0 {
		t.Fatalf("expected East Asian saturation squeeze, got KOR=(%.2f,%d) cafe=(%.2f,%d) JPN=(%.2f,%d)", mKOR, extraKOR, mKORCafe, extraKORCafe, mJPN, extraJPN)
	}
	if mUSA != 1.0 || extraUSA != 0 || mOther != 1.0 {
		t.Fatalf("expected neutral non-East-Asia / non-franchise factor, got USA=(%.2f,%d) other=%.2f", mUSA, extraUSA, mOther)
	}

	defOps := DefaultHospitalityOps("")
	if defOps.OriginCuisineISO3 != "LOCAL" || defOps.VenueCount != 1 {
		t.Fatalf("unexpected DefaultHospitalityOps: %+v", defOps)
	}
	norm := NormalizeHospitalityOps(&HospitalityOpsState{
		MenuTier:          "invalid",
		HygieneBudgetTier: "invalid",
		KitchenFOHRatio:   0.05,
		HygieneScore:      140,
		StarRating:        9,
		ReputationScore:   140,
		ReviewTrend:       25,
		VenueCount:        99,
	})
	if norm.MenuTier != MenuTierCasual || norm.HygieneBudgetTier != HygieneBudgetStandard ||
		norm.KitchenFOHRatio != 0.25 || norm.HygieneScore != 100 || norm.StarRating != 3 || norm.VenueCount != MaxSMBVenueCount {
		t.Fatalf("unexpected NormalizeHospitalityOps clamp: %+v", norm)
	}
	normNil := NormalizeHospitalityOps(nil)
	if normNil.MenuTier != MenuTierCasual || normNil.VenueCount != 1 {
		t.Fatalf("unexpected nil NormalizeHospitalityOps: %+v", normNil)
	}
	if OptimalKitchenFOHRatio(MenuTierCasual) >= OptimalKitchenFOHRatio(MenuTierBistro) ||
		OptimalKitchenFOHRatio(MenuTierBistro) >= OptimalKitchenFOHRatio(MenuTierFineDining) {
		t.Fatal("expected monotonic OptimalKitchenFOHRatio across menu tiers")
	}
	if HygieneMonthlyCostPctBps(HygieneBudgetMinimal) >= HygieneMonthlyCostPctBps(HygieneBudgetStandard) ||
		HygieneMonthlyCostPctBps(HygieneBudgetStandard) >= HygieneMonthlyCostPctBps(HygieneBudgetStrict) {
		t.Fatal("expected monotonic HygieneMonthlyCostPctBps")
	}

	// Authentic ethnic origin cuisine (birth, visited, heritage) vs unfamiliar foreign concept.
	authBirth := ComputeOriginCuisineDemandMult("KOR", "USA", "KOR", nil, nil)
	authVisit := ComputeOriginCuisineDemandMult("JPN", "USA", "DEU", []string{"JPN"}, nil)
	authHerit := ComputeOriginCuisineDemandMult("ITA", "USA", "USA", nil, []HeritageShare{{EthnicityID: "ita_south", WeightBPS: 5000}})
	unfam := ComputeOriginCuisineDemandMult("THA", "USA", "DEU", nil, nil)
	local := ComputeOriginCuisineDemandMult("LOCAL", "USA", "DEU", nil, nil)
	if authBirth <= 1.0 || authVisit <= 1.0 || authHerit <= 1.0 || unfam >= 1.0 || local != 1.0 {
		t.Fatalf("unexpected origin cuisine multipliers: birth=%.2f visit=%.2f herit=%.2f unfam=%.2f local=%.2f", authBirth, authVisit, authHerit, unfam, local)
	}

	fineOps := HospitalityOpsState{
		MenuTier:          MenuTierFineDining,
		OriginCuisineISO3: "KOR",
		KitchenFOHRatio:   0.60,
		HygieneBudgetTier: HygieneBudgetStrict,
		HygieneScore:      92,
		StarRating:        2,
		ReputationScore:   85,
		VenueCount:        3,
	}
	lowOps := HospitalityOpsState{
		MenuTier:          MenuTierCasual,
		OriginCuisineISO3: "THA",
		KitchenFOHRatio:   0.75,
		HygieneBudgetTier: HygieneBudgetMinimal,
		HygieneScore:      35,
		StarRating:        0,
		ReputationScore:   25,
		VenueCount:        1,
	}
	if ComputeHospitalityRevenueMult(fineOps, "USA", "KOR", nil, nil) <= ComputeHospitalityRevenueMult(lowOps, "USA", "DEU", nil, nil) {
		t.Fatal("expected fine dining high-hygiene authentic venue to out-earn low-hygiene mismatched venue")
	}

	c1 := ComputeVenueExpansionCost(500_000, 1, BizArchetypeHospitalityVenue)
	c3 := ComputeVenueExpansionCost(500_000, 3, BizArchetypeHospitalityVenue)
	if c1 <= 0 || c3 <= c1 {
		t.Fatalf("expected rising venue expansion cost: c1=%d c3=%d", c1, c3)
	}
	if VenueMultiUnitRevenueFactor(1) != 1.0 || VenueMultiUnitRevenueFactor(4) <= VenueMultiUnitRevenueFactor(2) || VenueMultiUnitRevenueFactor(20) != VenueMultiUnitRevenueFactor(MaxSMBVenueCount) {
		t.Fatal("unexpected VenueMultiUnitRevenueFactor curve")
	}
	if !IsValidOriginCuisineChoice("LOCAL", nil) || !IsValidOriginCuisineChoice("KOR", []string{"KOR", "USA"}) || IsValidOriginCuisineChoice("INVALID", nil) {
		t.Fatal("unexpected IsValidOriginCuisineChoice result")
	}
}

func TestV2120InventorLabAndSportsMath(t *testing.T) {
	t.Parallel()

	domains := CanonicalPrototypeDomains()
	if len(domains) != 4 {
		t.Fatalf("expected 4 prototype domains, got %d", len(domains))
	}
	for _, d := range domains {
		if _, ok := LookupPrototypeDomainSpec(d.Domain); !ok {
			t.Fatalf("LookupPrototypeDomainSpec(%q) failed", d.Domain)
		}
	}
	if _, ok := LookupPrototypeDomainSpec("nonexistent"); ok {
		t.Fatal("expected false for unknown prototype domain")
	}

	protos := []PrototypeProject{
		{ID: "p1", Domain: ProtoDomainHardware, Stage: ProtoStagePrototyping, BudgetUSD: 1_000_000, QualityScore: 80, PatentLinked: true},
		{ID: "p2", Domain: ProtoDomainSoftware, Stage: ProtoStageRegulatoryTest, BudgetUSD: 500_000, QualityScore: 70},
		{ID: "p3", Domain: ProtoDomainBiotech, Stage: ProtoStageReady, BudgetUSD: 2_000_000, QualityScore: 85},
	}
	if ActivePrototypeCount(protos) != 2 || ActiveInventorBandwidth(protos) != 2*PrototypeBWPerUnit {
		t.Fatalf("unexpected active prototype count/bw: %d / %d", ActivePrototypeCount(protos), ActiveInventorBandwidth(protos))
	}

	upLic, royLic := ComputePrototypeCommercialReturn(protos[0], ProtoCommercialLicense, 0.20, 2, 0.70)
	upLaunch, royLaunch := ComputePrototypeCommercialReturn(protos[0], ProtoCommercialProductLaunch, 0.20, 2, 0.70)
	upBreakout, royBreakout := ComputePrototypeCommercialReturn(protos[2], ProtoCommercialProductLaunch, 0.30, 3, 0.99)
	upFlop, royFlop := ComputePrototypeCommercialReturn(protos[0], ProtoCommercialLicense, 0.0, 0, 0.10)
	if upLic <= upLaunch || royLaunch <= royLic {
		t.Fatalf("expected license higher upfront & launch higher monthly: lic=(%d,%d) launch=(%d,%d)", upLic, royLic, upLaunch, royLaunch)
	}
	if upBreakout <= upFlop || royBreakout <= royFlop {
		t.Fatalf("expected Pareto breakout > flop: breakout=(%d,%d) flop=(%d,%d)", upBreakout, royBreakout, upFlop, royFlop)
	}
	specBio, _ := LookupPrototypeDomainSpec(ProtoDomainBiotech)
	if royBreakout > specBio.MaxMonthlyCap {
		t.Fatalf("expected royalty capped at %d, got %d", specBio.MaxMonthlyCap, royBreakout)
	}

	discs := CanonicalSportsDisciplines()
	if len(discs) != 12 {
		t.Fatalf("expected 12 sports disciplines, got %d", len(discs))
	}
	for _, d := range discs {
		if _, ok := LookupSportsDiscipline(d.ID); !ok {
			t.Fatalf("LookupSportsDiscipline(%q) failed", d.ID)
		}
	}
	if _, ok := LookupSportsDiscipline("unknown"); ok {
		t.Fatal("expected false for unknown discipline")
	}

	sp := &SportsCareerState{Active: true, DisciplineID: SportDisciplineCombatMMA, DivisionRank: 2, Wins: 14, ChampionshipTitles: 1}
	if ActiveSportsBandwidth(sp) != SportsActiveBWCost || ActiveSportsBandwidth(nil) != 0 {
		t.Fatal("unexpected ActiveSportsBandwidth")
	}

	peak26 := ComputeAthleticPeakFactor(26, 15, 10)
	peak33 := ComputeAthleticPeakFactor(33, 15, 25)
	peak39 := ComputeAthleticPeakFactor(39, 15, 50)
	if peak26 <= peak33 || peak33 <= peak39 {
		t.Fatalf("expected age-30..35+ athletic attrition curve: age26=%.2f age33=%.2f age39=%.2f", peak26, peak33, peak39)
	}
	oddsContender := ComputeSportsBoutWinOdds(26, 16, 90, 5, 25, false)
	oddsTitleAged := ComputeSportsBoutWinOdds(36, 16, 75, 55, 2, true)
	if oddsContender <= oddsTitleAged {
		t.Fatalf("expected young contender odds > aged worn title bout: %.2f vs %.2f", oddsContender, oddsTitleAged)
	}
	purseWin := ComputeSportsPurseUSD(SportDisciplineBoxing, 1, true, true, 80)
	purseLoss := ComputeSportsPurseUSD(SportDisciplineBoxing, 60, false, false, 10)
	if purseWin <= purseLoss || purseWin > 65_000_000 {
		t.Fatalf("unexpected purse bounds: win=%d loss=%d", purseWin, purseLoss)
	}
	tier, mo, dur := ComputeSportsEndorsementOffer(sp, 65, kernel.Tick(10))
	if tier != SportEndorseGlobal || mo <= 0 || dur != 12 {
		t.Fatalf("expected global endorsement for champion, got tier=%s mo=%d dur=%d", tier, mo, dur)
	}
	sp.SuspendedUntilTick = kernel.Tick(20)
	if sTier, _, _ := ComputeSportsEndorsementOffer(sp, 65, kernel.Tick(10)); sTier != SportEndorseNone {
		t.Fatalf("expected endorsement blocked during suspension, got %s", sTier)
	}
	if LeagueForDivisionRank(3, SportLeagueRegional) != SportLeagueWorld ||
		LeagueForDivisionRank(20, SportLeagueRegional) != SportLeagueNational ||
		LeagueForDivisionRank(80, SportLeagueRegional) != SportLeagueRegional ||
		LeagueForDivisionRank(80, "") != SportLeagueRegional {
		t.Fatal("unexpected LeagueForDivisionRank mapping")
	}

	// Cover additional edge cases: teenage athlete peak, regional/national endorsements, unknown prototype/discipline returns.
	if ComputeAthleticPeakFactor(18, 12, 0) <= 0 || ComputeAthleticPeakFactor(20, 12, 0) <= 0 {
		t.Fatal("expected positive youth athletic peak factor")
	}
	spNat := &SportsCareerState{Active: true, DisciplineID: SportDisciplineBoxing, DivisionRank: 12, Wins: 5}
	if tierN, moN, _ := ComputeSportsEndorsementOffer(spNat, 25, kernel.Tick(1)); tierN != SportEndorseNational || moN <= 0 {
		t.Fatalf("expected national endorsement, got %s %d", tierN, moN)
	}
	spReg := &SportsCareerState{Active: true, DisciplineID: SportDisciplineBoxing, DivisionRank: 45, Wins: 2}
	if tierR, moR, _ := ComputeSportsEndorsementOffer(spReg, 5, kernel.Tick(1)); tierR != SportEndorseRegional || moR <= 0 {
		t.Fatalf("expected regional endorsement, got %s %d", tierR, moR)
	}
	spLow := &SportsCareerState{Active: true, DisciplineID: SportDisciplineBoxing, DivisionRank: 80, Wins: 0}
	if tierL, _, _ := ComputeSportsEndorsementOffer(spLow, 0, kernel.Tick(1)); tierL != SportEndorseNone {
		t.Fatalf("expected no endorsement for unranked rookie, got %s", tierL)
	}
	if up, mo := ComputePrototypeCommercialReturn(PrototypeProject{Domain: "unknown"}, ProtoCommercialLicense, 0, 0, 0.5); up != 0 || mo != 0 {
		t.Fatal("expected zero return for unknown prototype domain")
	}
	if ComputeSportsPurseUSD("unknown", 10, true, false, 10) != 0 {
		t.Fatal("expected zero purse for unknown discipline")
	}
	if ComputeVenueExpansionCost(0, 0, "unknown") <= 0 {
		t.Fatal("expected fallback venue expansion cost > 0")
	}
}
