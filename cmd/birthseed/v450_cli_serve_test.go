package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"birthseed/internal/config"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}

func waitForLine(t *testing.T, buf *syncBuffer, substr string, timeout time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if s := buf.String(); strings.Contains(s, substr) {
			return s
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %q in output:\n%s", substr, buf.String())
	return ""
}

func TestV450ServeCLIStdioPrefsPresetsAndConfigGuards(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "config.yaml")

	runStdioWithInput := func(input, cfgFile string, readOnly bool) (int, string) {
		t.Helper()
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatalf("os.Pipe: %v", err)
		}
		origStdin := os.Stdin
		os.Stdin = r
		defer func() {
			os.Stdin = origStdin
			_ = r.Close()
		}()
		go func() {
			_, _ = io.WriteString(w, input)
			_ = w.Close()
		}()
		var out bytes.Buffer
		code := runServeCLIWithContext(
			context.Background(),
			"stdio", "", false, true, false, false, "", nil,
			"", cfgFile, readOnly, sim.PackLoadConfig{}, 4501, kernel.CadenceMonthly, "en", false, &out,
		)
		return code, out.String()
	}

	// 1. Missing config -> loadPrefs returns missing, session.set_prefs saves config, presets.save + presets.list round-trips.
	rpcStream := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"session.hello","params":{}}`,
		`{"jsonrpc":"2.0","id":2,"method":"session.set_prefs","params":{"lang":"ru","theme":"obsidian"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"presets.save","params":{"id":"p1","name":"Starter","launch":{"mode":"random_birth"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"presets.list","params":{}}`,
	}, "\n") + "\n"
	code, out := runStdioWithInput(rpcStream, cfgPath, false)
	if code != 0 {
		t.Fatalf("stdio run 1 exited %d:\n%s", code, out)
	}
	if !strings.Contains(out, `"Starter"`) {
		t.Fatalf("expected saved preset in presets.list response:\n%s", out)
	}

	// 2. Existing valid config -> loadPrefs returns valid prefs and loadPresets loads saved preset.
	code, out = runStdioWithInput(`{"jsonrpc":"2.0","id":1,"method":"session.hello","params":{}}`+"\n"+
		`{"jsonrpc":"2.0","id":2,"method":"presets.list","params":{}}`+"\n", cfgPath, false)
	if code != 0 || !strings.Contains(out, `"Starter"`) {
		t.Fatalf("stdio run 2 (existing config) code=%d out=%s", code, out)
	}

	// 3. Corrupt config -> loadPrefs returns corrupt error gracefully.
	corruptCfg := filepath.Join(tmp, "corrupt.yaml")
	if err := os.WriteFile(corruptCfg, []byte(":::not-yaml[\n"), 0o600); err != nil {
		t.Fatalf("write corrupt cfg: %v", err)
	}
	code, _ = runStdioWithInput(`{"jsonrpc":"2.0","id":1,"method":"session.hello","params":{}}`+"\n", corruptCfg, false)
	if code != 0 {
		t.Fatalf("stdio with corrupt cfg exited %d, want 0", code)
	}

	// 4. Newer schema config -> savePrefs and savePresets refuse to overwrite.
	newerCfg := filepath.Join(tmp, "newer.yaml")
	if err := os.WriteFile(newerCfg, []byte("schema_version: 9999\nlanguage: en\n"), 0o600); err != nil {
		t.Fatalf("write newer cfg: %v", err)
	}
	code, out = runStdioWithInput(
		`{"jsonrpc":"2.0","id":1,"method":"session.set_prefs","params":{"lang":"ru"}}`+"\n"+
			`{"jsonrpc":"2.0","id":2,"method":"presets.save","params":{"id":"p2","name":"Blocked","launch":{"mode":"random_birth"}}}`+"\n",
		newerCfg, false,
	)
	if code != 0 || !strings.Contains(out, "modern.err.server.persistence_failed") {
		t.Fatalf("expected persistence_failed on newer-schema refusal, code=%d out=%s", code, out)
	}

	// 4b. Direct run() --serve stdio --data-dir off --auth-token-env exercises runServeCLI wrapper & diagOut=os.Stderr.
	t.Setenv("BS_TEST_TOKEN", "secret-token-450")
	{
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatalf("os.Pipe: %v", err)
		}
		origStdin := os.Stdin
		os.Stdin = r
		go func() {
			_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":1,"method":"session.hello","params":{}}`+"\n")
			_ = w.Close()
		}()
		var runOut bytes.Buffer
		c := run([]string{"--serve", "stdio", "--data-dir", "off", "--no-config", "--auth-token-env", "BS_TEST_TOKEN"}, &runOut, nil)
		os.Stdin = origStdin
		_ = r.Close()
		if c != 0 || !strings.Contains(runOut.String(), `"wire_version"`) {
			t.Fatalf("run(--serve stdio) code=%d out=%s", c, runOut.String())
		}
	}

	// 4c. ServeStdio error when stdin is a closed pipe reader.
	{
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatalf("os.Pipe: %v", err)
		}
		_ = w.Close()
		_ = r.Close()
		origStdin := os.Stdin
		os.Stdin = r
		var errOut bytes.Buffer
		c := runServeCLIWithContext(
			context.Background(), "stdio", "", false, true, false, false, "", nil,
			"", "", false, sim.PackLoadConfig{}, 4501, kernel.CadenceMonthly, "en", false, &errOut,
		)
		os.Stdin = origStdin
		if c != 1 {
			t.Fatalf("expected exit 1 on closed stdin pipe in stdio mode, got %d", c)
		}
	}

	// 5. Server init failure (dataDir is an existing regular file).
	blocker := filepath.Join(tmp, "blocker-file")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("write blocker: %v", err)
	}
	var errOut bytes.Buffer
	if c := runServeCLIWithContext(
		context.Background(), "http", "127.0.0.1:0", true, true, true, false, "", nil,
		blocker, "", false, sim.PackLoadConfig{}, 4501, kernel.CadenceMonthly, "en", false, &errOut,
	); c != 1 {
		t.Fatalf("expected exit 1 on server init error, got %d (%s)", c, errOut.String())
	}

	// 6. DefaultPath legacy fallback config branch (loadCfg with useLegacy=true).
	if defPath := config.DefaultPath(); defPath != "" {
		code, _ = runStdioWithInput(`{"jsonrpc":"2.0","id":1,"method":"session.hello","params":{}}`+"\n", defPath, true)
		if code != 0 {
			t.Fatalf("stdio with DefaultPath read-only exited %d", code)
		}
	}
}

