package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// MutantStatus classifies the outcome of executing tests against a single mutant.
type MutantStatus string

const (
	StatusKilled       MutantStatus = "killed"
	StatusSurvived     MutantStatus = "survived"
	StatusTimeout      MutantStatus = "timeout"
	StatusCompileError MutantStatus = "compile_error"
)

// MutantResult holds the full outcome of a single evaluated mutation.
type MutantResult struct {
	Site     MutationSite `json:"site"`
	Status   MutantStatus `json:"status"`
	Duration string       `json:"duration"`
	Detail   string       `json:"detail,omitempty"`
}

// PackageSummary aggregates mutation statistics for a single Go package.
type PackageSummary struct {
	Package       string  `json:"package"`
	Total         int     `json:"total"`
	Killed        int     `json:"killed"`
	Survived      int     `json:"survived"`
	Timeout       int     `json:"timeout"`
	CompileError  int     `json:"compile_error"`
	MutationScore float64 `json:"mutation_score"`
}

// RunReport is the complete report emitted by a muttest invocation.
type RunReport struct {
	GeneratedAt   string           `json:"generated_at"`
	Mode          string           `json:"mode"`
	MaxPerFile    int              `json:"max_per_file"`
	Workers       int              `json:"workers"`
	Total         int              `json:"total"`
	Killed        int              `json:"killed"`
	Survived      int              `json:"survived"`
	Timeout       int              `json:"timeout"`
	CompileError  int              `json:"compile_error"`
	MutationScore float64          `json:"mutation_score"`
	Packages      []PackageSummary `json:"packages"`
	Survivors     []MutantResult   `json:"survivors,omitempty"`
}

// RunnerConfig controls mutation discovery and execution.
type RunnerConfig struct {
	RepoRoot   string
	GoBin      string
	Packages   []string
	DiffRef    string
	Workers    int
	MaxPerFile int
	MaxPerPkg  int
	Timeout    time.Duration
	ModeLabel  string
}

type overlayFile struct {
	Replace map[string]string `json:"Replace"`
}

// CoreBaselinePackages returns the default core pure-logic Go packages mutated under --all.
func CoreBaselinePackages() []string {
	return []string{
		"./internal/kernel",
		"./internal/i18n",
		"./internal/config",
		"./internal/statsdb",
		"./internal/domain/modern",
		"./internal/storage",
		"./internal/sim/wire",
	}
}

// CollectPackageFiles lists non-test, non-generated Go files in pkgDir in deterministic order.
func CollectPackageFiles(repoRoot, pkg string) ([]string, error) {
	relDir := strings.TrimPrefix(filepath.ToSlash(pkg), "./")
	absDir := filepath.Join(repoRoot, filepath.FromSlash(relDir))
	entries, err := os.ReadDir(absDir)
	if err != nil {
		return nil, fmt.Errorf("read package dir %s: %w", pkg, err)
	}
	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		files = append(files, filepath.ToSlash(filepath.Join(relDir, name)))
	}
	slices.Sort(files)
	return files, nil
}

// DiscoverAllTargetSites builds the deterministic list of MutationSites according to cfg.
func DiscoverAllTargetSites(ctx context.Context, cfg RunnerConfig) ([]MutationSite, error) {
	var allSites []MutationSite

	if cfg.DiffRef != "" {
		changed, err := DiffChangedLines(ctx, cfg.RepoRoot, cfg.DiffRef)
		if err != nil {
			return nil, err
		}
		var files []string
		for f := range changed {
			files = append(files, f)
		}
		slices.Sort(files)
		for _, relFile := range files {
			absFile := filepath.Join(cfg.RepoRoot, filepath.FromSlash(relFile))
			if _, statErr := os.Stat(absFile); errors.Is(statErr, fs.ErrNotExist) {
				continue
			}
			src, err := ReadSourceFile(absFile)
			if err != nil {
				return nil, err
			}
			pkgDir := "./" + filepath.ToSlash(filepath.Dir(relFile))
			if pkgDir == "./." {
				pkgDir = "."
			}
			sites, err := DiscoverMutations(relFile, pkgDir, src, changed[relFile])
			if err != nil {
				return nil, err
			}
			allSites = append(allSites, SampleSites(sites, cfg.MaxPerFile)...)
		}
		return allSites, nil
	}

	pkgs := slices.Clone(cfg.Packages)
	slices.Sort(pkgs)
	for _, pkg := range pkgs {
		files, err := CollectPackageFiles(cfg.RepoRoot, pkg)
		if err != nil {
			return nil, err
		}
		var pkgSites []MutationSite
		for _, relFile := range files {
			absFile := filepath.Join(cfg.RepoRoot, filepath.FromSlash(relFile))
			src, err := ReadSourceFile(absFile)
			if err != nil {
				return nil, err
			}
			sites, err := DiscoverMutations(relFile, pkg, src, nil)
			if err != nil {
				return nil, err
			}
			pkgSites = append(pkgSites, SampleSites(sites, cfg.MaxPerFile)...)
		}
		allSites = append(allSites, SampleSites(pkgSites, cfg.MaxPerPkg)...)
	}
	return allSites, nil
}

