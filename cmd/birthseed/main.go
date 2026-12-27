package main

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"birthseed"
	"birthseed/internal/config"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

type tuiLauncher func(m *tui.Model) error

var (
	buildCommit                    = "dev"
	buildDate                      = "unknown"
	defaultTUILauncher tuiLauncher = runBubbleTea
	isInteractiveTTY   func() bool = defaultIsInteractiveTTY
)

func formatVersionBanner() string {
	if buildCommit == "" || buildCommit == "dev" {
		return fmt.Sprintf("birthseed %s", sim.SimVersion)
	}
	if buildDate == "" || buildDate == "unknown" {
		return fmt.Sprintf("birthseed %s (%s)", sim.SimVersion, buildCommit)
	}
	return fmt.Sprintf("birthseed %s (%s %s)", sim.SimVersion, buildCommit, buildDate)
}

func defaultIsInteractiveTTY() bool {
	inInfo, err1 := os.Stdin.Stat()
	outInfo, err2 := os.Stdout.Stat()
	if err1 != nil || err2 != nil {
		return false
	}
	return (inInfo.Mode()&os.ModeCharDevice) != 0 && (outInfo.Mode()&os.ModeCharDevice) != 0
}

func run(args []string, out io.Writer, launcher tuiLauncher) int {
	if len(args) > 0 && args[0] == "packcheck" {
		return runPackcheckCLI(args[1:], out)
	}
	if len(args) > 0 && args[0] == "pack" {
		return runPackCLI(args[1:], out)
	}
	if len(args) > 0 && args[0] == "challenge" {
		return runChallengeCLI(args[1:], out)
	}
	if len(args) > 0 && args[0] == "export-replay" {
		return runExportReplayCLI(args[1:], out)
	}
	if len(args) > 0 && args[0] == "verify-replay" {
		return runVerifyReplayCLI(args[1:], out)
	}
	fs := flag.NewFlagSet("birthseed", flag.ContinueOnError)
	fs.SetOutput(out)

	showVersion := fs.Bool("version", false, "print version and exit")
	showLicenses := fs.Bool("licenses", false, "print license, EULA, notices, and privacy policy and exit")
	showNotices := fs.Bool("notices", false, "alias for --licenses")
	seed := fs.Uint64("seed", 42, "deterministic world seed")
	cadenceStr := fs.String("cadence", "3m", "turn cadence (1m, 3m, 12m)")
	lang := fs.String("lang", "en", "display language (en, ru)")
	ascii := fs.Bool("ascii", false, "render ASCII-only borders and sparklines")
	nerdFonts := fs.Bool("nerd-fonts", false, "render Nerd Font icons (requires a patched Nerd Font terminal)")
	colorMode := fs.String("color-mode", "", "accessibility palette (default, colorblind_okabe_ito, high_contrast)")
	themeFlag := fs.String("theme", "", "terminal theme polarity (auto, dark, light)")
	noMouse := fs.Bool("no-mouse", false, "disable terminal mouse capture (preserves native terminal selection)")
	currency := fs.String("currency", "", "display currency override (local, usd, eur, gbp, rub, jpy, chf, cny)")
	units := fs.String("units", "", "measurement units override (metric, imperial)")
	configPath := fs.String("config", "", "path to persistent config.yaml (default ~/.config/birthseed/config.yaml)")
	noConfig := fs.Bool("no-config", false, "ignore disk config.yaml and disable saving settings")
	logFile := fs.String("log-file", "", "debug run log path (default ~/.local/share/birthseed/logs/latest.log; pass 'off' to disable)")
	dataDirFlag := fs.String("data-dir", "", "persistent SQLite state directory (default ~/.local/share/birthseed; pass 'off' to disable)")
	headlessTicks := fs.Int64("headless-sim", 0, "run headless simulation for N atomic ticks and print summary")
	simBatch := fs.Int("sim-batch", 0, "run multi-seed batch simulation across N seeds")
	batchTicks := fs.Int64("ticks", 120, "ticks per seed when --sim-batch is set")
	exportBio := fs.String("export-bio", "", "export literary biography file path or directory after --headless-sim (use 'auto' for current dir)")
	exportBioFmt := fs.String("export-bio-format", "md", "biography export format (md, html, json)")
	scenarioFlag := fs.String("scenario", "", "launch curated scenario ID (e.g. refugee_to_founder, high_fx_survivor, three_gen_dynasty, clean_hands_politician)")
	challengeCodeFlag := fs.String("challenge-code", "", "launch a deterministic BS25-* community challenge seed code")
	quickStartFlag := fs.String("quick-start", "", "adult quick-start preset (age18_uni_trade, age25_early_career, age35_mid_family, age50_late_pivot)")
	birthEraFlag := fs.String("birth-era", "", "historical starting birth era (1960, 1980, 2000, 2026)")
	ironmanFlag := fs.Bool("ironman", false, "lock single timeline with Ironman rules (no forks, rewinds, or actor switching)")
	evolveToYear := fs.Int("evolve-to-year", 0, "pre-evolve world headlessly to target year (e.g. 2070) before spawning")
	var packDirsFlag multiStringFlag
	fs.Var(&packDirsFlag, "pack-dir", "load additional mod/locale/scenario pack directory from disk (repeatable)")
	var packsFlag multiStringFlag
	fs.Var(&packsFlag, "packs", "explicit comma-separated pack IDs to activate")
	allowBuiltinOverride := fs.Bool("allow-builtin-override", false, "allow disk packs to shadow embedded core/modern-2026 IDs")
	serveFlag := fs.String("serve", "", "run headless JSON-RPC 2.0 server (stdio, ws, http, web)")
	webFlag := fs.Bool("web", false, "launch embedded Birthseed Desktop Companion GUI (shorthand for --serve web)")
	noBrowserFlag := fs.Bool("no-browser", false, "do not auto-open browser when launching --web")
	listenFlag := fs.String("listen", "127.0.0.1:7777", "listen address for --serve ws|http|web (default ephemeral 127.0.0.1:0 for --web)")
	allowRemoteFlag := fs.Bool("allow-remote", false, "allow binding non-loopback address (requires --auth-token or --auth-token-env)")
	authTokenFlag := fs.String("auth-token", "", "bearer token for HTTP/WebSocket JSON-RPC authentication")
	authTokenEnvFlag := fs.String("auth-token-env", "", "environment variable name containing bearer token (avoids leaking secret in argv)")
	readyJSONFlag := fs.Bool("ready-json", false, "emit single-line JSON readiness envelope with bound listener address on stdout")
	var allowedOriginsFlag multiStringFlag
	fs.Var(&allowedOriginsFlag, "allowed-origins", "additional allowed browser Origin headers for --serve ws|http")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	explicit := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		explicit[f.Name] = true
	})
	if *showVersion {
		_, _ = fmt.Fprintln(out, formatVersionBanner())
		return 0
	}
	if *showLicenses || *showNotices {
		_, _ = io.WriteString(out, birthseed.FormatLicensesOutput())
		return 0
	}

	// Validate explicit enum flags before normalization so typos fail loud with exit code 2.
	if explicit["lang"] {
		val := strings.ToLower(strings.TrimSpace(*lang))
		if val != "en" && val != "ru" {
			_, _ = fmt.Fprintf(out, "error: invalid --lang %q (expected one of: en, ru)\n", *lang)
			return 2
		}
	}
	if *headlessTicks < 0 {
		_, _ = fmt.Fprintf(out, "error: invalid --headless-sim %d (must be >= 0)\n", *headlessTicks)
		return 2
	}
	if *simBatch < 0 {
		_, _ = fmt.Fprintf(out, "error: invalid --sim-batch %d (must be >= 0)\n", *simBatch)
		return 2
	}
	if *batchTicks < 0 {
		_, _ = fmt.Fprintf(out, "error: invalid --ticks %d (must be >= 0)\n", *batchTicks)
		return 2
	}
	if explicit["currency"] {
		val := strings.ToLower(strings.TrimSpace(*currency))
		if !slices.Contains(config.DisplayCurrencies(), val) {
			_, _ = fmt.Fprintf(out, "error: invalid --currency %q (expected one of: %s)\n", *currency, strings.Join(config.DisplayCurrencies(), ", "))
			return 2
		}
	}
	if explicit["units"] {
		val := strings.ToLower(strings.TrimSpace(*units))
		if !slices.Contains(config.MeasurementUnitOptions(), val) {
			_, _ = fmt.Fprintf(out, "error: invalid --units %q (expected one of: %s)\n", *units, strings.Join(config.MeasurementUnitOptions(), ", "))
			return 2
		}
	}
	if explicit["color-mode"] {
		val := strings.ToLower(strings.TrimSpace(*colorMode))
		if !slices.Contains(config.ColorModeOptions(), val) {
			_, _ = fmt.Fprintf(out, "error: invalid --color-mode %q (expected one of: %s)\n", *colorMode, strings.Join(config.ColorModeOptions(), ", "))
			return 2
		}
	}
	if explicit["theme"] {
		val := strings.ToLower(strings.TrimSpace(*themeFlag))
		if !slices.Contains(config.ColorPolarityOptions(), val) {
			_, _ = fmt.Fprintf(out, "error: invalid --theme %q (expected one of: %s)\n", *themeFlag, strings.Join(config.ColorPolarityOptions(), ", "))
			return 2
		}
	}
	if explicit["quick-start"] {
		val := strings.ToLower(strings.TrimSpace(*quickStartFlag))
		if val != "" && !slices.Contains(config.QuickStartOptions(), val) {
			_, _ = fmt.Fprintf(out, "error: invalid --quick-start %q\n", *quickStartFlag)
			return 2
		}
	}
	if explicit["birth-era"] {
		val := strings.ToLower(strings.TrimSpace(*birthEraFlag))
		if val != "" && !slices.Contains(sim.BirthEraOptions(), val) {
			_, _ = fmt.Fprintf(out, "error: invalid --birth-era %q (expected one of: %s)\n", *birthEraFlag, strings.Join(sim.BirthEraOptions(), ", "))
			return 2
		}
	}
	if explicit["evolve-to-year"] && *evolveToYear != 0 && (*evolveToYear < 2027 || *evolveToYear > 2150) {
		_, _ = fmt.Fprintf(out, "error: invalid --evolve-to-year %d (expected 0 or 2027..2150)\n", *evolveToYear)
		return 2
	}

	var cleanConfigPath string
	if explicit["config"] && strings.TrimSpace(*configPath) != "" {
		var pErr error
		cleanConfigPath, pErr = sanitizeCLIPath(*configPath)
		if pErr != nil {
			_, _ = fmt.Fprintf(out, "error: invalid --config path: %v\n", pErr)
			return 2
		}
	}
	var cleanLogFlag string
	if explicit["log-file"] {
		if low := strings.ToLower(strings.TrimSpace(*logFile)); low != "" && low != "off" && low != "default" {
			var pErr error
			cleanLogFlag, pErr = sanitizeCLIPath(*logFile)
			if pErr != nil {
				_, _ = fmt.Fprintf(out, "error: invalid --log-file path: %v\n", pErr)
				return 2
			}
		} else if low != "" {
			cleanLogFlag = low
		}
	}
	var cleanDataDir string
	if explicit["data-dir"] {
		if low := strings.ToLower(strings.TrimSpace(*dataDirFlag)); low != "" && low != "off" && low != "default" {
			var pErr error
			cleanDataDir, pErr = sanitizeCLIPath(*dataDirFlag)
			if pErr != nil {
				_, _ = fmt.Fprintf(out, "error: invalid --data-dir path: %v\n", pErr)
				return 2
			}
		}
	}
	cleanExportBio := strings.TrimSpace(*exportBio)
	if explicit["export-bio"] && strings.ToLower(cleanExportBio) != "" && strings.ToLower(cleanExportBio) != "auto" {
		var pErr error
		cleanExportBio, pErr = sanitizeCLIPath(*exportBio)
		if pErr != nil {
			_, _ = fmt.Fprintf(out, "error: invalid --export-bio path: %v\n", pErr)
			return 2
		}
	}

	effectiveServe := strings.TrimSpace(*serveFlag)
	if *webFlag && effectiveServe == "" {
		effectiveServe = "web"
	}
	// AUD-15: --serve stdio reserves stdout strictly for JSON-RPC framing; diagnostics go to stderr.
	diagOut := out
	if strings.EqualFold(effectiveServe, "stdio") {
		diagOut = os.Stderr
	}
	isHeadless := *simBatch > 0 || *headlessTicks > 0 || effectiveServe != ""
	isBatchOrHeadlessSim := *simBatch > 0 || *headlessTicks > 0
	cfg := config.Default()
	resolvedConfigPath := ""
	configWarning := ""
	configReadOnly := false
	shouldLoadDisk := (!*noConfig) && (!isBatchOrHeadlessSim || explicit["config"])
	if shouldLoadDisk {
		var (
			loaded config.Config
			status config.LoadStatus
			lErr   error
		)
		if cleanConfigPath != "" {
			resolvedConfigPath = cleanConfigPath
			loaded, status, lErr = config.Load(resolvedConfigPath)
		} else {
			resolvedConfigPath = config.DefaultPath()
			loaded, status, _, lErr = config.LoadWithLegacyFallback(resolvedConfigPath, config.LegacyDefaultPath())
		}
		cfg = loaded
		switch status {
		case config.LoadCorrupt:
			if lErr != nil {
				configWarning = fmt.Sprintf("Config %s invalid (%v); using defaults.", resolvedConfigPath, lErr)
			}
		case config.LoadNewerSchema:
			configReadOnly = true
			if lErr != nil {
				configWarning = fmt.Sprintf("Config %s uses newer schema (%v); read-only safe defaults active.", resolvedConfigPath, lErr)
			}
		case config.LoadOK, config.LoadMissing:
		}
		if configWarning != "" && isHeadless {
			_, _ = fmt.Fprintf(diagOut, "warning: %s\n", configWarning)
		}
	}

	// Merge precedence: CLI flags > config.yaml > built-in defaults.
	if explicit["lang"] {
		cfg.Language = *lang
	}
	if explicit["cadence"] {
		cfg.DefaultCadence = *cadenceStr
	}
	if explicit["ascii"] {
		cfg.ASCIIMode = *ascii
	}
	if explicit["nerd-fonts"] {
		cfg.NerdFonts = *nerdFonts
	}
	if explicit["currency"] {
		cfg.DisplayCurrency = strings.ToLower(strings.TrimSpace(*currency))
	}
	if explicit["units"] {
		cfg.MeasurementUnits = strings.ToLower(strings.TrimSpace(*units))
	}
	if explicit["log-file"] {
		if cleanLogFlag != "" {
			cfg.LogFileMode = cleanLogFlag
		} else {
			cfg.LogFileMode = *logFile
		}
	}
	if explicit["color-mode"] {
		cfg.ColorMode = strings.ToLower(strings.TrimSpace(*colorMode))
	}
	if explicit["theme"] {
		cfg.ColorPolarity = strings.ToLower(strings.TrimSpace(*themeFlag))
	}
	if explicit["no-mouse"] && *noMouse {
		cfg.MouseEnabled = false
	}
	if explicit["ironman"] {
		cfg.DefaultIronman = *ironmanFlag
	}
	if explicit["quick-start"] {
		cfg.DefaultQuickStart = strings.ToLower(strings.TrimSpace(*quickStartFlag))
	}
	effectiveScenario := strings.ToLower(strings.TrimSpace(*scenarioFlag))

	rawCadence := cfg.DefaultCadence
	if explicit["cadence"] {
		rawCadence = *cadenceStr
	}
	cadence, err := kernel.ParseCadence(rawCadence)
	if err != nil {
		_, _ = fmt.Fprintf(out, "error: %v\n", err)
		return 2
	}
	cfg = cfg.Normalized()

	bioFmt := strings.ToLower(strings.TrimSpace(*exportBioFmt))
	switch bioFmt {
	case "", "md", "markdown", "html", "json":
	default:
		_, _ = fmt.Fprintf(out, "invalid --export-bio-format %q (use md, html, or json)\n", *exportBioFmt)
		return 2
	}

	effectivePackDirs := append([]string{}, packDirsFlag...)
	if len(effectivePackDirs) == 0 && len(cfg.PackDirs) > 0 {
		effectivePackDirs = append(effectivePackDirs, cfg.PackDirs...)
	}
	if wsEnv := strings.TrimSpace(os.Getenv("BIRTHSEED_WORKSHOP_DIRS")); wsEnv != "" {
		for _, chunk := range strings.FieldsFunc(wsEnv, func(r rune) bool { return r == ',' || r == os.PathListSeparator }) {
			dir := strings.TrimSpace(chunk)
			if dir != "" && !slices.Contains(effectivePackDirs, dir) {
				effectivePackDirs = append(effectivePackDirs, dir)
			}
		}
	}
	effectivePackIDs := append([]string{}, packsFlag...)
	if len(effectivePackIDs) == 0 && len(cfg.EnabledPackIDs) > 0 {
		effectivePackIDs = append(effectivePackIDs, cfg.EnabledPackIDs...)
	}
	packCfg := sim.PackLoadConfig{
		PackDirs:             effectivePackDirs,
		PackIDs:              effectivePackIDs,
		AllowBuiltinOverride: *allowBuiltinOverride,
	}

	if effectiveServe != "" {
		effectiveAuthToken := strings.TrimSpace(*authTokenFlag)
		if envName := strings.TrimSpace(*authTokenEnvFlag); envName != "" {
			if effectiveAuthToken == "" {
				val := strings.TrimSpace(os.Getenv(envName))
				if val == "" {
					_, _ = fmt.Fprintf(out, "error: --auth-token-env %q is unset or empty\n", envName)
					return 2
				}
				effectiveAuthToken = val
			}
		}
		serveDataDir := cleanDataDir
		if strings.EqualFold(strings.TrimSpace(*dataDirFlag), "off") {
			serveDataDir = ""
		} else if serveDataDir == "" && strings.TrimSpace(*dataDirFlag) == "" {
			serveDataDir = sim.DefaultDataDir()
		}
		serveConfigPath := ""
		if !*noConfig {
			serveConfigPath = resolvedConfigPath
		}
		return runServeCLI(
			effectiveServe, *listenFlag, explicit["listen"], *noBrowserFlag, *readyJSONFlag, *allowRemoteFlag, effectiveAuthToken, allowedOriginsFlag,
			serveDataDir, serveConfigPath, configReadOnly, packCfg, *seed, cadence, cfg.Language, explicit["lang"], out,
		)
	}

	if strings.TrimSpace(*challengeCodeFlag) != "" {
		spec, cErr := sim.DecodeChallengeCode(*challengeCodeFlag)
		if cErr != nil {
			_, _ = fmt.Fprintf(out, "error: invalid --challenge-code: %v\n", cErr)
			return 2
		}
		*seed = spec.Seed
		explicit["seed"] = true
		if spec.ScenarioID != "" {
			effectiveScenario = spec.ScenarioID
		}
		cfg.DefaultIronman = spec.Ironman
	}

	if *simBatch > 0 {
		return runBatch(*seed, *simBatch, *batchTicks, cadence, out)
	}
	if *headlessTicks > 0 {
		lOpts := sim.DefaultLaunchOptions()
		lOpts.ScenarioID = effectiveScenario
		lOpts.QuickStartPreset = cfg.DefaultQuickStart
		lOpts.BirthEra = strings.TrimSpace(*birthEraFlag)
		lOpts.Ironman = cfg.DefaultIronman
		return runHeadlessWithOptions(*seed, *headlessTicks, cadence, cfg.Language, cleanExportBio, bioFmt, lOpts, *evolveToYear, packCfg, out)
	}

	effectiveSeed := *seed
	if !explicit["seed"] {
		effectiveSeed = randomLaunchSeed()
	}

	var eng *sim.Engine
	if len(packCfg.PackDirs) > 0 || len(packCfg.PackIDs) > 0 {
		eng, err = sim.NewEngineFromPackConfig(packCfg, effectiveSeed, cadence)
	} else {
		eng, err = sim.NewModernEngine(effectiveSeed, cadence)
	}
	if err != nil {
		_, _ = fmt.Fprintf(out, "engine init error: %v\n", err)
		return 1
	}
	eng.SetContentFilter(cfg.ContentFilter)

	var runLog *sim.RunLogger
	resolvedLogPath := ""
	effectiveLogMode := cfg.LogFileMode
	if effectiveLogMode != "off" {
		targetPath := effectiveLogMode
		if targetPath == "" || targetPath == "default" {
			targetPath = ""
			if launcher == nil {
				targetPath = sim.DefaultRunLogPath()
			}
		}
		if targetPath != "" {
			cleanTarget, sErr := sanitizeCLIPath(targetPath)
			if sErr != nil {
				_, _ = fmt.Fprintf(out, "warning: ignoring unsafe log-file path %q: %v\n", targetPath, sErr)
			} else if rl, lErr := sim.OpenRunLogger(cleanTarget); lErr == nil {
				rl.Logf("START", "version=%s seed=%d lang=%s currency=%s units=%s ascii=%v nerd_fonts=%v pack=%s",
					sim.SimVersion, effectiveSeed, cfg.Language, cfg.DisplayCurrency, cfg.MeasurementUnits,
					cfg.ASCIIMode, cfg.NerdFonts, eng.Bundle.SimPackHash()[:12])
				eng.SetRunLogger(rl)
				runLog = rl
				resolvedLogPath = rl.Path()
				defer func() { _ = rl.Close() }()
			} else if explicit["log-file"] {
				_, _ = fmt.Fprintf(out, "warning: failed to open log file %s: %v\n", cleanTarget, lErr)
			}
		}
	}

	var timelineStore *sim.TimelineArchive
	resolvedDataDir := strings.TrimSpace(*dataDirFlag)
	useDefaultDataDir := false
	switch strings.ToLower(resolvedDataDir) {
	case "off":
		resolvedDataDir = ""
	case "", "default":
		if launcher == nil {
			resolvedDataDir = sim.DefaultDataDir()
			useDefaultDataDir = true
		} else {
			resolvedDataDir = ""
		}
	default:
		if cleanDataDir != "" {
			resolvedDataDir = cleanDataDir
		}
	}
	if resolvedDataDir != "" {
		if useDefaultDataDir {
			if _, mErr := sim.MigrateLegacyTimelineStoreIfNeeded(resolvedDataDir, sim.LegacyDefaultDataDir()); mErr != nil && configWarning == "" {
				configWarning = fmt.Sprintf("Legacy timeline migration skipped (%v)", mErr)
			}
		}
		st, sErr := sim.OpenTimelineArchive(context.Background(), resolvedDataDir)
		if sErr != nil {
			if explicit["data-dir"] {
				_, _ = fmt.Fprintf(out, "data-dir open error: %v\n", sErr)
				return 1
			}
			if configWarning == "" {
				configWarning = fmt.Sprintf("SQLite persistence disabled (%v)", sErr)
			}
		} else {
			timelineStore = st
			defer func() { _ = st.Close() }()
			if runLog != nil {
				runLog.Logf("DATA", "data_dir=%s", resolvedDataDir)
			}
		}
	}

	saveConfigPath := resolvedConfigPath
	if *noConfig || configReadOnly {
		saveConfigPath = ""
	}
	model := tui.NewModel(eng, tui.Options{
		Lang:                    cfg.Language,
		ASCII:                   cfg.ASCIIMode,
		NerdFonts:               cfg.NerdFonts,
		LogPath:                 resolvedLogPath,
		RunLog:                  runLog,
		TimelineStore:           timelineStore,
		StartOnFork:             true,
		Seed:                    effectiveSeed,
		ConfigPath:              saveConfigPath,
		ConfigWarning:           configWarning,
		DisplayCurrency:         cfg.DisplayCurrency,
		MeasurementUnits:        cfg.MeasurementUnits,
		StorytellerPreset:       cfg.StorytellerPreset,
		DefaultBirthRegion:      cfg.DefaultBirthRegion,
		ProMarketsMode:          cfg.ProMarketsMode,
		AutoInvestMode:          cfg.AutoInvestIndex(),
		AutoInvestBasis:         cfg.AutoInvestBasis,
		AutoInvestPct:           cfg.AutoInvestPct,
		AutoInvestReserveMonths: cfg.AutoInvestReserveMonths,
		LogFileMode:             cfg.LogFileMode,
		AutopilotDefault:        cfg.AutopilotDefault,
		AutopilotPreset:         cfg.AutopilotPreset,
		AutopilotMilestoneMode:  cfg.AutopilotMilestoneMode,
		AutopilotMilestones:     cfg.AutopilotMilestones,
		PronounPolicy:           cfg.PronounPolicy,
		ColorMode:               cfg.ColorMode,
		PackDirs:                packCfg.PackDirs,
		EnabledPackIDs:          packCfg.PackIDs,
		ColorPolarity:           cfg.ColorPolarity,
		DisableMouse:            !cfg.MouseEnabled,
		DefaultIronman:          cfg.DefaultIronman,
		DefaultQuickStart:       cfg.DefaultQuickStart,
		InitialScenarioID:       effectiveScenario,
	})
	if launcher == nil {
		launcher = defaultTUILauncher
	}
	if err := launcher(model); err != nil {
		_, _ = fmt.Fprintf(out, "tui error: %v\n", err)
		return 1
	}
	return 0
}

