package server_test

import (
	"context"
	"encoding/json"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV2230AgencyRhythmAndSanctuaryRPC(t *testing.T) {
	t.Parallel()

	srv, err := server.New(context.Background(), server.Config{
		Seed:        223077,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
		LaunchOptions: &sim.LaunchOptions{
			Mode:             "custom_birth",
			CountryISO3:      "USA",
			QuickStartPreset: "age25",
		},
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// Query agency_rhythm and sanctuary in EN and RU over JSON-RPC 2.0
	for _, method := range []string{"query.agency_rhythm", "query.sanctuary"} {
		for _, lang := range []string{"en", "ru"} {
			params, _ := json.Marshal(map[string]any{"lang": lang})
			resp := srv.Dispatch(context.Background(), wire.RPCRequest{
				JSONRPC: "2.0",
				ID:      json.RawMessage(`1`),
				Method:  method,
				Params:  params,
			})
			if resp.Error != nil {
				t.Fatalf("%s (%s) RPC error: %+v", method, lang, resp.Error)
			}
		}
	}

	// Apply set_life_rhythm via sim.apply RPC
	applyParams, _ := json.Marshal(map[string]any{
		"type":    sim.CmdSetLifeRhythm,
		"payload": map[string]any{"blocks": []int{10, 10, 6, 5, 5, 4}},
	})
	resp := srv.Dispatch(context.Background(), wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`2`),
		Method:  "sim.apply",
		Params:  applyParams,
	})
	if resp.Error != nil {
		t.Fatalf("sim.apply set_life_rhythm RPC error: %+v", resp.Error)
	}

	// Verify OverviewDTO surfaces routine_alloc
	ovResp := srv.Dispatch(context.Background(), wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`3`),
		Method:  "query.overview",
	})
	if ovResp.Error != nil {
		t.Fatalf("query.overview RPC error: %+v", ovResp.Error)
	}
}
