package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"birthseed"
	"birthseed/internal/config"
	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
	"birthseed/internal/webui"
)

type multiStringFlag []string

func (m *multiStringFlag) String() string {
	return strings.Join(*m, ",")
}

func (m *multiStringFlag) Set(val string) error {
	for _, part := range strings.Split(val, ",") {
		p := strings.TrimSpace(part)
		if p != "" {
			*m = append(*m, p)
		}
	}
	return nil
}

// reorderFlagsFirst moves known CLI flags ahead of positional arguments so Go's stdlib
// flag.FlagSet accepts flags in any position (e.g. `packcheck examples/packs/mod-starter --json`).
func reorderFlagsFirst(args []string, valueFlags map[string]bool) []string {
	var flags, positional []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
			name := strings.TrimLeft(a, "-")
			if eq := strings.IndexByte(name, '='); eq >= 0 {
				continue
			}
			if valueFlags[name] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		positional = append(positional, a)
	}
	return append(flags, positional...)
}

func runPackcheckCLI(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("birthseed packcheck", flag.ContinueOnError)
	fs.SetOutput(out)

	baseFlag := fs.String("base", "", "comma-separated embedded base pack IDs (e.g. core or core,modern-2026)")
	packsFlag := fs.String("packs", "", "explicit comma-separated pack IDs to validate")
	strictSync := fs.Bool("strict-sync", false, "enable modern-2026 world table sync validation")
	strictI18n := fs.Bool("strict-i18n", false, "enable strict en/ru locale parity validation")
	allowBuiltin := fs.Bool("allow-builtin-override", false, "allow disk packs to shadow embedded core/modern-2026 IDs")
	jsonOut := fs.Bool("json", false, "emit machine-readable JSON validation report")

	normalizedArgs := reorderFlagsFirst(args, map[string]bool{"base": true, "packs": true})
	if err := fs.Parse(normalizedArgs); err != nil {
		return 2
	}
	packDirs := fs.Args()
	var baseEmbedded []string
	if strings.TrimSpace(*baseFlag) != "" {
		for _, p := range strings.Split(*baseFlag, ",") {
			if t := strings.TrimSpace(p); t != "" {
				baseEmbedded = append(baseEmbedded, t)
			}
		}
	}
	var packIDs []string
	if strings.TrimSpace(*packsFlag) != "" {
		for _, p := range strings.Split(*packsFlag, ",") {
			if t := strings.TrimSpace(p); t != "" {
				packIDs = append(packIDs, t)
			}
		}
	}

	rep, err := sim.RunPackCheck(sim.PackLoadConfig{
		PackDirs:             packDirs,
		PackIDs:              packIDs,
		BaseEmbedded:         baseEmbedded,
		AllowBuiltinOverride: *allowBuiltin,
	}, sim.PackCheckOptions{
		StrictSync: *strictSync,
		StrictI18n: *strictI18n,
	})

	if *jsonOut {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rep)
		if err != nil {
			return 1
		}
		return 0
	}

	if err != nil {
		_, _ = fmt.Fprintf(out, "packcheck FAILED: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(out, "packcheck OK: order=%s reserve=%s languages=%s sim_hash=%s locale_hash=%s\n",
		strings.Join(rep.Order, ","),
		rep.ReserveCurrency,
		strings.Join(rep.Languages, ","),
		rep.SimPackHash[:min(12, len(rep.SimPackHash))],
		rep.LocaleHash[:min(12, len(rep.LocaleHash))],
	)
	return 0
}

func runPackCLI(args []string, out io.Writer) int {
	if len(args) < 1 {
		_, _ = fmt.Fprintln(out, "usage: birthseed pack init <pack-id> [--kind mod|locale|scenario] [--dir <path>] [--name <title>] [--author <name>] [--lang <code>] [--force]")
		return 2
	}
	sub := strings.ToLower(strings.TrimSpace(args[0]))
	rest := args[1:]
	switch sub {
	case "init":
		return runPackInitCLI(rest, out)
	case "check":
		return runPackcheckCLI(rest, out)
	default:
		_, _ = fmt.Fprintf(out, "error: unknown pack subcommand %q (expected init or check)\n", sub)
		return 2
	}
}

