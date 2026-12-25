package webui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
)

func TestRenderInitialIndexHTMLThemesFontScaleAndSanitizeCSPHost(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir: t.TempDir(),
		Seed:    20263001,
		Cadence: kernel.CadenceMonthly,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	tmpl := `<!doctype html><html lang="en" data-theme="light"><body>ok</body></html>`
	themes := []struct {
		in   string
		want string
	}{
		{"obsidian", "obsidian"},
		{"dark", "obsidian"},
		{"light", "light"},
		{"warm-sepia", "warm-sepia"},
		{"midnight-slate", "midnight-slate"},
		{"okabe-ito", "okabe-ito"},
		{"okabe-ito-light", "okabe-ito-light"},
		{"high_contrast", "high_contrast"},
		{"high_contrast_light", "high_contrast_light"},
		{"unknown", "light"},
	}
	scales := []struct {
		scale int
		attr  string
	}{
		{90, ` style="font-size: 90%;"`},
		{100, ""},
		{115, ` style="font-size: 115%;"`},
		{130, ` style="font-size: 130%;"`},
	}

	for i, tc := range themes {
		sc := scales[i%len(scales)]
		reqBytes, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"id":      i + 1,
			"method":  "session.set_prefs",
			"params": map[string]any{
				"lang":       "ru",
				"theme":      tc.in,
				"font_scale": sc.scale,
			},
		})
		_ = srv.HandleRawJSON(ctx, reqBytes)
		got := renderInitialIndexHTML(tmpl, srv)
		want := `<html lang="ru" data-theme="` + tc.want + `"` + sc.attr + `>`
		if !strings.Contains(got, want) {
			t.Errorf("theme=%q scale=%d: got %q, want substring %q", tc.in, sc.scale, got, want)
		}
	}

	for _, tc := range []struct {
		raw  string
		want string
	}{
		{"127.0.0.1:7777", "127.0.0.1:7777"},
		{"localhost", "localhost"},
		{"[::1]:8080", "[::1]:8080"},
		{"", ""},
		{"evil.com; script-src *", ""},
		{"bad:port", ""},
		{":8080", ""},
		{"127.0.0.1:", ""},
		{"127.0.0.1:80:90", ""},
	} {
		if got := sanitizeCSPHost(tc.raw); got != tc.want {
			t.Errorf("sanitizeCSPHost(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestHandlerMethodsAssetsAndServeWithCallbackErrors(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		DataDir: t.TempDir(),
		Seed:    20263002,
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

	// HEAD / returns 200 with empty body and strict CSP.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodHead, "/", nil)
	req.Host = "127.0.0.1:7777"
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("HEAD / got code=%d body=%d", rec.Code, rec.Body.Len())
	}
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "ws://127.0.0.1:7777") {
		t.Fatalf("missing host-scoped CSP: %q", csp)
	}

	// POST / returns 405 Method Not Allowed.
	recPost := httptest.NewRecorder()
	h.ServeHTTP(recPost, httptest.NewRequest(http.MethodPost, "/", nil))
	if recPost.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST / got %d, want 405", recPost.Code)
	}

	// SVG asset gets image/svg+xml content type.
	recSVG := httptest.NewRecorder()
	h.ServeHTTP(recSVG, httptest.NewRequest(http.MethodGet, "/favicon.svg", nil))
	if recSVG.Code != http.StatusOK || !strings.Contains(recSVG.Header().Get("Content-Type"), "image/svg+xml") {
		t.Fatalf("GET /favicon.svg got code=%d ct=%q", recSVG.Code, recSVG.Header().Get("Content-Type"))
	}

	// Non-loopback bind without auth token fails validation cleanly.
	if err := ServeWithCallback(ctx, srv, server.Config{}, "0.0.0.0:0", nil); err == nil {
		t.Fatal("expected ServeWithCallback to reject unauthenticated 0.0.0.0 bind")
	}
	// Nil server fails Handler inside ServeWithCallback.
	if err := ServeWithCallback(ctx, nil, server.Config{}, "127.0.0.1:0", nil); err == nil {
		t.Fatal("expected ServeWithCallback to reject nil server")
	}
}
