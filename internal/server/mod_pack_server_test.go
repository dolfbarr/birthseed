package server_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV212ServerRunsExternalModAndLocaleStarterPacks(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	cases := []struct {
		name         string
		packDir      string
		wantPackID   string
		wantLang     string
		wantCurrency kernel.ResourceID
	}{
		{
			name:         "mod-starter",
			packDir:      filepath.Join("..", "..", "examples", "packs", "mod-starter"),
			wantPackID:   "mod-starter",
			wantLang:     "en",
			wantCurrency: "usd",
		},
		{
			name:         "locale-de-starter",
			packDir:      filepath.Join("..", "..", "examples", "packs", "locale-de-starter"),
			wantPackID:   "locale-de-starter",
			wantLang:     "de",
			wantCurrency: "usd",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv, err := server.New(ctx, server.Config{
				DataDir:    t.TempDir(),
				PackConfig: sim.PackLoadConfig{PackDirs: []string{tc.packDir}},
				Seed:       20262124,
				Cadence:    kernel.CadenceMonthly,
			})
			if err != nil {
				t.Fatalf("server.New(%s): %v", tc.name, err)
			}
			defer func() { _ = srv.Close() }()

			helloResp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: "session.hello"})
			if helloResp.Error != nil {
				t.Fatalf("session.hello: %+v", helloResp.Error)
			}
			hello, ok := helloResp.Result.(wire.SessionHelloDTO)
			if !ok {
				t.Fatalf("unexpected hello type %T", helloResp.Result)
			}
			if !slices.Contains(hello.PackOrder, tc.wantPackID) {
				t.Fatalf("expected pack %q in PackOrder=%v", tc.wantPackID, hello.PackOrder)
			}
			if !slices.Contains(hello.Languages, tc.wantLang) {
				t.Fatalf("expected lang %q in Languages=%v", tc.wantLang, hello.Languages)
			}
			if hello.ReserveCurrency != tc.wantCurrency {
				t.Fatalf("expected reserve currency %q, got %q", tc.wantCurrency, hello.ReserveCurrency)
			}

			// Advance 3 ticks and query workstation bundle cleanly under external pack.
			for i := 0; i < 3; i++ {
				adv := srv.Dispatch(ctx, wire.RPCRequest{
					JSONRPC: "2.0",
					ID:      json.RawMessage(`2`),
					Method:  "sim.advance",
					Params:  json.RawMessage(`{"ticks":1}`),
				})
				if adv.Error != nil && adv.Error.Code != wire.CodeInterruptPending {
					t.Fatalf("sim.advance(%s) tick %d: %+v", tc.name, i, adv.Error)
				}
			}
			bundleResp := srv.Dispatch(ctx, wire.RPCRequest{
				JSONRPC: "2.0",
				ID:      json.RawMessage(`3`),
				Method:  "query.workstation_bundle",
				Params:  json.RawMessage(`{"lang":"en","include_countries":false,"markets_limit":5}`),
			})
			if bundleResp.Error != nil {
				t.Fatalf("workstation_bundle(%s): %+v", tc.name, bundleResp.Error)
			}
		})
	}
}
