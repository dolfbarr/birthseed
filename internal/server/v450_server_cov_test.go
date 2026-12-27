package server

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func v450CallRPC(ctx context.Context, srv *Server, method string, params any) wire.RPCResponse {
	var rawParams json.RawMessage
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			panic(fmt.Sprintf("marshal params for %s: %v", method, err))
		}
		rawParams = b
	}
	return srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage("1"),
		Method:  method,
		Params:  rawParams,
	})
}

func v450CallRPCRaw(ctx context.Context, srv *Server, method string, rawParams string) wire.RPCResponse {
	return srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage("1"),
		Method:  method,
		Params:  json.RawMessage(rawParams),
	})
}

func TestV450ServerAccessorsAndDispatcherErrorBranches(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// Nil-engine accessors must return safe defaults.
	bare := &Server{}
	if bare.CurrentTick() != 0 {
		t.Fatalf("bare CurrentTick = %d, want 0", bare.CurrentTick())
	}
	if bare.CurrentCadence() != kernel.CadenceMonthly {
		t.Fatalf("bare CurrentCadence = %v, want Monthly", bare.CurrentCadence())
	}
	if bare.CalendarDef().TicksPerYear != 12 {
		t.Fatalf("bare CalendarDef unexpected: %+v", bare.CalendarDef())
	}
	if bare.effectiveLangLocked("") != "en" {
		t.Fatalf("bare effectiveLangLocked = %q, want en", bare.effectiveLangLocked(""))
	}
	if resp := bare.localizedErrResp(nil, wire.CodeInternalError, "missing.key"); string(resp.ID) != "null" || resp.Error == nil {
		t.Fatalf("localizedErrResp(nil id) unexpected: %+v", resp)
	}
	// Stateless save with nil engine returns CodeInternalError.
	if _, rpcErr, _ := bare.handleTimelineSaveLocked(ctx); rpcErr == nil || rpcErr.Code != wire.CodeInternalError {
		t.Fatalf("bare handleTimelineSaveLocked got %+v, want CodeInternalError", rpcErr)
	}

	// Persistent server setup.
	dataDir := t.TempDir()
	srv, err := New(ctx, Config{
		DataDir: dataDir,
		Seed:    20264510,
		Cadence: kernel.CadenceMonthly,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	if srv.CurrentCadence() != kernel.CadenceMonthly {
		t.Fatalf("CurrentCadence = %v", srv.CurrentCadence())
	}
	if srv.CalendarDef().StartYear == 0 {
		t.Fatalf("CalendarDef StartYear = 0")
	}

	// Invalid JSON-RPC version rejected via HandleRawJSON cleanly; nil ID defaults to null in Dispatch.
	rawBadVer := srv.HandleRawJSON(ctx, []byte(`{"jsonrpc":"1.0","id":7,"method":"session.hello"}`))
	var badVer wire.RPCResponse
	if err := json.Unmarshal(rawBadVer, &badVer); err != nil || badVer.Error == nil || badVer.Error.Code != wire.CodeInvalidRequest {
		t.Fatalf("bad JSONRPC version got %+v err=%v, want CodeInvalidRequest", badVer.Error, err)
	}
	if nilIDResp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", Method: "session.hello"}); string(nilIDResp.ID) != "null" {
		t.Fatalf("nil ID Dispatch got ID=%s, want null", string(nilIDResp.ID))
	}

	// parseFlexibleSeed edge cases.
	for _, tc := range []struct {
		raw     string
		want    uint64
		hasSeed bool
		wantErr bool
	}{
		{"", 0, false, false},
		{"null", 0, false, false},
		{`""`, 0, false, false},
		{`"   "`, 0, false, false},
		{`"12345"`, 12345, true, false},
		{`"not-a-num"`, 0, false, true},
		{`98765`, 98765, true, false},
		{`true`, 0, false, true},
	} {
		v, ok, pErr := parseFlexibleSeed(json.RawMessage(tc.raw))
		if (pErr != nil) != tc.wantErr || v != tc.want || ok != tc.hasSeed {
			t.Errorf("parseFlexibleSeed(%s) = (%d, %v, %v), want (%d, %v, err=%v)", tc.raw, v, ok, pErr, tc.want, tc.hasSeed, tc.wantErr)
		}
	}

	// Invalid JSON params across dispatcher methods.
	invalidMethods := []string{
		"query.markets",
		"sim.save_aspiration_profile",
		"query.my_grain",
		"query.workstation_bundle",
		"ui.mark_panels_seen",
		"query.biography",
		"timeline.create",
		"timeline.evolved_world",
		"challenge.start",
		"timeline.fork",
		"timeline.rename",
		"timeline.delete",
		"sim.apply",
		"sim.queue_action",
		"sim.cancel_queued_action",
		"sim.advance",
		"sim.step_until_boundary",
		"query.chronicle",
		"query.telemetry",
		"query.hall_of_fame",
		"query.name_pool",
		"query.wildcard_roll",
		"presets.save",
		"presets.delete",
		"query.launch_catalog",
		"packs.list",
		"packs.validate",
		"packs.apply",
		"replay.export",
		"replay.verify",
	}
	for _, m := range invalidMethods {
		resp := v450CallRPCRaw(ctx, srv, m, "{broken")
		if resp.Error == nil || resp.Error.Code != wire.CodeInvalidParams {
			t.Errorf("method %s with invalid JSON got %+v, want CodeInvalidParams", m, resp.Error)
		}
	}

	// Export biography valid + error case, workstation_bundle with explicit options, my_grain limit clamp.
	if resp := v450CallRPC(ctx, srv, "query.biography", map[string]any{"lang": "en", "format": "markdown"}); resp.Error != nil {
		t.Fatalf("query.biography markdown failed: %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "query.biography", map[string]any{"lang": "en", "format": "invalid_fmt"}); resp.Error == nil {
		t.Fatal("expected query.biography invalid format to error")
	}
	incFalse := false
	ml := 999999
	if resp := v450CallRPC(ctx, srv, "query.workstation_bundle", map[string]any{
		"lang":              "en",
		"include_countries": &incFalse,
		"markets_limit":     &ml,
	}); resp.Error != nil {
		t.Fatalf("query.workstation_bundle failed: %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "query.my_grain", map[string]any{"limit": 999999}); resp.Error != nil {
		t.Fatalf("query.my_grain failed: %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "query.markets", map[string]any{"limit": 999999}); resp.Error != nil {
		t.Fatalf("query.markets failed: %+v", resp.Error)
	}

	// Timeline save, rename (validation + >80 rune truncation + not found), fork (parent mismatch + defaults), delete (validation + active conflict + success).
	if resp := v450CallRPC(ctx, srv, "timeline.save", nil); resp.Error != nil {
		t.Fatalf("timeline.save failed: %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "timeline.fork", map[string]any{"parent_id": "wrong-parent"}); resp.Error == nil || resp.Error.Code != wire.CodeConflict {
		t.Fatalf("fork wrong parent got %+v, want CodeConflict", resp.Error)
	}
	forkResp := v450CallRPC(ctx, srv, "timeline.fork", map[string]any{})
	if forkResp.Error != nil {
		t.Fatalf("fork default args failed: %+v", forkResp.Error)
	}
	forkMeta, ok := forkResp.Result.(wire.TimelineMetaDTO)
	if !ok || forkMeta.ID == "" {
		t.Fatalf("unexpected fork result: %#v", forkResp.Result)
	}
	if resp := v450CallRPC(ctx, srv, "timeline.rename", map[string]any{"timeline_id": "", "name": "X"}); resp.Error == nil || resp.Error.Code != wire.CodeInvalidParams {
		t.Fatalf("rename empty id got %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "timeline.rename", map[string]any{"timeline_id": forkMeta.ID, "name": "   "}); resp.Error == nil || resp.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("rename empty name got %+v", resp.Error)
	}
	longName := strings.Repeat("Я", 95)
	renResp := v450CallRPC(ctx, srv, "timeline.rename", map[string]any{"timeline_id": forkMeta.ID, "name": longName})
	if renResp.Error != nil {
		t.Fatalf("rename long name failed: %+v", renResp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "timeline.rename", map[string]any{"timeline_id": "no-such-tl", "name": "Valid"}); resp.Error == nil {
		t.Fatal("expected rename missing timeline to error")
	}
	if resp := v450CallRPC(ctx, srv, "timeline.delete", map[string]any{"timeline_id": ""}); resp.Error == nil || resp.Error.Code != wire.CodeInvalidParams {
		t.Fatalf("delete empty id got %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "timeline.delete", map[string]any{"timeline_id": forkMeta.ID}); resp.Error == nil || resp.Error.Code != wire.CodeConflict {
		t.Fatalf("delete active timeline got %+v, want CodeConflict", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "timeline.delete", map[string]any{"timeline_id": "no-such-tl"}); resp.Error == nil {
		t.Fatal("expected delete missing timeline to error")
	}

	// Reopen server on existing DataDir to cover New() resuming existing archive.
	srv2, err := New(ctx, Config{
		DataDir: dataDir,
		Seed:    20264510,
		Cadence: kernel.CadenceMonthly,
	})
	if err != nil {
		t.Fatalf("server.New resume existing timeline: %v", err)
	}
	defer func() { _ = srv2.Close() }()

	// sim.apply mismatch + sim.advance mismatch/invalid cadence/max clamp + auto-invest + step_until_boundary clamp.
	if resp := v450CallRPC(ctx, srv, "sim.apply", map[string]any{"timeline_id": "other-tl", "type": "rest"}); resp.Error == nil || resp.Error.Code != wire.CodeConflict {
		t.Fatalf("sim.apply mismatch got %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "sim.advance", map[string]any{"timeline_id": "other-tl", "ticks": 1}); resp.Error == nil || resp.Error.Code != wire.CodeConflict {
		t.Fatalf("sim.advance mismatch got %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "sim.advance", map[string]any{"cadence": "bogus_cadence"}); resp.Error == nil || resp.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("sim.advance bogus cadence got %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "sim.advance", map[string]any{"cadence": "monthly"}); resp.Error != nil {
		t.Fatalf("sim.advance monthly cadence failed: %+v", resp.Error)
	}
	// Enable auto-invest and advance + step_until_boundary.
	_ = v450CallRPC(ctx, srv, "session.set_prefs", map[string]any{
		"auto_invest_mode":           "index",
		"auto_invest_basis":          "net_income",
		"auto_invest_pct":            20,
		"auto_invest_reserve_months": 6,
	})
	if resp := v450CallRPC(ctx, srv, "sim.advance", map[string]any{"ticks": 2}); resp.Error != nil {
		t.Fatalf("sim.advance with autoinvest failed: %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "sim.step_until_boundary", map[string]any{"max_ticks": 9999}); resp.Error != nil {
		t.Fatalf("sim.step_until_boundary clamped failed: %+v", resp.Error)
	}

	// Queue / cancel validation errors.
	if resp := v450CallRPC(ctx, srv, "sim.queue_action", map[string]any{"type": "   "}); resp.Error == nil || resp.Error.Code != wire.CodeInvalidParams {
		t.Fatalf("queue_action empty type got %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "sim.queue_action", map[string]any{"type": "nonexistent_cmd_v450"}); resp.Error == nil {
		t.Fatal("expected unknown queue_action to fail")
	}
	if resp := v450CallRPC(ctx, srv, "sim.cancel_queued_action", map[string]any{"id": ""}); resp.Error == nil || resp.Error.Code != wire.CodeInvalidParams {
		t.Fatalf("cancel_queued_action empty id got %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "sim.cancel_queued_action", map[string]any{"id": "nonexistent-plan-id"}); resp.Error == nil {
		t.Fatal("expected unknown cancel_queued_action id to fail")
	}

	// Query chronicle scopes + telemetry range + hall of fame limit clamp.
	for _, params := range []map[string]any{
		{"scope": "world", "limit": 99999},
		{"scope": "all", "actor_only": true},
		{"include_world_news": true, "limit": 10},
	} {
		if resp := v450CallRPC(ctx, srv, "query.chronicle", params); resp.Error != nil {
			t.Fatalf("query.chronicle %v failed: %+v", params, resp.Error)
		}
	}
	if resp := v450CallRPC(ctx, srv, "query.telemetry", map[string]any{
		"entity_id": wire.NewEntityIDStr(srv.Engine().State.ActiveActorID),
		"from_tick": 1,
		"to_tick":   100,
	}); resp.Error != nil {
		t.Fatalf("query.telemetry failed: %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "query.hall_of_fame", map[string]any{"limit": 99999, "lang": "ru"}); resp.Error != nil {
		t.Fatalf("query.hall_of_fame failed: %+v", resp.Error)
	}

	// Evolved world: from_timeline_id with from_tick, from_timeline_id without from_tick, and target_year with seed.
	curTL := forkMeta.ID
	if resp := v450CallRPC(ctx, srv, "timeline.evolved_world", map[string]any{
		"from_timeline_id": curTL,
		"from_tick":        0,
		"target_year":      2028,
	}); resp.Error != nil {
		t.Fatalf("evolved_world from_tick failed: %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "timeline.evolved_world", map[string]any{
		"from_timeline_id": curTL,
		"target_year":      2028,
	}); resp.Error != nil {
		t.Fatalf("evolved_world from_timeline failed: %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "timeline.evolved_world", map[string]any{
		"target_year": 2028,
		"seed":        "42424242",
	}); resp.Error != nil {
		t.Fatalf("evolved_world clean target_year failed: %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "timeline.evolved_world", map[string]any{
		"seed": "not-a-seed",
	}); resp.Error == nil || resp.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("evolved_world bad seed got %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "timeline.evolved_world", map[string]any{
		"from_timeline_id": "missing-timeline-id",
	}); resp.Error == nil {
		t.Fatal("expected evolved_world missing from_timeline_id to fail")
	}

	// Challenge start with weekly default (empty code).
	if resp := v450CallRPC(ctx, srv, "challenge.start", map[string]any{"lang": "ru"}); resp.Error != nil {
		t.Fatalf("challenge.start default weekly failed: %+v", resp.Error)
	}
}

func TestV450StatelessServerChronicleTelemetryReplayAndRPCErrors(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv, err := New(ctx, Config{
		DataDir: "", // stateless
		Seed:    20264511,
		Cadence: kernel.CadenceMonthly,
	})
	if err != nil {
		t.Fatalf("server.New stateless: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// Stateless errors for archive-dependent endpoints.
	for _, tc := range []struct {
		method string
		params any
	}{
		{"timeline.fork", map[string]any{}},
		{"timeline.rename", map[string]any{"timeline_id": "a", "name": "b"}},
		{"timeline.delete", map[string]any{"timeline_id": "a"}},
		{"timeline.diff", map[string]any{"branch_a_id": "a", "branch_b_id": "b"}},
		{"timeline.evolved_world", map[string]any{"from_timeline_id": "a"}},
	} {
		if resp := v450CallRPC(ctx, srv, tc.method, tc.params); resp.Error == nil || resp.Error.Code != wire.CodePersistenceFailed {
			t.Errorf("stateless %s got %+v, want CodePersistenceFailed", tc.method, resp.Error)
		}
	}

	// Stateless timeline.save returns persisted=false.
	saveResp := v450CallRPC(ctx, srv, "timeline.save", nil)
	if saveResp.Error != nil {
		t.Fatalf("stateless timeline.save failed: %+v", saveResp.Error)
	}
	if m, ok := saveResp.Result.(map[string]any); !ok || m["persisted"] != false {
		t.Fatalf("stateless timeline.save unexpected result: %#v", saveResp.Result)
	}

	// Stateless query.hall_of_fame returns empty slice.
	if resp := v450CallRPC(ctx, srv, "query.hall_of_fame", nil); resp.Error != nil {
		t.Fatalf("stateless hall_of_fame failed: %+v", resp.Error)
	}

	// Advance a few ticks in stateless mode and query chronicle with pagination/scopes + telemetry fallback + stateless replay.export.
	_ = v450CallRPC(ctx, srv, "sim.advance", map[string]any{"ticks": 6})
	for _, params := range []map[string]any{
		{"scope": "personal_feed", "limit": 2, "actor_only": true},
		{"scope": "world", "limit": 2},
		{"scope": "all", "before_seq": 999999, "limit": 1},
	} {
		if resp := v450CallRPC(ctx, srv, "query.chronicle", params); resp.Error != nil {
			t.Fatalf("stateless query.chronicle %v failed: %+v", params, resp.Error)
		}
	}
	if resp := v450CallRPC(ctx, srv, "query.telemetry", map[string]any{"metrics": []string{"health", "stress"}}); resp.Error != nil {
		t.Fatalf("stateless query.telemetry failed: %+v", resp.Error)
	}
	expResp := v450CallRPC(ctx, srv, "replay.export", nil)
	if expResp.Error != nil {
		t.Fatalf("stateless replay.export failed: %+v", expResp.Error)
	}

	// Cover all rpcErrorLang codes on both live server and nil server (EN and RU fallbacks).
	codes := []int{
		wire.CodeParseError,
		wire.CodeInvalidRequest,
		wire.CodeMethodNotFound,
		wire.CodeInvalidParams,
		wire.CodeTimelineNotFound,
		wire.CodeSeqMismatch,
		wire.CodePersistenceFailed,
		wire.CodeIronmanForbidden,
		wire.CodePackHashMismatch,
		wire.CodeInterruptPending,
		wire.CodeNotAuthenticated,
		wire.CodeSimBlocked,
		wire.CodeConflict,
		wire.CodeInternalError,
	}
	var nilSrv *Server
	for _, code := range codes {
		if e := srv.rpcErrorLang(code, nil, "en"); e == nil || e.Message == "" || e.ErrorKey == "" {
			t.Errorf("srv.rpcErrorLang(%d, en) invalid: %+v", code, e)
		}
		if e := nilSrv.rpcErrorLang(code, nil, "en"); e == nil || e.Message == "" {
			t.Errorf("nilSrv.rpcErrorLang(%d, en) invalid: %+v", code, e)
		}
		if e := nilSrv.rpcErrorLang(code, nil, "ru"); e == nil || e.Message == "" {
			t.Errorf("nilSrv.rpcErrorLang(%d, ru) invalid: %+v", code, e)
		}
	}
	// Unknown key fallback in rpcErrorKeyLang.
	if e := srv.rpcErrorKeyLang(wire.CodeInvalidInput, "modern.err.definitely.nonexistent.key", "en", nil); e == nil || e.Code != wire.CodeInvalidInput {
		t.Fatalf("rpcErrorKeyLang missing key fallback unexpected: %+v", e)
	}
	// ActionBlockedError with Code propagates ErrorKey.
	blkErr := &sim.ActionBlockedError{Code: sim.ErrorCode("modern.err.unavailable")}
	if e := srv.rpcErrorLang(wire.CodeSimBlocked, blkErr, "en"); e == nil || e.ErrorKey != "modern.err.unavailable" {
		t.Fatalf("ActionBlockedError ErrorKey = %+v, want modern.err.unavailable", e)
	}
}

func TestV450PrefsPersistenceStudioAndParityEdges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// Exercise LoadPrefs + ExplicitLang + SavePrefs + LoadPresets + SavePresets callbacks.
	boolTrue := true
	vol70 := 70
	savedPrefsCount := 0
	var memPresets []wire.CharacterPresetDTO
	failSavePreset := false

	srv, err := New(ctx, Config{
		DataDir:      t.TempDir(),
		Seed:         20264512,
		Cadence:      kernel.CadenceMonthly,
		DefaultLang:  "ru",
		ExplicitLang: true,
		LoadPrefs: func() (wire.SessionPrefsDTO, bool, error) {
			return wire.SessionPrefsDTO{
				Lang:                      "en",
				DisplayCurrency:           "eur",
				DisplayPriceBasis:         "nominal",
				Units:                     "metric",
				Theme:                     "obsidian",
				ContentFilter:             "standard",
				LeaveOutFrighteningScenes: &boolTrue,
				PauseAndReflect:           &boolTrue,
				HideDecisionCardsAuto:     &boolTrue,
				DefaultPlaySpeed:          2,
				BreakReminderMinutes:      30,
				FontScale:                 115,
				TutorialCompleted:         &boolTrue,
				TutorialHintsEnabled:      &boolTrue,
				AudioEnabled:              &boolTrue,
				MasterVolume:              &vol70,
				MusicVolume:               &vol70,
				SFXVolume:                 &vol70,
				AutoInvestMode:            "balanced_50_50",
				AutoInvestBasis:           "cash_surplus",
				AutoInvestPct:             25,
				AutoInvestReserveMonths:   6,
				DefaultCadence:            "monthly",
				StorytellerPreset:         "intense",
				DefaultBirthRegion:        "europe",
				ProMarketsMode:            &boolTrue,
				AutopilotDefault:          &boolTrue,
				AutopilotPreset:           "personality",
				AutopilotMilestoneMode:    "standard",
				AutopilotMilestones:       &wire.AutopilotMilestonesDTO{MarriageOrProposal: true, DeathOrHeirSelection: true},
				PronounPolicy:             "historical",
			}, true, nil
		},
		SavePrefs: func(p wire.SessionPrefsDTO) error {
			savedPrefsCount++
			return nil
		},
		LoadPresets: func() []wire.CharacterPresetDTO {
			return memPresets
		},
		SavePresets: func(list []wire.CharacterPresetDTO) error {
			if failSavePreset {
				return errors.New("disk full")
			}
			memPresets = append([]wire.CharacterPresetDTO(nil), list...)
			return nil
		},
	})
	if err != nil {
		t.Fatalf("server.New with callbacks: %v", err)
	}
	defer func() { _ = srv.Close() }()

	gotPrefs := srv.CurrentPrefs()
	if gotPrefs.Lang != "ru" {
		t.Fatalf("ExplicitLang should override persisted lang, got %q", gotPrefs.Lang)
	}
	if gotPrefs.AutoInvestMode != "balanced_50_50" || gotPrefs.AutoInvestPct != 25 || gotPrefs.AutopilotPreset != "personality_driven" {
		t.Fatalf("merged prefs unexpected: %+v", gotPrefs)
	}
	// Nil engine guard on applyPrefsToEngineLocked.
	srv.applyPrefsToEngineLocked(nil)

	// Trigger SavePrefs callback.
	if resp := v450CallRPC(ctx, srv, "session.set_prefs", map[string]any{"theme": "warm-sepia"}); resp.Error != nil {
		t.Fatalf("session.set_prefs failed: %+v", resp.Error)
	}
	if savedPrefsCount == 0 {
		t.Fatal("expected SavePrefs callback to be invoked")
	}

	// loadPrefsJSON / savePrefsJSON error paths.
	errDir := t.TempDir()
	// Oversized prefs.json (> 256 KiB).
	bigPath := prefsJSONPath(errDir)
	if err := os.WriteFile(bigPath, bytes.Repeat([]byte("a"), maxPrefsFileBytes+10), 0o600); err != nil {
		t.Fatalf("write oversized prefs: %v", err)
	}
	if _, _, err := loadPrefsJSON(errDir); err == nil {
		t.Fatal("expected oversized prefs.json to fail")
	}
	// Directory at prefs.json path triggers read error.
	dirAsFile := t.TempDir()
	if err := os.Mkdir(prefsJSONPath(dirAsFile), 0o700); err != nil {
		t.Fatalf("mkdir prefs.json: %v", err)
	}
	if _, _, err := loadPrefsJSON(dirAsFile); err == nil {
		t.Fatal("expected directory as prefs.json to fail")
	}
	// Regular file as DataDir causes savePrefsJSON MkdirAll failure.
	fileAsDir := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(fileAsDir, []byte("x"), 0o600); err != nil {
		t.Fatalf("write fileAsDir: %v", err)
	}
	if err := savePrefsJSON(fileAsDir, wire.SessionPrefsDTO{Lang: "en"}); err == nil {
		t.Fatal("expected savePrefsJSON into regular file path to fail")
	}

	// Studio presets save/replace/truncate/cap/delete/error.
	if resp := v450CallRPC(ctx, srv, "query.wildcard_roll", map[string]any{"seed": ""}); resp.Error != nil {
		t.Fatalf("query.wildcard_roll empty seed failed: %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "presets.save", map[string]any{"name": "   "}); resp.Error == nil || resp.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("presets.save blank name got %+v", resp.Error)
	}
	// Save 25 presets (also testing >48 rune truncation and cap at 24).
	for i := 0; i < 25; i++ {
		name := fmt.Sprintf("Preset-%02d-%s", i, strings.Repeat("Z", 50))
		if resp := v450CallRPC(ctx, srv, "presets.save", map[string]any{"name": name}); resp.Error != nil {
			t.Fatalf("presets.save %d failed: %+v", i, resp.Error)
		}
	}
	if len(memPresets) != maxServerCharacterPresets {
		t.Fatalf("expected presets capped at %d, got %d", maxServerCharacterPresets, len(memPresets))
	}
	// Replace existing preset ID.
	targetID := memPresets[0].ID
	if resp := v450CallRPC(ctx, srv, "presets.save", map[string]any{"id": targetID, "name": "Replaced"}); resp.Error != nil {
		t.Fatalf("presets.save replace failed: %+v", resp.Error)
	}
	if memPresets[0].Name != "Replaced" {
		t.Fatalf("expected replaced name, got %q", memPresets[0].Name)
	}
	// Delete validation + persistence failure + success.
	if resp := v450CallRPC(ctx, srv, "presets.delete", map[string]any{"id": "  "}); resp.Error == nil || resp.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("presets.delete blank id got %+v", resp.Error)
	}
	failSavePreset = true
	if resp := v450CallRPC(ctx, srv, "presets.save", map[string]any{"name": "ShouldFail"}); resp.Error == nil || resp.Error.Code != wire.CodePersistenceFailed {
		t.Fatalf("presets.save failure got %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "presets.delete", map[string]any{"id": targetID}); resp.Error == nil || resp.Error.Code != wire.CodePersistenceFailed {
		t.Fatalf("presets.delete failure got %+v", resp.Error)
	}
	failSavePreset = false
	if resp := v450CallRPC(ctx, srv, "presets.delete", map[string]any{"id": targetID}); resp.Error != nil {
		t.Fatalf("presets.delete failed: %+v", resp.Error)
	}

	// validateRequestedPackDirs edge cases.
	if dirs, err := validateRequestedPackDirs(nil, nil); err != nil || len(dirs) != 0 {
		t.Fatalf("empty requested failed: %v %v", dirs, err)
	}
	if _, err := validateRequestedPackDirs(nil, []string{"/tmp"}); err == nil {
		t.Fatal("expected unconfigured pack dirs error")
	}
	if _, err := validateRequestedPackDirs([]string{"   "}, []string{"/tmp"}); err == nil {
		t.Fatal("expected blank configured roots error")
	}
	rootDir := t.TempDir()
	subDir := filepath.Join(rootDir, "subpack")
	if err := os.MkdirAll(subDir, 0o700); err != nil {
		t.Fatalf("mkdir subDir: %v", err)
	}
	validDirs, err := validateRequestedPackDirs([]string{"", rootDir}, []string{"", subDir})
	if err != nil || len(validDirs) != 1 {
		t.Fatalf("expected valid subdir allowed, got %v err=%v", validDirs, err)
	}
	if _, err := validateRequestedPackDirs([]string{rootDir}, []string{t.TempDir()}); err == nil {
		t.Fatal("expected outside pack dir to be rejected")
	}

	// Parity endpoints: query.launch_catalog limit clamp, packs.validate/packs.apply/replay.verify edges.
	if resp := v450CallRPC(ctx, srv, "query.launch_catalog", map[string]any{"limit": 999999}); resp.Error != nil {
		t.Fatalf("query.launch_catalog failed: %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "packs.list", map[string]any{"dirs": []string{t.TempDir()}}); resp.Error == nil || resp.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("packs.list outside dir got %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "packs.validate", map[string]any{"pack_dirs": []string{t.TempDir()}}); resp.Error == nil || resp.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("packs.validate outside dir got %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "packs.validate", map[string]any{"pack_ids": []string{"core.modern"}}); resp.Error != nil {
		t.Fatalf("packs.validate pack_ids failed: %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "packs.apply", map[string]any{"pack_dirs": []string{t.TempDir()}}); resp.Error == nil || resp.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("packs.apply outside dir got %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "packs.apply", map[string]any{"pack_ids": []string{"nonexistent.pack.v450"}}); resp.Error == nil || resp.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("packs.apply unknown pack got %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "replay.export", map[string]any{"timeline_id": "nonexistent-tl"}); resp.Error == nil {
		t.Fatal("expected replay.export missing timeline to fail")
	}

	// replay.verify raw bundle + tick cap via TicksAdvance, advance payload, and TargetTick delta.
	rawBundle := sim.ReplayBundle{
		FormatVersion: 1,
		TargetTick:    1,
		Commands: []sim.ReplayCommandRecord{
			{Tick: 1, TicksAdvance: MaxReplayVerifyTicks + 1},
		},
	}
	if resp := v450CallRPC(ctx, srv, "replay.verify", rawBundle); resp.Error == nil || resp.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("replay.verify TicksAdvance cap got %+v", resp.Error)
	}
	advPayloadBundle := sim.ReplayBundle{
		FormatVersion: 1,
		TargetTick:    10,
		Commands: []sim.ReplayCommandRecord{
			{
				Tick: 1,
				Envelope: kernel.CommandEnvelope{
					Type:    "advance",
					Payload: json.RawMessage(fmt.Sprintf(`{"ticks":%d}`, MaxReplayVerifyTicks+5)),
				},
			},
		},
	}
	if resp := v450CallRPC(ctx, srv, "replay.verify", map[string]any{"bundle": advPayloadBundle}); resp.Error == nil || resp.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("replay.verify advance payload cap got %+v", resp.Error)
	}
	cumBundle := sim.ReplayBundle{
		FormatVersion: 1,
		TargetTick:    kernel.Tick(MaxReplayVerifyTicks),
		Commands: []sim.ReplayCommandRecord{
			{Tick: 10, TicksAdvance: MaxReplayVerifyTicks - 20},
			{Tick: 10, TicksAdvance: 30},
		},
	}
	if resp := v450CallRPC(ctx, srv, "replay.verify", map[string]any{"bundle": cumBundle}); resp.Error == nil || resp.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("replay.verify cumulative tick cap got %+v", resp.Error)
	}
	targetDeltaBundle := sim.ReplayBundle{
		FormatVersion: 1,
		TargetTick:    kernel.Tick(MaxReplayVerifyTicks),
		Commands: []sim.ReplayCommandRecord{
			{Tick: 10, TicksAdvance: 100},
			{Tick: 5, TicksAdvance: 100},
		},
	}
	_ = v450CallRPC(ctx, srv, "replay.verify", map[string]any{"bundle": targetDeltaBundle})
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("broken pipe") }

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

type v450SyncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *v450SyncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *v450SyncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestV450ServeStdioEdges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv, err := New(ctx, Config{DataDir: "", Seed: 20264513, Cadence: kernel.CadenceMonthly})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// Blank lines + valid request + broadcast notification.
	in := strings.NewReader("\n   \n{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"sim.advance\",\"params\":{\"ticks\":1}}\n")
	var out v450SyncBuffer
	if err := srv.ServeStdio(ctx, in, &out); err != nil {
		t.Fatalf("ServeStdio valid: %v", err)
	}
	if !strings.Contains(out.String(), `"jsonrpc":"2.0"`) {
		t.Fatalf("ServeStdio missing JSON-RPC output: %q", out.String())
	}

	// Writer error propagates cleanly.
	in2 := strings.NewReader("{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"session.hello\"}\n")
	if err := srv.ServeStdio(ctx, in2, failingWriter{}); err == nil {
		t.Fatal("expected ServeStdio writer error")
	}

	// Reader error propagates cleanly.
	var out3 v450SyncBuffer
	if err := srv.ServeStdio(ctx, failingReader{}, &out3); err == nil {
		t.Fatal("expected ServeStdio reader error")
	}

	// Canceled context exits cleanly.
	cCtx, cancel := context.WithCancel(ctx)
	cancel()
	in4 := strings.NewReader("{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"session.hello\"}\n")
	var out4 v450SyncBuffer
	if err := srv.ServeStdio(cCtx, in4, &out4); err != nil {
		t.Fatalf("ServeStdio canceled ctx returned %v, want nil", err)
	}
}

func v450BuildMaskedFrame(fin bool, rsv byte, opcode byte, payload []byte) []byte {
	var buf bytes.Buffer
	b0 := (rsv & 0x70) | (opcode & 0x0F)
	if fin {
		b0 |= 0x80
	}
	buf.WriteByte(b0)
	n := len(payload)
	switch {
	case n < 126:
		buf.WriteByte(0x80 | byte(n))
	case n <= 65535:
		buf.WriteByte(0x80 | 126)
		var ext [2]byte
		binary.BigEndian.PutUint16(ext[:], uint16(n))
		buf.Write(ext[:])
	default:
		buf.WriteByte(0x80 | 127)
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], uint64(n))
		buf.Write(ext[:])
	}
	mask := [4]byte{0x12, 0x34, 0x56, 0x78}
	buf.Write(mask[:])
	masked := make([]byte, n)
	for i := range payload {
		masked[i] = payload[i] ^ mask[i&3]
	}
	buf.Write(masked)
	return buf.Bytes()
}

func TestV450WSHTTPAndRFC6455ProtocolEdges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// ValidateBindConfig cases.
	if err := ValidateBindConfig(Config{ListenAddr: ""}); err != nil {
		t.Fatalf("empty ListenAddr failed: %v", err)
	}
	if err := ValidateBindConfig(Config{ListenAddr: "bad-addr-no-port"}); err == nil {
		t.Fatal("expected invalid ListenAddr error")
	}
	if err := ValidateBindConfig(Config{ListenAddr: "0.0.0.0:8080", AllowRemote: false}); err == nil {
		t.Fatal("expected AllowRemote=false error")
	}
	if err := ValidateBindConfig(Config{ListenAddr: "0.0.0.0:8080", AllowRemote: true, AuthToken: ""}); err == nil {
		t.Fatal("expected empty AuthToken error")
	}
	if err := ValidateBindConfig(Config{ListenAddr: "0.0.0.0:8080", AllowRemote: true, AuthToken: "secret"}); err != nil {
		t.Fatalf("valid remote config failed: %v", err)
	}

	// parseCanonicalOrigin and parseRequestHostPort edge cases.
	for _, tc := range []struct {
		raw    string
		wantOK bool
	}{
		{"", false},
		{"*", false},
		{"https://user@localhost", false},
		{"http://localhost/path", false},
		{"ftp://localhost", false},
		{"http://", false},
		{"http://localhost:99999", false},
		{"https://localhost", true},
		{"http://127.0.0.1:7777", true},
	} {
		if _, _, _, ok := parseCanonicalOrigin(tc.raw); ok != tc.wantOK {
			t.Errorf("parseCanonicalOrigin(%q) ok=%v, want %v", tc.raw, ok, tc.wantOK)
		}
	}
	for _, tc := range []struct {
		raw    string
		isTLS  bool
		wantOK bool
		port   string
	}{
		{"", false, false, ""},
		{"[::1]", false, true, "80"},
		{"[::1]", true, true, "443"},
		{"[not-ip]", false, false, ""},
		{"bad:host:extra", false, false, ""},
		{"localhost", true, true, "443"},
		{"localhost:0", false, false, ""},
		{":8080", false, false, ""},
	} {
		_, p, ok := parseRequestHostPort(tc.raw, tc.isTLS)
		if ok != tc.wantOK || (ok && p != tc.port) {
			t.Errorf("parseRequestHostPort(%q, %v) = (port=%q, ok=%v), want (port=%q, ok=%v)", tc.raw, tc.isTLS, p, ok, tc.port, tc.wantOK)
		}
	}

	// Server HTTP + WS endpoints + ServeHTTPWithCallback lifecycle.
	srv, err := New(ctx, Config{DataDir: "", Seed: 20264514, Cadence: kernel.CadenceMonthly, AuthToken: "tok123"})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// IdleExit reconnect cancel & default grace.
	srv.SetIdleExit(0, func() {})
	if !srv.tryAcquireWSClient() {
		t.Fatal("tryAcquireWSClient failed")
	}
	srv.trackWSDisconnect() // starts idle timer with default grace
	if !srv.tryAcquireWSClient() {
		t.Fatal("tryAcquireWSClient 2 failed")
	}
	srv.trackWSDisconnect()

	// HTTP RPC oversized payload -> 413.
	h := srv.Handler()
	bigBody := bytes.NewReader(bytes.Repeat([]byte("x"), MaxRPCFrameBytes+128))
	reqBig := httptest.NewRequest(http.MethodPost, "/rpc", bigBody)
	reqBig.Header.Set("Authorization", "Bearer tok123")
	recBig := httptest.NewRecorder()
	h.ServeHTTP(recBig, reqBig)
	if recBig.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized /rpc status = %d, want 413", recBig.Code)
	}

	// WS method not allowed (POST -> 405).
	recWSPost := httptest.NewRecorder()
	h.ServeHTTP(recWSPost, httptest.NewRequest(http.MethodPost, "/ws", nil))
	if recWSPost.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /ws status = %d, want 405", recWSPost.Code)
	}

	// upgradeWebSocket validation failures directly.
	for _, tc := range []struct {
		name     string
		method   string
		headers  map[string]string
		wantCode int
	}{
		{"non-get", http.MethodPost, nil, http.StatusMethodNotAllowed},
		{"no-upgrade", http.MethodGet, nil, http.StatusUpgradeRequired},
		{"bad-ver", http.MethodGet, map[string]string{"Connection": "Upgrade", "Upgrade": "websocket", "Sec-WebSocket-Version": "12"}, http.StatusUpgradeRequired},
		{"no-key", http.MethodGet, map[string]string{"Connection": "Upgrade", "Upgrade": "websocket", "Sec-WebSocket-Version": "13"}, http.StatusBadRequest},
		{"no-hijack", http.MethodGet, map[string]string{"Connection": "Upgrade", "Upgrade": "websocket", "Sec-WebSocket-Version": "13", "Sec-WebSocket-Key": "dGhlIHNhbXBsZSBub25jZQ=="}, http.StatusInternalServerError},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, "/ws", nil)
		for k, v := range tc.headers {
			req.Header.Set(k, v)
		}
		if _, err := upgradeWebSocket(rec, req, "", 0, 0, 0); err == nil || rec.Code != tc.wantCode {
			t.Errorf("upgradeWebSocket %s: code=%d err=%v, want %d", tc.name, rec.Code, err, tc.wantCode)
		}
	}

	// ServeHTTPWithCallback error paths (bad bind + occupied port) and live listen + cancel.
	if err := srv.ServeHTTPWithCallback(ctx, "0.0.0.0:0", nil); err == nil {
		t.Fatal("expected ServeHTTPWithCallback to reject 0.0.0.0 without AllowRemote")
	}
	occ, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen: %v", err)
	}
	defer func() { _ = occ.Close() }()
	if err := srv.ServeHTTPWithCallback(ctx, occ.Addr().String(), nil); err == nil {
		t.Fatal("expected ServeHTTPWithCallback to fail on occupied port")
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	srv.SetWSTimeouts(2*time.Second, 2*time.Second, 30*time.Millisecond)
	addrCh := make(chan string, 1)
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ServeHTTPWithCallback(runCtx, "127.0.0.1:0", func(a string) { addrCh <- a })
	}()
	addr := <-addrCh

	// Open a raw WS client with subprotocol birthseed-v1 and bearer token to exercise live ping + broadcast.
	rawConn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	_, _ = fmt.Fprintf(rawConn, "GET /ws HTTP/1.1\r\nHost: %s\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\nSec-WebSocket-Protocol: birthseed-v1, bearer.tok123\r\n\r\n", addr)
	br := bufio.NewReader(rawConn)
	statusLine, err := br.ReadString('\n')
	if err != nil || !strings.Contains(statusLine, "101") {
		t.Fatalf("ws upgrade failed: %q err=%v", statusLine, err)
	}
	for {
		ln, err := br.ReadString('\n')
		if err != nil || ln == "\r\n" {
			break
		}
	}
	// Trigger a broadcast and wait briefly for ping ticker + broadcast write.
	_ = v450CallRPC(ctx, srv, "sim.advance", map[string]any{"ticks": 1})
	time.Sleep(80 * time.Millisecond)
	_ = rawConn.Close()

	cancel()
	if err := <-errCh; err != nil {
		t.Fatalf("ServeHTTPWithCallback shutdown error: %v", err)
	}

	// Direct wsConn ReadMessage / writeFrame protocol edge cases via net.Pipe().
	runPipe := func(t *testing.T, maxBytes int64, frames ...[]byte) ([]byte, error) {
		t.Helper()
		serverSide, clientSide := net.Pipe()
		defer func() { _ = serverSide.Close(); _ = clientSide.Close() }()
		ws := &wsConn{
			conn:         serverSide,
			br:           bufio.NewReader(serverSide),
			maxBytes:     maxBytes,
			readTimeout:  2 * time.Second,
			writeTimeout: 2 * time.Second,
		}
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Drain server replies so writes never block on net.Pipe().
			go func() { _, _ = io.Copy(io.Discard, clientSide) }()
			for _, f := range frames {
				_, _ = clientSide.Write(f)
			}
		}()
		msg, err := ws.ReadMessage()
		_ = clientSide.Close()
		wg.Wait()
		return msg, err
	}

	if _, err := runPipe(t, 1024, v450BuildMaskedFrame(true, 0x40, wsOpText, []byte("hi"))); err == nil {
		t.Fatal("expected RSV non-zero error")
	}
	if _, err := runPipe(t, 1024, []byte{0x81, 0x02, 'h', 'i'}); err == nil {
		t.Fatal("expected unmasked frame error")
	}
	if _, err := runPipe(t, 1024, v450BuildMaskedFrame(true, 0, 0x0B, nil)); err == nil {
		t.Fatal("expected unsupported control opcode error")
	}
	if _, err := runPipe(t, 1024, v450BuildMaskedFrame(false, 0, wsOpPing, nil)); err == nil {
		t.Fatal("expected fragmented control frame error")
	}
	if _, err := runPipe(t, 1024, v450BuildMaskedFrame(true, 0, wsOpPing, bytes.Repeat([]byte("a"), 126))); err == nil {
		t.Fatal("expected oversized control frame error")
	}
	if _, err := runPipe(t, 1024, v450BuildMaskedFrame(true, 0, wsOpContinuation, []byte("x"))); err == nil {
		t.Fatal("expected orphan continuation error")
	}
	if _, err := runPipe(t, 1024,
		v450BuildMaskedFrame(false, 0, wsOpText, []byte("a")),
		v450BuildMaskedFrame(true, 0, wsOpText, []byte("b")),
	); err == nil {
		t.Fatal("expected interleaved data frame error")
	}
	if _, err := runPipe(t, 1024, v450BuildMaskedFrame(true, 0, 0x03, []byte("x"))); err == nil {
		t.Fatal("expected unsupported data opcode error")
	}
	// 126-byte extended payload (>125 bytes).
	medPayload := bytes.Repeat([]byte("M"), 200)
	if got, err := runPipe(t, 4096, v450BuildMaskedFrame(true, 0, wsOpText, medPayload)); err != nil || !bytes.Equal(got, medPayload) {
		t.Fatalf("126-byte extended payload failed: len=%d err=%v", len(got), err)
	}
	// 127-byte 64-bit extended payload exceeding maxBytes -> ErrWSFrameTooLarge.
	var hugeHdr [14]byte
	hugeHdr[0] = 0x80 | wsOpText
	hugeHdr[1] = 0x80 | 127
	binary.BigEndian.PutUint64(hugeHdr[2:10], 100000)
	if _, err := runPipe(t, 1024, hugeHdr[:]); !errors.Is(err, ErrWSFrameTooLarge) {
		t.Fatalf("64-bit oversized frame got %v, want ErrWSFrameTooLarge", err)
	}
	// 127-byte 64-bit valid payload (70000 bytes) + ping/pong + close.
	big70k := bytes.Repeat([]byte("B"), 70000)
	if got, err := runPipe(t, 100000,
		v450BuildMaskedFrame(true, 0, wsOpPing, []byte("p")),
		v450BuildMaskedFrame(true, 0, wsOpPong, []byte("p")),
		v450BuildMaskedFrame(true, 0, wsOpBinary, big70k),
	); err != nil || !bytes.Equal(got, big70k) {
		t.Fatalf("64-bit valid payload failed: len=%d err=%v", len(got), err)
	}
	if _, err := runPipe(t, 1024, v450BuildMaskedFrame(true, 0, wsOpClose, nil)); !errors.Is(err, ErrWSClosed) {
		t.Fatalf("close frame got %v, want ErrWSClosed", err)
	}
	// Fragment count exceeding maxWSFragments (64).
	manyFrags := make([][]byte, 0, maxWSFragments+2)
	manyFrags = append(manyFrags, v450BuildMaskedFrame(false, 0, wsOpText, []byte("a")))
	for i := 0; i < maxWSFragments+1; i++ {
		manyFrags = append(manyFrags, v450BuildMaskedFrame(false, 0, wsOpContinuation, []byte("b")))
	}
	if _, err := runPipe(t, 4096, manyFrags...); !errors.Is(err, ErrWSFrameTooLarge) {
		t.Fatalf("fragment cap got %v, want ErrWSFrameTooLarge", err)
	}

	// writeFrame sizes: 0, 200 (len16), 70000 (len64).
	sPipe, cPipe := net.Pipe()
	wsW := &wsConn{conn: sPipe, writeTimeout: 2 * time.Second}
	go func() { _, _ = io.Copy(io.Discard, cPipe) }()
	for _, sz := range []int{0, 200, 70000} {
		if err := wsW.WriteText(bytes.Repeat([]byte("W"), sz)); err != nil {
			t.Fatalf("WriteText(%d) failed: %v", sz, err)
		}
	}
	_ = sPipe.Close()
	_ = cPipe.Close()
}

func TestV450ServerDeepEdgeCoverage(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// 1. Server New() defaults (Seed=0, Cadence=0) and error paths (invalid PackConfig, DataDir is a regular file).
	ironOpts := sim.DefaultLaunchOptions()
	ironOpts.Ironman = true
	srvDef, err := New(ctx, Config{LaunchOptions: &ironOpts})
	if err != nil {
		t.Fatalf("New(default) failed: %v", err)
	}
	if resp := v450CallRPC(ctx, srvDef, "query.ui_visibility", nil); resp.Error != nil {
		t.Fatalf("stateless query.ui_visibility failed: %+v", resp.Error)
	}
	// Stateless Ironman replay.export.
	if resp := v450CallRPC(ctx, srvDef, "replay.export", nil); resp.Error != nil {
		t.Fatalf("stateless ironman replay.export failed: %+v", resp.Error)
	}
	// Stateless savePresetsLocked with empty DataDir.
	if resp := v450CallRPC(ctx, srvDef, "presets.save", map[string]any{"name": "MemOnly"}); resp.Error != nil {
		t.Fatalf("stateless presets.save failed: %+v", resp.Error)
	}
	_ = srvDef.Close()

	if _, err := New(ctx, Config{PackConfig: sim.PackLoadConfig{PackIDs: []string{"nonexistent.pack.v450"}}}); err == nil {
		t.Fatal("expected New with unknown PackID to fail")
	}
	filePath := filepath.Join(t.TempDir(), "regular-file")
	if err := os.WriteFile(filePath, []byte("x"), 0o600); err != nil {
		t.Fatalf("write regular file: %v", err)
	}
	if _, err := New(ctx, Config{DataDir: filePath}); err == nil {
		t.Fatal("expected New with regular file DataDir to fail")
	}
	// loadPrefsJSON with ENOTDIR (non-ENOENT error).
	if _, _, err := loadPrefsJSON(filePath); err == nil {
		t.Fatal("expected loadPrefsJSON on regular file DataDir to error")
	}
	// savePrefsJSON rename failure (prefs.json is a non-empty directory).
	renameDir := t.TempDir()
	blockingDir := prefsJSONPath(renameDir)
	if err := os.MkdirAll(filepath.Join(blockingDir, "sub"), 0o700); err != nil {
		t.Fatalf("mkdir blockingDir: %v", err)
	}
	if err := savePrefsJSON(renameDir, wire.SessionPrefsDTO{Lang: "en"}); err == nil {
		t.Fatal("expected savePrefsJSON rename over non-empty directory to fail")
	}

	// 2. Persistent server covering loadTimelineLocked fallback (empty LaunchOptionsJSON with Ironman/Scenario/QuickStart),
	// ui.mark_panels_seen, sim.advance clamp, sim.step_until_boundary default max_ticks, telemetry bounds, evolved_world errors,
	// and archive-closed rollback paths.
	dataDir := t.TempDir()
	srv, err := New(ctx, Config{DataDir: dataDir, Seed: 20264520, Cadence: kernel.CadenceMonthly})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	// Save a synthetic timeline without LaunchOptionsJSON directly in archive to cover loadTimelineLocked fallback branches.
	snap, err := srv.Engine().EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	// Strip LaunchOptions from snapshot by mutating engine state briefly.
	if err := srv.archive.CreateTimeline(ctx, sim.TimelineMeta{
		ID:               "legacy-meta-tl",
		Name:             "Legacy Meta",
		Seed:             20264520,
		PackSimHash:      srv.Engine().Bundle.SimPackHash(),
		Packs:            srv.Engine().Bundle.Order,
		IsIronman:        true,
		ScenarioID:       "tech_founder",
		QuickStartPreset: "random_birth",
	}, snap); err != nil {
		t.Fatalf("CreateTimeline legacy: %v", err)
	}
	if resp := v450CallRPC(ctx, srv, "timeline.load", map[string]any{"timeline_id": "legacy-meta-tl"}); resp.Error != nil {
		t.Fatalf("timeline.load legacy-meta-tl failed: %+v", resp.Error)
	}

	if resp := v450CallRPC(ctx, srv, "ui.mark_panels_seen", map[string]any{"panels": []string{"finance", "world"}}); resp.Error != nil {
		t.Fatalf("ui.mark_panels_seen failed: %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "sim.advance", map[string]any{"ticks": MaxAdvanceTicksRPC + 100}); resp.Error != nil {
		t.Fatalf("sim.advance clamped failed: %+v", resp.Error)
	}
	srv.Engine().State.PendingInterrupts = nil
	if resp := v450CallRPC(ctx, srv, "sim.step_until_boundary", map[string]any{"max_ticks": 0}); resp.Error != nil {
		t.Fatalf("sim.step_until_boundary default failed: %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "query.telemetry", map[string]any{"from_tick": 999999, "to_tick": 1}); resp.Error != nil {
		t.Fatalf("query.telemetry filtered failed: %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srv, "timeline.evolved_world", map[string]any{"target_year": 99999}); resp.Error == nil {
		t.Fatal("expected evolved_world target_year 99999 to fail")
	}
	if resp := v450CallRPC(ctx, srv, "timeline.evolved_world", map[string]any{
		"launch": map[string]any{"starting_cash_minor": "not-an-int"},
	}); resp.Error == nil || resp.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("evolved_world invalid launch got %+v", resp.Error)
	}

	// Queue a valid action on adult actor, then close archive to exercise persistence failure & rollback paths cleanly.
	adultOpts := sim.LaunchOptions{
		Mode:            sim.LaunchModeCustomBirth,
		StartingAge:     25,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 5_000_000,
	}
	srvQ, err := New(ctx, Config{DataDir: t.TempDir(), Seed: 20264525, Cadence: kernel.CadenceMonthly, LaunchOptions: &adultOpts})
	if err != nil {
		t.Fatalf("server.New adult: %v", err)
	}
	rawLic, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "drivers_license"})
	qResp := v450CallRPC(ctx, srvQ, "sim.queue_action", map[string]any{"type": sim.CmdBuyItem, "payload": rawLic})
	if qResp.Error != nil {
		t.Fatalf("sim.queue_action drivers_license failed: %+v", qResp.Error)
	}
	qMap, _ := qResp.Result.(map[string]any)
	planDTO, _ := qMap["planned_action"].(wire.PlannedActionDTO)

	// Close underlying SQLite archive to force RecordTurn / SaveKeyframeSync / MarkPanelsSeen errors.
	_ = srvQ.archive.Close()
	if resp := v450CallRPC(ctx, srvQ, "timeline.save", nil); resp.Error == nil || resp.Error.Code != wire.CodePersistenceFailed {
		t.Fatalf("timeline.save on closed archive got %+v", resp.Error)
	}
	if resp := v450CallRPC(ctx, srvQ, "ui.mark_panels_seen", map[string]any{"panels": []string{"career"}}); resp.Error == nil || resp.Error.Code != wire.CodePersistenceFailed {
		t.Fatalf("ui.mark_panels_seen on closed archive got %+v", resp.Error)
	}
	rawHouse, _ := sim.MarshalPayload(sim.ChangeHousingPayload{Mode: "rent", Tier: "apartment_1br"})
	if resp := v450CallRPC(ctx, srvQ, "sim.queue_action", map[string]any{"type": sim.CmdChangeHousing, "payload": rawHouse}); resp.Error == nil || resp.Error.Code != wire.CodePersistenceFailed {
		t.Fatalf("sim.queue_action on closed archive got %+v", resp.Error)
	}
	if planDTO.ID != "" {
		if resp := v450CallRPC(ctx, srvQ, "sim.cancel_queued_action", map[string]any{"id": planDTO.ID}); resp.Error == nil || resp.Error.Code != wire.CodePersistenceFailed {
			t.Fatalf("sim.cancel_queued_action on closed archive got %+v", resp.Error)
		}
	}
	if resp := v450CallRPC(ctx, srvQ, "sim.step_until_boundary", map[string]any{"max_ticks": 1}); resp.Error == nil || resp.Error.Code != wire.CodePersistenceFailed {
		t.Fatalf("sim.step_until_boundary on closed archive got %+v", resp.Error)
	}
	_ = srvQ.Close()
	_ = srv.Close()

	// 3. Stateless chronicle before_seq & actor_only filters.
	srvChron, err := New(ctx, Config{DataDir: "", Seed: 20264521, Cadence: kernel.CadenceMonthly})
	if err != nil {
		t.Fatalf("New chron: %v", err)
	}
	defer func() { _ = srvChron.Close() }()
	srvChron.engine.State.Chronicle = append(srvChron.engine.State.Chronicle, kernel.ChronicleEntry{
		Seq:     999999,
		Tick:    1,
		ActorID: 999999,
		Text:    kernel.NewTextRef("modern.chron.birth", nil),
	})
	if resp := v450CallRPC(ctx, srvChron, "query.chronicle", map[string]any{"scope": "all", "before_seq": 10, "actor_only": true}); resp.Error != nil {
		t.Fatalf("stateless chronicle filter failed: %+v", resp.Error)
	}

	// 4. Packs validate with valid configured PackDirs.
	packRoot := t.TempDir()
	srvPack, err := New(ctx, Config{
		DataDir:    "",
		Seed:       20264522,
		Cadence:    kernel.CadenceMonthly,
		PackConfig: sim.PackLoadConfig{PackDirs: []string{packRoot}},
	})
	if err != nil {
		t.Fatalf("New packRoot: %v", err)
	}
	defer func() { _ = srvPack.Close() }()
	if resp := v450CallRPC(ctx, srvPack, "packs.validate", map[string]any{"pack_dirs": []string{packRoot}}); resp.Error != nil {
		t.Fatalf("packs.validate valid pack_dirs failed: %+v", resp.Error)
	}

	// 5. WS client cap (503), TLS Origin matching, default upgradeWebSocket timeouts/maxBytes, and truncated WS frames.
	srvWS, err := New(ctx, Config{DataDir: "", Seed: 20264523, Cadence: kernel.CadenceMonthly})
	if err != nil {
		t.Fatalf("New ws: %v", err)
	}
	defer func() { _ = srvWS.Close() }()

	// TLS origin match.
	reqTLS := httptest.NewRequest(http.MethodPost, "https://127.0.0.1/rpc", nil)
	reqTLS.Host = "127.0.0.1"
	reqTLS.TLS = &tls.ConnectionState{}
	reqTLS.Header.Set("Origin", "https://127.0.0.1")
	if !srvWS.isOriginAllowed(reqTLS) {
		t.Fatal("expected matching HTTPS loopback origin to be allowed")
	}

	// Saturate MaxWSClients -> next /ws returns 503.
	srvWS.idleMu.Lock()
	srvWS.activeWS = MaxWSClients
	srvWS.idleMu.Unlock()
	recCap := httptest.NewRecorder()
	srvWS.Handler().ServeHTTP(recCap, httptest.NewRequest(http.MethodGet, "/ws", nil))
	if recCap.Code != http.StatusServiceUnavailable {
		t.Fatalf("saturated /ws status = %d, want 503", recCap.Code)
	}

	// upgradeWebSocket with 0 timeouts and 0 maxBytes via real httptest server.
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := upgradeWebSocket(w, r, "", 0, 0, 0)
		if err == nil {
			_ = c.Close()
		}
	}))
	defer ts.Close()
	dialAddr := strings.TrimPrefix(ts.URL, "http://")
	conn, err := net.DialTimeout("tcp", dialAddr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial httptest ws: %v", err)
	}
	_, _ = fmt.Fprintf(conn, "GET / HTTP/1.1\r\nHost: %s\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n\r\n", dialAddr)
	_, _ = io.Copy(io.Discard, conn)
	_ = conn.Close()

	// Truncated WS frames in ReadMessage (truncated 126 len, 127 len, maskKey, payload, cumulative msg > maxBytes).
	runTrunc := func(maxBytes int64, raw []byte) error {
		s, c := net.Pipe()
		ws := &wsConn{conn: s, br: bufio.NewReader(s), maxBytes: maxBytes, readTimeout: time.Second, writeTimeout: time.Second}
		go func() {
			go func() { _, _ = io.Copy(io.Discard, c) }()
			_, _ = c.Write(raw)
			_ = c.Close()
		}()
		_, err := ws.ReadMessage()
		_ = s.Close()
		return err
	}
	if err := runTrunc(1024, []byte{0x81, 0x80 | 126, 0x01}); err == nil {
		t.Fatal("expected truncated 126 ext error")
	}
	if err := runTrunc(1024, []byte{0x81, 0x80 | 127, 0x00, 0x01}); err == nil {
		t.Fatal("expected truncated 127 ext error")
	}
	if err := runTrunc(1024, []byte{0x81, 0x82, 0x01, 0x02}); err == nil {
		t.Fatal("expected truncated maskKey error")
	}
	if err := runTrunc(1024, []byte{0x81, 0x84, 0x01, 0x02, 0x03, 0x04, 'a'}); err == nil {
		t.Fatal("expected truncated payload error")
	}
	if err := runTrunc(4, v450BuildMaskedFrame(true, 0, wsOpText, []byte("12345"))); !errors.Is(err, ErrWSFrameTooLarge) {
		t.Fatalf("oversized single frame got %v, want ErrWSFrameTooLarge", err)
	}
}
