package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"unicode"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func hasCyrillicServer(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Cyrillic) {
			return true
		}
	}
	return false
}

func TestV322QA31QueueAndCancelPersistedByteIdenticalAcrossReloadAndReplay(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	launch := sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     26,
		StartingCashUSD: 6_000_000,
	}
	srv, err := server.New(ctx, server.Config{
		DataDir:       dataDir,
		Seed:          322031,
		Cadence:       kernel.CadenceMonthly,
		DefaultLang:   "ru",
		LaunchOptions: &launch,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	dispatch := func(s *server.Server, method string, params any) wire.RPCResponse {
		t.Helper()
		var raw json.RawMessage
		if params != nil {
			b, mErr := json.Marshal(params)
			if mErr != nil {
				t.Fatalf("marshal %s: %v", method, mErr)
			}
			raw = b
		}
		return s.Dispatch(ctx, wire.RPCRequest{
			JSONRPC: "2.0",
			ID:      json.RawMessage("1"),
			Method:  method,
			Params:  raw,
		})
	}

	// 1. Queue 2-month drivers_license action in RU mode and advance 1 tick (< 12-tick keyframe interval).
	rawLic, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "drivers_license"})
	qResp := dispatch(srv, "sim.queue_action", map[string]any{
		"type":    sim.CmdBuyItem,
		"payload": json.RawMessage(rawLic),
		"lang":    "ru",
	})
	if qResp.Error != nil {
		t.Fatalf("sim.queue_action drivers_license: %+v", qResp.Error)
	}
	if adv := dispatch(srv, "sim.advance", map[string]any{"ticks": 1}); adv.Error != nil {
		t.Fatalf("sim.advance(1): %+v", adv.Error)
	}
	// Resolve any interrupt if triggered so we can continue cleanly later.
	for len(srv.Engine().State.PendingInterrupts) > 0 {
		intr := srv.Engine().State.PendingInterrupts[0]
		p, _ := json.Marshal(map[string]string{"interrupt_id": intr.ID, "choice_id": intr.Choices[0].ID})
		if r := dispatch(srv, "sim.apply", map[string]any{"type": sim.CmdResolveInterrupt, "payload": json.RawMessage(p)}); r.Error != nil {
			t.Fatalf("resolve_interrupt: %+v", r.Error)
		}
	}

	snapPendingBefore, err := srv.Engine().EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot pending before: %v", err)
	}
	if got := srv.Engine().QueryPlannedActions("ru"); len(got) != 1 {
		t.Fatalf("expected 1 pending planned action at tick 1, got %d", len(got))
	}

	// Reload via timeline.load -> pending planned action and full snapshot must be byte-identical!
	if ld := dispatch(srv, "timeline.load", map[string]any{"timeline_id": "main"}); ld.Error != nil {
		t.Fatalf("timeline.load pending: %+v", ld.Error)
	}
	snapPendingAfter, err := srv.Engine().EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot pending after: %v", err)
	}
	if !bytes.Equal(snapPendingBefore, snapPendingAfter) {
		t.Fatalf("QA-31 pending planned action diverged across timeline.load: before=%d bytes after=%d bytes", len(snapPendingBefore), len(snapPendingAfter))
	}

	// 2. Queue + cancel a housing action, then advance 2 more ticks so drivers_license executes (tick 3 < 12).
	rawHouse, _ := sim.MarshalPayload(sim.ChangeHousingPayload{Mode: modern.HousingRent, Tier: modern.Tier1BR})
	qhResp := dispatch(srv, "sim.queue_action", map[string]any{
		"type":    sim.CmdChangeHousing,
		"payload": json.RawMessage(rawHouse),
		"lang":    "ru",
	})
	if qhResp.Error != nil {
		t.Fatalf("sim.queue_action change_housing: %+v", qhResp.Error)
	}
	rawQH, _ := json.Marshal(qhResp.Result)
	var qhRes struct {
		PlannedAction wire.PlannedActionDTO `json:"planned_action"`
	}
	_ = json.Unmarshal(rawQH, &qhRes)
	if qhRes.PlannedAction.ID == "" {
		t.Fatalf("expected planned_action.id, got %s", string(rawQH))
	}
	if cResp := dispatch(srv, "sim.cancel_queued_action", map[string]any{"id": qhRes.PlannedAction.ID, "lang": "ru"}); cResp.Error != nil {
		t.Fatalf("sim.cancel_queued_action: %+v", cResp.Error)
	}

	for step := 0; step < 2; step++ {
		for len(srv.Engine().State.PendingInterrupts) > 0 {
			intr := srv.Engine().State.PendingInterrupts[0]
			p, _ := json.Marshal(map[string]string{"interrupt_id": intr.ID, "choice_id": intr.Choices[0].ID})
			if r := dispatch(srv, "sim.apply", map[string]any{"type": sim.CmdResolveInterrupt, "payload": json.RawMessage(p)}); r.Error != nil {
				t.Fatalf("resolve_interrupt step %d: %+v", step, r.Error)
			}
		}
		if adv := dispatch(srv, "sim.advance", map[string]any{"ticks": 1}); adv.Error != nil {
			t.Fatalf("sim.advance step %d: %+v", step, adv.Error)
		}
	}

	snapExecutedBefore, err := srv.Engine().EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot executed before: %v", err)
	}

	// Reload via timeline.load -> executed planned action (before 12-tick keyframe interval) must survive byte-identically!
	if ld := dispatch(srv, "timeline.load", map[string]any{"timeline_id": "main"}); ld.Error != nil {
		t.Fatalf("timeline.load executed: %+v", ld.Error)
	}
	snapExecutedAfter, err := srv.Engine().EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot executed after: %v", err)
	}
	if !bytes.Equal(snapExecutedBefore, snapExecutedAfter) {
		t.Fatalf("QA-31 executed planned action diverged across timeline.load: before=%d bytes after=%d bytes", len(snapExecutedBefore), len(snapExecutedAfter))
	}

	// 3. Export replay and verify -> must pass with exact SHA match and include queue/cancel records.
	expResp := dispatch(srv, "replay.export", nil)
	if expResp.Error != nil {
		t.Fatalf("replay.export: %+v", expResp.Error)
	}
	rawExp, _ := json.Marshal(expResp.Result)
	var expObj struct {
		Bundle sim.ReplayBundle `json:"bundle"`
	}
	if err := json.Unmarshal(rawExp, &expObj); err != nil {
		t.Fatalf("unmarshal replay.export: %v", err)
	}
	foundQueue, foundCancel := false, false
	for _, c := range expObj.Bundle.Commands {
		if c.Envelope.Type == sim.LogCmdQueueAction {
			foundQueue = true
		}
		if c.Envelope.Type == sim.LogCmdCancelQueuedAction {
			foundCancel = true
		}
	}
	if !foundQueue || !foundCancel {
		t.Fatalf("expected both sim.queue_action (%v) and sim.cancel_queued_action (%v) in replay commands", foundQueue, foundCancel)
	}
	verResp := dispatch(srv, "replay.verify", map[string]any{"bundle": expObj.Bundle})
	if verResp.Error != nil {
		t.Fatalf("replay.verify error: %+v", verResp.Error)
	}
	rawVer, _ := json.Marshal(verResp.Result)
	var rep sim.ReplayVerifyReport
	if err := json.Unmarshal(rawVer, &rep); err != nil || !rep.Verified {
		t.Fatalf("QA-31 replay.verify failed: %s (err=%v)", string(rawVer), err)
	}
	_ = srv.Close()
}

