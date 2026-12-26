package sim_test

import (
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV311VersionIs311(t *testing.T) {
	t.Parallel()
	if sim.SimVersion != "3.1.1" {
		t.Fatalf("SimVersion = %q, want 3.1.1", sim.SimVersion)
	}
}

func TestV311SA02SA07RussianGrammaticalGenderOrientationAndReligiosity(t *testing.T) {
	t.Parallel()
	// Male actor must receive masculine forms (Гетероромантичный / Соблюдающий), never feminine.
	engM, err := sim.NewPlayableModernEngine(31102, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		CountryISO3:         "USA",
		StartingAge:         28,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      "man",
		RomanticOrientation: "heteroromantic",
		ReligionOverride:    string(modern.ReligionCatholic),
		ReligiosityOverride: string(modern.ReligiosityObservant),
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(male): %v", err)
	}
	idM := engM.QueryIdentityOverview("ru")
	if idM.OrientationLabel != "Гетероромантичный" {
		t.Fatalf("SA-02 male RU OrientationLabel = %q, want Гетероромантичный", idM.OrientationLabel)
	}
	if idM.ReligiosityLabel != "Соблюдающий" {
		t.Fatalf("SA-07 male RU ReligiosityLabel = %q, want Соблюдающий", idM.ReligiosityLabel)
	}
	if strings.Contains(idM.BeliefSummary, "Соблюдающая") {
		t.Fatalf("SA-07 male RU BeliefSummary leaked feminine form: %q", idM.BeliefSummary)
	}

	// Female actor must receive feminine forms (Гетероромантичная / Соблюдающая).
	engF, err := sim.NewPlayableModernEngine(31103, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		CountryISO3:         "USA",
		StartingAge:         28,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      "woman",
		RomanticOrientation: "heteroromantic",
		ReligionOverride:    string(modern.ReligionCatholic),
		ReligiosityOverride: string(modern.ReligiosityObservant),
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(female): %v", err)
	}
	idF := engF.QueryIdentityOverview("ru")
	if idF.OrientationLabel != "Гетероромантичная" {
		t.Fatalf("SA-02 female RU OrientationLabel = %q, want Гетероромантичная", idF.OrientationLabel)
	}
	if idF.ReligiosityLabel != "Соблюдающая" {
		t.Fatalf("SA-07 female RU ReligiosityLabel = %q, want Соблюдающая", idF.ReligiosityLabel)
	}
}

func TestV311SA19WorldAtlasVisaFreeAndCityCompareRealEffectiveTax(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(31119, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		StartingAge: 28,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// 1. World Atlas US citizen must have Visa-Free / Без виз for DEU, JPN, SGP and high visa_free_count.
	rowsRU := eng.WireWorldCountries("ru")
	rowsEN := eng.WireWorldCountries("en")

	ruByISO := make(map[string]string, len(rowsRU))
	vfCount := 0
	for _, r := range rowsRU {
		ruByISO[r.ISO3] = r.VisaStatus
		if r.VisaFreeCount > vfCount {
			vfCount = r.VisaFreeCount
		}
	}
	for _, iso := range []string{"DEU", "JPN", "SGP"} {
		if got := ruByISO[iso]; got != "Без виз" {
			t.Fatalf("SA-19 US citizen RU WireWorldCountries[%s].VisaStatus = %q, want Без виз", iso, got)
		}
	}
	if vfCount < 100 {
		t.Fatalf("SA-19 US citizen VisaFreeCount = %d, want >= 100", vfCount)
	}
	enByISO := make(map[string]string, len(rowsEN))
	for _, r := range rowsEN {
		enByISO[r.ISO3] = r.VisaStatus
	}
	for _, iso := range []string{"DEU", "JPN", "SGP"} {
		if got := enByISO[iso]; got != "Visa-Free" {
			t.Fatalf("SA-19 US citizen EN WireWorldCountries[%s].VisaStatus = %q, want Visa-Free", iso, got)
		}
	}

	// 2. City Compare for Berlin must report Germany's real non-zero effective tax rate (never 0.0%).
	cmp := eng.QueryCityComparison("ru", []string{"modern:city:berlin"})
	foundBerlin := false
	for _, col := range cmp.Columns {
		if col.CountryISO3 == "DEU" {
			foundBerlin = true
			if col.EstEffectiveTaxPct < 15.0 {
				t.Fatalf("SA-19 Berlin EstEffectiveTaxPct = %.2f%%, want >= 15%% (must not zero out via worldwide expat stub)", col.EstEffectiveTaxPct)
			}
		}
	}
	if !foundBerlin {
		t.Fatal("SA-19 QueryCityComparison did not include Berlin (DEU)")
	}
}

func TestV311SA18QueryItemsEmitsCanonicalCategoryAndAisle(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(31118, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		StartingAge: 28,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	dto, err := eng.WireQueryGenericView("ru", "query.items", nil)
	if err != nil {
		t.Fatalf("WireQueryGenericView(query.items): %v", err)
	}
	sawTech := false
	sawMobility := false
	for _, it := range dto.Items {
		if it["group"] != "catalog" {
			continue
		}
		catID, _ := it["category_id"].(string)
		aisle, _ := it["store_aisle"].(string)
		if catID == "gear" && aisle == "tech_office" {
			sawTech = true
		}
		if catID == "transport" && aisle == "mobility" {
			sawMobility = true
		}
	}
	if !sawTech || !sawMobility {
		t.Fatalf("SA-18 query.items missing canonical category_id/store_aisle (sawTech=%v, sawMobility=%v)", sawTech, sawMobility)
	}
}

func TestV311SA23EstateDistinguishesRelChildFromNonChildHeirs(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(31123, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		StartingAge: 28,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	dto, err := eng.WireQueryGenericView("ru", "query.estate", nil)
	if err != nil {
		t.Fatalf("WireQueryGenericView(query.estate): %v", err)
	}
	if hasChild, _ := dto.Meta["has_living_child"].(bool); hasChild {
		t.Fatal("SA-23 childless 28yo actor should have has_living_child=false")
	}
	for _, h := range dto.Items {
		if isChild, _ := h["is_child"].(bool); isChild {
			t.Fatalf("SA-23 childless actor heir %+v unexpectedly marked is_child=true", h)
		}
	}
}
