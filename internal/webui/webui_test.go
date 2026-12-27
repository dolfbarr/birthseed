package webui_test

import (
	"bufio"
	"context"
	"crypto/sha1" // #nosec G505 -- RFC 6455 WebSocket handshake accept key
	"encoding/base64"
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/webui"
)

func TestV210WebUIHandlerSecurityAssetsAndRPCProxy(t *testing.T) {
	t.Parallel()

	if _, err := webui.Handler(nil); err == nil {
		t.Fatalf("expected error for nil server")
	}

	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir: t.TempDir(),
		Seed:    20262100,
		Cadence: kernel.CadenceMonthly,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	h, err := webui.Handler(srv)
	if err != nil {
		t.Fatalf("webui.Handler: %v", err)
	}
	ts := httptest.NewServer(h)
	defer ts.Close()

	// 1. Embedded HTML, CSS, ES module JS assets served with strict security headers.
	for _, tc := range []struct {
		path   string
		substr string
		ct     string
	}{
		{"/", "/js/main.js", "text/html"},
		{"/styles.css", "--obsidian", "text/css"},
		{"/js/main.js", "bootstrap", "application/javascript"},
		{"/js/actions.js", "./actions/hydration.js", "application/javascript"},
		{"/js/actions/hydration.js", "query.workstation_bundle", "application/javascript"},
		{"/js/panels/story.js", "renderBook", "application/javascript"},
		{"/js/format.js", "classifyTickDeltaPush", "application/javascript"},
	} {
		resp, err := http.Get(ts.URL + tc.path)
		if err != nil {
			t.Fatalf("GET %s: %v", tc.path, err)
		}
		raw, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s status=%d", tc.path, resp.StatusCode)
		}
		if resp.Header.Get("X-Content-Type-Options") != "nosniff" || resp.Header.Get("Content-Security-Policy") == "" {
			t.Fatalf("missing security headers on %s", tc.path)
		}
		if !strings.Contains(resp.Header.Get("Content-Type"), tc.ct) {
			t.Fatalf("unexpected Content-Type on %s: %q", tc.path, resp.Header.Get("Content-Type"))
		}
		if tc.path != "/styles.css" && !strings.Contains(string(raw), tc.substr) {
			t.Fatalf("expected %q in %s", tc.substr, tc.path)
		}
		if tc.path == "/styles.css" && !strings.Contains(string(raw), `data-theme="okabe-ito"`) {
			t.Fatalf("expected okabe-ito theme tokens in styles.css")
		}
	}

	// 2. Non-GET to static asset rejected with 405.
	postStatic, _ := http.NewRequest(http.MethodPost, ts.URL+"/index.html", nil)
	r405, err := http.DefaultClient.Do(postStatic)
	if err != nil || r405.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 on POST /index.html, got err=%v status=%v", err, r405.StatusCode)
	}
	_ = r405.Body.Close()

	// 3. /healthz and /rpc proxy directly to internal/server.
	rHealth, err := http.Get(ts.URL + "/healthz")
	if err != nil || rHealth.StatusCode != http.StatusOK {
		t.Fatalf("/healthz failed: err=%v status=%v", err, rHealth.StatusCode)
	}
	_ = rHealth.Body.Close()

	rRPC, err := http.Post(ts.URL+"/rpc", "application/json", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"query.workstation_bundle","params":{"lang":"en","include_countries":false,"markets_limit":5}}`))
	if err != nil || rRPC.StatusCode != http.StatusOK {
		t.Fatalf("POST /rpc failed: err=%v status=%v", err, rRPC.StatusCode)
	}
	rpcRaw, _ := io.ReadAll(rRPC.Body)
	_ = rRPC.Body.Close()
	if !strings.Contains(string(rpcRaw), `"overview"`) || !strings.Contains(string(rpcRaw), `"vital_status"`) {
		t.Fatalf("unexpected workstation_bundle RPC body: %s", string(rpcRaw))
	}

	// 3b. UP-60: Frame-0 HTML renders persisted lang & theme attributes before initial paint (zero flash).
	rPrefs, err := http.Post(ts.URL+"/rpc", "application/json", strings.NewReader(`{"jsonrpc":"2.0","id":2,"method":"session.set_prefs","params":{"lang":"ru","theme":"obsidian","font_scale":115}}`))
	if err != nil || rPrefs.StatusCode != http.StatusOK {
		t.Fatalf("POST /rpc session.set_prefs failed: err=%v status=%v", err, rPrefs.StatusCode)
	}
	_ = rPrefs.Body.Close()
	rRoot, err := http.Get(ts.URL + "/")
	if err != nil || rRoot.StatusCode != http.StatusOK {
		t.Fatalf("GET / after set_prefs failed: err=%v status=%v", err, rRoot.StatusCode)
	}
	rootHTMLBytes, _ := io.ReadAll(rRoot.Body)
	_ = rRoot.Body.Close()
	rootHTML := string(rootHTMLBytes)
	if !strings.Contains(rootHTML, `<html lang="ru" data-theme="obsidian" style="font-size: 115%;">`) {
		t.Fatalf("UP-60: expected frame-0 HTML to carry persisted lang/theme/font-scale, got prefix: %s", rootHTML[:min(240, len(rootHTML))])
	}

	// 4. Live RFC 6455 WebSocket upgrade & sim.advance push through webui.Handler /ws proxy.
	wsAddr := strings.TrimPrefix(ts.URL, "http://")
	conn, err := net.DialTimeout("tcp", wsAddr, 3*time.Second)
	if err != nil {
		t.Fatalf("dial ws %s: %v", wsAddr, err)
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))

	wsKey := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef"))
	req := "GET /ws HTTP/1.1\r\n" +
		"Host: " + wsAddr + "\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Key: " + wsKey + "\r\n" +
		"Sec-WebSocket-Version: 13\r\n" +
		"Sec-WebSocket-Protocol: birthseed-v1\r\n\r\n"
	if _, err := conn.Write([]byte(req)); err != nil {
		t.Fatalf("write ws upgrade: %v", err)
	}
	br := bufio.NewReader(conn)
	statusLine, err := br.ReadString('\n')
	if err != nil || !strings.Contains(statusLine, "101") {
		t.Fatalf("expected 101 Switching Protocols on /ws, got %q (err=%v)", statusLine, err)
	}
	acceptGot := ""
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			t.Fatalf("read ws header: %v", err)
		}
		if line == "\r\n" {
			break
		}
		if strings.HasPrefix(strings.ToLower(line), "sec-websocket-accept:") {
			acceptGot = strings.TrimSpace(strings.SplitN(line, ":", 2)[1])
		}
	}
	h1 := sha1.Sum([]byte(wsKey + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11")) // #nosec G401 -- RFC 6455
	if want := base64.StdEncoding.EncodeToString(h1[:]); acceptGot != want {
		t.Fatalf("Sec-WebSocket-Accept mismatch: got %q want %q", acceptGot, want)
	}

	sendMaskedText := func(payload string) {
		t.Helper()
		b := []byte(payload)
		mask := [4]byte{0x12, 0x34, 0x56, 0x78}
		hdr := []byte{0x81}
		switch {
		case len(b) < 126:
			hdr = append(hdr, 0x80|byte(len(b)))
		default:
			var ext [2]byte
			binary.BigEndian.PutUint16(ext[:], uint16(len(b)))
			hdr = append(hdr, 0x80|126, ext[0], ext[1])
		}
		hdr = append(hdr, mask[:]...)
		masked := make([]byte, len(b))
		for i := range b {
			masked[i] = b[i] ^ mask[i%4]
		}
		if _, err := conn.Write(append(hdr, masked...)); err != nil {
			t.Fatalf("write ws frame: %v", err)
		}
	}
	readTextFrame := func() string {
		t.Helper()
		var h2 [2]byte
		if _, err := io.ReadFull(br, h2[:]); err != nil {
			t.Fatalf("read ws frame header: %v", err)
		}
		n := uint64(h2[1] & 0x7f)
		switch n {
		case 126:
			var ext [2]byte
			if _, err := io.ReadFull(br, ext[:]); err != nil {
				t.Fatalf("read ws ext16: %v", err)
			}
			n = uint64(binary.BigEndian.Uint16(ext[:]))
		case 127:
			var ext [8]byte
			if _, err := io.ReadFull(br, ext[:]); err != nil {
				t.Fatalf("read ws ext64: %v", err)
			}
			n = binary.BigEndian.Uint64(ext[:])
		}
		buf := make([]byte, n)
		if _, err := io.ReadFull(br, buf); err != nil {
			t.Fatalf("read ws payload: %v", err)
		}
		return string(buf)
	}

	sendMaskedText(`{"jsonrpc":"2.0","id":7,"method":"session.hello"}`)
	helloFrame := readTextFrame()
	if !strings.Contains(helloFrame, `"wire_version":1`) {
		t.Fatalf("unexpected /ws session.hello response: %s", helloFrame)
	}
	sendMaskedText(`{"jsonrpc":"2.0","id":8,"method":"sim.advance","params":{"ticks":1,"idempotency_key":"ws-proxy-1"}}`)
	frameA := readTextFrame()
	frameB := readTextFrame()
	combined := frameA + "\n" + frameB
	if !strings.Contains(combined, `"sim.tick_delta"`) || !strings.Contains(combined, `"id":8`) {
		t.Fatalf("expected both RPC response id=8 and sim.tick_delta push over /ws, got:\n%s", combined)
	}

	// 5. Serve enforces ValidateBindConfig and shuts down cleanly on ctx cancel.
	if err := webui.Serve(ctx, srv, server.Config{}, "0.0.0.0:9999"); err == nil {
		t.Fatalf("expected non-loopback Serve refusal without allow-remote/auth-token")
	}
	serveCtx, cancel := context.WithCancel(ctx)
	errCh := make(chan error, 1)
	go func() {
		errCh <- webui.Serve(serveCtx, srv, server.Config{}, "127.0.0.1:0")
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	if err := <-errCh; err != nil {
		t.Fatalf("webui.Serve graceful cancel error: %v", err)
	}
}
