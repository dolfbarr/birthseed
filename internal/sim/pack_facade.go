package sim

import (
	"context"
	"fmt"
	"strings"

	"birthseed/internal/kernel"
	"birthseed/internal/storage"
	"birthseed/packs"
)

// PackLoadConfig exposes Mod Pack SDK disk/embedded loading to cmd/* without violating cmd_isolation DAG rules.
type PackLoadConfig struct {
	PackDirs             []string
	PackIDs              []string
	BaseEmbedded         []string
	AllowBuiltinOverride bool
}

// PackCheckOptions configures offline `birthseed packcheck` validation strictness.
type PackCheckOptions struct {
	StrictSync bool
	StrictI18n bool
}

// PackCheckDiagnostic mirrors packs.CheckDiagnostic for JSON CLI output.
type PackCheckDiagnostic struct {
	Severity string `json:"severity"`
	Code     string `json:"code"`
	Message  string `json:"message"`
}

// PackCheckReport summarizes the result of loading and validating one or more layered packs.
type PackCheckReport struct {
	OK              bool                  `json:"ok"`
	Order           []string              `json:"order"`
	SimPackHash     string                `json:"sim_pack_hash"`
	LocaleHash      string                `json:"locale_hash"`
	Languages       []string              `json:"languages"`
	ReserveCurrency kernel.ResourceID     `json:"reserve_currency"`
	Diagnostics     []PackCheckDiagnostic `json:"diagnostics,omitempty"`
}

func (c PackLoadConfig) toPackOptions() packs.LoadOptions {
	return packs.LoadOptions{
		PackDirs:             c.PackDirs,
		PackIDs:              c.PackIDs,
		BaseEmbedded:         c.BaseEmbedded,
		AllowBuiltinOverride: c.AllowBuiltinOverride,
		EngineVersion:        SimVersion,
	}
}

// LoadBundleFromPackConfig loads and validates a layered pack bundle from embedded + optional disk --pack-dir paths.
func LoadBundleFromPackConfig(cfg PackLoadConfig) (*packs.LoadedBundle, error) {
	if len(cfg.PackDirs) == 0 && len(cfg.PackIDs) == 0 && len(cfg.BaseEmbedded) == 0 {
		return packs.LoadEmbeddedModern()
	}
	bundle, err := packs.LoadLayered(cfg.toPackOptions())
	if err != nil {
		return nil, err
	}
	if err := packs.Check(bundle); err != nil {
		return nil, err
	}
	if bundle.WorldDataSQLitePath != "" {
		if err := validateWorldDataSQLiteFile(bundle.WorldDataSQLitePath, bundle.WorldDataSQLiteSHA256); err != nil {
			return nil, err
		}
	}
	return bundle, nil
}

func validateWorldDataSQLiteFile(path, expectedSHA256 string) error {
	ctx := context.Background()
	st, err := storage.OpenWorldDataStoreVerified(ctx, path, expectedSHA256)
	if err != nil {
		return fmt.Errorf("worlddata sqlite %q invalid: %w", path, err)
	}
	defer func() { _ = st.Close() }()
	if _, _, err := st.Counts(ctx); err != nil {
		return fmt.Errorf("worlddata sqlite %q schema check failed: %w", path, err)
	}
	return nil
}

// NewEngineFromPackConfig constructs a headless Engine from cfg (falling back to modern-2026 when empty).
func NewEngineFromPackConfig(cfg PackLoadConfig, seed uint64, cadence kernel.TurnCadence) (*Engine, error) {
	bundle, err := LoadBundleFromPackConfig(cfg)
	if err != nil {
		return nil, err
	}
	return NewEngineFromBundle(bundle, seed, cadence)
}

// NewPlayableEngineFromPackConfig constructs a playable Engine from cfg and spawns the initial actor.
func NewPlayableEngineFromPackConfig(cfg PackLoadConfig, seed uint64, cadence kernel.TurnCadence, opts LaunchOptions) (*Engine, error) {
	bundle, err := LoadBundleFromPackConfig(cfg)
	if err != nil {
		return nil, err
	}
	return NewPlayableEngineFromBundle(bundle, seed, cadence, opts)
}

// PackScaffoldOptions mirrors packs.PackScaffoldOptions across the sim boundary.
type PackScaffoldOptions = packs.PackScaffoldOptions

// PackScaffoldResult mirrors packs.PackScaffoldResult across the sim boundary.
type PackScaffoldResult = packs.PackScaffoldResult

// PackInfo mirrors packs.DiscoveredPack across the sim boundary for Launch Screen Pack Manager.
type PackInfo = packs.DiscoveredPack

// ScaffoldPack writes a valid starter pack directory via packs.ScaffoldPack.
func ScaffoldPack(opts PackScaffoldOptions) (PackScaffoldResult, error) {
	if opts.EngineVersion == "" {
		opts.EngineVersion = SimVersion
	}
	return packs.ScaffoldPack(opts)
}

// DiscoverPacks enumerates embedded and disk packs inside dirs for UI/CLI pack managers.
func DiscoverPacks(dirs []string) []PackInfo {
	return packs.DiscoverPacks(dirs, SimVersion)
}

// RunPackCheck loads and statically validates a pack configuration, returning a structured report.
func RunPackCheck(cfg PackLoadConfig, opts PackCheckOptions) (PackCheckReport, error) {
	bundle, err := packs.LoadLayered(cfg.toPackOptions())
	if err != nil {
		return PackCheckReport{
			OK: false,
			Diagnostics: []PackCheckDiagnostic{{
				Severity: "error",
				Code:     "LOAD_FAILED",
				Message:  err.Error(),
			}},
		}, err
	}
	rawDiags := packs.CheckDiagnostics(bundle, packs.CheckOptions{
		StrictSync: opts.StrictSync,
		StrictI18n: opts.StrictI18n,
	})
	diags := make([]PackCheckDiagnostic, 0, len(rawDiags))
	for _, d := range rawDiags {
		diags = append(diags, PackCheckDiagnostic{
			Severity: d.Severity,
			Code:     d.Code,
			Message:  d.Message,
		})
	}
	if bundle.WorldDataSQLitePath != "" {
		if wdErr := validateWorldDataSQLiteFile(bundle.WorldDataSQLitePath, bundle.WorldDataSQLiteSHA256); wdErr != nil {
			diags = append(diags, PackCheckDiagnostic{
				Severity: "error",
				Code:     "WORLDDATA_SQLITE_INVALID",
				Message:  wdErr.Error(),
			})
		}
	}
	rep := PackCheckReport{
		OK:              len(diags) == 0,
		Order:           bundle.Order,
		SimPackHash:     bundle.SimPackHash(),
		LocaleHash:      bundle.LocaleHash(),
		Languages:       bundle.Languages(),
		ReserveCurrency: bundle.EffectiveReserveCurrency(),
		Diagnostics:     diags,
	}
	if !rep.OK {
		msgs := make([]string, 0, len(diags))
		for _, d := range diags {
			msgs = append(msgs, d.Message)
		}
		return rep, fmt.Errorf("packcheck failed (%d issue(s)):\n- %s", len(msgs), strings.Join(msgs, "\n- "))
	}
	return rep, nil
}