func runPackInitCLI(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("birthseed pack init", flag.ContinueOnError)
	fs.SetOutput(out)

	idFlag := fs.String("id", "", "pack ID (e.g. my-mod)")
	kindFlag := fs.String("kind", "mod", "pack kind (mod, locale, scenario)")
	dirFlag := fs.String("dir", "", "target directory (default ./<pack-id>)")
	nameFlag := fs.String("name", "", "human-readable pack display name")
	authorFlag := fs.String("author", "Community Author", "pack author name")
	langFlag := fs.String("lang", "de", "BCP-47 locale tag when --kind=locale")
	forceFlag := fs.Bool("force", false, "overwrite non-empty target directory")

	normalizedArgs := reorderFlagsFirst(args, map[string]bool{
		"id": true, "kind": true, "dir": true, "name": true, "author": true, "lang": true,
	})
	if err := fs.Parse(normalizedArgs); err != nil {
		return 2
	}
	packID := strings.TrimSpace(*idFlag)
	if packID == "" && fs.NArg() > 0 {
		packID = strings.TrimSpace(fs.Arg(0))
	}
	if packID == "" {
		_, _ = fmt.Fprintln(out, "error: pack ID is required (usage: birthseed pack init <pack-id> [--kind mod|locale|scenario] [--dir <path>])")
		return 2
	}
	targetDir := strings.TrimSpace(*dirFlag)
	if targetDir != "" {
		cleanDir, pErr := sanitizeCLIPath(targetDir)
		if pErr != nil {
			_, _ = fmt.Fprintf(out, "error: invalid --dir path: %v\n", pErr)
			return 2
		}
		targetDir = cleanDir
	}
	res, err := sim.ScaffoldPack(sim.PackScaffoldOptions{
		ID:        packID,
		Kind:      *kindFlag,
		TargetDir: targetDir,
		Name:      *nameFlag,
		Author:    *authorFlag,
		Lang:      *langFlag,
		Force:     *forceFlag,
	})
	if err != nil {
		_, _ = fmt.Fprintf(out, "pack init FAILED: %v\n", err)
		return 2
	}
	var baseEmb []string
	if res.Kind == "scenario" {
		baseEmb = []string{"core"}
	}
	if _, checkErr := sim.RunPackCheck(sim.PackLoadConfig{
		PackDirs:     []string{res.Dir},
		BaseEmbedded: baseEmb,
	}, sim.PackCheckOptions{}); checkErr != nil {
		_, _ = fmt.Fprintf(out, "pack init validation warning: %v\n", checkErr)
		return 1
	}
	_, _ = fmt.Fprintf(out, "pack init OK: id=%s kind=%s dir=%s files=%d\n", res.ID, res.Kind, res.Dir, len(res.CreatedFiles))
	_, _ = fmt.Fprintf(out, "next: birthseed packcheck %s\n", res.Dir)
	return 0
}

var defaultBrowserOpener = openSystemBrowser

func openSystemBrowser(targetURL string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", targetURL) // #nosec G204 -- targetURL is always local http://127.0.0.1:<port>/
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", targetURL) // #nosec G204 -- local loopback URL
	default:
		cmd = exec.Command("xdg-open", targetURL) // #nosec G204 -- local loopback URL
	}
	return cmd.Start()
}

type sidecarReadyEnvelope struct {
	Ready       bool   `json:"ready"`
	Mode        string `json:"mode"`
	Addr        string `json:"addr"`
	HTTPURL     string `json:"http_url"`
	WSURL       string `json:"ws_url"`
	SimVersion  string `json:"sim_version"`
	WireVersion int    `json:"wire_version"`
}

func writeReadyJSON(out io.Writer, mode, actualAddr string) {
	env := sidecarReadyEnvelope{
		Ready:       true,
		Mode:        mode,
		Addr:        actualAddr,
		HTTPURL:     "http://" + actualAddr + "/",
		WSURL:       "ws://" + actualAddr + "/ws",
		SimVersion:  sim.SimVersion,
		WireVersion: wire.WireVersion,
	}
	if raw, err := json.Marshal(env); err == nil {
		_, _ = fmt.Fprintf(out, "%s\n", raw)
	}
}

