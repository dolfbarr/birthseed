package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/config"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func TestRunVersionFlag(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	code := run([]string{"--version"}, &buf, nil)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	want := "birthseed " + sim.SimVersion
	if !strings.Contains(buf.String(), want) {
		t.Fatalf("expected version banner %q, got %q", want, buf.String())
	}
}

func TestFormatVersionBannerWithBuildMetadata(t *testing.T) {
	origCommit, origDate := buildCommit, buildDate
	t.Cleanup(func() {
		buildCommit, buildDate = origCommit, origDate
	})

	buildCommit, buildDate = "dev", "unknown"
	if got, want := formatVersionBanner(), "birthseed "+sim.SimVersion; got != want {
		t.Fatalf("default banner = %q, want %q", got, want)
	}

	buildCommit, buildDate = "abc1234", "2026-12-20T00:00:00Z"
	want := "birthseed " + sim.SimVersion + " (abc1234 2026-12-20T00:00:00Z)"
	if got := formatVersionBanner(); got != want {
		t.Fatalf("injected banner = %q, want %q", got, want)
	}

	buildCommit, buildDate = "abc1234", ""
	wantCommitOnly := "birthseed " + sim.SimVersion + " (abc1234)"
	if got := formatVersionBanner(); got != wantCommitOnly {
		t.Fatalf("commit-only banner = %q, want %q", got, wantCommitOnly)
	}
}

func TestRunLicensesAndNoticesFlags(t *testing.T) {
	t.Parallel()

	for _, flagName := range []string{"--licenses", "--notices"} {
		var buf bytes.Buffer
		code := run([]string{flagName}, &buf, nil)
		if code != 0 {
			t.Fatalf("%s expected exit code 0, got %d", flagName, code)
		}
		out := buf.String()
		for _, want := range []string{
			"Repository License (LICENSE)",
			"End-User License Agreement (EULA.txt)",
			"Third-Party Software & Clean-Room Open-Data Notices (THIRD_PARTY_NOTICES.md)",
			"Offline Privacy Policy (PRIVACY.md)",
			"Apache License, Version 2.0",
			"BIRTHSEED END-USER LICENSE AGREEMENT",
		} {
			if !strings.Contains(out, want) {
				t.Fatalf("%s output missing %q", flagName, want)
			}
		}
	}
}

