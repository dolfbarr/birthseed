package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestBoundaryPausedReasonPrefsJSONAndOriginBounds(t *testing.T) {
	t.Parallel()

	// 1. formatBoundaryPausedReason EN & RU branches.
	for _, lang := range []string{"en", "ru"} {
		for _, raw := range []string{"milestone_age_18", "vital_guardrail", "death", "cap_reached", "interrupt", "custom_reason"} {
			got := formatBoundaryPausedReason(lang, raw, 12)
			if strings.TrimSpace(got) == "" {
				t.Errorf("empty formatBoundaryPausedReason(%q, %q)", lang, raw)
			}
		}
	}

	// 2. loadPrefsJSON & savePrefsJSON round-trip and error branches.
	dir := t.TempDir()
	if _, ok, err := loadPrefsJSON(dir); err != nil || ok {
		t.Fatalf("missing prefs should return ok=false err=nil, got ok=%v err=%v", ok, err)
	}
	wantPrefs := wire.SessionPrefsDTO{Lang: "ru", Theme: "obsidian", FontScale: 115}
	if err := savePrefsJSON(dir, wantPrefs); err != nil {
		t.Fatalf("savePrefsJSON: %v", err)
	}
	gotPrefs, ok, err := loadPrefsJSON(dir)
	if err != nil || !ok || gotPrefs.Lang != "ru" || gotPrefs.Theme != "obsidian" || gotPrefs.FontScale != 115 {
		t.Fatalf("loadPrefsJSON roundtrip mismatch: %+v ok=%v err=%v", gotPrefs, ok, err)
	}
	// Corrupt JSON returns error.
	if err := os.WriteFile(filepath.Join(dir, "prefs.json"), []byte("{invalid"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := loadPrefsJSON(dir); err == nil {
		t.Fatal("expected error for corrupt prefs.json")
	}
	// Oversized file returns error.
	big := make([]byte, maxPrefsFileBytes+16)
	for i := range big {
		big[i] = ' '
	}
	if err := os.WriteFile(filepath.Join(dir, "prefs.json"), big, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := loadPrefsJSON(dir); err == nil {
		t.Fatal("expected error for oversized prefs.json")
	}

	// 3. Server RPCs: ui.mark_panels_seen, meta.licenses, replay.verify bounds, isOriginAllowed.
	ctx := context.Background()
	srv, err := New(ctx, Config{
		DataDir:        t.TempDir(),
		Seed:           20263014,
		Cadence:        kernel.CadenceMonthly,
		AllowedOrigins: []string{"https://custom.local"},
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// isOriginAllowed edge cases.
	mkReq := func(origin, host string) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/rpc", nil)
		r.Host = host
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		return r
	}
	if !srv.isOriginAllowed(mkReq("", "127.0.0.1:7777")) {
		t.Error("empty origin should be allowed")
	}
	if !srv.isOriginAllowed(mkReq("https://custom.local", "127.0.0.1:7777")) {
		t.Error("explicit AllowedOrigins match should be allowed")
	}
	if !srv.isOriginAllowed(mkReq("http://127.0.0.1:7777", "127.0.0.1:7777")) {
		t.Error("same loopback origin+port should be allowed")
	}
	if srv.isOriginAllowed(mkReq("https://evil.example", "127.0.0.1:7777")) {
		t.Error("non-loopback origin must be rejected")
	}
	if srv.isOriginAllowed(mkReq("ftp://127.0.0.1:7777", "127.0.0.1:7777")) {
		t.Error("non-http scheme must be rejected")
	}
	if srv.isOriginAllowed(mkReq("http://127.0.0.1:7777", "")) {
		t.Error("empty Host must be rejected")
	}
	if srv.isOriginAllowed(mkReq("http://user@127.0.0.1:7777", "127.0.0.1:7777")) {
		t.Error("userinfo in origin must be rejected")
	}

	// meta.licenses default text.
	licResp := srv.HandleRawJSON(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"meta.licenses"}`))
	if !strings.Contains(string(licResp), "sim_version") {
		t.Fatalf("meta.licenses failed: %s", licResp)
	}

	// ui.mark_panels_seen records seen panels cleanly.
	seenResp := srv.HandleRawJSON(ctx, []byte(`{"jsonrpc":"2.0","id":2,"method":"ui.mark_panels_seen","params":{"panel_keys":["markets","politics"]}}`))
	if strings.Contains(string(seenResp), `"error"`) {
		t.Fatalf("ui.mark_panels_seen failed: %s", seenResp)
	}

	// replay.verify DoS bounds (excess commands and excess ticks).
	manyCmds := make([]sim.ReplayCommandRecord, MaxReplayVerifyCommands+1)
	badCmdParams, _ := json.Marshal(map[string]any{"bundle": sim.ReplayBundle{FormatVersion: 1, Commands: manyCmds}})
	resTooMany := srv.HandleRawJSON(ctx, mustRPC(3, "replay.verify", badCmdParams))
	if !strings.Contains(string(resTooMany), "exceeds maximum") {
		t.Fatalf("expected command bound error, got %s", resTooMany)
	}

	hugeTicksParams, _ := json.Marshal(sim.ReplayBundle{
		FormatVersion: 1,
		Commands: []sim.ReplayCommandRecord{
			{TicksAdvance: MaxReplayVerifyTicks + 10},
		},
	})
	resTooTicks := srv.HandleRawJSON(ctx, mustRPC(4, "replay.verify", hugeTicksParams))
	if !strings.Contains(string(resTooTicks), "exceed maximum") {
		t.Fatalf("expected ticks bound error, got %s", resTooTicks)
	}

	// WS client cap enforcement.
	for i := 0; i < MaxWSClients; i++ {
		if !srv.tryAcquireWSClient() {
			t.Fatalf("expected acquire %d to succeed", i)
		}
	}
	if srv.tryAcquireWSClient() {
		t.Fatal("expected acquire past MaxWSClients to fail")
	}
	for i := 0; i < MaxWSClients; i++ {
		srv.trackWSDisconnect()
	}
}

func mustRPC(id int, method string, params json.RawMessage) []byte {
	b, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
		"params":  params,
	})
	return b
}
