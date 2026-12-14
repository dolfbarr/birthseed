package modern_test

import (
	"math"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestV0211MilestonesWeddingsCaregivingTourismAndPets(t *testing.T) {
	t.Parallel()

	// 1. Milestone birthdays.
	if m, ok := modern.NextCrossedBirthdayMilestone(17, 18, 0); !ok || m != 18 {
		t.Fatalf("expected 18, got %d ok=%v", m, ok)
	}
	if m, ok := modern.NextCrossedBirthdayMilestone(29, 30, 21); !ok || m != 30 {
		t.Fatalf("expected 30, got %d ok=%v", m, ok)
	}
	if m, ok := modern.NextCrossedBirthdayMilestone(29, 41, 21); !ok || m != 40 {
		t.Fatalf("expected highest crossed milestone 40, got %d ok=%v", m, ok)
	}
	if _, ok := modern.NextCrossedBirthdayMilestone(30, 30, 21); ok {
		t.Fatal("expected false when age did not advance")
	}
	if _, ok := modern.NextCrossedBirthdayMilestone(30, 31, 30); ok {
		t.Fatal("expected false when non-milestone birthday")
	}

	// 2. Wedding tiers & multipliers.
	if tiers := modern.AllWeddingTiers(); len(tiers) != 3 {
		t.Fatalf("expected 3 wedding tiers, got %d", len(tiers))
	}
	if modern.NormalizeWeddingTier("LAVISH") != modern.WeddingTierLavish ||
		modern.NormalizeWeddingTier("modest") != modern.WeddingTierModest ||
		modern.NormalizeWeddingTier("invalid") != modern.WeddingTierCourthouse {
		t.Fatal("unexpected NormalizeWeddingTier behavior")
	}
	if modern.WeddingCeremonyUSD(modern.WeddingTierCourthouse) != 0 ||
		modern.WeddingCeremonyUSD(modern.WeddingTierModest) != 800_000 ||
		modern.WeddingCeremonyUSD(modern.WeddingTierLavish) != 3_500_000 {
		t.Fatal("unexpected WeddingCeremonyUSD values")
	}
	if modern.WeddingReliefMultiplier(modern.WeddingTierLavish, true) <= modern.WeddingReliefMultiplier(modern.WeddingTierModest, false) ||
		modern.WeddingReputationDelta(modern.WeddingTierLavish) != 8.0 ||
		modern.WeddingReputationDelta(modern.WeddingTierModest) != 3.0 ||
		modern.WeddingReputationDelta(modern.WeddingTierCourthouse) != 0.0 ||
		modern.WeddingBondDelta(modern.WeddingTierLavish) != 10.0 ||
		modern.WeddingBondDelta(modern.WeddingTierModest) != 5.0 ||
		modern.WeddingBondDelta(modern.WeddingTierCourthouse) != 0.0 {
		t.Fatal("unexpected wedding tier deltas")
	}

	// 3. Parent caregiving BW, cost & stress deltas.
	if modes := modern.AllParentCareModes(); len(modes) != 4 {
		t.Fatalf("expected 4 parent care modes, got %d", len(modes))
	}
	if modern.NormalizeParentCareMode("assisted_facility") != modern.ParentCareFacility ||
		modern.NormalizeParentCareMode("family_hands_on") != modern.ParentCareHandsOn ||
		modern.NormalizeParentCareMode("sibling_split") != modern.ParentCareSiblingSplit ||
		modern.NormalizeParentCareMode("") != modern.ParentCareNone {
		t.Fatal("unexpected NormalizeParentCareMode")
	}
	if modern.ParentCareBandwidth(modern.ParentCareHandsOn) != 8 ||
		modern.ParentCareBandwidth(modern.ParentCareFacility) != 2 ||
		modern.ParentCareBandwidth(modern.ParentCareSiblingSplit) != 4 ||
		modern.ParentCareBandwidth(modern.ParentCareNone) != 0 {
		t.Fatal("unexpected ParentCareBandwidth")
	}
	if modern.ParentCareMonthlyCostLocal(modern.ParentCareFacility, 100_000) != 38_000 ||
		modern.ParentCareMonthlyCostLocal(modern.ParentCareSiblingSplit, 100_000) != 18_000 ||
		modern.ParentCareMonthlyCostLocal(modern.ParentCareHandsOn, 100_000) != 0 ||
		modern.ParentCareMonthlyCostLocal(modern.ParentCareFacility, 0) != 0 {
		t.Fatal("unexpected ParentCareMonthlyCostLocal")
	}
	if modern.ParentCareStressDelta(modern.ParentCareHandsOn) != 1.5 ||
		modern.ParentCareStressDelta(modern.ParentCareFacility) != -1.5 ||
		modern.ParentCareStressDelta(modern.ParentCareSiblingSplit) != -0.5 ||
		modern.ParentCareStressDelta(modern.ParentCareNone) != 0.0 {
		t.Fatal("unexpected ParentCareStressDelta")
	}

	// 4. Estate litigation win odds.
	if o0 := modern.ComputeEstateLitigationWinOdds(false, -1); math.Abs(o0-0.42) > 1e-9 {
		t.Fatalf("unexpected base estate odds %.4f", o0)
	}
	if o1 := modern.ComputeEstateLitigationWinOdds(true, 99); math.Abs(o1-0.87) > 1e-9 {
		t.Fatalf("unexpected capped estate odds %.4f", o1)
	}

	// 5. Destination tourism & tourist visa passport checks.
	if modern.NormalizeTripStyle("LUXURY") != modern.TripStyleLuxury ||
		modern.NormalizeTripStyle("budget") != modern.TripStyleBudget ||
		modern.NormalizeTripStyle("weird") != modern.TripStyleStandard {
		t.Fatal("unexpected NormalizeTripStyle")
	}
	if modern.NormalizeTripCompanions("partner") != modern.TripCompPartner ||
		modern.NormalizeTripCompanions("family") != modern.TripCompFamily ||
		modern.NormalizeTripCompanions("") != modern.TripCompSolo {
		t.Fatal("unexpected NormalizeTripCompanions")
	}
	if c := modern.ComputeDestinationTripUSD(true, modern.TripStyleStandard, modern.TripCompSolo, false); c != 65_000 {
		t.Fatalf("expected standard solo domestic trip 65_000, got %d", c)
	}
	if c := modern.ComputeDestinationTripUSD(false, modern.TripStyleStandard, modern.TripCompSolo, true); c != 55_000 {
		t.Fatalf("expected 75%% vacation home discount on 220_000 -> 55_000, got %d", c)
	}
	if cLux := modern.ComputeDestinationTripUSD(false, modern.TripStyleLuxury, modern.TripCompFamily, false); cLux <= 220_000 {
		t.Fatalf("expected luxury family trip > 220_000, got %d", cLux)
	}
	if cBud := modern.ComputeDestinationTripUSD(false, modern.TripStyleBudget, modern.TripCompPartner, false); cBud >= 220_000*2 {
		t.Fatalf("unexpected budget partner trip %d", cBud)
	}
	shLux := modern.TripReliefShock(modern.TripStyleLuxury, true)
	shBud := modern.TripReliefShock(modern.TripStyleBudget, false)
	shStd := modern.TripReliefShock(modern.TripStyleStandard, false)
	if shLux.ImmediateDelta != -25.0 || shBud.ImmediateDelta != -12.0 || shStd.ImmediateDelta != -16.0 {
		t.Fatalf("unexpected TripReliefShock imm: lux=%v bud=%v std=%v", shLux.ImmediateDelta, shBud.ImmediateDelta, shStd.ImmediateDelta)
	}

	if _, _, blk := modern.RequiresTouristVisa([]string{"USA"}, "PRK", 2000); !blk {
		t.Fatal("expected PRK blocked for tourism")
	}
	if needs, fee, blk := modern.RequiresTouristVisa([]string{"USA"}, "JPN", 35_000); needs || fee != 0 || blk {
		t.Fatalf("expected Tier1 USA->JPN visa-free, got needs=%v fee=%d blk=%v", needs, fee, blk)
	}
	if needs, fee, blk := modern.RequiresTouristVisa([]string{"DEU"}, "FRA", 45_000); needs || fee != 0 || blk {
		t.Fatalf("expected EU bloc DEU->FRA visa-free, got needs=%v fee=%d blk=%v", needs, fee, blk)
	}
	if needs, fee, blk := modern.RequiresTouristVisa([]string{"TUR"}, "USA", 80_000); !needs || fee != 8_000 || blk {
		t.Fatalf("expected Tier2 TUR->USA e-visa $80, got needs=%v fee=%d blk=%v", needs, fee, blk)
	}
	if needs, fee, blk := modern.RequiresTouristVisa([]string{"TUR"}, "IND", 3_000); needs || fee != 0 || blk {
		t.Fatalf("expected Tier2 TUR->IND visa-free, got needs=%v fee=%d blk=%v", needs, fee, blk)
	}
	if needs, fee, blk := modern.RequiresTouristVisa([]string{"NGA"}, "USA", 80_000); !needs || fee != 14_000 || blk {
		t.Fatalf("expected Tier4 NGA->USA visa $140, got needs=%v fee=%d blk=%v", needs, fee, blk)
	}
	if needs, fee, blk := modern.RequiresTouristVisa(nil, "KEN", 2_000); !needs || fee != 4_000 || blk {
		t.Fatalf("expected Tier3 fallback->KEN visa $40, got needs=%v fee=%d blk=%v", needs, fee, blk)
	}

	// 6. 5-Species pets, civic_lifestyle hobbies, and SanitizeFloatDelta.
	if sp := modern.AllPetSpecies(); len(sp) != 5 {
		t.Fatalf("expected 5 pet species, got %d", len(sp))
	}
	for _, s := range modern.AllPetSpecies() {
		if !modern.IsValidPetSpecies(s) {
			t.Fatalf("IsValidPetSpecies(%q) false", s)
		}
		spec := modern.PetSpeciesSpec(s)
		if spec.Species != s || spec.UpkeepUSD <= 0 || spec.BandwidthCost <= 0 {
			t.Fatalf("invalid spec for %s: %+v", s, spec)
		}
	}
	if modern.IsValidPetSpecies("dragon") {
		t.Fatal("expected unknown pet species false")
	}
	hc := &modern.HealthComponent{
		Pets: []modern.PetRecord{
			{ID: "p1", Species: modern.PetSpeciesHorse, ShortfallMonths: 0, TherapyCertified: true},
			{ID: "p2", Species: modern.PetSpeciesBird, ShortfallMonths: 0},
		},
	}
	if !modern.HasTherapyPet(hc) || modern.HasTherapyPet(nil) {
		t.Fatal("unexpected HasTherapyPet")
	}
	if bw := modern.TotalPetsBandwidth(hc); bw != 7 || modern.TotalPetsBandwidth(nil) != 0 {
		t.Fatalf("expected TotalPetsBandwidth=7 (horse 6 + bird 1), got %d", bw)
	}
	civicHob := &modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyVolunteering, Domain: modern.HobbyDomainCivicLifestyle, Tier: modern.HobbyTierCasual, Active: true}},
	}
	att, eff, _ := modern.HobbyPassiveStressContribution(civicHob, 30)
	if math.Abs(att-0.06) > 1e-9 || math.Abs(eff-0.30) > 1e-9 {
		t.Fatalf("unexpected civic_lifestyle buffer: att=%.2f eff=%.2f", att, eff)
	}
	if modern.SanitizeFloatDelta(math.NaN(), 1.5) != 1.5 || modern.SanitizeFloatDelta(2.5, 0) != 2.5 {
		t.Fatal("unexpected SanitizeFloatDelta")
	}
	_ = kernel.Amount(1)
}