func TestRunDefaultTUIHeadlessAndBatchFlags(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	launched := false
	stubLaunch := func(m *tui.Model) error {
		launched = m != nil && m.HasModal("launch_fork") && m.Lang == "ru"
		return nil
	}
	if code := run([]string{"--no-config", "--lang", "ru", "--ascii"}, &buf, stubLaunch); code != 0 || !launched {
		t.Fatalf("default TUI launch failed: code=%d launched=%v out=%q", code, launched, buf.String())
	}

	nerdLaunched := false
	logPath := t.TempDir() + "/debug.log"
	if code := run([]string{"--no-config", "--nerd-fonts", "--log-file", logPath}, &buf, func(m *tui.Model) error {
		nerdLaunched = m != nil && m.IconMode == tui.IconNerd && m.LogPath == logPath
		return nil
	}); code != 0 || !nerdLaunched {
		t.Fatalf("--nerd-fonts/--log-file launch failed: code=%d launched=%v", code, nerdLaunched)
	}

	// Propagates TUI error cleanly.
	if code := run([]string{"--no-config"}, &buf, func(_ *tui.Model) error { return errors.New("tty error") }); code != 1 {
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
	if code := run([]string{"--no-config", "--cadence", "bogus"}, &buf, nil); code != 2 {
		t.Fatalf("expected exit code 2 for invalid cadence, got %d", code)
	}
	buf.Reset()
	if code := run([]string{"--no-config", "--currency", "doge"}, &buf, nil); code != 2 {
		t.Fatalf("expected exit code 2 for invalid currency, got %d", code)
	}
	buf.Reset()
	if code := run([]string{"--no-config", "--units", "cubits"}, &buf, nil); code != 2 {
		t.Fatalf("expected exit code 2 for invalid units, got %d", code)
	}

	// Interactive TUI without --seed draws fresh entropy seeds; explicit --seed 42 stays deterministic.
	var seed1, seed2, seedExplicit uint64
	if code := run([]string{"--no-config"}, &buf, func(m *tui.Model) error { seed1 = m.Seed; return nil }); code != 0 {
		t.Fatalf("interactive launch 1 failed: %d", code)
	}
	if code := run([]string{"--no-config"}, &buf, func(m *tui.Model) error { seed2 = m.Seed; return nil }); code != 0 {
		t.Fatalf("interactive launch 2 failed: %d", code)
	}
	if seed1 == 42 && seed2 == 42 {
		t.Fatalf("expected interactive TUI without --seed to draw entropy seed, got both 42")
	}
	if seed1 == seed2 {
		t.Fatalf("expected two interactive launches without --seed to differ, got both %d", seed1)
	}
	if code := run([]string{"--no-config", "--seed", "42"}, &buf, func(m *tui.Model) error { seedExplicit = m.Seed; return nil }); code != 0 || seedExplicit != 42 {
		t.Fatalf("expected explicit --seed 42 to remain 42, got code=%d seed=%d", code, seedExplicit)
	}
}

func TestConfigPrecedenceAndHeadlessIsolation(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	saved := config.Default()
	saved.Language = "ru"
	saved.DisplayCurrency = "eur"
	saved.MeasurementUnits = "imperial"
	saved.NerdFonts = true
	saved.DefaultCadence = "1m"
	saved.StorytellerPreset = "intense"
	saved.DefaultBirthRegion = "europe"
	saved.ProMarketsMode = true
	saved.AutoInvestMode = "index"
	saved.AutoInvestBasis = config.AutoInvestBasisCashSurplus
	saved.AutoInvestPct = 25
	saved.AutoInvestReserveMonths = 12
	saved.LogFileMode = "off"
	if err := config.Save(cfgPath, saved); err != nil {
		t.Fatalf("config.Save: %v", err)
	}

	// 1. --config loads all persisted defaults cleanly into TUI model.
	var buf bytes.Buffer
	var got *tui.Model
	code := run([]string{"--config", cfgPath, "--seed", "77"}, &buf, func(m *tui.Model) error {
		got = m
		return nil
	})
	if code != 0 || got == nil {
		t.Fatalf("launch with --config failed: code=%d out=%q", code, buf.String())
	}
	if got.Lang != "ru" || got.DisplayCurrency != "eur" || got.MeasurementUnits != "imperial" ||
		got.IconMode != tui.IconNerd || got.Engine.State.Clock.Cadence != kernel.CadenceMonthly ||
		got.StorytellerPreset != "intense" || got.DefaultBirthRegion != "europe" ||
		!got.ProMarketsMode || got.AutoInvestMode != 2 || got.AutoInvestBasis != config.AutoInvestBasisCashSurplus ||
		got.AutoInvestPct != 25 || got.AutoInvestReserveMonths != 12 || got.ConfigPath != cfgPath {
		t.Fatalf("loaded config mismatch: lang=%s ccy=%s units=%s icon=%v cad=%v preset=%s reg=%s pro=%v auto=%d/%s/%d/%d path=%q",
			got.Lang, got.DisplayCurrency, got.MeasurementUnits, got.IconMode,
			got.Engine.State.Clock.Cadence, got.StorytellerPreset, got.DefaultBirthRegion,
			got.ProMarketsMode, got.AutoInvestMode, got.AutoInvestBasis, got.AutoInvestPct, got.AutoInvestReserveMonths, got.ConfigPath)
	}

	// 2. Explicit CLI flags override config.yaml (CLI > config.yaml > defaults).
	got = nil
	code = run([]string{
		"--config", cfgPath,
		"--lang", "en",
		"--currency", "rub",
		"--units", "metric",
		"--cadence", "12m",
		"--ascii",
		"--seed", "77",
	}, &buf, func(m *tui.Model) error {
		got = m
		return nil
	})
	if code != 0 || got == nil {
		t.Fatalf("launch with CLI overrides failed: code=%d out=%q", code, buf.String())
	}
	if got.Lang != "en" || got.DisplayCurrency != "rub" || got.MeasurementUnits != "metric" ||
		got.IconMode != tui.IconASCII || got.Engine.State.Clock.Cadence != kernel.CadenceYearly {
		t.Fatalf("CLI override failed: lang=%s ccy=%s units=%s icon=%v cad=%v",
			got.Lang, got.DisplayCurrency, got.MeasurementUnits, got.IconMode, got.Engine.State.Clock.Cadence)
	}
	// Non-overridden config fields remain preserved from config.yaml!
	if got.StorytellerPreset != "intense" || got.DefaultBirthRegion != "europe" || !got.ProMarketsMode || got.AutoInvestMode != 2 {
		t.Fatalf("non-overridden config fields lost: preset=%s reg=%s pro=%v auto=%d",
			got.StorytellerPreset, got.DefaultBirthRegion, got.ProMarketsMode, got.AutoInvestMode)
	}

	// 3. --no-config ignores disk config and clears ConfigPath so [F2] never writes to disk.
	got = nil
	code = run([]string{"--config", cfgPath, "--no-config", "--seed", "77"}, &buf, func(m *tui.Model) error {
		got = m
		return nil
	})
	if code != 0 || got == nil {
		t.Fatalf("launch with --no-config failed: code=%d out=%q", code, buf.String())
	}
	if got.Lang != "en" || got.DisplayCurrency != "local" || got.MeasurementUnits != "metric" || got.ConfigPath != "" {
		t.Fatalf("--no-config did not isolate defaults: lang=%s ccy=%s units=%s path=%q",
			got.Lang, got.DisplayCurrency, got.MeasurementUnits, got.ConfigPath)
	}

	// 4. Corrupt YAML falls back safely to defaults with a non-fatal warning notice.
	badPath := filepath.Join(dir, "corrupt.yaml")
	if err := os.WriteFile(badPath, []byte("language: [broken\n"), 0o600); err != nil {
		t.Fatalf("write corrupt yaml: %v", err)
	}
	got = nil
	code = run([]string{"--config", badPath, "--seed", "77"}, &buf, func(m *tui.Model) error {
		got = m
		return nil
	})
	if code != 0 || got == nil {
		t.Fatalf("launch with corrupt config should not fail: code=%d out=%q", code, buf.String())
	}
	if got.Lang != "en" || got.ConfigWarning == "" {
		t.Fatalf("expected fallback to en + ConfigWarning on corrupt YAML, got lang=%s warn=%q", got.Lang, got.ConfigWarning)
	}

	// 5. Headless simulation ignores disk config unless --config is explicitly passed.
	buf.Reset()
	code = run([]string{"--headless-sim", "6", "--seed", "42"}, &buf, nil)
	if code != 0 || !strings.Contains(buf.String(), "lang=en") {
		t.Fatalf("expected headless default lang=en without --config, got code=%d out=%q", code, buf.String())
	}
	buf.Reset()
	code = run([]string{"--headless-sim", "6", "--seed", "42", "--config", cfgPath}, &buf, nil)
	if code != 0 || !strings.Contains(buf.String(), "lang=ru") {
		t.Fatalf("expected headless explicit --config to load lang=ru, got code=%d out=%q", code, buf.String())
	}
	buf.Reset()
	code = run([]string{"--headless-sim", "6", "--seed", "42", "--config", badPath}, &buf, nil)
	if code != 0 || !strings.Contains(buf.String(), "warning:") {
		t.Fatalf("expected headless corrupt --config warning, got code=%d out=%q", code, buf.String())
	}

	// 6. AutoInvestMode string mapping covers all options cleanly.
	if autoInvestModeToInt("bonds") != 1 || autoInvestModeToInt("index") != 2 || autoInvestModeToInt("tech") != 3 || autoInvestModeToInt("balanced_50_50") != 4 || autoInvestModeToInt("off") != 0 {
		t.Fatal("autoInvestModeToInt mapping mismatch")
	}
}

func TestRunDefaultRunLoggerCreatesLatestLogOnNilLauncher(t *testing.T) {
	xdgData := t.TempDir()
	t.Setenv("XDG_DATA_HOME", xdgData)

	origLauncher := defaultTUILauncher
	t.Cleanup(func() { defaultTUILauncher = origLauncher })

	var capturedLogPath string
	var capturedHasRunLog bool
	defaultTUILauncher = func(m *tui.Model) error {
		if m != nil {
			capturedLogPath = m.LogPath
			capturedHasRunLog = m.RunLog != nil
			if m.Engine != nil {
				_ = m.Engine.CloseRunLogger()
			}
		}
		return nil
	}

	var buf bytes.Buffer
	code := run([]string{"--no-config", "--seed", "99"}, &buf, nil)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d out=%q", code, buf.String())
	}
	wantLog := filepath.Join(xdgData, "birthseed", "logs", "latest.log")
	if !capturedHasRunLog || capturedLogPath != wantLog {
		t.Fatalf("expected active default RunLogger at %q (hasRunLog=%v), got %q", wantLog, capturedHasRunLog, capturedLogPath)
	}
	raw, err := os.ReadFile(wantLog)
	if err != nil {
		t.Fatalf("expected latest.log file at %q: %v", wantLog, err)
	}
	content := string(raw)
	if !strings.Contains(content, "[START]") || !strings.Contains(content, "seed=99") {
		t.Fatalf("expected [START] seed=99 banner in latest.log, got:\n%s", content)
	}
}

