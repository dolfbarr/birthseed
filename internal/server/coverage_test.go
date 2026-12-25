package server_test

import (
	"bufio"
	"bytes"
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
	"birthseed/internal/sim/wire"
)

func TestV200ServerEdgeCasesWSFramesAndServeHTTP(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir:   t.TempDir(),
		Seed:      20262003,
		Cadence:   kernel.CadenceMonthly,
		AuthToken: "edge-tok",
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// 1. HandleRawJSON parse error, bad version, missing method, unknown method.
	for _, raw := range []string{
		`{not-json`,
		`{"jsonrpc":"1.0","id":1,"method":"session.hello"}`,
		`{"jsonrpc":"2.0","id":2,"method":""}`,
		`{"jsonrpc":"2.0","id":3,"method":"does.not.exist"}`,
		`{"jsonrpc":"2.0","id":4,"method":"query.does_not_exist"}`,
	} {
		out := srv.HandleRawJSON(ctx, []byte(raw))
		if !strings.Contains(string(out), `"error"`) {
			t.Fatalf("expected error response for %s, got %s", raw, string(out))
		}
	}

	// 2. Invalid params & conflict paths across RPC methods.
	if r := rpcCall(t, srv, "session.set_prefs", json.RawMessage(`123`)); r.Error == nil {
		t.Fatalf("expected invalid params on session.set_prefs")
	}
	if r := rpcCall(t, srv, "sim.preview", map[string]any{}); r.Error == nil {
		t.Fatalf("expected invalid params on empty sim.preview")
	}
	if r := rpcCall(t, srv, "sim.apply", wire.CommandEnvelopeDTO{TimelineID: "wrong-tl", Type: "set_focus"}); r.Error == nil || r.Error.Code != wire.CodeConflict {
		t.Fatalf("expected CodeConflict on wrong timeline_id, got %+v", r.Error)
	}
	if r := rpcCall(t, srv, "sim.advance", wire.AdvanceRequestDTO{TimelineID: "wrong-tl"}); r.Error == nil || r.Error.Code != wire.CodeConflict {
		t.Fatalf("expected CodeConflict on advance wrong timeline_id, got %+v", r.Error)
	}
	badSeq := uint64(777)
	if r := rpcCall(t, srv, "sim.advance", wire.AdvanceRequestDTO{ExpectedSeq: &badSeq, Ticks: 1}); r.Error == nil || r.Error.Code != wire.CodeSeqMismatch {
		t.Fatalf("expected CodeSeqMismatch on advance, got %+v", r.Error)
	}
	if r := rpcCall(t, srv, "sim.advance", wire.AdvanceRequestDTO{Cadence: "invalid_cad"}); r.Error == nil || r.Error.Code != wire.CodeInvalidInput {
		t.Fatalf("expected CodeInvalidInput on bad cadence, got %+v", r.Error)
	}
	// Advance with cadence string + idempotency key deduplication.
	adv1 := rpcCall(t, srv, "sim.advance", wire.AdvanceRequestDTO{IdempotencyKey: "adv-idem-1", Cadence: "1m"})
	if adv1.Error != nil {
		t.Fatalf("advance 1m failed: %+v", adv1.Error)
	}
	advDup := rpcCall(t, srv, "sim.advance", wire.AdvanceRequestDTO{IdempotencyKey: "adv-idem-1", Cadence: "1m"})
	if advDup.Error != nil {
		t.Fatalf("advance duplicate failed: %+v", advDup.Error)
	}

	// Timeline load, diff missing params, chronicle pagination with actor_only & before_seq.
	if r := rpcCall(t, srv, "timeline.load", map[string]any{"timeline_id": "main"}); r.Error != nil {
		t.Fatalf("timeline.load(main) failed: %+v", r.Error)
	}
	if r := rpcCall(t, srv, "timeline.load", map[string]any{"timeline_id": "missing-tl"}); r.Error == nil {
		t.Fatalf("expected timeline.load missing error")
	}
	if r := rpcCall(t, srv, "timeline.diff", map[string]any{"branch_a_id": "main"}); r.Error == nil {
		t.Fatalf("expected timeline.diff invalid params")
	}
	if r := rpcCall(t, srv, "query.chronicle", map[string]any{"limit": 2, "actor_only": true, "before_seq": 999999}); r.Error != nil {
		t.Fatalf("query.chronicle paginated failed: %+v", r.Error)
	}
	if r := rpcCall(t, srv, "export.biography", wire.ExportBiographyRequestDTO{Lang: "en", Format: "md"}); r.Error != nil {
		t.Fatalf("export.biography md failed: %+v", r.Error)
	}

	// 3. HTTP OPTIONS CORS, GET 405, WS bad upgrade headers, WS ping/pong/close/126-len frames.
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	optReq, _ := http.NewRequest(http.MethodOptions, ts.URL+"/rpc", nil)
	optReq.Header.Set("Origin", ts.URL)
	rOpt, err := http.DefaultClient.Do(optReq)
	if err != nil || rOpt.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204 on OPTIONS /rpc, got err=%v status=%v", err, rOpt.StatusCode)
	}
	_ = rOpt.Body.Close()

	// Cross-port loopback Origin must be rejected to prevent cross-port CSRF (AUD-15).
	crossPortReq, _ := http.NewRequest(http.MethodOptions, ts.URL+"/rpc", nil)
	crossPortReq.Header.Set("Origin", "http://localhost:3000")
	rCross, err := http.DefaultClient.Do(crossPortReq)
	if err != nil || rCross.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 on cross-port loopback Origin, got err=%v status=%v", err, rCross.StatusCode)
	}
	_ = rCross.Body.Close()

	getReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/rpc", nil)
	rGet, err := http.DefaultClient.Do(getReq)
	if err != nil || rGet.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 on GET /rpc, got err=%v status=%v", err, rGet.StatusCode)
	}
	_ = rGet.Body.Close()

	// Bad WS upgrade without headers.
	wsBadReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/ws", nil)
	wsBadReq.Header.Set("Authorization", "Bearer edge-tok")
	rWSBad, err := http.DefaultClient.Do(wsBadReq)
	if err != nil || rWSBad.StatusCode != http.StatusUpgradeRequired {
		t.Fatalf("expected 426 on plain GET /ws, got err=%v status=%v", err, rWSBad.StatusCode)
	}
	_ = rWSBad.Body.Close()

	// Full WS session testing Ping -> Pong, >125-byte frame, and Close frame.
	wsAddr := strings.TrimPrefix(ts.URL, "http://")
	conn, err := net.DialTimeout("tcp", wsAddr, 3*time.Second)
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	defer func() { _ = conn.Close() }()
	var kb [16]byte
	_, _ = rand.Read(kb[:])
	hs := "GET /ws HTTP/1.1\r\nHost: " + wsAddr + "\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: " +
		base64.StdEncoding.EncodeToString(kb[:]) + "\r\nAuthorization: Bearer edge-tok\r\n\r\n"
	_, _ = conn.Write([]byte(hs))
	br := bufio.NewReader(conn)
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			t.Fatalf("read ws handshake: %v", err)
		}
		if line == "\r\n" {
			break
		}
	}
	// Send masked Ping (opcode 0x9) and verify Pong (opcode 0xA).
	writeMaskedFrame(t, conn, 0x9, []byte("ping!"))
	op, pongBody := readServerFrame(t, br)
	if op != 0xA || string(pongBody) != "ping!" {
		t.Fatalf("expected Pong 'ping!', got op=%x body=%q", op, string(pongBody))
	}
	// Send >125-byte masked text frame (exercises 126 extended payload length on both read & write!).
	bigReq := `{"jsonrpc":"2.0","id":99,"method":"query.workstation_bundle","params":{"lang":"en","pad":"` + strings.Repeat("x", 160) + `"}}`
	writeMaskedFrame(t, conn, 0x1, []byte(bigReq))
	op, respBody := readServerFrame(t, br)
	if op != 0x1 || !strings.Contains(string(respBody), `"overview"`) {
		t.Fatalf("expected workstation_bundle frame, got op=%x len=%d", op, len(respBody))
	}
	// Send masked Close (opcode 0x8).
	var closePayload [2]byte
	binary.BigEndian.PutUint16(closePayload[:], 1000)
	writeMaskedFrame(t, conn, 0x8, closePayload[:])

	// 4. ServeHTTP lifecycle with graceful cancel on ephemeral port.
	srvCtx, cancel := context.WithCancel(ctx)
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ServeHTTP(srvCtx, "127.0.0.1:0")
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	if err := <-errCh; err != nil {
		t.Fatalf("ServeHTTP graceful shutdown returned error: %v", err)
	}

	// 5. In-memory server (no DataDir) smoke test.
	memSrv, err := server.New(ctx, server.Config{Seed: 999, Cadence: kernel.CadenceMonthly})
	if err != nil {
		t.Fatalf("in-memory server.New: %v", err)
	}
	if r := rpcCall(t, memSrv, "timeline.list", nil); r.Error != nil {
		t.Fatalf("in-memory timeline.list: %+v", r.Error)
	}
	if r := rpcCall(t, memSrv, "query.chronicle", map[string]any{"limit": 5, "actor_only": true}); r.Error != nil {
		t.Fatalf("in-memory query.chronicle: %+v", r.Error)
	}
	if r := rpcCall(t, memSrv, "timeline.fork", wire.TimelineForkRequestDTO{}); r.Error == nil {
		t.Fatalf("expected error on in-memory timeline.fork without archive")
	}
	if err := memSrv.Close(); err != nil {
		t.Fatalf("in-memory Close: %v", err)
	}
}

