package tui

import "birthseed/internal/tui/kit"

// IconMode and IconSet alias internal/tui/kit glyph configuration.
type (
	IconMode = kit.IconMode
	IconSet  = kit.IconSet
)

const (
	IconUnicode = kit.IconUnicode
	IconNerd    = kit.IconNerd
	IconASCII   = kit.IconASCII
)

// IconsFor returns the canonical semantic IconSet for mode.
func IconsFor(mode IconMode) IconSet {
	return kit.IconsFor(mode)
}

// IconModeLabel returns the human-readable localized label for mode.
func IconModeLabel(mode IconMode, ru bool) string {
	return kit.IconModeLabel(mode, ru)
}
