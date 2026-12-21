package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/tui"
)

func TestV200CLISubcommandPackcheckAndServeGuards(t *testing.T) {
	t.Parallel()

	// 1. birthseed packcheck on mod-starter (human output).
	var out bytes.Buffer
	modDir := filepath.Join("..", "..", "examples", "packs", "mod-starter")
	if code := run([]string{"packcheck", modDir}, &out, nil); code != 0 {
		t.Fatalf("packcheck mod-starter failed (code %d): %s", code, out.String())
	}
	if !strings.Contains(out.String(), "packcheck OK:") {
		t.Fatalf("expected packcheck OK summary, got %q", out.String())
	}

	// 2. birthseed packcheck --json on scifi-sol-starter.
	out.Reset()
	sciDir := filepath.Join("..", "..", "examples", "packs", "scifi-sol-starter")
	if code := run([]string{"packcheck", "--json", sciDir}, &out, nil); code != 0 {
		t.Fatalf("packcheck --json scifi-sol-starter failed (code %d): %s", code, out.String())
	}
	var rep map[string]any
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("packcheck --json invalid JSON: %v (%s)", err, out.String())
	}
	if okVal, _ := rep["ok"].(bool); !okVal || rep["reserve_currency"] != "credits" {
		t.Fatalf("unexpected packcheck json report: %+v", rep)
	}

	// 3. birthseed packcheck on nonexistent dir returns exit code 1.
	out.Reset()
	if code := run([]string{"packcheck", filepath.Join(t.TempDir(), "does-not-exist")}, &out, nil); code != 1 {
		t.Fatalf("expected exit 1 on missing pack dir, got %d", code)
	}

	// 4. --serve invalid mode and non-loopback bind guard return exit code 2.
	out.Reset()
	if code := run([]string{"--serve", "invalid"}, &out, nil); code != 2 {
		t.Fatalf("expected exit 2 on invalid --serve mode, got %d (%s)", code, out.String())
	}
	out.Reset()
	if code := run([]string{"--serve", "ws", "--listen", "0.0.0.0:9999"}, &out, nil); code != 2 {
		t.Fatalf("expected exit 2 on non-loopback without --allow-remote, got %d (%s)", code, out.String())
	}
	out.Reset()
	if code := run([]string{"--web", "--listen", "0.0.0.0:9999"}, &out, nil); code != 2 {
		t.Fatalf("expected exit 2 on --web non-loopback without --allow-remote, got %d (%s)", code, out.String())
	}

	// 5. --pack-dir launches TUI model with merged mod pack bundle.
	out.Reset()
	launched := false
	code := run([]string{"--no-config", "--data-dir", "off", "--log-file", "off", "--pack-dir", modDir}, &out, func(m *tui.Model) error {
		launched = true
		return nil
	})
	if code != 0 || !launched {
		t.Fatalf("expected --pack-dir launch success, got code=%d launched=%v out=%s", code, launched, out.String())
	}

	// 6. --auth-token-env rejects unset/empty env var with exit code 2, and writeReadyJSON formats valid envelope.
	out.Reset()
	if code := run([]string{"--serve", "ws", "--auth-token-env", "BIRTHSEED_TEST_UNSET_TOKEN_XYZ"}, &out, nil); code != 2 {
		t.Fatalf("expected exit 2 on unset --auth-token-env, got %d (%s)", code, out.String())
	}
	if !strings.Contains(out.String(), "unset or empty") {
		t.Fatalf("expected unset/empty env error, got %q", out.String())
	}

	out.Reset()
	writeReadyJSON(&out, "web", "127.0.0.1:45678")
	var readyEnv sidecarReadyEnvelope
	if err := json.Unmarshal(bytes.TrimSpace(out.Bytes()), &readyEnv); err != nil {
		t.Fatalf("writeReadyJSON invalid JSON: %v (%s)", err, out.String())
	}
	if !readyEnv.Ready || readyEnv.Mode != "web" || readyEnv.Addr != "127.0.0.1:45678" ||
		readyEnv.HTTPURL != "http://127.0.0.1:45678/" || readyEnv.WSURL != "ws://127.0.0.1:45678/ws" || readyEnv.WireVersion != 1 {
		t.Fatalf("unexpected sidecar ready envelope: %+v", readyEnv)
	}
}

func TestV280AuthTokenEnvValidResolution(t *testing.T) {
	t.Setenv("BIRTHSEED_TEST_TOKEN", "ephemeral-secret-256bit")
	var out bytes.Buffer
	// Invalid listen host still validates after resolving env token cleanly (no env error).
	if code := run([]string{"--serve", "ws", "--listen", "0.0.0.0:9999", "--auth-token-env", "BIRTHSEED_TEST_TOKEN"}, &out, nil); code != 2 {
		t.Fatalf("expected bind guard exit 2, got %d (%s)", code, out.String())
	}
	if strings.Contains(out.String(), "unset or empty") {
		t.Fatalf("expected valid env token resolution, got %q", out.String())
	}
}
