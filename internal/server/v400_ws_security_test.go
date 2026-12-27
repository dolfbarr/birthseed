package server_test

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func dialTestWS(t *testing.T, tsURL, method string) (net.Conn, *bufio.Reader, string) {
	t.Helper()
	wsAddr := strings.TrimPrefix(tsURL, "http://")
	conn, err := net.DialTimeout("tcp", wsAddr, 3*time.Second)
	if err != nil {
		t.Fatalf("dial ws %s: %v", wsAddr, err)
	}
	var keyBytes [16]byte
	_, _ = rand.Read(keyBytes[:])
	wsKey := base64.StdEncoding.EncodeToString(keyBytes[:])
	hs := method + " /ws HTTP/1.1\r\n" +
		"Host: " + wsAddr + "\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Version: 13\r\n" +
		"Sec-WebSocket-Key: " + wsKey + "\r\n" +
		"Origin: " + tsURL + "\r\n\r\n"
	if _, err := conn.Write([]byte(hs)); err != nil {
		_ = conn.Close()
		t.Fatalf("write ws handshake: %v", err)
	}
	br := bufio.NewReader(conn)
	statusLine, err := br.ReadString('\n')
	if err != nil {
		_ = conn.Close()
		t.Fatalf("read ws status line: %v", err)
	}
	for {
		line, rErr := br.ReadString('\n')
		if rErr != nil || line == "\r\n" {
			break
		}
	}
	return conn, br, statusLine
}

func writeMaskedWSFrame(t *testing.T, conn net.Conn, firstByte byte, payload []byte) {
	t.Helper()
	mask := [4]byte{0x37, 0xfa, 0x21, 0x3d}
	var hdr []byte
	hdr = append(hdr, firstByte)
	n := len(payload)
	switch {
	case n < 126:
		hdr = append(hdr, 0x80|byte(n))
	case n <= 65535:
		var ext [2]byte
		binary.BigEndian.PutUint16(ext[:], uint16(n))
		hdr = append(hdr, 0x80|126, ext[0], ext[1])
	default:
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], uint64(n))
		hdr = append(hdr, 0x80|127, ext[0], ext[1], ext[2], ext[3], ext[4], ext[5], ext[6], ext[7])
	}
	hdr = append(hdr, mask[:]...)
	masked := make([]byte, n)
	for i := range payload {
		masked[i] = payload[i] ^ mask[i&3]
	}
	if _, err := conn.Write(append(hdr, masked...)); err != nil {
		t.Fatalf("write ws frame: %v", err)
	}
}

