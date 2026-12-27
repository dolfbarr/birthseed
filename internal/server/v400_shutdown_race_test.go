package server_test

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim/wire"
)

func TestV400ServerCloseRaceAndPostCloseRejection(t *testing.T) {
	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir:     t.TempDir(),
		Seed:        20264101,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	// Hammer the server with concurrent RPCs while multiple goroutines call Close().
	var wg sync.WaitGroup
	start := make(chan struct{})

	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			<-start
			for j := 0; j < 20; j++ {
				switch (worker + j) % 4 {
				case 0:
					_ = srv.Dispatch(ctx, wire.RPCRequest{
						JSONRPC: "2.0",
						ID:      json.RawMessage("1"),
						Method:  "sim.advance",
						Params:  json.RawMessage(`{"ticks":1}`),
					})
				case 1:
					_ = srv.Dispatch(ctx, wire.RPCRequest{
						JSONRPC: "2.0",
						ID:      json.RawMessage("2"),
						Method:  "query.overview",
					})
				case 2:
					_ = srv.Dispatch(ctx, wire.RPCRequest{
						JSONRPC: "2.0",
						ID:      json.RawMessage("3"),
						Method:  "timeline.save",
					})
				case 3:
					_ = srv.Dispatch(ctx, wire.RPCRequest{
						JSONRPC: "2.0",
						ID:      json.RawMessage("4"),
						Method:  "replay.verify",
						Params:  json.RawMessage(`{}`),
					})
				}
			}
		}(i)
	}

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if closeErr := srv.Close(); closeErr != nil {
				t.Errorf("concurrent Close() failed: %v", closeErr)
			}
		}()
	}

	close(start)
	wg.Wait()

	// Idempotent second Close() must succeed cleanly.
	if err := srv.Close(); err != nil {
		t.Fatalf("idempotent Close() failed: %v", err)
	}

	// Capture tick after close and verify post-close RPCs reject cleanly without mutating state.
	tickAfterClose := srv.CurrentTick()
	for _, method := range []string{"sim.advance", "timeline.save", "query.overview", "replay.verify"} {
		resp := srv.Dispatch(ctx, wire.RPCRequest{
			JSONRPC: "2.0",
			ID:      json.RawMessage("99"),
			Method:  method,
			Params:  json.RawMessage(`{"ticks":3}`),
		})
		if resp.Error == nil {
			t.Fatalf("post-close %s unexpectedly succeeded: %+v", method, resp.Result)
		}
		if !strings.Contains(strings.ToLower(resp.Error.Message), "closed") {
			t.Fatalf("post-close %s expected localized closed message, got %q", method, resp.Error.Message)
		}
	}
	if got := srv.CurrentTick(); got != tickAfterClose {
		t.Fatalf("post-close RPC mutated RAM state tick: got %d, want %d", got, tickAfterClose)
	}
}
