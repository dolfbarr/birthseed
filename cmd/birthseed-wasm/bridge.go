package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"birthseed"
	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

const (
	// DemoMaxTicks enforces the 10-year (120 monthly ticks) browser demo ceiling.
	DemoMaxTicks kernel.Tick = 120
	// CodeDemoCapReached is the JSON-RPC error code returned once the 10-year WASM demo ceiling is hit.
	CodeDemoCapReached = -32090
	// DemoDownloadURL points browser demo players to the full native offline downloads.
	DemoDownloadURL = "https://dolfbarr.github.io/birthseed/#downloads"
	// DefaultDemoPreset boots the 10-year browser demo at Age 35 (Mid-Career & Family) so visitors
	// immediately experience careers, taxes, cashflow, investing, loans, parenting, housing, and mobility.
	DefaultDemoPreset = "age35"
)

// ResolveDemoLaunchOptions maps a short browser demo preset slug ("age35", "age25", "age18", "birth")
// into deterministic sim.LaunchOptions without importing internal/domain/modern.
func ResolveDemoLaunchOptions(preset string) (sim.LaunchOptions, string) {
	opts := sim.DefaultLaunchOptions()
	opts.Mode = "custom_birth"
	switch strings.ToLower(strings.TrimSpace(preset)) {
	case "birth", "age0", "none":
		opts.Mode = "random_birth"
		opts.QuickStartPreset = ""
		return opts, "birth"
	case "age18", "age18_uni_trade":
		opts.QuickStartPreset = "age18_uni_trade"
		return opts, "age18"
	case "age25", "age25_early_career":
		opts.QuickStartPreset = "age25_early_career"
		return opts, "age25"
	default:
		opts.QuickStartPreset = "age35_mid_family"
		return opts, "age35"
	}
}

// DemoBridge wraps a stateless in-memory Birthseed JSON-RPC 2.0 server with a deterministic tick ceiling
// for browser WebAssembly (js/wasm) execution.
type DemoBridge struct {
	srv      *server.Server
	maxTicks kernel.Tick
	preset   string
}

// NewDemoBridge initializes a stateless in-memory Birthseed server starting in Adulthood (Age 35) for js/wasm.
func NewDemoBridge(ctx context.Context, seed uint64, lang string, maxTicks kernel.Tick) (*DemoBridge, error) {
	return NewDemoBridgeWithPreset(ctx, seed, lang, DefaultDemoPreset, maxTicks)
}

// NewDemoBridgeWithPreset initializes a stateless in-memory Birthseed server with a selected demo preset.
func NewDemoBridgeWithPreset(ctx context.Context, seed uint64, lang, preset string, maxTicks kernel.Tick) (*DemoBridge, error) {
	if seed == 0 {
		seed = 20260501
	}
	if maxTicks <= 0 {
		maxTicks = DemoMaxTicks
	}
	if strings.TrimSpace(lang) == "" {
		lang = "en"
	}
	launchOpts, normPreset := ResolveDemoLaunchOptions(preset)
	srv, err := server.New(ctx, server.Config{
		DataDir:       "", // strictly stateless: zero SQLite I/O in js/wasm
		Seed:          seed,
		Cadence:       kernel.CadenceMonthly,
		DefaultLang:   lang,
		LaunchOptions: &launchOpts,
		LicensesText:  birthseed.FormatLicensesOutput(),
	})
	if err != nil {
		return nil, fmt.Errorf("wasm demo server init: %w", err)
	}
	return &DemoBridge{srv: srv, maxTicks: maxTicks, preset: normPreset}, nil
}

// Preset returns the normalized demo preset slug ("age35", "age25", "age18", "birth").
func (b *DemoBridge) Preset() string {
	return b.preset
}

// MaxTicks returns the configured browser demo tick cap.
func (b *DemoBridge) MaxTicks() kernel.Tick {
	return b.maxTicks
}

// CurrentTick returns the active simulation tick.
func (b *DemoBridge) CurrentTick() kernel.Tick {
	return b.srv.CurrentTick()
}