func TestRunHeadlessExportBiographyFormatsAndErrors(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	var buf bytes.Buffer

	// Invalid format -> exit code 2
	if code := run([]string{"--no-config", "--export-bio-format", "docx"}, &buf, nil); code != 2 {
		t.Fatalf("expected exit 2 for unsupported bio format, got %d out=%q", code, buf.String())
	}

	// Explicit Markdown file path
	mdPath := filepath.Join(tmp, "custom_bio.md")
	buf.Reset()
	if code := run([]string{"--headless-sim", "24", "--seed", "77", "--lang", "en", "--export-bio", mdPath, "--export-bio-format", "md"}, &buf, nil); code != 0 {
		t.Fatalf("headless --export-bio md failed: code=%d out=%q", code, buf.String())
	}
	mdBytes, err := os.ReadFile(mdPath)
	if err != nil || !strings.Contains(string(mdBytes), "## Chapter") {
		t.Fatalf("unexpected exported MD bio: err=%v len=%d", err, len(mdBytes))
	}

	// Directory destination + HTML + RU
	htmlDir := filepath.Join(tmp, "bios_html")
	if err := os.MkdirAll(htmlDir, 0o750); err != nil {
		t.Fatalf("mkdir htmlDir: %v", err)
	}
	buf.Reset()
	if code := run([]string{"--headless-sim", "24", "--seed", "77", "--lang", "ru", "--export-bio", htmlDir, "--export-bio-format", "html"}, &buf, nil); code != 0 {
		t.Fatalf("headless --export-bio html dir failed: code=%d out=%q", code, buf.String())
	}
	if !strings.Contains(buf.String(), "biography exported:") || !strings.Contains(buf.String(), "_ru.html") {
		t.Fatalf("expected SafeBiographyFilename HTML path in output: %q", buf.String())
	}

	// Trailing-separator directory + JSON
	jsonDir := filepath.Join(tmp, "bios_json") + string(filepath.Separator)
	buf.Reset()
	if code := run([]string{"--headless-sim", "24", "--seed", "77", "--lang", "en", "--export-bio", jsonDir, "--export-bio-format", "json"}, &buf, nil); code != 0 {
		t.Fatalf("headless --export-bio json failed: code=%d out=%q", code, buf.String())
	}
	entries, err := os.ReadDir(filepath.Join(tmp, "bios_json"))
	if err != nil || len(entries) != 1 || !strings.HasSuffix(entries[0].Name(), ".json") {
		t.Fatalf("expected 1 json export file, got entries=%+v err=%v", entries, err)
	}
}

