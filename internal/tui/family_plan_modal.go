package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

const familyPlanModalRowCount = 7

var familyPlanPrepCycle = []struct {
	id, en, ru string
}{
	{sim.PrenatalPrepStandard, "Standard Care", "Стандартный уход"},
	{sim.PrenatalPrepComprehensive, "Comprehensive NIPT Care", "Расширенный НИПТ-уход"},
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
	{sim.AdoptBracketInfant, false, "Infant Domestic (14-22m)", "Младенец дома (14-22м)"},
	{sim.AdoptBracketYoung, false, "Young 3-7y Domestic (8-14m)", "3-7 л. дома (8-14м)"},
	{sim.AdoptBracketOlder, false, "Older 8-13y Domestic (4-8m)", "8-13 л. дома (4-8м)"},
	{sim.AdoptBracketInfant, true, "Infant International (18-24m)", "Младенец за рубежом (18-24м)"},
}

// OpenFamilyPlanModal opens the v0.13.2 Family Planning & Reproduction modal.
func (m *Model) OpenFamilyPlanModal() {
	m.pauseForModal()
	m.openModal("family_plan")
	m.FamilyPlanNotice = ""
	m.FamilyPlanModalCursor = kit.ClampInt(m.FamilyPlanModalCursor, 0, familyPlanModalRowCount-1)
	m.FamilyPlanPrepIdx = kit.ClampInt(m.FamilyPlanPrepIdx, 0, len(familyPlanPrepCycle)-1)
	m.FamilyPlanIVFIdx = kit.ClampInt(m.FamilyPlanIVFIdx, 0, len(familyPlanIVFCycle)-1)
	m.FamilyPlanSurrIdx = kit.ClampInt(m.FamilyPlanSurrIdx, 0, len(familyPlanSurrCycle)-1)
	m.FamilyPlanAdoptIdx = kit.ClampInt(m.FamilyPlanAdoptIdx, 0, len(familyPlanAdoptCycle)-1)
}

