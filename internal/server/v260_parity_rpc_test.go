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

func TestV260WebUIParityRPCs(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	srv, err := server.New(ctx, server.Config{
		DataDir:      dataDir,
		Seed:         20260601,
		Cadence:      kernel.CadenceMonthly,
		DefaultLang:  "en",
		LicensesText: "TEST_LICENSES_MANIFEST_V260",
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

	// 1. query.launch_catalog (empty query + filtered city search)
	catResp := dispatch("query.launch_catalog", map[string]any{"lang": "en", "query": "Zurich", "limit": 10})
	if catResp.Error != nil {
		t.Fatalf("query.launch_catalog error: %+v", catResp.Error)
	}
	rawCat, _ := json.Marshal(catResp.Result)
	var cat sim.LaunchCatalogDTO
	if err := json.Unmarshal(rawCat, &cat); err != nil {
		t.Fatalf("unmarshal LaunchCatalogDTO: %v", err)
	}
	if cat.TotalCountries < 180 || cat.TotalCities < 1000 || len(cat.Cities) == 0 || len(cat.Scenarios) < 10 {
		t.Fatalf("unexpected launch catalog counts: countries=%d cities=%d matched=%d scenarios=%d",
			cat.TotalCountries, cat.TotalCities, len(cat.Cities), len(cat.Scenarios))
	}
	if len(cat.Genders) < 4 || cat.Genders[1].ID != "woman" || cat.Genders[2].ID != "man" || cat.Genders[3].ID != "non_binary" {
		t.Fatalf("expected canonical gender IDs woman/man/non_binary, got %+v", cat.Genders)
	}
	catRU := dispatch("query.launch_catalog", map[string]any{"lang": "ru", "limit": 5})
	if catRU.Error != nil {
		t.Fatalf("query.launch_catalog (ru) error: %+v", catRU.Error)
	}
	rawCatRU, _ := json.Marshal(catRU.Result)
	var dtoRU sim.LaunchCatalogDTO
	if err := json.Unmarshal(rawCatRU, &dtoRU); err != nil {
		t.Fatalf("unmarshal LaunchCatalogDTO (ru): %v", err)
	}
	if len(dtoRU.FamilyClasses) < 6 || dtoRU.FamilyClasses[1].Label == "Extreme Poverty" {
		t.Fatalf("expected localized RU family class labels, got %+v", dtoRU.FamilyClasses)
	}

	// 2. query.sfc_ledger
	ledResp := dispatch("query.sfc_ledger", map[string]any{"lang": "en"})
	if ledResp.Error != nil {
		t.Fatalf("query.sfc_ledger error: %+v", ledResp.Error)
	}
	rawLed, _ := json.Marshal(ledResp.Result)
	if !strings.Contains(string(rawLed), `"conserved":true`) {
		t.Fatalf("expected conserved:true in query.sfc_ledger, got %s", string(rawLed))
	}

	// 3. packs.list & packs.validate & packs.apply
	plResp := dispatch("packs.list", nil)
	if plResp.Error != nil {
		t.Fatalf("packs.list error: %+v", plResp.Error)
	}
	pvResp := dispatch("packs.validate", map[string]any{})
	if pvResp.Error != nil {
		t.Fatalf("packs.validate error: %+v", pvResp.Error)
	}
	paResp := dispatch("packs.apply", map[string]any{"pack_dirs": []string{}, "pack_ids": []string{}})
	if paResp.Error != nil {
		t.Fatalf("packs.apply error: %+v", paResp.Error)
	}

	// 4. timeline.create with custom sandbox fields + advance + replay.export + replay.verify
	createResp := dispatch("timeline.create", map[string]any{
		"name": "Zurich Sandbox",
		"seed": "260001",
		"launch": map[string]any{
			"mode":                "custom_birth",
			"country_iso3":        "CHE",
			"family_wealth_class": "affluent",
			"ironman":             true,
		},
	})
	if createResp.Error != nil {
		t.Fatalf("timeline.create custom_birth error: %+v", createResp.Error)
	}
	advResp := dispatch("sim.advance", map[string]any{
		"timeline_id":     "",
		"idempotency_key": "v260-adv-1",
		"ticks":           1,
	})
	if advResp.Error != nil {
		t.Fatalf("sim.advance error: %+v", advResp.Error)
	}

	expResp := dispatch("replay.export", nil)
	if expResp.Error != nil {
		t.Fatalf("replay.export error: %+v", expResp.Error)
	}
	rawExp, _ := json.Marshal(expResp.Result)
	var expObj struct {
		Bundle sim.ReplayBundle `json:"bundle"`
	}
	if err := json.Unmarshal(rawExp, &expObj); err != nil {
		t.Fatalf("unmarshal replay.export: %v", err)
	}
	verResp := dispatch("replay.verify", map[string]any{"bundle": expObj.Bundle})
	if verResp.Error != nil {
		t.Fatalf("replay.verify error: %+v", verResp.Error)
	}
	rawVer, _ := json.Marshal(verResp.Result)
	var rep sim.ReplayVerifyReport
	if err := json.Unmarshal(rawVer, &rep); err != nil || !rep.Verified {
		t.Fatalf("expected verified replay report, got %s (%v)", string(rawVer), err)
	}

	// 5. meta.licenses
	licResp := dispatch("meta.licenses", nil)
	if licResp.Error != nil {
		t.Fatalf("meta.licenses error: %+v", licResp.Error)
	}
	rawLic, _ := json.Marshal(licResp.Result)
	if !strings.Contains(string(rawLic), "TEST_LICENSES_MANIFEST_V260") {
		t.Fatalf("expected configured LicensesText, got %s", string(rawLic))
	}

	// 6. Stateless replay.export fallback
	statelessSrv, err := server.New(ctx, server.Config{DataDir: "", Seed: 260002, Cadence: kernel.CadenceMonthly})
	if err != nil {
		t.Fatalf("stateless server.New: %v", err)
	}
	stExp := statelessSrv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("2"), Method: "replay.export"})
	if stExp.Error != nil {
		t.Fatalf("stateless replay.export error: %+v", stExp.Error)
	}
}

func TestTick0FreshBootReplayExportVerify(t *testing.T) {
	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir:     t.TempDir(),
		Seed:        42,
		Cadence:     kernel.CadenceQuarterly,
		DefaultLang: "en",
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	expResp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: "replay.export"})
	if expResp.Error != nil {
		t.Fatalf("replay.export error: %+v", expResp.Error)
	}
	rawExp, _ := json.Marshal(expResp.Result)
	var expObj struct {
		Bundle sim.ReplayBundle `json:"bundle"`
	}
	if err := json.Unmarshal(rawExp, &expObj); err != nil {
		t.Fatalf("unmarshal replay.export: %v", err)
	}
	verResp := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage("2"),
		Method:  "replay.verify",
		Params:  mustMarshalJSON(t, map[string]any{"bundle": expObj.Bundle}),
	})
	if verResp.Error != nil {
		t.Fatalf("replay.verify error: %+v", verResp.Error)
	}
	rawVer, _ := json.Marshal(verResp.Result)
	var rep sim.ReplayVerifyReport
	if err := json.Unmarshal(rawVer, &rep); err != nil || !rep.Verified {
		t.Fatalf("tick-0 fresh boot replay.verify failed: %s (err=%v)", string(rawVer), err)
	}
}

func mustMarshalJSON(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}