func writeMaskedFrame(t *testing.T, w io.Writer, opcode byte, payload []byte) {
	t.Helper()
	mask := [4]byte{0xAA, 0xBB, 0xCC, 0xDD}
	hdr := []byte{0x80 | opcode}
	if len(payload) < 126 {
		hdr = append(hdr, 0x80|byte(len(payload)))
	} else {
		hdr = append(hdr, 0x80|126, byte(len(payload)>>8), byte(len(payload)))
	}
	hdr = append(hdr, mask[:]...)
	masked := make([]byte, len(payload))
	for i := range payload {
		masked[i] = payload[i] ^ mask[i%4]
	}
	if _, err := w.Write(append(hdr, masked...)); err != nil {
		t.Fatalf("write masked frame: %v", err)
	}
}

func readServerFrame(t *testing.T, r *bufio.Reader) (byte, []byte) {
	t.Helper()
	var h [2]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		t.Fatalf("read frame header: %v", err)
	}
	op := h[0] & 0x0F
	n := int64(h[1] & 0x7F)
	switch n {
	case 126:
		var ext [2]byte
		_, _ = io.ReadFull(r, ext[:])
		n = int64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		_, _ = io.ReadFull(r, ext[:])
		n = int64(binary.BigEndian.Uint64(ext[:]))
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		t.Fatalf("read frame body: %v", err)
	}
	return op, buf
}

