package i18n

import (
	"maps"
	"slices"
	"strings"
)

// PluralCategory follows CLDR cardinal plural categories for English and Russian.
type PluralCategory string

const (
	PluralOne   PluralCategory = "one"
	PluralFew   PluralCategory = "few"
	PluralMany  PluralCategory = "many"
	PluralOther PluralCategory = "other"
)

// RequiredPluralForms returns the mandatory CLDR forms for a pluralized entry in lang.
func RequiredPluralForms(lang string) []PluralCategory {
	switch lang {
	case "ru":
		return []PluralCategory{PluralOne, PluralFew, PluralMany, PluralOther}
	default:
		return []PluralCategory{PluralOne, PluralOther}
	}
}

// PluralCategoryFor computes the CLDR cardinal plural category for integer n in lang.
func PluralCategoryFor(lang string, n int64) PluralCategory {
	absN := n
	if absN < 0 {
		absN = -absN
	}
	switch lang {
	case "ru":
		mod10 := absN % 10
		mod100 := absN % 100
		if mod10 == 1 && mod100 != 11 {
			return PluralOne
		}
		if mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14) {
			return PluralFew
		}
		return PluralMany
	default:
		if absN == 1 {
			return PluralOne
		}
		return PluralOther
	}
}

// Entry represents either a flat localized string or a CLDR pluralized form map,
// with optional Russian grammatical gender, preposition preference, and case overrides.
type Entry struct {
	Text   string                    `json:"text,omitempty"`
	Forms  map[PluralCategory]string `json:"forms,omitempty"`
	Gender string                    `json:"gender,omitempty"`
	Prep   string                    `json:"prep,omitempty"`
	Cases  map[string]string         `json:"cases,omitempty"`
}

// IsPlural reports whether entry uses CLDR plural forms.
func (e Entry) IsPlural() bool {
	return len(e.Forms) > 0
}

// Placeholders extracts sorted, deduplicated parameter names referenced across all template directives.
func Placeholders(tmpl string) []string {
	names := extractDirectiveParams(tmpl)
	if len(names) == 0 {
		return nil
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// Catalog holds layered translation bundles by language with automatic fallback to "en".
type Catalog struct {
	Fallback string
	Bundles  map[string]map[string]Entry
	Morph    MorphEngine
}

// NewCatalog creates a Catalog with "en" as default fallback language.
func NewCatalog() *Catalog {
	return &Catalog{
		Fallback: "en",
		Bundles:  make(map[string]map[string]Entry),
	}
}

// Clone returns an isolated copy of c whose Bundles maps may be modified without
// affecting cached source bundles. Morph is stateless and safely shared read-only.
func (c *Catalog) Clone() *Catalog {
	if c == nil {
		return nil
	}
	bundles := make(map[string]map[string]Entry, len(c.Bundles))
	for lang, entries := range c.Bundles {
		bundles[lang] = maps.Clone(entries)
	}
	return &Catalog{
		Fallback: c.Fallback,
		Bundles:  bundles,
		Morph:    c.Morph,
	}
}

// Merge layers entries into lang, overwriting prior keys with matching IDs.
func (c *Catalog) Merge(lang string, entries map[string]Entry) {
	if c.Bundles[lang] == nil {
		c.Bundles[lang] = make(map[string]Entry, len(entries))
	}
	for k, v := range entries {
		c.Bundles[lang][k] = v
	}
}

// Lookup returns the Entry for (lang, key), falling back to Catalog.Fallback if missing.
func (c *Catalog) Lookup(lang, key string) (Entry, string, bool) {
	if b := c.Bundles[lang]; b != nil {
		if e, ok := b[key]; ok {
			return e, lang, true
		}
	}
	if lang != c.Fallback {
		if b := c.Bundles[c.Fallback]; b != nil {
			if e, ok := b[key]; ok {
				return e, c.Fallback, true
			}
		}
	}
	return Entry{}, "", false
}

// Render resolves (lang, key) with optional plural count and interpolates {{.Name}} / extended DSL tokens.
// Unknown keys return "[missing:<key>]" without panicking so UI/tests can flag unresolved keys loudly.
func (c *Catalog) Render(lang, key string, params map[string]string, pluralN *int64) string {
	var pMap map[string]Param
	if len(params) > 0 {
		pMap = make(map[string]Param, len(params))
		for k, v := range params {
			pMap[k] = Param{Text: v}
		}
	}
	return c.RenderCtx(lang, key, RenderContext{
		Params:  pMap,
		PluralN: pluralN,
	})
}

// HasKey reports whether key exists in the exact lang bundle (without fallback).
func (c *Catalog) HasKey(lang, key string) bool {
	b := c.Bundles[lang]
	if b == nil {
		return false
	}
	_, ok := b[key]
	return ok
}

// Keys returns all sorted keys defined in lang.
func (c *Catalog) Keys(lang string) []string {
	b := c.Bundles[lang]
	keys := make([]string, 0, len(b))
	for k := range b {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// HasUnresolvedMarkers reports whether rendered output contains unresolved missing markers or raw placeholders.
func HasUnresolvedMarkers(s string) bool {
	return strings.Contains(s, "[missing:") || strings.Contains(s, "[missing-plural:") || strings.Contains(s, "{{") || strings.Contains(s, "}}")
}