func TestRunDataDirPersistenceAndDisableFlag(t *testing.T) {
	t.Parallel()

	dataDir := t.TempDir()
	var buf bytes.Buffer
	var hasStore bool
	var dbPath string
	code := run([]string{"--no-config", "--seed", "77", "--data-dir", dataDir}, &buf, func(m *tui.Model) error {
		hasStore = m != nil && m.TimelineStore != nil
		if hasStore {
			dbPath = m.TimelineStore.DBPath()
		}
		return nil
	})
	if code != 0 || !hasStore {
		t.Fatalf("expected --data-dir to attach TimelineStore cleanly: code=%d hasStore=%v out=%q", code, hasStore, buf.String())
	}
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("expected timelines.sqlite on disk at %q: %v", dbPath, err)
	}

	offHasStore := true
	buf.Reset()
	code = run([]string{"--no-config", "--seed", "77", "--data-dir", "off"}, &buf, func(m *tui.Model) error {
		offHasStore = m != nil && m.TimelineStore != nil
		return nil
	})
	if code != 0 || offHasStore {
		t.Fatalf("expected --data-dir off to disable TimelineStore: code=%d hasStore=%v", code, offHasStore)
	}
}

func TestRunAccessibilityFlagsMouseAndNonTTYGuard(t *testing.T) {
	var buf bytes.Buffer

	// Invalid enum flags fail loud with exit code 2.
	if code := run([]string{"--no-config", "--color-mode", "neon"}, &buf, nil); code != 2 {
		t.Fatalf("expected exit 2 for invalid --color-mode, got %d", code)
	}
	buf.Reset()
	if code := run([]string{"--no-config", "--theme", "sepia"}, &buf, nil); code != 2 {
		t.Fatalf("expected exit 2 for invalid --theme, got %d", code)
	}

	// Valid accessibility flags propagate into tui.Model and ProgramOptions.
	var got *tui.Model
	buf.Reset()
	code := run([]string{"--no-config", "--seed", "42", "--color-mode", "colorblind_okabe_ito", "--theme", "light", "--no-mouse"}, &buf, func(m *tui.Model) error {
		got = m
		return nil
	})
	if code != 0 || got == nil {
		t.Fatalf("accessibility launch failed: code=%d out=%q", code, buf.String())
	}
	if string(got.ColorMode) != "colorblind_okabe_ito" || string(got.ColorPolarity) != "light" || got.MouseEnabled {
		t.Fatalf("expected accessibility options propagated, got mode=%q pol=%q mouse=%v", got.ColorMode, got.ColorPolarity, got.MouseEnabled)
	}
	if opts := buildProgramOptions(got, true); len(opts) != 1 {
		t.Fatalf("expected --no-mouse to emit 1 program option (alt-screen only), got %d", len(opts))
	}
	got.MouseEnabled = true
	if opts := buildProgramOptions(got, true); len(opts) != 2 {
		t.Fatalf("expected enabled mouse on TTY to emit 2 program options, got %d", len(opts))
	}
	if opts := buildProgramOptions(got, false); len(opts) != 1 {
		t.Fatalf("expected non-TTY to disable mouse option even when MouseEnabled=true, got %d", len(opts))
	}

	// Non-TTY guard returns explicit diagnostic error pointing to --headless-sim or --sim-batch.
	origTTY := isInteractiveTTY
	t.Cleanup(func() { isInteractiveTTY = origTTY })
	isInteractiveTTY = func() bool { return false }
	err := runBubbleTea(got)
	if err == nil || !strings.Contains(err.Error(), "--headless-sim") {
		t.Fatalf("expected explicit non-TTY diagnostic error mentioning --headless-sim, got %v", err)
	}
}

