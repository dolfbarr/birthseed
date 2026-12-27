package webui_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/webui"
)

func TestV400WebUICSPNoWildcardAndNoDirectoryListing(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		Seed:    20264301,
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

	// 1. Host header injection with wildcards or invalid ports must NEVER reflect `*` in CSP connect-src (QA-40).
	for _, badHost := range []string{"*", "*:8080", "*.evil.example", "127.0.0.1:99999", "127.0.0.1:0", "evil.com; script-src *"} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Host = badHost
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		csp := rec.Header().Get("Content-Security-Policy")
		if strings.Contains(csp, "*") {
			t.Fatalf("Host=%q reflected wildcard * into CSP: %q", badHost, csp)
		}
		if !strings.Contains(csp, "connect-src 'self';") {
			t.Fatalf("Host=%q expected strict fallback connect-src 'self';, got %q", badHost, csp)
		}
	}

	// 2. Directory listings on /js/ and /js must be disabled (404, no <pre> HTML directory listing) (QA-43).
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/js/"},
		{http.MethodGet, "/js"},
		{http.MethodHead, "/js/"},
		{http.MethodGet, "/js/../js/"},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Host = "127.0.0.1:7777"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s %s: expected 404 (directory listing disabled), got %d (body=%q)", tc.method, tc.path, rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), "<pre>") || strings.Contains(rec.Body.String(), "main.js") {
			t.Fatalf("%s %s leaked directory entries in body: %q", tc.method, tc.path, rec.Body.String())
		}
	}

	// 3. Regular static JS files remain accessible and boot_prepaint.js preserves server-injected data-theme.
	reqPrepaint := httptest.NewRequest(http.MethodGet, "/js/boot_prepaint.js", nil)
	reqPrepaint.Host = "127.0.0.1:7777"
	recPrepaint := httptest.NewRecorder()
	h.ServeHTTP(recPrepaint, reqPrepaint)
	if recPrepaint.Code != http.StatusOK {
		t.Fatalf("GET /js/boot_prepaint.js: expected 200, got %d", recPrepaint.Code)
	}
	if !strings.Contains(recPrepaint.Body.String(), "getAttribute('data-theme')") {
		t.Fatalf("boot_prepaint.js must preserve server-injected data-theme attribute")
	}
}
