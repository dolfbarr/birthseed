package sim

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
)

func (e *Engine) currencySymbol(r kernel.ResourceID) string {
	norm := kernel.ResourceID(strings.ToLower(strings.TrimSpace(string(r))))
	if norm == "" || norm == kernel.ReserveCurrency {
		return "$"
	}
	if e != nil && e.Bundle != nil {
		if def, ok := e.Bundle.ResourceDef(norm); ok && def.Symbol != "" {
			return def.Symbol
		}
	}
	if e != nil && e.State != nil {
		if def, ok := e.State.Ledger.Defs[norm]; ok && def.Symbol != "" {
			return def.Symbol
		}
	}
	if meta, ok := displayCurrencyMeta(string(norm)); ok && meta.Symbol != "" {
		return meta.Symbol
	}
	if e != nil && e.State != nil {
		if poolEnt := e.findSimLODPool(); poolEnt != nil {
			if comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](poolEnt, e.Components, modern.CompSimLOD); ok {
				upper := strings.ToUpper(string(norm))
				for _, c := range comp.Countries {
					if strings.EqualFold(c.CurrencyCode, upper) && c.CurrencySymbol != "" {
						return c.CurrencySymbol
					}
				}
			}
		}
	}
	return "$"
}

// FormatCompactMoney formats fixed-point minor units (100 = 1.00) using compact readable currency.
func FormatCompactMoney(minor kernel.Amount, symbol string) string {
	return FormatHumanMoney(minor, symbol)
}

// FormatHumanMoney formats fixed-point minor units (100 = 1.00) into clean human-readable currency
// with thousands separators ($12,450, €4,510, -$380) and compact M/B suffixes for large sums.
func FormatHumanMoney(minor kernel.Amount, symbol string) string {
	neg := minor < 0
	absVal := math.Abs(float64(minor)) / 100.0
	sign := ""
	if neg {
		sign = "-"
	}
	switch {
	case absVal >= 1_000_000_000:
		return fmt.Sprintf("%s%s%.2fB", sign, symbol, absVal/1_000_000_000)
	case absVal >= 1_000_000:
		return fmt.Sprintf("%s%s%.2fM", sign, symbol, absVal/1_000_000)
	default:
		whole := int64(math.Round(absVal))
		return fmt.Sprintf("%s%s%s", sign, symbol, formatWithCommas(whole))
	}
}

func formatWithCommas(n int64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var parts []string
	for len(s) > 3 {
		parts = append(parts, s[len(s)-3:])
		s = s[:len(s)-3]
	}
	parts = append(parts, s)
	slices.Reverse(parts)
	return strings.Join(parts, ",")
}

// FormatHumanDuration renders a month count as natural years and months ("3 years, 2 months" / "3 г. 2 мес.").
func FormatHumanDuration(months int, lang string) string {
	if months <= 0 {
		if lang == "ru" {
			return "меньше месяца"
		}
		return "< 1 month"
	}
	y := months / 12
	m := months % 12
	if lang == "ru" {
		switch {
		case y > 0 && m > 0:
			return fmt.Sprintf("%d г. %d мес.", y, m)
		case y > 0:
			return fmt.Sprintf("%d %s", y, i18n.FormatAgeRU(y, false))
		default:
			return fmt.Sprintf("%d %s", m, i18n.PluralizeRU(int64(m), "месяц", "месяца", "месяцев"))
		}
	}
	switch {
	case y > 0 && m > 0:
		return fmt.Sprintf("%dy %dm", y, m)
	case y > 0:
		if y == 1 {
			return "1 year"
		}
		return fmt.Sprintf("%d years", y)
	default:
		if m == 1 {
			return "1 month"
		}
		return fmt.Sprintf("%d months", m)
	}
}

// FormatHumanDurationRef returns a CLDR-pluralized TextRef for months using core.time.* locale keys.
func FormatHumanDurationRef(months int) kernel.TextRef {
	if months <= 0 {
		return kernel.NewTextRef("core.time.months", map[string]kernel.ParamValue{"Count": kernel.IntParam(0)})
	}
	y := months / 12
	m := months % 12
	switch {
	case y > 0 && m > 0:
		return kernel.NewTextRef("core.time.years_months", map[string]kernel.ParamValue{
			"Years":  kernel.RefParam(kernel.NewTextRef("core.time.years", map[string]kernel.ParamValue{"Count": kernel.IntParam(int64(y))})),
			"Months": kernel.RefParam(kernel.NewTextRef("core.time.months", map[string]kernel.ParamValue{"Count": kernel.IntParam(int64(m))})),
		})
	case y > 0:
		return kernel.NewTextRef("core.time.years", map[string]kernel.ParamValue{"Count": kernel.IntParam(int64(y))})
	default:
		return kernel.NewTextRef("core.time.months", map[string]kernel.ParamValue{"Count": kernel.IntParam(int64(m))})
	}
}

func ptrTextRef(r kernel.TextRef) *kernel.TextRef {
	return &r
}
