package sim

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// FormatCommandError converts a simulation command validation error into a clean,
// pack-localized (EN/RU) explanation with zero raw Go prefixes or internal IDs.
func (e *Engine) FormatCommandError(lang string, err error) string {
	return e.formatCommandErrorInternal(lang, err, false)
}

func (e *Engine) formatCommandErrorInternal(lang string, err error, silent bool) string {
	if err == nil {
		return ""
	}
	var blocked *ActionBlockedError
	if errors.As(err, &blocked) {
		return e.formatActionBlockedDetail(lang, blocked, silent)
	}
	return e.formatCommandErrorTextInternal(lang, err.Error(), silent)
}

func (e *Engine) formatActionBlockedDetail(lang string, b *ActionBlockedError, silent bool) string {
	if b.Code != "" {
		if rendered := e.RenderTextRef(lang, kernel.NewTextRef(string(b.Code), b.Params)); rendered != "" && !strings.HasPrefix(rendered, "[missing:") {
			return rendered
		}
	}
	if b.Status == wire.ActionStatusNeedCash && b.RequiredMinor > 0 && b.RequiredCcy != "" {
		amt := e.FormatDisplayMoney(b.RequiredMinor, b.RequiredCcy)
		return e.RenderTextRef(lang, resolveNeedCashErrorCode(e, lang, b.Detail, amt))
	}
	if b.Detail != "" {
		if formatted, ok := e.lookupCommandErrorText(lang, b.Detail); ok {
			return formatted
		}
		if b.Status == wire.ActionStatusAgeLocked && (b.MinAge > 0 || b.MaxAge > 0) {
			if b.MinAge > 0 && b.MaxAge > 0 {
				return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.age_range_detail", map[string]kernel.ParamValue{
					"Min": kernel.IntParam(int64(b.MinAge)),
					"Max": kernel.IntParam(int64(b.MaxAge)),
				}))
			}
			if b.MinAge > 0 {
				return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.age_min_detail", map[string]kernel.ParamValue{
					"Min": kernel.IntParam(int64(b.MinAge)),
				}))
			}
			return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.age_max_detail", map[string]kernel.ParamValue{
				"Max": kernel.IntParam(int64(b.MaxAge)),
			}))
		}
		if b.Status == wire.ActionStatusCooldown && b.CooldownMonths > 0 {
			return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.cooldown_months", map[string]kernel.ParamValue{
				"Months": kernel.IntParam(int64(b.CooldownMonths)),
			}))
		}
		if b.Status == wire.ActionStatusInProgress {
			return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.in_progress", nil))
		}
		if b.Status == wire.ActionStatusCompleted {
			return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.already_completed", nil))
		}
		if b.Status == wire.ActionStatusSandboxOnly {
			return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.cmd.sandbox_only", nil))
		}
		if lbl := e.resolveBlockedPrereqLabel(lang, b); lbl != "" {
			return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.requires_prereq", map[string]kernel.ParamValue{
				"Label": kernel.StrParam(lbl),
			}))
		}
		if !silent {
			logUnmappedCommandError("blocked", b.Detail)
		}
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.unavailable", nil))
	}
	if b.Status == wire.ActionStatusAgeLocked && (b.MinAge > 0 || b.MaxAge > 0) {
		if b.MinAge > 0 && b.MaxAge > 0 {
			return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.age_range_detail", map[string]kernel.ParamValue{
				"Min": kernel.IntParam(int64(b.MinAge)),
				"Max": kernel.IntParam(int64(b.MaxAge)),
			}))
		}
		if b.MinAge > 0 {
			return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.age_min_detail", map[string]kernel.ParamValue{
				"Min": kernel.IntParam(int64(b.MinAge)),
			}))
		}
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.age_max_detail", map[string]kernel.ParamValue{
			"Max": kernel.IntParam(int64(b.MaxAge)),
		}))
	}
	if b.Status == wire.ActionStatusCooldown && b.CooldownMonths > 0 {
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.cooldown_months", map[string]kernel.ParamValue{
			"Months": kernel.IntParam(int64(b.CooldownMonths)),
		}))
	}
	if b.Status == wire.ActionStatusInProgress {
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.in_progress", nil))
	}
	if b.Status == wire.ActionStatusCompleted {
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.already_completed", nil))
	}
	if b.Status == wire.ActionStatusSandboxOnly {
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.cmd.sandbox_only", nil))
	}
	if lbl := e.resolveBlockedPrereqLabel(lang, b); lbl != "" {
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.requires_prereq", map[string]kernel.ParamValue{
			"Label": kernel.StrParam(lbl),
		}))
	}
	return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.unavailable", nil))
}

