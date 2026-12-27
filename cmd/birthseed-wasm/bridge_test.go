package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func callRPC(t *testing.T, b *DemoBridge, method string, params any) wire.RPCResponse {
	t.Helper()
	rawParams, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal params: %v", err)
	}
	req := wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage("1"),
		Method:  method,
		Params:  rawParams,
	}
	rawReq, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal req: %v", err)
	}
	rawResp := b.HandleJSON(context.Background(), string(rawReq))
	var resp wire.RPCResponse
	if err := json.Unmarshal([]byte(rawResp), &resp); err != nil {
		t.Fatalf("unmarshal resp %s: %v", rawResp, err)
	}
	return resp
}

func TestV250WasmDemoBridgeHelloChallengeAndCap(t *testing.T) {
	bridge, err := NewDemoBridge(context.Background(), 0, "", 6)
	if err != nil {
		t.Fatalf("NewDemoBridge: %v", err)
	}
	if bridge.MaxTicks() != 6 {
		t.Fatalf("expected maxTicks=6, got %d", bridge.MaxTicks())
	}

	hello := callRPC(t, bridge, "session.hello", map[string]any{})
	if hello.Error != nil {
		t.Fatalf("session.hello failed: %+v", hello.Error)
	}

	weekly := callRPC(t, bridge, "challenge.weekly", map[string]any{})
	if weekly.Error != nil {
		t.Fatalf("challenge.weekly failed: %+v", weekly.Error)
	}

	resync := callRPC(t, bridge, "sim.resync", map[string]any{"lang": "en"})
	if resync.Error != nil {
		t.Fatalf("sim.resync failed: %+v", resync.Error)
	}

	// Request 12 ticks against a 6-tick demo cap: must clamp cleanly to <= 6 ticks.
	for step := 0; step < 12 && bridge.CurrentTick() < 6; step++ {
		adv := callRPC(t, bridge, "sim.advance", map[string]any{
			"timeline_id":     "main",
			"idempotency_key": "k-" + string(rune('a'+step)),
			"ticks":           12,
		})
		if adv.Error != nil {
			t.Fatalf("advance step %d failed unexpectedly: %+v", step, adv.Error)
		}
		// Resolve any blocking interrupt if present so we reach the cap deterministically.
		bundle := callRPC(t, bridge, "query.workstation_bundle", map[string]any{"lang": "en", "markets_limit": 2})
		if bundle.Error != nil {
			t.Fatalf("bundle query failed: %+v", bundle.Error)
		}
		var bMap map[string]any
		if raw, err := json.Marshal(bundle.Result); err == nil {
			_ = json.Unmarshal(raw, &bMap)
		}
		if intrs, ok := bMap["interrupts"].([]any); ok && len(intrs) > 0 {
			if first, ok := intrs[0].(map[string]any); ok {
				intrID, _ := first["id"].(string)
				var choiceID string
				if choices, ok := first["choices"].([]any); ok && len(choices) > 0 {
					if c0, ok := choices[0].(map[string]any); ok {
						choiceID, _ = c0["id"].(string)
					}
				}
				if intrID != "" && choiceID != "" {
					_ = callRPC(t, bridge, "sim.apply", map[string]any{
						"timeline_id":     "main",
						"idempotency_key": "intr-" + string(rune('a'+step)),
						"type":            "resolve_interrupt",
						"payload":         map[string]any{"interrupt_id": intrID, "choice_id": choiceID},
					})
				}
			}
		}
	}
	if bridge.CurrentTick() > 6 {
		t.Fatalf("demo bridge exceeded maxTicks=6: got %d", bridge.CurrentTick())
	}
	if bridge.CurrentTick() == 6 {
		capped := callRPC(t, bridge, "sim.advance", map[string]any{
			"timeline_id":     "main",
			"idempotency_key": "cap-check",
			"ticks":           1,
		})
		if capped.Error == nil || capped.Error.Code != CodeDemoCapReached {
			t.Fatalf("expected CodeDemoCapReached (%d), got %+v", CodeDemoCapReached, capped.Error)
		}
		if !strings.Contains(capped.Error.Message, DemoDownloadURL) {
			t.Fatalf("expected download URL in demo cap message, got %q", capped.Error.Message)
		}
	}

	// Invalid JSON payload should still return valid JSON-RPC parse error.
	bad := bridge.HandleJSON(context.Background(), "{not-json")
	if !strings.Contains(bad, `"error"`) {
		t.Fatalf("expected JSON-RPC error on invalid JSON, got %s", bad)
	}
	// Default DemoMaxTicks & Adult Age 35 showcase check.
	defBridge, err := NewDemoBridge(context.Background(), 42, "ru", 0)
	if err != nil {
		t.Fatalf("NewDemoBridge default: %v", err)
	}
	if defBridge.MaxTicks() != kernel.Tick(120) {
		t.Fatalf("expected default DemoMaxTicks=120, got %d", defBridge.MaxTicks())
	}
	if defBridge.Preset() != DefaultDemoPreset {
		t.Fatalf("expected default preset %q, got %q", DefaultDemoPreset, defBridge.Preset())
	}
	ov := callRPC(t, defBridge, "query.overview", map[string]any{"lang": "en"})
	if ov.Error != nil {
		t.Fatalf("query.overview failed: %+v", ov.Error)
	}
	rawOv, _ := json.Marshal(ov.Result)
	var ovDTO wire.OverviewDTO
	if err := json.Unmarshal(rawOv, &ovDTO); err != nil {
		t.Fatalf("unmarshal overview: %v", err)
	}
	if ovDTO.AgeYears != 35 {
		t.Fatalf("expected default browser demo to boot in adulthood (age 35), got %d", ovDTO.AgeYears)
	}

	// Explicit preset switching checks (age25, age18, birth).
	for _, tc := range []struct {
		preset  string
		wantAge int
		norm    string
	}{
		{"age25", 25, "age25"},
		{"age18", 18, "age18"},
		{"birth", 0, "birth"},
	} {
		b, err := NewDemoBridgeWithPreset(context.Background(), 99, "en", tc.preset, 12)
		if err != nil {
			t.Fatalf("NewDemoBridgeWithPreset(%s): %v", tc.preset, err)
		}
		if b.Preset() != tc.norm {
			t.Fatalf("preset %s normalized to %q, want %q", tc.preset, b.Preset(), tc.norm)
		}
		r := callRPC(t, b, "query.overview", map[string]any{"lang": "en"})
		if r.Error != nil {
			t.Fatalf("overview(%s) error: %+v", tc.preset, r.Error)
		}
		raw, _ := json.Marshal(r.Result)
		var d wire.OverviewDTO
		_ = json.Unmarshal(raw, &d)
		if d.AgeYears != tc.wantAge {
			t.Fatalf("preset %s age = %d, want %d", tc.preset, d.AgeYears, tc.wantAge)
		}
	}
}

