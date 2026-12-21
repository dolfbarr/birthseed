package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV212ServerConcurrentRPCAndSubscribersRace(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir: t.TempDir(),
		Seed:    20262122,
		Cadence: kernel.CadenceMonthly,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// Start 4 notification subscribers with rapid churn.
	var pushedCount atomic.Int64
	var subWG sync.WaitGroup
	stopSubs := make(chan struct{})
	for i := 0; i < 4; i++ {
		id, ch := srv.Subscribe()
		subWG.Add(1)
		go func(subID int64, c <-chan wire.RPCNotification) {
			defer subWG.Done()
			defer srv.Unsubscribe(subID)
			for {
				select {
				case <-stopSubs:
					return
				case _, ok := <-c:
					if !ok {
						return
					}
					pushedCount.Add(1)
				}
			}
		}(id, ch)
	}

	// Hammer /rpc concurrently across 8 goroutines with competing idempotency keys, reads, and advances.
	var rpcWG sync.WaitGroup
	var errCount atomic.Int64
	for g := 0; g < 8; g++ {
		worker := g
		rpcWG.Add(1)
		go func() {
			defer rpcWG.Done()
			client := ts.Client()
			call := func(body string) {
				resp, err := client.Post(ts.URL+"/rpc", "application/json", strings.NewReader(body))
				if err != nil {
					errCount.Add(1)
					return
				}
				_ = resp.Body.Close()
				if resp.StatusCode != http.StatusOK {
					errCount.Add(1)
				}
			}
			for iter := 0; iter < 5; iter++ {
				switch (worker + iter) % 4 {
				case 0:
					call(`{"jsonrpc":"2.0","id":1,"method":"query.workstation_bundle","params":{"lang":"en","include_countries":false,"markets_limit":5}}`)
				case 1:
					call(`{"jsonrpc":"2.0","id":2,"method":"sim.preview","params":{"type":"set_focus","payload":{"focus":"recover"}}}`)
				case 2:
					// All workers contend on the same idempotency key for seq-safe exactly-once execution.
					call(`{"jsonrpc":"2.0","id":3,"method":"sim.apply","params":{"type":"set_focus","payload":{"focus":"recover"},"idempotency_key":"shared-race-focus"}}`)
				case 3:
					call(`{"jsonrpc":"2.0","id":4,"method":"sim.advance","params":{"ticks":1,"idempotency_key":"adv-shared-1"}}`)
				}
			}
		}()
	}

	rpcWG.Wait()
	close(stopSubs)
	subWG.Wait()

	if errCount.Load() != 0 {
		t.Fatalf("expected 0 HTTP transport errors under concurrent load, got %d", errCount.Load())
	}
	if pushedCount.Load() == 0 {
		t.Fatalf("expected subscriber push notifications from sim.advance, got 0")
	}
	helloResp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage(`99`), Method: "session.hello"})
	if helloResp.Error != nil {
		t.Fatalf("session.hello post-stress failed: %+v", helloResp.Error)
	}
	hello, ok := helloResp.Result.(wire.SessionHelloDTO)
	if !ok || hello.HeadSeq < 1 || hello.HeadSeq > 2 {
		t.Fatalf("expected exactly-once idempotent head_seq in [1..2], got %+v", hello)
	}
}

func TestV212ServerPersistenceFailureDeterministicReplayRollback(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dataDir := t.TempDir()
	srv, err := server.New(ctx, server.Config{
		DataDir: dataDir,
		Seed:    20262123,
		Cadence: kernel.CadenceMonthly,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// Advance 1 tick cleanly first so durable SQLite has state at tick 1.
	advOK := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "sim.advance",
		Params:  json.RawMessage(`{"ticks":1,"idempotency_key":"good-adv-1"}`),
	})
	if advOK.Error != nil {
		t.Fatalf("initial advance failed: %+v", advOK.Error)
	}
	snapBefore, err := srv.Engine().EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot before fault: %v", err)
	}

	// Inject a SQLite BEFORE INSERT trigger on command_log that forces RecordTurn to fail cleanly.
	if err := sim.InjectTimelineCommandLogWriteFault(ctx, dataDir); err != nil {
		t.Fatalf("InjectTimelineCommandLogWriteFault: %v", err)
	}

	// Both sim.apply and sim.advance must fail with CodePersistenceFailed AND roll back memory identically.
	applyFail := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`2`),
		Method:  "sim.apply",
		Params:  json.RawMessage(`{"type":"set_focus","payload":{"focus":"recover"},"idempotency_key":"fail-apply"}`),
	})
	if applyFail.Error == nil || applyFail.Error.Code != wire.CodePersistenceFailed {
		t.Fatalf("expected CodePersistenceFailed on faulted sim.apply, got %+v", applyFail)
	}
	snapAfterApply, err := srv.Engine().EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot after failed apply: %v", err)
	}
	if !bytes.Equal(snapBefore, snapAfterApply) {
		t.Fatal("in-memory engine state diverged from SQLite after failed sim.apply rollback")
	}

	advFail := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`3`),
		Method:  "sim.advance",
		Params:  json.RawMessage(`{"ticks":1,"idempotency_key":"fail-adv"}`),
	})
	if advFail.Error == nil || advFail.Error.Code != wire.CodePersistenceFailed {
		t.Fatalf("expected CodePersistenceFailed on faulted sim.advance, got %+v", advFail)
	}
	snapAfterAdv, err := srv.Engine().EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot after failed advance: %v", err)
	}
	if !bytes.Equal(snapBefore, snapAfterAdv) {
		t.Fatal("in-memory engine state diverged from SQLite after failed sim.advance rollback")
	}

	// Verify malformed params return CodeInvalidParams (CQ6).
	for _, m := range []string{"locale.catalog", "query.markets", "query.workstation_bundle", "query.chronicle"} {
		bad := srv.Dispatch(ctx, wire.RPCRequest{
			JSONRPC: "2.0",
			ID:      json.RawMessage(`4`),
			Method:  m,
			Params:  json.RawMessage(`"not-an-object"`),
		})
		if bad.Error == nil || bad.Error.Code != wire.CodeInvalidParams {
			t.Fatalf("expected CodeInvalidParams for %s with malformed params, got %+v", m, bad)
		}
	}
}
