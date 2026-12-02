package packs

import "embed"

// EmbeddedFS bundles built-in scenario packs (core + modern-2026).
//
//go:embed core/*.yaml core/locale/*.yaml modern-2026/*.yaml modern-2026/locale/*.yaml
var EmbeddedFS embed.FS