func TestV322QA35WasmDemoCapAllThreeBypassRPCs(t *testing.T) {
	ctx := context.Background()

	resolveIfNeeded := func(b *DemoBridge, step int) {
		bundle := callRPC(t, b, "query.workstation_bundle", map[string]any{"lang": "en", "markets_limit": 2})
		if bundle.Error != nil {
			return
		}
		var bMap map[string]any
		if raw, err := json.Marshal(bundle.Result); err == nil {
			_ = json.Unmarshal(raw, &bMap)
		}
		if intrs, ok := bMap["interrupts"].([]any); ok && len(intrs) > 0 {
			if first, ok := intrs[0].(map[string]any); ok {
				intrID, _ := first["id"].(string)
				if choices, ok := first["choices"].([]any); ok && len(choices) > 0 {
					if c0, ok := choices[0].(map[string]any); ok {
						choiceID, _ := c0["id"].(string)
						if intrID != "" && choiceID != "" {
							_ = callRPC(t, b, "sim.apply", map[string]any{
								"type":    "resolve_interrupt",
								"payload": map[string]any{"interrupt_id": intrID, "choice_id": choiceID},
							})
						}
					}
				}
			}
		}
	}

	// Bypass 1: sim.advance with {cadence: "yearly"} (and "240t" / omitted ticks after yearly cadence).
	b1, err := NewDemoBridge(ctx, 322351, "en", 5)
	if err != nil {
		t.Fatalf("NewDemoBridge b1: %v", err)
	}
	for i := 0; i < 10 && b1.CurrentTick() < 5; i++ {
		adv := callRPC(t, b1, "sim.advance", map[string]any{"cadence": "yearly"})
		if adv.Error != nil {
			t.Fatalf("yearly advance %d failed: %+v", i, adv.Error)
		}
		resolveIfNeeded(b1, i)
	}
	if b1.CurrentTick() > 5 {
		t.Fatalf("QA-35 bypass #1: sim.advance({cadence: yearly}) exceeded maxTicks=5: got %d", b1.CurrentTick())
	}
	if b1.CurrentTick() == 5 {
		capped := callRPC(t, b1, "sim.advance", map[string]any{"cadence": "yearly"})
		if capped.Error == nil || capped.Error.Code != CodeDemoCapReached {
			t.Fatalf("expected CodeDemoCapReached on yearly advance at cap, got %+v", capped.Error)
		}
	}

	// Also verify custom "<N>t" cadence and omitted ticks after set_cadence("yearly") clamp cleanly.
	b1b, err := NewDemoBridge(ctx, 322352, "en", 4)
	if err != nil {
		t.Fatalf("NewDemoBridge b1b: %v", err)
	}
	_ = callRPC(t, b1b, "sim.apply", map[string]any{"type": "set_cadence", "payload": map[string]any{"cadence": "12m"}})
	for i := 0; i < 8 && b1b.CurrentTick() < 4; i++ {
		adv := callRPC(t, b1b, "sim.advance", map[string]any{})
		if adv.Error != nil {
			t.Fatalf("default-cadence advance %d failed: %+v", i, adv.Error)
		}
		resolveIfNeeded(b1b, i)
	}
	if b1b.CurrentTick() > 4 {
		t.Fatalf("QA-35 bypass #1b: omitted-ticks yearly cadence exceeded maxTicks=4: got %d", b1b.CurrentTick())
	}

	// Bypass 2: sim.step_until_boundary with huge max_ticks (or omitted default 24).
	b2, err := NewDemoBridge(ctx, 322353, "en", 5)
	if err != nil {
		t.Fatalf("NewDemoBridge b2: %v", err)
	}
	for i := 0; i < 10 && b2.CurrentTick() < 5; i++ {
		st := callRPC(t, b2, "sim.step_until_boundary", map[string]any{"max_ticks": 120})
		if st.Error != nil {
			t.Fatalf("step_until_boundary %d failed: %+v", i, st.Error)
		}
		resolveIfNeeded(b2, i)
	}
	if b2.CurrentTick() > 5 {
		t.Fatalf("QA-35 bypass #2: sim.step_until_boundary exceeded maxTicks=5: got %d", b2.CurrentTick())
	}
	if b2.CurrentTick() == 5 {
		capped := callRPC(t, b2, "sim.step_until_boundary", map[string]any{})
		if capped.Error == nil || capped.Error.Code != CodeDemoCapReached {
			t.Fatalf("expected CodeDemoCapReached on step_until_boundary at cap, got %+v", capped.Error)
		}
	}

	// Bypass 3: timeline.evolved_world with target_year > DemoMaxTicks or at cap.
	b3, err := NewDemoBridge(ctx, 322354, "en", DemoMaxTicks)
	if err != nil {
		t.Fatalf("NewDemoBridge b3: %v", err)
	}
	ev2070 := callRPC(t, b3, "timeline.evolved_world", map[string]any{"target_year": 2070})
	if ev2070.Error == nil || ev2070.Error.Code != CodeDemoCapReached {
		t.Fatalf("QA-35 bypass #3: timeline.evolved_world(2070) must return CodeDemoCapReached, got %+v", ev2070.Error)
	}
	if b3.CurrentTick() != 0 {
		t.Fatalf("rejected timeline.evolved_world(2070) mutated tick to %d", b3.CurrentTick())
	}
	evFromTick := callRPC(t, b3, "timeline.evolved_world", map[string]any{"from_tick": 121})
	if evFromTick.Error == nil || evFromTick.Error.Code != CodeDemoCapReached {
		t.Fatalf("QA-35 bypass #3b: timeline.evolved_world(from_tick=121) must return CodeDemoCapReached, got %+v", evFromTick.Error)
	}

	// And once at cap, even bare timeline.evolved_world({}) must return CodeDemoCapReached.
	if b2.CurrentTick() == 5 {
		evAtCap := callRPC(t, b2, "timeline.evolved_world", map[string]any{})
		if evAtCap.Error == nil || evAtCap.Error.Code != CodeDemoCapReached {
			t.Fatalf("QA-35 bypass #3c: timeline.evolved_world at cap must return CodeDemoCapReached, got %+v", evAtCap.Error)
		}
	}
}
