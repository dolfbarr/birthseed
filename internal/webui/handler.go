package webui

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"birthseed/internal/server"
)

//go:embed all:assets
var embeddedAssets embed.FS

// Handler returns an http.Handler serving the embedded Birthseed Desktop Companion GUI
// alongside the v2.0.0 JSON-RPC 2.0 / WebSocket API (/healthz, /rpc, /ws).
func Handler(srv *server.Server) (http.Handler, error) {
	if srv == nil {
		return nil, errors.New("webui: server is nil")
	}
	sub, err := fs.Sub(embeddedAssets, "assets")
	if err != nil {
		return nil, err
	}
	indexBytes, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		return nil, err
	}
	indexHTML := string(indexBytes)
	fileSrv := http.FileServer(http.FS(sub))
	rpcHandler := srv.Handler()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/healthz", "/rpc", "/ws":
			rpcHandler.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", buildSameOriginCSP(r.Host))
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			rendered := renderInitialIndexHTML(indexHTML, srv)
			if r.Method == http.MethodHead {
				w.WriteHeader(http.StatusOK)
				return
			}
			_, _ = w.Write([]byte(rendered))
			return
		}
		// Disable directory listings on static asset subdirectories (QA-43).
		cleanPath := path.Clean("/" + r.URL.Path)
		relPath := strings.TrimPrefix(cleanPath, "/")
		if relPath == "" || relPath == "." {
			http.NotFound(w, r)
			return
		}
		st, statErr := fs.Stat(sub, relPath)
		if statErr != nil {
			http.NotFound(w, r)
			return
		}
		if st.IsDir() {
			idxSt, idxErr := fs.Stat(sub, path.Join(relPath, "index.html"))
			if idxErr != nil || idxSt.IsDir() {
				http.NotFound(w, r)
				return
			}
		}
		if strings.HasSuffix(r.URL.Path, ".js") {
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		} else if strings.HasSuffix(r.URL.Path, ".css") {
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		} else if strings.HasSuffix(r.URL.Path, ".svg") {
			w.Header().Set("Content-Type", "image/svg+xml")
		}
		fileSrv.ServeHTTP(w, r)
	}), nil
}

func renderInitialIndexHTML(tmpl string, srv *server.Server) string {
	prefs := srv.CurrentPrefs()
	lang := "en"
	if strings.EqualFold(strings.TrimSpace(prefs.Lang), "ru") {
		lang = "ru"
	}
	theme := "light"
	switch strings.ToLower(strings.TrimSpace(prefs.Theme)) {
	case "obsidian", "dark":
		theme = "obsidian"
	case "light":
		theme = "light"
	case "warm-sepia":
		theme = "warm-sepia"
	case "midnight-slate":
		theme = "midnight-slate"
	case "okabe-ito":
		theme = "okabe-ito"
	case "okabe-ito-light":
		theme = "okabe-ito-light"
	case "high_contrast":
		theme = "high_contrast"
	case "high_contrast_light":
		theme = "high_contrast_light"
	}
	styleAttr := ""
	if prefs.FontScale >= 90 && prefs.FontScale <= 130 && prefs.FontScale != 100 {
		switch prefs.FontScale {
		case 90:
			styleAttr = ` style="font-size: 90%;"`
		case 115:
			styleAttr = ` style="font-size: 115%;"`
		case 130:
			styleAttr = ` style="font-size: 130%;"`
		}
	}
	repl := `<html lang="` + lang + `" data-theme="` + theme + `"` + styleAttr + `>`
	return strings.Replace(tmpl, `<html lang="en" data-theme="light">`, repl, 1)
}

func buildSameOriginCSP(reqHost string) string {
	connectSrc := "'self'"
	if h := sanitizeCSPHost(reqHost); h != "" {
		connectSrc = "'self' ws://" + h + " wss://" + h
	}
	return "default-src 'self'; connect-src " + connectSrc + "; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; font-src 'self' data:; frame-ancestors 'none'; object-src 'none'"
}

func isValidCSPHostname(host string) bool {
	if host == "" || strings.Contains(host, "*") {
		return false
	}
	if net.ParseIP(host) != nil {
		return true
	}
	if strings.HasPrefix(host, ".") || strings.HasSuffix(host, ".") || strings.Contains(host, "..") {
		return false
	}
	for i := 0; i < len(host); i++ {
		c := host[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '.' {
			continue
		}
		return false
	}
	return true
}

func sanitizeCSPHost(raw string) string {
	h := strings.TrimSpace(raw)
	if h == "" || strings.ContainsAny(h, "* \t\r\n;,'\"\\/@?#") {
		return ""
	}
	host, port, err := net.SplitHostPort(h)
	if err != nil {
		// Bare host without port (optionally bracketed IPv6 literal).
		if strings.HasPrefix(h, "[") && strings.HasSuffix(h, "]") {
			inner := strings.TrimSuffix(strings.TrimPrefix(h, "["), "]")
			if net.ParseIP(inner) == nil {
				return ""
			}
			return h
		}
		if strings.Contains(h, ":") {
			return ""
		}
		if !isValidCSPHostname(h) {
			return ""
		}
		return h
	}
	if !isValidCSPHostname(host) || port == "" {
		return ""
	}
	pNum, pErr := strconv.Atoi(port)
	if pErr != nil || pNum < 1 || pNum > 65535 {
		return ""
	}
	return net.JoinHostPort(host, port)
}

// Serve binds addr (enforcing server.ValidateBindConfig loopback/auth rules) and serves the Desktop Companion GUI.
func Serve(ctx context.Context, srv *server.Server, cfg server.Config, addr string) error {
	return ServeWithCallback(ctx, srv, cfg, addr, nil)
}

// ServeWithCallback binds addr, invokes onListen with the resolved listener address (supporting 127.0.0.1:0),
// and serves the Desktop Companion GUI until ctx is canceled.
func ServeWithCallback(ctx context.Context, srv *server.Server, cfg server.Config, addr string, onListen func(actualAddr string)) error {
	cfg.ListenAddr = addr
	if err := server.ValidateBindConfig(cfg); err != nil {
		return err
	}
	h, err := Handler(srv)
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	if onListen != nil {
		onListen(ln.Addr().String())
	}
	httpSrv := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: server.DefaultHTTPReadHeaderTimeout,
		ReadTimeout:       server.DefaultHTTPReadTimeout,
		WriteTimeout:      server.DefaultHTTPWriteTimeout,
		IdleTimeout:       server.DefaultHTTPIdleTimeout,
		MaxHeaderBytes:    server.DefaultHTTPMaxHeaderBytes,
	}
	go func() { //nolint:gosec // shutdown context must outlive canceled parent ctx
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutCtx)
	}()
	err = httpSrv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
