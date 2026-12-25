package server

import (
	"context"
	"encoding/json"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestUP59TimelineListRichDiskDiscoveryPreviewsOnBoot(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	opts := sim.DefaultLaunchOptions()
	opts.Mode = "custom_birth"
	opts.CountryISO3 = "USA"
	opts.StartingAge = 24
	opts.StartingCashUSD = 2_500_000

	srv1, err := New(ctx, Config{
		DataDir:       dataDir,
		Seed:          59001,
		Cadence:       kernel.CadenceMonthly,
		DefaultLang:   "en",
		LaunchOptions: &opts,
	})
	if err != nil {
		t.Fatalf("server.New 1: %v", err)
	}

	// Create a second saved timeline on disk so boot discovery scans multiple saves.
	createParams, _ := json.Marshal(wire.TimelineCreateRequestDTO{
		Name: "Berlin Save",
		Launch: wire.LaunchOptionsDTO{
			Mode:        "custom_birth",
			CountryISO3: "DEU",
			StartingAge: 31,
		},
	})
	cResp := srv1.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "timeline.create",
		Params:  createParams,
	})
	if cResp.Error != nil {
		t.Fatalf("timeline.create error: %+v", cResp.Error)
	}
	if err := srv1.Close(); err != nil {
		t.Fatalf("srv1.Close: %v", err)
	}

	// Cold-boot a fresh Server on the same DataDir and immediately call timeline.list.
	srv2, err := New(ctx, Config{
		DataDir:     dataDir,
		Seed:        59001,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
	})
	if err != nil {
		t.Fatalf("server.New 2: %v", err)
	}
	defer func() { _ = srv2.Close() }()

	listResp := srv2.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`2`),
		Method:  "timeline.list",
	})
	if listResp.Error != nil {
		t.Fatalf("timeline.list error: %+v", listResp.Error)
	}
	raw, _ := json.Marshal(listResp.Result)
	var parsed struct {
		ActiveTimelineID string                 `json:"active_timeline_id"`
		Timelines        []wire.TimelineMetaDTO `json:"timelines"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("unmarshal timeline.list: %v", err)
	}
	if len(parsed.Timelines) < 2 {
		t.Fatalf("expected >= 2 saved timelines discovered on boot, got %d", len(parsed.Timelines))
	}
	for _, tl := range parsed.Timelines {
		if tl.CharacterName == "" || tl.Year == 0 || tl.Month == 0 || tl.City == "" || tl.Country == "" || tl.NetWorthDisplay == "" || tl.Generation < 1 || tl.SaveKind == "" || tl.UpdatedAt == 0 {
			t.Fatalf("UP-59 timeline %q missing rich preview metadata: %+v", tl.ID, tl)
		}
	}
}
