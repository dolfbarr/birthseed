package webui

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"net"
	"net/http"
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
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self' ws: wss:; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; font-src 'self' data:")
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			w.Header().Set("Cache-Control", "no-cache")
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
		ReadHeaderTimeout: 10 * time.Second,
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