func autoInvestModeToInt(mode string) int {
	return config.Config{AutoInvestMode: mode}.AutoInvestIndex()
}

func buildProgramOptions(m *tui.Model, tty bool) []tea.ProgramOption {
	opts := []tea.ProgramOption{tea.WithAltScreen()}
	if m != nil && m.MouseEnabled && tty {
		opts = append(opts, tea.WithMouseCellMotion())
	}
	return opts
}

func runBubbleTea(m *tui.Model) error {
	prepareConsole()
	tty := isInteractiveTTY()
	if !tty {
		return fmt.Errorf("interactive TUI requires an interactive TTY terminal; pass --headless-sim N or --sim-batch N")
	}
	if m != nil {
		switch string(m.ColorPolarity) {
		case "dark":
			lipgloss.SetHasDarkBackground(true)
		case "light":
			lipgloss.SetHasDarkBackground(false)
		}
	}
	if strings.HasPrefix(os.Getenv("TERM"), "foot") && os.Getenv("COLORTERM") == "" && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" {
		lipgloss.SetColorProfile(termenv.TrueColor)
	}
	_, err := tea.NewProgram(m, buildProgramOptions(m, tty)...).Run()
	return err
}

func runHeadlessWithOptions(
	seed uint64,
	ticks int64,
	cadence kernel.TurnCadence,
	lang, exportBioPath, exportBioFmt string,
	launchOpts sim.LaunchOptions,
	evolveToYear int,
	packCfg sim.PackLoadConfig,
	out io.Writer,
) int {
	var (
		eng *sim.Engine
		err error
	)
	hasCustomPacks := len(packCfg.PackDirs) > 0 || len(packCfg.PackIDs) > 0
	needPlayable := exportBioPath != "" || launchOpts.ScenarioID != "" || launchOpts.QuickStartPreset != "" || launchOpts.BirthEra != "" || launchOpts.Ironman || evolveToYear > 0
	if evolveToYear > 2026 {
		if hasCustomPacks {
			eng, err = sim.NewEngineFromPackConfig(packCfg, seed, cadence)
		} else {
			eng, err = sim.NewModernEngine(seed, cadence)
		}
		if err == nil {
			err = eng.EvolveWorldToYear(evolveToYear)
		}
		if err == nil {
			_, err = eng.SpawnNewLifeInEvolvedWorld(launchOpts)
		}
	} else if hasCustomPacks {
		if needPlayable {
			eng, err = sim.NewPlayableEngineFromPackConfig(packCfg, seed, cadence, launchOpts)
		} else {
			eng, err = sim.NewEngineFromPackConfig(packCfg, seed, cadence)
		}
	} else if needPlayable {
		eng, err = sim.NewPlayableModernEngine(seed, cadence, launchOpts)
	} else {
		eng, err = sim.NewModernEngine(seed, cadence)
	}
	if err != nil {
		_, _ = fmt.Fprintf(out, "engine init error: %v\n", err)
		return 1
	}
	res := sim.AdvanceResult{RequestedTicks: ticks}
	for res.TicksExecuted < ticks {
		eng.State.PendingInterrupts = nil
		if _, sErr := eng.StepOneTick(); sErr != nil {
			_, _ = fmt.Fprintf(out, "simulation error: %v\n", sErr)
			return 1
		}
		res.TicksExecuted++
	}
	_, _ = fmt.Fprintf(out, "headless-sim complete: seed=%d lang=%s ticks=%d/%d date=%s countries=%d firms=%d pack=%s\n",
		seed, lang, res.TicksExecuted, res.RequestedTicks,
		eng.State.Clock.Format(eng.State.Clock.Tick),
		len(eng.State.Entities.ByKind(kernel.KindCountry)),
		len(eng.State.Entities.ByKind(kernel.KindFirm)),
		eng.Bundle.SimPackHash()[:12])

	if exportBioPath != "" {
		data, defName, bErr := eng.ExportBiography(lang, exportBioFmt)
		if bErr != nil {
			_, _ = fmt.Fprintf(out, "biography export error: %v\n", bErr)
			return 1
		}
		targetPath, wErr := writeBiographyAtomic(exportBioPath, defName, data)
		if wErr != nil {
			_, _ = fmt.Fprintf(out, "biography write error: %v\n", wErr)
			return 1
		}
		_, _ = fmt.Fprintf(out, "biography exported: %s\n", targetPath)
	}
	return 0
}

