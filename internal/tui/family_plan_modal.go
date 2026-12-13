package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

const familyPlanModalRowCount = 7

var familyPlanPrepCycle = []struct {
	id, en, ru string
}{
	{modern.PrenatalPrepStandard, "Standard Care", "Стандартный уход"},
	{modern.PrenatalPrepComprehensive, "Comprehensive NIPT Care", "Расширенный НИПТ-уход"},
}

var familyPlanIVFCycle = []struct {
	donorEgg, donorSperm bool
	en, ru               string
}{
	{false, false, "Own Gametes", "Свои гаметы"},
	{true, false, "Donor Egg", "Донор. яйцеклетка"},
	{false, true, "Donor Sperm", "Донор. сперма"},
}

var familyPlanSurrCycle = []struct {
	crossBorder bool
	en, ru      string
}{
	{false, "Domestic Agency", "В стране"},
	{true, "Cross-Border Agency", "Трансграничная"},
}

var familyPlanAdoptCycle = []struct {
	bracket string
	intl    bool
	en, ru  string
}{
	{modern.AdoptBracketInfant, false, "Infant Domestic (14-22m)", "Младенец дома (14-22м)"},
	{modern.AdoptBracketYoung, false, "Young 3-7y Domestic (8-14m)", "3-7 л. дома (8-14м)"},
	{modern.AdoptBracketOlder, false, "Older 8-13y Domestic (4-8m)", "8-13 л. дома (4-8м)"},
	{modern.AdoptBracketInfant, true, "Infant International (18-24m)", "Младенец за рубежом (18-24м)"},
}

// OpenFamilyPlanModal opens the v0.13.2 Family Planning & Reproduction modal.
func (m *Model) OpenFamilyPlanModal() {
	m.pauseForModal()
	m.ShowFamilyPlanModal = true
	m.FamilyPlanNotice = ""
	m.FamilyPlanModalCursor = clampInt(m.FamilyPlanModalCursor, 0, familyPlanModalRowCount-1)
	m.FamilyPlanPrepIdx = clampInt(m.FamilyPlanPrepIdx, 0, len(familyPlanPrepCycle)-1)
	m.FamilyPlanIVFIdx = clampInt(m.FamilyPlanIVFIdx, 0, len(familyPlanIVFCycle)-1)
	m.FamilyPlanSurrIdx = clampInt(m.FamilyPlanSurrIdx, 0, len(familyPlanSurrCycle)-1)
	m.FamilyPlanAdoptIdx = clampInt(m.FamilyPlanAdoptIdx, 0, len(familyPlanAdoptCycle)-1)
}

func (m *Model) familyPlanActionCommand(ov sim.FamilyPlanOverviewDTO, row int) (kernel.CommandEnvelope, bool) {
	switch row {
	case 0:
		raw, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: "toggle_ttc", PartnerID: ov.PartnerID})
		return kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: raw}, true
	case 1:
		opt := familyPlanPrepCycle[clampInt(m.FamilyPlanPrepIdx, 0, len(familyPlanPrepCycle)-1)]
		raw, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: "set_prenatal_prep", PrepTier: opt.id})
		return kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: raw}, true
	case 2:
		raw, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: "preserve_fertility"})
		return kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: raw}, true
	case 3:
		opt := familyPlanIVFCycle[clampInt(m.FamilyPlanIVFIdx, 0, len(familyPlanIVFCycle)-1)]
		raw, _ := sim.MarshalPayload(sim.FamilyPlanPayload{
			Kind: "start_ivf", PartnerID: ov.PartnerID, UseDonorEgg: opt.donorEgg, UseDonorSperm: opt.donorSperm,
		})
		return kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: raw}, true
	case 4:
		opt := familyPlanSurrCycle[clampInt(m.FamilyPlanSurrIdx, 0, len(familyPlanSurrCycle)-1)]
		raw, _ := sim.MarshalPayload(sim.FamilyPlanPayload{
			Kind: "start_surrogacy", PartnerID: ov.PartnerID, CrossBorder: opt.crossBorder,
		})
		return kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: raw}, true
	case 5:
		opt := familyPlanAdoptCycle[clampInt(m.FamilyPlanAdoptIdx, 0, len(familyPlanAdoptCycle)-1)]
		raw, _ := sim.MarshalPayload(sim.FamilyPlanPayload{
			Kind: "start_adoption", PartnerID: ov.PartnerID, AdoptBracket: opt.bracket, International: opt.intl,
		})
		return kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: raw}, true
	case 6:
		raw, _ := sim.MarshalPayload(sim.EndParentalLeaveEarlyPayload{})
		return kernel.CommandEnvelope{Type: sim.CmdEndParentalLeaveEarly, Payload: raw}, true
	default:
		return kernel.CommandEnvelope{}, false
	}
}

