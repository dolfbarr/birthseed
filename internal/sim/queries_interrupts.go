package sim

import (
	"fmt"
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (e *Engine) FormatInterruptChoiceEffects(lang, storyletID, choiceID string) string {
	ru := lang == "ru"
	if storyletID == "tax_enforcement_hearing" {
		switch choiceID {
		case "settle_fine":
			if ru {
				return "Оплата штрафа (12% офшора + 1.5% кэша / мин. $15,000) · Снятие обвинений"
			}
			return "Pay compliance fine (12% offshore + 1.5% liquid / min $15,000) · Clear indictment"
		case "contest_trial":
			if ru {
				return "Судебное разбирательство · Победа снимает обвинения, поражение — 12 мес. заключения"
			}
			return "Court trial · Acquittal clears charges, loss brings 12-month custody"
		case "deferred_plan":
			if ru {
				return "Отсрочка блокировки активов · Под проверкой · Риск комплаенса +15 · Стресс +6 · Репутация -4"
			}
			return "Stall asset freeze · Under Audit · Compliance Risk +15 · Stress +6 · Reputation -4"
		}
	}
	if storyletID == "autopilot_guardrail" {
		if ru {
			return "Поставить на паузу для проверки здоровья, стресса и финансов"
		}
		return "Pause simulation to review your health, stress, and finances"
	}
	if summary := e.formatDynamicCareerInterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if isSecretsStoryletID(storyletID) {
		var intr kernel.PendingInterrupt
		if len(e.State.PendingInterrupts) > 0 && e.State.PendingInterrupts[0].StoryletID == storyletID {
			intr = e.State.PendingInterrupts[0]
		} else {
			intr.StoryletID = storyletID
		}
		if summary := e.formatSecretsInterruptEffects(lang, intr, choiceID); summary != "" {
			return summary
		}
	}
	if summary := e.formatHealthInterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if summary := e.formatHabitInterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if summary := e.formatReproductionInterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if summary := e.formatEstateInterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if summary := e.formatConscriptionInterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if summary := e.formatDisasterInterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if summary := e.formatV0211InterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if summary := e.formatCivilInterruptEffects(lang, storyletID, choiceID); summary != "" {
		return summary
	}
	if e.Bundle == nil {
		return ""
	}
	st, ok := e.Bundle.Storylets[storyletID]
	if !ok {
		return ""
	}
	var ch *modern.StoryletChoiceDef
	for i := range st.Choices {
		if st.Choices[i].ID == choiceID {
			ch = &st.Choices[i]
			break
		}
	}
	if ch == nil {
		return ""
	}
	usCPI := modern.USCPIIndex(e.State, e.Components)
	var usRedenom float64
	if e.State != nil {
		usRedenom = e.State.RedenomFactor[kernel.ReserveCurrency]
	}
	var parts []string
	var actorPC modern.PersonComponent
	hasActorPC := false
	if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
		actorPC, hasActorPC, _ = kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	}
	if ch.CostUSD > 0 {
		costBase := ch.CostUSD
		if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
			if disc := e.medicalStoryletDiscount(e.State, actor, st); disc > 0 {
				costBase = applyPercentDiscountAmount(costBase, disc)
			}
		}
		if hasActorPC {
			costBase = e.scaleStoryletUSDByPPP(e.State, actorPC, st, ch, costBase)
		}
		dispUSD := modern.ScaleLocalReal2026(costBase, usCPI, usRedenom)
		costTxt := e.FormatDisplayMoney(dispUSD, kernel.ReserveCurrency)
		if ru {
			parts = append(parts, "Стоимость "+costTxt)
		} else {
			parts = append(parts, "Cost "+costTxt)
		}
	}
	if ch.CashDeltaUSD > 0 {
		gainBase := ch.CashDeltaUSD
		if hasActorPC {
			gainBase = e.scaleStoryletUSDByPPP(e.State, actorPC, st, ch, gainBase)
		}
		dispUSD := modern.ScaleLocalReal2026(gainBase, usCPI, usRedenom)
		cashTxt := e.FormatDisplayMoney(dispUSD, kernel.ReserveCurrency)
		if ru {
			parts = append(parts, "Доход +"+cashTxt)
		} else {
			parts = append(parts, "Cash +"+cashTxt)
		}
	}
	addDelta := func(val float64, enName, ruName string) {
		if val == 0 {
			return
		}
		name := enName
		if ru {
			name = ruName
		}
		parts = append(parts, fmt.Sprintf("%s %+.0f", name, val))
	}
	stressDelta := ch.StressDelta
	if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
		if pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); hasPC {
			stressDelta = modern.EffectiveChoiceStressDelta(ch.StressDelta, pc.Traits, ch.TraitAffinity, ch.TraitConflict)
		}
	}
	addDelta(ch.HealthDelta, "Health", "Здоровье")
	addDelta(stressDelta, "Stress", "Стресс")
	addDelta(ch.EducationDelta, "Education", "Образование")
	addDelta(ch.ReputationDelta, "Reputation", "Репутация")
	addDelta(ch.CreditDelta, "Credit", "Кредит")
	if ch.FocusMode == string(kernel.FocusRecover) {
		if ru {
			parts = append(parts, "Фокус: Отдых")
		} else {
			parts = append(parts, "Focus: Rest")
		}
	}
	addDelta(ch.RelStrengthDelta, "Bonds", "Отношения")
	addDelta(ch.PropertyConditionDelta, "Property Cond", "Сост. жилья")
	if ch.BusinessProdDelta != 0 {
		name := "Productivity"
		if ru {
			name = "Продуктивность"
		}
		parts = append(parts, fmt.Sprintf("%s %+.0f%%", name, ch.BusinessProdDelta*100))
	}
	if ch.EmitReliefShock != "" {
		if ru {
			parts = append(parts, "Длительное восстановление")
		} else {
			parts = append(parts, "Recovery Afterglow")
		}
	}
	if len(parts) == 0 {
		if ru {
			return "Без изменений параметров"
		}
		return "No stat changes"
	}
	return strings.Join(parts, " · ")
}