func (e *Engine) resolveBlockedPrereqLabel(lang string, b *ActionBlockedError) string {
	if b.PrereqKey != "" {
		if rendered := e.RenderTextRef(lang, kernel.NewTextRef(b.PrereqKey, b.PrereqParams)); rendered != "" && !strings.HasPrefix(rendered, "[missing:") {
			return rendered
		}
	}
	if lang == "ru" {
		if b.PrereqTextRU != "" {
			return b.PrereqTextRU
		}
		return ""
	}
	return b.PrereqTextEN
}

func (e *Engine) formatActionBlockedMeta(lang string, b *ActionBlockedError) (wire.ActionAvailabilityStatus, string, string) {
	status := b.Status
	if status == "" {
		status = wire.ActionStatusBlocked
	}
	switch status {
	case wire.ActionStatusAgeLocked:
		if b.MinAge > 0 && b.MaxAge > 0 {
			return status, e.RenderTextRef(lang, kernel.NewTextRef("modern.badge.age_range", map[string]kernel.ParamValue{
				"Min": kernel.IntParam(int64(b.MinAge)),
				"Max": kernel.IntParam(int64(b.MaxAge)),
			})), ""
		}
		if b.MinAge == 0 && b.MaxAge > 0 {
			return status, e.RenderTextRef(lang, kernel.NewTextRef("modern.badge.age_max", map[string]kernel.ParamValue{
				"Max": kernel.IntParam(int64(b.MaxAge)),
			})), ""
		}
		minAge := b.MinAge
		if minAge <= 0 {
			minAge = 18
		}
		return status, e.RenderTextRef(lang, kernel.NewTextRef("modern.badge.age_min", map[string]kernel.ParamValue{
			"Min": kernel.IntParam(int64(minAge)),
		})), ""
	case wire.ActionStatusNeedCash:
		amt := b.RequiredAmount
		if b.RequiredMinor > 0 && b.RequiredCcy != "" {
			amt = e.FormatDisplayMoney(b.RequiredMinor, b.RequiredCcy)
		}
		if amt != "" {
			return status, e.RenderTextRef(lang, kernel.NewTextRef("modern.badge.need_cash_amt", map[string]kernel.ParamValue{
				"Amount": kernel.StrParam(amt),
			})), amt
		}
		return status, e.RenderTextRef(lang, kernel.NewTextRef("modern.badge.need_cash", nil)), ""
	case wire.ActionStatusCooldown:
		if b.CooldownMonths > 0 {
			return status, e.RenderTextRef(lang, kernel.NewTextRef("modern.badge.cooldown_m", map[string]kernel.ParamValue{
				"Months": kernel.IntParam(int64(b.CooldownMonths)),
			})), ""
		}
		return status, e.RenderTextRef(lang, kernel.NewTextRef("modern.badge.cooldown", nil)), ""
	case wire.ActionStatusInProgress:
		return status, e.RenderTextRef(lang, kernel.NewTextRef("modern.badge.in_progress", nil)), ""
	case wire.ActionStatusPrereq:
		if lbl := e.resolveBlockedPrereqLabel(lang, b); lbl != "" {
			return status, e.RenderTextRef(lang, kernel.NewTextRef("modern.badge.prereq_lbl", map[string]kernel.ParamValue{
				"Label": kernel.StrParam(lbl),
			})), ""
		}
		return status, e.RenderTextRef(lang, kernel.NewTextRef("modern.badge.prereq", nil)), ""
	case wire.ActionStatusCompleted:
		if lbl := e.resolveBlockedPrereqLabel(lang, b); lbl != "" {
			return status, e.RenderTextRef(lang, kernel.NewTextRef("modern.badge.completed_lbl", map[string]kernel.ParamValue{
				"Label": kernel.StrParam(lbl),
			})), ""
		}
		return status, e.RenderTextRef(lang, kernel.NewTextRef("modern.badge.owned", nil)), ""
	case wire.ActionStatusSandboxOnly:
		return status, e.RenderTextRef(lang, kernel.NewTextRef("modern.badge.sandbox", nil)), ""
	default:
		return wire.ActionStatusBlocked, e.RenderTextRef(lang, kernel.NewTextRef("modern.badge.blocked", nil)), ""
	}
}

