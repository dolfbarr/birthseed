package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func TestV450CLISubcommandsPackChallengeReplayAndFlags(t *testing.T) {
	tmp := t.TempDir()
	var buf bytes.Buffer

	// 1. Subcommand dispatch via run(): challenge (current week, --code, bad flag), pack (missing/unknown), packcheck (bad flag, --base, --json failure).
	if code := run([]string{"challenge"}, &buf, nil); code != 0 || !strings.Contains(buf.String(), "Challenge:") {
		t.Fatalf("run(challenge) code=%d out=%s", code, buf.String())
	}
	buf.Reset()
	if code := runChallengeCLI([]string{"--bad-flag"}, &buf); code != 2 {
		t.Fatalf("challenge bad flag code=%d, want 2", code)
	}
	if _, _, err := parseISOWeekArg("2026-01"); err == nil {
		t.Fatal("parseISOWeekArg without W should fail")
	}

	// Challenge code with scenario & region prints Scenario and Region lines + works with --challenge-code in run().
	specWithRegion := sim.ChallengeSpec{
		Version:     1,
		Seed:        45077,
		ScenarioID:  "refugee_to_founder",
		BirthRegion: "europe",
		Ironman:     true,
	}
	codeStr := sim.EncodeChallengeCode(specWithRegion)
	buf.Reset()
	if code := runChallengeCLI([]string{"--code", codeStr}, &buf); code != 0 ||
		!strings.Contains(buf.String(), "Scenario:") || !strings.Contains(buf.String(), "Region:") {
		t.Fatalf("runChallengeCLI(--code) code=%d out=%s", code, buf.String())
	}
	buf.Reset()
	if code := run([]string{"--challenge-code", codeStr, "--headless-sim", "1"}, &buf, nil); code != 0 {
		t.Fatalf("run(--challenge-code valid) code=%d out=%s", code, buf.String())
	}
	buf.Reset()
	if code := run([]string{"--challenge-code", "NOT-A-CODE", "--headless-sim", "1"}, &buf, nil); code != 2 {
		t.Fatalf("run(--challenge-code invalid) code=%d, want 2", code)
	}

	// Pack subcommand edge cases.
	buf.Reset()
	if code := runPackCLI(nil, &buf); code != 2 {
		t.Fatalf("pack with no args code=%d, want 2", code)
	}
	buf.Reset()
	if code := runPackCLI([]string{"unknown-sub"}, &buf); code != 2 {
		t.Fatalf("pack unknown subcommand code=%d, want 2", code)
	}
	buf.Reset()
	if code := runPackInitCLI([]string{"--bad-flag"}, &buf); code != 2 {
		t.Fatalf("pack init bad flag code=%d, want 2", code)
	}
	buf.Reset()
	if code := runPackInitCLI(nil, &buf); code != 2 {
		t.Fatalf("pack init missing ID code=%d, want 2", code)
	}
	// Scenario pack scaffold exercises res.Kind == "scenario" (baseEmb = ["core"]) and reorderFlagsFirst with --flag=val.
	scenDir := filepath.Join(tmp, "my-scen")
	buf.Reset()
	if code := runPackInitCLI([]string{"my-scen", "--kind=scenario", "--dir", scenDir}, &buf); code != 0 {
		t.Fatalf("pack init scenario code=%d out=%s", code, buf.String())
	}
	// Re-running without --force on non-empty dir fails with exit 2.
	buf.Reset()
	if code := runPackInitCLI([]string{"my-scen", "--kind=scenario", "--dir", scenDir}, &buf); code != 2 {
		t.Fatalf("pack init existing dir without --force code=%d, want 2", code)
	}

	// Packcheck edge cases: bad flag, --base=core,modern-2026, --json failure on nonexistent dir.
	buf.Reset()
	if code := runPackcheckCLI([]string{"--bad-flag"}, &buf); code != 2 {
		t.Fatalf("packcheck bad flag code=%d, want 2", code)
	}
	buf.Reset()
	if code := runPackcheckCLI([]string{"--base=core,modern-2026"}, &buf); code != 0 {
		t.Fatalf("packcheck --base code=%d out=%s", code, buf.String())
	}
	buf.Reset()
	if code := runPackcheckCLI([]string{"--json", filepath.Join(tmp, "no-such-pack")}, &buf); code != 1 {
		t.Fatalf("packcheck --json invalid dir code=%d, want 1", code)
	}

	// Export-replay and verify-replay error paths.
	buf.Reset()
	if code := runExportReplayCLI([]string{"--bad-flag"}, &buf); code != 2 {
		t.Fatalf("export-replay bad flag code=%d, want 2", code)
	}
	buf.Reset()
	if code := runExportReplayCLI([]string{"--data-dir", tmp}, &buf); code != 2 {
		t.Fatalf("export-replay missing --out code=%d, want 2", code)
	}
	blocker := filepath.Join(tmp, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("write blocker: %v", err)
	}
	buf.Reset()
	if code := runExportReplayCLI([]string{"--data-dir", blocker, "--out", filepath.Join(tmp, "r.json")}, &buf); code != 1 {
		t.Fatalf("export-replay bad data-dir code=%d, want 1", code)
	}
	emptyDataDir := filepath.Join(tmp, "empty-archive")
	buf.Reset()
	if code := runExportReplayCLI([]string{"--data-dir", emptyDataDir, "--out", filepath.Join(tmp, "r.json")}, &buf); code != 1 {
		t.Fatalf("export-replay empty archive code=%d, want 1", code)
	}
	// Seed a timeline then test missing timeline ID and unwritable output path.
	archDir := filepath.Join(tmp, "seeded-archive")
	arch, err := sim.OpenTimelineArchive(context.Background(), archDir)
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	eng, err := sim.NewModernEngine(45011, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	snap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	if err := arch.CreateTimeline(context.Background(), sim.TimelineMeta{
		ID: "main", Name: "Main", Seed: 45011, PackSimHash: eng.Bundle.SimPackHash(), Packs: eng.Bundle.Order,
	}, snap); err != nil {
		t.Fatalf("CreateTimeline: %v", err)
	}
	_ = arch.Close()

	buf.Reset()
	if code := runExportReplayCLI([]string{"--data-dir", archDir, "--timeline", "nonexistent", "--out", filepath.Join(tmp, "r.json")}, &buf); code != 1 {
		t.Fatalf("export-replay missing timeline code=%d, want 1", code)
	}
	dirAsFile := filepath.Join(tmp, "out-dir")
	if err := os.MkdirAll(dirAsFile, 0o750); err != nil {
		t.Fatalf("mkdir out-dir: %v", err)
	}
	buf.Reset()
	if code := runExportReplayCLI([]string{"--data-dir", archDir, "--out", dirAsFile}, &buf); code != 1 {
		t.Fatalf("export-replay unwritable out code=%d, want 1", code)
	}

	// Verify-replay error paths: bad flag, missing file, tampered replay text output.
	buf.Reset()
	if code := runVerifyReplayCLI([]string{"--bad-flag"}, &buf); code != 2 {
		t.Fatalf("verify-replay bad flag code=%d, want 2", code)
	}
	buf.Reset()
	if code := runVerifyReplayCLI([]string{filepath.Join(tmp, "missing-replay.json")}, &buf); code != 2 {
		t.Fatalf("verify-replay missing file code=%d, want 2", code)
	}
	validReplay := filepath.Join(tmp, "valid-replay.json")
	buf.Reset()
	if code := runExportReplayCLI([]string{"--data-dir", archDir, "--out", validReplay}, &buf); code != 0 {
		t.Fatalf("export valid replay failed: %d %s", code, buf.String())
	}
	rawRep, err := os.ReadFile(validReplay)
	if err != nil {
		t.Fatalf("read valid replay: %v", err)
	}
	tampered := filepath.Join(tmp, "tampered-replay.json")
	tamperedBody := strings.Replace(string(rawRep), `"state_sha256": "`, `"state_sha256": "deadbeef`, 1)
	if err := os.WriteFile(tampered, []byte(tamperedBody), 0o600); err != nil {
		t.Fatalf("write tampered replay: %v", err)
	}
	buf.Reset()
	if code := runVerifyReplayCLI([]string{tampered}, &buf); code != 1 || !strings.Contains(buf.String(), "VERIFICATION FAILED:") {
		t.Fatalf("verify-replay tampered text output code=%d out=%s", code, buf.String())
	}
}

func TestV450MainRunHeadlessBioBatchAndHelpers(t *testing.T) {
	tmp := t.TempDir()
	var buf bytes.Buffer

	// 1. --notices alias, invalid --birth-era, BIRTHSEED_WORKSHOP_DIRS env, LoadNewerSchema config warning.
	if code := run([]string{"--notices"}, &buf, nil); code != 0 || len(buf.String()) == 0 {
		t.Fatalf("run(--notices) code=%d len=%d", code, buf.Len())
	}
	buf.Reset()
	if code := run([]string{"--birth-era", "1900"}, &buf, nil); code != 2 {
		t.Fatalf("run(--birth-era 1900) code=%d, want 2", code)
	}

	newerCfg := filepath.Join(tmp, "newer.yaml")
	if err := os.WriteFile(newerCfg, []byte("schema_version: 9999\nlanguage: en\n"), 0o600); err != nil {
		t.Fatalf("write newer cfg: %v", err)
	}
	buf.Reset()
	if code := run([]string{"--config", newerCfg, "--headless-sim", "1"}, &buf, nil); code != 0 || !strings.Contains(buf.String(), "newer schema") {
		t.Fatalf("run(--config newer) code=%d out=%s", code, buf.String())
	}

	// BIRTHSEED_WORKSHOP_DIRS + headless custom pack (playable & non-playable & error).
	modDir := filepath.Join(tmp, "ws-mod")
	buf.Reset()
	if code := runPackInitCLI([]string{"ws-mod", "--kind", "mod", "--dir", modDir}, &buf); code != 0 {
		t.Fatalf("pack init ws-mod failed: %d %s", code, buf.String())
	}
	t.Setenv("BIRTHSEED_WORKSHOP_DIRS", modDir)
	buf.Reset()
	if code := run([]string{"--headless-sim", "1", "--seed", "45020"}, &buf, nil); code != 0 {
		t.Fatalf("run(workshop dir headless non-playable) code=%d out=%s", code, buf.String())
	}
	buf.Reset()
	if code := run([]string{"--headless-sim", "1", "--seed", "45021", "--ironman"}, &buf, nil); code != 0 {
		t.Fatalf("run(workshop dir headless playable) code=%d out=%s", code, buf.String())
	}
	// --evolve-to-year with custom pack exercises evolveToYear > 2026 + hasCustomPacks.
	buf.Reset()
	if code := run([]string{"--headless-sim", "1", "--seed", "45022", "--evolve-to-year", "2027"}, &buf, nil); code != 0 {
		t.Fatalf("run(--evolve-to-year 2027 custom pack) code=%d out=%s", code, buf.String())
	}
	// Unset workshop dir and verify --evolve-to-year without custom packs.
	t.Setenv("BIRTHSEED_WORKSHOP_DIRS", "")
	buf.Reset()
	if code := run([]string{"--headless-sim", "1", "--seed", "45023", "--evolve-to-year", "2027"}, &buf, nil); code != 0 {
		t.Fatalf("run(--evolve-to-year 2027 builtin) code=%d out=%s", code, buf.String())
	}
	// Bad --pack-dir fails engine init in headless and TUI modes.
	buf.Reset()
	if code := run([]string{"--headless-sim", "1", "--pack-dir", filepath.Join(tmp, "missing-pack")}, &buf, nil); code != 1 {
		t.Fatalf("run(headless bad pack) code=%d, want 1", code)
	}
	buf.Reset()
	if code := run([]string{"--no-config", "--pack-dir", filepath.Join(tmp, "missing-pack")}, &buf, nil); code != 1 {
		t.Fatalf("run(tui bad pack) code=%d, want 1", code)
	}

	// Explicit --data-dir pointing to an existing regular file fails with exit 1; bad --log-file warns and proceeds.
	blocker := filepath.Join(tmp, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("write blocker: %v", err)
	}
	noopLauncher := func(_ *tui.Model) error { return nil }
	buf.Reset()
	if code := run([]string{"--no-config", "--data-dir", blocker}, &buf, noopLauncher); code != 1 {
		t.Fatalf("run(--data-dir file) code=%d, want 1", code)
	}
	buf.Reset()
	if code := run([]string{"--no-config", "--log-file", filepath.Join(blocker, "sub", "run.log")}, &buf, noopLauncher); code != 0 ||
		!strings.Contains(buf.String(), "warning: failed to open log file") {
		t.Fatalf("run(unwritable --log-file) code=%d out=%s", code, buf.String())
	}

	// Config with unsafe log_file_mode triggers warning; --log-file empty string hits else branch.
	unsafeLogCfg := filepath.Join(tmp, "unsafe_log.yaml")
	if err := os.WriteFile(unsafeLogCfg, []byte("schema_version: 2\nlanguage: en\nlog_file_mode: ../escape.log\n"), 0o600); err != nil {
		t.Fatalf("write unsafeLogCfg: %v", err)
	}
	buf.Reset()
	if code := run([]string{"--config", unsafeLogCfg}, &buf, noopLauncher); code != 0 ||
		!strings.Contains(buf.String(), "warning: ignoring unsafe log-file path") {
		t.Fatalf("run(unsafe log_file_mode in config) code=%d out=%s", code, buf.String())
	}
	buf.Reset()
	if code := run([]string{"--no-config", "--log-file", ""}, &buf, noopLauncher); code != 0 {
		t.Fatalf("run(--log-file empty) code=%d out=%s", code, buf.String())
	}

	// Config with pack_dirs + enabled_pack_ids hits cfg.PackDirs / cfg.EnabledPackIDs fallback branches.
	packCfgFile := filepath.Join(tmp, "pack_cfg.yaml")
	if err := os.WriteFile(packCfgFile, []byte("schema_version: 2\nlanguage: en\npack_dirs:\n  - "+modDir+"\nenabled_pack_ids:\n  - core\n  - modern-2026\n  - ws-mod\n"), 0o600); err != nil {
		t.Fatalf("write packCfgFile: %v", err)
	}
	buf.Reset()
	if code := run([]string{"--config", packCfgFile, "--headless-sim", "1"}, &buf, nil); code != 0 {
		t.Fatalf("run(config pack_dirs+enabled_pack_ids) code=%d out=%s", code, buf.String())
	}

	// writeBiographyAtomic edge paths: "auto" (in temp wd), trailing slash dir, unwritable dir, rename onto non-empty dir.
	t.Chdir(tmp)
	if p, err := writeBiographyAtomic("auto", "life.md", []byte("# Bio\n")); err != nil || !strings.HasSuffix(p, "life.md") {
		t.Fatalf("writeBiographyAtomic(auto) p=%q err=%v", p, err)
	}
	slashDir := filepath.Join(tmp, "bio-slash") + string(filepath.Separator)
	if p, err := writeBiographyAtomic(slashDir, "life2.md", []byte("# Bio2\n")); err != nil || !strings.HasSuffix(p, "life2.md") {
		t.Fatalf("writeBiographyAtomic(slashDir) p=%q err=%v", p, err)
	}
	if _, err := writeBiographyAtomic(filepath.Join(blocker, "sub", "life.md"), "life.md", []byte("x")); err == nil {
		t.Fatal("expected mkdir error from writeBiographyAtomic")
	}
	nonEmptyDir := filepath.Join(tmp, "nonempty-target")
	if err := os.MkdirAll(nonEmptyDir, 0o750); err != nil {
		t.Fatalf("mkdir nonempty: %v", err)
	}
	if err := os.WriteFile(filepath.Join(nonEmptyDir, "keep"), []byte("1"), 0o600); err != nil {
		t.Fatalf("write keep: %v", err)
	}
	// Passing a target path whose file slot is a non-empty directory triggers os.Rename error + cleanup.
	// Note: writeBiographyAtomic joins defName if target is an existing dir, so make defName point to an existing non-empty subdir.
	if err := os.MkdirAll(filepath.Join(nonEmptyDir, "sub.md"), 0o750); err != nil {
		t.Fatalf("mkdir sub.md: %v", err)
	}
	if err := os.WriteFile(filepath.Join(nonEmptyDir, "sub.md", "file"), []byte("1"), 0o600); err != nil {
		t.Fatalf("write sub.md/file: %v", err)
	}
	if _, err := writeBiographyAtomic(nonEmptyDir, "sub.md", []byte("x")); err == nil {
		t.Fatal("expected rename error when destination is a non-empty directory")
	}
	// CreateTemp failure in read-only directory.
	roDir := filepath.Join(tmp, "ro-dir")
	if err := os.MkdirAll(roDir, 0o500); err != nil {
		t.Fatalf("mkdir ro-dir: %v", err)
	}
	defer func() { _ = os.Chmod(roDir, 0o750) }()
	if _, err := writeBiographyAtomic(filepath.Join(roDir, "bio.md"), "bio.md", []byte("x")); err == nil {
		t.Fatal("expected CreateTemp error in read-only directory")
	}
	buf.Reset()
	if code := run([]string{"--headless-sim", "1", "--export-bio", filepath.Join(blocker, "sub", "life.md")}, &buf, nil); code != 1 {
		t.Fatalf("headless --export-bio write error code=%d, want 1", code)
	}

	// openSystemBrowser with empty PATH fails safely without launching any browser process.
	t.Setenv("PATH", "")
	if err := openSystemBrowser("http://127.0.0.1:1/"); err == nil {
		t.Fatal("expected openSystemBrowser error with empty PATH")
	}

	// sanitizeCLIPath empty string, defaultIsInteractiveTTY, prepareConsole.
	if _, err := sanitizeCLIPath("   "); err == nil {
		t.Fatal("sanitizeCLIPath(whitespace) should fail")
	}
	_ = defaultIsInteractiveTTY()
	prepareConsole()
}