func runServeCLI(
	mode, listenAddr string,
	listenExplicit bool,
	noBrowser bool,
	readyJSON bool,
	allowRemote bool,
	authToken string,
	allowedOrigins []string,
	dataDir string,
	configPath string,
	configReadOnly bool,
	packCfg sim.PackLoadConfig,
	seed uint64,
	cadence kernel.TurnCadence,
	lang string,
	explicitLang bool,
	out io.Writer,
) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return runServeCLIWithContext(
		ctx, mode, listenAddr, listenExplicit, noBrowser, readyJSON, allowRemote, authToken, allowedOrigins,
		dataDir, configPath, configReadOnly, packCfg, seed, cadence, lang, explicitLang, out,
	)
}

func runServeCLIWithContext(
	ctx context.Context,
	mode, listenAddr string,
	listenExplicit bool,
	noBrowser bool,
	readyJSON bool,
	allowRemote bool,
	authToken string,
	allowedOrigins []string,
	dataDir string,
	configPath string,
	configReadOnly bool,
	packCfg sim.PackLoadConfig,
	seed uint64,
	cadence kernel.TurnCadence,
	lang string,
	explicitLang bool,
	out io.Writer,
) int {
	normMode := strings.ToLower(strings.TrimSpace(mode))
	errOut := out
	if normMode == "stdio" {
		errOut = os.Stderr
	}
	switch normMode {
	case "stdio", "ws", "http", "web":
	default:
		_, _ = fmt.Fprintf(errOut, "error: invalid --serve mode %q (expected stdio, ws, http, or web)\n", mode)
		return 2
	}
	if strings.TrimSpace(listenAddr) == "" {
		if normMode == "web" && !listenExplicit {
			listenAddr = "127.0.0.1:0"
		} else {
			listenAddr = "127.0.0.1:7777"
		}
	} else if normMode == "web" && !listenExplicit {
		listenAddr = "127.0.0.1:0"
	}
	cfgPath := strings.TrimSpace(configPath)
	var loadPrefs func() (wire.SessionPrefsDTO, bool, error)
	var savePrefs func(wire.SessionPrefsDTO) error
	var loadPresets func() []wire.CharacterPresetDTO
	var savePresets func([]wire.CharacterPresetDTO) error
	if cfgPath != "" {
		useLegacy := filepath.Clean(cfgPath) == filepath.Clean(config.DefaultPath())
		loadCfg := func() (config.Config, config.LoadStatus, error) {
			if useLegacy {
				uCfg, status, _, err := config.LoadWithLegacyFallback(cfgPath, config.LegacyDefaultPath())
				return uCfg, status, err
			}
			return config.Load(cfgPath)
		}
		loadPrefs = func() (wire.SessionPrefsDTO, bool, error) {
			uCfg, status, err := loadCfg()
			if status == config.LoadMissing {
				return wire.SessionPrefsDTO{}, false, nil
			}
			if status == config.LoadCorrupt {
				return wire.SessionPrefsDTO{}, false, err
			}
			return configToWirePrefs(uCfg), true, nil
		}
		if !configReadOnly {
			savePrefs = func(p wire.SessionPrefsDTO) error {
				uCfg, status, _ := loadCfg()
				if status == config.LoadNewerSchema {
					return fmt.Errorf("config schema newer than supported; refusing to overwrite")
				}
				applyWirePrefsToConfig(&uCfg, p)
				return config.Save(cfgPath, uCfg)
			}
		}
		loadPresets = func() []wire.CharacterPresetDTO {
			uCfg, _, _ := config.Load(cfgPath)
			out := make([]wire.CharacterPresetDTO, 0, len(uCfg.CharacterPresets))
			for _, p := range uCfg.CharacterPresets {
				out = append(out, presetConfigToWire(p))
			}
			return out
		}
		if !configReadOnly {
			savePresets = func(list []wire.CharacterPresetDTO) error {
				uCfg, status, _ := config.Load(cfgPath)
				if status == config.LoadNewerSchema {
					return fmt.Errorf("config schema newer than supported; refusing to overwrite")
				}
				next := make([]config.CharacterBuildPreset, 0, len(list))
				for _, p := range list {
					next = append(next, presetWireToConfig(p))
				}
				uCfg.CharacterPresets = next
				return config.Save(cfgPath, uCfg)
			}
		}
	}
	cfg := server.Config{
		DataDir:        dataDir,
		PackConfig:     packCfg,
		Seed:           seed,
		Cadence:        cadence,
		AuthToken:      authToken,
		AllowedOrigins: allowedOrigins,
		AllowRemote:    allowRemote,
		ListenAddr:     listenAddr,
		DefaultLang:    lang,
		ExplicitLang:   explicitLang,
		LicensesText:   birthseed.FormatLicensesOutput(),
		LoadPrefs:      loadPrefs,
		SavePrefs:      savePrefs,
		LoadPresets:    loadPresets,
		SavePresets:    savePresets,
	}
	if normMode == "ws" || normMode == "http" || normMode == "web" {
		if err := server.ValidateBindConfig(cfg); err != nil {
			_, _ = fmt.Fprintf(out, "error: %v\n", err)
			return 2
		}
	}

	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()

	srv, err := server.New(runCtx, cfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "server init error: %v\n", err)
		return 1
	}
	defer func() { _ = srv.Close() }()

	if normMode == "stdio" {
		if err := srv.ServeStdio(runCtx, os.Stdin, out); err != nil {
			_, _ = fmt.Fprintf(errOut, "stdio server error: %v\n", err)
			return 1
		}
		return 0
	}
	if normMode == "web" {
		autoBrowser := !noBrowser && !readyJSON && strings.TrimSpace(os.Getenv("CI")) == ""
		if autoBrowser {
			srv.SetIdleExit(30*time.Second, cancelRun)
		}
		onListen := func(actualAddr string) {
			urlStr := "http://" + actualAddr + "/"
			if readyJSON {
				writeReadyJSON(out, normMode, actualAddr)
			} else {
				_, _ = fmt.Fprintf(out, "birthseed %s desktop companion GUI listening on %s\n", sim.SimVersion, urlStr)
			}
			if autoBrowser && defaultBrowserOpener != nil {
				go func() { _ = defaultBrowserOpener(urlStr) }()
			}
		}
		if err := webui.ServeWithCallback(runCtx, srv, cfg, listenAddr, onListen); err != nil {
			_, _ = fmt.Fprintf(out, "web companion error: %v\n", err)
			return 1
		}
		return 0
	}
	onListen := func(actualAddr string) {
		if readyJSON {
			writeReadyJSON(out, normMode, actualAddr)
		} else {
			_, _ = fmt.Fprintf(out, "birthseed %s rpc server listening on http://%s (ws://%s/ws)\n", sim.SimVersion, actualAddr, actualAddr)
		}
	}
	if err := srv.ServeHTTPWithCallback(runCtx, listenAddr, onListen); err != nil {
		_, _ = fmt.Fprintf(out, "http server error: %v\n", err)
		return 1
	}
	return 0
}

