package sim

import (
	"fmt"
	"strings"

	"worldline/internal/kernel"
)

// FormatCommandError converts a simulation command validation error into a clean,
// human-readable bilingual (EN/RU) explanation with zero raw Go prefixes or internal IDs.
func (e *Engine) FormatCommandError(lang string, err error) string {
	if err == nil {
		return ""
	}
	return e.FormatCommandErrorText(lang, err.Error())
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
	case strings.Contains(lower, "not currently employed"):
		return pick("You are not currently employed.", "Вы сейчас не трудоустроены.")
	case strings.Contains(lower, "pending layoff notice"):
		return pick("Resolve your pending layoff notice first.", "Сначала обработайте уведомление о сокращении.")
	case strings.Contains(lower, "primary residence must be in current residence city"):
		return pick("Primary residence must be located in your current city.", "Основное жильё должно находиться в вашем текущем городе.")
	case strings.Contains(lower, "available from age 18") || strings.Contains(lower, "requires age 18+") || strings.Contains(lower, "require age 18+"):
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
	case strings.Contains(lower, "45% dti"):
		return pick("Monthly debt service would exceed 45% of your income.", "Ежемесячные платежи по долгам превысят 45% дохода.")
	case strings.Contains(lower, "minimum 20% down payment"):
		return pick("A minimum 20% down payment is required.", "Требуется первоначальный взнос не менее 20%.")
	case strings.Contains(lower, "corporate debt covenant exceeded"):
		return pick("Business credit limit reached for current revenue.", "Достигнут лимит кредитной линии для текущей выручки бизнеса.")
	case strings.Contains(lower, "property occupancy locked"):
		return pick("Property rental status is temporarily locked.", "Статус аренды недвижимости временно заблокирован.")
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
	default:
		if ru {
			return "Действие сейчас недоступно: " + msg
		}
		return msg
	}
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
