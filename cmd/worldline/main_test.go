package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"worldline/internal/tui"
)

func TestRunVersionFlag(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	code := run([]string{"--version"}, &buf, nil)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if !strings.Contains(buf.String(), "worldline") {
		t.Fatalf("expected version banner, got %q", buf.String())
	}
}

func TestRunDefaultTUIHeadlessAndBatchFlags(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	launched := false
	stubLaunch := func(m *tui.Model) error {
		launched = m != nil && m.ShowLaunchFork && m.Lang == "ru"
		return nil
	}
	if code := run([]string{"--lang", "ru", "--ascii"}, &buf, stubLaunch); code != 0 || !launched {
		t.Fatalf("default TUI launch failed: code=%d launched=%v out=%q", code, launched, buf.String())
	}

	nerdLaunched := false
	logPath := t.TempDir() + "/debug.log"
	if code := run([]string{"--nerd-fonts", "--log-file", logPath}, &buf, func(m *tui.Model) error {
		nerdLaunched = m != nil && m.IconMode == tui.IconNerd && m.LogPath == logPath
		return nil
	}); code != 0 || !nerdLaunched {
		t.Fatalf("--nerd-fonts/--log-file launch failed: code=%d launched=%v", code, nerdLaunched)
	}

	// Propagates TUI error cleanly.
	if code := run(nil, &buf, func(_ *tui.Model) error { return errors.New("tty error") }); code != 1 {
		t.Fatalf("expected exit 1 on TUI error, got %d", code)
	}

	buf.Reset()
	if code := run([]string{"--headless-sim", "12", "--seed", "42", "--lang", "ru"}, &buf, nil); code != 0 || !strings.Contains(buf.String(), "ticks=12/12") {
		t.Fatalf("headless-sim failed: code=%d out=%q", code, buf.String())
	}

	buf.Reset()
	if code := run([]string{"--sim-batch", "3", "--ticks", "6", "--seed", "10"}, &buf, nil); code != 0 || !strings.Contains(buf.String(), "seeds=3") {
		t.Fatalf("sim-batch failed: code=%d out=%q", code, buf.String())
	}

	buf.Reset()
	if code := run([]string{"--cadence", "bogus"}, &buf, nil); code != 2 {
		t.Fatalf("expected exit code 2 for invalid cadence, got %d", code)
	}
}