func readServerWSFrame(t *testing.T, conn net.Conn, br *bufio.Reader) (byte, []byte) {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var h [2]byte
	if _, err := io.ReadFull(br, h[:]); err != nil {
		t.Fatalf("read server ws header: %v", err)
	}
	opcode := h[0] & 0x0F
	n := uint64(h[1] & 0x7F)
	switch n {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(br, ext[:]); err != nil {
			t.Fatalf("read server ws ext16: %v", err)
		}
		n = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(br, ext[:]); err != nil {
			t.Fatalf("read server ws ext64: %v", err)
		}
		n = binary.BigEndian.Uint64(ext[:])
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(br, buf); err != nil {
		t.Fatalf("read server ws payload: %v", err)
	}
	return opcode, buf
}

func assertServerCloseCode(t *testing.T, conn net.Conn, br *bufio.Reader, wantCode uint16) {
	t.Helper()
	op, payload := readServerWSFrame(t, conn, br)
	if op != 0x8 {
		t.Fatalf("expected WS close opcode 0x8, got 0x%x", op)
	}
	if len(payload) < 2 {
		t.Fatalf("close frame too short: %d", len(payload))
	}
	gotCode := binary.BigEndian.Uint16(payload[:2])
	if gotCode != wantCode {
		t.Fatalf("expected WS close code %d, got %d (reason=%q)", wantCode, gotCode, string(payload[2:]))
	}
}

func TestV400WSRFC6455UpgradeMethodRSVAndFragmentation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		Seed:    20264001,
		Cadence: kernel.CadenceMonthly,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. POST /ws MUST be rejected with 405 Method Not Allowed (RFC 6455 §4.1).
	connPost, _, statusPost := dialTestWS(t, ts.URL, http.MethodPost)
	_ = connPost.Close()
	if !strings.Contains(statusPost, "405") {
		t.Fatalf("expected 405 on POST /ws, got %q", statusPost)
	}
	if got := srv.ActiveWebSockets(); got != 0 {
		t.Fatalf("POST /ws leaked active WS count: %d", got)
	}

	// 2. Non-zero RSV1, RSV2, RSV3 bits MUST close with 1002.
	for _, rsvBit := range []byte{0x40, 0x20, 0x10} {
		conn, br, status := dialTestWS(t, ts.URL, http.MethodGet)
		if !strings.Contains(status, "101") {
			_ = conn.Close()
			t.Fatalf("expected 101, got %q", status)
		}
		writeMaskedWSFrame(t, conn, 0x80|rsvBit|0x1, []byte(`{"jsonrpc":"2.0","id":1,"method":"session.hello"}`))
		assertServerCloseCode(t, conn, br, 1002)
		_ = conn.Close()
	}

	// 3. Orphan continuation frame (opcode == 0 when not fragmented) MUST close with 1002.
	{
		conn, br, status := dialTestWS(t, ts.URL, http.MethodGet)
		if !strings.Contains(status, "101") {
			_ = conn.Close()
			t.Fatalf("expected 101, got %q", status)
		}
		writeMaskedWSFrame(t, conn, 0x80, []byte(`orphan`)) // FIN=1, opcode=0 (continuation)
		assertServerCloseCode(t, conn, br, 1002)
		_ = conn.Close()
	}

	// 4. Interleaved data frame (opcode == 1) during active fragmentation MUST close with 1002.
	{
		conn, br, status := dialTestWS(t, ts.URL, http.MethodGet)
		if !strings.Contains(status, "101") {
			_ = conn.Close()
			t.Fatalf("expected 101, got %q", status)
		}
		writeMaskedWSFrame(t, conn, 0x01, []byte(`{"jsonrpc":"2.0",`))    // FIN=0, Text
		writeMaskedWSFrame(t, conn, 0x81, []byte(`"id":1}`))              // Interleaved Text!
		assertServerCloseCode(t, conn, br, 1002)
		_ = conn.Close()
	}

	// 5. Valid fragmented text message with interleaved Ping control frame MUST succeed (RFC 6455 §5.4).
	{
		conn, br, status := dialTestWS(t, ts.URL, http.MethodGet)
		defer func() { _ = conn.Close() }()
		if !strings.Contains(status, "101") {
			t.Fatalf("expected 101, got %q", status)
		}
		writeMaskedWSFrame(t, conn, 0x01, []byte(`{"jsonrpc":"2.0","id":77,`))
		writeMaskedWSFrame(t, conn, 0x89, []byte("ping-mid")) // Control frame allowed mid-fragmentation
		opPong, pongPayload := readServerWSFrame(t, conn, br)
		if opPong != 0xA || string(pongPayload) != "ping-mid" {
			t.Fatalf("expected Pong 'ping-mid', got op=0x%x payload=%q", opPong, string(pongPayload))
		}
		writeMaskedWSFrame(t, conn, 0x80, []byte(`"method":"session.hello"}`)) // FIN=1 Continuation
		opResp, respPayload := readServerWSFrame(t, conn, br)
		if opResp != 0x1 || !strings.Contains(string(respPayload), `"id":77`) {
			t.Fatalf("expected session.hello response for id=77, got op=0x%x payload=%s", opResp, string(respPayload))
		}
	}

	// 6. Multi-chunk (> 32 KiB) payload unmasks cleanly across 16 KiB incremental read chunks.
	{
		conn, br, status := dialTestWS(t, ts.URL, http.MethodGet)
		defer func() { _ = conn.Close() }()
		if !strings.Contains(status, "101") {
			t.Fatalf("expected 101, got %q", status)
		}
		// Pad JSON with > 40 KiB of whitespace so it spans 3+ incremental 16 KiB chunks.
		bigReq := `{"jsonrpc":"2.0","id":88,"method":"session.hello"` + strings.Repeat(" ", 40_000) + `}`
		writeMaskedWSFrame(t, conn, 0x81, []byte(bigReq))
		opResp, respPayload := readServerWSFrame(t, conn, br)
		if opResp != 0x1 || !strings.Contains(string(respPayload), `"id":88`) {
			t.Fatalf("expected valid response for 40KB chunked WS frame, got op=0x%x payload=%s", opResp, string(respPayload))
		}
	}
}

