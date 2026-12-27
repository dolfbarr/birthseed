package server

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

// Hardened HTTP server timeouts to prevent Slowloris & connection-slot exhaustion (QA-36).
const (
	DefaultHTTPReadHeaderTimeout = 10 * time.Second
	DefaultHTTPReadTimeout       = 30 * time.Second
	DefaultHTTPWriteTimeout      = 30 * time.Second
	DefaultHTTPIdleTimeout       = 120 * time.Second
	DefaultHTTPMaxHeaderBytes    = 64 << 10
)

// SetWSTimeouts configures WebSocket per-frame read/write deadlines and periodic ping liveness interval.
// Zero or negative values fall back to package defaults.
func (s *Server) SetWSTimeouts(readTimeout, writeTimeout, pingInterval time.Duration) {
	s.idleMu.Lock()
	defer s.idleMu.Unlock()
	s.wsReadTimeout = readTimeout
	s.wsWriteTimeout = writeTimeout
	s.wsPingInterval = pingInterval
}

func (s *Server) wsTimeouts() (readTimeout, writeTimeout, pingInterval time.Duration) {
	s.idleMu.Lock()
	defer s.idleMu.Unlock()
	readTimeout = s.wsReadTimeout
	if readTimeout <= 0 {
		readTimeout = DefaultWSReadTimeout
	}
	writeTimeout = s.wsWriteTimeout
	if writeTimeout <= 0 {
		writeTimeout = DefaultWSWriteTimeout
	}
	pingInterval = s.wsPingInterval
	if pingInterval <= 0 {
		pingInterval = DefaultWSPingInterval
	}
	return readTimeout, writeTimeout, pingInterval
}

// ValidateBindConfig enforces safe loopback-by-default binding unless --allow-remote + --auth-token are both set.
func ValidateBindConfig(cfg Config) error {
	addr := strings.TrimSpace(cfg.ListenAddr)
	if addr == "" {
		return nil
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("invalid listen address %q: %w", addr, err)
	}
	if isLoopbackHost(host) {
		return nil
	}
	if !cfg.AllowRemote {
		return fmt.Errorf("refusing to bind non-loopback address %q without --allow-remote", addr)
	}
	if strings.TrimSpace(cfg.AuthToken) == "" {
		return fmt.Errorf("refusing to bind non-loopback address %q without --auth-token", addr)
	}
	return nil
}

func isLoopbackHost(host string) bool {
	h := strings.Trim(strings.ToLower(strings.TrimSpace(host)), "[]")
	if h == "localhost" || h == "127.0.0.1" || h == "::1" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// SetIdleExit configures an optional callback invoked after all WebSocket clients disconnect
// (following at least one connection) and stay disconnected for grace duration.
func (s *Server) SetIdleExit(grace time.Duration, onIdle func()) {
	s.idleMu.Lock()
	defer s.idleMu.Unlock()
	s.idleGrace = grace
	s.onIdleExit = onIdle
}

func (s *Server) tryAcquireWSClient() bool {
	s.idleMu.Lock()
	defer s.idleMu.Unlock()
	if s.activeWS >= MaxWSClients {
		return false
	}
	s.activeWS++
	s.hadWS = true
	if s.idleTimer != nil {
		s.idleTimer.Stop()
		s.idleTimer = nil
	}
	return true
}

func (s *Server) trackWSDisconnect() {
	s.idleMu.Lock()
	defer s.idleMu.Unlock()
	if s.activeWS > 0 {
		s.activeWS--
	}
	if s.activeWS == 0 && s.hadWS && s.onIdleExit != nil {
		grace := s.idleGrace
		if grace <= 0 {
			grace = 30 * time.Second
		}
		cb := s.onIdleExit
		if s.idleTimer != nil {
			s.idleTimer.Stop()
		}
		s.idleTimer = time.AfterFunc(grace, func() {
			s.idleMu.Lock()
			stillIdle := s.activeWS == 0
			s.idleMu.Unlock()
			if stillIdle {
				cb()
			}
		})
	}
}

// ActiveWebSockets returns the current live WebSocket client count (for tests/monitoring).
func (s *Server) ActiveWebSockets() int64 {
	s.idleMu.Lock()
	defer s.idleMu.Unlock()
	return s.activeWS
}

// Handler returns the HTTP/WebSocket multiplexer serving /healthz, /rpc, and /ws.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealthz)
	mux.HandleFunc("/rpc", s.handleHTTPRPC)
	mux.HandleFunc("/ws", s.handleWebSocket)
	return mux
}

