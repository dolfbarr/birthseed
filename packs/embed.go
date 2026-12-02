package packs

import "embed"

// EmbeddedFS bundles built-in scenario packs (core + incremental modern-2026 slices).
//
//go:embed core/*.yaml core/locale/*.yaml
var EmbeddedFS embed.FS
