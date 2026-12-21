package server_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV270NextGenQueriesAndAdultShowcase(t *testing.T) {
	ctx := context.Background()
	launchOpts := sim.DefaultLaunchOptions()
	launchOpts.Mode = "custom_birth"
	launchOpts.QuickStartPreset = "age35_mid_family"

	srv, err := server.New(ctx, server.Config{
		DataDir:       t.TempDir(),
		Seed:          20260701,
		Cadence:       kernel.CadenceMonthly,
		DefaultLang:   "en",
		LaunchOptions: &launchOpts,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	dispatch := func(method string, params any) wire.RPCResponse {
		t.Helper()
		var raw json.RawMessage
		if params != nil {
			b, err := json.Marshal(params)
			if err != nil {
				t.Fatalf("marshal %s: %v", method, err)
			}
			raw = b
		}
		return srv.Dispatch(ctx, wire.RPCRequest{
			JSONRPC: "2.0",
			ID:      json.RawMessage("1"),
			Method:  method,
			Params:  raw,
		})
	}

	// Verify OverviewDTO includes BiologicalSex, GenderIdentity, RomanticOrientation, and Adult Age 35.
	ovResp := dispatch("query.overview", map[string]any{"lang": "en"})
	if ovResp.Error != nil {
		t.Fatalf("query.overview error: %+v", ovResp.Error)
	}
	rawOv, _ := json.Marshal(ovResp.Result)
	var ov wire.OverviewDTO
	if err := json.Unmarshal(rawOv, &ov); err != nil {
		t.Fatalf("unmarshal overview: %v", err)
	}
	if ov.AgeYears != 35 {
		t.Fatalf("expected adult quickstart age 35, got %d", ov.AgeYears)
	}
	if ov.BiologicalSex == "" || ov.GenderIdentity == "" || ov.RomanticOrientation == "" {
		t.Fatalf("expected identity fields populated in overview, got sex=%q gender=%q orient=%q",
			ov.BiologicalSex, ov.GenderIdentity, ov.RomanticOrientation)
	}

	// Verify VitalStatusDTO 5-pillar fields.
	vsResp := dispatch("query.vital_status", map[string]any{"lang": "en"})
	if vsResp.Error != nil {
		t.Fatalf("query.vital_status error: %+v", vsResp.Error)
	}
	rawVS, _ := json.Marshal(vsResp.Result)
	var vs wire.VitalStatusDTO
	if err := json.Unmarshal(rawVS, &vs); err != nil {
		t.Fatalf("unmarshal vital_status: %v", err)
	}
	if vs.BioAge <= 0 || len(vs.Bars) < 3 {
		t.Fatalf("expected BioAge > 0 and >= 3 bars in VitalStatusDTO, got bio=%.1f bars=%d", vs.BioAge, len(vs.Bars))
	}

	// Verify LaunchCatalog includes BiologicalSexes & RomanticOrientations.
	lcResp := dispatch("query.launch_catalog", map[string]any{"lang": "ru", "limit": 5})
	if lcResp.Error != nil {
		t.Fatalf("query.launch_catalog error: %+v", lcResp.Error)
	}
	rawLC, _ := json.Marshal(lcResp.Result)
	var lc sim.LaunchCatalogDTO
	if err := json.Unmarshal(rawLC, &lc); err != nil {
		t.Fatalf("unmarshal launch_catalog: %v", err)
	}
	if len(lc.BiologicalSexes) < 3 || len(lc.RomanticOrientations) < 5 {
		t.Fatalf("expected biological_sexes & romantic_orientations in launch_catalog, got %d / %d",
			len(lc.BiologicalSexes), len(lc.RomanticOrientations))
	}

	// Verify all 17 new v2.7.0 generic queries succeed in both EN and RU.
	views := []string{
		"query.identity",
		"query.balance_sheet",
		"query.tax_breakdown",
		"query.loans",
		"query.mobility",
		"query.estate",
		"query.family_tree",
		"query.markets_extended",
		"query.parenting",
		"query.elder_care",
		"query.family_plan",
		"query.civil_legal",
		"query.credentials",
		"query.subscriptions",
		"query.lifestyle",
		"query.travel",
		"query.world_news",
	}
	for _, lang := range []string{"en", "ru"} {
		for _, v := range views {
			resp := dispatch(v, map[string]any{"lang": lang})
			if resp.Error != nil {
				t.Fatalf("%s (%s) returned error: %+v", v, lang, resp.Error)
			}
			raw, _ := json.Marshal(resp.Result)
			if v == "query.identity" && !strings.Contains(string(raw), "orientation_label") {
				t.Fatalf("query.identity (%s) missing orientation_label: %s", lang, string(raw))
			}
			if v == "query.tax_breakdown" && !strings.Contains(string(raw), "effective_pit_pct") {
				t.Fatalf("query.tax_breakdown (%s) missing effective_pit_pct: %s", lang, string(raw))
			}
			if v == "query.balance_sheet" && !strings.Contains(string(raw), "total_assets") {
				t.Fatalf("query.balance_sheet (%s) missing total_assets: %s", lang, string(raw))
			}
			if v == "query.family_tree" && !strings.Contains(string(raw), "dynasty_gen") {
				t.Fatalf("query.family_tree (%s) missing dynasty_gen: %s", lang, string(raw))
			}
		}
	}

	// Verify unknown query still returns method-not-found error cleanly.
	unk := dispatch("query.nonexistent_v270", map[string]any{"lang": "en"})
	if unk.Error == nil {
		t.Fatalf("expected error for unknown query view")
	}
}
