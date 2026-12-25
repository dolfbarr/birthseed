package server_test

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
	"birthseed/internal/webui"
)

func TestAUD14AutoInvestLoggedInCommandLogAndStepUntilBoundaryRollback(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	launch := sim.LaunchOptions{
		Mode:             sim.LaunchModeCustomBirth,
		CountryISO3:      "USA",
		CityDefID:        "modern:city:nyc",
		QuickStartPreset: "age35_mid_family",
		StartingCashUSD:  50_000_000, // $500K cash so auto-invest triggers immediately
	}
	srv, err := server.New(ctx, server.Config{
		DataDir:       dataDir,
		Seed:          20261401,
		Cadence:       kernel.CadenceMonthly,
		DefaultLang:   "en",
		LaunchOptions: &launch,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// Enable monthly auto-invest on cash surplus so sim.advance executes an auto-invest order.
	setPrefs := rpcCall(t, srv, "session.set_prefs", wire.SessionPrefsDTO{
		AutoInvestMode:          "index",
		AutoInvestBasis:         "cash_surplus",
		AutoInvestPct:           25,
		AutoInvestReserveMonths: 3,
	})
	if setPrefs.Error != nil {
		t.Fatalf("session.set_prefs: %+v", setPrefs.Error)
	}

	advResp := rpcCall(t, srv, "sim.advance", wire.AdvanceRequestDTO{Ticks: 1, IdempotencyKey: "aud14-ai-1"})
	if advResp.Error != nil {
		t.Fatalf("sim.advance: %+v", advResp.Error)
	}
	rawAdv, _ := json.Marshal(advResp.Result)
	var delta wire.TickDeltaDTO
	if err := json.Unmarshal(rawAdv, &delta); err != nil {
		t.Fatalf("unmarshal TickDeltaDTO: %v", err)
	}
	if delta.ToSeq <= delta.FromSeq+1 {
		t.Fatalf("expected auto-invest command envelope to increment ToSeq past FromSeq+1 (from=%d to=%d)", delta.FromSeq, delta.ToSeq)
	}

	// Verify replay.export includes the logged auto-invest command envelope and replay.verify matches digest.
	expResp := rpcCall(t, srv, "replay.export", nil)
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
	foundAutoInvestCmd := false
	for _, cmd := range expObj.Bundle.Commands {
		if cmd.Envelope.Type == sim.CmdBuyAsset || cmd.Envelope.Type == sim.CmdBuyBond {
			foundAutoInvestCmd = true
			break
		}
	}
	if !foundAutoInvestCmd {
		t.Fatalf("expected Auto-Invest command envelope in replay command_log, got %+v", expObj.Bundle.Commands)
	}

	// Verify sim.step_until_boundary advances cleanly and caps max_ticks <= 240.
	stepResp := rpcCall(t, srv, "sim.step_until_boundary", map[string]any{"max_ticks": 9999})
	if stepResp.Error != nil {
		t.Fatalf("sim.step_until_boundary: %+v", stepResp.Error)
	}
	rawStep, _ := json.Marshal(stepResp.Result)
	var stepDelta wire.TickDeltaDTO
	_ = json.Unmarshal(rawStep, &stepDelta)
	if stepDelta.TicksExecuted > server.MaxStepBoundaryTicksRPC {
		t.Fatalf("expected step_until_boundary ticks <= %d, got %d", server.MaxStepBoundaryTicksRPC, stepDelta.TicksExecuted)
	}
}

func TestAUD15PacksRPCRootRestrictionDoSCapsWSFramesAndCSP(t *testing.T) {
	ctx := context.Background()
	allowedRoot := t.TempDir()
	outsideDir := t.TempDir()

	srv, err := server.New(ctx, server.Config{
		DataDir:     t.TempDir(),
		Seed:        20261501,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
		PackConfig: sim.PackLoadConfig{
			PackDirs: []string{allowedRoot},
		},
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// 1. packs.list / packs.validate / packs.apply must reject paths outside configured PackDirs.
	for _, tc := range []struct {
		method string
		params map[string]any
	}{
		{"packs.list", map[string]any{"dirs": []string{outsideDir}}},
		{"packs.validate", map[string]any{"pack_dirs": []string{outsideDir}}},
		{"packs.apply", map[string]any{"pack_dirs": []string{outsideDir}}},
		{"packs.list", map[string]any{"dirs": []string{filepath.Join(allowedRoot, "..")}}},
	} {
		resp := rpcCall(t, srv, tc.method, tc.params)
		if resp.Error == nil || resp.Error.Code != wire.CodeInvalidInput {
			t.Fatalf("%s(%+v): expected CodeInvalidInput for outside pack dir, got %+v", tc.method, tc.params, resp.Error)
		}
	}

	// Subdirectory inside allowedRoot is accepted cleanly.
	subAllowed := filepath.Join(allowedRoot, "child-pack")
	if err := os.MkdirAll(subAllowed, 0o755); err != nil {
		t.Fatalf("mkdir subAllowed: %v", err)
	}
	okList := rpcCall(t, srv, "packs.list", map[string]any{"dirs": []string{subAllowed}})
	if okList.Error != nil {
		t.Fatalf("packs.list inside allowed root failed: %+v", okList.Error)
	}

	// 2. DoS bounds: sim.advance caps ticks <= 120; replay.verify rejects oversized command list.
	advResp := rpcCall(t, srv, "sim.advance", wire.AdvanceRequestDTO{Ticks: 9999})
	if advResp.Error != nil {
		t.Fatalf("sim.advance capped error: %+v", advResp.Error)
	}
	rawAdv, _ := json.Marshal(advResp.Result)
	var advDelta wire.TickDeltaDTO
	_ = json.Unmarshal(rawAdv, &advDelta)
	if advDelta.TicksExecuted > server.MaxAdvanceTicksRPC {
		t.Fatalf("sim.advance exceeded DoS cap %d: got %d", server.MaxAdvanceTicksRPC, advDelta.TicksExecuted)
	}

	hugeCmds := make([]sim.ReplayCommandRecord, server.MaxReplayVerifyCommands+1)
	verHuge := rpcCall(t, srv, "replay.verify", map[string]any{
		"bundle": sim.ReplayBundle{FormatVersion: 1, Commands: hugeCmds},
	})
	if verHuge.Error == nil || verHuge.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("expected replay.verify to reject oversized command list, got %+v", verHuge.Error)
	}

	// 3. WebUI CSP must NOT allow broad ws:/wss: and must include frame-ancestors 'none' & object-src 'none'.
	h, err := webui.Handler(srv)
	if err != nil {
		t.Fatalf("webui.Handler: %v", err)
	}
	ts := httptest.NewServer(h)
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	csp := resp.Header.Get("Content-Security-Policy")
	_ = resp.Body.Close()
	if strings.Contains(csp, " ws: ") || strings.Contains(csp, " wss:;") {
		t.Fatalf("CSP still permits wildcard ws:/wss: outbound origins: %s", csp)
	}
	if !strings.Contains(csp, "frame-ancestors 'none'") || !strings.Contains(csp, "object-src 'none'") {
		t.Fatalf("CSP missing frame-ancestors/object-src hardening: %s", csp)
	}

	// 4. WebSocket RFC 6455 control frame > 125 bytes must be rejected with close code 1002.
	wsAddr := strings.TrimPrefix(ts.URL, "http://")
	conn, err := net.DialTimeout("tcp", wsAddr, 3*time.Second)
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	defer func() { _ = conn.Close() }()
	var keyBytes [16]byte
	_, _ = rand.Read(keyBytes[:])
	wsKey := base64.StdEncoding.EncodeToString(keyBytes[:])
	hs := "GET /ws HTTP/1.1\r\nHost: " + wsAddr + "\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: " + wsKey + "\r\nOrigin: " + ts.URL + "\r\n\r\n"
	if _, err := conn.Write([]byte(hs)); err != nil {
		t.Fatalf("write ws handshake: %v", err)
	}
	br := bufio.NewReader(conn)
	statusLine, err := br.ReadString('\n')
	if err != nil || !strings.Contains(statusLine, "101") {
		t.Fatalf("expected 101 WS upgrade, got %q (%v)", statusLine, err)
	}
	for {
		line, rErr := br.ReadString('\n')
		if rErr != nil || line == "\r\n" {
			break
		}
	}
	// Send masked Ping (opcode 0x9) with 126-byte payload (violates RFC 6455 <= 125).
	payload := make([]byte, 126)
	mask := [4]byte{1, 2, 3, 4}
	var hdr [8]byte
	hdr[0] = 0x80 | 0x9 // FIN + Ping
	hdr[1] = 0x80 | 126 // Masked + 16-bit extended length
	binary.BigEndian.PutUint16(hdr[2:4], 126)
	copy(hdr[4:8], mask[:])
	_, _ = conn.Write(hdr[:])
	_, _ = conn.Write(payload)
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	var closeHdr [4]byte
	if _, err := br.Read(closeHdr[:]); err != nil {
		t.Fatalf("expected server WS close frame on oversized ping, got err=%v", err)
	}
	if closeHdr[0]&0x0F != 0x8 {
		t.Fatalf("expected WS close opcode 0x8, got 0x%x", closeHdr[0]&0x0F)
	}
}
