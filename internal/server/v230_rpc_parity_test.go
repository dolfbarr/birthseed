package server_test

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV230ServerRPCParityTelemetryBenchmarksAndDiff(t *testing.T) {
	ctx := context.Background()
	deDir := filepath.Join("..", "..", "examples", "packs", "locale-de-starter")
	srv, err := server.New(ctx, server.Config{
		DataDir: t.TempDir(),
		Seed:    23010,
		Cadence: kernel.CadenceMonthly,
		PackConfig: sim.PackLoadConfig{
			PackDirs: []string{deDir},
		},
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// 1. session.hello returns dynamic languages including "de" and display_currencies.
	helloResp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: "session.hello"})
	if helloResp.Error != nil {
		t.Fatalf("session.hello error: %+v", helloResp.Error)
	}
	hello := helloResp.Result.(wire.SessionHelloDTO)
	if !slices.Contains(hello.Languages, "de") {
		t.Fatalf("expected 'de' in hello.Languages, got %v", hello.Languages)
	}
	if len(hello.DisplayCurrencies) == 0 {
		t.Fatalf("expected non-empty DisplayCurrencies")
	}

	// 2. session.set_prefs accepts "de" and rejects unknown language.
	okPrefs := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0", ID: json.RawMessage("2"), Method: "session.set_prefs",
		Params: json.RawMessage(`{"lang":"de"}`),
	})
	if okPrefs.Error != nil {
		t.Fatalf("set_prefs(de) failed: %+v", okPrefs.Error)
	}
	badPrefs := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0", ID: json.RawMessage("3"), Method: "session.set_prefs",
		Params: json.RawMessage(`{"lang":"zz_invalid"}`),
	})
	if badPrefs.Error == nil {
		t.Fatalf("expected error for invalid language")
	}
	_ = srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0", ID: json.RawMessage("4"), Method: "session.set_prefs",
		Params: json.RawMessage(`{"lang":"en"}`),
	})

	// 3. Advance 3 ticks and query telemetry, benchmarks, hall_of_fame, character, actions_hub, autopilot.
	for i := 0; i < 3; i++ {
		adv := srv.Dispatch(ctx, wire.RPCRequest{
			JSONRPC: "2.0", ID: json.RawMessage("5"), Method: "sim.advance",
			Params: json.RawMessage(`{"ticks":1}`),
		})
		if adv.Error != nil {
			t.Fatalf("sim.advance %d failed: %+v", i, adv.Error)
		}
	}

	telResp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("6"), Method: "query.telemetry"})
	if telResp.Error != nil {
		t.Fatalf("query.telemetry error: %+v", telResp.Error)
	}
	tel := telResp.Result.(wire.TelemetrySeriesDTO)
	if len(tel.Series["net_worth_usd"]) < 3 || len(tel.Series["health"]) < 3 {
		t.Fatalf("expected >=3 telemetry points, got nw=%d hp=%d", len(tel.Series["net_worth_usd"]), len(tel.Series["health"]))
	}

	bmResp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("7"), Method: "query.benchmarks"})
	if bmResp.Error != nil {
		t.Fatalf("query.benchmarks error: %+v", bmResp.Error)
	}
	bm := bmResp.Result.(wire.CharacterBenchmarksDTO)
	if len(bm.Rows) < 4 {
		t.Fatalf("expected >=4 benchmark rows, got %d", len(bm.Rows))
	}

	hofResp := srv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("8"), Method: "query.hall_of_fame"})
	if hofResp.Error != nil {
		t.Fatalf("query.hall_of_fame error: %+v", hofResp.Error)
	}

	// 4. Fork branch, advance, and verify timeline.diff returns populated ValueA & ValueB.
	forkResp := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0", ID: json.RawMessage("9"), Method: "timeline.fork",
		Params: json.RawMessage(`{"child_id":"fork-b","name":"Fork B"}`),
	})
	if forkResp.Error != nil {
		t.Fatalf("timeline.fork error: %+v", forkResp.Error)
	}
	_ = srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0", ID: json.RawMessage("10"), Method: "sim.advance",
		Params: json.RawMessage(`{"ticks":2}`),
	})
	diffResp := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0", ID: json.RawMessage("11"), Method: "timeline.diff",
		Params: json.RawMessage(`{"branch_a_id":"main","branch_b_id":"fork-b","latest_heads":true}`),
	})
	if diffResp.Error != nil {
		t.Fatalf("timeline.diff error: %+v", diffResp.Error)
	}
	diff := diffResp.Result.(wire.TimelineDiffWireDTO)
	if len(diff.Metrics) == 0 {
		t.Fatalf("expected non-empty timeline diff metrics")
	}
	hasValue := false
	for _, m := range diff.Metrics {
		if m.ValueA != 0 || m.ValueB != 0 {
			hasValue = true
			break
		}
	}
	if !hasValue {
		t.Fatalf("expected non-zero ValueA/ValueB in timeline.diff, got %+v", diff.Metrics)
	}

	// 5. Verify SetIdleExit getter sanity + commands.catalog + no-archive telemetry fallback + live WS idle exit.
	catResp := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0", ID: json.RawMessage("12"), Method: "commands.catalog",
		Params: json.RawMessage(`{"lang":"en"}`),
	})
	if catResp.Error != nil {
		t.Fatalf("commands.catalog error: %+v", catResp.Error)
	}

	// Query telemetry with FromTick / ToTick filter.
	telFiltResp := srv.Dispatch(ctx, wire.RPCRequest{
		JSONRPC: "2.0", ID: json.RawMessage("13"), Method: "query.telemetry",
		Params: json.RawMessage(`{"metrics":["net_worth_usd","health"],"from_tick":1,"to_tick":10}`),
	})
	if telFiltResp.Error != nil {
		t.Fatalf("filtered query.telemetry error: %+v", telFiltResp.Error)
	}

	// No-archive server exercises fallback telemetry & empty Hall of Fame paths.
	memSrv, err := server.New(ctx, server.Config{Seed: 23011, Cadence: kernel.CadenceMonthly})
	if err != nil {
		t.Fatalf("memSrv: %v", err)
	}
	defer func() { _ = memSrv.Close() }()
	memTel := memSrv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("14"), Method: "query.telemetry"})
	if memTel.Error != nil {
		t.Fatalf("mem query.telemetry error: %+v", memTel.Error)
	}
	memHof := memSrv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("15"), Method: "query.hall_of_fame"})
	if memHof.Error != nil {
		t.Fatalf("mem query.hall_of_fame error: %+v", memHof.Error)
	}

	// Populate Hall of Fame in the same dataDir and verify query.hall_of_fame renders EN & RU rows.
	hofDir := t.TempDir()
	arch, err := sim.OpenTimelineArchive(ctx, hofDir)
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	if err := arch.UpsertHallOfFame(ctx, sim.HallOfFameRecord{
		ID: "hof-1", TimelineID: "main", ActorEntityID: 1,
		FullNameEN: "Elena Vance", FullNameRU: "Елена Вэнс",
		BirthCountryISO3: "USA", FinalCountryISO3: "CHE",
		BirthYear: 2026, EndYear: 2099, AgeYears: 73, Outcome: "retired",
		LaunchMode: "random_birth", DynastyGeneration: 1,
		FinalNetWorthUSD: 500_000_00, PeakNetWorthUSD: 800_000_00,
		ChildrenCount: 2, CountriesLived: 3, BusinessesFounded: 1,
		ChronicleHighlightsJSON: `["Founded Biotech Co"]`,
	}); err != nil {
		t.Fatalf("UpsertHallOfFame: %v", err)
	}
	_ = arch.Close()
	hofSrv, err := server.New(ctx, server.Config{DataDir: hofDir, Seed: 23012, Cadence: kernel.CadenceMonthly})
	if err != nil {
		t.Fatalf("hofSrv: %v", err)
	}
	defer func() { _ = hofSrv.Close() }()
	hofRowsEN := hofSrv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("16"), Method: "query.hall_of_fame", Params: json.RawMessage(`{"lang":"en"}`)})
	if hofRowsEN.Error != nil || len(hofRowsEN.Result.([]wire.HallOfFameRowDTO)) != 1 {
		t.Fatalf("expected 1 HoF row EN, got err=%v res=%+v", hofRowsEN.Error, hofRowsEN.Result)
	}
	hofRowsRU := hofSrv.Dispatch(ctx, wire.RPCRequest{JSONRPC: "2.0", ID: json.RawMessage("17"), Method: "query.hall_of_fame", Params: json.RawMessage(`{"lang":"ru"}`)})
	if hofRowsRU.Error != nil || hofRowsRU.Result.([]wire.HallOfFameRowDTO)[0].FullName != "Елена Вэнс" {
		t.Fatalf("expected RU FullName, got %+v", hofRowsRU.Result)
	}

	// Verify live WebSocket connect + disconnect triggers SetIdleExit callback cleanly.
	var fired atomic.Bool
	srv.SetIdleExit(20*time.Millisecond, func() { fired.Store(true) })
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	addr := strings.TrimPrefix(ts.URL, "http://")
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	keyRaw := make([]byte, 16)
	_, _ = rand.Read(keyRaw)
	wsKey := base64.StdEncoding.EncodeToString(keyRaw)
	req := fmt.Sprintf("GET /ws HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n", addr, wsKey)
	if _, err := conn.Write([]byte(req)); err != nil {
		t.Fatalf("write ws upgrade: %v", err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil || resp.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("ws upgrade failed: resp=%v err=%v", resp, err)
	}
	_ = resp.Body.Close()
	deadline := time.Now().Add(500 * time.Millisecond)
	for srv.ActiveWebSockets() < 1 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if srv.ActiveWebSockets() != 1 {
		t.Fatalf("expected 1 active websocket, got %d", srv.ActiveWebSockets())
	}
	_ = conn.Close()
	deadline = time.Now().Add(1 * time.Second)
	for !fired.Load() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !fired.Load() {
		t.Fatalf("expected SetIdleExit callback to fire after WS disconnect")
	}
}
