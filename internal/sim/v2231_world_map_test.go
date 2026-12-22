package sim_test

import (
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/packs"
)

func TestV2231WireWorldCountriesReturnsAll186CountriesENAndRU(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewModernEngine(20260231, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}

	enRows := eng.WireWorldCountries("en")
	if len(enRows) != packs.ExpectedWorldDataCountries {
		t.Fatalf("WireWorldCountries(en) len = %d, want %d", len(enRows), packs.ExpectedWorldDataCountries)
	}
	ruRows := eng.WireWorldCountries("ru")
	if len(ruRows) != packs.ExpectedWorldDataCountries {
		t.Fatalf("WireWorldCountries(ru) len = %d, want %d", len(ruRows), packs.ExpectedWorldDataCountries)
	}

	seen := make(map[string]bool, len(enRows))
	activeCount := 0
	catalogCount := 0
	for i, r := range enRows {
		if r.ISO3 == "" || len(r.ISO3) != 3 {
			t.Fatalf("row %d invalid ISO3 %q", i, r.ISO3)
		}
		if seen[r.ISO3] {
			t.Fatalf("duplicate ISO3 %q in WireWorldCountries", r.ISO3)
		}
		seen[r.ISO3] = true
		if r.Name == "" {
			t.Fatalf("empty EN name for %s", r.ISO3)
		}
		if r.CitiesCount <= 0 {
			t.Fatalf("expected positive CitiesCount for %s, got %d", r.ISO3, r.CitiesCount)
		}
		if r.Active {
			activeCount++
		} else {
			catalogCount++
		}
	}
	if activeCount < 6 {
		t.Fatalf("expected at least 6 active SimLOD countries, got %d", activeCount)
	}
	if catalogCount < 170 {
		t.Fatalf("expected >= 170 catalog countries appended, got %d", catalogCount)
	}

	// Verify RU localization populated across catalog countries (e.g., FRA/JPN/BRA/SGP).
	ruByISO := make(map[string]string, len(ruRows))
	for _, r := range ruRows {
		ruByISO[r.ISO3] = r.Name
	}
	for _, iso := range []string{"DEU", "FRA", "SGP", "JPN", "BRA"} {
		if ruByISO[iso] == "" {
			t.Fatalf("missing RU name for %s", iso)
		}
	}
}
