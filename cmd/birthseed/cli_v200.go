package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim"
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

func runServeCLI(
	mode, listenAddr string,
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
		listenAddr = "127.0.0.1:7777"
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
	}
	if normMode == "ws" || normMode == "http" || normMode == "web" {
		if err := server.ValidateBindConfig(cfg); err != nil {
			_, _ = fmt.Fprintf(out, "error: %v\n", err)
			return 2
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv, err := server.New(ctx, cfg)
	if err != nil {
		_, _ = fmt.Fprintf(out, "server init error: %v\n", err)
		return 1
	}
	defer func() { _ = srv.Close() }()

	if normMode == "stdio" {
		if err := srv.ServeStdio(ctx, os.Stdin, out); err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "stdio server error: %v\n", err)
			return 1
		}
		return 0
	}
	if normMode == "web" {
		_, _ = fmt.Fprintf(out, "birthseed %s desktop companion GUI listening on http://%s\n", sim.SimVersion, listenAddr)
		if err := webui.Serve(ctx, srv, cfg, listenAddr); err != nil {
			_, _ = fmt.Fprintf(out, "web companion error: %v\n", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprintf(out, "birthseed %s rpc server listening on http://%s (ws://%s/ws)\n", sim.SimVersion, listenAddr, listenAddr)
	if err := srv.ServeHTTP(ctx, listenAddr); err != nil {
		_, _ = fmt.Fprintf(out, "http server error: %v\n", err)
		return 1
	}
	return 0
}