func presetConfigToWire(p config.CharacterBuildPreset) wire.CharacterPresetDTO {
	return wire.CharacterPresetDTO{
		ID:        p.ID,
		Name:      p.Name,
		UpdatedAt: p.UpdatedAt,
		Launch: wire.LaunchOptionsDTO{
			Mode:                          p.Mode,
			CountryISO3:                   p.CountryISO3,
			CityDefID:                     p.CityDefID,
			BirthEra:                      p.BirthEra,
			BirthMonth:                    p.BirthMonth,
			StartingAge:                   p.StartingAge,
			QuickStartPreset:              p.QuickStartPreset,
			FamilyWealthClass:             p.FamilyWealthClass,
			BiologicalSex:                 p.BiologicalSex,
			GenderIdentity:                p.GenderIdentity,
			RomanticOrientation:           p.RomanticOrientation,
			EthnicityOverride:             p.EthnicityOverride,
			SecondaryEthnicityOverride:    p.SecondaryEthnicityOverride,
			ReligionOverride:              p.ReligionOverride,
			ReligiosityOverride:           p.ReligiosityOverride,
			FamilyStructure:               p.FamilyStructure,
			MultipleBirthMode:             p.MultipleBirthMode,
			SocialStratumOverride:         p.SocialStratumOverride,
			TraditionalLivelihoodOverride: p.TraditionalLivelihoodOverride,
			BirthRegisteredOverride:       p.BirthRegisteredOverride,
			StudioMode:                    p.StudioMode,
			CustomGivenEN:                 p.CustomGivenEN,
			CustomGivenRU:                 p.CustomGivenRU,
			CustomPatronymicEN:            p.CustomPatronymicEN,
			CustomPatronymicRU:            p.CustomPatronymicRU,
			CustomSurname1EN:              p.CustomSurname1EN,
			CustomSurname1RU:              p.CustomSurname1RU,
			CustomSurname2EN:              p.CustomSurname2EN,
			CustomSurname2RU:              p.CustomSurname2RU,
			InnateIntellect:               p.InnateIntellect,
			InnatePhysique:                p.InnatePhysique,
			InnateCharisma:                p.InnateCharisma,
			InnateWillpower:               p.InnateWillpower,
			InnateLuck:                    p.InnateLuck,
			StartingCashMinor:             p.StartingCashMinor,
			StartingEducation:             p.StartingEducation,
			Ironman:                       p.Ironman,
		},
	}
}

