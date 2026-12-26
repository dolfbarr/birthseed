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

func TestV310Wave1PlannedActionsAndEvolvedWorldRPCs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir:     t.TempDir(),
		Seed:        31099,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
		LaunchOptions: &sim.LaunchOptions{
			Mode:        sim.LaunchModeCustomBirth,
			CountryISO3: "USA",
			StartingAge: 26,
		},
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// 1. PT-59: timeline.evolved_world honors target_year cleanly on a fresh timeline with zero chronicle bleed.
	evResp := rpcCall(t, srv, "timeline.evolved_world", map[string]any{
		"name":        "Future 2031",
		"target_year": 2031,
		"launch": map[string]any{
			"mode":         sim.LaunchModeCustomBirth,
			"country_iso3": "USA",
			"starting_age": 24,
		},
	})
	if evResp.Error != nil {
		t.Fatalf("timeline.evolved_world(target_year=2031) error: %+v", evResp.Error)
	}
	gotYear := srv.Engine().State.Clock.Year(srv.Engine().State.Clock.Tick)
	if gotYear < 2031 {
		t.Fatalf("PT-59: timeline.evolved_world ignored target_year=2031, got year %d", gotYear)
	}
	// Verify zero personal chronicle bleed from prior timeline.
	personalEntries := 0
	for _, ce := range srv.Engine().State.Chronicle {
		if ce.ActorID != 0 && ce.ActorID != srv.Engine().State.ActiveActorID {
			personalEntries++
		}
	}
	if personalEntries != 0 {
		t.Fatalf("PT-59: detected %d leaked chronicle entries from prior timeline", personalEntries)
	}

	// 2. PT-29: sim.queue_action, query.planned_actions, and sim.cancel_queued_action RPC round-trip.
	qResp := rpcCall(t, srv, "sim.queue_action", map[string]any{
		"type": sim.CmdChangeHousing,
		"payload": map[string]any{
			"mode": "roommates",
		},
		"lang": "en",
	})
	if qResp.Error != nil {
		// If already in roommates, queue Rent 1BR instead.
		qResp = rpcCall(t, srv, "sim.queue_action", map[string]any{
			"type": sim.CmdChangeHousing,
			"payload": map[string]any{
				"mode": "rent",
				"tier": "1br",
			},
			"lang": "en",
		})
	}
	if qResp.Error != nil {
		t.Fatalf("PT-29 sim.queue_action error: %+v", qResp.Error)
	}
	qRaw, _ := json.Marshal(qResp.Result)
	var qRes struct {
		PlannedAction  wire.PlannedActionDTO   `json:"planned_action"`
		PlannedActions []wire.PlannedActionDTO `json:"planned_actions"`
	}
	if err := json.Unmarshal(qRaw, &qRes); err != nil {
		t.Fatalf("unmarshal queue result: %v", err)
	}
	if qRes.PlannedAction.ID == "" || len(qRes.PlannedActions) != 1 {
		t.Fatalf("PT-29: unexpected queue response: %+v", qRes)
	}

	listResp := rpcCall(t, srv, "query.planned_actions", map[string]any{"lang": "en"})
	if listResp.Error != nil {
		t.Fatalf("query.planned_actions error: %+v", listResp.Error)
	}

	// Verify WorkstationBundle includes planned_actions.
	wbResp := rpcCall(t, srv, "query.workstation_bundle", map[string]any{"lang": "en"})
	if wbResp.Error != nil {
		t.Fatalf("query.workstation_bundle error: %+v", wbResp.Error)
	}
	wbRaw, _ := json.Marshal(wbResp.Result)
	var wb wire.WorkstationBundle
	if err := json.Unmarshal(wbRaw, &wb); err != nil {
		t.Fatalf("unmarshal WorkstationBundle: %v", err)
	}
	if len(wb.PlannedActions) != 1 {
		t.Fatalf("PT-29: expected 1 planned_action on WorkstationBundle, got %d", len(wb.PlannedActions))
	}

	cResp := rpcCall(t, srv, "sim.cancel_queued_action", map[string]any{
		"id":   qRes.PlannedAction.ID,
		"lang": "en",
	})
	if cResp.Error != nil {
		t.Fatalf("sim.cancel_queued_action error: %+v", cResp.Error)
	}
	if len(srv.Engine().QueryPlannedActions("en")) != 0 {
		t.Fatal("PT-29: expected 0 planned actions after cancel RPC")
	}
}