func (m *Model) familyPlanActionCommand(ov sim.FamilyPlanOverviewDTO, row int) (kernel.CommandEnvelope, bool) {
	switch row {
	case 0:
		raw, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: "toggle_ttc", PartnerID: ov.PartnerID})
		return kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: raw}, true
	case 1:
		opt := familyPlanPrepCycle[kit.ClampInt(m.FamilyPlanPrepIdx, 0, len(familyPlanPrepCycle)-1)]
		raw, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: "set_prenatal_prep", PrepTier: opt.id})
		return kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: raw}, true
	case 2:
		raw, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: "preserve_fertility"})
		return kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: raw}, true
	case 3:
		opt := familyPlanIVFCycle[kit.ClampInt(m.FamilyPlanIVFIdx, 0, len(familyPlanIVFCycle)-1)]
		raw, _ := sim.MarshalPayload(sim.FamilyPlanPayload{
			Kind: "start_ivf", PartnerID: ov.PartnerID, UseDonorEgg: opt.donorEgg, UseDonorSperm: opt.donorSperm,
		})
		return kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: raw}, true
	case 4:
		opt := familyPlanSurrCycle[kit.ClampInt(m.FamilyPlanSurrIdx, 0, len(familyPlanSurrCycle)-1)]
		raw, _ := sim.MarshalPayload(sim.FamilyPlanPayload{
			Kind: "start_surrogacy", PartnerID: ov.PartnerID, CrossBorder: opt.crossBorder,
		})
		return kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: raw}, true
	case 5:
		opt := familyPlanAdoptCycle[kit.ClampInt(m.FamilyPlanAdoptIdx, 0, len(familyPlanAdoptCycle)-1)]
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
	m.FamilyPlanModalCursor = kit.ClampInt(m.FamilyPlanModalCursor, 0, familyPlanModalRowCount-1)

	switch key {
	case "esc":
		return m, m.closeModal("family_plan")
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
	case "enter":
		if m.client() == nil {
			return m, nil
		}
		ov := m.client().QueryFamilyPlanOverview(m.Lang)
		env, ok := m.familyPlanActionCommand(ov, m.FamilyPlanModalCursor)
		if !ok {
			return m, nil
		}
		prev := m.client().Preview(m.Lang, env)
		if !prev.Valid {
			if prev.ErrorText != "" {
				m.FamilyPlanNotice = prev.ErrorText
			} else {
				m.FamilyPlanNotice = kit.PickLang(ru, "This family planning option is currently unavailable.", "Этот вариант планирования семьи сейчас недоступен.")
			}
			return m, nil
		}
		m.popModal("family_plan")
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
	if m.client() != nil {
		ov = m.client().QueryFamilyPlanOverview(m.Lang)
	}

	fm := kit.ComputeModalFrame(width, height, 96, 76)
	innerW := fm.InnerW

	var hits []modalHitSpec
	var lines []string
	m.appendModalHeader(m.tr("ui.family_plan.title"), true, innerW, &lines, &hits)
	lines = append(lines, ClampLine(m.Theme.Muted.Render(TruncateTail(ov.StatusSummaryText, innerW, m.Theme.ASCII)), innerW))
	lines = append(lines, m.Theme.RuleLine(innerW))

	prepOpt := familyPlanPrepCycle[kit.ClampInt(m.FamilyPlanPrepIdx, 0, len(familyPlanPrepCycle)-1)]
	ivfOpt := familyPlanIVFCycle[kit.ClampInt(m.FamilyPlanIVFIdx, 0, len(familyPlanIVFCycle)-1)]
	surrOpt := familyPlanSurrCycle[kit.ClampInt(m.FamilyPlanSurrIdx, 0, len(familyPlanSurrCycle)-1)]
	adoptOpt := familyPlanAdoptCycle[kit.ClampInt(m.FamilyPlanAdoptIdx, 0, len(familyPlanAdoptCycle)-1)]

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
	if prepOpt.id == sim.PrenatalPrepStandard && ov.PrenatalStdCostText != "" {
		prenatalBadge = ov.PrenatalStdCostText
	} else if prepOpt.id == sim.PrenatalPrepComprehensive && ov.PrenatalCompCostText != "" {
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
			bl = append(bl, RenderWrappedKV(kit.PickLang(ru, kEN, kRU), val, w, m.Theme.Label, st)...)
		}

		if ov.PartnerName != "" {
			appendKV("Partner", "Партнёр", ov.PartnerName, m.Theme.Value)
		}
		appendKV("Contraception", "Контрацепция", ov.ContraceptionText, m.Theme.Muted)
		durUnit := kit.PickLang(ru, "m", "м")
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
			plVal := fmt.Sprintf("%d%s (%d%% %s)", ov.ParentalLeaveMonthsLeft, durUnit, ov.ParentalLeavePayPct, kit.PickLang(ru, "pay", "оплаты"))
			appendKV("Parental Leave", "Декрет", plVal, m.Theme.Positive)
		}
		if ov.IVFCyclesAttempted > 0 || ov.FertilityPreserved {
			cryoLbl := kit.PickLang(ru, "No", "Нет")
			if ov.FertilityPreserved {
				cryoLbl = kit.PickLang(ru, "Yes", "Да")
			}
			meta := fmt.Sprintf(kit.PickLang(ru, "Cryo: %s · IVF Attempts: %d", "Крио: %s · Попытки ЭКО: %d"), cryoLbl, ov.IVFCyclesAttempted)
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
			lbl := kit.PickLang(ru, r.en, r.ru)
			badge := kit.PickLang(ru, r.badgeEN, r.badgeRU)
			badgeTxt := TruncateTail(badge, max(min(w/3, 20), 8), m.Theme.ASCII)
			leftW := max(w-ansi.StringWidth(prefix)-ansi.StringWidth(badgeTxt)-2, 16)
			lblTxt := TruncateTail(lbl, leftW, m.Theme.ASCII)
			line := ClampLine(joinLeftRightOpt(nameSt.Render(prefix+lblTxt), m.Theme.Muted.Render(badgeTxt), w, m.Theme.ASCII), w)
			idxCopy := i
			ph = append(ph, PaneHit{
				LineIdx: len(bl), X1: 0, X2: max(w-1, 0),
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

	chromeH := len(lines) + 2 + 2*fm.PadV + 2
	paneH := min(max(height-chromeH-4, 6), 19)
	pane := m.appendModalScrollBody("family_plan_body", innerW, paneH, m.FamilyPlanModalCursor, buildBody, &lines)
	lines = append(lines, m.Theme.RuleLine(innerW))
	if banner := m.renderNoticeBanner(m.FamilyPlanNotice, innerW); banner != "" {
		lines = append(lines, banner)
	}
	m.appendModalFooterActions(
		kit.PickLang(ru, "Up/Down Row · Left/Right Cycle · Tab Min", "Вверх/Вниз · Влево/Вправо · Tab Свернуть"),
		[]modalActionBtn{
			{label: kit.PickLang(ru, "[Enter: Select]", "[Enter: Выбрать]"), style: m.Theme.Positive, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleFamilyPlanModalKey("enter"); return cmd }},
			{label: kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]"), style: m.Theme.Muted, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleFamilyPlanModalKey("esc"); return cmd }},
		},
		innerW, &lines, &hits,
	)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}
