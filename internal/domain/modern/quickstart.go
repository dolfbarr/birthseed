package modern

import "strings"

// Canonical Adult Quick-Start presets (v1.6.0).
const (
	QuickStartNone  = ""
	QuickStartAge18 = "age18_uni_trade"
	QuickStartAge25 = "age25_early_career"
	QuickStartAge35 = "age35_mid_family"
	QuickStartAge50 = "age50_late_pivot"
)

// AllQuickStartPresets returns all non-empty Adult Quick-Start preset IDs in deterministic order.
func AllQuickStartPresets() []string {
	return []string{
		QuickStartAge18,
		QuickStartAge25,
		QuickStartAge35,
		QuickStartAge50,
	}
}

// NormalizeQuickStartPreset returns the canonical preset string or "" if unrecognized.
func NormalizeQuickStartPreset(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case QuickStartAge18:
		return QuickStartAge18
	case QuickStartAge25:
		return QuickStartAge25
	case QuickStartAge35:
		return QuickStartAge35
	case QuickStartAge50:
		return QuickStartAge50
	default:
		return QuickStartNone
	}
}

// IsValidQuickStartPreset reports whether preset is empty or a canonical Adult Quick-Start ID.
func IsValidQuickStartPreset(preset string) bool {
	p := strings.ToLower(strings.TrimSpace(preset))
	if p == "" {
		return true
	}
	return NormalizeQuickStartPreset(p) != QuickStartNone
}

// QuickStartStartingAge returns the canonical starting age in years for a Quick-Start preset.
func QuickStartStartingAge(preset string) int {
	switch NormalizeQuickStartPreset(preset) {
	case QuickStartAge18:
		return 18
	case QuickStartAge25:
		return 25
	case QuickStartAge35:
		return 35
	case QuickStartAge50:
		return 50
	default:
		return 0
	}
}