func TestV400WSDeadlinesPingLivenessAndBoundedHeaderStall(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		Seed:    20264002,
		Cadence: kernel.CadenceMonthly,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// Fast timeouts so tests run in < 500ms.
	srv.SetWSTimeouts(180*time.Millisecond, 150*time.Millisecond, 60*time.Millisecond)

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. Silent stalled client claiming 3 MiB payload in a 14-byte header is evicted on read deadline
	// without leaking the WS slot or hanging.
	{
		conn, _, status := dialTestWS(t, ts.URL, http.MethodGet)
		if !strings.Contains(status, "101") {
			_ = conn.Close()
			t.Fatalf("expected 101, got %q", status)
		}
		var hdr [14]byte
		hdr[0] = 0x81
		hdr[1] = 0x80 | 127
		binary.BigEndian.PutUint64(hdr[2:10], 3<<20) // Claim 3 MiB, send 0 payload bytes
		hdr[10], hdr[11], hdr[12], hdr[13] = 1, 2, 3, 4
		_, _ = conn.Write(hdr[:])

		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) && srv.ActiveWebSockets() > 0 {
			time.Sleep(20 * time.Millisecond)
		}
		_ = conn.Close()
		if srv.ActiveWebSockets() != 0 {
			t.Fatalf("stalled 14-byte header WS client was not evicted by read deadline; active=%d", srv.ActiveWebSockets())
		}
	}

	// 2. Healthy idle client responding Pong to server Ping stays alive past readTimeout.
	{
		conn, br, status := dialTestWS(t, ts.URL, http.MethodGet)
		defer func() { _ = conn.Close() }()
		if !strings.Contains(status, "101") {
			t.Fatalf("expected 101, got %q", status)
		}
		pongsSent := 0
		end := time.Now().Add(280 * time.Millisecond) // > 180ms readTimeout
		for time.Now().Before(end) {
			op, payload := readServerWSFrame(t, conn, br)
			if op == 0x9 { // Server Ping
				writeMaskedWSFrame(t, conn, 0x8A, payload) // Client Pong
				pongsSent++
				if pongsSent >= 3 {
					break
				}
			}
		}
		if pongsSent < 2 {
			t.Fatalf("expected periodic server pings, only received %d", pongsSent)
		}
		// Connection must still be live and answer RPC.
		writeMaskedWSFrame(t, conn, 0x81, []byte(`{"jsonrpc":"2.0","id":99,"method":"session.hello"}`))
		for {
			op, payload := readServerWSFrame(t, conn, br)
			if op == 0x9 {
				writeMaskedWSFrame(t, conn, 0x8A, payload)
				continue
			}
			if op != 0x1 || !strings.Contains(string(payload), `"id":99`) {
				t.Fatalf("expected live RPC response after ping/pong keepalive, got op=0x%x payload=%s", op, string(payload))
			}
			break
		}
	}
}

func TestV400StrictOriginMatchingAndCORS(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		Seed:           20264003,
		Cadence:        kernel.CadenceMonthly,
		AllowedOrigins: []string{"*", "https://trusted.example:8443"},
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	h := srv.Handler()
	cases := []struct {
		name       string
		host       string
		origin     string
		wantStatus int
	}{
		{"same_exact_loopback", "127.0.0.1:8080", "http://127.0.0.1:8080", http.StatusNoContent},
		{"same_exact_localhost", "localhost:8080", "http://localhost:8080", http.StatusNoContent},
		{"explicit_allowed_exact", "10.0.0.5:8080", "https://trusted.example:8443", http.StatusNoContent},
		{"remote_rejects_loopback_origin", "10.0.0.5:8080", "http://127.0.0.1:8080", http.StatusForbidden},
		{"remote_rejects_localhost_origin", "10.0.0.5:8080", "http://localhost:8080", http.StatusForbidden},
		{"cross_host_loopback_rejected", "127.0.0.1:8080", "http://localhost:8080", http.StatusForbidden},
		{"wildcard_origin_rejected", "127.0.0.1:8080", "*", http.StatusForbidden},
		{"prefix_spoof_port_rejected", "127.0.0.1:8080", "http://127.0.0.1:80800", http.StatusForbidden},
		{"prefix_spoof_host_rejected", "127.0.0.1:8080", "https://trusted.example:8443.evil.test", http.StatusForbidden},
		{"origin_with_path_rejected", "127.0.0.1:8080", "http://127.0.0.1:8080/evil", http.StatusForbidden},
		{"scheme_mismatch_rejected", "127.0.0.1:8080", "https://127.0.0.1:8080", http.StatusForbidden},
		{"userinfo_spoof_rejected", "127.0.0.1:8080", "http://127.0.0.1:8080@evil.test", http.StatusForbidden},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodOptions, "http://"+tc.host+"/rpc", nil)
			req.Host = tc.host
			req.Header.Set("Origin", tc.origin)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("Host=%q Origin=%q: got status %d, want %d", tc.host, tc.origin, rec.Code, tc.wantStatus)
			}
			acao := rec.Header().Get("Access-Control-Allow-Origin")
			if acao == "*" {
				t.Fatalf("Access-Control-Allow-Origin must never reflect *")
			}
			if tc.wantStatus == http.StatusNoContent && acao != tc.origin {
				t.Fatalf("expected Access-Control-Allow-Origin=%q, got %q", tc.origin, acao)
			}
		})
	}
}