// ServeHTTP starts the HTTP + WebSocket JSON-RPC server on addr and shuts down cleanly when ctx cancels.
func (s *Server) ServeHTTP(ctx context.Context, addr string) error {
	return s.ServeHTTPWithCallback(ctx, addr, nil)
}

// ServeHTTPWithCallback binds addr, invokes onListen with the resolved listener address (supporting 127.0.0.1:0),
// and serves HTTP + WebSocket JSON-RPC until ctx cancels.
func (s *Server) ServeHTTPWithCallback(ctx context.Context, addr string, onListen func(actualAddr string)) error {
	cfg := s.cfg
	cfg.ListenAddr = addr
	if err := ValidateBindConfig(cfg); err != nil {
		return err
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	if onListen != nil {
		onListen(ln.Addr().String())
	}
	srv := &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: DefaultHTTPReadHeaderTimeout,
		ReadTimeout:       DefaultHTTPReadTimeout,
		WriteTimeout:      DefaultHTTPWriteTimeout,
		IdleTimeout:       DefaultHTTPIdleTimeout,
		MaxHeaderBytes:    DefaultHTTPMaxHeaderBytes,
	}
	go func() { //nolint:gosec // shutdown context must outlive canceled parent ctx
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()
	err = srv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":           true,
		"sim_version":  sim.SimVersion,
		"wire_version": wire.WireVersion,
	})
}

func (s *Server) handleHTTPRPC(w http.ResponseWriter, r *http.Request) {
	if !s.isOriginAllowed(r) {
		http.Error(w, "forbidden origin", http.StatusForbidden)
		return
	}
	if r.Method == http.MethodOptions {
		s.writeCORSHeaders(w, r)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.isAuthorized(r) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(rpcErrResp(nil, wire.CodeNotAuthenticated, "unauthorized"))
		return
	}
	s.writeCORSHeaders(w, r)
	r.Body = http.MaxBytesReader(w, r.Body, MaxRPCFrameBytes)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		_ = json.NewEncoder(w).Encode(rpcErrResp(nil, wire.CodeInvalidRequest, "request exceeds maximum frame size"))
		return
	}
	respBytes := s.HandleRawJSON(r.Context(), raw)
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(respBytes)
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.isOriginAllowed(r) {
		http.Error(w, "forbidden origin", http.StatusForbidden)
		return
	}
	if !s.isAuthorized(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if !s.tryAcquireWSClient() {
		http.Error(w, "too many websocket clients", http.StatusServiceUnavailable)
		return
	}
	subproto := ""
	if headerContainsToken(r.Header.Get("Sec-WebSocket-Protocol"), "birthseed-v1") {
		subproto = "birthseed-v1"
	}
	readTimeout, writeTimeout, pingInterval := s.wsTimeouts()
	ws, err := upgradeWebSocket(w, r, subproto, MaxRPCFrameBytes, readTimeout, writeTimeout)
	if err != nil {
		s.trackWSDisconnect()
		return
	}
	defer func() { _ = ws.Close() }()
	defer s.trackWSDisconnect()

	subID, subCh := s.Subscribe()
	defer s.Unsubscribe(subID)

	done := make(chan struct{})
	defer close(done)

	go func() {
		var pingTicker *time.Ticker
		var pingC <-chan time.Time
		if pingInterval > 0 {
			pingTicker = time.NewTicker(pingInterval)
			pingC = pingTicker.C
			defer pingTicker.Stop()
		}
		for {
			select {
			case <-done:
				return
			case <-pingC:
				if wErr := ws.WritePing(nil); wErr != nil {
					_ = ws.Close()
					return
				}
			case notif, ok := <-subCh:
				if !ok {
					return
				}
				raw, mErr := json.Marshal(notif)
				if mErr == nil {
					if wErr := ws.WriteText(raw); wErr != nil {
						_ = ws.Close()
						return
					}
				}
			}
		}
	}()

	for {
		msg, rErr := ws.ReadMessage()
		if rErr != nil {
			return
		}
		resp := s.HandleRawJSON(r.Context(), msg)
		if wErr := ws.WriteText(resp); wErr != nil {
			return
		}
	}
}

