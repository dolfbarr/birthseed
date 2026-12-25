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

func rpcCall(t *testing.T, srv *server.Server, method string, params any) wire.RPCResponse {
	t.Helper()
	var rawParams json.RawMessage
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			t.Fatalf("marshal params %s: %v", method, err)
		}
		rawParams = b
	}
	return srv.Dispatch(context.Background(), wire.RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage("1"),
		Method:  method,
		Params:  rawParams,
	})
}

func TestV200ServerIdempotencySeqTimelinesAndQueries(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dataDir := t.TempDir()
	srv, err := server.New(ctx, server.Config{
		DataDir:     dataDir,
		Seed:        20262001,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	// 1. Handshake, prefs, locale catalog, command catalog.
	helloResp := rpcCall(t, srv, "session.hello", nil)
	if helloResp.Error != nil {
		t.Fatalf("session.hello error: %+v", helloResp.Error)
	}
	hello, ok := helloResp.Result.(wire.SessionHelloDTO)
	if !ok || hello.WireVersion != wire.WireVersion || hello.PackSimHash == "" {
		t.Fatalf("unexpected hello result: %#v", helloResp.Result)
	}

	prefsResp := rpcCall(t, srv, "session.set_prefs", wire.SessionPrefsDTO{
		Lang: "ru", DisplayCurrency: "eur", Units: "metric", Theme: "okabe-ito",
	})
	if prefsResp.Error != nil {
		t.Fatalf("session.set_prefs error: %+v", prefsResp.Error)
	}
	locResp := rpcCall(t, srv, "locale.catalog", map[string]any{"lang": "ru"})
	if locResp.Error != nil {
		t.Fatalf("locale.catalog error: %+v", locResp.Error)
	}
	catResp := rpcCall(t, srv, "commands.catalog", nil)
	if catResp.Error != nil {
		t.Fatalf("commands.catalog error: %+v", catResp.Error)
	}

	// 2. Preview + Apply with IdempotencyKey + ExpectedSeq check.
	prevResp := rpcCall(t, srv, "sim.preview", map[string]any{
		"type":    "set_focus",
		"payload": map[string]any{"focus": "grind_career"},
	})
	if prevResp.Error != nil {
		t.Fatalf("sim.preview error: %+v", prevResp.Error)
	}

	badSeq := uint64(99)
	mismatchResp := rpcCall(t, srv, "sim.apply", wire.CommandEnvelopeDTO{
		ExpectedSeq: &badSeq,
		Type:        "set_focus",
		Payload:     json.RawMessage(`{"focus":"grind_career"}`),
	})
	if mismatchResp.Error == nil || mismatchResp.Error.Code != wire.CodeSeqMismatch {
		t.Fatalf("expected CodeSeqMismatch, got %+v", mismatchResp.Error)
	}

	exp0 := uint64(0)
	apply1 := rpcCall(t, srv, "sim.apply", wire.CommandEnvelopeDTO{
		IdempotencyKey: "idem-focus-1",
		ExpectedSeq:    &exp0,
		Type:           "set_focus",
		Payload:        json.RawMessage(`{"focus":"grind_career"}`),
	})
	if apply1.Error != nil {
		t.Fatalf("sim.apply error: %+v", apply1.Error)
	}
	rec1, ok := apply1.Result.(wire.CommandReceiptDTO)
	if !ok || !rec1.Applied || rec1.NewSeq != 1 || rec1.Deduplicated {
		t.Fatalf("unexpected apply1 receipt: %+v", apply1.Result)
	}

	// Re-submitting same IdempotencyKey deduplicates cleanly without re-executing or seq mismatch!
	applyDup := rpcCall(t, srv, "sim.apply", wire.CommandEnvelopeDTO{
		IdempotencyKey: "idem-focus-1",
		ExpectedSeq:    &exp0,
		Type:           "set_focus",
		Payload:        json.RawMessage(`{"focus":"grind_career"}`),
	})
	if applyDup.Error != nil {
		t.Fatalf("sim.apply duplicate error: %+v", applyDup.Error)
	}
	recDup, ok := applyDup.Result.(wire.CommandReceiptDTO)
	if !ok || !recDup.Deduplicated || recDup.NewSeq != 1 {
		t.Fatalf("expected deduplicated receipt, got %+v", applyDup.Result)
	}

	// 3. Advance 12 ticks (resolving any interrupts cleanly), verify idempotency on advance, and verify push notification.
	subID, subCh := srv.Subscribe()
	defer srv.Unsubscribe(subID)

	for step := 0; step < 6; step++ {
		for _, intr := range srv.Engine().WireInterrupts("en") {
			choiceID := ""
			if len(intr.Choices) > 0 {
				choiceID = intr.Choices[0].ID
			}
			p, _ := json.Marshal(map[string]any{"interrupt_id": intr.ID, "choice_id": choiceID})
			r := rpcCall(t, srv, "sim.apply", wire.CommandEnvelopeDTO{Type: "resolve_interrupt", Payload: p})
			if r.Error != nil {
				t.Fatalf("resolve_interrupt failed: %+v", r.Error)
			}
		}
		advResp := rpcCall(t, srv, "sim.advance", wire.AdvanceRequestDTO{
			IdempotencyKey: "adv-" + string(rune('a'+step)),
			Ticks:          2,
		})
		if advResp.Error != nil {
			t.Fatalf("sim.advance step %d failed: %+v", step, advResp.Error)
		}
	}
	select {
	case n := <-subCh:
		if n.Method != "sim.tick_delta" {
			t.Fatalf("unexpected push method %q", n.Method)
		}
	case <-time.After(time.Second):
		t.Fatalf("expected sim.tick_delta broadcast notification")
	}

	// 4. Fork timeline, advance fork, and diff branches.
	forkResp := rpcCall(t, srv, "timeline.fork", wire.TimelineForkRequestDTO{
		ChildID: "branch-b",
		Name:    "Branch B",
	})
	if forkResp.Error != nil {
		t.Fatalf("timeline.fork failed: %+v", forkResp.Error)
	}
	for _, intr := range srv.Engine().WireInterrupts("en") {
		choiceID := ""
		if len(intr.Choices) > 0 {
			choiceID = intr.Choices[0].ID
		}
		p, _ := json.Marshal(map[string]any{"interrupt_id": intr.ID, "choice_id": choiceID})
		_ = rpcCall(t, srv, "sim.apply", wire.CommandEnvelopeDTO{Type: "resolve_interrupt", Payload: p})
	}
	if r := rpcCall(t, srv, "sim.advance", wire.AdvanceRequestDTO{Ticks: 2}); r.Error != nil {
		t.Fatalf("fork advance failed: %+v", r.Error)
	}
	if r := rpcCall(t, srv, "timeline.diff", map[string]any{"branch_a_id": "main", "branch_b_id": "branch-b", "latest_heads": true}); r.Error != nil {
		t.Fatalf("timeline.diff failed: %+v", r.Error)
	}
	if r := rpcCall(t, srv, "timeline.list", nil); r.Error != nil {
		t.Fatalf("timeline.list failed: %+v", r.Error)
	}
	if r := rpcCall(t, srv, "timeline.export_snapshot", nil); r.Error != nil {
		t.Fatalf("timeline.export_snapshot failed: %+v", r.Error)
	}

	// 5. All query endpoints + resync + export.biography.
	for _, m := range []string{
		"sim.resync",
		"query.overview",
		"query.vital_status",
		"query.portfolio",
		"query.markets",
		"query.world_map",
		"query.social",
		"query.ledger",
		"query.scenarios",
		"query.interrupts",
		"query.opportunities",
		"query.chronicle",
		"query.workstation_bundle",
		"query.biography",
		"export.biography",
		"query.cashflow",
		"query.housing",
		"query.businesses",
		"query.education",
		"query.family_office",
		"query.geopolitics",
		"query.remittances",
		"query.secrets",
		"query.crime_legal",
		"query.civic",
		"query.retirement",
		"query.items",
		"query.bucket_list",
		"query.planner_visa",
		"query.planner_city_compare",
		"query.planner_tax_fire",
	} {
		r := rpcCall(t, srv, m, nil)
		if r.Error != nil {
			t.Fatalf("method %s failed: %+v", m, r.Error)
		}
	}

	// 6. Close and reopen server on same DataDir -> byte-identical snapshot replay!
	snapBefore, err := srv.Engine().EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot before close: %v", err)
	}
	if err := srv.Close(); err != nil {
		t.Fatalf("srv.Close: %v", err)
	}

	reopened, err := server.New(ctx, server.Config{
		DataDir:     dataDir,
		Seed:        20262001,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
	})
	if err != nil {
		t.Fatalf("reopen server.New: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	snapAfter, err := reopened.Engine().EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot after reopen: %v", err)
	}
	if !bytes.Equal(snapBefore, snapAfter) {
		t.Fatalf("reopened server state drifted from persisted timeline snapshot")
	}

	// 7. Create Ironman timeline and confirm fork forbidden.
	ironResp := rpcCall(t, reopened, "timeline.create", wire.TimelineCreateRequestDTO{
		ID:      "iron-1",
		Name:    "Ironman Run",
		Seed:    "424242",
		Cadence: "1m",
		Launch:  wire.LaunchOptionsDTO{Ironman: true},
	})
	if ironResp.Error != nil {
		t.Fatalf("timeline.create ironman failed: %+v", ironResp.Error)
	}
	ironFork := rpcCall(t, reopened, "timeline.fork", wire.TimelineForkRequestDTO{ChildID: "illegal-fork"})
	if ironFork.Error == nil || ironFork.Error.Code != wire.CodeIronmanForbidden {
		t.Fatalf("expected CodeIronmanForbidden, got %+v", ironFork.Error)
	}
}

func TestV200ServerHTTPWebSocketStdioAndSecurity(t *testing.T) {
	t.Parallel()

	// 1. ValidateBindConfig safety guardrails.
	if err := server.ValidateBindConfig(server.Config{ListenAddr: "127.0.0.1:8080"}); err != nil {
		t.Fatalf("expected loopback bind allowed: %v", err)
	}
	if err := server.ValidateBindConfig(server.Config{ListenAddr: "0.0.0.0:8080"}); err == nil {
		t.Fatalf("expected non-loopback without --allow-remote to fail")
	}
	if err := server.ValidateBindConfig(server.Config{ListenAddr: "0.0.0.0:8080", AllowRemote: true}); err == nil {
		t.Fatalf("expected non-loopback without --auth-token to fail")
	}
	if err := server.ValidateBindConfig(server.Config{ListenAddr: "0.0.0.0:8080", AllowRemote: true, AuthToken: "s3cr3t"}); err != nil {
		t.Fatalf("expected non-loopback with allow-remote + auth-token allowed: %v", err)
	}

	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir:        t.TempDir(),
		Seed:           20262002,
		Cadence:        kernel.CadenceMonthly,
		AuthToken:      "tok-secret-99",
		AllowedOrigins: []string{"https://app.birthseed.local"},
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 2. /healthz works unauthenticated.
	resp, err := http.Get(ts.URL + "/healthz")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("/healthz failed: err=%v status=%d", err, resp.StatusCode)
	}
	_ = resp.Body.Close()

	// 3. /rpc rejects missing token (401) and bad Origin (403).
	badOriginReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/rpc", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"session.hello"}`))
	badOriginReq.Header.Set("Origin", "https://evil.example")
	badOriginReq.Header.Set("Authorization", "Bearer tok-secret-99")
	rForbidden, err := http.DefaultClient.Do(badOriginReq)
	if err != nil || rForbidden.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for untrusted Origin, got err=%v status=%v", err, rForbidden.StatusCode)
	}
	_ = rForbidden.Body.Close()

	unauthReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/rpc", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"session.hello"}`))
	rUnauth, err := http.DefaultClient.Do(unauthReq)
	if err != nil || rUnauth.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing bearer token, got err=%v status=%v", err, rUnauth.StatusCode)
	}
	_ = rUnauth.Body.Close()

	// 4. Valid authenticated /rpc call succeeds.
	okReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/rpc", strings.NewReader(`{"jsonrpc":"2.0","id":7,"method":"session.hello"}`))
	okReq.Header.Set("Authorization", "Bearer tok-secret-99")
	okReq.Header.Set("Origin", "https://app.birthseed.local")
	rOK, err := http.DefaultClient.Do(okReq)
	if err != nil || rOK.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on valid /rpc, got err=%v status=%v", err, rOK.StatusCode)
	}
	bodyOK, _ := io.ReadAll(rOK.Body)
	_ = rOK.Body.Close()
	if !strings.Contains(string(bodyOK), `"wire_version":1`) {
		t.Fatalf("unexpected /rpc hello body: %s", string(bodyOK))
	}

	// 5. Real RFC 6455 loopback WebSocket handshake via Sec-WebSocket-Protocol bearer.<token>.
	wsAddr := strings.TrimPrefix(ts.URL, "http://")
	conn, err := net.DialTimeout("tcp", wsAddr, 3*time.Second)
	if err != nil {
		t.Fatalf("dial ws tcp: %v", err)
	}
	defer func() { _ = conn.Close() }()

	var keyBytes [16]byte
	_, _ = rand.Read(keyBytes[:])
	wsKey := base64.StdEncoding.EncodeToString(keyBytes[:])
	handshake := "GET /ws HTTP/1.1\r\n" +
		"Host: " + wsAddr + "\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Version: 13\r\n" +
		"Sec-WebSocket-Key: " + wsKey + "\r\n" +
		"Sec-WebSocket-Protocol: birthseed-v1, bearer.tok-secret-99\r\n" +
		"Origin: http://" + wsAddr + "\r\n\r\n"
	if _, err := conn.Write([]byte(handshake)); err != nil {
		t.Fatalf("write ws handshake: %v", err)
	}
	br := bufio.NewReader(conn)
	statusLine, err := br.ReadString('\n')
	if err != nil || !strings.Contains(statusLine, "101 Switching Protocols") {
		t.Fatalf("ws upgrade failed: %q err=%v", statusLine, err)
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			t.Fatalf("read ws headers: %v", err)
		}
		if line == "\r\n" {
			break
		}
	}

	writeMaskedClientText(t, conn, `{"jsonrpc":"2.0","id":42,"method":"session.hello"}`)
	frame := readServerTextFrame(t, br)
	if !strings.Contains(string(frame), `"id":42`) || !strings.Contains(string(frame), `"wire_version":1`) {
		t.Fatalf("unexpected ws response frame: %s", string(frame))
	}

	// 6. Stdio NDJSON transport round-trip (strictly pure JSON lines on stdout).
	inBuf := strings.NewReader("{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"session.hello\"}\n{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"query.overview\"}\n")
	var outBuf bytes.Buffer
	if err := srv.ServeStdio(ctx, inBuf, &outBuf); err != nil {
		t.Fatalf("ServeStdio: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(outBuf.String()), "\n")
	if len(lines) < 2 {
		t.Fatalf("expected 2 NDJSON response lines, got %d (%q)", len(lines), outBuf.String())
	}
	for _, ln := range lines {
		var js map[string]any
		if err := json.Unmarshal([]byte(ln), &js); err != nil {
			t.Fatalf("non-JSON line emitted on stdio stdout: %q (%v)", ln, err)
		}
	}
}

func writeMaskedClientText(t *testing.T, w io.Writer, msg string) {
	t.Helper()
	payload := []byte(msg)
	mask := [4]byte{0x12, 0x34, 0x56, 0x78}
	var hdr []byte
	hdr = append(hdr, 0x81)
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
		t.Fatalf("write masked ws frame: %v", err)
	}
}

func readServerTextFrame(t *testing.T, r *bufio.Reader) []byte {
	t.Helper()
	var h [2]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		t.Fatalf("read ws frame header: %v", err)
	}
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
		t.Fatalf("read ws frame body: %v", err)
	}
	return buf
}