// QueryMarkets projects paginated equities, sovereign bonds, and active debts.
func (e *Engine) buildOpportunityChoices(lang string, o kernel.Opportunity) []OpportunityChoiceRow {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	costFull := e.FormatDisplayMoney(o.Price, o.Resource)
	costHalf := e.FormatDisplayMoney(o.Price/2, o.Resource)
	if o.Price <= 0 {
		costFull = pick("Free", "Бесплатно")
		costHalf = pick("Free", "Бесплатно")
	}
	canAffordCost := func(cost kernel.Amount) bool {
		if cost <= 0 || e.State == nil || e.State.ActiveActorID == 0 {
			return true
		}
		prefCcy := o.Resource
		if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
			if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
				if cEnt := e.State.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
					if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); hasCC && cc.Currency != "" {
						prefCcy = cc.Currency
					}
				}
			}
		}
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, prefCcy, o.Resource, cost)
	}
	affordFull := canAffordCost(o.Price)
	affordHalf := canAffordCost(o.Price / 2)
	setAfford := func(rows []OpportunityChoiceRow) []OpportunityChoiceRow {
		for i := range rows {
			switch rows[i].ID {
			case "full":
				rows[i].Affordable = affordFull
			case "light":
				rows[i].Affordable = affordHalf
			default:
				rows[i].Affordable = true
			}
		}
		return rows
	}
	actorAge := 18
	alreadyPrimary := false
	if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
		if pcAct, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); hasPC {
			actorAge = pcAct.AgeYears
			alreadyPrimary = e.actorOwnsPrimaryHome(actor.ID, pcAct.ResidenceCityID)
		}
	}
	var choices []OpportunityChoiceRow
	switch o.Kind {
	case "job_offer":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Accept Full-Time Offer", "Принять предложение"), Summary: pick("Start working immediately at competitive local pay", "Начать работу сразу на полной ставке")},
			{ID: "light", Label: pick("Take Advisory / Part-Time", "Взять частичную занятость"), Summary: pick("Lighter workload, lower stress, +Reputation", "Меньше нагрузка и стресс, +Репутация")},
			{ID: "pass", Label: pick("Decline", "Отказаться"), Summary: pick("Skip this offer", "Пропустить предложение")},
		}
	case "skill_grant":
		fullEdu, lightEdu := "+5", "+2.5"
		if actorAge < 18 {
			fullEdu, lightEdu = "+3", "+1.5"
		}
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Enroll Full Program ("+costFull+")", "Пройти полный курс ("+costFull+")"), Summary: pick(fullEdu+" Education (aptitude-scaled)", fullEdu+" к образованию")},
			{ID: "light", Label: pick("Audit Self-Paced ("+costHalf+")", "Сокращённый формат ("+costHalf+")"), Summary: pick(lightEdu+" Education, half cost", lightEdu+" к образованию, полцены")},
			{ID: "pass", Label: pick("Skip For Now", "Отложить"), Summary: pick("Save cash for later", "Сохранить деньги")},
		}
	case "cultural_exchange":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Join Full Immersion ("+costFull+")", "Поехать по полной программе ("+costFull+")"), Summary: pick("+5 Education, +6 Reputation, -6 Stress", "+5 к образованию, +6 к репутации, -6 стресса")},
			{ID: "light", Label: pick("Attend Local Workshop ("+costHalf+")", "Посетить локальную встречу ("+costHalf+")"), Summary: pick("+3 Reputation, -3 Stress, half cost", "+3 к репутации, -3 стресса, полцены")},
			{ID: "pass", Label: pick("Stay Home", "Остаться дома"), Summary: pick("Skip this trip", "Пропустить поездку")},
		}
	case "community_project":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Lead the Initiative (Free)", "Возглавить проект (Бесплатно)"), Summary: pick("+8 Reputation, +2 Education, +6 Stress", "+8 к репутации, +2 к образованию, +6 стресса")},
			{ID: "light", Label: pick("Volunteer One Weekend (Free)", "Помочь на выходных (Бесплатно)"), Summary: pick("+4 Reputation, +1 Stress", "+4 к репутации, +1 стресса")},
			{ID: "pass", Label: pick("Pass", "Пропустить"), Summary: pick("Decline without penalty", "Отказаться без последствий")},
		}
	case "school_club":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Lead the Club (Free)", "Возглавить кружок (Бесплатно)"), Summary: pick("+4 Education, +3 Reputation, +3 Stress", "+4 к образованию, +3 к репутации, +3 стресса")},
			{ID: "light", Label: pick("Join Weekly Sessions (Free)", "Посещать занятия (Бесплатно)"), Summary: pick("+2 Education, +2 Reputation, +1 Stress", "+2 к образованию, +2 к репутации, +1 стресса")},
			{ID: "pass", Label: pick("Skip", "Пропустить"), Summary: pick("Keep afternoons free", "Освободить время после уроков")},
		}
	case "uni_scholarship":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Accept Scholarship Seat ("+costFull+")", "Принять стипендию ("+costFull+")"), Summary: pick("+6 Education, +3 Reputation & 100% tuition voucher", "+6 к образованию, +3 к репутации и грант на вуз")},
			{ID: "light", Label: pick("Attend Open Seminar ("+costHalf+")", "Посетить открытый семинар ("+costHalf+")"), Summary: pick("+4 Education, half cost, no full-time commitment", "+4 к образованию, полцены, без полной нагрузки")},
			{ID: "pass", Label: pick("Decline For Now", "Отказаться"), Summary: pick("Decline this scholarship seat", "Отказаться от гранта")},
		}
	case "lab_exchange":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Join Visiting Lab ("+costFull+")", "Поехать в лабораторию ("+costFull+")"), Summary: pick("+10 Education, +8 Reputation, -2 Stress", "+10 к образованию, +8 к репутации, -2 стресса")},
			{ID: "light", Label: pick("Remote Research Colloquium ("+costHalf+")", "Онлайн-коллоквиум ("+costHalf+")"), Summary: pick("+4 Education, +4 Reputation, half cost", "+4 к образованию, +4 к репутации, полцены")},
			{ID: "pass", Label: pick("Skip Exchange", "Пропустить"), Summary: pick("Stay local for now", "Остаться дома")},
		}
	case "headhunter_pitch":
		stretchSum := pick("Competitive stretch salary with transparent interview odds", "Конкурентная зарплата (зависит от шансов интервью)")
		if cdef, hasDef := e.Bundle.Careers[o.CareerDefID]; hasDef && cdef.WageMult > 0 {
			effMult := math.Max(cdef.WageMult, 1.25)
			stretchSum = pick(fmt.Sprintf("~%.2fx local median wage (transparent interview odds)", effMult), fmt.Sprintf("Около %.2fx медианы города (шансы интервью)", effMult))
		}
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Interview for Stretch Role", "Пройти интервью на сильную роль"), Summary: stretchSum},
			{ID: "light", Label: pick("Take Advisory Consult", "Взять платную консультацию"), Summary: pick("Guaranteed advisory fee +4 Reputation", "Гарантированный гонорар и +4 к репутации")},
			{ID: "pass", Label: pick("Decline Pitch", "Отказаться"), Summary: pick("Pass on recruiter outreach", "Отклонить предложение рекрутера")},
		}
	case "research_fellowship":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Compete for Full Fellowship", "Податься на полную стипендию"), Summary: pick("+10 Education, +6 Reputation & research stipend (odds roll)", "+10 к образованию, +6 к репутации и грант (конкурс)")},
			{ID: "light", Label: pick("Deliver Guest Lecture", "Провести гостевую лекцию"), Summary: pick("Guaranteed +4 Education, +3 Reputation", "Гарантированно +4 к образованию и +3 к репутации")},
			{ID: "pass", Label: pick("Pass", "Пропустить"), Summary: pick("Skip this fellowship round", "Пропустить набор")},
		}
	case "cofounder_pitch":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Co-Found Venture ("+costFull+")", "Войти сооснователем ("+costFull+")"), Summary: pick("Persistent 60/40 CapTable venture + matched seed, 48m vest", "Постоянный бизнес (60/40 в капитале + доля партнёра, вестинг 48м)")},
			{ID: "light", Label: pick("Join as Advisor ("+costHalf+")", "Войти советником ("+costHalf+")"), Summary: pick("Half cost, guaranteed +4 Education & +4 Reputation", "Полцены, гарантированно +4 к образованию и +4 к репутации")},
			{ID: "pass", Label: pick("Walk Away", "Отказаться"), Summary: pick("Preserve cash", "Сохранить капитал")},
		}
	case "franchise_buyout":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Acquire Franchise ("+costFull+")", "Выкупить франшизу ("+costFull+")"), Summary: pick("Own a seeded, manager-run Consumer business", "Готовый бизнес с капиталом и наёмным директором")},
			{ID: "light", Label: pick("Silent Partner Share ("+costHalf+")", "Доля пассивного партнёра ("+costHalf+")"), Summary: pick("Half capital · dividend roll (1.2x/0.7x) +4 Rep +3 Edu", "Полцены · дивиденды (1.2x/0.7x) по шансам, +4 реп., +3 обр.")},
			{ID: "pass", Label: pick("Pass Deal", "Отказаться"), Summary: pick("Keep funds liquid", "Сохранить ликвидность")},
		}
	case "expat_posting":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Accept Expat Posting", "Принять зарубежное назначение"), Summary: pick("Relocate abroad, +10 Rep, +5 Edu & 1.2x + 24m expat stipend", "Переезд за рубеж, +10 реп., +5 обр., бонус 1.2x и 24м стипендия")},
			{ID: "light", Label: pick("Lead Remote Taskforce", "Возглавить удалённую группу"), Summary: pick("+5 Reputation & 0.4x bonus, stay home", "+5 к репутации и бонус 0.4x без переезда")},
			{ID: "pass", Label: pick("Decline Posting", "Отказаться"), Summary: pick("Stay in current role", "Остаться на текущем месте")},
		}
	case "business_trip":
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Go on Branch Business Trip", "Поехать в командировку"), Summary: pick("+4 Reputation, +3 Performance, 0.2x per-diem (no relocation)", "+4 к репутации, +3 эфф., суточные 0.2x (без переезда)")},
			{ID: "light", Label: pick("Join Remotely", "Подключиться онлайн"), Summary: pick("+2 Reputation, no travel", "+2 к репутации без поездки")},
			{ID: "pass", Label: pick("Decline Trip", "Отказаться"), Summary: pick("Stay in regular workflow", "Остаться на основном месте")},
		}
	case "discount_property":
		fullLbl := pick("Buy Residence ("+costFull+")", "Купить жильё ("+costFull+")")
		fullSum := pick("Own primary home — cuts monthly housing costs by 75%", "Своё жильё — снижает расходы на проживание на 75%")
		if alreadyPrimary {
			fullLbl = pick("Buy Investment Unit ("+costFull+")", "Купить доходный объект ("+costFull+")")
			fullSum = pick("Agency-managed investment property (keeps current primary home)", "Инвест-недвижимость под управлением агентства")
		}
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: fullLbl, Summary: fullSum},
			{ID: "light", Label: pick("Co-Invest Minority Share ("+costHalf+")", "Войти в долю ("+costHalf+")"), Summary: pick("Half cost, +4 Reputation & investment experience", "Полцены, +4 к репутации и опыт инвестиций")},
			{ID: "pass", Label: pick("Walk Away", "Отказаться"), Summary: pick("Keep cash liquid", "Сохранить свободные деньги")},
		}
	default: // micro_venture
		choices = []OpportunityChoiceRow{
			{ID: "full", Label: pick("Launch Full Side Project ("+costFull+")", "Запустить проект полностью ("+costFull+")"), Summary: pick("Higher upside payout + Reputation (with execution odds)", "Высокий доход + Репутация (зависит от навыков)")},
			{ID: "light", Label: pick("Run Small Pilot ("+costHalf+")", "Запустить малый пилот ("+costHalf+")"), Summary: pick("Half cost, +2 Stress, guaranteed +3 Education", "Полцены, +2 стресса, +3 к образованию")},
			{ID: "pass", Label: pick("Pass", "Отказаться"), Summary: pick("Keep cash for now", "Сохранить свободные средства")},
		}
	}
	return setAfford(choices)
}

