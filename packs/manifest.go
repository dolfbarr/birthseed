package packs

import (
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"birthseed/internal/kernel"
)

// PackKind classifies a scenario, gameplay mod, or pure localization overlay pack.
type PackKind string

const (
	PackKindScenario PackKind = "scenario"
	PackKindMod      PackKind = "mod"
	PackKindLocale   PackKind = "locale"
)

var (
	// ErrPathEscape indicates a disk pack attempted symlink or relative traversal outside --pack-dir.
	ErrPathEscape = errors.New("packs: path escape outside pack root")
	// ErrBuiltinOverrideForbidden indicates a disk pack attempted to shadow an embedded pack without opt-in.
	ErrBuiltinOverrideForbidden = errors.New("packs: overriding embedded pack requires allow_builtin_override")
	// ErrLocalePackGameplayFile indicates a kind: "locale" pack shipped forbidden gameplay YAML files.
	ErrLocalePackGameplayFile = errors.New("packs: locale pack must not include gameplay YAML files")

	packIDPattern  = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
	bcp47Pattern   = regexp.MustCompile(`^[a-z]{2,3}(-[a-z0-9]{2,8})?$`)
	embeddedPackID = map[string]bool{"core": true, "modern-2026": true}
)

// PackVersion accepts either a legacy integer (1 -> "1.0.0") or a SemVer string ("1.2.3").
type PackVersion string

func (v *PackVersion) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.ScalarNode {
		return fmt.Errorf("pack version must be scalar string or int")
	}
	raw := strings.TrimSpace(value.Value)
	if raw == "" {
		*v = "1.0.0"
		return nil
	}
	if n, err := strconv.Atoi(raw); err == nil {
		if n < 0 {
			return fmt.Errorf("pack version must be non-negative: %d", n)
		}
		*v = PackVersion(fmt.Sprintf("%d.0.0", n))
		return nil
	}
	if _, err := kernel.ParseSemVer(raw); err != nil {
		return fmt.Errorf("invalid pack version %q: %w", raw, err)
	}
	*v = PackVersion(raw)
	return nil
}

// PackDependency accepts either a v1 string ("core") or v2 mapping ({id: "modern-2026", version: ">=1.0.0"}).
type PackDependency struct {
	ID      string `yaml:"id" json:"id"`
	Version string `yaml:"version,omitempty" json:"version,omitempty"`
}

func (d *PackDependency) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		d.ID = strings.TrimSpace(value.Value)
		d.Version = ""
		return nil
	case yaml.MappingNode:
		type rawDep struct {
			ID      string `yaml:"id"`
			Version string `yaml:"version"`
		}
		var rd rawDep
		if err := value.Decode(&rd); err != nil {
			return err
		}
		d.ID = strings.TrimSpace(rd.ID)
		d.Version = strings.TrimSpace(rd.Version)
		return nil
	default:
		return fmt.Errorf("depends_on entry must be string or {id, version} mapping")
	}
}

// WorldDataManifestConfig configures optional custom SQLite worlddata or disables Earth SimLOD.
type WorldDataManifestConfig struct {
	SQLitePath          string `yaml:"sqlite_path,omitempty" json:"sqlite_path,omitempty"`
	DisableDefaultEarth bool   `yaml:"disable_default_earth,omitempty" json:"disable_default_earth,omitempty"`
}

// PackMergePolicy governs explicit cross-pack override permissions.
type PackMergePolicy struct {
	AllowOverride []string `yaml:"allow_override,omitempty" json:"allow_override,omitempty"`
}

// PackTombstones removes upstream IDs deterministically before merging the current pack's YAMLs.
type PackTombstones struct {
	Stats     []string `yaml:"stats,omitempty" json:"stats,omitempty"`
	Resources []string `yaml:"resources,omitempty" json:"resources,omitempty"`
	Items     []string `yaml:"items,omitempty" json:"items,omitempty"`
	Countries []string `yaml:"countries,omitempty" json:"countries,omitempty"`
	Cities    []string `yaml:"cities,omitempty" json:"cities,omitempty"`
	Sectors   []string `yaml:"sectors,omitempty" json:"sectors,omitempty"`
	Faculties []string `yaml:"faculties,omitempty" json:"faculties,omitempty"`
	Careers   []string `yaml:"careers,omitempty" json:"careers,omitempty"`
	Storylets []string `yaml:"storylets,omitempty" json:"storylets,omitempty"`
	MNCs      []string `yaml:"mncs,omitempty" json:"mncs,omitempty"`
	Scenarios []string `yaml:"scenarios,omitempty" json:"scenarios,omitempty"`
}