func presetWireToConfig(p wire.CharacterPresetDTO) config.CharacterBuildPreset {
	return config.CharacterBuildPreset{
		ID:                            p.ID,
		Name:                          p.Name,
		UpdatedAt:                     p.UpdatedAt,
		Mode:                          p.Launch.Mode,
		CountryISO3:                   p.Launch.CountryISO3,
		CityDefID:                     p.Launch.CityDefID,
		BirthEra:                      p.Launch.BirthEra,
		BirthMonth:                    p.Launch.BirthMonth,
		StartingAge:                   p.Launch.StartingAge,
		QuickStartPreset:              p.Launch.QuickStartPreset,
		FamilyWealthClass:             p.Launch.FamilyWealthClass,
		BiologicalSex:                 p.Launch.BiologicalSex,
		GenderIdentity:                p.Launch.GenderIdentity,
		RomanticOrientation:           p.Launch.RomanticOrientation,
		EthnicityOverride:             p.Launch.EthnicityOverride,
		SecondaryEthnicityOverride:    p.Launch.SecondaryEthnicityOverride,
		ReligionOverride:              p.Launch.ReligionOverride,
		ReligiosityOverride:           p.Launch.ReligiosityOverride,
		FamilyStructure:               p.Launch.FamilyStructure,
		MultipleBirthMode:             p.Launch.MultipleBirthMode,
		SocialStratumOverride:         p.Launch.SocialStratumOverride,
		TraditionalLivelihoodOverride: p.Launch.TraditionalLivelihoodOverride,
		BirthRegisteredOverride:       p.Launch.BirthRegisteredOverride,
		StudioMode:                    p.Launch.StudioMode,
		CustomGivenEN:                 p.Launch.CustomGivenEN,
		CustomGivenRU:                 p.Launch.CustomGivenRU,
		CustomPatronymicEN:            p.Launch.CustomPatronymicEN,
		CustomPatronymicRU:            p.Launch.CustomPatronymicRU,
		CustomSurname1EN:              p.Launch.CustomSurname1EN,
		CustomSurname1RU:              p.Launch.CustomSurname1RU,
		CustomSurname2EN:              p.Launch.CustomSurname2EN,
		CustomSurname2RU:              p.Launch.CustomSurname2RU,
		InnateIntellect:               p.Launch.InnateIntellect,
		InnatePhysique:                p.Launch.InnatePhysique,
		InnateCharisma:                p.Launch.InnateCharisma,
		InnateWillpower:               p.Launch.InnateWillpower,
		InnateLuck:                    p.Launch.InnateLuck,
		StartingCashMinor:             p.Launch.StartingCashMinor,
		StartingEducation:             p.Launch.StartingEducation,
		Ironman:                       p.Launch.Ironman,
	}
}

func configThemeToWire(colorMode, colorPolarity string) string {
	switch strings.ToLower(strings.TrimSpace(colorMode)) {
	case "colorblind_okabe_ito":
		if strings.EqualFold(colorPolarity, "light") {
			return "okabe-ito-light"
		}
		return "okabe-ito"
	case "high_contrast":
		if strings.EqualFold(colorPolarity, "light") {
			return "high_contrast_light"
		}
		return "high_contrast"
	default:
		switch strings.ToLower(strings.TrimSpace(colorPolarity)) {
		case "dark":
			return "obsidian"
		case "light":
			return "light"
		default:
			return "auto"
		}
	}
}

