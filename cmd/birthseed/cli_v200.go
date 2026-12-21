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
	"runtime"
	"strings"
	"syscall"
	"time"

	"birthseed"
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

func runPackcheckCLI(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("birthseed packcheck", flag.ContinueOnError)
	fs.SetOutput(out)

	baseFlag := fs.String("base", "", "comma-separated embedded base pack IDs (e.g. core or core,modern-2026)")
	packsFlag := fs.String("packs", "", "explicit comma-separated pack IDs to validate")
	strictSync := fs.Bool("strict-sync", false, "enable modern-2026 world table sync validation")
	strictI18n := fs.Bool("strict-i18n", false, "enable strict en/ru locale parity validation")
	allowBuiltin := fs.Bool("allow-builtin-override", false, "allow disk packs to shadow embedded core/modern-2026 IDs")
	jsonOut := fs.Bool("json", false, "emit machine-readable JSON validation report")

	if err := fs.Parse(args); err != nil {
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

	if err := fs.Parse(args); err != nil {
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
	res, err := sim.ScaffoldPack(sim.PackScaffoldOptions{
		ID:        packID,
		Kind:      *kindFlag,
		TargetDir: *dirFlag,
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
	packCfg sim.PackLoadConfig,
	seed uint64,
	cadence kernel.TurnCadence,
	lang string,
	out io.Writer,
) int {
	normMode := strings.ToLower(strings.TrimSpace(mode))
	switch normMode {
	case "stdio", "ws", "http", "web":
	default:
		_, _ = fmt.Fprintf(out, "error: invalid --serve mode %q (expected stdio, ws, http, or web)\n", mode)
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
		LicensesText:   birthseed.FormatLicensesOutput(),
	}
	if normMode == "ws" || normMode == "http" || normMode == "web" {
		if err := server.ValidateBindConfig(cfg); err != nil {
			_, _ = fmt.Fprintf(out, "error: %v\n", err)
			return 2
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()

	srv, err := server.New(runCtx, cfg)
	if err != nil {
		_, _ = fmt.Fprintf(out, "server init error: %v\n", err)
		return 1
	}
	defer func() { _ = srv.Close() }()

	if normMode == "stdio" {
		if err := srv.ServeStdio(runCtx, os.Stdin, out); err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "stdio server error: %v\n", err)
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