func TestV322QA03ServerCustomBirthAndForkReplayExportVerify(t *testing.T) {
	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir:     t.TempDir(),
		Seed:        322103,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	dispatch := func(method string, params any) wire.RPCResponse {
		t.Helper()
		var raw json.RawMessage
		if params != nil {
			b, _ := json.Marshal(params)
			raw = b
		}
		return srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: method, Params: raw})
	}

	createResp := dispatch("timeline.create", map[string]any{
		"id":   "custom-root",
		"name": "Munich Custom",
		"seed": "322999",
		"launch": map[string]any{
			"mode":                "custom_birth",
			"country_iso3":        "DEU",
			"city_def_id":         "world:city:deu_munich",
			"quick_start_preset":  "age25_early_career",
			"starting_cash_minor": "4000000",
		},
	})
	if createResp.Error != nil {
		t.Fatalf("timeline.create: %+v", createResp.Error)
	}
	if r := dispatch("sim.apply", map[string]any{"type": sim.CmdSetFocus, "payload": map[string]string{"focus": "upskill"}}); r.Error != nil {
		t.Fatalf("sim.apply set_focus: %+v", r.Error)
	}
	advanceResolve := func(n int) {
		t.Helper()
		for i := 0; i < n; i++ {
			for len(srv.Engine().State.PendingInterrupts) > 0 {
				intr := srv.Engine().State.PendingInterrupts[0]
				if r := dispatch("sim.apply", map[string]any{
					"type":    sim.CmdResolveInterrupt,
					"payload": map[string]string{"interrupt_id": intr.ID, "choice_id": intr.Choices[0].ID},
				}); r.Error != nil {
					t.Fatalf("resolve_interrupt: %+v", r.Error)
				}
			}
			if r := dispatch("sim.advance", map[string]any{"ticks": 1}); r.Error != nil {
				t.Fatalf("sim.advance: %+v", r.Error)
			}
		}
	}
	advanceResolve(3)

	forkResp := dispatch("timeline.fork", map[string]any{"child_id": "custom-fork", "name": "Munich Fork"})
	if forkResp.Error != nil {
		t.Fatalf("timeline.fork: %+v", forkResp.Error)
	}
	advanceResolve(4)

	// Switch active timeline back to custom-root so custom-fork is NOT the active timeline.
	if ld := dispatch("timeline.load", map[string]any{"timeline_id": "custom-root"}); ld.Error != nil {
		t.Fatalf("timeline.load(custom-root): %+v", ld.Error)
	}

	// Export non-active forked custom-birth timeline and verify!
	expResp := dispatch("replay.export", map[string]any{"timeline_id": "custom-fork"})
	if expResp.Error != nil {
		t.Fatalf("replay.export(custom-fork): %+v", expResp.Error)
	}
	rawExp, _ := json.Marshal(expResp.Result)
	var expObj struct {
		Bundle sim.ReplayBundle `json:"bundle"`
	}
	_ = json.Unmarshal(rawExp, &expObj)
	if expObj.Bundle.Launch.CountryISO3 != "DEU" || expObj.Bundle.Launch.CityDefID != "world:city:deu_munich" || expObj.Bundle.Launch.StartingCashUSD != 4_000_000 {
		t.Fatalf("expected persisted custom LaunchOptions on non-active fork, got %+v", expObj.Bundle.Launch)
	}
	verResp := dispatch("replay.verify", map[string]any{"bundle": expObj.Bundle})
	if verResp.Error != nil {
		t.Fatalf("replay.verify(custom-fork) RPC error: %+v", verResp.Error)
	}
	rawVer, _ := json.Marshal(verResp.Result)
	var rep sim.ReplayVerifyReport
	if err := json.Unmarshal(rawVer, &rep); err != nil || !rep.Verified {
		t.Fatalf("replay.verify(custom-fork) failed: %s (err=%v)", string(rawVer), err)
	}
}

