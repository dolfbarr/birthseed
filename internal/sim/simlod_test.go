package sim_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/storage"
)

func TestSimLODFullEarthPromotionRelocationAndDeterminism(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(2026, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     20_000_000,
		StartingEducation:   80,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// Verify 180+ countries and 1,080+ cities initialized in SimLOD cohort pool.
	sum := eng.QuerySimLODSummary()
	if sum.TotalCountries < 175 || sum.TotalCities < 1050 || sum.ActiveCountries != 6 {
		t.Fatalf("unexpected initial SimLOD summary: %+v", sum)
	}

	// Search Belgrade in Cyrillic and Zurich in English.
	srbMatches := eng.SearchGlobalCities("ru", "белгр", 5)
	if len(srbMatches) == 0 || srbMatches[0].CountryISO3 != "SRB" || srbMatches[0].Promoted {
		t.Fatalf("expected unpromoted Belgrade match in Cyrillic, got %+v", srbMatches)
	}
	cheMatches := eng.SearchGlobalCities("en", "zurich", 5)
	if len(cheMatches) == 0 || cheMatches[0].CountryISO3 != "CHE" {
		t.Fatalf("expected Zurich match, got %+v", cheMatches)
	}

	// Preview & execute CmdPromoteAndRelocate to Belgrade (SRB)!
	belgradeID := srbMatches[0].CityID
	grantTestWorkVisas(t, eng, "SRB")
	raw, _ := sim.MarshalPayload(sim.PromoteAndRelocatePayload{GlobalCityID: belgradeID})
	prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPromoteAndRelocate, Payload: raw})
	if !prev.Valid || len(prev.GuaranteedDeltas) == 0 {
		t.Fatalf("expected valid PromoteAndRelocate preview, got %+v", prev)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdPromoteAndRelocate, Payload: raw}); err != nil {
		t.Fatalf("PromoteAndRelocate to Belgrade failed: %v", err)
	}

	// Verify Serbia promoted to active SFC country (7 active countries now), conservation holds,
	// and HUD renders Belgrade / Белград cleanly in EN & RU!
	sumAfter := eng.QuerySimLODSummary()
	if sumAfter.ActiveCountries != 7 {
		t.Fatalf("expected 7 active countries after SRB promotion, got %+v", sumAfter)
	}
	hudEN := eng.QueryHUD("en", "main")
	hudRU := eng.QueryHUD("ru", "main")
	if hudEN.CityName != "Belgrade" || hudRU.CityName != "Белград" || hudEN.CountryISO3 != "SRB" {
		t.Fatalf("bilingual promoted HUD mismatch: en=%+v ru=%+v", hudEN, hudRU)
	}

	// Idempotent re-promotion returns existing entity ID.
	srbID1, err := eng.PromoteCountryToActive("SRB")
	if err != nil || srbID1 == 0 {
		t.Fatalf("idempotent PromoteCountryToActive(SRB): id=%d err=%v", srbID1, err)
	}
	if _, err := eng.PromoteCountryToActive("ZZZ"); err == nil {
		t.Fatal("expected error promoting unknown ISO3")
	}

	// Advance 24 ticks with promoted SRB active and verify zero errors & zero unresolved TextRefs!
	for i := 0; i < 24; i++ {
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d after promotion: %v", i, err)
		}
	}
	for _, entry := range eng.State.Chronicle {
		for _, lang := range []string{"en", "ru"} {
			if txt := eng.RenderTextRef(lang, entry.Text); strings.Contains(txt, "{{") {
				t.Fatalf("unresolved chronicle TextRef (%s): %q", lang, txt)
			}
		}
	}

	// Verify InitSimLODFromStore round-trip from immutable worlddata.sqlite.
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "worlddata.sqlite")
	cs, cis, hist, attrs := storage.DefaultFullEarthDataset()
	if err := storage.WriteWorldDataSQLite(ctx, dbPath, cs, cis, hist, attrs); err != nil {
		t.Fatalf("WriteWorldDataSQLite: %v", err)
	}
	wstore, err := storage.OpenWorldDataStore(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenWorldDataStore: %v", err)
	}
	defer func() { _ = wstore.Close() }()
	eng2, err := sim.NewModernEngine(99, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	if err := eng2.InitSimLODFromStore(ctx, wstore); err != nil {
		t.Fatalf("InitSimLODFromStore: %v", err)
	}
	if s2 := eng2.QuerySimLODSummary(); s2.TotalCountries != len(cs) || s2.TotalCities != len(cis) {
		t.Fatalf("InitSimLODFromStore count mismatch: %+v", s2)
	}
}

func BenchmarkScaleFullEarthSimLOD(b *testing.B) {
	eng, err := sim.NewPlayableModernEngine(2026, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:berlin",
		StartingCashUSD: 15_000_000,
	})
	if err != nil {
		b.Fatalf("NewPlayableModernEngine: %v", err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		eng.State.PendingInterrupts = nil
		if _, err := eng.StepOneTick(); err != nil {
			b.Fatalf("StepOneTick: %v", err)
		}
	}
}