func (m *Model) cycleFamilyPlanOption(delta int) {
	switch m.FamilyPlanModalCursor {
	case 1:
		m.FamilyPlanPrepIdx = (m.FamilyPlanPrepIdx + delta + len(familyPlanPrepCycle)) % len(familyPlanPrepCycle)
	case 3:
		m.FamilyPlanIVFIdx = (m.FamilyPlanIVFIdx + delta + len(familyPlanIVFCycle)) % len(familyPlanIVFCycle)
	case 4:
		m.FamilyPlanSurrIdx = (m.FamilyPlanSurrIdx + delta + len(familyPlanSurrCycle)) % len(familyPlanSurrCycle)
	case 5:
		m.FamilyPlanAdoptIdx = (m.FamilyPlanAdoptIdx + delta + len(familyPlanAdoptCycle)) % len(familyPlanAdoptCycle)
	}
}

func (m *Model) handleFamilyPlanModalKey(key string) (tea.Model, tea.Cmd) {
	ru := m.Lang == "ru"
	m.FamilyPlanModalCursor = clampInt(m.FamilyPlanModalCursor, 0, familyPlanModalRowCount-1)

	switch key {
	case "esc", "q":
		m.ShowFamilyPlanModal = false
		m.FamilyPlanNotice = ""
		return m, nil
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "up", "k":
		m.FamilyPlanModalCursor = (m.FamilyPlanModalCursor - 1 + familyPlanModalRowCount) % familyPlanModalRowCount
		m.FamilyPlanNotice = ""
		return m, nil
	case "down", "j":
		m.FamilyPlanModalCursor = (m.FamilyPlanModalCursor + 1) % familyPlanModalRowCount
		m.FamilyPlanNotice = ""
		return m, nil
	case "left", "h":
		m.cycleFamilyPlanOption(-1)
		m.FamilyPlanNotice = ""
		return m, nil
	case "right", "l":
		m.cycleFamilyPlanOption(1)
		m.FamilyPlanNotice = ""
		return m, nil
	case "enter", " ", "space":
		if m.Engine == nil {
			return m, nil
		}
		ov := m.Engine.QueryFamilyPlanOverview(m.Lang)
		env, ok := m.familyPlanActionCommand(ov, m.FamilyPlanModalCursor)
		if !ok {
			return m, nil
		}
		prev := m.Engine.Preview(m.Lang, env)
		if !prev.Valid {
			if prev.ErrorText != "" {
				m.FamilyPlanNotice = prev.ErrorText
			} else {
				m.FamilyPlanNotice = pickLang(ru, "This family planning option is currently unavailable.", "Этот вариант планирования семьи сейчас недоступен.")
			}
			return m, nil
		}
		m.ShowFamilyPlanModal = false
		m.FamilyPlanNotice = ""
		return m, m.queuePreview(env)
	}
	return m, nil
}