func TestV322QA32ReplayVerifyTickCapAndUnlockedConcurrency(t *testing.T) {
	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir:     t.TempDir(),
		Seed:        322032,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "ru",
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// TargetTick > MaxReplayVerifyTicks must be rejected immediately with localized RU error.
	badTargetParams, _ := json.Marshal(map[string]any{
		"bundle": sim.ReplayBundle{
			FormatVersion: sim.ReplayFormatVersion,
			Seed:          322032,
			SimPackHash:   srv.Engine().Bundle.SimPackHash(),
			TargetTick:    999_999_999,
		},
	})
	badTargetResp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: "replay.verify", Params: badTargetParams})
	if badTargetResp.Error == nil || badTargetResp.Error.Code != wire.CodeInvalidInput || !hasCyrillicServer(badTargetResp.Error.Message) {
		t.Fatalf("expected localized RU tick-cap error for huge TargetTick, got %+v", badTargetResp.Error)
	}

	// cmd.Tick > MaxReplayVerifyTicks must also be rejected immediately.
	badCmdTickParams, _ := json.Marshal(map[string]any{
		"bundle": sim.ReplayBundle{
			FormatVersion: sim.ReplayFormatVersion,
			Seed:          322032,
			SimPackHash:   srv.Engine().Bundle.SimPackHash(),
			TargetTick:    10,
			Commands:      []sim.ReplayCommandRecord{{Seq: 1, Tick: server.MaxReplayVerifyTicks + 1}},
		},
	})
	badCmdResp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("2"), Method: "replay.verify", Params: badCmdTickParams})
	if badCmdResp.Error == nil || badCmdResp.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("expected tick-cap error for oversized cmd.Tick, got %+v", badCmdResp.Error)
	}

	// Export a real multi-tick bundle, then hammer replay.verify concurrently with session.hello & query.overview under -race.
	for i := 0; i < 6; i++ {
		if len(srv.Engine().State.PendingInterrupts) > 0 {
			intr := srv.Engine().State.PendingInterrupts[0]
			p, _ := json.Marshal(map[string]any{"type": sim.CmdResolveInterrupt, "payload": map[string]string{"interrupt_id": intr.ID, "choice_id": intr.Choices[0].ID}})
			_ = srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("3"), Method: "sim.apply", Params: p})
		}
		_ = srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("4"), Method: "sim.advance", Params: json.RawMessage(`{"ticks":1}`)})
	}
	expResp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("5"), Method: "replay.export"})
	if expResp.Error != nil {
		t.Fatalf("replay.export: %+v", expResp.Error)
	}
	rawExp, _ := json.Marshal(expResp.Result)
	var expObj struct {
		Bundle sim.ReplayBundle `json:"bundle"`
	}
	_ = json.Unmarshal(rawExp, &expObj)
	verParams, _ := json.Marshal(map[string]any{"bundle": expObj.Bundle})

	var wg sync.WaitGroup
	errCh := make(chan string, 16)
	for g := 0; g < 3; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("10"), Method: "replay.verify", Params: verParams})
			if r.Error != nil {
				errCh <- "replay.verify error: " + r.Error.Message
				return
			}
			b, _ := json.Marshal(r.Result)
			var rep sim.ReplayVerifyReport
			if err := json.Unmarshal(b, &rep); err != nil || !rep.Verified {
				errCh <- "replay.verify not verified: " + string(b)
			}
		}()
	}
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := 0; k < 5; k++ {
				r := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("11"), Method: "session.hello"})
				if r.Error != nil {
					errCh <- "session.hello error: " + r.Error.Message
					return
				}
				ov := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("12"), Method: "query.overview"})
				if ov.Error != nil {
					errCh <- "query.overview error: " + ov.Error.Message
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for msg := range errCh {
		t.Fatal(msg)
	}
}

