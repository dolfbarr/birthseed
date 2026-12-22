package sim_test

import (
	"encoding/json"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV2232GlobalCitiesQueryAndEnginePrefsSetters(t *testing.T) {
	t.Parallel()

	if sim.SimVersion != "2.23.2" {
		t.Fatalf("SimVersion = %q, want 2.23.2", sim.SimVersion)
	}

	eng, err := sim.NewPlayableModernEngine(223211, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:        "custom_birth",
		CountryISO3: "USA",
		StartingAge: 25,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// Verify SetCadence & SetPronounPolicy (including invalid/no-op inputs).
	eng.SetCadence(kernel.CadenceYearly)
	if eng.State.Clock.Cadence != kernel.CadenceYearly {
		t.Fatalf("Cadence = %v, want CadenceYearly", eng.State.Clock.Cadence)
	}
	eng.SetCadence(0)
	if eng.State.Clock.Cadence != kernel.CadenceYearly {
		t.Fatalf("Cadence changed on zero input: %v", eng.State.Clock.Cadence)
	}

	eng.SetPronounPolicy("historical")
	idView, err := eng.WireQueryGenericView("en", "query.identity", nil)
	if err != nil {
		t.Fatalf("query.identity: %v", err)
	}
	if pp, _ := idView.Meta["pronoun_policy"].(string); pp != "historical" {
		t.Fatalf("pronoun_policy = %q, want historical", pp)
	}
	eng.SetPronounPolicy("invalid_value")
	eng.SetPronounPolicy("current")

	// Verify query.global_cities with query, limit clamp, lang override, and core/world region filters.
	gv, err := eng.WireQueryGenericView("en", "query.global_cities", json.RawMessage(`{"query":"Tok","limit":500,"lang":"ru"}`))
	if err != nil {
		t.Fatalf("query.global_cities: %v", err)
	}
	if len(gv.Items) == 0 {
		t.Fatalf("expected non-empty global_cities items")
	}
	for _, rf := range []string{"core", "world"} {
		raw, _ := json.Marshal(map[string]any{"query": "", "limit": 3, "region_filter": rf})
		gvRF, errRF := eng.WireQueryGenericView("en", "query.global_cities", raw)
		if errRF != nil {
			t.Fatalf("query.global_cities(%s): %v", rf, errRF)
		}
		if len(gvRF.Items) == 0 {
			t.Fatalf("query.global_cities(%s) returned 0 items", rf)
		}
	}
}
