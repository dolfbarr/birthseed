package webui

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
)

func TestV450HandlerStaticPathsAndSanitizeCSPHostEdges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir: t.TempDir(),
		Seed:    20264501,
		Cadence: kernel.CadenceMonthly,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	h, err := Handler(srv)
	if err != nil {
		t.Fatalf("Handler: %v", err)
	}

	// Non-root path cleaning to empty relPath must return 404 (not directory listing).
	recClean := httptest.NewRecorder()
	reqClean := httptest.NewRequest(http.MethodGet, "/.", nil)
	h.ServeHTTP(recClean, reqClean)
	if recClean.Code != http.StatusNotFound {
		t.Fatalf("GET /. got %d, want 404", recClean.Code)
	}

	// Missing static asset must return 404 with security headers set.
	recMissing := httptest.NewRecorder()
	reqMissing := httptest.NewRequest(http.MethodGet, "/does-not-exist-v450.js", nil)
	reqMissing.Host = "[::1]"
	h.ServeHTTP(recMissing, reqMissing)
	if recMissing.Code != http.StatusNotFound {
		t.Fatalf("GET missing asset got %d, want 404", recMissing.Code)
	}
	if csp := recMissing.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "ws://[::1] wss://[::1]") {
		t.Fatalf("expected IPv6 literal host in CSP, got %q", csp)
	}
	if got := recMissing.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Fatalf("X-Frame-Options = %q, want DENY", got)
	}

	// Validate CSP hostname & host sanitization edge cases.
	for _, tc := range []struct {
		raw  string
		want string
	}{
		{"[::1]", "[::1]"},
		{"[2001:db8::1]", "[2001:db8::1]"},
		{"[not-an-ip]", ""},
		{".leading.dot", ""},
		{"trailing.dot.", ""},
		{"double..dot", ""},
		{"bad_underscore", ""},
		{"bad!char:8080", ""},
		{"127.0.0.1:0", ""},
		{"127.0.0.1:65536", ""},
		{"localhost:8080", "localhost:8080"},
	} {
		if got := sanitizeCSPHost(tc.raw); got != tc.want {
			t.Errorf("sanitizeCSPHost(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}

	for _, tc := range []struct {
		host string
		want bool
	}{
		{"", false},
		{"*.example.com", false},
		{".example.com", false},
		{"example.com.", false},
		{"a..b", false},
		{"host_name", false},
		{"127.0.0.1", true},
		{"app-01.local", true},
	} {
		if got := isValidCSPHostname(tc.host); got != tc.want {
			t.Errorf("isValidCSPHostname(%q) = %v, want %v", tc.host, got, tc.want)
		}
	}
}

func TestV450ServeWithCallbackLifecycleAndBindConflict(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir: t.TempDir(),
		Seed:    20264502,
		Cadence: kernel.CadenceMonthly,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// Occupy a loopback TCP port to deterministically trigger net.Listen failure.
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen: %v", err)
	}
	defer func() { _ = occupied.Close() }()

	if err := ServeWithCallback(ctx, srv, server.Config{}, occupied.Addr().String(), nil); err == nil {
		t.Fatal("expected ServeWithCallback to fail on already-bound address")
	}

	// Verify ServeWithCallback invokes onListen with the bound address, serves /healthz,
	// and shuts down cleanly when ctx is canceled.
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	addrCh := make(chan string, 1)
	errCh := make(chan error, 1)
	go func() {
		errCh <- ServeWithCallback(runCtx, srv, server.Config{}, "127.0.0.1:0", func(actual string) {
			addrCh <- actual
		})
	}()

	var boundAddr string
	select {
	case boundAddr = <-addrCh:
	case err := <-errCh:
		t.Fatalf("ServeWithCallback exited early: %v", err)
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for onListen callback")
	}

	if !strings.HasPrefix(boundAddr, "127.0.0.1:") {
		t.Fatalf("unexpected bound address %q", boundAddr)
	}

	resp, err := http.Get("http://" + boundAddr + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want 200", resp.StatusCode)
	}

	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("ServeWithCallback returned error on graceful shutdown: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for ServeWithCallback shutdown")
	}
}