func TestV322QA34TimelineForkRejectsForeignParentID(t *testing.T) {
	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir:     t.TempDir(),
		Seed:        322034,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "ru",
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// Create second timeline "tl-b" so "main" is inactive and "tl-b" is active.
	createParams, _ := json.Marshal(map[string]any{"id": "tl-b", "name": "Branch B"})
	if r := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: "timeline.create", Params: createParams}); r.Error != nil {
		t.Fatalf("timeline.create: %+v", r.Error)
	}

	// Attempting to fork parent_id="main" while active timeline is "tl-b" MUST be rejected!
	badForkParams, _ := json.Marshal(map[string]any{"parent_id": "main", "child_id": "corrupted-fork", "name": "Bad Fork"})
	badResp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("2"), Method: "timeline.fork", Params: badForkParams})
	if badResp.Error == nil || badResp.Error.Code != wire.CodeConflict {
		t.Fatalf("expected CodeConflict for foreign parent_id fork, got %+v", badResp.Error)
	}
	if !hasCyrillicServer(badResp.Error.Message) || strings.Contains(badResp.Error.Message, "[missing:") {
		t.Fatalf("expected localized RU message for foreign parent fork, got %q", badResp.Error.Message)
	}

	// Forking active timeline ("tl-b") succeeds cleanly.
	okForkParams, _ := json.Marshal(map[string]any{"parent_id": "tl-b", "child_id": "good-fork", "name": "Good Fork"})
	okResp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("3"), Method: "timeline.fork", Params: okForkParams})
	if okResp.Error != nil {
		t.Fatalf("expected active parent_id fork to succeed, got %+v", okResp.Error)
	}
}