func TestRunCLIPathSanitizationAndLegacyConfigFallback(t *testing.T) {
	for _, tc := range [][]string{
		{"--config", "../escape.yaml"},
		{"--config", "/tmp/bad\x00cfg.yaml"},
		{"--log-file", "../logs/escape.log"},
		{"--log-file", "/tmp/bad\nline.log"},
		{"--data-dir", "../state"},
		{"--headless-sim", "4", "--export-bio", "../bio.md"},
		{"--headless-sim", "4", "--export-bio", "/tmp/bad\x7fbio.md"},
	} {
		var buf bytes.Buffer
		if code := run(tc, &buf, nil); code != 2 {
			t.Fatalf("expected exit 2 for unsafe path args %v, got %d out=%q", tc, code, buf.String())
		}
	}

	// Read-only legacy ~/.config/worldline/config.yaml fallback when birthseed config is missing.
	xdgCfg := t.TempDir()
	xdgData := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdgCfg)
	t.Setenv("XDG_DATA_HOME", xdgData)

	legacyCfgPath := filepath.Join(xdgCfg, "worldline", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(legacyCfgPath), 0o750); err != nil {
		t.Fatalf("mkdir legacy cfg: %v", err)
	}
	legacyBody := "schema_version: 2\nlanguage: ru\nlog_file_mode: off\n"
	if err := os.WriteFile(legacyCfgPath, []byte(legacyBody), 0o600); err != nil {
		t.Fatalf("write legacy cfg: %v", err)
	}

	var buf bytes.Buffer
	var got *tui.Model
	code := run([]string{"--seed", "55", "--data-dir", "off"}, &buf, func(m *tui.Model) error {
		got = m
		return nil
	})
	if code != 0 || got == nil {
		t.Fatalf("legacy XDG fallback launch failed: code=%d out=%q", code, buf.String())
	}
	wantPrimary := filepath.Join(xdgCfg, "birthseed", "config.yaml")
	if got.Lang != "ru" || got.ConfigPath != wantPrimary {
		t.Fatalf("expected lang=ru from legacy fallback and ConfigPath=%q, got lang=%s path=%q", wantPrimary, got.Lang, got.ConfigPath)
	}
	if _, statErr := os.Stat(wantPrimary); !os.IsNotExist(statErr) {
		t.Fatalf("fallback read must not create primary config yet")
	}
	if rawAfter, _ := os.ReadFile(legacyCfgPath); string(rawAfter) != legacyBody {
		t.Fatalf("legacy config was modified on disk: %q", string(rawAfter))
	}
}