func TestV450ServeCLIHTTPAndWebModesLifecycle(t *testing.T) {
	t.Setenv("CI", "")

	// 1. HTTP mode with --ready-json: verify JSON readiness envelope, live RPC call, and clean shutdown.
	{
		ctx, cancel := context.WithCancel(context.Background())
		var out syncBuffer
		done := make(chan int, 1)
		go func() {
			done <- runServeCLIWithContext(
				ctx, "http", "127.0.0.1:0", true, true, true, false, "", nil,
				"", "", false, sim.PackLoadConfig{}, 4502, kernel.CadenceMonthly, "en", false, &out,
			)
		}()
		line := strings.TrimSpace(waitForLine(t, &out, `"ready":true`, 5*time.Second))
		var env sidecarReadyEnvelope
		if err := json.Unmarshal([]byte(line), &env); err != nil {
			cancel()
			t.Fatalf("unmarshal ready JSON %q: %v", line, err)
		}
		if !env.Ready || env.Mode != "http" || env.Addr == "" {
			cancel()
			t.Fatalf("unexpected ready envelope: %+v", env)
		}
		resp, err := http.Post("http://"+env.Addr+"/rpc", "application/json", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"session.hello","params":{}}`))
		if err != nil {
			cancel()
			t.Fatalf("POST /rpc: %v", err)
		}
		_ = resp.Body.Close()
		cancel()
		if code := <-done; code != 0 {
			t.Fatalf("http ready-json server exited %d", code)
		}
	}

	// 2. WS mode without --ready-json (human banner) and empty listenAddr fallback.
	{
		ctx, cancel := context.WithCancel(context.Background())
		var out syncBuffer
		done := make(chan int, 1)
		go func() {
			done <- runServeCLIWithContext(
				ctx, "ws", "127.0.0.1:0", true, true, false, false, "", nil,
				"", "", false, sim.PackLoadConfig{}, 4503, kernel.CadenceMonthly, "en", false, &out,
			)
		}()
		waitForLine(t, &out, "rpc server listening on", 5*time.Second)
		cancel()
		if code := <-done; code != 0 {
			t.Fatalf("ws server exited %d", code)
		}
	}

	// 3. Web mode with auto-browser opener hook (default ephemeral listenAddr, non-ready-json banner).
	{
		openedCh := make(chan string, 1)
		origOpener := defaultBrowserOpener
		defaultBrowserOpener = func(u string) error {
			openedCh <- u
			return nil
		}
		defer func() { defaultBrowserOpener = origOpener }()

		ctx, cancel := context.WithCancel(context.Background())
		var out syncBuffer
		done := make(chan int, 1)
		go func() {
			done <- runServeCLIWithContext(
				ctx, "web", "", false, false, false, false, "", nil,
				"", "", false, sim.PackLoadConfig{}, 4504, kernel.CadenceMonthly, "en", false, &out,
			)
		}()
		waitForLine(t, &out, "desktop companion GUI listening on", 5*time.Second)
		select {
		case gotURL := <-openedCh:
			if !strings.HasPrefix(gotURL, "http://127.0.0.1:") {
				t.Errorf("unexpected browser URL %q", gotURL)
			}
		case <-time.After(3 * time.Second):
			t.Error("timed out waiting for defaultBrowserOpener invocation")
		}
		cancel()
		if code := <-done; code != 0 {
			t.Fatalf("web companion server exited %d", code)
		}
	}

	// 4. Web mode with --ready-json and explicit --no-browser (listenAddr explicit=false with non-empty default).
	{
		ctx, cancel := context.WithCancel(context.Background())
		var out syncBuffer
		done := make(chan int, 1)
		go func() {
			done <- runServeCLIWithContext(
				ctx, "web", "127.0.0.1:7777", false, true, true, false, "", nil,
				"", "", false, sim.PackLoadConfig{}, 4505, kernel.CadenceMonthly, "en", false, &out,
			)
		}()
		waitForLine(t, &out, `"mode":"web"`, 5*time.Second)
		cancel()
		if code := <-done; code != 0 {
			t.Fatalf("web ready-json server exited %d", code)
		}
	}

	// 5. Invalid listen addresses return exit 1 cleanly for both http and web modes.
	var errOut bytes.Buffer
	if code := runServeCLIWithContext(
		context.Background(), "http", "127.0.0.1:99999", true, true, false, false, "", nil,
		"", "", false, sim.PackLoadConfig{}, 4506, kernel.CadenceMonthly, "en", false, &errOut,
	); code != 1 {
		t.Fatalf("expected exit 1 on invalid http port, got %d (%s)", code, errOut.String())
	}
	errOut.Reset()
	if code := runServeCLIWithContext(
		context.Background(), "web", "127.0.0.1:99999", true, true, false, false, "", nil,
		"", "", false, sim.PackLoadConfig{}, 4507, kernel.CadenceMonthly, "en", false, &errOut,
	); code != 1 {
		t.Fatalf("expected exit 1 on invalid web port, got %d (%s)", code, errOut.String())
	}
}