func wireThemeToConfig(theme string) (colorMode, colorPolarity string) {
	switch strings.ToLower(strings.TrimSpace(theme)) {
	case "obsidian", "dark":
		return "default", "dark"
	case "light":
		return "default", "light"
	case "okabe-ito", "okabe_ito":
		return "colorblind_okabe_ito", "dark"
	case "okabe-ito-light", "okabe_ito_light":
		return "colorblind_okabe_ito", "light"
	case "high_contrast", "high-contrast":
		return "high_contrast", "dark"
	case "high_contrast_light", "high-contrast-light":
		return "high_contrast", "light"
	default:
		return "default", "auto"
	}
}

func configToWirePrefs(c config.Config) wire.SessionPrefsDTO {
	n := c.Normalized()
	leaveFright := n.LeaveOutFrighteningScenes
	pauseRef := n.PauseAndReflect
	hideAuto := n.HideDecisionCardsAuto
	tutComp := n.TutorialCompleted
	tutHints := n.TutorialHintsEnabled
	audioEn := n.AudioEnabled
	masterVol := n.MasterVolume
	musicVol := n.MusicVolume
	sfxVol := n.SFXVolume
	proMkt := n.ProMarketsMode
	apDef := n.AutopilotDefault
	ms := wire.AutopilotMilestonesDTO{
		MarriageOrProposal:      n.AutopilotMilestones.MarriageOrProposal,
		ChildBirthOrAdoption:    n.AutopilotMilestones.ChildBirthOrAdoption,
		UniversityGraduation:    n.AutopilotMilestones.UniversityGraduation,
		LayoffOrTermination:     n.AutopilotMilestones.LayoffOrTermination,
		ArrestIndictmentAudit:   n.AutopilotMilestones.ArrestIndictmentAudit,
		InternationalRelocation: n.AutopilotMilestones.InternationalRelocation,
		ChronicIllnessOrCrisis:  n.AutopilotMilestones.ChronicIllnessOrCrisis,
		DeathOrHeirSelection:    n.AutopilotMilestones.DeathOrHeirSelection,
	}
	return wire.SessionPrefsDTO{
		Lang:                      n.Language,
		DisplayCurrency:           n.DisplayCurrency,
		DisplayPriceBasis:         n.DisplayPriceBasis,
		Units:                     n.MeasurementUnits,
		Theme:                     configThemeToWire(n.ColorMode, n.ColorPolarity),
		ContentFilter:             n.ContentFilter,
		LeaveOutFrighteningScenes: &leaveFright,
		PauseAndReflect:           &pauseRef,
		HideDecisionCardsAuto:     &hideAuto,
		DefaultPlaySpeed:          n.DefaultPlaySpeed,
		BreakReminderMinutes:      n.BreakReminderMinutes,
		FontScale:                 n.FontScale,
		TutorialCompleted:         &tutComp,
		TutorialHintsEnabled:      &tutHints,
		AudioEnabled:              &audioEn,
		MasterVolume:              &masterVol,
		MusicVolume:               &musicVol,
		SFXVolume:                 &sfxVol,
		AutoInvestMode:            n.AutoInvestMode,
		AutoInvestBasis:           n.AutoInvestBasis,
		AutoInvestPct:             n.AutoInvestPct,
		AutoInvestReserveMonths:   n.AutoInvestReserveMonths,
		DefaultCadence:            n.DefaultCadence,
		StorytellerPreset:         n.StorytellerPreset,
		DefaultBirthRegion:        n.DefaultBirthRegion,
		ProMarketsMode:            &proMkt,
		AutopilotDefault:          &apDef,
		AutopilotPreset:           n.AutopilotPreset,
		AutopilotMilestoneMode:    n.AutopilotMilestoneMode,
		AutopilotMilestones:       &ms,
		PronounPolicy:             n.PronounPolicy,
	}
}