var _ = bytes.NewReader

func TestV200ServerCoverageWSBroadcastAndErrorBranches(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir:   t.TempDir(),
		Seed:      20262004,
		Cadence:   kernel.CadenceMonthly,
		AuthToken: "cov-tok",
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// 1. timeline.create invalid seed, cadence, and launch cash.
	if r := rpcCall(t, srv, "timeline.create", wire.TimelineCreateRequestDTO{Seed: "not-uint"}); r.Error == nil {
		t.Fatalf("expected invalid seed error")
	}
	if r := rpcCall(t, srv, "timeline.create", wire.TimelineCreateRequestDTO{Cadence: "bad-cad"}); r.Error == nil {
		t.Fatalf("expected invalid cadence error")
	}
	if r := rpcCall(t, srv, "timeline.create", wire.TimelineCreateRequestDTO{Launch: wire.LaunchOptionsDTO{StartingCashMinor: "bad-int"}}); r.Error == nil {
		t.Fatalf("expected invalid cash error")
	}
	if r := rpcCall(t, srv, "timeline.create", wire.TimelineCreateRequestDTO{}); r.Error != nil {
		t.Fatalf("default timeline.create failed: %+v", r.Error)
	}

	// 2. Apply blocked/unknown command error paths + loadTimeline replay across commands.
	if r := rpcCall(t, srv, "sim.apply", wire.CommandEnvelopeDTO{Type: "unknown_cmd_xyz"}); r.Error == nil {
		t.Fatalf("expected error on unknown command")
	}
	if r := rpcCall(t, srv, "sim.apply", wire.CommandEnvelopeDTO{Type: "set_focus", Payload: json.RawMessage(`{"focus":"upskill"}`)}); r.Error != nil {
		t.Fatalf("set_focus upskill failed: %+v", r.Error)
	}
	if r := rpcCall(t, srv, "sim.advance", wire.AdvanceRequestDTO{Ticks: 1}); r.Error != nil {
		t.Fatalf("advance 1 failed: %+v", r.Error)
	}
	if r := rpcCall(t, srv, "timeline.load", map[string]any{"timeline_id": "main"}); r.Error != nil {
		t.Fatalf("timeline.load(main) failed: %+v", r.Error)
	}

	// 3. Stdio broadcast push notification during sim.advance.
	inBuf := strings.NewReader("{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"sim.advance\",\"params\":{\"ticks\":1}}\n")
	var outBuf bytes.Buffer
	if err := srv.ServeStdio(ctx, inBuf, &outBuf); err != nil {
		t.Fatalf("ServeStdio advance: %v", err)
	}

	// 4. WebSocket handshake error paths + unmasked frame + unsupported opcode + Pong + live push.
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// Wrong version -> 426.
	badVer, _ := http.NewRequest(http.MethodGet, ts.URL+"/ws", nil)
	badVer.Header.Set("Authorization", "Bearer cov-tok")
	badVer.Header.Set("Connection", "Upgrade")
	badVer.Header.Set("Upgrade", "websocket")
	badVer.Header.Set("Sec-WebSocket-Version", "12")
	rBV, err := http.DefaultClient.Do(badVer)
	if err != nil || rBV.StatusCode != http.StatusUpgradeRequired {
		t.Fatalf("expected 426 for bad ws version, got err=%v status=%v", err, rBV.StatusCode)
	}
	_ = rBV.Body.Close()

	// Missing Sec-WebSocket-Key -> 400.
	noKey, _ := http.NewRequest(http.MethodGet, ts.URL+"/ws", nil)
	noKey.Header.Set("Authorization", "Bearer cov-tok")
	noKey.Header.Set("Connection", "Upgrade")
	noKey.Header.Set("Upgrade", "websocket")
	noKey.Header.Set("Sec-WebSocket-Version", "13")
	rNK, err := http.DefaultClient.Do(noKey)
	if err != nil || rNK.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing ws key, got err=%v status=%v", err, rNK.StatusCode)
	}
	_ = rNK.Body.Close()

	// Forbidden origin on /ws -> 403; unauth on /ws -> 401.
	badOrig, _ := http.NewRequest(http.MethodGet, ts.URL+"/ws", nil)
	badOrig.Header.Set("Origin", "https://attacker.example")
	rBO, err := http.DefaultClient.Do(badOrig)
	if err != nil || rBO.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 on bad ws origin")
	}
	_ = rBO.Body.Close()

	noAuthWS, _ := http.NewRequest(http.MethodGet, ts.URL+"/ws", nil)
	rNA, err := http.DefaultClient.Do(noAuthWS)
	if err != nil || rNA.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unauth ws")
	}
	_ = rNA.Body.Close()

	// Open WS, send Pong (ignored), then trigger sim.advance to receive both push & response, then send unmasked frame (closed with 1002).
	wsAddr := strings.TrimPrefix(ts.URL, "http://")
	dialWS := func() (net.Conn, *bufio.Reader) {
		c, dErr := net.DialTimeout("tcp", wsAddr, 3*time.Second)
		if dErr != nil {
			t.Fatalf("dial ws: %v", dErr)
		}
		var kb [16]byte
		_, _ = rand.Read(kb[:])
		hs := "GET /ws HTTP/1.1\r\nHost: " + wsAddr + "\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: " +
			base64.StdEncoding.EncodeToString(kb[:]) + "\r\nAuthorization: Bearer cov-tok\r\n\r\n"
		_, _ = c.Write([]byte(hs))
		br := bufio.NewReader(c)
		for {
			ln, rErr := br.ReadString('\n')
			if rErr != nil {
				t.Fatalf("read ws hs: %v", rErr)
			}
			if ln == "\r\n" {
				break
			}
		}
		return c, br
	}

	c1, br1 := dialWS()
	defer func() { _ = c1.Close() }()
	writeMaskedFrame(t, c1, 0xA, []byte("pong"))
	writeMaskedFrame(t, c1, 0x1, []byte(`{"jsonrpc":"2.0","id":77,"method":"sim.advance","params":{"ticks":1}}`))
	_, _ = readServerFrame(t, br1)
	_, _ = readServerFrame(t, br1)
	// Send unmasked frame -> server closes with 1002.
	_, _ = c1.Write([]byte{0x81, 0x02, 'h', 'i'})
	opClose, _ := readServerFrame(t, br1)
	if opClose != 0x8 {
		t.Fatalf("expected close frame on unmasked client message, got op=%x", opClose)
	}

	// Unsupported opcode -> server closes with 1002.
	c2, br2 := dialWS()
	defer func() { _ = c2.Close() }()
	writeMaskedFrame(t, c2, 0x5, []byte("bad"))
	opClose2, _ := readServerFrame(t, br2)
	if opClose2 != 0x8 {
		t.Fatalf("expected close frame on unsupported opcode, got op=%x", opClose2)
	}

	// ValidateBindConfig bad syntax.
	if err := server.ValidateBindConfig(server.Config{ListenAddr: "not-a-host-port"}); err == nil {
		t.Fatalf("expected ValidateBindConfig error on malformed host:port")
	}
}
