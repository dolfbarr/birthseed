package webui_test

import (
	"context"
	"io"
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

	// 1. Embedded HTML, CSS, JS assets served with strict security headers.
	for _, tc := range []struct {
		path   string
		substr string
		ct     string
	}{
		{"/", "BIRTHSEED", "text/html"},
		{"/styles.css", "--obsidian", "text/css"},
		{"/app.js", "query.workstation_bundle", "application/javascript"},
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

	rRPC, err := http.Post(ts.URL+"/rpc", "application/json", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"query.workstation_bundle","params":{"lang":"en"}}`))
	if err != nil || rRPC.StatusCode != http.StatusOK {
		t.Fatalf("POST /rpc failed: err=%v status=%v", err, rRPC.StatusCode)
	}
	rpcRaw, _ := io.ReadAll(rRPC.Body)
	_ = rRPC.Body.Close()
	if !strings.Contains(string(rpcRaw), `"overview"`) || !strings.Contains(string(rpcRaw), `"vital_status"`) {
		t.Fatalf("unexpected workstation_bundle RPC body: %s", string(rpcRaw))
	}

	// 4. Serve enforces ValidateBindConfig and shuts down cleanly on ctx cancel.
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