func TestV322QA08AllServerRPCErrorsLocalizedAndNoDirectRPCErrorLiteralsAST(t *testing.T) {
	// 1. Static AST scan: zero direct &wire.RPCError{...} literals outside rpc_error.go and rpcErrResp helper.
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	fset := token.NewFileSet()
	for _, ent := range entries {
		name := ent.Name()
		if ent.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || name == "rpc_error.go" {
			continue
		}
		f, pErr := parser.ParseFile(fset, filepath.Clean(name), nil, 0)
		if pErr != nil {
			t.Fatalf("parse %s: %v", name, pErr)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && fn.Name.Name == "rpcErrResp" {
				continue
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				lit, okLit := n.(*ast.CompositeLit)
				if !okLit {
					return true
				}
				if sel, okSel := lit.Type.(*ast.SelectorExpr); okSel && sel.Sel.Name == "RPCError" {
					pos := fset.Position(lit.Pos())
					t.Errorf("QA-08: direct wire.RPCError literal at %s:%d; route through s.rpcError*()", pos.Filename, pos.Line)
				}
				return true
			})
		}
	}

	// 2. Runtime RU localization audit across all server error paths (zero raw English / snake_case leaks).
	ctx := context.Background()
	statelessSrv, err := server.New(ctx, server.Config{
		DataDir:     "",
		Seed:        322008,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "ru",
	})
	if err != nil {
		t.Fatalf("stateless server.New: %v", err)
	}
	ironmanOpts := sim.DefaultLaunchOptions()
	ironmanOpts.Ironman = true
	ironmanSrv, err := server.New(ctx, server.Config{
		DataDir:       t.TempDir(),
		Seed:          322009,
		Cadence:       kernel.CadenceMonthly,
		DefaultLang:   "ru",
		LaunchOptions: &ironmanOpts,
	})
	if err != nil {
		t.Fatalf("ironman server.New: %v", err)
	}
	defer func() { _ = ironmanSrv.Close() }()

	checkRU := func(label string, rpcErr *wire.RPCError) {
		t.Helper()
		if rpcErr == nil {
			t.Fatalf("%s: expected RPC error, got nil", label)
		}
		msg := rpcErr.Message
		if strings.TrimSpace(msg) == "" || !hasCyrillicServer(msg) || strings.Contains(msg, "[missing:") {
			t.Fatalf("%s: expected localized RU message, got %q", label, msg)
		}
		for _, leaked := range []string{"timeline_id", "expected_seq", "head_seq", "branch_a_id", "unknown method", "cannot fork", "is required", "exceeds maximum"} {
			if strings.Contains(strings.ToLower(msg), leaked) {
				t.Fatalf("%s: leaked raw English/snake_case %q in RU message %q", label, leaked, msg)
			}
		}
	}

	// HandleRawJSON parse/version/method errors in RU mode.
	for _, rawCase := range []struct {
		name string
		raw  string
	}{
		{"parse_error", `{broken`},
		{"bad_version", `{"jsonrpc":"1.0","id":1,"method":"session.hello"}`},
		{"missing_method", `{"jsonrpc":"2.0","id":1,"method":""}`},
	} {
		out := statelessSrv.HandleRawJSON(ctx, []byte(rawCase.raw))
		var resp wire.RPCResponse
		if err := json.Unmarshal(out, &resp); err != nil {
			t.Fatalf("%s: unmarshal: %v", rawCase.name, err)
		}
		checkRU(rawCase.name, resp.Error)
	}

	badSeq := uint64(999)
	cases := []struct {
		name   string
		srv    *server.Server
		method string
		params any
	}{
		{"challenge.decode empty", statelessSrv, "challenge.decode", map[string]any{}},
		{"unknown method", statelessSrv, "nonexistent.method", nil},
		{"unsupported lang", statelessSrv, "session.set_prefs", map[string]any{"lang": "zz"}},
		{"evolved_world no archive", statelessSrv, "timeline.evolved_world", map[string]any{"from_timeline_id": "main"}},
		{"timeline.load empty", statelessSrv, "timeline.load", map[string]any{}},
		{"timeline.fork no archive", statelessSrv, "timeline.fork", map[string]any{}},
		{"timeline.fork ironman", ironmanSrv, "timeline.fork", map[string]any{}},
		{"timeline.rename no archive", statelessSrv, "timeline.rename", map[string]any{"timeline_id": "main", "name": "X"}},
		{"timeline.rename empty name", ironmanSrv, "timeline.rename", map[string]any{"timeline_id": "main", "name": "  "}},
		{"timeline.delete no archive", statelessSrv, "timeline.delete", map[string]any{"timeline_id": "other"}},
		{"timeline.delete active", ironmanSrv, "timeline.delete", map[string]any{"timeline_id": "main"}},
		{"timeline.diff no archive", statelessSrv, "timeline.diff", map[string]any{"branch_a_id": "a", "branch_b_id": "b"}},
		{"timeline.diff missing branches", ironmanSrv, "timeline.diff", map[string]any{}},
		{"sim.preview missing type", statelessSrv, "sim.preview", map[string]any{}},
		{"sim.apply missing type", statelessSrv, "sim.apply", map[string]any{}},
		{"sim.apply timeline mismatch", statelessSrv, "sim.apply", map[string]any{"timeline_id": "wrong", "type": "set_focus"}},
		{"sim.apply seq mismatch", statelessSrv, "sim.apply", map[string]any{"type": "set_focus", "expected_seq": badSeq}},
		{"sim.queue_action missing type", statelessSrv, "sim.queue_action", map[string]any{}},
		{"sim.cancel_queued_action missing id", statelessSrv, "sim.cancel_queued_action", map[string]any{}},
		{"sim.advance timeline mismatch", statelessSrv, "sim.advance", map[string]any{"timeline_id": "wrong"}},
		{"sim.advance seq mismatch", statelessSrv, "sim.advance", map[string]any{"expected_seq": badSeq}},
		{"presets.save empty name", statelessSrv, "presets.save", map[string]any{"name": ""}},
		{"presets.delete empty id", statelessSrv, "presets.delete", map[string]any{"id": ""}},
		{"replay.verify command cap", statelessSrv, "replay.verify", map[string]any{"bundle": sim.ReplayBundle{FormatVersion: 1, Commands: make([]sim.ReplayCommandRecord, server.MaxReplayVerifyCommands+1)}}},
		{"replay.verify tick cap", statelessSrv, "replay.verify", map[string]any{"bundle": sim.ReplayBundle{FormatVersion: 1, TargetTick: server.MaxReplayVerifyTicks + 1}}},
	}
	for _, tc := range cases {
		var raw json.RawMessage
		if tc.params != nil {
			raw, _ = json.Marshal(tc.params)
		}
		resp := tc.srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: tc.method, Params: raw})
		checkRU(tc.name, resp.Error)
	}
}