func TestRunV160ScenarioQuickStartIronmanEvolvedFlags(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	if code := run([]string{"--no-config", "--quick-start", "invalid_preset"}, &buf, nil); code != 2 {
		t.Fatalf("expected exit 2 on invalid --quick-start, got %d", code)
	}
	buf.Reset()
	if code := run([]string{"--no-config", "--evolve-to-year", "1999"}, &buf, nil); code != 2 {
		t.Fatalf("expected exit 2 on invalid --evolve-to-year, got %d", code)
	}
	buf.Reset()
	if code := run([]string{"--headless-sim=12", "--scenario=refugee_to_founder", "--ironman", "--no-config", "--log-file=off"}, &buf, nil); code != 0 {
		t.Fatalf("headless scenario+ironman failed: code=%d out=%q", code, buf.String())
	}
	buf.Reset()
	if code := run([]string{"--headless-sim=6", "--quick-start=age35_mid_family", "--no-config", "--log-file=off"}, &buf, nil); code != 0 {
		t.Fatalf("headless quick-start failed: code=%d out=%q", code, buf.String())
	}
	buf.Reset()
	if code := run([]string{"--headless-sim=3", "--evolve-to-year=2027", "--quick-start=age25_early_career", "--no-config", "--log-file=off"}, &buf, nil); code != 0 {
		t.Fatalf("headless evolve-to-year failed: code=%d out=%q", code, buf.String())
	}
}
