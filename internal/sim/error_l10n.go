package sim

import (
	"errors"
	"fmt"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// FormatCommandError converts a simulation command validation error into a clean,
// human-readable bilingual (EN/RU) explanation with zero raw Go prefixes or internal IDs.
func (e *Engine) FormatCommandError(lang string, err error) string {
	if err == nil {
		return ""
	}
	var blocked *ActionBlockedError
	if errors.As(err, &blocked) {
		return e.formatActionBlockedDetail(lang, blocked)
	}
	return e.FormatCommandErrorText(lang, err.Error())
}

func (e *Engine) formatActionBlockedDetail(lang string, b *ActionBlockedError) string {
	ru := lang == "ru"
	if b.Status == wire.ActionStatusNeedCash && b.RequiredMinor > 0 && b.RequiredCcy != "" {
		amt := e.FormatDisplayMoney(b.RequiredMinor, b.RequiredCcy)
		lower := strings.ToLower(b.Detail)
		switch {
		case strings.Contains(lower, "gift_support"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для подарка (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash to send a gift (need %s).", amt)
		case strings.Contains(lower, "down payment"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для первоначального взноса по ипотеке (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for the mortgage down payment (need %s).", amt)
		case strings.Contains(lower, "tuition"):
			if ru {
				return fmt.Sprintf("Недостаточно средств на оплату обучения (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for tuition (need %s).", amt)
		case strings.Contains(lower, "franchise network launch"):
			if ru {
				return fmt.Sprintf("Недостаточно средств на счёте бизнеса для запуска франшизы (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough business cash to launch a franchise network (need %s).", amt)
		case strings.Contains(lower, "seed capital"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для старта бизнеса (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash to launch this business (need %s).", amt)
		case strings.Contains(lower, "relocation"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для оплаты переезда (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash to cover relocation expenses (need %s).", amt)
		case strings.Contains(lower, "item "):
			itemName := extractQuotedToken(b.Detail)
			if itemName != "" && e != nil && e.Bundle != nil {
				if def, ok := e.Bundle.ItemDef(itemName); ok {
					itemName = e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil))
				}
			}
			if itemName != "" {
				if ru {
					return fmt.Sprintf("Недостаточно средств для покупки «%s» (нужно %s).", itemName, amt)
				}
				return fmt.Sprintf("Not enough cash to buy %s (need %s).", itemName, amt)
			}
		case strings.Contains(lower, "biotech"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для терапии долголетия (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for longevity therapy (need %s).", amt)
		case strings.Contains(lower, "lobbying"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для политической кампании (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for a policy campaign (need %s).", amt)
		case strings.Contains(lower, "offshore deposit"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для офшорного перевода (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for an offshore deposit (need %s).", amt)
		case strings.Contains(lower, "legal defense"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для оплаты адвоката (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash to retain legal counsel (need %s).", amt)
		case strings.Contains(lower, "dating_boost"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для подписки знакомств (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for dating boost subscription (need %s).", amt)
		case strings.Contains(lower, "date_night"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для свидания (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for a date night (need %s).", amt)
		case strings.Contains(lower, "shared_trip"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для совместной поездки (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for a shared trip (need %s).", amt)
		case strings.Contains(lower, "prenatal prep"):
			if ru {
				return fmt.Sprintf("Недостаточно средств на пренатальную подготовку (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for prenatal preparation (need %s).", amt)
		case strings.Contains(lower, "fertility preservation"):
			if ru {
				return fmt.Sprintf("Недостаточно средств на криоконсервацию (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for fertility preservation (need %s).", amt)
		case strings.Contains(lower, "ivf cycle"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для цикла ЭКО (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for an IVF cycle (need %s).", amt)
		case strings.Contains(lower, "surrogacy"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для программы суррогатного материнства (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for a surrogacy agreement (need %s).", amt)
		case strings.Contains(lower, "adoption"):
			if ru {
				return fmt.Sprintf("Недостаточно средств на подачу заявки на усыновление (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for adoption application fees (need %s).", amt)
		case strings.Contains(lower, "cohabit"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для переезда к партнёру (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash to move in together (need %s).", amt)
		case strings.Contains(lower, "underwater mortgage payoff"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для закрытия отрицательной разницы по ипотеке при продаже (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash to cover underwater mortgage payoff (need %s).", amt)
		case strings.Contains(lower, "underwater auto loan payoff"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для закрытия остатка по автокредиту при продаже (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash to cover underwater auto loan payoff (need %s).", amt)
		case strings.Contains(lower, "housing deposit"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для залога или досрочного расторжения аренды (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for security deposit or lease break fee (need %s).", amt)
		case strings.Contains(lower, "property repair"):
			if ru {
				return fmt.Sprintf("Недостаточно средств на ремонт объекта (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for property repairs (need %s).", amt)
		case strings.Contains(lower, "property renovation"):
			if ru {
				return fmt.Sprintf("Недостаточно средств на реновацию объекта (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for property renovation (need %s).", amt)
		case strings.Contains(lower, "refinance closing fee"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для комиссии за рефинансирование (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for refinance closing fee (need %s).", amt)
		case strings.Contains(lower, "repay credit line"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для погашения кредитной линии (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash to repay credit line (need %s).", amt)
		case strings.Contains(lower, "auto loan down payment"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для первого взноса по автокредиту (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for auto loan down payment (need %s).", amt)
		case strings.Contains(lower, "civic candidacy"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для избирательного залога и фонда (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for civic candidacy filing & war chest (need %s).", amt)
		case strings.Contains(lower, "civil service"):
			if ru {
				return fmt.Sprintf("Недостаточно средств на подачу заявки на госслужбу (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for civil service application fees (need %s).", amt)
		case strings.Contains(lower, "civic media blitz"):
			if ru {
				return fmt.Sprintf("Недостаточно средств на медиа-кампанию (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for a media campaign blitz (need %s).", amt)
		case strings.Contains(lower, "civic town hall"):
			if ru {
				return fmt.Sprintf("Недостаточно средств для проведения встреч с избирателями (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash to host town hall events (need %s).", amt)
		case strings.Contains(lower, "civic patronage"):
			if ru {
				return fmt.Sprintf("Недостаточно средств на аппаратное взаимодействие (нужно %s).", amt)
			}
			return fmt.Sprintf("Not enough cash for institutional patronage networking (need %s).", amt)
		}
		if ru {
			return fmt.Sprintf("Недостаточно средств для этого действия (нужно %s).", amt)
		}
		return fmt.Sprintf("Not enough cash for this action (need %s).", amt)
	}
	if b.Detail != "" {
		formatted := e.FormatCommandErrorText(lang, b.Detail)
		if !strings.HasPrefix(formatted, "Действие сейчас недоступно: ") {
			return formatted
		}
		if ru && b.PrereqTextRU != "" {
			return "Требуется: " + b.PrereqTextRU + "."
		}
		if !ru && b.PrereqTextEN != "" {
			return "Requires: " + b.PrereqTextEN + "."
		}
		return formatted
	}
	if ru {
		if b.PrereqTextRU != "" {
			return "Требуется: " + b.PrereqTextRU + "."
		}
		return "Действие сейчас недоступно."
	}
	if b.PrereqTextEN != "" {
		return "Requires: " + b.PrereqTextEN + "."
	}
	return "Action currently unavailable."
}

func (e *Engine) formatActionBlockedMeta(lang string, b *ActionBlockedError) (wire.ActionAvailabilityStatus, string, string) {
	ru := lang == "ru"
	status := b.Status
	if status == "" {
		status = wire.ActionStatusBlocked
	}
	switch status {
	case wire.ActionStatusAgeLocked:
		if b.MinAge > 0 && b.MaxAge > 0 {
			if ru {
				return status, fmt.Sprintf("[%d-%d лет]", b.MinAge, b.MaxAge), ""
			}
			return status, fmt.Sprintf("[Age %d-%d]", b.MinAge, b.MaxAge), ""
		}
		minAge := b.MinAge
		if minAge <= 0 {
			minAge = 18
		}
		if ru {
			return status, fmt.Sprintf("[С %d лет]", minAge), ""
		}
		return status, fmt.Sprintf("[Age %d+]", minAge), ""
	case wire.ActionStatusNeedCash:
		amt := b.RequiredAmount
		if b.RequiredMinor > 0 && b.RequiredCcy != "" {
			amt = e.FormatDisplayMoney(b.RequiredMinor, b.RequiredCcy)
		}
		if amt != "" {
			if ru {
				return status, fmt.Sprintf("[Нужно %s]", amt), amt
			}
			return status, fmt.Sprintf("[Need %s]", amt), amt
		}
		if ru {
			return status, "[Нет средств]", ""
		}
		return status, "[Need cash]", ""
	case wire.ActionStatusCooldown:
		if b.CooldownMonths > 0 {
			if ru {
				return status, fmt.Sprintf("[Пауза %dм]", b.CooldownMonths), ""
			}
			return status, fmt.Sprintf("[Cooldown %dm]", b.CooldownMonths), ""
		}
		if ru {
			return status, "[Пауза]", ""
		}
		return status, "[Cooldown]", ""
	case wire.ActionStatusInProgress:
		if ru {
			return status, "[В процессе]", ""
		}
		return status, "[In Progress]", ""
	case wire.ActionStatusPrereq:
		lbl := b.PrereqTextEN
		if ru {
			lbl = b.PrereqTextRU
		}
		if lbl != "" {
			if ru {
				return status, fmt.Sprintf("[Нужно: %s]", lbl), ""
			}
			return status, fmt.Sprintf("[Need %s]", lbl), ""
		}
		if ru {
			return status, "[Условие]", ""
		}
		return status, "[Prereq]", ""
	case wire.ActionStatusCompleted:
		lbl := b.PrereqTextEN
		if ru {
			lbl = b.PrereqTextRU
		}
		if lbl != "" {
			return status, "[" + lbl + "]", ""
		}
		if ru {
			return status, "[Уже есть]", ""
		}
		return status, "[Owned]", ""
	case wire.ActionStatusSandboxOnly:
		if ru {
			return status, "[Песочница]", ""
		}
		return status, "[Sandbox]", ""
	default:
		if ru {
			return wire.ActionStatusBlocked, "[Недоступно]", ""
		}
		return wire.ActionStatusBlocked, "[Blocked]", ""
	}
}

func (e *Engine) classifyCommandError(lang string, err error) (wire.ActionAvailabilityStatus, string, string) {
	if err == nil {
		if lang == "ru" {
			return wire.ActionStatusReady, "[Готово]", ""
		}
		return wire.ActionStatusReady, "[Ready]", ""
	}
	lower := strings.ToLower(err.Error())
	switch {
	case strings.Contains(lower, "sandbox mode only"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusSandboxOnly})
	case strings.Contains(lower, "ages 12-17"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 12, MaxAge: 17})
	case strings.Contains(lower, "outside parenting range"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, MaxAge: 58})
	case strings.Contains(lower, "age >= 55") || strings.Contains(lower, "age 55+"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 55})
	case strings.Contains(lower, "age 17+"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 17})
	case strings.Contains(lower, "age 8+"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 8})
	case strings.Contains(lower, "age 18") || strings.Contains(lower, "age 18+"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18})
	case strings.Contains(lower, "insufficient funds") || strings.Contains(lower, "insufficient offshore balance"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusNeedCash})
	case strings.Contains(lower, "cooldown") || strings.Contains(lower, "foreclosure or bankruptcy"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusCooldown})
	case strings.Contains(lower, "interview already in progress") || strings.Contains(lower, "already enrolled") || strings.Contains(lower, "already attending formal school"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusInProgress})
	case strings.Contains(lower, "already hold ") || strings.Contains(lower, "already own ") ||
		strings.Contains(lower, "already married") || strings.Contains(lower, "already retired") ||
		strings.Contains(lower, "already residing in city") || strings.Contains(lower, "already retained higher tier") ||
		strings.Contains(lower, "counsel already active") || strings.Contains(lower, "maximum longevity protocol reached") ||
		strings.Contains(lower, "already launched a spinout"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusCompleted})
	case strings.Contains(lower, "credit score below") || strings.Contains(lower, "requires credit score"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Credit", PrereqTextRU: "Рейтинг"})
	case strings.Contains(lower, "dti underwriting"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Income/DTI", PrereqTextRU: "Доход/DTI"})
	case strings.Contains(lower, "requires degree") || strings.Contains(lower, "prerequisite degree"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Degree", PrereqTextRU: "Диплом"})
	case strings.Contains(lower, "requires regulated faculty"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Faculty", PrereqTextRU: "Профиль"})
	case strings.Contains(lower, "requires license") || strings.Contains(lower, "credential eligibility"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "License", PrereqTextRU: "Лицензия"})
	case strings.Contains(lower, "retired character"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusCompleted})
	case strings.Contains(lower, "bankruptcy"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusCooldown})
	case strings.Contains(lower, "requires a living spouse") || strings.Contains(lower, "no active spouse"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Spouse", PrereqTextRU: "Брак"})
	case strings.Contains(lower, "marry_requires_partner"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Engaged partner", PrereqTextRU: "Помолвка"})
	case strings.Contains(lower, "marry_requires_engagement"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Engagement", PrereqTextRU: "Помолвка"})
	case strings.Contains(lower, "parent_care_requires_living_parent"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Living parent", PrereqTextRU: "Живой родитель"})
	case strings.Contains(lower, "no_living_sibling"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Living sibling", PrereqTextRU: "Брат/сестра"})
	case strings.Contains(lower, "hobby_not_competitive"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Competitive hobby", PrereqTextRU: "Соревновательное"})
	case strings.Contains(lower, "hobby_club_requires_active_hobby"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Active hobby", PrereqTextRU: "Активное хобби"})
	case strings.Contains(lower, "train_pet_requires_pet"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Owned pet", PrereqTextRU: "Питомец"})
	case strings.Contains(lower, "pet_therapy_requires_skill_50"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Training >= 50", PrereqTextRU: "Дрессировка >= 50"})
	case strings.Contains(lower, "pet_show_requires_skill_40"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Training >= 40", PrereqTextRU: "Дрессировка >= 40"})
	case strings.Contains(lower, "already_in_exclusive_relationship"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusCompleted, PrereqTextEN: "Exclusive", PrereqTextRU: "В паре"})
	case strings.Contains(lower, "aromantic_dating_blocked"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Orientation", PrereqTextRU: "Ориентация"})
	case strings.Contains(lower, "not currently employed"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Job", PrereqTextRU: "Работа"})
	case strings.Contains(lower, "no holdings in market") || strings.Contains(lower, "cannot sell ") || strings.Contains(lower, "no bond") || strings.Contains(lower, "no active fixed deposit"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Holding", PrereqTextRU: "Актив"})
	case strings.Contains(lower, "no eligible granted patent"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Patent", PrereqTextRU: "Патент"})
	case strings.Contains(lower, "academic publishing requires"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Grad/Sci", PrereqTextRU: "Маг./Наука"})
	case strings.Contains(lower, "patent filing requires"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Pub/STEM", PrereqTextRU: "Публ./STEM"})
	case strings.Contains(lower, "bucket_list_full"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Max 5 Goals", PrereqTextRU: "Максимум 5 целей"})
	case strings.Contains(lower, "bucket_list_min_three"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Min 3 Goals", PrereqTextRU: "Минимум 3 цели"})
	case strings.Contains(lower, "bucket goal already completed"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusCompleted, PrereqTextEN: "Completed", PrereqTextRU: "Выполнено"})
	case strings.Contains(lower, "psych_med_requires_condition"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Mental Health Condition", PrereqTextRU: "Диагноз"})
	case strings.Contains(lower, "civil_docket_full"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusBlocked, PrereqTextEN: "Docket Full (2)", PrereqTextRU: "Максимум 2 дела"})
	case strings.Contains(lower, "civil_cooldown"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusCooldown})
	case strings.Contains(lower, "civil_prereq_"):
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Legal Standing", PrereqTextRU: "Основание для иска"})
	default:
		return e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusBlocked})
	}
}

// FormatCommandErrorText converts raw error text into a clean, localized player message.
func (e *Engine) FormatCommandErrorText(lang, raw string) string {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	msg := strings.TrimSpace(raw)
	for _, prefix := range []string{
		"sim: invalid command payload: ",
		"sim: unknown command: ",
		"sim: ",
	} {
		msg = strings.TrimPrefix(msg, prefix)
	}
	if strings.HasPrefix(msg, "modern.err.") && e != nil && e.Bundle != nil {
		rendered := e.RenderTextRef(lang, kernel.NewTextRef(msg, nil))
		if rendered != "" && rendered != msg {
			return rendered
		}
	}
	lower := strings.ToLower(msg)

	switch {
	case strings.HasPrefix(lower, "insufficient funds for item "):
		itemName := extractQuotedToken(msg)
		if itemName != "" && e != nil && e.Bundle != nil {
			if def, ok := e.Bundle.ItemDef(itemName); ok {
				itemName = e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil))
			}
		}
		if itemName != "" {
			if ru {
				return fmt.Sprintf("Недостаточно средств для покупки «%s».", itemName)
			}
			return fmt.Sprintf("Not enough cash to buy %s.", itemName)
		}
		return pick("Not enough cash to buy this item.", "Недостаточно средств для покупки этого предмета.")

	case strings.HasPrefix(lower, "insufficient funds for tuition"):
		if idx := strings.Index(msg, "("); idx >= 0 {
			amt := msg[idx:]
			return pick("Not enough cash for tuition "+amt+".", "Недостаточно средств на оплату обучения "+amt+".")
		}
		return pick("Not enough cash for tuition.", "Недостаточно средств на оплату обучения.")

	case strings.HasPrefix(lower, "insufficient funds for business seed capital"):
		if idx := strings.Index(msg, "("); idx >= 0 {
			amt := strings.TrimSuffix(strings.TrimPrefix(msg[idx:], "("), ")")
			amt = strings.TrimSpace(strings.TrimSuffix(amt, "required"))
			if amt != "" {
				return pick("Not enough cash to launch this business ("+amt+" needed).", "Недостаточно средств для старта бизнеса (нужно "+amt+").")
			}
		}
		return pick("Not enough cash for startup capital.", "Недостаточно средств для стартового капитала бизнеса.")

	case strings.Contains(lower, "insufficient funds for equity purchase"):
		return pick("Not enough cash to buy shares.", "Недостаточно средств для покупки акций.")
	case strings.Contains(lower, "insufficient funds for sovereign bond"):
		return pick("Not enough cash to buy government bonds.", "Недостаточно средств для покупки гособлигаций.")
	case strings.Contains(lower, "insufficient funds for relocation"):
		return pick("Not enough cash to cover relocation expenses.", "Недостаточно средств для оплаты переезда.")
	case strings.Contains(lower, "insufficient funds for trade union dues"):
		return pick("Not enough cash to cover first month trade union dues.", "Недостаточно средств для оплаты первого профсоюзного взноса.")
	case strings.Contains(lower, "inflation lag below 3% cola threshold"):
		return pick("Requires at least a 3% cumulative CPI inflation lag before negotiating a COLA raise.", "Для переговоров об индексации требуется отставание зарплаты от инфляции не менее 3%.")
	case strings.Contains(lower, "cola raise negotiation"):
		return pick("Inflation COLA raise negotiation is on a 12-month cooldown.", "Переговоры об индексации доступны раз в 12 месяцев.")
	case strings.Contains(lower, "not currently employed for cola negotiation"):
		return pick("Requires an active formal job to negotiate a COLA raise.", "Для переговоров об индексации нужна активная работа.")
	case strings.Contains(lower, "not an active trade union member"):
		return pick("You are not currently a member of any trade union.", "Вы сейчас не состоите ни в одном профсоюзе.")
	case strings.Contains(lower, "already an active trade union member"):
		return pick("You are already an active trade union member.", "Вы уже состоите в профсоюзе.")
	case strings.Contains(lower, "cannot join union while incarcerated"):
		return pick("Cannot join a trade union while incarcerated.", "Нельзя вступить в профсоюз во время заключения.")
	case strings.Contains(lower, "insufficient funds for opportunity"):
		return pick("Not enough cash for this opportunity.", "Недостаточно средств для этой возможности.")
	case strings.Contains(lower, "insufficient funds for down payment"):
		return pick("Not enough cash for the mortgage down payment.", "Недостаточно средств для первоначального взноса по ипотеке.")
	case strings.Contains(lower, "insufficient funds for gift_support"):
		return pick("Not enough cash to send a gift.", "Недостаточно средств для подарка.")
	case strings.Contains(lower, "insufficient funds for venture pitch"):
		return pick("Not enough cash to run a venture pitch campaign.", "Недостаточно средств для запуска бизнес-кампании.")
	case strings.Contains(lower, "insufficient funds for biotech"):
		return pick("Not enough cash for longevity therapy.", "Недостаточно средств для терапии долголетия.")
	case strings.Contains(lower, "insufficient funds for lobbying"):
		return pick("Not enough cash for a policy campaign.", "Недостаточно средств для политической кампании.")
	case strings.Contains(lower, "insufficient funds for offshore deposit"):
		return pick("Not enough cash for an offshore deposit.", "Недостаточно средств для офшорного перевода.")
	case strings.Contains(lower, "insufficient offshore balance"):
		return pick("Not enough offshore balance for this transfer.", "Недостаточно средств на офшорном счёте.")
	case strings.Contains(lower, "insufficient funds for legal defense"):
		return pick("Not enough cash to retain legal counsel.", "Недостаточно средств для оплаты адвоката.")
	case strings.Contains(lower, "insufficient funds for storylet choice"):
		return pick("Not enough cash for this choice.", "Недостаточно средств для этого варианта.")
	case strings.Contains(lower, "insufficient funds for research publication fee"):
		return pick("Not enough cash for the academic publication fee.", "Недостаточно средств на публикацию научной статьи.")
	case strings.Contains(lower, "insufficient funds for patent filing fee"):
		return pick("Not enough cash for the patent filing fee.", "Недостаточно средств на подачу патентной заявки.")
	case strings.Contains(lower, "insufficient funds"):
		return pick("Not enough cash for this action.", "Недостаточно средств для этого действия.")

	case strings.Contains(lower, "while incarcerated"):
		return pick("This action is unavailable while incarcerated.", "Действие недоступно во время заключения.")
	case strings.Contains(lower, "compulsory military service"):
		return pick("This action is unavailable during active compulsory service.", "Действие недоступно во время прохождения срочной или альтернативной службы.")
	case strings.Contains(lower, "not currently employed"):
		return pick("You are not currently employed.", "Вы сейчас не трудоустроены.")
	case strings.Contains(lower, "pending layoff notice"):
		return pick("Resolve your pending layoff notice first.", "Сначала обработайте уведомление о сокращении.")
	case strings.Contains(lower, "primary residence must be in current residence city"):
		return pick("Primary residence must be located in your current city.", "Основное жильё должно находиться в вашем текущем городе.")
	case strings.Contains(lower, "available from age 18") || strings.Contains(lower, "requires age 18+") || strings.Contains(lower, "require age 18+") || strings.Contains(lower, "age 18+ required"):
		return pick("Available from age 18.", "Доступно с 18 лет.")
	case strings.Contains(lower, "age 17+"):
		return pick("Degree programs require age 17+.", "Поступление на дипломную программу доступно с 17 лет.")
	case strings.Contains(lower, "age 8+"):
		return pick("Night school is available from age 8.", "Вечерняя школа доступна с 8 лет.")
	case strings.Contains(lower, "ages 12-17"):
		return pick("Secondary focus selection is available between ages 12 and 17.", "Выбор школьного профиля доступен с 12 до 17 лет.")
	case strings.Contains(lower, "age >= 55") || strings.Contains(lower, "age 55+"):
		return pick("Available from age 55.", "Доступно с 55 лет.")
	case strings.Contains(lower, "outside parenting range"):
		return pick("Parenting is available between ages 18 and 58.", "Завести ребёнка можно в возрасте от 18 до 58 лет.")

	case strings.Contains(lower, "already enrolled in night school"):
		return pick("Already enrolled in night school.", "Вы уже учитесь в вечерней школе.")
	case strings.Contains(lower, "already attending formal school"):
		return pick("Already attending regular school.", "Персонаж уже учится в обычной школе.")
	case strings.Contains(lower, "already enrolled in "):
		return pick("Already enrolled in an active degree program.", "Вы уже учитесь на дипломной программе.")
	case strings.Contains(lower, "already hold "):
		return pick("You already hold this degree.", "У вас уже есть этот диплом.")
	case strings.Contains(lower, "enroll in school or night school before selecting"):
		return pick("Enroll in school before choosing a secondary focus.", "Сначала поступите в школу, чтобы выбрать профиль.")

	case strings.Contains(lower, "mobility condition"):
		return pick("This physical role is incompatible with your mobility condition.", "Эта физическая работа несовместима с ограничением подвижности.")
	case strings.HasPrefix(lower, "requires degree "):
		tier := extractQuotedToken(msg)
		if tier != "" && e != nil && e.Bundle != nil {
			degName := e.RenderTextRef(lang, kernel.NewTextRef("modern.degree."+tier, nil))
			if ru {
				return fmt.Sprintf("Требуется диплом: %s.", degName)
			}
			return fmt.Sprintf("Requires %s.", degName)
		}
		return pick("This role requires a higher education degree.", "Для этой должности требуется диплом о высшем образовании.")
	case strings.Contains(lower, "close blood relative"):
		return pick("Cannot marry a close family member.", "Нельзя вступить в брак с близким родственником.")
	case strings.Contains(lower, "marry_requires_partner"):
		return pick("Select an engaged partner or long-term close partner (cannot marry a stranger).", "Выберите помолвленного или близкого партнёра (брак с незнакомцем запрещён).")
	case strings.Contains(lower, "marry_requires_engagement"):
		return pick("Marriage requires engagement (or exclusive/cohabiting status with Trust >= 75).", "Для брака нужна помолвка (либо статус пары/сожительства при Доверии >= 75).")
	case strings.Contains(lower, "already_in_exclusive_relationship"):
		return pick("You are already in an exclusive or married relationship.", "Вы уже состоите в эксклюзивных отношениях или браке.")
	case strings.Contains(lower, "aromantic_dating_blocked"):
		return pick("Online dating is unavailable for aromantic characters.", "Онлайн-знакомства недоступны для аромантичных персонажей.")
	case strings.Contains(lower, "dating_boost_requires_profile"):
		return pick("Activate your online dating profile before subscribing to boost.", "Сначала активируйте анкету знакомств, чтобы подключить буст.")
	case strings.Contains(lower, "orientation or gender does not match"):
		return pick("Target orientation or gender identity is not romantically compatible.", "Романтическая ориентация или гендер цели не совпадают.")
	case strings.Contains(lower, "already verified on video call"):
		return pick("This match has already passed video verification.", "Этот матч уже прошёл видеопроверку.")
	case strings.Contains(lower, "requires >=3m dating"):
		return pick("Needs at least 3 months dating, Trust >= 45, and Romance >= 45.", "Требуется от 3 мес. свиданий, Доверие >= 45 и Романтика >= 45.")
	case strings.Contains(lower, "requires >=6m exclusive"):
		return pick("Needs at least 6 months exclusive in the same city, Trust >= 60, Romance >= 55.", "Требуется от 6 мес. эксклюзивности в одном городе, Доверие >= 60, Романтика >= 55.")
	case strings.Contains(lower, "requires >=9m") || strings.Contains(lower, "requires >=12m"):
		return pick("Needs longer relationship tenure, Trust >= 70+, and Romance >= 68.", "Требуется более долгий стаж отношений, Доверие >= 70+ и Романтика >= 68.")
	case strings.Contains(lower, "same city to move in together"):
		return pick("Your partner must live in the same city to move in together.", "Чтобы съехаться, партнёр должен жить в том же городе.")
	case strings.Contains(lower, "cannot interact with a deceased person"):
		return pick("You cannot interact with someone who has passed away.", "Нельзя взаимодействовать с умершим человеком.")
	case strings.Contains(lower, "cannot marry a deceased person"):
		return pick("You cannot marry someone who has passed away.", "Нельзя вступить в брак с умершим человеком.")
	case strings.Contains(lower, "requires regulated faculty"):
		facID := extractQuotedToken(msg)
		if facID != "" && e != nil && e.Bundle != nil {
			if fac, ok := e.Bundle.Faculties[facID]; ok {
				fName := e.RenderTextRef(lang, kernel.NewTextRef(fac.NameKey, nil))
				if ru {
					return fmt.Sprintf("Требуется профильный факультет: %s.", fName)
				}
				return fmt.Sprintf("Requires degree in %s.", fName)
			}
		}
		return pick("This regulated role requires a specialized academic degree.", "Для этой регулируемой профессии требуется профильное образование.")
	case strings.Contains(lower, "drivers_license"):
		return pick("Requires an active Driver's License from Licenses & Exams first.", "Сначала получите водительские права в разделе лицензий и экзаменов.")
	case strings.Contains(lower, "requires license tag \"atpl_pilot\""):
		return pick("Requires an active Airline Transport Pilot License (ATPL).", "Требуется действующая лицензия пилота транспортной авиации (ATPL).")
	case strings.Contains(lower, "requires license "):
		return pick("This regulated profession requires an active local license.", "Для этой профессии требуется действующая местная лицензия.")
	case strings.Contains(lower, "prerequisite degree "):
		tier := extractQuotedToken(msg)
		if tier != "" && e != nil && e.Bundle != nil {
			degName := e.RenderTextRef(lang, kernel.NewTextRef("modern.degree."+tier, nil))
			if ru {
				return fmt.Sprintf("Сначала требуется степень: %s.", degName)
			}
			return fmt.Sprintf("Requires prior %s degree.", degName)
		}
		return pick("Prerequisite degree required before enrolling.", "Для поступления требуется предыдущая ступень образования.")
	case strings.Contains(lower, "student loan requires credit score"):
		return pick("Student loans require a credit score of 620 or higher.", "Образовательный кредит доступен при кредитном рейтинге от 620.")
	case strings.Contains(lower, "exam retake cooldown"):
		return pick("Licensing exam retake is on a 3-month cooldown.", "Пересдача экзамена доступна через 3 месяца.")
	case strings.Contains(lower, "requires a living spouse or partner"):
		return pick("Starting a family requires a living spouse or partner.", "Чтобы завести ребёнка, нужен живой супруг или партнёр.")
	case strings.Contains(lower, "academic publishing requires"):
		return pick("Publishing requires a Master's/Professional/PhD degree, graduate enrollment, or a Science role.", "Публикация статей доступна со степенью магистра/специалиста/PhD, в аспирантуре или в науке.")
	case strings.Contains(lower, "publish paper cooldown active"):
		return pick("Academic paper submission is on a 12-month cooldown.", "Подать следующую научную статью можно через 12 месяцев.")
	case strings.Contains(lower, "patent filing requires"):
		return pick("Filing a patent requires at least 1 publication, a PhD, or a Rung 3+ STEM/engineering/medical role.", "Подача патента требует от 1 публикации, степень PhD или опыт от Middle в STEM/инженерии/медицине.")
	case strings.Contains(lower, "patent filing cooldown active"):
		return pick("Patent filing is on a 24-month cooldown.", "Подать следующую патентную заявку можно через 24 месяца.")
	case strings.Contains(lower, "no eligible granted patent"):
		return pick("No available granted patent for a deep-tech spinout.", "Нет свободного выданного патента для запуска спин-аута.")
	case strings.Contains(lower, "already launched a spinout"):
		return pick("This patent has already been commercialized as a spinout.", "По этому патенту уже запущен спин-аут.")
	case strings.Contains(lower, "spinout seed capital must be at least"):
		return pick("Seed capital is below the minimum required for a deep-tech spinout.", "Стартовый капитал ниже минимального порога для запуска спин-аута.")
	case strings.Contains(lower, "requires health >="):
		return pick("Health is below the medical certification minimum for this license.", "Уровень здоровья ниже медицинского минимума для этой лицензии.")
	case strings.Contains(lower, "credential eligibility"):
		return pick("Prerequisites for this credential are not met yet.", "Требования для получения этого сертификата/лицензии ещё не выполнены.")
	case strings.Contains(lower, "already own credential"):
		return pick("You already hold this credential.", "У вас уже есть этот сертификат/лицензия.")
	case strings.Contains(lower, "credential cannot be sold"):
		return pick("Professional credentials and licenses cannot be resold.", "Профессиональные сертификаты и лицензии нельзя продать.")
	case strings.Contains(lower, "already occupied"):
		return pick("This item slot is already occupied — sell or cancel your current item first.", "Этот слот уже занят — сначала продайте вещь или отмените текущий план.")
	case strings.Contains(lower, "already subscribed"):
		return pick("This plan is already active.", "Этот план уже подключён.")
	case strings.Contains(lower, "not offered in universal healthcare"):
		return pick("Basic catastrophic health plan is not needed under universal public healthcare.", "Базовая страховка не требуется в стране со всеобщей системой здравоохранения.")
	case strings.Contains(lower, "interview already in progress"):
		return pick("Finish your active interview before applying to another role.", "Завершите текущее собеседование перед подачей на новую вакансию.")
	case strings.Contains(lower, "already self-managing"):
		return pick("You can self-manage at most 2 businesses. Hire a manager [G] or start with a manager [M].", "Можно управлять самостоятельно максимум 2 бизнесами. Наймите директора [G] или откройте бизнес с директором [M].")
	case strings.Contains(lower, "already residing in city"):
		return pick("You already live in this city.", "Вы уже живёте в этом городе.")
	case strings.Contains(lower, "already married"):
		return pick("Character is already married.", "Персонаж уже состоит в браке.")
	case strings.Contains(lower, "no active spouse"):
		return pick("Character is not currently married.", "Персонаж не состоит в браке.")
	case strings.Contains(lower, "spouse must be at least age 18"):
		return pick("Selected partner must be at least 18 years old.", "Партнёру должно быть не менее 18 лет.")
	case strings.Contains(lower, "already retired"):
		return pick("Character is already retired.", "Персонаж уже на пенсии.")
	case strings.Contains(lower, "max 2 opportunities may be pinned"):
		return pick("You can pin at most 2 opportunities at once.", "Можно закрепить не более 2 возможностей одновременно.")
	case strings.Contains(lower, "no holdings in market") || strings.Contains(lower, "cannot sell "):
		return pick("You do not hold enough shares in this market to sell.", "Недостаточно акций этого рынка для продажи.")
	case strings.Contains(lower, "credit score below minimum"):
		return pick("Credit score is below the 580 minimum required.", "Кредитный рейтинг ниже минимальных 580.")
	case strings.Contains(lower, "prior foreclosure or bankruptcy"):
		return pick("Mortgages are unavailable during post-bankruptcy cooldown.", "Ипотека временно недоступна после банкротства.")
	case strings.Contains(lower, "36% dti"):
		return pick("During a credit crisis, monthly debt service cannot exceed 36% of your income.", "Во время кредитного кризиса платежи по долгам не могут превышать 36% дохода.")
	case strings.Contains(lower, "45% dti"):
		return pick("Monthly debt service would exceed 45% of your income.", "Ежемесячные платежи по долгам превысят 45% дохода.")
	case strings.Contains(lower, "minimum 20% down payment"):
		return pick("A minimum 20% down payment is required.", "Требуется первоначальный взнос не менее 20%.")
	case strings.Contains(lower, "minimum 35% down payment"):
		return pick("During credit tightening, commercial real estate requires at least 35% down payment.", "При ужесточении кредитования для коммерческой недвижимости нужен взнос не менее 35%.")
	case strings.Contains(lower, "minimum 25% down payment"):
		return pick("Commercial real estate requires at least 25% down payment.", "Для коммерческой недвижимости нужен взнос не менее 25%.")
	case strings.Contains(lower, "minimum 10% down payment"):
		return pick("A minimum 10% down payment is required.", "Требуется первоначальный взнос не менее 10%.")
	case strings.Contains(lower, "no living local parent for co-residence"):
		return pick("Requires a living parent residing in your current city.", "Нужен родитель, проживающий в вашем текущем городе.")
	case strings.Contains(lower, "adult coding requires a remote-ready computer"):
		return pick("Adult coding hobby requires owning a laptop, PC, or workstation.", "Для хобби «Программирование» взрослым нужен ноутбук или компьютер.")
	case strings.Contains(lower, "digital side hustle requires a remote-ready computer"):
		return pick("Online consulting and digital microshops require a laptop or computer.", "Для онлайн-консалтинга и цифрового микромагазина нужен ноутбук или компьютер.")
	case strings.Contains(lower, "no owned local residential property available"):
		return pick("You do not own a vacant residential property in this city.", "У вас нет свободного жилого объекта в этом городе.")
	case strings.Contains(lower, "commercial real estate cannot be primary residence"):
		return pick("Commercial properties cannot be used as a primary home.", "Коммерческий объект нельзя выбрать основным жильём.")
	case strings.Contains(lower, "occupied by an active business") || strings.Contains(lower, "occupied by another business"):
		return pick("Property is currently occupied by an active business.", "Объект сейчас занят действующим бизнесом.")
	case strings.Contains(lower, "already in mint condition"):
		return pick("Property is already in mint condition.", "Объект уже в идеальном состоянии.")
	case strings.Contains(lower, "already at requested or max renovation"):
		return pick("Property has already reached this renovation tier.", "Объект уже обновлён до этого уровня ремонта.")
	case strings.Contains(lower, "incompatible with business sector"):
		return pick("Commercial property class is incompatible with this business sector.", "Класс помещения несовместим с отраслью вашего бизнеса.")
	case strings.Contains(lower, "capacity smaller than business headcount"):
		return pick("Commercial premises capacity is smaller than current business headcount.", "Вместимость помещения меньше текущего штата бизнеса.")
	case strings.Contains(lower, "commercial premises must be in business city"):
		return pick("Commercial premises must be in the same city as the business.", "Помещение должно находиться в том же городе, что и бизнес.")
	case strings.Contains(lower, "620 refinance minimum"):
		return pick("Refinancing requires a credit score of at least 620.", "Для рефинансирования нужен кредитный рейтинг 620+.")
	case strings.Contains(lower, "ltv above 85% blocks refinancing"):
		return pick("Loan-to-value (LTV) above 85% blocks mortgage refinancing.", "Отношение долга к стоимости выше 85% блокирует рефинансирование.")
	case strings.Contains(lower, "12m seasoning cooldown"):
		return pick("Mortgage refinancing has a 12-month seasoning cooldown.", "Рефинансировать ипотеку можно раз в 12 месяцев.")
	case strings.Contains(lower, "required for credit line"):
		return pick("Credit score of 560+ is required for a personal credit line.", "Для кредитной линии нужен рейтинг 560+.")
	case strings.Contains(lower, "qualifying income too low"):
		return pick("Qualifying monthly income is too low for a credit line limit.", "Подтверждённый доход слишком низок для кредитного лимита.")
	case strings.Contains(lower, "exceeds available revolving credit limit"):
		return pick("Requested draw exceeds your available revolving credit limit.", "Запрошенная сумма превышает доступный лимит кредитной линии.")
	case strings.Contains(lower, "no active credit line balance to repay"):
		return pick("You have no active credit line balance to repay.", "Нет активной задолженности по кредитной линии.")
	case strings.Contains(lower, "corporate debt covenant exceeded"):
		return pick("Business credit limit reached for current revenue.", "Достигнут лимит кредитной линии для текущей выручки бизнеса.")
	case strings.Contains(lower, "property occupancy locked"):
		return pick("Property rental status is temporarily locked.", "Статус аренды недвижимости временно заблокирован.")
	case strings.Contains(lower, "joint_mortgage_requires_spouse"):
		return pick("Joint mortgage requires a living spouse or civil partner.", "Совместная ипотека требует наличия супруга или партнёра.")
	case strings.Contains(lower, "renovation already in progress") || strings.Contains(lower, "property under renovation"):
		return pick("Construction work is already in progress on this property.", "На этом объекте уже ведутся ремонтные работы.")
	case strings.Contains(lower, "raw land cannot be renovated"):
		return pick("Unimproved land plots cannot be remodeled.", "Земельный участок без строений нельзя отремонтировать.")
	case strings.Contains(lower, "distressed fixer-upper not available"):
		return pick("Distressed fixer-upper discount is unavailable for this asset class.", "Покупка под ремонт недоступна для этого класса объекта.")
	case strings.Contains(lower, "vacation home requires residential property"):
		return pick("Only residential tiers can be used as a vacation retreat.", "Режим отдыха доступен только для жилых объектов.")
	case strings.Contains(lower, "sandbox mode only"):
		return pick("Switching characters is available in Sandbox mode only.", "Переключение персонажа доступно только в режиме Песочницы.")
	case strings.Contains(lower, "maximum longevity protocol reached"):
		return pick("Maximum longevity therapy benefit already reached.", "Достигнут максимум эффекта терапии долголетия.")
	case strings.Contains(lower, "already retained higher tier") || strings.Contains(lower, "counsel already active"):
		return pick("This or higher legal counsel tier is already active.", "Этот или более высокий уровень юрзащиты уже активен.")
	case strings.Contains(lower, "minimum offshore transfer"):
		return pick("Minimum offshore transfer is $10,000.", "Минимальная сумма офшорного перевода — $10,000.")
	case strings.Contains(lower, "active character not alive"):
		return pick("This character's life has ended.", "Жизненный путь персонажа завершён.")
	case strings.Contains(lower, "no hiring firm in sector"):
		return pick("No employers in this sector are hiring in the selected city right now.", "В выбранном городе сейчас нет открытого найма в этом секторе.")
	case strings.Contains(lower, "must resolve fifo head interrupt"):
		return pick("Resolve the active life event before taking another action.", "Сначала примите решение по активному жизненному событию.")
	case strings.Contains(lower, "unavailable for character condition"):
		return pick("This choice is unavailable due to your character's condition.", "Этот вариант недоступен из-за особенностей персонажа.")
	case strings.Contains(lower, "retired character cannot launch"):
		return pick("Retired characters cannot launch career or venture campaigns.", "На пенсии нельзя запускать карьерные и бизнес-кампании.")
	case strings.Contains(lower, "campaign cooldown active"):
		return pick("Outreach campaign is cooling down — try again in a few months.", "Кампания поиска на перезарядке — повторите через несколько месяцев.")
	case strings.Contains(lower, "venture campaigns unavailable during bankruptcy"):
		return pick("Venture campaigns are unavailable during bankruptcy.", "Венчурные кампании недоступны в период банкротства.")
	case strings.Contains(lower, "finance_requires_partner"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.finance_requires_partner", nil))
	case strings.Contains(lower, "partner_supported_trust"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.partner_supported_trust", nil))
	case strings.Contains(lower, "supporter_insufficient"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.supporter_insufficient", nil))
	case strings.Contains(lower, "finance_cooldown"):
		return pick("Household finance scheme can be changed once every 6 months.", "Режим семейного бюджета можно менять раз в 6 месяцев.")
	case strings.Contains(lower, "prenup_requires_engaged"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.prenup_requires_engaged", nil))
	case strings.Contains(lower, "prenup_threshold"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.prenup_threshold", nil))
	case strings.Contains(lower, "divorce_phl_annulment"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.divorce_phl_annulment", nil))
	case strings.Contains(lower, "divorce_wait_required"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.divorce_wait_required", nil))
	case strings.Contains(lower, "no_active_dispute"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.no_active_dispute", nil))
	case strings.Contains(lower, "insufficient funds for divorce legal fees"):
		return pick("Insufficient funds to cover divorce filing and legal fees.", "Недостаточно средств на госпошлину и судебные расходы развода.")
	case strings.Contains(lower, "insufficient funds for counseling"):
		return pick("Insufficient funds to cover couples counseling fees.", "Недостаточно средств для оплаты семейного психотерапевта.")
	case strings.Contains(lower, "insufficient funds for prenuptial drafting"):
		return pick("Insufficient funds for prenuptial legal drafting.", "Недостаточно средств для оформления брачного договора.")
	case strings.Contains(lower, "trial separation requires spouse"):
		return pick("Trial separation is only available between married spouses.", "Временное раздельное проживание доступно только в браке.")
	case strings.Contains(lower, "already_pregnant"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.already_pregnant", nil))
	case strings.Contains(lower, "already_trying_to_conceive"):
		return pick("Trying to conceive is already active.", "Режим планирования зачатия уже активен.")
	case strings.Contains(lower, "already_married"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.already_married", nil))
	case strings.Contains(lower, "affair_requires_monogamy"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.affair_requires_monogamy", nil))
	case strings.Contains(lower, "poly_cap_reached"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.poly_cap_reached", nil))
	case strings.Contains(lower, "poly_requires_mode"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.poly_requires_mode", nil))
	case strings.Contains(lower, "close_rel_active_secondaries"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.close_rel_active_secondaries", nil))
	case strings.Contains(lower, "insufficient funds for larc insertion"):
		return pick("Insufficient funds to pay for LARC contraception insertion.", "Недостаточно средств для установки ВМС/импланта.")
	case strings.Contains(lower, "vip_pin_cap"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.vip_pin_cap", nil))
	case strings.Contains(lower, "favor_too_low"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.favor_too_low", nil))
	case strings.Contains(lower, "letter_exists"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.letter_exists", nil))
	case strings.Contains(lower, "bribery_blocked"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.bribery_blocked", nil))
	case strings.Contains(lower, "investor_lockup"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.investor_lockup", nil))
	case strings.Contains(lower, "apprenticeship_ineligible"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.apprenticeship_ineligible", nil))
	case strings.Contains(lower, "not_eligible_broker"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.not_eligible_broker", nil))
	case strings.Contains(lower, "contact_cap_reached"):
		return pick("Active non-family contact cap (28) reached.", "Достигнут лимит активных несемейных контактов (28).")
	case strings.Contains(lower, "will_age_18"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.will_age_18", nil))
	case strings.Contains(lower, "term_life_age_window"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.term_life_age_window", nil))
	case strings.Contains(lower, "term_life_not_active"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.term_life_not_active", nil))
	case strings.Contains(lower, "biz_heir_ineligible"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.biz_heir_ineligible", nil))
	case strings.Contains(lower, "biz_no_heir_designated"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.biz_no_heir_designated", nil))
	case strings.Contains(lower, "civil_opt_out_restricted"):
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.err.civil_opt_out_restricted", nil))
	case strings.Contains(lower, "insufficient funds for will registration notary fee"):
		return pick("Insufficient funds to pay will registration notary fee.", "Недостаточно средств на нотариальный сбор за оформление завещания.")
	case strings.Contains(lower, "insufficient funds for term life monthly premium"):
		return pick("Insufficient funds to cover first Term Life premium.", "Недостаточно средств для первого взноса по страховке жизни.")
	case strings.Contains(lower, "requires valid visa"):
		return pick("Valid visa, residency, or free-movement rights required before moving to this country (press [V]).", "Для переезда в эту страну требуется действующая виза, ВНЖ или союз свободного въезда (нажмите [V]).")
	case strings.Contains(lower, "entry restricted or re-entry ban"):
		return pick("Entry is restricted due to active sanctions or a temporary re-entry ban.", "Въезд ограничен из-за санкций или действующего запрета на въезд.")
	case strings.Contains(lower, "skilled_work_requires_qualification"):
		return pick("Skilled Work sponsorship requires a college/vocational degree or Rung 2+ experience.", "Для рабочей визы требуется диплом или квалифицированный опыт работы (уровень 2+).")
	case strings.Contains(lower, "golden_visa_unavailable"):
		return pick("Investor / Golden Visa program is not offered or has been abolished in this country.", "Инвестиционная / «Золотая» виза не действует или закрыта в этой стране.")
	case strings.Contains(lower, "permanent_residency_requires_stay"):
		return pick("Permanent Residency requires completing the statutory residency duration first.", "Для ПМЖ необходимо накопить установленный законом срок проживания в стране.")
	case strings.Contains(lower, "naturalization_requires_b1_language"):
		return pick("Citizenship naturalization requires at least B1 (50%) fluency in the host country language.", "Для получения гражданства требуется знание государственного языка не ниже уровня B1 (50%).")
	case strings.Contains(lower, "naturalization_requires_stay"):
		return pick("Citizenship naturalization requires completing the statutory residency duration.", "Для натурализации необходимо прожить в стране установленный законом срок.")
	case strings.Contains(lower, "asylum_requires_crisis_or_persecution"):
		return pick("Humanitarian asylum requires documented crisis instability or severe state persecution.", "Гуманитарное убежище доступно только при кризисе или документированном преследовании на родине.")
	case strings.Contains(lower, "asylum_article_1f_bar"):
		return pick("Humanitarian asylum is barred under UNHCR Article 1F for unexpunged violent or organized felonies.", "По статье 1F Конвенции ООН убежище недоступно при непогашенной судимости за насильственные или организованные тяжкие преступления.")
	case strings.Contains(lower, "asylum_destination_unsafe"):
		return pick("Target country is not an eligible safe destination for your asylum claim.", "Выбранная страна не подходит в качестве безопасного убежища для данного прошения.")
	case strings.Contains(lower, "classroom language cap c1"):
		return pick("Classroom courses cap at C1 (85%); reach C2 mastery via in-country immersion.", "Языковые курсы доводят до C1 (85%); уровень C2 достигается погружением при жизни в стране.")
	case strings.Contains(lower, "student_visa_forbids_business"):
		return pick("Your active Student Visa prohibits launching or self-employing a business in this country.", "Студенческая виза в этой стране запрещает открытие собственного бизнеса.")
	case strings.Contains(lower, "student_visa_campus_only"):
		return pick("Your US Student Visa (F-1) limits term-time work to on-campus or research roles.", "Студенческая виза США (F-1) разрешает подработку только на кампусе или в науке.")
	case strings.Contains(lower, "student_visa_rung_limit"):
		return pick("International Student Visas only permit part-time entry roles (Rung 1-2) during study.", "Студенческая виза разрешает только подработку начального уровня (ранг 1-2).")
	case strings.Contains(lower, "whv_seasonal_role_limit"):
		return pick("Working Holiday permits apply to seasonal and entry Rung 1-2 roles in eligible sectors.", "Виза Work & Travel допускает сезонные и начальные должности 1-2 ранга в профильных секторах.")
	case strings.Contains(lower, "whv_employer_6m_cap"):
		return pick("Working Holiday rules cap work with the same employer at 6 months — switch employers.", "Лимит работы на одного работодателя по визе Work & Travel (6 мес.) исчерпан — смените компанию.")
	case strings.Contains(lower, "whv_no_bilateral_treaty"):
		return pick("No bilateral Working Holiday treaty between your citizenship and this country (students 18-29 can join Summer W&T in Apr-Aug).", "Нет двустороннего договора WHV для вашего паспорта (студентам 18-29 лет доступен летний Work & Travel).")
	case strings.Contains(lower, "whv_age_exceeded"):
		return pick("Age exceeds Working Holiday / Work & Travel eligibility limits for this country.", "Возраст превышает лимит программы Working Holiday / Work & Travel для этой страны.")
	case strings.Contains(lower, "whv_already_used"):
		return pick("Working Holiday permit can only be held once per destination country.", "Виза Working Holiday в эту страну оформляется только один раз.")
	case strings.Contains(lower, "spouse_visa_requires_partner"):
		return pick("Spousal / Family Visa requires an engaged partner or spouse holding citizenship or PR in this country.", "Для семейной визы требуется официальный супруг или помолвленный партнёр с гражданством либо ПМЖ этой страны.")
	case strings.Contains(lower, "spouse_visa_requires_history"):
		return pick("Spousal Visa requires Relationship Strength >= 65 and at least 6 months together.", "Для супружеской визы требуется прочность отношений >= 65 и стаж от 6 месяцев.")
	case strings.Contains(lower, "study_abroad_language_gate"):
		return pick("Study Abroad admission requires B2 (60+) fluency in the host language or B2+ (70+) English on English-taught hubs.", "Поступление за рубеж требует уровня B2 (60+) по языку страны либо B2+ (70+) по английскому.")
	case strings.Contains(lower, "study_abroad_subsistence_proof"):
		return pick("Liquid funds are below the required tuition + 12-month living subsistence proof threshold.", "Ликвидных средств недостаточно для оплаты и подтверждения финансов на 12 мес. проживания.")
	case strings.Contains(lower, "insufficient funds for foreign subsidiary"):
		return pick("Insufficient liquid funds to capitalize the new foreign subsidiary (requires 24x target median wage).", "Недостаточно средств для открытия зарубежного филиала (требуется 24х медианной зарплаты цели).")
	case strings.Contains(lower, "insufficient funds for visa"):
		return pick("Insufficient liquid funds to cover visa fees or required investor capital.", "Недостаточно средств для уплаты визового сбора или инвестиционного капитала.")
	case strings.Contains(lower, "digital_nomad_visa_unavailable"):
		return pick("Digital Nomad Visa is not offered by this country.", "Виза цифрового кочевника недоступна в этой стране.")
	case strings.Contains(lower, "dnv_requires_remote_income"):
		return pick("Digital Nomad Visa requires a Global/Regional Remote job or an eligible online business.", "Для визы цифрового кочевника нужна удалённая работа или подходящий онлайн-бизнес.")
	case strings.Contains(lower, "dnv_income_or_savings_insufficient"):
		return pick("Remote income or liquid savings fall below this country's Digital Nomad Visa threshold.", "Удалённый доход или сбережения ниже порога визы цифрового кочевника для этой страны.")
	case strings.Contains(lower, "nomad_visa_forbids_mortgage"):
		return pick("Local mortgages are unavailable on temporary Digital Nomad or Short-Stay permits.", "Местная ипотека недоступна по визе цифрового кочевника или краткосрочному пребыванию.")
	case strings.Contains(lower, "remote-only permit") || strings.Contains(lower, "prohibits local domestic employment"):
		return pick("Digital Nomad / remote-only permit prohibits taking local domestic jobs in the host country.", "Виза цифрового кочевника запрещает локальный найм в стране пребывания.")
	case strings.Contains(lower, "ict_requires_mnc_employer"):
		return pick("Intra-Company Transfer requires working at a multinational corporation (MNC) or owning an expanded MNC business.", "Внутрикорпоративный перевод (ICT) доступен только сотрудникам MNC или владельцам зарубежного филиала.")
	case strings.Contains(lower, "ict_requires_tenure"):
		return pick("Intra-Company Transfer requires at least 18 months cumulative tenure with your MNC group.", "Для перевода в MNC требуется минимум 18 месяцев стажа в корпорации.")
	case strings.Contains(lower, "ict_requires_rung"):
		return pick("Intra-Company Transfer requires Rung 2+ specialist or management seniority.", "Для перевода в MNC требуется квалификация не ниже 2-го уровня.")
	case strings.Contains(lower, "ict_requires_performance"):
		return pick("Intra-Company Transfer requires Performance >= 68.", "Для внутрикорпоративного перевода требуется эффективность не ниже 68.")
	case strings.Contains(lower, "ict_employer_distressed"):
		return pick("Intra-Company Transfers are paused while your employer is in financial distress.", "Переводы внутри компании приостановлены из-за финансового кризиса работодателя.")
	case strings.Contains(lower, "ict_requires_foreign_hub"):
		return pick("Select a foreign city outside your current country of residence for an Intra-Company Transfer.", "Выберите зарубежный город для внутрикорпоративного перевода.")
	case strings.Contains(lower, "ict_not_in_mnc_footprint"):
		return pick("Your MNC does not operate a subsidiary hub in this country.", "Ваша корпорация (MNC) не представлена в этой стране.")
	case strings.Contains(lower, "ict_cooling_off_active"):
		return pick("Statutory post-permit cooling-off period is active for this country.", "Для этой страны действует обязательный период ожидания (cooling-off) после прошлой визы.")
	case strings.Contains(lower, "subsidiary_requires_headcount"):
		return pick("Opening a foreign subsidiary requires scaling headcount to 50+ employees.", "Открытие зарубежного филиала требует штата не менее 50 сотрудников.")
	case strings.Contains(lower, "subsidiary_requires_productivity"):
		return pick("Opening a foreign subsidiary requires firm productivity >= 1.40x.", "Открытие зарубежного филиала требует производительности бизнеса не ниже 1.40x.")
	case strings.Contains(lower, "subsidiary_requires_ebitda_streak"):
		return pick("Opening a foreign subsidiary requires a 12-month consecutive positive EBITDA streak.", "Открытие зарубежного филиала требует 12 месяцев подряд положительной EBITDA.")
	case strings.Contains(lower, "subsidiary must target a foreign country"):
		return pick("Select a foreign country to open a cross-border subsidiary.", "Выберите зарубежную страну для открытия филиала.")
	case strings.Contains(lower, "irregular overstay status"):
		return pick("Irregular overstay status prohibits formal local employment.", "Нарушение визового режима запрещает официальный наём в стране.")
	case strings.Contains(lower, "requires local work authorization or visa"):
		return pick("Requires local work authorization or an eligible work visa.", "Требуется местное разрешение на работу или рабочая виза.")
	case strings.Contains(lower, "asylum claim is under adjudication"):
		return pick("Formal employment is blocked while your asylum claim is under adjudication.", "Официальная работа недоступна, пока заявление о предоставлении убежища на рассмотрении.")
	case strings.Contains(lower, "employer-bound and firm does not sponsor"):
		return pick("Current visa is employer-bound and this firm does not sponsor visa transfers.", "Текущая виза привязана к работодателю, а эта компания не оформляет перевод.")
	case strings.Contains(lower, "active permit does not grant local work authorization"):
		return pick("Active permit does not grant local work authorization.", "Действующий статус пребывания не даёт права на местную работу.")
	case strings.Contains(lower, "whv_same_country"):
		return pick("Working Holiday permits apply to foreign partner countries, not your current residence.", "Виза Work & Travel оформляется только для другой страны, не для текущей.")
	case strings.Contains(lower, "whv_free_move_held"):
		return pick("You already hold unrestricted work and residence rights in this country.", "У вас уже есть право на свободное проживание и работу в этой стране.")
	case strings.Contains(lower, "whv_age_under_18"):
		return pick("Working Holiday / Work & Travel requires being at least 18 years old.", "Программы Working Holiday и Work & Travel доступны с 18 лет.")
	case strings.Contains(lower, "discreet_mode_requires_partner"):
		return pick("Discreet Mode applies when managing a romantic partnership under restrictive local laws.", "Негласный режим доступен при наличии партнёра в стране с ограничениями.")
	case strings.Contains(lower, "transition_lgr_requires_clinical"):
		return pick("Legal gender recognition here requires completing prior transition assessment steps.", "Для смены юридического маркера пола здесь требуется предварительный медицинский этап.")
	case strings.Contains(lower, "already at maximum observance"):
		return pick("Religious observance is already at maximum level.", "Уровень религиозности уже максимален.")
	case strings.Contains(lower, "already secular") || strings.Contains(lower, "already_unaffiliated"):
		return pick("Beliefs are already secular / non-religious.", "Убеждения уже светские.")
	case strings.Contains(lower, "already following this religion"):
		return pick("Character already follows this tradition.", "Персонаж уже придерживается этой традиции.")
	case strings.Contains(lower, "insufficient mental bandwidth"):
		return pick("Not enough free mental bandwidth right now — free up load or rest.", "Недостаточно свободной нагрузки (BW) — снизьте нагрузку или отдохните.")
	case strings.Contains(lower, "requires age 16+"):
		return pick("Requires age 16 or older.", "Доступно с 16 лет.")
	case strings.Contains(lower, "requires age 18+"):
		return pick("Requires age 18 or older.", "Доступно с 18 лет.")
	case strings.Contains(lower, "close_rel_active_secondaries"):
		return pick("End secondary romantic links before closing this relationship.", "Сначала завершите второстепенные связи, прежде чем закрывать отношения.")
	case strings.Contains(lower, "affair_requires_monogamy"):
		return pick("Action conflicts with the current exclusive/monogamous arrangement.", "Действие противоречит текущим условиям пары.")
	case strings.Contains(lower, "target is already a spouse"):
		return pick("This person is already your spouse.", "Этот человек уже состоит с вами в браке.")
	case strings.Contains(lower, "target is already a committed partner"):
		return pick("This person is already a committed partner.", "Этот человек уже ваш постоянный партнёр.")
	case strings.Contains(lower, "requires an active partner or spouse"):
		return pick("Requires an active partner or spouse.", "Требуется постоянный партнёр или брак.")
	case strings.Contains(lower, "no residential market quote available"):
		return pick("No residential property quote is available in this city yet.", "В этом городе пока нет доступных предложений жилья для покупки.")
	case strings.Contains(lower, "requires a minor child") || strings.Contains(lower, "requires at least one living minor child"):
		return pick("Requires at least one living minor child under 18.", "Требуется хотя бы один несовершеннолетний ребёнок до 18 лет.")
	case strings.Contains(lower, "no owned property to toggle"):
		return pick("No secondary owned property available to switch occupancy mode.", "Нет второй собственной недвижимости для смены режима сдачи.")
	case strings.Contains(lower, "no resellable owned gear"):
		return pick("No resellable owned gear available right now.", "Нет ликвидного имущества для продажи.")
	case strings.Contains(lower, "not_eligible_broker"):
		return pick("Requires an Angel or VC investor contact in your network.", "Требуется контакт бизнес-ангела или венчурного инвестора.")
	case strings.Contains(lower, "no owned business"):
		return pick("Requires owning an active business.", "Требуется действующий собственный бизнес.")
	case strings.Contains(lower, "insufficient funds for fixed deposit"):
		return pick("Not enough cash to open a fixed-term deposit.", "Недостаточно средств для открытия срочного вклада.")
	case strings.Contains(lower, "no active fixed deposit"):
		return pick("You hold no active fixed-term deposit to redeem.", "У вас нет активного срочного вклада для закрытия.")
	case strings.Contains(lower, "no bond holding to sell"):
		return pick("You hold no sovereign bonds available to sell.", "У вас нет государственных облигаций для продажи.")
	case strings.Contains(lower, "subscription is not active"):
		return pick("This subscription plan is not currently active.", "Эта подписка сейчас не активна.")
	case strings.Contains(lower, "insufficient funds for relocation"):
		return pick("Not enough cash to cover relocation expenses.", "Недостаточно средств для оплаты переезда.")
	case strings.Contains(lower, "insufficient funds for trade union dues"):
		return pick("Not enough cash to cover first month trade union dues.", "Недостаточно средств для оплаты первого профсоюзного взноса.")
	case strings.Contains(lower, "inflation lag below 3% cola threshold"):
		return pick("Requires at least a 3% cumulative CPI inflation lag before negotiating a COLA raise.", "Для переговоров об индексации требуется отставание зарплаты от инфляции не менее 3%.")
	case strings.Contains(lower, "cola raise negotiation"):
		return pick("Inflation COLA raise negotiation is on a 12-month cooldown.", "Переговоры об индексации доступны раз в 12 месяцев.")
	case strings.Contains(lower, "not currently employed for cola negotiation"):
		return pick("Requires an active formal job to negotiate a COLA raise.", "Для переговоров об индексации нужна активная работа.")
	case strings.Contains(lower, "not an active trade union member"):
		return pick("You are not currently a member of any trade union.", "Вы сейчас не состоите ни в одном профсоюзе.")
	case strings.Contains(lower, "already an active trade union member"):
		return pick("You are already an active trade union member.", "Вы уже состоите в профсоюзе.")
	case strings.Contains(lower, "cannot join union while incarcerated"):
		return pick("Cannot join a trade union while incarcerated.", "Нельзя вступить в профсоюз во время заключения.")
	case strings.Contains(lower, "cannot relocate while incarcerated"):
		return pick("Cannot relocate while incarcerated.", "Нельзя переехать во время заключения.")
	case strings.Contains(lower, "cannot relocate during compulsory military service"):
		return pick("Cannot relocate during compulsory military service.", "Нельзя переехать во время обязательной воинской службы.")
	case strings.Contains(lower, "voluntary retirement requires age"):
		return pick("Voluntary retirement requires reaching minimum retirement age.", "Добровольный выход на пенсию доступен с пенсионного возраста.")
	case strings.Contains(lower, "income-contingent loan unavailable"):
		return pick("Income-contingent student loan is unavailable in this jurisdiction or track.", "Студенческий кредит с привязкой к доходу недоступен для этой программы.")
	case strings.Contains(lower, "luxury lease unavailable during bankruptcy"):
		return pick("Luxury leases are unavailable while bankruptcy restructuring is active.", "Элитная аренда недоступна во время процедуры банкротства.")
	case strings.Contains(lower, "credit line unavailable during bankruptcy"):
		return pick("Credit lines cannot be drawn while bankruptcy restructuring is active.", "Кредитная линия заблокирована во время процедуры банкротства.")
	case strings.Contains(lower, "auto loan unavailable during bankruptcy"):
		return pick("Auto loans are unavailable while bankruptcy restructuring is active.", "Автокредиты недоступны во время процедуры банкротства.")
	case strings.Contains(lower, "action unavailable while incarcerated"):
		return pick("This action is unavailable while incarcerated.", "Это действие недоступно во время заключения.")
	case strings.Contains(lower, "already in active bankruptcy restructuring"):
		return pick("You are already in active bankruptcy restructuring.", "Процедура личного банкротства уже активна.")
	case strings.Contains(lower, "debt load or arrears insufficient for voluntary bankruptcy"):
		return pick("Debt load or arrears do not yet meet voluntary bankruptcy thresholds.", "Долговая нагрузка и просрочки недостаточны для добровольного банкротства.")
	case strings.Contains(lower, "already enrolled in this welfare program"):
		return pick("You are already enrolled in this welfare program.", "Вы уже получаете это социальное пособие.")
	case strings.Contains(lower, "unemployment insurance requires unemployment"):
		return pick("Unemployment insurance is only available while unemployed.", "Пособие по безработице доступно только при отсутствии работы.")
	case strings.Contains(lower, "unemployment insurance requires recent involuntary layoff"):
		return pick("Unemployment insurance requires a recent involuntary layoff.", "Пособие по безработице требует недавнего вынужденного увольнения.")
	case strings.Contains(lower, "unemployment insurance unavailable in current welfare tier or residency"):
		return pick("Unemployment insurance is unavailable under this country's safety net or residency rules.", "Пособие по безработице недоступно при текущем статусе или системе соцзащиты.")
	case strings.Contains(lower, "social assistance unavailable for current citizenship or tier"):
		return pick("Social assistance is unavailable under your current residency status or welfare tier.", "Социальная помощь недоступна при текущем статусе или уровне соцзащиты страны.")
	case strings.Contains(lower, "income or savings exceed social assistance threshold"):
		return pick("Income or cash savings exceed the social assistance means-test ceiling.", "Доход или сбережения превышают порог для получения социальной помощи.")
	case strings.Contains(lower, "day labor available once per month"):
		return pick("Temporary day labor is on a 1-month cooldown.", "Временная подработка доступна раз в месяц.")
	case strings.Contains(lower, "day labor reserved for unemployed, homeless, or low-cash households"):
		return pick("Day labor is reserved for unemployed, homeless, or low-cash households.", "Подённая подработка доступна безработным, в ЧП-жилье или при нехватке средств.")
	case strings.Contains(lower, "already living with parents"):
		return pick("You are already living in parental housing.", "Вы уже проживаете с родителями.")
	case strings.Contains(lower, "family shelter reserved for housing distress"):
		return pick("Emergency family shelter is only needed during housing distress or emergency housing.", "Кризисный переезд к родителям доступен при острой жилищной нужде.")
	case strings.Contains(lower, "no living local parent available for emergency shelter"):
		return pick("No living local parent in this city is available to offer shelter.", "В этом городе нет проживающих рядом родителей, способных принять вас.")
	case strings.Contains(lower, "retirement contributions require age"):
		return pick("Retirement contributions require age 18 or older.", "Пополнение пенсионных счетов доступно с 18 лет.")
	case strings.Contains(lower, "no tax-advantaged retirement wrapper available"):
		return pick("No tax-advantaged retirement wrapper is available in your current country.", "В текущей стране нет льготного пенсионного счёта.")
	case strings.Contains(lower, "contribution amount must be positive"):
		return pick("Contribution amount must be positive.", "Сумма взноса должна быть положительной.")
	case strings.Contains(lower, "contribution exceeds remaining annual retirement limit"):
		return pick("Contribution exceeds your remaining annual retirement allowance.", "Сумма взноса превышает остаток годового пенсионного лимита.")
	case strings.Contains(lower, "insufficient cash for retirement contribution"):
		return pick("Not enough cash on hand for that retirement contribution.", "Недостаточно наличных средств для пополнения пенсионного счёта.")
	case strings.Contains(lower, "no positive retirement account balance to withdraw"):
		return pick("No positive retirement account balance is available to withdraw.", "Нет средств на пенсионных счетах для снятия.")
	case strings.Contains(lower, "withdrawal amount must be positive"):
		return pick("Withdrawal amount must be positive.", "Сумма снятия должна быть положительной.")
	case strings.Contains(lower, "withdrawal exceeds retirement account balance"):
		return pick("Withdrawal amount exceeds the account balance.", "Сумма снятия превышает баланс пенсионного счёта.")
	case strings.HasPrefix(lower, "entry restricted or re-entry ban active for "):
		iso := strings.TrimSpace(msg[len("entry restricted or re-entry ban active for "):])
		cName := e.countryDisplayNameByISO3(lang, iso)
		if ru {
			return fmt.Sprintf("Въезд ограничен или действует запрет на въезд (%s).", cName)
		}
		return fmt.Sprintf("Entry restricted or re-entry ban active for %s.", cName)
	case strings.HasPrefix(lower, "requires valid visa or free-movement rights for "):
		iso := strings.TrimSpace(msg[len("requires valid visa or free-movement rights for "):])
		cName := e.countryDisplayNameByISO3(lang, iso)
		if ru {
			return fmt.Sprintf("Требуется действующая виза или право свободного въезда (%s).", cName)
		}
		return fmt.Sprintf("Requires valid visa or free-movement rights for %s.", cName)
	case strings.Contains(lower, "crime_blocked_in_custody"):
		return pick("Action unavailable while detained or incarcerated.", "Действие недоступно под стражей или в заключении.")
	case strings.Contains(lower, "crime_requires_min_age"):
		return pick("Too young for this criminal operation.", "Возраст недостаточен для этой операции.")
	case strings.Contains(lower, "offense cooldown active"):
		return pick("This operation is still on cooldown.", "Эта операция ещё на перезарядке.")
	case strings.Contains(lower, "insufficient bandwidth for offense"):
		return pick("Not enough free bandwidth for this operation.", "Недостаточно свободного ресурса времени для операции.")
	case strings.Contains(lower, "embezzlement_requires_position"):
		return pick("Requires career Rung 2+ or an owned business.", "Требуется должность уровня 2+ или собственный бизнес.")
	case strings.Contains(lower, "tax_fraud_requires_assets"):
		return pick("Requires an owned business or $100K+ net worth.", "Требуется собственный бизнес или капитал от $100K.")
	case strings.Contains(lower, "insufficient cash for operation stake"):
		return pick("Not enough liquid cash for the operation stake.", "Недостаточно наличных для ставки по операции.")
	case strings.Contains(lower, "prison_routine_requires_incarceration"):
		return pick("Prison routines are only available while incarcerated.", "Режим заключения доступен только во время отбывания срока.")
	case strings.Contains(lower, "no_dirty_proceeds_to_launder"):
		return pick("No illicit proceeds require laundering.", "Нет нелегальных доходов для легализации.")
	case strings.Contains(lower, "launder_business_requires_owned_firm"):
		return pick("Owning an active business front is required for this channel.", "Для этого канала требуется действующий собственный бизнес.")
	case strings.Contains(lower, "launder_offshore_requires_50k"):
		return pick("Offshore laundering requires at least $50,000 in offshore custody.", "Для офшорной схемы требуется минимум $50,000 в офшоре.")
	case strings.Contains(lower, "insufficient cash for laundering structuring cost"):
		return pick("Not enough cash to cover structuring fees and corporate tax.", "Недостаточно наличных на оплату комиссии и корпоративного налога.")
	case strings.Contains(lower, "expungement_requires_clean_status"):
		return pick("Expungement requires Clean legal standing.", "Для снятия судимости требуется чистый правовой статус.")
	case strings.Contains(lower, "expungement cooldown active"):
		return pick("Expungement filing is on cooldown after a prior denial.", "Повторная подача на снятие судимости на перезарядке.")
	case strings.Contains(lower, "no_unexpunged_conviction"):
		return pick("No eligible conviction requires expungement.", "Нет непогашенных судимостей для снятия.")
	case strings.Contains(lower, "expungement_statutory_wait_active"):
		return pick("Statutory clean waiting period has not elapsed yet.", "Законный срок ожидания без нарушений ещё не истёк.")
	case strings.Contains(lower, "insufficient cash for expungement filing"):
		return pick("Not enough cash for court expungement filing fees.", "Недостаточно средств на госпошлину за снятие судимости.")
	case strings.Contains(lower, "criminal_record_sector_blocked"):
		return pick("An unexpunged criminal conviction bars entry into this sector.", "Непогашенная судимость закрывает доступ к этой отрасли.")
	case strings.Contains(lower, "visa_criminal_inadmissible"):
		return pick("Inadmissible under target country's criminal-record visa law.", "Запрет на въезд по визовому закону целевой страны из-за судимости.")
	case strings.Contains(lower, "syndicate_witsec_barred"):
		return pick("Underworld entry is barred while cooperating or under witness protection.", "Вход в синдикат запрещён при сотрудничестве или под защитой свидетелей.")
	case strings.Contains(lower, "syndicate_already_member"):
		return pick("Already an active member of an organized crime syndicate.", "Вы уже состоите в организованном синдикате.")
	case strings.Contains(lower, "syndicate_requires_rep_30"):
		return pick("Syndicate entry requires 30+ Underworld Rep, prison sponsorship, or corporate white-collar rank.", "Для входа требуется авторитет 30+, рекомендация из колонии или руководящий пост в финансах/праве.")
	case strings.Contains(lower, "syndicate_found_requires_age_23"):
		return pick("Founding an independent crew requires age 23 or older.", "Создание независимого клана доступно с 23 лет.")
	case strings.Contains(lower, "syndicate_found_requires_rep_50"):
		return pick("Founding a syndicate crew requires 50+ Underworld Rep.", "Для создания собственного клана требуется 50+ авторитета.")
	case strings.Contains(lower, "syndicate_found_requires_front_or_contacts"):
		return pick("Requires an owned active business front or 2+ trusted underworld contacts.", "Требуется собственный активный бизнес прикрытия или от 2 доверенных контактов в подполье.")
	case strings.Contains(lower, "insufficient cash for syndicate startup escrow"):
		return pick("Not enough liquid cash for independent crew startup escrow.", "Недостаточно наличных для стартового фонда независимого клана.")
	case strings.Contains(lower, "syndicate_requires_membership"):
		return pick("Requires active syndicate membership.", "Требуется членство в синдикате.")
	case strings.Contains(lower, "syndicate_already_max_rank"):
		return pick("Already at the top syndicate rank (Boss).", "Достигнут высший ранг синдиката (Босс).")
	case strings.Contains(lower, "syndicate_promotion_gates_unmet"):
		return pick("Promotion tenure, Boss Trust, Underworld Rep, or Crew Loyalty requirements not yet met.", "Не выполнены требования по стажу, доверию босса, авторитету или лояльности группы.")
	case strings.Contains(lower, "syndicate_crew_requires_capo"):
		return pick("Crew roster management requires Capo rank or higher.", "Управление бойцами доступно с ранга Капо и выше.")
	case strings.Contains(lower, "syndicate_crew_at_cap"):
		return pick("Syndicate crew roster is already at your current rank capacity.", "Штат бойцов синдиката уже заполнен на вашем текущем ранге.")
	case strings.Contains(lower, "syndicate_crew_member_not_found"):
		return pick("No active crew member found for that action.", "Активный боец группы для этого действия не найден.")
	case strings.Contains(lower, "insufficient cash for crew bonus"):
		return pick("Not enough cash on hand to pay crew loyalty bonuses.", "Недостаточно наличных для выплаты премии группе.")
	case strings.Contains(lower, "syndicate_racket_requires_soldier"):
		return pick("Requires Soldier rank or higher to manage front-bound rackets.", "Для управления схемами через бизнес требуется ранг Боец или выше.")
	case strings.Contains(lower, "syndicate_racket_requires_edu_50"):
		return pick("Cross-border cyber fraud operations require Education 50+.", "Кибермошенничество требует образования 50+.")
	case strings.Contains(lower, "syndicate_racket_requires_owned_firm"):
		return pick("Requires owning an active legitimate business front to bind this racket.", "Требуется действующий собственный бизнес для запуска этой схемы.")
	case strings.Contains(lower, "syndicate_racket_sector_incompatible"):
		return pick("Selected business sector cannot host this racket.", "Отрасль выбранного бизнеса не подходит для данной схемы.")
	case strings.Contains(lower, "syndicate_bribe_not_active"):
		return pick("No active bribe retainer is held for this official role.", "По данной должности нет активного подкупа.")
	case strings.Contains(lower, "syndicate_bribe_requires_soldier"):
		return pick("Establishing official retainers requires Soldier+ rank or 35+ Underworld Rep.", "Подкуп должностных лиц доступен с ранга Боец или при 35+ авторитета.")
	case strings.Contains(lower, "syndicate_bribe_role_already_active"):
		return pick("A corrupt retainer is already active for this role.", "Связь по этой должности уже установлена.")
	case strings.Contains(lower, "syndicate_bribe_at_cap"):
		return pick("Maximum limit of 2 active corrupt official retainers reached.", "Достигнут лимит в 2 активные связи во власти.")
	case strings.Contains(lower, "insufficient cash for bribe retainer"):
		return pick("Not enough cash for the monthly official retainer payment.", "Недостаточно наличных на оплату содержания продажного чиновника.")
	case strings.Contains(lower, "syndicate_buyout_requires_capo"):
		return pick("Clean syndicate buyout or retirement requires Capo rank or higher.", "Чистый выход из синдиката доступен с ранга Капо и выше.")
	case strings.Contains(lower, "syndicate_buyout_requires_clean_case"):
		return pick("Cannot execute a clean buyout while wiretap evidence is 30%+ or a conspiracy probe is active.", "Чистый выход невозможен при прослушке от 30% или активном расследовании ОПС.")
	case strings.Contains(lower, "syndicate_buyout_requires_zero_dirty"):
		return pick("Launder all dirty proceeds to zero before requesting a clean exit.", "Полностью отмойте всю теневую выручку до нуля перед чистым выходом.")
	case strings.Contains(lower, "insufficient cash for buyout severance"):
		return pick("Not enough cash on hand for syndicate buyout severance.", "Недостаточно наличных на откупные для чистого выхода.")
	case strings.Contains(lower, "witsec_requires_cooperation"):
		return pick("Witness protection is available only after §5K1.1 state's-witness cooperation.", "Программа защиты свидетелей открывается только после сделки со следствием.")
	case strings.Contains(lower, "launder_exceeds_front_cap"):
		return pick("Laundering amount exceeds the owned business front's legitimate monthly sector capacity.", "Сумма отмывания превышает допустимый легальный оборот вашего бизнеса прикрытия.")
	case strings.Contains(lower, "civic_witsec_barred"):
		return pick("Public office is unavailable while under Witness Protection.", "Государственная служба недоступна под программой защиты свидетелей.")
	case strings.Contains(lower, "civic_requires_citizenship"):
		return pick("Citizenship in your residence country is required to hold public office.", "Для занятия госдолжности требуется гражданство страны проживания.")
	case strings.Contains(lower, "civic_requires_min_age_"):
		return pick("Minimum constitutional age requirement for this office rung is not yet met.", "Возраст ещё не соответствует минимальному цензу для этого поста.")
	case strings.Contains(lower, "civic_felony_barred"):
		return pick("An active felony conviction bars candidacy or public appointment.", "Непогашенная тяжкая судимость закрывает доступ к госдолжностям.")
	case strings.Contains(lower, "civic_campaign_already_active"):
		return pick("An electoral or appointment campaign is already underway.", "Избирательная кампания или конкурс на должность уже запущены.")
	case strings.Contains(lower, "civic_country_not_electoral"):
		return pick("This political regime fills offices via appointment or cadre track rather than open elections.", "В этой системе власти посты замещаются через назначения, а не открытые выборы.")
	case strings.Contains(lower, "civic_term_limit_reached"):
		return pick("Constitutional executive term limit has been reached in this country.", "Исчерпан конституционный предел сроков на высшем посту.")
	case strings.Contains(lower, "civic_appointment_unsupported"):
		return pick("This office tier is filled by democratic ballot rather than appointment.", "В этой системе данная должность избирается на выборах, а не назначается.")
	case strings.Contains(lower, "civic_cadre_requires_degree"):
		return pick("An earned university degree is required for civil-service / senior appointive posts.", "Для кадрового или министерского назначения требуется высшее образование.")
	case strings.Contains(lower, "civic_cabinet_requires_rep_55"):
		return pick("Senior cabinet appointment requires Reputation 55+.", "Для назначения на министерский пост требуется репутация 55+.")
	case strings.Contains(lower, "civic_no_active_campaign"):
		return pick("Declare candidacy or start an appointment review before running campaign actions.", "Сначала выдвиньте кандидатуру или подайте заявку на назначение.")
	case strings.Contains(lower, "civic_campaign_action_cooldown"):
		return pick("Campaign operations require a 3-month cooldown between actions.", "Между акциями кампании требуется перерыв 3 месяца.")
	case strings.Contains(lower, "civic_action_unavailable_in_track"):
		return pick("External fundraising is unavailable inside one-party cadre tracks.", "Внешний сбор средств недоступен в однопартийной кадровой системе.")
	case strings.Contains(lower, "civic_policy_requires_rung_2"):
		return pick("Unlocks at Municipal / Mayor rank (Rung 2+).", "Доступно со 2-го уровня (мэр и выше).")
	case strings.Contains(lower, "civic_policy_requires_rung_3"):
		return pick("Requires MP / Senator rank (Rung 3+).", "Требуется 3-й уровень (депутат / сенатор).")
	case strings.Contains(lower, "civic_policy_requires_rung_4"):
		return pick("Requires Cabinet / Executive rank (Rung 4).", "Требуется 4-й уровень (министр / глава).")
	case strings.Contains(lower, "civic_policy_cooldown"):
		return pick("Policy enactment has a 12-month cooldown.", "Перезарядка законов и указов — 12 мес.")
	case strings.Contains(lower, "civic_taskforce_requires_mayor_or_exec"):
		return pick("Restricted to Mayor (Rung 2) or Executive (Rung 4).", "Доступно только мэру (R2) или главе (R4).")
	case strings.Contains(lower, "civic_taskforce_requires_clean_officeholder"):
		return pick("Requires clean record (no syndicate or illicit funds).", "Только для чистых (без ОПГ и теневых денег).")
	case strings.Contains(lower, "civic_taskforce_cooldown"):
		return pick("Anti-Corruption Taskforce has a 24-month cooldown between mandates.", "Повторный запуск антикоррупционной программы возможен через 24 месяца.")
	case strings.Contains(lower, "civic_requires_office_or_campaign"):
		return pick("Must hold public office or run an active campaign first.", "Требуется занимать госдолжность или вести активную кампанию.")
	case strings.Contains(lower, "civic_illicit_requires_underworld_tie"):
		return pick("Illicit campaign financing requires an underworld syndicate, bribe, or 35+ Rep.", "Теневое финансирование доступно при связях с синдикатом, взятках или 35+ крим. авторитета.")
	case strings.Contains(lower, "civic_illicit_funds_cooldown"):
		return pick("Covert campaign fund transfers have a 12-month cooldown.", "Теневые переводы в фонд кампании возможны раз в 12 месяцев.")
	case strings.Contains(lower, "private practice requires an active local professional license"):
		return pick("Private practice requires an active local professional license for this sector.", "Частная практика требует действующую местную профессиональную лицензию по этому профилю.")
	case strings.Contains(lower, "incompatible with sector"):
		return pick("Selected business archetype cannot operate in that industry sector.", "Выбранный формат бизнеса не подходит для этого сектора.")
	case strings.Contains(lower, "private practice staffing is capped"):
		return pick("Private practice boutiques are capped at 2 total staff.", "Штат частной практики ограничен 2 сотрудниками.")
	case strings.Contains(lower, "franchise unit pricing is locked"):
		return pick("Franchise unit pricing is locked by franchisor brand standards.", "Цены франчайзинговой точки зафиксированы стандартами сети.")
	case strings.Contains(lower, "already active"):
		return pick("Franchise network is already active for this company.", "Для этой компании уже открыта франчайзинговая сеть.")
	case strings.Contains(lower, "cannot launch a franchise network"):
		return pick("Only commercial companies and agencies (not private practices or franchise units) can franchise.", "Франшизную сеть нельзя запустить на базе частной практики или дочерней точки франшизы.")
	case strings.Contains(lower, "franchise network requires headcount"):
		return pick("Franchisor expansion requires at least 30 staff.", "Для запуска франшизной сети требуется штат от 30 сотрудников.")
	case strings.Contains(lower, "franchise network requires productivity"):
		return pick("Franchisor expansion requires Productivity >= 1.50.", "Для запуска франшизной сети требуется продуктивность от 1.50.")
	case strings.Contains(lower, "no eligible active adult side hustle to incorporate"):
		return pick("Start an active adult side hustle before incorporating it into a business.", "Сначала начните взрослую подработку, чтобы оформить её как компанию.")
	case strings.Contains(lower, "incorporation requires 12+ months"):
		return pick("Incorporation unlocks after 12+ consecutive months in the same side hustle.", "Регистрация бизнеса на базе подработки открывается через 12+ месяцев работы.")
	case strings.Contains(lower, "rideshare driving requires an owned vehicle"):
		return pick("Rideshare driving requires owning an eligible vehicle (Store -> Mobility).", "Для работы в такси и извозе нужен личный автомобиль (Магазин -> Транспорт).")
	case strings.Contains(lower, "licensed advisory requires an active local professional license"):
		return pick("Licensed specialist advisory requires an active local license.", "Для платных консультаций специалиста требуется действующая местная лицензия.")
	case strings.Contains(lower, "cannot expand franchise while incarcerated"):
		return pick("Cannot launch a franchise network while incarcerated.", "Нельзя запускать франшизную сеть в заключении.")
	case strings.Contains(lower, "cannot incorporate side hustle while incarcerated"):
		return pick("Cannot incorporate a side hustle while incarcerated.", "Нельзя регистрировать бизнес в заключении.")
	case strings.Contains(lower, "cannot incorporate side hustle while retired"):
		return pick("Cannot incorporate a side hustle while retired.", "Нельзя регистрировать подработку как бизнес на пенсии.")
	case strings.Contains(lower, "civic_not_in_office"):
		return pick("You do not currently hold a civic office or active campaign.", "Вы сейчас не занимаете госдолжность и не ведёте кампанию.")
	case strings.Contains(lower, "ipo_lockup"):
		return pick("Founder shares are under the 6-month post-IPO lockup.", "Акции основателя находятся под 6-месячным локапом после IPO.")
	case strings.Contains(lower, "ipo_already_public"):
		return pick("This company is already listed on a public equity market.", "Эта компания уже торгуется на публичной бирже.")
	case strings.Contains(lower, "ipo_prereqs_unmet"):
		return pick("IPO unlocks at $50M+ equity value and 24+ consecutive months of positive EBITDA.", "IPO открывается при оценке компании от $50M и 24+ месяцах положительной EBITDA подряд.")
	case strings.Contains(lower, "funding_max_stage"):
		return pick("Venture financing rounds (Seed through Series B) are already completed for this company.", "Венчурные раунды (от посевного до раунда Б) для этой компании уже завершены.")
	case strings.Contains(lower, "funding_cooldown"):
		return pick("Venture funding rounds require a 12-month cooldown between closings.", "Между венчурными раундами финансирования требуется перерыв 12 месяцев.")
	case strings.Contains(lower, "funding_prereqs_unmet"):
		return pick("Next funding round requires healthy operations, revenue traction, and EBITDA momentum.", "Следующий раунд финансирования требует стабильной выручки и роста показателей EBITDA.")
	case strings.Contains(lower, "funding_founder_floor"):
		return pick("Further dilution would breach the minimum founder equity ownership floor.", "Дальнейшее размытие опустит долю основателя ниже допустимого порога.")
	case strings.Contains(lower, "max_cofounders"):
		return pick("Maximum limit of 2 active co-founders on the CapTable is reached.", "Достигнут предел в 2 активных сооснователя в структуре капитала.")
	case strings.Contains(lower, "no_eligible_cofounder"):
		return pick("Requires an adult contact (Colleague, Friend, Mentor, or Spouse) with relationship >= 45.", "Требуется взрослый контакт (коллега, друг, наставник или супруг) с доверием >= 45.")
	case strings.Contains(lower, "already_cofounder"):
		return pick("Selected contact already holds equity on this company's CapTable.", "Выбранный контакт уже владеет долей в структуре капитала этой компании.")
	case strings.Contains(lower, "cannot_acquire_own_employer"):
		return pick("Cannot execute a buyout on your own current employer or visa sponsor.", "Нельзя поглотить компанию, в которой вы сами трудоустроены или имеете визовое спонсорство.")
	case strings.Contains(lower, "no_eligible_target_firm"):
		return pick("No eligible operating firm in your city or sector is currently available to acquire.", "В этом городе или секторе сейчас нет подходящей компании для поглощения.")
	case strings.Contains(lower, "ma_incompatible_target"):
		return pick("Acquisition target must operate in the same city or industry sector.", "Целевая фирма должна работать в том же городе или секторе.")
	case strings.Contains(lower, "ma_target_too_young"):
		return pick("Target firm needs at least 3 months of operating history before acquisition.", "Целевая фирма должна проработать минимум 3 месяца перед сделкой поглощения.")
	case strings.Contains(lower, "ma_practice_blocked"):
		return pick("Boutique private practices cannot acquire operating corporate firms.", "Частная практика не может поглощать сторонние корпоративные компании.")
	case strings.Contains(lower, "lbo_covenant_exceeded"):
		return pick("Proposed leveraged buyout debt exceeds corporate leverage covenants.", "Кредитная нагрузка при выкупе с плечом превышает допустимый банковский ковенант.")
	case strings.Contains(lower, "need cash for m&a acquisition"):
		return pick("Not enough liquid cash on hand for the M&A acquisition equity check.", "Недостаточно наличных средств для внесения собственной доли по сделке поглощения.")
	case strings.Contains(lower, "sbloc_collateral_locked"):
		return pick("Cannot sell pledged securities that would raise your SBLOC portfolio LTV above the 50% limit; repay SBLOC first.", "Нельзя продать ценные бумаги под залогом: это поднимет долговую нагрузку свыше 50%; сначала погасите кредит под портфель.")
	case strings.Contains(lower, "sbloc_min_collateral_unmet"):
		return pick("Requires at least $10,000 in unlocked stocks, ETFs, commodities, or sovereign bonds to open an SBLOC.", "Требуется от $10 000 в незаблокированных акциях, облигациях или фондах для открытия кредита под портфель.")
	case strings.Contains(lower, "sbloc_ltv_50_exceeded"):
		return pick("Requested draw exceeds the 50% SBLOC loan-to-value collateral ceiling.", "Запрошенная сумма превышает лимит залога 50% по кредитной линии под портфель.")
	case strings.Contains(lower, "no active sbloc balance to repay"):
		return pick("No active portfolio-backed credit balance to repay.", "Нет активной задолженности по кредиту под портфель.")
	case strings.Contains(lower, "insufficient funds to repay sbloc"):
		return pick("Not enough liquid funds to repay the requested SBLOC amount.", "Недостаточно средств для погашения указанной суммы по кредиту под портфель.")
	case strings.Contains(lower, "philanthropy_arrears_or_bankruptcy"):
		return pick("Charitable endowments and child trusts are unavailable while bankrupt or carrying overdue debt arrears.", "Пожертвования, частные фонды и детские трасты недоступны при банкротстве или просроченных долгах.")
	case strings.Contains(lower, "foundation_min_corpus"):
		return pick("Endowing a new Private Family Foundation requires at least $100,000 initial corpus.", "Учреждение нового частного семейного фонда требует начального капитала от $100 000.")
	case strings.Contains(lower, "child_trust_cooldown"):
		return pick("Creating another child trust has a 12-month cooldown.", "Перезарядка создания детского траста — 12 месяцев.")
	case strings.Contains(lower, "child_trust_requires_living_child"):
		return pick("Requires a living child below the selected trust unlock age.", "Требуется живой ребёнок младше выбранного возраста раскрытия траста.")
	case strings.Contains(lower, "child_trust_age_reached"):
		return pick("Selected child has already reached or exceeded this trust unlock age.", "Выбранный ребёнок уже достиг указанного возраста раскрытия траста.")
	case strings.Contains(lower, "child_trust_max_per_child"):
		return pick("Limit of 2 active child trusts per child reached.", "Достигнут лимит в 2 активных детских траста на одного ребёнка.")
	case strings.Contains(lower, "child_trust_min_principal"):
		return pick("Child trust principal must equal at least 1 month of local median formal wage.", "Начальный капитал детского траста должен составлять не менее 1 медианной зарплаты.")
	case strings.Contains(lower, "angel_accredited_required"):
		return pick("Angel deals require accredited wealth ($250K+ Net Worth) or an Investor network contact.", "Ангельские сделки доступны при капитале от $250 000 или наличии контакта-инвестора.")
	case strings.Contains(lower, "lp_qualified_required"):
		return pick("Private VC/PE LP funds require Qualified Purchaser wealth ($1M+ Net Worth) or a VC network contact.", "Венчурные фонды и фонды выкупа доступны при капитале от $1 млн или связи с венчурным фондом.")
	case strings.Contains(lower, "angel_max_positions"):
		return pick("Maximum limit of 6 concurrent active angel deals reached.", "Достигнут предел в 6 одновременных ангельских сделок.")
	case strings.Contains(lower, "lp_max_positions"):
		return pick("Maximum limit of 4 concurrent active LP fund commitments reached.", "Достигнут предел в 4 одновременных обязательства в частных фондах.")
	case strings.Contains(lower, "private_markets_restricted"):
		return pick("Private market investments are unavailable while incarcerated or bankrupt.", "Частные инвестиции недоступны в заключении или в статусе банкрота.")
	case strings.Contains(lower, "insufficient funds for charitable gift"), strings.Contains(lower, "insufficient funds to endow foundation"), strings.Contains(lower, "insufficient funds for child trust"), strings.Contains(lower, "insufficient cash for angel ticket"), strings.Contains(lower, "insufficient cash for initial lp capital call"):
		return pick("Not enough liquid cash on hand for this wealth allocation.", "Недостаточно свободных средств для проведения этой операции.")
	case strings.Contains(lower, "insufficient funds for wedding ceremony"):
		return pick("Not enough liquid cash on hand for the selected wedding ceremony or honeymoon.", "Недостаточно средств для оплаты выбранного формата свадьбы или медового месяца.")
	case strings.Contains(lower, "insufficient funds for parent care arrangement"):
		return pick("Insufficient funds to pay for the selected elderly parent caregiving plan.", "Недостаточно средств для оплаты выбранного формата ухода за пожилыми родителями.")
	case strings.Contains(lower, "parent_care_requires_living_parent"):
		return pick("Elderly parent caregiving applies only while you have a living parent.", "Уход за родителями доступен только при наличии живых родителей.")
	case strings.Contains(lower, "no_living_sibling"):
		return pick("Sibling care split requires at least one living sibling.", "Разделение ухода с родственниками требует наличия хотя бы одного живого брата или сестры.")
	case strings.Contains(lower, "hobby_not_competitive"):
		return pick("Only sports, arts, and technical hobbies participate in cash competitions.", "В денежных соревнованиях участвуют только спортивные, творческие и технические хобби.")
	case strings.Contains(lower, "parent_care_already_set"):
		return pick("That parent caregiving arrangement is already active.", "Этот формат ухода за родителями уже выбран.")
	case strings.Contains(lower, "hobby_club_requires_active_hobby"):
		return pick("Join or keep at least one active hobby before attending club meetups.", "Сначала начните или возобновите хотя бы одно активное хобби.")
	case strings.Contains(lower, "insufficient cash for hobby club meetup"):
		return pick("Insufficient funds for hobby club dues.", "Недостаточно средств для клубного взноса.")
	case strings.Contains(lower, "train_pet_requires_pet"):
		return pick("Adopt a companion pet before scheduling training.", "Сначала заведите питомца, чтобы начать тренировки.")
	case strings.Contains(lower, "pet_therapy_species_ineligible"):
		return pick("Therapy animal certification is open only to dogs, cats, and horses.", "Сертификация животных-терапевтов доступна только для собак, кошек и лошадей.")
	case strings.Contains(lower, "pet_already_therapy_certified"):
		return pick("This companion pet already holds a therapy certification.", "Этот питомец уже имеет сертификат животного-терапевта.")
	case strings.Contains(lower, "pet_therapy_requires_skill_50"):
		return pick("Complete obedience training to reach Training skill 50 before therapy evaluation.", "Доведите навык дрессировки до 50 перед экзаменом на животного-терапевта.")
	case strings.Contains(lower, "pet_show_requires_skill_40"):
		return pick("Reach Training skill 40 before entering regional pet shows.", "Доведите навык дрессировки до 40 перед участием в выставке питомцев.")
	case strings.Contains(lower, "insufficient cash for pet training"):
		return pick("Insufficient funds to pay for pet training or show entry.", "Недостаточно средств для оплаты дрессировки или участия в выставке.")
	case strings.Contains(lower, "item_is_protected_heirloom"):
		return pick("Unmark this item as a Family Heirloom before selling or scrapping it.", "Снимите статус семейной реликвии перед продажей этой вещи.")
	case strings.Contains(lower, "item_not_heirloom_eligible"):
		return pick("Only owned durable store items can be designated as family heirlooms.", "Семейной реликвией можно назначить только купленные долговечные вещи из магазина.")
	case strings.Contains(lower, "bucket_list_age_locked"):
		return pick("Lifetime Bucket-List customization unlocks at age 12.", "Настройка списка главных целей жизни открывается с 12 лет.")
	case strings.Contains(lower, "bucket goal already completed"):
		return pick("This Bucket-List aspiration has already been completed.", "Эта цель из списка желаний уже достигнута.")
	case strings.Contains(lower, "bucket_list_full"):
		return pick("Your active Bucket List already holds the maximum of 5 aspirations.", "В активном списке желаний уже выбрано максимум 5 целей.")
	case strings.Contains(lower, "bucket_list_min_three"):
		return pick("Keep at least 3 active Bucket-List goals (add a 4th goal before removing one).", "Сохраняйте минимум 3 активные цели (добавьте 4-ю, чтобы заменить текущую).")
	case strings.Contains(lower, "civil_age_locked"):
		return pick("Civil litigation filings open from age 18.", "Подача гражданских исков в суд открывается с 18 лет.")
	case strings.Contains(lower, "civil_incarcerated"):
		return pick("Cannot initiate new civil filings while incarcerated.", "Нельзя подавать новые гражданские иски во время заключения.")
	case strings.Contains(lower, "civil_docket_full"):
		return pick("Maximum limit of 2 active civil lawsuits reached.", "Достигнут лимит в 2 активных гражданских иска в производстве.")
	case strings.Contains(lower, "civil_cooldown"):
		return pick("Civil court filing cooldown is still active for this claim type.", "Повторная подача гражданского иска этого типа временно на перезарядке.")
	case strings.Contains(lower, "civil_prereq_wrongful_term"):
		return pick("Requires an involuntary layoff within the past 6 months.", "Для иска о незаконном увольнении требуется вынужденное увольнение за последние 6 месяцев.")
	case strings.Contains(lower, "civil_prereq_landlord_tenant"):
		return pick("Requires an active residential lease contract.", "Для спора с арендодателем требуется действующий договор аренды жилья.")
	case strings.Contains(lower, "civil_prereq_ip_patent"):
		return pick("Requires a granted patent, publication, or owned business.", "Для патентного и авторского иска требуется патент, публикация или собственный бизнес.")
	case strings.Contains(lower, "civil_prereq_defamation_nda"):
		return pick("Requires Reputation 45+, Rung 4+ executive role, public firm, or civic office.", "Для иска о защите чести и соглашения о неразглашении требуется репутация 45+, позиция 4+ уровня, публичная компания или госдолжность.")
	case strings.Contains(lower, "insufficient cash to file civil lawsuit"):
		return pick("Insufficient funds for civil filing or counsel fees.", "Недостаточно средств для оплаты пошлины или услуг гражданского адвоката.")
	case strings.Contains(lower, "insufficient cash to settle civil lawsuit"):
		return pick("Insufficient funds to pay the pretrial civil settlement.", "Недостаточно средств для оплаты досудебного мирового соглашения.")
	case strings.Contains(lower, "no active civil case matching selection"):
		return pick("No active civil lawsuit matches that selection.", "Не найден подходящий активный гражданский иск.")
	case strings.Contains(lower, "psych_med_age_locked"):
		return pick("Psychiatric medication protocols open from age 16.", "Медикаментозная терапия психического здоровья доступна с 16 лет.")
	case strings.Contains(lower, "psych_med_incarcerated"):
		return pick("Psychiatric outpatient prescription management is unavailable while incarcerated.", "Управление амбулаторными назначениями недоступно в заключении.")
	case strings.Contains(lower, "psych_med_requires_condition"):
		return pick("Requires an active mental health condition (Burnout, Depression, Anxiety, or PTSD).", "Требуется активное состояние (выгорание, депрессия, тревожность или ПТСР).")
	case strings.Contains(lower, "insufficient cash to start psychiatric medication"):
		return pick("Insufficient funds for the monthly psychiatric prescription cost.", "Недостаточно средств для оплаты ежемесячного курса препаратов.")
	default:
		if ru {
			return "Действие сейчас недоступно: " + msg
		}
		return msg
	}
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