func applyWirePrefsToConfig(c *config.Config, p wire.SessionPrefsDTO) {
	if c == nil {
		return
	}
	if strings.TrimSpace(p.Lang) != "" {
		c.Language = p.Lang
	}
	if strings.TrimSpace(p.DisplayCurrency) != "" {
		c.DisplayCurrency = p.DisplayCurrency
	}
	if strings.TrimSpace(p.DisplayPriceBasis) != "" {
		c.DisplayPriceBasis = p.DisplayPriceBasis
	}
	if strings.TrimSpace(p.Units) != "" {
		c.MeasurementUnits = p.Units
	}
	if strings.TrimSpace(p.Theme) != "" {
		c.ColorMode, c.ColorPolarity = wireThemeToConfig(p.Theme)
	}
	if strings.TrimSpace(p.ContentFilter) != "" {
		c.ContentFilter = p.ContentFilter
	}
	if p.LeaveOutFrighteningScenes != nil {
		c.LeaveOutFrighteningScenes = *p.LeaveOutFrighteningScenes
	}
	if p.PauseAndReflect != nil {
		c.PauseAndReflect = *p.PauseAndReflect
	}
	if p.HideDecisionCardsAuto != nil {
		c.HideDecisionCardsAuto = *p.HideDecisionCardsAuto
	}
	if p.DefaultPlaySpeed > 0 {
		c.DefaultPlaySpeed = p.DefaultPlaySpeed
	}
	if p.BreakReminderMinutes >= 0 {
		c.BreakReminderMinutes = p.BreakReminderMinutes
	}
	if p.FontScale >= 90 && p.FontScale <= 130 {
		c.FontScale = p.FontScale
	}
	if p.TutorialCompleted != nil {
		c.TutorialCompleted = *p.TutorialCompleted
	}
	if p.TutorialHintsEnabled != nil {
		c.TutorialHintsEnabled = *p.TutorialHintsEnabled
	}
	if p.AudioEnabled != nil {
		c.AudioEnabled = *p.AudioEnabled
	}
	if p.MasterVolume != nil {
		c.MasterVolume = *p.MasterVolume
	}
	if p.MusicVolume != nil {
		c.MusicVolume = *p.MusicVolume
	}
	if p.SFXVolume != nil {
		c.SFXVolume = *p.SFXVolume
	}
	if strings.TrimSpace(p.AutoInvestMode) != "" {
		c.AutoInvestMode = p.AutoInvestMode
	}
	if strings.TrimSpace(p.AutoInvestBasis) != "" {
		c.AutoInvestBasis = p.AutoInvestBasis
	}
	if p.AutoInvestPct > 0 {
		c.AutoInvestPct = p.AutoInvestPct
	}
	if p.AutoInvestReserveMonths > 0 {
		c.AutoInvestReserveMonths = p.AutoInvestReserveMonths
	}
	if strings.TrimSpace(p.DefaultCadence) != "" {
		c.DefaultCadence = p.DefaultCadence
	}
	if strings.TrimSpace(p.StorytellerPreset) != "" {
		c.StorytellerPreset = p.StorytellerPreset
	}
	if strings.TrimSpace(p.DefaultBirthRegion) != "" {
		c.DefaultBirthRegion = p.DefaultBirthRegion
	}
	if p.ProMarketsMode != nil {
		c.ProMarketsMode = *p.ProMarketsMode
	}
	if p.AutopilotDefault != nil {
		c.AutopilotDefault = *p.AutopilotDefault
	}
	if strings.TrimSpace(p.AutopilotPreset) != "" {
		c.AutopilotPreset = p.AutopilotPreset
	}
	if strings.TrimSpace(p.AutopilotMilestoneMode) != "" {
		c.AutopilotMilestoneMode = p.AutopilotMilestoneMode
	}
	if p.AutopilotMilestones != nil {
		c.AutopilotMilestoneMode = "custom"
		c.AutopilotMilestones = config.AutopilotMilestones{
			MarriageOrProposal:      p.AutopilotMilestones.MarriageOrProposal,
			ChildBirthOrAdoption:    p.AutopilotMilestones.ChildBirthOrAdoption,
			UniversityGraduation:    p.AutopilotMilestones.UniversityGraduation,
			LayoffOrTermination:     p.AutopilotMilestones.LayoffOrTermination,
			ArrestIndictmentAudit:   p.AutopilotMilestones.ArrestIndictmentAudit,
			InternationalRelocation: p.AutopilotMilestones.InternationalRelocation,
			ChronicIllnessOrCrisis:  p.AutopilotMilestones.ChronicIllnessOrCrisis,
			DeathOrHeirSelection:    p.AutopilotMilestones.DeathOrHeirSelection,
		}
	}
	if strings.TrimSpace(p.PronounPolicy) != "" {
		c.PronounPolicy = p.PronounPolicy
	}
}