func TestV322UXP010TimelineRenameAndDeleteWithChildReparenting(t *testing.T) {
	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir:     t.TempDir(),
		Seed:        322010,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	dispatch := func(method string, params any) wire.RPCResponse {
		t.Helper()
		var raw json.RawMessage
		if params != nil {
			raw, _ = json.Marshal(params)
		}
		return srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: method, Params: raw})
	}
	advanceOne := func() {
		t.Helper()
		for len(srv.Engine().State.PendingInterrupts) > 0 {
			intr := srv.Engine().State.PendingInterrupts[0]
			_ = dispatch("sim.apply", map[string]any{
				"type":    sim.CmdResolveInterrupt,
				"payload": map[string]string{"interrupt_id": intr.ID, "choice_id": intr.Choices[0].ID},
			})
		}
		if r := dispatch("sim.advance", map[string]any{"ticks": 1}); r.Error != nil {
			t.Fatalf("sim.advance: %+v", r.Error)
		}
	}

	// Root ("main"): apply set_focus + 2 ticks -> fork "child" -> 2 ticks -> fork "grandchild" -> 2 ticks.
	if r := dispatch("sim.apply", map[string]any{"type": sim.CmdSetFocus, "payload": map[string]string{"focus": "upskill"}}); r.Error != nil {
		t.Fatalf("set_focus: %+v", r.Error)
	}
	advanceOne()
	advanceOne()

	if r := dispatch("timeline.fork", map[string]any{"child_id": "child", "name": "Original Child"}); r.Error != nil {
		t.Fatalf("fork child: %+v", r.Error)
	}
	advanceOne()
	advanceOne()

	if r := dispatch("timeline.fork", map[string]any{"child_id": "grandchild", "name": "Grandchild"}); r.Error != nil {
		t.Fatalf("fork grandchild: %+v", r.Error)
	}
	advanceOne()
	advanceOne()

	// 1. Rename "child" -> succeeds and reflects in timeline.list.
	renResp := dispatch("timeline.rename", map[string]any{"timeline_id": "child", "name": "Renamed Child"})
	if renResp.Error != nil {
		t.Fatalf("timeline.rename: %+v", renResp.Error)
	}
	rawRen, _ := json.Marshal(renResp.Result)
	if !strings.Contains(string(rawRen), "Renamed Child") {
		t.Fatalf("expected Renamed Child in rename response, got %s", string(rawRen))
	}

	// Rename nonexistent timeline -> CodeTimelineNotFound.
	renMiss := dispatch("timeline.rename", map[string]any{"timeline_id": "does-not-exist", "name": "Nope"})
	if renMiss.Error == nil || renMiss.Error.Code != wire.CodeTimelineNotFound {
		t.Fatalf("expected CodeTimelineNotFound for missing rename, got %+v", renMiss.Error)
	}

	// 2. Delete active timeline ("grandchild") -> blocked with CodeConflict.
	delActive := dispatch("timeline.delete", map[string]any{"timeline_id": "grandchild"})
	if delActive.Error == nil || delActive.Error.Code != wire.CodeConflict {
		t.Fatalf("expected CodeConflict deleting active timeline, got %+v", delActive.Error)
	}

	// 3. Delete middle node ("child") -> grandchild reparented cleanly to "main" and still verifies!
	delMid := dispatch("timeline.delete", map[string]any{"timeline_id": "child"})
	if delMid.Error != nil {
		t.Fatalf("timeline.delete(child): %+v", delMid.Error)
	}
	if ld := dispatch("timeline.load", map[string]any{"timeline_id": "grandchild"}); ld.Error != nil {
		t.Fatalf("timeline.load(grandchild) after deleting parent child: %+v", ld.Error)
	}
	exp1 := dispatch("replay.export", map[string]any{"timeline_id": "grandchild"})
	if exp1.Error != nil {
		t.Fatalf("replay.export(grandchild) after child delete: %+v", exp1.Error)
	}
	rawExp1, _ := json.Marshal(exp1.Result)
	var expObj1 struct {
		Bundle sim.ReplayBundle `json:"bundle"`
	}
	_ = json.Unmarshal(rawExp1, &expObj1)
	ver1 := dispatch("replay.verify", map[string]any{"bundle": expObj1.Bundle})
	rawVer1, _ := json.Marshal(ver1.Result)
	var rep1 sim.ReplayVerifyReport
	if ver1.Error != nil || json.Unmarshal(rawVer1, &rep1) != nil || !rep1.Verified {
		t.Fatalf("grandchild replay.verify failed after deleting child: err=%+v raw=%s", ver1.Error, string(rawVer1))
	}

	// 4. Delete root ("main") -> grandchild becomes standalone root and STILL loads + verifies!
	delRoot := dispatch("timeline.delete", map[string]any{"timeline_id": "main"})
	if delRoot.Error != nil {
		t.Fatalf("timeline.delete(main): %+v", delRoot.Error)
	}
	if ld := dispatch("timeline.load", map[string]any{"timeline_id": "grandchild"}); ld.Error != nil {
		t.Fatalf("timeline.load(grandchild) after deleting root main: %+v", ld.Error)
	}
	exp2 := dispatch("replay.export", map[string]any{"timeline_id": "grandchild"})
	if exp2.Error != nil {
		t.Fatalf("replay.export(grandchild) after main delete: %+v", exp2.Error)
	}
	rawExp2, _ := json.Marshal(exp2.Result)
	var expObj2 struct {
		Bundle sim.ReplayBundle `json:"bundle"`
	}
	_ = json.Unmarshal(rawExp2, &expObj2)
	ver2 := dispatch("replay.verify", map[string]any{"bundle": expObj2.Bundle})
	rawVer2, _ := json.Marshal(ver2.Result)
	var rep2 sim.ReplayVerifyReport
	if ver2.Error != nil || json.Unmarshal(rawVer2, &rep2) != nil || !rep2.Verified {
		t.Fatalf("grandchild replay.verify failed after deleting root main: err=%+v raw=%s", ver2.Error, string(rawVer2))
	}

	// 5. Delete nonexistent timeline -> CodeTimelineNotFound.
	delMiss := dispatch("timeline.delete", map[string]any{"timeline_id": "ghost-id"})
	if delMiss.Error == nil || delMiss.Error.Code != wire.CodeTimelineNotFound {
		t.Fatalf("expected CodeTimelineNotFound deleting ghost timeline, got %+v", delMiss.Error)
	}
}