// Run executes mutation testing against all discovered sites using isolated `-overlay` temp files.
// The real workspace files are never modified.
func Run(ctx context.Context, cfg RunnerConfig) (RunReport, error) {
	if cfg.GoBin == "" {
		cfg.GoBin = "go"
	}
	if cfg.Workers <= 0 {
		cfg.Workers = 4
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 15 * time.Second
	}
	absRoot, err := filepath.Abs(cfg.RepoRoot)
	if err != nil {
		return RunReport{}, fmt.Errorf("resolve repo root: %w", err)
	}
	cfg.RepoRoot = absRoot

	sites, err := DiscoverAllTargetSites(ctx, cfg)
	if err != nil {
		return RunReport{}, err
	}

	// Cache original source bytes per file to avoid redundant reads across workers.
	sourceCache := make(map[string][]byte)
	for _, s := range sites {
		if _, ok := sourceCache[s.File]; !ok {
			raw, readErr := ReadSourceFile(filepath.Join(cfg.RepoRoot, filepath.FromSlash(s.File)))
			if readErr != nil {
				return RunReport{}, readErr
			}
			sourceCache[s.File] = raw
		}
	}

	// Shared parent temp dir for all worker overlays; always removed on return.
	tempRoot, err := os.MkdirTemp("", "birthseed-muttest-*")
	if err != nil {
		return RunReport{}, fmt.Errorf("create temp root: %w", err)
	}
	defer func() { _ = os.RemoveAll(tempRoot) }()

	warmPackageBuildCache(ctx, cfg, sites)

	results := make([]MutantResult, len(sites))
	jobs := make(chan int, len(sites))
	for i := range sites {
		jobs <- i
	}
	close(jobs)

	workerCount := min(cfg.Workers, max(1, len(sites)))
	var wg sync.WaitGroup
	for w := 0; w < workerCount; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for idx := range jobs {
				if ctx.Err() != nil {
					results[idx] = MutantResult{
						Site:   sites[idx],
						Status: StatusTimeout,
						Detail: "cancelled",
					}
					continue
				}
				results[idx] = evaluateMutant(ctx, cfg, tempRoot, workerID, idx, sites[idx], sourceCache[sites[idx].File])
			}
		}(w)
	}
	wg.Wait()

	return AggregateReport(cfg, results), nil
}

// warmPackageBuildCache pre-compiles target test packages once before parallel workers start
// so cold Go build cache compilation does not starve per-mutant timeouts on low-vCPU runners.
func warmPackageBuildCache(ctx context.Context, cfg RunnerConfig, sites []MutationSite) {
	if len(sites) == 0 || ctx.Err() != nil {
		return
	}
	seen := make(map[string]struct{}, len(sites))
	pkgs := make([]string, 0, len(sites))
	for _, s := range sites {
		if _, ok := seen[s.Package]; ok {
			continue
		}
		seen[s.Package] = struct{}{}
		pkgs = append(pkgs, s.Package)
	}
	slices.Sort(pkgs)
	args := append([]string{"test", "-run=^$", "-count=1"}, pkgs...)
	warmCtx, cancel := context.WithTimeout(ctx, max(cfg.Timeout*2, 30*time.Second))
	defer cancel()
	cmd := exec.CommandContext(warmCtx, cfg.GoBin, args...) // #nosec G204 -- controlled Go binary and repo packages
	cmd.Dir = cfg.RepoRoot
	_, _ = cmd.CombinedOutput()
}

