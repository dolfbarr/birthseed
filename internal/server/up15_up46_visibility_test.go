package server

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestUP15UP46SeenPanelsPersistenceAndZeroReplayHashChange(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	opts := sim.DefaultLaunchOptions()
	opts.Mode = "custom_birth"
	opts.CountryISO3 = "USA"
	opts.StartingAge = 13
	opts.StartingCashUSD = 0

	srv, err := New(ctx, Config{
		DataDir:       dataDir,
		Seed:          15047,
		Cadence:       kernel.CadenceMonthly,
		DefaultLang:   "en",
		LaunchOptions: &opts,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	getVis := func(s *Server) wire.UIVisibilityDTO {
		t.Helper()
		resp := s.Dispatch(ctx, wire.RPCRequest{
			JSONRPC: "2.0",
			ID:      json.RawMessage(`1`),
			Method:  "query.workstation_bundle",
			Params:  json.RawMessage(`{"lang":"en","include_countries":false}`),
		})
		if resp.Error != nil {
			t.Fatalf("query.workstation_bundle error: %+v", resp.Error)
		}
		wb, ok := resp.Result.(wire.WorkstationBundle)
		if !ok || wb.UIVisibility == nil {
			t.Fatalf("expected WorkstationBundle with UIVisibility, got %T", resp.Result)
		}
		return *wb.UIVisibility
	}

	// Age 13 starts seeded with zero NewUnlocks.
	v13 := getVis(srv)
	if len(v13.NewUnlocks) != 0 {
		t.Fatalf("expected zero NewUnlocks on initial launch, got %v", v13.NewUnlocks)
	}

	// Advance months (resolving any interrupts) until actor turns 14 -> life.career & money.* unlock as NewUnlocks.
	for i := 0; i < 36; i++ {
		if srv.Engine().QueryHUD("en", "").AgeYears >= 14 {
			break
		}
		advResp := srv.Dispatch(ctx, wire.RPCRequest{
			JSONRPC: "2.0",
			ID:      json.RawMessage(`2`),
			Method:  "sim.advance",
			Params:  json.RawMessage(`{"ticks":1}`),
		})
		if advResp.Error != nil {
			t.Fatalf("sim.advance %d error: %+v", i, advResp.Error)
		}
		// Resolve any interrupt if paused so we reach age 14.
		delta, ok := advResp.Result.(wire.TickDeltaDTO)
		if ok && delta.HeadInterrupt != nil {
			choiceID := ""
			if len(delta.HeadInterrupt.Choices) > 0 {
				choiceID = delta.HeadInterrupt.Choices[0].ID
			}
			pl, _ := json.Marshal(map[string]any{
				"type":    sim.CmdResolveInterrupt,
				"payload": map[string]any{"interrupt_id": delta.HeadInterrupt.ID, "choice_id": choiceID},
			})
			_ = srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage(`3`), Method: "sim.apply", Params: pl})
		}
	}

	v14 := getVis(srv)
	if !slices.Contains(v14.NewUnlocks, sim.PanelLifeCareer) || !slices.Contains(v14.NewUnlocks, sim.PanelMoney) {
		t.Fatalf("expected turning 14 to produce NewUnlocks for career & money, got unlocked=%v new=%v", v14.UnlockedPanels, v14.NewUnlocks)
	}

	// Snapshot state & headSeq BEFORE marking panels seen.
	snapBefore, err := srv.Engine().EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot before: %v", err)
	}
	seqBefore := srv.headSeq

	markParams, _ := json.Marshal(map[string]any{"panels": v14.NewUnlocks})
	markResp := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`4`),
		Method:  "ui.mark_panels_seen",
		Params:  markParams,
	})
	if markResp.Error != nil {
		t.Fatalf("ui.mark_panels_seen error: %+v", markResp.Error)
	}
	vAfter, ok := markResp.Result.(wire.UIVisibilityDTO)
	if !ok {
		t.Fatalf("expected UIVisibilityDTO, got %T", markResp.Result)
	}
	if len(vAfter.NewUnlocks) != 0 {
		t.Fatalf("expected NewUnlocks cleared after ui.mark_panels_seen, got %v", vAfter.NewUnlocks)
	}

	// Verify 100% identical snapshot bytes & headSeq (zero simulation/replay pollution).
	snapAfter, err := srv.Engine().EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot after: %v", err)
	}
	if !bytes.Equal(snapBefore, snapAfter) || srv.headSeq != seqBefore {
		t.Fatalf("ui.mark_panels_seen mutated simulation replay state! seq %d -> %d", seqBefore, srv.headSeq)
	}

	// Close & reopen server on same DataDir -> seen panels must persist in SQLite v8!
	if err := srv.Close(); err != nil {
		t.Fatalf("srv.Close: %v", err)
	}
	srv2, err := New(ctx, Config{
		DataDir:     dataDir,
		Seed:        15047,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
	})
	if err != nil {
		t.Fatalf("server.New reopen: %v", err)
	}
	defer func() { _ = srv2.Close() }()

	vReopen := getVis(srv2)
	if len(vReopen.NewUnlocks) != 0 {
		t.Fatalf("expected seen panels to persist across reopen, got NewUnlocks=%v", vReopen.NewUnlocks)
	}
	if !slices.Contains(vReopen.SeenPanels, sim.PanelLifeCareer) {
		t.Fatalf("expected life.career in persisted SeenPanels, got %v", vReopen.SeenPanels)
	}
}