func writeBiographyAtomic(target, defName string, data []byte) (string, error) {
	resolved := strings.TrimSpace(target)
	if resolved == "auto" {
		resolved = "."
	}
	if info, err := os.Stat(resolved); err == nil && info.IsDir() {
		resolved = filepath.Join(resolved, defName)
	} else if strings.HasSuffix(resolved, string(filepath.Separator)) {
		resolved = filepath.Join(resolved, defName)
	}
	dir := filepath.Dir(resolved)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", fmt.Errorf("create biography dir: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".bio-*.tmp")
	if err != nil {
		return "", fmt.Errorf("create temp biography file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		cleanup()
		return "", fmt.Errorf("chmod temp biography: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		cleanup()
		return "", fmt.Errorf("write temp biography: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()
		return "", fmt.Errorf("sync temp biography: %w", err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return "", fmt.Errorf("close temp biography: %w", err)
	}
	if err := os.Rename(tmpName, resolved); err != nil {
		cleanup()
		return "", fmt.Errorf("rename biography file: %w", err)
	}
	return resolved, nil
}

func sanitizeCLIPath(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("path must not be empty")
	}
	for _, r := range trimmed {
		if r < 0x20 || r == 0x7f {
			return "", fmt.Errorf("path contains control characters")
		}
	}
	norm := strings.ReplaceAll(trimmed, "\\", "/")
	for _, seg := range strings.Split(norm, "/") {
		if seg == ".." {
			return "", fmt.Errorf("path traversal ('..') is not allowed: %q", trimmed)
		}
	}
	if strings.HasSuffix(trimmed, "/") || strings.HasSuffix(trimmed, "\\") {
		return trimmed, nil
	}
	return filepath.Clean(trimmed), nil
}

func runBatch(baseSeed uint64, count int, ticks int64, cadence kernel.TurnCadence, out io.Writer) int {
	for i := 0; i < count; i++ {
		s := baseSeed + uint64(i) // #nosec G115 -- loop index i >= 0
		eng, err := sim.NewModernEngine(s, cadence)
		if err != nil {
			_, _ = fmt.Fprintf(out, "batch seed %d init error: %v\n", s, err)
			return 1
		}
		if _, err := eng.Advance(ticks); err != nil {
			_, _ = fmt.Fprintf(out, "batch seed %d sim error: %v\n", s, err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(out, "sim-batch complete: seeds=%d ticks_each=%d base_seed=%d\n", count, ticks, baseSeed)
	return 0
}

func randomLaunchSeed() uint64 {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err == nil {
		v := binary.LittleEndian.Uint64(buf[:])
		if v != 0 {
			return v
		}
	}
	return 42
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, nil))
}