func evaluateMutant(
	parentCtx context.Context,
	cfg RunnerConfig,
	tempRoot string,
	workerID int,
	mutantIdx int,
	site MutationSite,
	origSrc []byte,
) MutantResult {
	start := time.Now()
	mutatedSrc, err := ApplyMutation(site.File, origSrc, site)
	if err != nil {
		return MutantResult{
			Site:     site,
			Status:   StatusCompileError,
			Duration: time.Since(start).Round(time.Millisecond).String(),
			Detail:   err.Error(),
		}
	}

	workDir := filepath.Join(tempRoot, fmt.Sprintf("w%d-m%d", workerID, mutantIdx))
	if err := os.MkdirAll(workDir, 0o750); err != nil {
		return MutantResult{
			Site:     site,
			Status:   StatusCompileError,
			Duration: time.Since(start).Round(time.Millisecond).String(),
			Detail:   err.Error(),
		}
	}
	defer func() { _ = os.RemoveAll(workDir) }()

	mutFile := filepath.Join(workDir, filepath.Base(site.File))
	if err := os.WriteFile(mutFile, mutatedSrc, 0o600); err != nil {
		return MutantResult{
			Site:     site,
			Status:   StatusCompileError,
			Duration: time.Since(start).Round(time.Millisecond).String(),
			Detail:   err.Error(),
		}
	}

	absTarget := filepath.Join(cfg.RepoRoot, filepath.FromSlash(site.File))
	ovBytes, err := json.Marshal(overlayFile{
		Replace: map[string]string{
			absTarget: mutFile,
		},
	})
	if err != nil {
		return MutantResult{
			Site:     site,
			Status:   StatusCompileError,
			Duration: time.Since(start).Round(time.Millisecond).String(),
			Detail:   err.Error(),
		}
	}
	ovPath := filepath.Join(workDir, "overlay.json")
	if err := os.WriteFile(ovPath, ovBytes, 0o600); err != nil {
		return MutantResult{
			Site:     site,
			Status:   StatusCompileError,
			Duration: time.Since(start).Round(time.Millisecond).String(),
			Detail:   err.Error(),
		}
	}

	runCtx, cancel := context.WithTimeout(parentCtx, cfg.Timeout)
	defer cancel()

	args := []string{"test", "-count=1", "-failfast", "-overlay", ovPath, site.Package}
	if pkgUsesRapid(cfg.RepoRoot, site.Package) {
		args = append(args, "-rapid.nofailfile")
	}
	cmd := exec.CommandContext(runCtx, cfg.GoBin, args...) // #nosec G204 -- controlled Go binary and repo package
	cmd.Dir = cfg.RepoRoot
	outBytes, runErr := cmd.CombinedOutput()
	elapsed := time.Since(start).Round(time.Millisecond).String()
	status, detail := classifyTestOutcome(runCtx.Err(), runErr, string(outBytes))
	return MutantResult{
		Site:     site,
		Status:   status,
		Duration: elapsed,
		Detail:   detail,
	}
}

func pkgUsesRapid(repoRoot, pkg string) bool {
	relDir := strings.TrimPrefix(filepath.ToSlash(pkg), "./")
	absDir := filepath.Join(repoRoot, filepath.FromSlash(relDir))
	entries, err := os.ReadDir(absDir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		raw, rErr := os.ReadFile(filepath.Join(absDir, e.Name())) // #nosec G304 -- local repo test file
		if rErr == nil && strings.Contains(string(raw), `"pgregory.net/rapid"`) {
			return true
		}
	}
	return false
}

func classifyTestOutcome(ctxErr, runErr error, output string) (MutantStatus, string) {
	if errors.Is(ctxErr, context.DeadlineExceeded) || strings.Contains(output, "test timed out") {
		return StatusTimeout, "test timed out"
	}
	if runErr == nil {
		return StatusSurvived, ""
	}
	if strings.Contains(output, "[build failed]") || strings.Contains(output, "[setup failed]") {
		return StatusCompileError, firstErrorLine(output)
	}
	return StatusKilled, firstErrorLine(output)
}

func firstErrorLine(out string) string {
	for _, line := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "# ") {
			continue
		}
		if len(trimmed) > 180 {
			return trimmed[:180]
		}
		return trimmed
	}
	return ""
}

// ComputeMutationScore calculates (killed + timeout) / (killed + timeout + survived) * 100.
func ComputeMutationScore(killed, survived, timeout int) float64 {
	denom := killed + survived + timeout
	if denom == 0 {
		return 100.0
	}
	return float64(killed+timeout) * 100.0 / float64(denom)
}

// AggregateReport summarizes individual MutantResults by package and overall.
func AggregateReport(cfg RunnerConfig, results []MutantResult) RunReport {
	byPkg := make(map[string]*PackageSummary)
	var survivors []MutantResult

	rep := RunReport{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Mode:        cfg.ModeLabel,
		MaxPerFile:  cfg.MaxPerFile,
		Workers:     cfg.Workers,
	}

	for _, r := range results {
		ps, ok := byPkg[r.Site.Package]
		if !ok {
			ps = &PackageSummary{Package: r.Site.Package}
			byPkg[r.Site.Package] = ps
		}
		ps.Total++
		rep.Total++
		switch r.Status {
		case StatusKilled:
			ps.Killed++
			rep.Killed++
		case StatusSurvived:
			ps.Survived++
			rep.Survived++
			survivors = append(survivors, r)
		case StatusTimeout:
			ps.Timeout++
			rep.Timeout++
		case StatusCompileError:
			ps.CompileError++
			rep.CompileError++
		}
	}

	pkgNames := make([]string, 0, len(byPkg))
	for name := range byPkg {
		pkgNames = append(pkgNames, name)
	}
	slices.Sort(pkgNames)

	rep.Packages = make([]PackageSummary, 0, len(pkgNames))
	for _, name := range pkgNames {
		ps := byPkg[name]
		ps.MutationScore = ComputeMutationScore(ps.Killed, ps.Survived, ps.Timeout)
		rep.Packages = append(rep.Packages, *ps)
	}
	rep.MutationScore = ComputeMutationScore(rep.Killed, rep.Survived, rep.Timeout)
	rep.Survivors = survivors
	return rep
}
