package sim

import (
	"strings"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450StoreFormattingComprehensive(t *testing.T) {
	t.Parallel()

	// 1. formatItemCategoryLabel across all categories in EN and RU.
	cats := []string{"gear", "transport", "health", "legal", "credential", "luxury", "utility", "other"}
	for _, c := range cats {
		en := formatItemCategoryLabel(c, false)
		ru := formatItemCategoryLabel(c, true)
		if en == "" || ru == "" || en == ru {
			t.Fatalf("category label mismatch for %q: en=%q ru=%q", c, en, ru)
		}
	}

	// 2. formatItemBonusesText covering every ItemFunctionalEffects field + AppreciationPerMonth + all 5 GrantedModifiers.
	fullDef := kernel.ItemDef{
		AppreciationPerMonth: 0.005,
		Effects: kernel.ItemFunctionalEffects{
			StudyRateBonus:        0.10,
			WorkPerfMonthly:       0.5,
			FreelanceYieldBonus:   0.15,
			RemoteInterviewAdd:    0.08,
			CommuteBWSave:         2,
			RemoteBWSave:          3,
			AmbientStressOffset:   -1.5,
			FoodLivingDiscount:    0.10,
			UtilLivingDiscount:    0.12,
			MedicalCostDiscount:   0.20,
			HealthRegenMonthly:    0.25,
			FriendDecayDiscount:   0.15,
			HobbySpeedBonus:       0.12,
			ResearchOddsBonus:     0.08,
			ExamPassOneShotEdu:    2.5,
			NetworkingBonus:       0.10,
			StartupCostDiscount:   0.10,
			AuditPenaltyDiscount:  0.15,
			DomesticBWSave:        2,
			CrimeHazardDiscount:   0.20,
			TravelLDRStressExempt: true,
			WealthYieldBonusBps:   75,
		},
		GrantedModifiers: []kernel.ItemModDef{
			{Stat: "core:stat:education", Value: 5},
			{Stat: "core:stat:reputation", Value: 4},
			{Stat: "core:stat:health", Value: 3},
			{Stat: "core:stat:stress", Value: -2},
			{Stat: "core:stat:credit_score", Value: 15},
		},
	}
	enTxt := formatItemBonusesText(fullDef, false)
	ruTxt := formatItemBonusesText(fullDef, true)
	if !strings.Contains(enTxt, "+10% Study") || !strings.Contains(enTxt, "No Travel/LDR Stress") || !strings.Contains(enTxt, "Credit +15") {
		t.Fatalf("unexpected EN bonuses text: %q", enTxt)
	}
	if !strings.Contains(ruTxt, "+10% Учёба") || !strings.Contains(ruTxt, "Без стресса от перелётов") || !strings.Contains(ruTxt, "Кредит +15") {
		t.Fatalf("unexpected RU bonuses text: %q", ruTxt)
	}

	// 3. formatItemTagLabel fallback + every canonical tag in EN and RU.
	allTags := []string{
		"drivers_license", "property_insured", "term_life_insured", "basic_insured", "insured",
		"retained_counsel", "home_cooking", "grid_resilient", "climate_controlled", "ergonomic_setup",
		"connected_mobile", "active_commute", "remote_ready", "pro_gear", "vehicle", "ev_drivetrain",
		"executive_polish", "status", "leadership", "fitness_gear", "arts_gear", "maker_gear",
		"transit_pass", "chauffeur_driven", "health_wellness", "home_security", "biometric_sleep",
		"home_medical", "ev_charging", "appreciating_collectible", "fine_watches", "wine_cellar",
		"blue_chip_art", "classic_car", "marine_vessel", "private_aviation", "gym_club",
		"personal_trainer", "domestic_staff", "concierge_medicine", "private_security", "wealth_manager",
		"custom_unknown_tag",
	}
	tagOnlyDef := kernel.ItemDef{GrantedTags: allTags}
	if formatItemBonusesText(tagOnlyDef, false) == "" || formatItemBonusesText(tagOnlyDef, true) == "" {
		t.Fatal("tag-only bonuses text should not be empty")
	}
	for _, tag := range allTags {
		en := formatItemTagLabel(tag, false)
		ru := formatItemTagLabel(tag, true)
		if en == "" || ru == "" {
			t.Fatalf("empty tag label for %q", tag)
		}
		if tag == "custom_unknown_tag" && en != "custom unknown tag" {
			t.Fatalf("unknown tag fallback = %q", en)
		}
	}

	// 4. storeAisleOrder monotonic ordering across all aisles.
	aisles := []string{"tech_office", "mobility", "home_appliances", "personal_luxury", "hobby_fitness", "ultra_luxury", "unknown"}
	for i, a := range aisles {
		if got := storeAisleOrder(a); got != i {
			t.Fatalf("storeAisleOrder(%q) = %d want %d", a, got, i)
		}
	}
}
