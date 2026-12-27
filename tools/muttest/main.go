package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func runCLI(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("muttest", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		pkgList        string
		allFlag        bool
		diffRef        string
		workers        int
		maxPerFile     int
		maxPerPkg      int
		timeout        time.Duration
		reportMD       string
		reportJSON     string
		repoRoot       string
		goBin          string
		failOnSurvived bool
	)
	fs.StringVar(&pkgList, "pkg", "", "comma-separated Go packages to mutate (e.g. ./internal/kernel,./internal/i18n)")
	fs.BoolVar(&allFlag, "all", false, "mutate all core pure-logic packages")
	fs.StringVar(&diffRef, "diff", "", "mutate only non-test Go lines changed relative to git ref (e.g. HEAD~1)")
	fs.IntVar(&workers, "workers", 4, "number of parallel isolated mutation workers")
	fs.IntVar(&maxPerFile, "max-per-file", 0, "optional cap on mutations sampled per file (0 = unlimited)")
	fs.IntVar(&maxPerPkg, "max-per-pkg", 0, "optional cap on mutations sampled per package (0 = unlimited)")
	fs.DurationVar(&timeout, "timeout", 15*time.Second, "per-mutant go test timeout")
	fs.StringVar(&reportMD, "report-md", "", "path to write Markdown summary report")
	fs.StringVar(&reportJSON, "report-json", "", "path to write JSON summary report")
	fs.StringVar(&repoRoot, "repo-root", ".", "repository root directory")
	fs.StringVar(&goBin, "go-bin", "go", "go executable path")
	fs.BoolVar(&failOnSurvived, "fail-on-survived", false, "exit non-zero if any mutant survives (defaults to true in --diff mode)")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	failExplicit := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "fail-on-survived" {
			failExplicit = true
		}
	})

	cfg := RunnerConfig{
		RepoRoot:   repoRoot,
		GoBin:      goBin,
		Workers:    workers,
		MaxPerFile: maxPerFile,
		MaxPerPkg:  maxPerPkg,
		Timeout:    timeout,
	}

	switch {
	case strings.TrimSpace(diffRef) != "":
		cfg.DiffRef = strings.TrimSpace(diffRef)
		cfg.ModeLabel = "diff:" + cfg.DiffRef
		if !failExplicit {
			failOnSurvived = true
		}
	case allFlag:
		cfg.Packages = CoreBaselinePackages()
		cfg.ModeLabel = "all"
	case strings.TrimSpace(pkgList) != "":
		for _, p := range strings.Split(pkgList, ",") {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				cfg.Packages = append(cfg.Packages, trimmed)
			}
		}
		cfg.ModeLabel = "pkg"
	default:
		_, _ = fmt.Fprintln(stderr, "muttest: specify one of --all, --pkg <list>, or --diff <git-ref>")
		return 2
	}

	rep, err := Run(ctx, cfg)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "muttest error: %v\n", err)
		return 1
	}

	if err := WriteReports(rep, reportMD, reportJSON); err != nil {
		_, _ = fmt.Fprintf(stderr, "muttest report error: %v\n", err)
		return 1
	}

	_, _ = fmt.Fprintf(stdout, "muttest (%s): score=%.1f%% total=%d killed=%d timeout=%d survived=%d compile_error=%d\n",
		rep.Mode, rep.MutationScore, rep.Total, rep.Killed, rep.Timeout, rep.Survived, rep.CompileError)
	if failOnSurvived && rep.Survived > 0 {
		_, _ = fmt.Fprintf(stderr, "muttest: FAILED — %d surviving mutant(s) detected (zero-surviving-mutants policy)\n", rep.Survived)
		return 1
	}
	return 0
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(runCLI(ctx, os.Args[1:], os.Stdout, os.Stderr))
}
