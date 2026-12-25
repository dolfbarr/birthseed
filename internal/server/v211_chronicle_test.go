package server

import (
	"context"
	"encoding/json"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV211SimApplyArchivesChronicleDuringWorldNewsCompaction(t *testing.T) {
	ctx := context.Background()
	opts := sim.DefaultLaunchOptions()
	opts.CountryISO3 = "USA"
	opts.StartingAge = 25
	srv, err := New(ctx, Config{
		DataDir:       t.TempDir(),
		Seed:          21105,
		Cadence:       kernel.CadenceMonthly,
		DefaultLang:   "en",
		LaunchOptions: &opts,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// Pre-fill world-news entries to the hysteresis ceiling (200 + 16 = 216) so the next
	// world-news entry triggers compaction (keeping len(Chronicle) <= beforeLen while ChronSeqCounter strictly increases).
	ws := srv.engine.State
	for i := 0; i < 216; i++ {
		ws.ChronSeqCounter++
		ws.AppendChronicle(kernel.ChronicleEntry{
			Seq:       ws.ChronSeqCounter,
			Tick:      ws.Clock.Tick,
			Category:  "macro",
			WorldNews: true,
			Text:      kernel.NewTextRef("modern.chron.macro_shock", nil),
		})
	}
	beforeLen := len(ws.Chronicle)
	beforeSeq := ws.ChronSeqCounter

	// Register a test command that appends a world-news entry so len(Chronicle) stays <= beforeLen.
	const testCmd = "test_v211_compact_chronicle"
	srv.engine.RegisterCommand(testCmd, compactChronicleTestHandler{})

	params, err := json.Marshal(map[string]any{
		"type":            testCmd,
		"payload":         json.RawMessage(`{}`),
		"idempotency_key": "v211-compact-chron-1",
	})
	if err != nil {
		t.Fatalf("marshal params: %v", err)
	}
	resp := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "sim.apply",
		Params:  params,
	})
	if resp.Error != nil {
		t.Fatalf("sim.apply error: %+v", resp.Error)
	}
	if ws.ChronSeqCounter != beforeSeq+1 {
		t.Fatalf("expected ChronSeqCounter=%d, got %d", beforeSeq+1, ws.ChronSeqCounter)
	}
	if len(ws.Chronicle) > beforeLen {
		t.Fatalf("expected world-news compaction to keep len(Chronicle) <= %d, got %d", beforeLen, len(ws.Chronicle))
	}

	// Default personal_feed must exclude world-news entries (UP-55).
	pParams, _ := json.Marshal(map[string]any{"limit": 10})
	pResp := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`2`),
		Method:  "query.chronicle",
		Params:  pParams,
	})
	if pResp.Error != nil {
		t.Fatalf("query.chronicle personal_feed error: %+v", pResp.Error)
	}
	pPage, ok := pResp.Result.(wire.ChroniclePageDTO)
	if !ok {
		t.Fatalf("expected ChroniclePageDTO, got %T", pResp.Result)
	}
	for _, entry := range pPage.Entries {
		if entry.Seq == beforeSeq+1 || entry.WorldNews {
			t.Fatalf("default personal_feed must exclude world-news entry seq=%d: %+v", entry.Seq, entry)
		}
	}

	// Query persisted chronicle page with opt-in include_world_news=true and confirm the compacted entry with Seq == beforeSeq+1 was archived.
	qParams, _ := json.Marshal(map[string]any{"limit": 10, "include_world_news": true})
	qResp := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`3`),
		Method:  "query.chronicle",
		Params:  qParams,
	})
	if qResp.Error != nil {
		t.Fatalf("query.chronicle error: %+v", qResp.Error)
	}
	page, ok := qResp.Result.(wire.ChroniclePageDTO)
	if !ok {
		t.Fatalf("expected ChroniclePageDTO, got %T", qResp.Result)
	}
	found := false
	for _, entry := range page.Entries {
		if entry.Seq == beforeSeq+1 {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected compacted chronicle entry seq=%d to be archived in SQLite, got %+v", beforeSeq+1, page.Entries)
	}
}

type compactChronicleTestHandler struct{}

func (compactChronicleTestHandler) Plan(_ *kernel.WorldState, _ json.RawMessage) (sim.ActionPlan, error) {
	return sim.ActionPlan{CommandType: "test_v211_compact_chronicle"}, nil
}

func (compactChronicleTestHandler) Execute(ctx *kernel.TickContext, _ sim.ActionPlan) error {
	ctx.RecordWorldChronicle("macro", kernel.NewTextRef("modern.chron.macro_shock", nil), nil)
	return nil
}
