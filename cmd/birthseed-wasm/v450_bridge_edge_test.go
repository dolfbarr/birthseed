package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"birthseed/internal/sim/wire"
)

func TestV450WasmBridgeEdgeCasesAndParamNormalization(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	bridge, err := NewDemoBridgeWithPreset(ctx, 450101, "en", "age35", 3)
	if err != nil {
		t.Fatalf("NewDemoBridgeWithPreset: %v", err)
	}

	// 1. Invalid cadence string in sim.advance must preserve server error without advancing.
	badCad := callRPC(t, bridge, "sim.advance", map[string]any{"cadence": "nonsense_cadence"})
	if badCad.Error == nil {
		t.Fatal("expected JSON-RPC error for invalid cadence string")
	}
	if bridge.CurrentTick() != 0 {
		t.Fatalf("invalid cadence must not advance tick, got %d", bridge.CurrentTick())
	}

	// 2. Omitted / null params in sim.advance and sim.step_until_boundary normalize cleanly via decodeBridgeParamsMap.
	rawNull := bridge.HandleJSON(ctx, `{"jsonrpc":"2.0","id":10,"method":"sim.advance","params":null}`)
	var respNull wire.RPCResponse
	if err := json.Unmarshal([]byte(rawNull), &respNull); err != nil {
		t.Fatalf("unmarshal null-params advance: %v", err)
	}
	if respNull.Error != nil {
		t.Fatalf("sim.advance with null params failed: %+v", respNull.Error)
	}
	if bridge.CurrentTick() < 1 {
		t.Fatalf("expected tick >= 1 after null-params advance, got %d", bridge.CurrentTick())
	}

	// 3. Non-object params (JSON array) in sim.advance must bypass clamping safely and return server error.
	rawArr := bridge.HandleJSON(ctx, `{"jsonrpc":"2.0","id":11,"method":"sim.advance","params":[1,2,3]}`)
	var respArr wire.RPCResponse
	if err := json.Unmarshal([]byte(rawArr), &respArr); err != nil {
		t.Fatalf("unmarshal array-params advance: %v", err)
	}
	if respArr.Error == nil {
		t.Fatal("expected server error for array params in sim.advance")
	}

	// 4. Advance to the 3-tick cap, resolving any interrupt that appears.
	for step := 0; step < 8 && bridge.CurrentTick() < 3; step++ {
		rawStep := bridge.HandleJSON(ctx, `{"jsonrpc":"2.0","id":20,"method":"sim.step_until_boundary"}`)
		var r wire.RPCResponse
		if err := json.Unmarshal([]byte(rawStep), &r); err != nil {
			t.Fatalf("unmarshal step_until_boundary: %v", err)
		}
		if r.Error != nil {
			t.Fatalf("step_until_boundary failed: %+v", r.Error)
		}
		bundle := callRPC(t, bridge, "query.workstation_bundle", map[string]any{"lang": "en", "markets_limit": 1})
		if bundle.Error == nil {
			var bMap map[string]any
			if raw, mErr := json.Marshal(bundle.Result); mErr == nil {
				_ = json.Unmarshal(raw, &bMap)
			}
			if intrs, ok := bMap["interrupts"].([]any); ok && len(intrs) > 0 {
				if first, ok := intrs[0].(map[string]any); ok {
					intrID, _ := first["id"].(string)
					if choices, ok := first["choices"].([]any); ok && len(choices) > 0 {
						if c0, ok := choices[0].(map[string]any); ok {
							if choiceID, _ := c0["id"].(string); intrID != "" && choiceID != "" {
								_ = callRPC(t, bridge, "sim.apply", map[string]any{
									"type":    "resolve_interrupt",
									"payload": map[string]any{"interrupt_id": intrID, "choice_id": choiceID},
								})
							}
						}
					}
				}
			}
		}
	}
	if bridge.CurrentTick() != 3 {
		t.Fatalf("expected bridge to reach maxTicks=3, got %d", bridge.CurrentTick())
	}

	// 5. Request at cap with omitted JSON-RPC ID exercises demoCapResponse null-ID fallback.
	rawNoID := bridge.HandleJSON(ctx, `{"jsonrpc":"2.0","method":"sim.advance","params":{"ticks":1}}`)
	var respNoID wire.RPCResponse
	if err := json.Unmarshal([]byte(rawNoID), &respNoID); err != nil {
		t.Fatalf("unmarshal cap response without ID: %v", err)
	}
	if respNoID.Error == nil || respNoID.Error.Code != CodeDemoCapReached {
		t.Fatalf("expected CodeDemoCapReached (%d), got %+v", CodeDemoCapReached, respNoID.Error)
	}
	if string(respNoID.ID) != "null" {
		t.Fatalf("expected null ID fallback in cap response, got %s", string(respNoID.ID))
	}
	if !strings.Contains(string(respNoID.Error.Data), `"demo_cap_reached"`) {
		t.Fatalf("expected demo_cap_reached error data, got %s", string(respNoID.Error.Data))
	}
}
