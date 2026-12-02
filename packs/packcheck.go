package packs

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"worldline/internal/i18n"
	"worldline/internal/kernel"
)

const (
	MaxTabShortCells = 9
	MaxHUDLabelCells = 8
)

// Check runs hardened static validation across gameplay defs, cross-references,
// 100% en/ru key/placeholder/plural parity, and terminal cell-width budgets.
func Check(b *LoadedBundle) error {
	if b == nil {
		return fmt.Errorf("packcheck: bundle is nil")
	}
	var errs []string

	// 1. Validate calendar.
	if b.Calendar.TicksPerYear <= 0 {
		errs = append(errs, fmt.Sprintf("calendar ticks_per_year must be > 0, got %d", b.Calendar.TicksPerYear))
	}

	// 2. Validate stat bounds.
	statIDs := make([]kernel.StatID, 0, len(b.Stats))
	for id := range b.Stats {
		statIDs = append(statIDs, id)
	}
	slices.Sort(statIDs)
	for _, id := range statIDs {
		s := b.Stats[id]
		if s.HasBounds {
			if s.Min > s.Max {
				errs = append(errs, fmt.Sprintf("stat %q min (%v) > max (%v)", id, s.Min, s.Max))
			}
			if s.Default < s.Min || s.Default > s.Max {
				errs = append(errs, fmt.Sprintf("stat %q default (%v) out of bounds [%v, %v]", id, s.Default, s.Min, s.Max))
			}
		}
	}

	// 3. Validate resources.
	for _, r := range b.ResourceList() {
		if r.BaseFX <= 0 {
			errs = append(errs, fmt.Sprintf("resource %q base_fx must be > 0, got %v", r.ID, r.BaseFX))
		}
		if r.Symbol == "" {
			errs = append(errs, fmt.Sprintf("resource %q missing symbol", r.ID))
		}
	}

	// 4. Validate items & cross-references.
	itemIDs := make([]string, 0, len(b.Items))
	for id := range b.Items {
		itemIDs = append(itemIDs, id)
	}
	slices.Sort(itemIDs)
	for _, id := range itemIDs {
		it := b.Items[id]
		if it.BasePrice < 0 || it.UpkeepPerMonth < 0 {
			errs = append(errs, fmt.Sprintf("item %q has negative price/upkeep", id))
		}
		if it.Liquidity < 0 || it.Liquidity > 1 {
			errs = append(errs, fmt.Sprintf("item %q liquidity (%v) out of [0,1]", id, it.Liquidity))
		}
		if it.NameKey != "" {
			for _, lang := range []string{"en", "ru"} {
				if !b.Catalog.HasKey(lang, it.NameKey) {
					errs = append(errs, fmt.Sprintf("item %q references missing %s locale key %q", id, lang, it.NameKey))
				}
			}
		}
		for _, m := range it.GrantedModifiers {
			if _, ok := b.Stats[m.Stat]; !ok {
				errs = append(errs, fmt.Sprintf("item %q modifier references unknown stat %q", id, m.Stat))
			}
		}
	}

	// 5. Validate 100% en/ru locale parity, CLDR plural forms, placeholders, and terminal cell widths.
	errs = append(errs, checkLocales(b.Catalog)...)

	if len(errs) > 0 {
		return fmt.Errorf("packcheck failed (%d issue(s)):\n- %s", len(errs), strings.Join(errs, "\n- "))
	}
	return nil
}

func checkLocales(cat *i18n.Catalog) []string {
	if cat == nil {
		return []string{"locale catalog is nil"}
	}
	var errs []string
	enKeys := cat.Keys("en")
	ruKeys := cat.Keys("ru")

	for _, k := range enKeys {
		if !cat.HasKey("ru", k) {
			errs = append(errs, fmt.Sprintf("locale key %q present in en but missing in ru", k))
		}
	}
	for _, k := range ruKeys {
		if !cat.HasKey("en", k) {
			errs = append(errs, fmt.Sprintf("locale key %q present in ru but missing in en", k))
		}
	}

	for _, k := range enKeys {
		enEntry := cat.Bundles["en"][k]
		ruEntry, ok := cat.Bundles["ru"][k]
		if !ok {
			continue
		}
		if enEntry.IsPlural() != ruEntry.IsPlural() {
			errs = append(errs, fmt.Sprintf("locale key %q plural mismatch between en and ru", k))
			continue
		}
		if enEntry.IsPlural() {
			errs = append(errs, checkPluralEntry("en", k, enEntry)...)
			errs = append(errs, checkPluralEntry("ru", k, ruEntry)...)
			enPH := i18n.Placeholders(enEntry.Forms[i18n.PluralOther])
			for catName, txt := range ruEntry.Forms {
				ruPH := i18n.Placeholders(txt)
				if !slices.Equal(enPH, ruPH) {
					errs = append(errs, fmt.Sprintf("locale key %q ru.%s placeholders %v != en %v", k, catName, ruPH, enPH))
				}
			}
		} else {
			enPH := i18n.Placeholders(enEntry.Text)
			ruPH := i18n.Placeholders(ruEntry.Text)
			if !slices.Equal(enPH, ruPH) {
				errs = append(errs, fmt.Sprintf("locale key %q placeholders mismatch: en=%v ru=%v", k, enPH, ruPH))
			}
			errs = append(errs, checkWidthBudget("en", k, enEntry.Text)...)
			errs = append(errs, checkWidthBudget("ru", k, ruEntry.Text)...)
		}
	}
	return errs
}

func checkPluralEntry(lang, key string, e i18n.Entry) []string {
	var errs []string
	for _, req := range i18n.RequiredPluralForms(lang) {
		if txt, ok := e.Forms[req]; !ok || txt == "" {
			errs = append(errs, fmt.Sprintf("locale key %q (%s) missing required CLDR plural form %q", key, lang, req))
		}
	}
	return errs
}

func checkWidthBudget(lang, key, text string) []string {
	w := ansi.StringWidth(text)
	if strings.HasPrefix(key, "tab.") && strings.HasSuffix(key, ".short") && w > MaxTabShortCells {
		return []string{fmt.Sprintf("locale key %q (%s) width %d exceeds tab.*.short budget %d (%q)", key, lang, w, MaxTabShortCells, text)}
	}
	if strings.HasPrefix(key, "hud.") && w > MaxHUDLabelCells {
		return []string{fmt.Sprintf("locale key %q (%s) width %d exceeds hud.* budget %d (%q)", key, lang, w, MaxHUDLabelCells, text)}
	}
	return nil
}
