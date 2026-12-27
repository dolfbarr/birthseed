package server_test

import (
	"context"
	"encoding/json"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim/wire"
)

func TestV2160CustomBirthStudioRPCsAndPresets(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir:     t.TempDir(),
		Seed:        2160801,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	call := func(method string, params any) wire.RPCResponse {
		raw, _ := json.Marshal(params)
		return srv.Dispatch(ctx, wire.RPCRequest{
			JSONRPC: "2.0",
			ID:      json.RawMessage("1"),
			Method:  method,
			Params:  raw,
		})
	}

	// 1. query.name_pool with live feminine inflection & dual-surname preview.
	npResp := call("query.name_pool", wire.NamePoolRequestDTO{
		ISO3:              "ESP",
		BiologicalSex:     "female",
		BirthEra:          "2026",
		PreviewGivenEN:    "Sofía",
		PreviewSurname1EN: "García",
		PreviewSurname2EN: "López",
	})
	if npResp.Error != nil {
		t.Fatalf("query.name_pool error: %+v", npResp.Error)
	}
	rawNP, _ := json.Marshal(npResp.Result)
	var np wire.NamePoolResponseDTO
	if err := json.Unmarshal(rawNP, &np); err != nil {
		t.Fatalf("unmarshal NamePoolResponseDTO: %v", err)
	}
	if np.DualSurname != "spanish" || np.PreviewFullNameEN != "Sofía García López" || len(np.GivenNames) == 0 {
		t.Fatalf("unexpected ESP query.name_pool response: %+v", np)
	}

	// 2. query.wildcard_roll (verify JS-safe string encoding & legacy numeric unmarshal compatibility)
	wcResp := call("query.wildcard_roll", wire.WildcardRollRequestDTO{Lang: "en", Seed: wire.NewSeedStr(216088)})
	if wcResp.Error != nil {
		t.Fatalf("query.wildcard_roll error: %+v", wcResp.Error)
	}
	rawWC, _ := json.Marshal(wcResp.Result)
	var wc wire.WildcardRollResponseDTO
	if err := json.Unmarshal(rawWC, &wc); err != nil {
		t.Fatalf("unmarshal WildcardRollResponseDTO: %v", err)
	}
	if wc.Launch.CountryISO3 == "" || wc.PremiseEN == "" || wc.Seed != "216088" {
		t.Fatalf("unexpected query.wildcard_roll response: %+v", wc)
	}
	wcLegacyResp := call("query.wildcard_roll", map[string]any{"lang": "en", "seed": 216088})
	if wcLegacyResp.Error != nil {
		t.Fatalf("query.wildcard_roll legacy numeric seed error: %+v", wcLegacyResp.Error)
	}

	// 3. presets.save -> presets.list -> presets.delete
	saveResp := call("presets.save", wire.CharacterPresetDTO{
		ID:     "warsaw_twin",
		Name:   "Warsaw MZ Twin",
		Launch: wc.Launch,
	})
	if saveResp.Error != nil {
		t.Fatalf("presets.save error: %+v", saveResp.Error)
	}
	listResp := call("presets.list", map[string]any{})
	if listResp.Error != nil {
		t.Fatalf("presets.list error: %+v", listResp.Error)
	}
	rawList, _ := json.Marshal(listResp.Result)
	var list wire.PresetsListDTO
	_ = json.Unmarshal(rawList, &list)
	if len(list.Presets) != 1 || list.Presets[0].ID != "warsaw_twin" {
		t.Fatalf("expected 1 saved preset warsaw_twin, got %+v", list)
	}
	delResp := call("presets.delete", map[string]any{"id": "warsaw_twin"})
	if delResp.Error != nil {
		t.Fatalf("presets.delete error: %+v", delResp.Error)
	}
	rawAfter, _ := json.Marshal(delResp.Result)
	var after wire.PresetsListDTO
	_ = json.Unmarshal(rawAfter, &after)
	if len(after.Presets) != 0 {
		t.Fatalf("expected 0 presets after delete, got %+v", after)
	}
}
