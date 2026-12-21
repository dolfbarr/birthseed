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

func TestV250ChallengeRPCAndCurrentTick(t *testing.T) {
	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir:     "",
		Seed:        20260501,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	if srv.CurrentTick() != 0 {
		t.Fatalf("expected initial CurrentTick=0, got %d", srv.CurrentTick())
	}

	// challenge.weekly
	weeklyResp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: "challenge.weekly"})
	if weeklyResp.Error != nil {
		t.Fatalf("challenge.weekly error: %+v", weeklyResp.Error)
	}
	raw, _ := json.Marshal(weeklyResp.Result)
	var sum sim.WeeklyChallengeSummary
	if err := json.Unmarshal(raw, &sum); err != nil || sum.Code == "" {
		t.Fatalf("invalid challenge.weekly payload: %s (%v)", string(raw), err)
	}

	// challenge.decode (valid & invalid)
	decParams, _ := json.Marshal(map[string]string{"code": sum.Code})
	decResp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("2"), Method: "challenge.decode", Params: decParams})
	if decResp.Error != nil {
		t.Fatalf("challenge.decode error: %+v", decResp.Error)
	}
	badParams, _ := json.Marshal(map[string]string{"code": "BS25-BROKEN"})
	badResp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("3"), Method: "challenge.decode", Params: badParams})
	if badResp.Error == nil {
		t.Fatal("expected error for broken challenge code")
	}

	// challenge.start with explicit code
	startResp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("4"), Method: "challenge.start", Params: decParams})
	if startResp.Error != nil {
		t.Fatalf("challenge.start error: %+v", startResp.Error)
	}
	// challenge.start default weekly (empty params)
	startDef := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("5"), Method: "challenge.start"})
	if startDef.Error != nil {
		t.Fatalf("challenge.start default error: %+v", startDef.Error)
	}
}
