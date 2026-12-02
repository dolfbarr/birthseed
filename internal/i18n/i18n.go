package i18n

import (
	"fmt"
	"regexp"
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

// Entry represents either a flat localized string or a CLDR pluralized form map.
type Entry struct {
	Text  string                    `json:"text,omitempty"`
	Forms map[PluralCategory]string `json:"forms,omitempty"`
}

// IsPlural reports whether entry uses CLDR plural forms.
func (e Entry) IsPlural() bool {
	return len(e.Forms) > 0
}

var placeholderRe = regexp.MustCompile(`\{\{\.([A-Za-z0-9_]+)\}\}`)

// Placeholders extracts the sorted, deduplicated placeholder names (`{{.Name}}`) from tmpl.
func Placeholders(tmpl string) []string {
	matches := placeholderRe.FindAllStringSubmatch(tmpl, -1)
	if len(matches) == 0 {
		return nil
	}
	names := make([]string, 0, len(matches))
	for _, m := range matches {
		names = append(names, m[1])
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// Catalog holds layered translation bundles by language with automatic fallback to "en".
type Catalog struct {
	Fallback string
	Bundles  map[string]map[string]Entry
}

// NewCatalog creates a Catalog with "en" as default fallback language.
func NewCatalog() *Catalog {
	return &Catalog{
		Fallback: "en",
		Bundles:  make(map[string]map[string]Entry),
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

// Render resolves (lang, key) with optional plural count and interpolates {{.Name}} placeholders.
// Unknown keys return "[missing:<key>]" without panicking so UI/tests can flag unresolved keys loudly.
func (c *Catalog) Render(lang, key string, params map[string]string, pluralN *int64) string {
	entry, resolvedLang, ok := c.Lookup(lang, key)
	if !ok {
		return fmt.Sprintf("[missing:%s]", key)
	}
	var tmpl string
	if entry.IsPlural() {
		cat := PluralOther
		if pluralN != nil {
			cat = PluralCategoryFor(resolvedLang, *pluralN)
		}
		if f, exists := entry.Forms[cat]; exists {
			tmpl = f
		} else if f, exists := entry.Forms[PluralOther]; exists {
			tmpl = f
		} else {
			return fmt.Sprintf("[missing-plural:%s:%s]", key, cat)
		}
	} else {
		tmpl = entry.Text
	}

	return placeholderRe.ReplaceAllStringFunc(tmpl, func(match string) string {
		sub := placeholderRe.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		if val, exists := params[sub[1]]; exists {
			return val
		}
		return match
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

// StripMissingPrefix reports whether rendered output contains unresolved missing markers or raw placeholders.
func HasUnresolvedMarkers(s string) bool {
	return strings.Contains(s, "[missing:") || strings.Contains(s, "[missing-plural:") || strings.Contains(s, "{{.")
}