// IsInterruptChoiceBlocked reports whether an interrupt storylet option is blocked by the
// active character's congenital condition.
func (e *Engine) IsInterruptChoiceBlocked(storyletID, choiceID string) bool {
	if e == nil || e.State == nil {
		return false
	}
	if e.isHabitInterruptChoiceBlocked(storyletID, choiceID) {
		return true
	}
	if e.isConscriptionInterruptChoiceBlocked(storyletID, choiceID) {
		return true
	}
	if isSecretsStoryletID(storyletID) && len(e.State.PendingInterrupts) > 0 && e.State.PendingInterrupts[0].StoryletID == storyletID {
		if e.isSecretsInterruptChoiceBlocked(e.State.PendingInterrupts[0], choiceID) {
			return true
		}
	}
	if e.Bundle == nil {
		return false
	}
	st, ok := e.Bundle.Storylets[storyletID]
	if !ok {
		return false
	}
	actor := e.State.Entities.Get(e.State.ActiveActorID)
	if actor == nil || !actor.Alive {
		return false
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return false
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	for _, ch := range st.Choices {
		if ch.ID == choiceID {
			return ch.IsBlockedByMobilityOrCongenital(pc.CongenitalTraits, &hc)
		}
	}
	return false
}

func (e *Engine) formatDisasterInterruptEffects(lang, storyletID, choiceID string) string {
	if storyletID != modern.StoryletDisasterStrike && storyletID != modern.StoryletDisasterTsunamiEvac {
		return ""
	}
	ru := lang == "ru"
	switch choiceID {
	case "evacuate":
		if cost, ccy, _ := e.disasterInterruptCostLocal(e.State, storyletID, choiceID); cost > 0 {
			costTxt := e.FormatDisplayMoney(cost, ccy)
			if ru {
				return "Стоимость " + costTxt + " · Здоровье +2 · Стресс -4"
			}
			return "Cost " + costTxt + " · Health +2 · Stress -4"
		}
		if ru {
			return "Здоровье +2 · Стресс -4"
		}
		return "Health +2 · Stress -4"
	case "shelter_rebuild":
		if ru {
			return "Бесплатно · Стресс -2 · Сост. жилья +3"
		}
		return "Free · Stress -2 · Property Cond +3"
	case "mutual_aid":
		if ru {
			return "Бесплатно · Репутация +3 · Отношения +2 · Восстановление"
		}
		return "Free · Reputation +3 · Bonds +2 · Recovery Afterglow"
	}
	return ""
}

// CanAffordInterruptChoice reports whether the active actor has sufficient cash (including AutoFX)
// to pay any upfront CPI-scaled cash cost (CostUSD or negative CashDeltaUSD) required by the choice.
func (e *Engine) CanAffordInterruptChoice(storyletID, choiceID string) bool {
	if e == nil || e.Bundle == nil || e.State == nil {
		return true
	}
	if costLocal, ccy, poolID := e.healthInterruptCostLocal(e.State, e.State.Entities.Get(e.State.ActiveActorID), storyletID, choiceID); costLocal > 0 && poolID != 0 {
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
	}
	if costLocal, ccy, poolID := e.habitInterruptCostLocal(e.State, e.State.Entities.Get(e.State.ActiveActorID), storyletID, choiceID); costLocal > 0 && poolID != 0 {
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
	}
	if costLocal, ccy, poolID := e.romanceInterruptCostLocal(e.State, storyletID, choiceID); costLocal > 0 && poolID != 0 {
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
	}
	if costLocal, ccy, poolID := e.reproductionInterruptCostLocal(e.State, storyletID, choiceID); costLocal > 0 && poolID != 0 {
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
	}
	if costLocal, ccy, poolID := e.conscriptionInterruptCostLocal(e.State, storyletID, choiceID); costLocal > 0 && poolID != 0 {
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
	}
	if costLocal, ccy, poolID := e.crimeInterruptCostLocal(e.State, e.State.Entities.Get(e.State.ActiveActorID), storyletID, choiceID); costLocal > 0 && poolID != 0 {
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
	}
	if costLocal, ccy, poolID := e.disasterInterruptCostLocal(e.State, storyletID, choiceID); costLocal > 0 && poolID != 0 {
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
	}
	if costLocal, ccy, poolID := e.v0211InterruptCostLocal(e.State, storyletID, choiceID); costLocal > 0 && poolID != 0 {
		return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
	}
	if len(e.State.PendingInterrupts) > 0 && e.State.PendingInterrupts[0].StoryletID == storyletID {
		if isSecretsStoryletID(storyletID) {
			if costLocal, ccy := e.secretsInterruptCostLocal(e.State.PendingInterrupts[0], choiceID); costLocal > 0 {
				if ccy == "" {
					ccy = kernel.ReserveCurrency
				}
				return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
			}
			return true
		}
		if costLocal, ccy, poolID := e.civilInterruptCostLocal(e.State, e.State.PendingInterrupts[0], choiceID); costLocal > 0 && poolID != 0 {
			return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
		}
		if costLocal, ccy, poolID := e.businessInterruptCostLocal(e.State, e.State.PendingInterrupts[0], choiceID); costLocal > 0 && poolID != 0 {
			return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
		}
		if costLocal, ccy, poolID := e.realEstateInterruptCostLocal(e.State, e.State.PendingInterrupts[0], choiceID); costLocal > 0 && poolID != 0 {
			return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
		}
		if costLocal, ccy, poolID := e.npcBidirectionalInterruptCostLocal(e.State, e.State.PendingInterrupts[0], choiceID); costLocal > 0 && poolID != 0 {
			return canAffordWithAutoFX(e.State, e.State.ActiveActorID, ccy, ccy, costLocal)
		}
	}
	st, ok := e.Bundle.Storylets[storyletID]
	if !ok {
		return true
	}
	var chosen *modern.StoryletChoiceDef
	for i := range st.Choices {
		if st.Choices[i].ID == choiceID {
			chosen = &st.Choices[i]
			break
		}
	}
	if chosen == nil {
		return true
	}
	if env, hasCmd, shouldRun := e.desireChoiceCommand(e.State, chosen); hasCmd {
		if !shouldRun {
			return true
		}
		h, ok := e.handlers[env.Type]
		if !ok || h == nil {
			return false
		}
		_, err := h.Plan(e.State, env.Payload)
		return err == nil
	}
	upfrontUSD := chosen.CostUSD
	if chosen.CashDeltaUSD < 0 && -chosen.CashDeltaUSD > upfrontUSD {
		upfrontUSD = -chosen.CashDeltaUSD
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return upfrontUSD <= 0 && chosen.CashDeltaWageMult >= 0
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return upfrontUSD <= 0 && chosen.CashDeltaWageMult >= 0
	}
	countryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if countryEnt == nil {
		return upfrontUSD <= 0 && chosen.CashDeltaWageMult >= 0
	}
	cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, e.Components, modern.CompCountry)
	if !hasCC || cc.HouseholdPoolID == 0 {
		return true
	}
	var totalLocal kernel.Amount
	if upfrontUSD > 0 {
		fx := ws.Ledger.FXRates[cc.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		if disc := e.medicalStoryletDiscount(ws, actor, st); disc > 0 {
			upfrontUSD = applyPercentDiscountAmount(upfrontUSD, disc)
		}
		upfrontUSD = e.scaleStoryletUSDByPPP(ws, pc, st, chosen, upfrontUSD)
		totalLocal += modern.ScaleUSDReal2026ToLocal(upfrontUSD, modern.USCPIIndex(ws, e.Components), fx)
	}
	if chosen.CashDeltaWageMult < 0 {
		if wageAmt, _, _, isGain := e.storyletWageDeltaLocal(ws, actor, pc, st, chosen); !isGain && wageAmt > 0 {
			totalLocal += wageAmt
		}
	}
	if totalLocal <= 0 {
		return true
	}
	return canAffordWithAutoFX(ws, actor.ID, cc.Currency, cc.Currency, totalLocal)
}