// RenderFamilyPlanModal renders the interactive Family Planning & Reproduction modal.
func (m *Model) RenderFamilyPlanModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	ov := sim.FamilyPlanOverviewDTO{}
	if m.Engine != nil {
		ov = m.Engine.QueryFamilyPlanOverview(m.Lang)
	}

	compact := height <= 25 || width < 96
	boxW := minInt(width-4, 96)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 76)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 40)

	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec

	minBtn := m.tr("ui.dock.minimize_btn")
	title := m.tr("ui.family_plan.title")
	lines := []string{
		joinLeftRightOpt(
			m.Theme.PanelTitle.Render(TruncateTail(title, maxInt(innerW-ansi.StringWidth(minBtn)-2, 16), m.Theme.ASCII)),
			m.Theme.Badge.Render(minBtn),
			innerW,
			m.Theme.ASCII,
		),
	}
	minW := ansi.StringWidth(minBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
		cb: func(mod *Model) tea.Cmd { mod.MinimizeActiveModal(); return nil },
	})
	lines = append(lines, ClampLine(m.Theme.Muted.Render(TruncateTail(ov.StatusSummaryText, innerW, m.Theme.ASCII)), innerW))
	lines = append(lines, m.Theme.RuleLine(innerW))

	prepOpt := familyPlanPrepCycle[clampInt(m.FamilyPlanPrepIdx, 0, len(familyPlanPrepCycle)-1)]
	ivfOpt := familyPlanIVFCycle[clampInt(m.FamilyPlanIVFIdx, 0, len(familyPlanIVFCycle)-1)]
	surrOpt := familyPlanSurrCycle[clampInt(m.FamilyPlanSurrIdx, 0, len(familyPlanSurrCycle)-1)]
	adoptOpt := familyPlanAdoptCycle[clampInt(m.FamilyPlanAdoptIdx, 0, len(familyPlanAdoptCycle)-1)]

	ttcLblEN := "Start Trying to Conceive (Natural TTC)"
	ttcLblRU := "Начать планирование зачатия (Естественно)"
	ttcBadgeEN := fmt.Sprintf("%.1f%%/mo", ov.MonthlyTTCOddsPct)
	ttcBadgeRU := fmt.Sprintf("%.1f%%/м", ov.MonthlyTTCOddsPct)
	if ov.TryingToConceive {
		ttcLblEN = "Pause Trying to Conceive"
		ttcLblRU = "Приостановить планирование зачатия"
		ttcBadgeEN = "Active"
		ttcBadgeRU = "Активно"
	}

	ivfAvail := ov.CanStartIVF
	ivfBadgeEN, ivfBadgeRU := ov.IVFCostText, ov.IVFCostText
	if ov.HasActiveIVF {
		ivfBadgeEN = fmt.Sprintf("%dm left", ov.IVFMonthsLeft)
		ivfBadgeRU = fmt.Sprintf("%dм ост.", ov.IVFMonthsLeft)
		ivfAvail = false
	}

	surrBadgeEN, surrBadgeRU := ov.SurrogacyCostText, ov.SurrogacyCostText
	surrAvail := ov.CanStartSurrogacy
	if ov.HasActiveSurrogacy {
		surrBadgeEN = fmt.Sprintf("%dm left", ov.SurrogacyMonthsLeft)
		surrBadgeRU = fmt.Sprintf("%dм ост.", ov.SurrogacyMonthsLeft)
		surrAvail = false
	}

	adoptBadgeEN, adoptBadgeRU := ov.AdoptionCostText, ov.AdoptionCostText
	adoptAvail := ov.CanStartAdoption
	if ov.HasActiveAdoption {
		adoptBadgeEN = fmt.Sprintf("%dm left", ov.AdoptionMonthsLeft)
		adoptBadgeRU = fmt.Sprintf("%dм ост.", ov.AdoptionMonthsLeft)
		adoptAvail = false
	}

	leaveBadgeEN, leaveBadgeRU := "Inactive", "Неактивен"
	if ov.OnParentalLeave {
		leaveBadgeEN = fmt.Sprintf("%dm · %d%%", ov.ParentalLeaveMonthsLeft, ov.ParentalLeavePayPct)
		leaveBadgeRU = fmt.Sprintf("%dм · %d%%", ov.ParentalLeaveMonthsLeft, ov.ParentalLeavePayPct)
	}

	presBadgeEN, presBadgeRU := ov.PreserveCostText, ov.PreserveCostText
	if ov.FertilityPreserved {
		presBadgeEN, presBadgeRU = "Stored", "Сохранено"
	}

	prenatalBadge := ov.PrenatalCostText
	if prepOpt.id == modern.PrenatalPrepStandard && ov.PrenatalStdCostText != "" {
		prenatalBadge = ov.PrenatalStdCostText
	} else if prepOpt.id == modern.PrenatalPrepComprehensive && ov.PrenatalCompCostText != "" {
		prenatalBadge = ov.PrenatalCompCostText
	}

	rows := []struct {
		en, ru  string
		avail   bool
		badgeEN string
		badgeRU string
	}{
		{ttcLblEN, ttcLblRU, ov.CanToggleTTC, ttcBadgeEN, ttcBadgeRU},
		{fmt.Sprintf("Prenatal Care -> < %s >", prepOpt.en), fmt.Sprintf("Пренатальный уход -> < %s >", prepOpt.ru), ov.CanUpgradePrenatal, prenatalBadge, prenatalBadge},
		{"Cryopreserve Fertility (Before Transition)", "Криоконсервация гамет (до перехода)", ov.CanPreserveFertility, presBadgeEN, presBadgeRU},
		{fmt.Sprintf("IVF / ART Cycle (3m) -> < %s >", ivfOpt.en), fmt.Sprintf("Цикл ЭКО / ВРТ (3м) -> < %s >", ivfOpt.ru), ivfAvail, ivfBadgeEN, ivfBadgeRU},
		{fmt.Sprintf("Surrogacy -> < %s >", surrOpt.en), fmt.Sprintf("Суррогатное мат. -> < %s >", surrOpt.ru), surrAvail, surrBadgeEN, surrBadgeRU},
		{fmt.Sprintf("Adoption -> < %s >", adoptOpt.en), fmt.Sprintf("Усыновление -> < %s >", adoptOpt.ru), adoptAvail, adoptBadgeEN, adoptBadgeRU},
		{"End Parental Leave Early", "Досрочно выйти из декрета", ov.OnParentalLeave, leaveBadgeEN, leaveBadgeRU},
	}

	buildBody := func(w int) ([]string, []PaneHit, []int) {
		var bl []string
		var ph []PaneHit
		rowLines := make([]int, len(rows))

		appendKV := func(kEN, kRU, val string, st lipgloss.Style) {
			if strings.TrimSpace(val) == "" {
				return
			}
			bl = append(bl, RenderWrappedKV(pickLang(ru, kEN, kRU), val, w, m.Theme.Label, st)...)
		}

		if ov.PartnerName != "" {
			appendKV("Partner", "Партнёр", ov.PartnerName, m.Theme.Value)
		}
		appendKV("Contraception", "Контрацепция", ov.ContraceptionText, m.Theme.Muted)
		durUnit := pickLang(ru, "m", "м")
		if ov.IsPregnant {
			pregVal := fmt.Sprintf("%s · %d%s · %d · %s", ov.GestatorName, ov.PregnancyMonthsLeft, durUnit, ov.PregnancyFetusCount, ov.PrenatalPrepText)
			appendKV("Pregnancy", "Беременность", pregVal, m.Theme.Positive)
		}
		if ov.QueueSummaryText != "" {
			appendKV("Active Queue", "Активный цикл", ov.QueueSummaryText, m.Theme.Badge)
		}
		if ov.PostpartumCooldownMo > 0 {
			appendKV("Postpartum", "Восстановление", fmt.Sprintf("%d%s", ov.PostpartumCooldownMo, durUnit), m.Theme.Warning)
		}
		if ov.OnParentalLeave {
			plVal := fmt.Sprintf("%d%s (%d%% %s)", ov.ParentalLeaveMonthsLeft, durUnit, ov.ParentalLeavePayPct, pickLang(ru, "pay", "оплаты"))
			appendKV("Parental Leave", "Декрет", plVal, m.Theme.Positive)
		}
		if ov.IVFCyclesAttempted > 0 || ov.FertilityPreserved {
			cryoLbl := pickLang(ru, "No", "Нет")
			if ov.FertilityPreserved {
				cryoLbl = pickLang(ru, "Yes", "Да")
			}
			meta := fmt.Sprintf(pickLang(ru, "Cryo: %s · IVF Attempts: %d", "Крио: %s · Попытки ЭКО: %d"), cryoLbl, ov.IVFCyclesAttempted)
			appendKV("History", "История", meta, m.Theme.Muted)
		}
		bl = append(bl, m.Theme.RuleLine(w))

		for i, r := range rows {
			rowLines[i] = len(bl)
			active := m.FamilyPlanModalCursor == i
			prefix := "  "
			nameSt := m.Theme.Value
			if !r.avail {
				nameSt = m.Theme.Muted
			}
			if active {
				prefix = "> "
				nameSt = m.Theme.Selected
			}
			lbl := pickLang(ru, r.en, r.ru)
			badge := pickLang(ru, r.badgeEN, r.badgeRU)
			badgeTxt := TruncateTail(badge, maxInt(minInt(w/3, 20), 8), m.Theme.ASCII)
			leftW := maxInt(w-ansi.StringWidth(prefix)-ansi.StringWidth(badgeTxt)-2, 16)
			lblTxt := TruncateTail(lbl, leftW, m.Theme.ASCII)
			line := ClampLine(joinLeftRightOpt(nameSt.Render(prefix+lblTxt), m.Theme.Muted.Render(badgeTxt), w, m.Theme.ASCII), w)
			idxCopy := i
			ph = append(ph, PaneHit{
				LineIdx: len(bl), X1: 0, X2: maxInt(w-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.FamilyPlanModalCursor = idxCopy
					_, cmd := mod.handleFamilyPlanModalKey("enter")
					return cmd
				},
			})
			bl = append(bl, line)
		}
		return bl, ph, rowLines
	}

	chromeH := len(lines) + 2 + 2*padV + 2
	paneH := minInt(maxInt(height-chromeH-4, 6), 19)
	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}

	reqOff := m.paneOffset("family_plan_body")
	if m.FamilyPlanModalCursor < len(rowLines) {
		rl := rowLines[m.FamilyPlanModalCursor]
		if rl < reqOff {
			reqOff = rl
		} else if rl >= reqOff+paneH {
			reqOff = maxInt(rl+1-paneH, 0)
		}
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "family_plan_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("family_plan_body", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.FamilyPlanNotice != "" {
		lines = append(lines, WrapStyledLines(m.FamilyPlanNotice, innerW, m.Theme.Warning)...)
	} else {
		applyBtn := pickLang(ru, "[Enter: Select]", "[Enter: Выбрать]")
		closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
		rightBtns := applyBtn + " " + closeBtn
		footRelY := len(lines)
		footTxt := TruncateTail(pickLang(ru, "Up/Down Row · Left/Right Cycle · Tab Min", "Вверх/Вниз · Влево/Вправо · Tab Свернуть"), maxInt(innerW-ansi.StringWidth(rightBtns)-2, 12), m.Theme.ASCII)
		lines = append(lines, joinLeftRightOpt(m.Theme.Footer.Render(footTxt), m.Theme.Positive.Render(applyBtn)+" "+m.Theme.Muted.Render(closeBtn), innerW, m.Theme.ASCII))
		rw := ansi.StringWidth(rightBtns)
		aw := ansi.StringWidth(applyBtn)
		cw := ansi.StringWidth(closeBtn)
		rightX := maxInt(innerW-rw, 0)
		hits = append(hits,
			hitSpec{
				relX: rightX, relY: footRelY, w: aw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleFamilyPlanModalKey("enter"); return cmd },
			},
			hitSpec{
				relX: rightX + aw + 1, relY: footRelY, w: cw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleFamilyPlanModalKey("esc"); return cmd },
			},
		)
	}

	modalStyle := m.Theme.ModalBox.Padding(padV, padX).Width(boxW)
	modal := modalStyle.Render(strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV

	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("family_plan_body", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}
