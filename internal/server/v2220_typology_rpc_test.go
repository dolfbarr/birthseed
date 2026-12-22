package server_test

import (
	"context"
	"encoding/json"
	"testing"

	"birthseed/internal/server"
	"birthseed/internal/sim/wire"
)

func TestV2220TypologyMyGrainAspirationAndLifeAlbumRPCs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	srv, err := server.New(ctx, server.Config{
		Seed:    222042,
		DataDir: t.TempDir(),
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// 1. query.typology
	rTyp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: "query.typology", Params: json.RawMessage(`{"lang":"en"}`)})
	if rTyp.Error != nil {
		t.Fatalf("query.typology error: %+v", rTyp.Error)
	}

	// 2. query.aspiration_pairs
	rPairs := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("2"), Method: "query.aspiration_pairs", Params: json.RawMessage(`{"lang":"ru"}`)})
	if rPairs.Error != nil {
		t.Fatalf("query.aspiration_pairs error: %+v", rPairs.Error)
	}

	// 3. sim.save_aspiration_profile
	rSave := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage("3"),
		Method:  "sim.save_aspiration_profile",
		Params:  json.RawMessage(`{"lang":"en","choices":[1,1,1,1,1,0,1,0,1,0]}`),
	})
	if rSave.Error != nil {
		t.Fatalf("sim.save_aspiration_profile error: %+v", rSave.Error)
	}

	// 4. query.my_grain
	rGrain := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage("4"),
		Method:  "query.my_grain",
		Params:  json.RawMessage(`{"lang":"en","offset":0,"limit":48}`),
	})
	if rGrain.Error != nil {
		t.Fatalf("query.my_grain error: %+v", rGrain.Error)
	}

	// 5. query.life_album
	rAlbum := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage("5"),
		Method:  "query.life_album",
		Params:  json.RawMessage(`{"lang":"en"}`),
	})
	if rAlbum.Error != nil {
		t.Fatalf("query.life_album error: %+v", rAlbum.Error)
	}

	// 6. Invalid JSON params return CodeInvalidParams.
	rBad := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage("6"),
		Method:  "sim.save_aspiration_profile",
		Params:  json.RawMessage(`{bad`),
	})
	if rBad.Error == nil || rBad.Error.Code != wire.CodeInvalidParams {
		t.Fatalf("expected CodeInvalidParams, got %+v", rBad.Error)
	}
	rBad2 := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage("7"),
		Method:  "query.my_grain",
		Params:  json.RawMessage(`{bad`),
	})
	if rBad2.Error == nil || rBad2.Error.Code != wire.CodeInvalidParams {
		t.Fatalf("expected CodeInvalidParams for query.my_grain, got %+v", rBad2.Error)
	}
}