// PackLoadLimits enforces disk safety budgets for untrusted community packs.
type PackLoadLimits struct {
	MaxPacks                int
	MaxDependencyDepth      int
	MaxSingleFileBytes      int64
	MaxTotalBundleBytes     int64
	MaxWorldDataBytes       int64
	MaxEntriesPerCollection int
}

// DefaultPackLoadLimits returns the canonical Mod Pack SDK safety quotas (V200 spec §2.3).
func DefaultPackLoadLimits() PackLoadLimits {
	return PackLoadLimits{
		MaxPacks:                32,
		MaxDependencyDepth:      8,
		MaxSingleFileBytes:      MaxPackYAMLBytes,
		MaxTotalBundleBytes:     128 << 20,
		MaxWorldDataBytes:       256 << 20,
		MaxEntriesPerCollection: 50_000,
	}
}

func (l PackLoadLimits) normalized() PackLoadLimits {
	def := DefaultPackLoadLimits()
	if l.MaxPacks <= 0 {
		l.MaxPacks = def.MaxPacks
	}
	if l.MaxDependencyDepth <= 0 {
		l.MaxDependencyDepth = def.MaxDependencyDepth
	}
	if l.MaxSingleFileBytes <= 0 {
		l.MaxSingleFileBytes = def.MaxSingleFileBytes
	}
	if l.MaxTotalBundleBytes <= 0 {
		l.MaxTotalBundleBytes = def.MaxTotalBundleBytes
	}
	if l.MaxWorldDataBytes <= 0 {
		l.MaxWorldDataBytes = def.MaxWorldDataBytes
	}
	if l.MaxEntriesPerCollection <= 0 {
		l.MaxEntriesPerCollection = def.MaxEntriesPerCollection
	}
	return l
}

// PackSource binds a discovered pack ID to its backing fs.FS root and relative directory.
type PackSource struct {
	ID       string
	FS       fs.FS
	SubDir   string
	Origin   string // "embedded" | "disk"
	DiskPath string // absolute host path when Origin == "disk"
	Manifest PackManifest
}

// LoadOptions configures layered embedded + disk pack resolution (`--pack-dir`, `--packs`).
type LoadOptions struct {
	PackDirs             []string
	PackIDs              []string // optional explicit pack selection; auto-closes depends_on
	BaseEmbedded         []string // defaults to ["core", "modern-2026"] unless empty slice explicitly passed when PackIDs set
	AllowBuiltinOverride bool
	EngineVersion        string
	Limits               PackLoadLimits
}

// CheckOptions configures tiered packcheck validation behavior.
type CheckOptions struct {
	StrictSync bool
	StrictI18n bool
}

// CheckDiagnostic is one structured validation issue emitted by packcheck --json.
type CheckDiagnostic struct {
	Severity string `json:"severity"`
	Code     string `json:"code"`
	Message  string `json:"message"`
}

func (m PackManifest) EffectiveKind() PackKind {
	if m.Kind != "" {
		return m.Kind
	}
	if len(m.DependsOn) > 0 {
		return PackKindMod
	}
	return PackKindScenario
}

func (m PackManifest) EffectiveVersion() string {
	if m.Version == "" {
		return "1.0.0"
	}
	return string(m.Version)
}

func (m PackManifest) AllowsOverride(collection string) bool {
	if m.EffectiveKind() == PackKindLocale {
		return false
	}
	if m.MergePolicy == nil || len(m.MergePolicy.AllowOverride) == 0 {
		return true
	}
	return slices.Contains(m.MergePolicy.AllowOverride, collection)
}