// HandleJSON processes one JSON-RPC 2.0 request payload and returns the JSON-RPC 2.0 response string.
func (b *DemoBridge) HandleJSON(ctx context.Context, raw string) string {
	var req wire.RPCRequest
	if err := json.Unmarshal([]byte(raw), &req); err != nil {
		return string(b.srv.HandleRawJSON(ctx, []byte(raw)))
	}
	switch req.Method {
	case "sim.advance":
		cur := b.srv.CurrentTick()
		if cur >= b.maxTicks {
			return b.demoCapResponse(req.ID, cur)
		}
		params, validParams := decodeBridgeParamsMap(req.Params)
		if validParams {
			rem := int(b.maxTicks - cur)
			requested := 0
			if rawTicks, ok := params["ticks"].(float64); ok && int(rawTicks) > 0 {
				requested = int(rawTicks)
			} else if cadStr, ok := params["cadence"].(string); ok && strings.TrimSpace(cadStr) != "" {
				cad, err := kernel.ParseCadenceForCalendar(cadStr, b.srv.CalendarDef())
				if err != nil {
					// Preserve server-side invalid cadence error without advancing.
					return string(b.srv.HandleRawJSON(ctx, []byte(raw)))
				}
				requested = int(cad)
			} else {
				requested = int(b.srv.CurrentCadence())
			}
			if requested <= 0 {
				requested = 1
			}
			if requested > rem {
				params["ticks"] = rem
				delete(params, "cadence")
				if patched, err := json.Marshal(params); err == nil {
					req.Params = patched
					if rewritten, err := json.Marshal(req); err == nil {
						return string(b.srv.HandleRawJSON(ctx, rewritten))
					}
				}
			}
		}
	case "sim.step_until_boundary":
		cur := b.srv.CurrentTick()
		if cur >= b.maxTicks {
			return b.demoCapResponse(req.ID, cur)
		}
		params, validParams := decodeBridgeParamsMap(req.Params)
		if validParams {
			rem := int(b.maxTicks - cur)
			requested := 24
			if rawMax, ok := params["max_ticks"].(float64); ok && int(rawMax) > 0 {
				requested = int(rawMax)
			}
			if requested > rem {
				params["max_ticks"] = rem
				if patched, err := json.Marshal(params); err == nil {
					req.Params = patched
					if rewritten, err := json.Marshal(req); err == nil {
						return string(b.srv.HandleRawJSON(ctx, rewritten))
					}
				}
			}
		}
	case "timeline.evolved_world":
		cur := b.srv.CurrentTick()
		if cur >= b.maxTicks {
			return b.demoCapResponse(req.ID, cur)
		}
		if len(bytes.TrimSpace(req.Params)) > 0 {
			var evReq struct {
				FromTick   *kernel.Tick `json:"from_tick,omitempty"`
				TargetYear int          `json:"target_year,omitempty"`
			}
			if json.Unmarshal(req.Params, &evReq) == nil {
				if evReq.FromTick != nil && *evReq.FromTick > b.maxTicks {
					return b.demoCapResponse(req.ID, cur)
				}
				if evReq.TargetYear > 0 {
					cal := b.srv.CalendarDef()
					tpy := cal.TicksPerYear
					if tpy <= 0 {
						tpy = 12
					}
					startYear := cal.StartYear
					if startYear <= 0 {
						startYear = 2026
					}
					targetTick := kernel.Tick((evReq.TargetYear - startYear) * int(tpy))
					if targetTick > b.maxTicks {
						return b.demoCapResponse(req.ID, cur)
					}
				}
			}
		}
	}
	return string(b.srv.HandleRawJSON(ctx, []byte(raw)))
}

func decodeBridgeParamsMap(raw json.RawMessage) (map[string]any, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return map[string]any{}, true
	}
	var m map[string]any
	if err := json.Unmarshal(trimmed, &m); err != nil {
		return nil, false
	}
	if m == nil {
		m = map[string]any{}
	}
	return m, true
}

func (b *DemoBridge) demoCapResponse(id json.RawMessage, cur kernel.Tick) string {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	rawData, _ := json.Marshal(map[string]any{
		"code":         "demo_cap_reached",
		"max_ticks":    b.maxTicks,
		"current_tick": cur,
		"download_url": DemoDownloadURL,
	})
	resp := wire.RPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error: &wire.RPCError{
			Code:    CodeDemoCapReached,
			Message: fmt.Sprintf("Browser demo reached the 10-year (%d-month) limit. Download the full offline desktop/TUI binary at %s", b.maxTicks, DemoDownloadURL),
			Data:    json.RawMessage(rawData),
		},
	}
	out, _ := json.Marshal(resp)
	return string(out)
}