func TestV400ChallengeRPCValidationAndEvolvedWorldSeedString(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir:     t.TempDir(),
		Seed:        20264004,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// 1. Unknown ScenarioID in challenge.decode and challenge.start returns CodeInvalidInput (NOT -32603!).
	unknownScenCode := sim.EncodeChallengeCode(sim.ChallengeSpec{
		Version:    1,
		Seed:       424242,
		ScenarioID: "totally_nonexistent_scenario_xyz",
	})
	for _, method := range []string{"challenge.decode", "challenge.start"} {
		resp := rpcCall(t, srv, method, map[string]any{"code": unknownScenCode, "lang": "ru"})
		if resp.Error == nil || resp.Error.Code != wire.CodeInvalidInput {
			t.Fatalf("%s unknown scenario: expected CodeInvalidInput (%d), got %+v", method, wire.CodeInvalidInput, resp.Error)
		}
		if !strings.Contains(resp.Error.Message, "неизвестный сценарий") {
			t.Fatalf("%s unknown scenario expected RU localized message, got %q", method, resp.Error.Message)
		}
	}

	// 2. PackHashPrefix mismatch returns CodePackHashMismatch with localized message.
	mismatchCode := sim.EncodeChallengeCode(sim.ChallengeSpec{
		Version:        1,
		Seed:           424243,
		BirthRegion:    "whole_world",
		PackHashPrefix: "deadbeef",
	})
	for _, method := range []string{"challenge.decode", "challenge.start"} {
		resp := rpcCall(t, srv, method, map[string]any{"code": mismatchCode, "lang": "en"})
		if resp.Error == nil || resp.Error.Code != wire.CodePackHashMismatch {
			t.Fatalf("%s pack hash mismatch: expected CodePackHashMismatch (%d), got %+v", method, wire.CodePackHashMismatch, resp.Error)
		}
		if !strings.Contains(resp.Error.Message, "different pack set") {
			t.Fatalf("%s pack hash mismatch expected EN localized message, got %q", method, resp.Error.Message)
		}
	}

	// 3. Oversized challenge code rejected cleanly with CodeInvalidInput.
	hugeCode := "BS25-" + strings.Repeat("A", 1024) + "-0000"
	respHuge := rpcCall(t, srv, "challenge.decode", map[string]any{"code": hugeCode, "lang": "en"})
	if respHuge.Error == nil || respHuge.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("challenge.decode huge code: expected CodeInvalidInput, got %+v", respHuge.Error)
	}
	if !strings.Contains(respHuge.Error.Message, "maximum allowed length") {
		t.Fatalf("challenge.decode huge code expected localized length error, got %q", respHuge.Error.Message)
	}

	// 4. timeline.evolved_world accepts BOTH string-encoded uint64 seed and numeric seed cleanly.
	evStr := rpcCall(t, srv, "timeline.evolved_world", map[string]any{
		"target_year": 2030,
		"seed":        "90071992547409931", // > 2^53 JS safe integer
	})
	if evStr.Error != nil {
		t.Fatalf("timeline.evolved_world(string seed) failed: %+v", evStr.Error)
	}
	if gotSeed := srv.Engine().State.Seed; gotSeed != 90071992547409931 {
		t.Fatalf("expected string seed 90071992547409931, got %d", gotSeed)
	}
	rawEv, _ := json.Marshal(evStr.Result)
	if !strings.Contains(string(rawEv), `"head_tick":48`) {
		t.Fatalf("expected target_year=2030 (48 ticks from 2026), got %s", string(rawEv)[:min(240, len(rawEv))])
	}

	evNum := rpcCall(t, srv, "timeline.evolved_world", map[string]any{
		"target_year": 2029,
		"seed":        123456789,
	})
	if evNum.Error != nil {
		t.Fatalf("timeline.evolved_world(numeric seed) failed: %+v", evNum.Error)
	}
	if gotSeed := srv.Engine().State.Seed; gotSeed != 123456789 {
		t.Fatalf("expected numeric seed 123456789, got %d", gotSeed)
	}

	evBadSeed := rpcCall(t, srv, "timeline.evolved_world", map[string]any{
		"target_year": 2029,
		"seed":        "not-a-number",
	})
	if evBadSeed.Error == nil || evBadSeed.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("expected CodeInvalidInput for bad seed string, got %+v", evBadSeed.Error)
	}
}