func (e *Engine) classifyCommandError(lang string, err error) (wire.ActionAvailabilityStatus, string, string) {
	if err == nil {
		return wire.ActionStatusReady, e.RenderTextRef(lang, kernel.NewTextRef("modern.badge.ready", nil)), ""
	}
	var blocked *ActionBlockedError
	if errors.As(err, &blocked) {
		return e.formatActionBlockedMeta(lang, blocked)
	}
	return e.formatActionBlockedMeta(lang, classifyLegacyErrorMeta(err.Error()))
}

// FormatCommandErrorText converts raw error text into a clean, pack-localized player message.
// Unmapped internal/developer errors NEVER pass raw Go strings through to the UI (UP-71);
// technical details are logged to os.Stderr and a localized friendly fallback is returned.
func (e *Engine) FormatCommandErrorText(lang, raw string) string {
	return e.formatCommandErrorTextInternal(lang, raw, false)
}

func (e *Engine) formatCommandErrorTextInternal(lang, raw string, silent bool) string {
	if formatted, ok := e.lookupCommandErrorText(lang, raw); ok {
		return formatted
	}
	clean := stripSimErrorPrefixes(raw)
	if clean != "" && !silent {
		logUnmappedCommandError("raw", clean)
	}
	if isInvalidInputRawError(clean) {
		if rendered := e.RenderTextRef(lang, kernel.NewTextRef("modern.err.invalid_input", nil)); rendered != "" && !strings.HasPrefix(rendered, "[missing:") {
			return rendered
		}
	}
	if rendered := e.RenderTextRef(lang, kernel.NewTextRef("modern.err.unavailable", nil)); rendered != "" && !strings.HasPrefix(rendered, "[missing:") {
		return rendered
	}
	return "Action currently unavailable."
}

func logUnmappedCommandError(kind, detail string) {
	if strings.TrimSpace(detail) == "" {
		return
	}
	_, _ = fmt.Fprintf(os.Stderr, "[birthseed:error_contract:%s] %s\n", kind, detail)
}

func (e *Engine) lookupCommandErrorText(lang, raw string) (string, bool) {
	msg := stripSimErrorPrefixes(raw)
	if strings.HasPrefix(msg, "modern.err.") && e != nil && e.Bundle != nil {
		rendered := e.RenderTextRef(lang, kernel.NewTextRef(msg, nil))
		if rendered != "" && rendered != msg {
			return rendered, true
		}
	}
	if ref, ok := resolveLegacyErrorRef(e, lang, msg); ok {
		return e.RenderTextRef(lang, ref), true
	}
	return "", false
}

func stripSimErrorPrefixes(raw string) string {
	msg := strings.TrimSpace(raw)
	for _, prefix := range []string{
		"sim: invalid command payload: ",
		"sim: unknown command type: ",
		"sim: unknown command: ",
		"sim: ",
	} {
		msg = strings.TrimPrefix(msg, prefix)
	}
	return msg
}

func (e *Engine) countryDisplayNameByISO3(lang, iso string) string {
	if e != nil && e.State != nil && iso != "" {
		for _, cid := range e.State.Entities.ByKind(kernel.KindCountry) {
			cent := e.State.Entities.Get(cid)
			if cent == nil {
				continue
			}
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cent, e.Components, modern.CompCountry); ok && strings.EqualFold(cc.ISO3, iso) {
				if name := e.RenderTextRef(lang, cent.NameRef); name != "" {
					return name
				}
			}
		}
	}
	return iso
}

func extractQuotedToken(s string) string {
	first := strings.IndexByte(s, '"')
	if first < 0 || first+1 >= len(s) {
		return ""
	}
	rest := s[first+1:]
	second := strings.IndexByte(rest, '"')
	if second < 0 {
		return ""
	}
	return rest[:second]
}