func (s *Server) isAuthorized(r *http.Request) bool {
	want := strings.TrimSpace(s.cfg.AuthToken)
	if want == "" {
		return true
	}
	if auth := strings.TrimSpace(r.Header.Get("Authorization")); strings.HasPrefix(auth, "Bearer ") {
		got := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
		if subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1 {
			return true
		}
	}
	for _, proto := range strings.Split(r.Header.Get("Sec-WebSocket-Protocol"), ",") {
		p := strings.TrimSpace(proto)
		if strings.HasPrefix(p, "bearer.") {
			got := strings.TrimPrefix(p, "bearer.")
			if subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1 {
				return true
			}
		}
	}
	return false
}

func parseCanonicalOrigin(raw string) (scheme, host, port string, ok bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "*" || strings.Contains(trimmed, "*") {
		return "", "", "", false
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return "", "", "", false
	}
	scheme = strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", "", "", false
	}
	host = strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" || strings.ContainsAny(host, "* \t\r\n") {
		return "", "", "", false
	}
	port = u.Port()
	if port == "" {
		if scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	} else {
		pNum, pErr := strconv.Atoi(port)
		if pErr != nil || pNum < 1 || pNum > 65535 {
			return "", "", "", false
		}
	}
	return scheme, host, port, true
}

func parseRequestHostPort(rawHost string, isTLS bool) (host, port string, ok bool) {
	h := strings.TrimSpace(rawHost)
	if h == "" || strings.ContainsAny(h, "* \t\r\n/@") {
		return "", "", false
	}
	var splitErr error
	host, port, splitErr = net.SplitHostPort(h)
	if splitErr != nil {
		// Bare host without explicit port (including bracketed IPv6 like "[::1]").
		if strings.HasPrefix(h, "[") && strings.HasSuffix(h, "]") {
			host = strings.TrimSuffix(strings.TrimPrefix(h, "["), "]")
			if net.ParseIP(host) == nil {
				return "", "", false
			}
		} else if strings.Contains(h, ":") {
			return "", "", false
		} else {
			host = h
		}
		if isTLS {
			port = "443"
		} else {
			port = "80"
		}
	} else {
		pNum, pErr := strconv.Atoi(port)
		if pErr != nil || pNum < 1 || pNum > 65535 {
			return "", "", false
		}
	}
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return "", "", false
	}
	return host, port, true
}

func (s *Server) isOriginAllowed(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	oScheme, oHost, oPort, ok := parseCanonicalOrigin(origin)
	if !ok {
		return false
	}
	for _, allowed := range s.cfg.AllowedOrigins {
		aScheme, aHost, aPort, aOK := parseCanonicalOrigin(allowed)
		if aOK && aScheme == oScheme && aHost == oHost && aPort == oPort {
			return true
		}
	}
	reqHost, reqPort, hostOK := parseRequestHostPort(r.Host, r.TLS != nil)
	if !hostOK {
		return false
	}
	reqScheme := "http"
	if r.TLS != nil {
		reqScheme = "https"
	}
	// Implicit loopback origin is allowed ONLY when BOTH request Host and Origin are loopback
	// and match exact scheme + host + port (prevents cross-host loopback Origin bypass remotely, QA-40).
	if !isLoopbackHost(reqHost) || !isLoopbackHost(oHost) {
		return false
	}
	return oScheme == reqScheme && oHost == reqHost && oPort == reqPort
}

func (s *Server) writeCORSHeaders(w http.ResponseWriter, r *http.Request) {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin != "" && origin != "*" && s.isOriginAllowed(r) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Vary", "Origin")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	}
}
