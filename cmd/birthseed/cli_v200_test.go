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
}
