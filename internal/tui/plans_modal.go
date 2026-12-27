package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

type planModalEntry struct {
	isActive bool
	active   sim.OwnedItemRow
	catalog  sim.CatalogItemRow
}

// OpenPlansModal opens the Surface 3 modal for recurring cancellable plans and insurance policies (RTM #64).
func (m *Model) OpenPlansModal() {
	m.pauseForModal()
	m.openModal("plans")
	m.PlansModalNotice = ""
	if m.client() != nil {
		entries := plansModalEntries(m.client().QuerySubscriptions(m.Lang))
		m.PlansCursor = kit.ClampInt(m.PlansCursor, 0, max(len(entries)-1, 0))
	}
}

func plansModalEntries(sv sim.SubscriptionsView) []planModalEntry {
	activeByDef := make(map[string]bool, len(sv.ActivePlans))
	entries := make([]planModalEntry, 0, len(sv.ActivePlans)+len(sv.Catalog))
	for _, act := range sv.ActivePlans {
		activeByDef[act.DefID] = true
		entries = append(entries, planModalEntry{isActive: true, active: act})
	}
	for _, cat := range sv.Catalog {
		if activeByDef[cat.DefID] {
			continue
		}
		entries = append(entries, planModalEntry{isActive: false, catalog: cat})
	}
	return entries
}

func (m *Model) handlePlansModalKey(key string) (tea.Model, tea.Cmd) {
	sv := m.client().QuerySubscriptions(m.Lang)
	entries := plansModalEntries(sv)
	ru := m.Lang == "ru"

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.popModal("plans")
		m.PlansModalNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "up":
		if m.PlansCursor > 0 {
			m.PlansCursor--
			m.PlansModalNotice = ""
		}
		return m, nil
	case "down":
		if m.PlansCursor+1 < len(entries) {
			m.PlansCursor++
			m.PlansModalNotice = ""
		}
		return m, nil
	case "pgup":
		m.PlansCursor = max(m.PlansCursor-5, 0)
		m.PlansModalNotice = ""
		return m, nil
	case "pgdown":
		m.PlansCursor = min(m.PlansCursor+5, max(len(entries)-1, 0))
		m.PlansModalNotice = ""
		return m, nil
	case "home":
		m.PlansCursor = 0
		m.PlansModalNotice = ""
		return m, nil
	case "end":
		m.PlansCursor = max(len(entries)-1, 0)
		m.PlansModalNotice = ""
		return m, nil
	case "enter":
		if len(entries) == 0 {
			return m, nil
		}
		sel := entries[kit.ClampInt(m.PlansCursor, 0, len(entries)-1)]
		if sel.isActive {
			raw, _ := sim.MarshalPayload(sim.CancelSubscriptionPayload{ItemID: sel.active.EntityID})
			env := kernel.CommandEnvelope{Type: sim.CmdCancelSubscription, Payload: raw}
			m.popModal("plans")
			m.PlansModalNotice = ""
			return m, m.queuePreview(env)
		}
		cat := sel.catalog
		if cat.EligibilityBlocked {
			if cat.EligibilityReason != "" {
				m.PlansModalNotice = cat.EligibilityReason
			} else {
				m.PlansModalNotice = kit.PickLang(ru, "Eligibility requirements not met.", "Требования программы не выполнены.")
			}
			return m, nil
		}
		if sv.CashLocal < cat.UpkeepLocal {
			if ru {
				m.PlansModalNotice = fmt.Sprintf("Недостаточно средств на первый месяц (%s).", cat.UpkeepText)
			} else {
				m.PlansModalNotice = fmt.Sprintf("Insufficient cash for first month (%s).", cat.UpkeepText)
			}
			return m, nil
		}
		raw, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: cat.DefID})
		env := kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: raw}
		m.popModal("plans")
		m.PlansModalNotice = ""
		return m, m.queuePreview(env)
	default:
		return m, nil
	}
}

// RenderPlansModal renders the Surface 3 Recurring Plans & Insurance Policies modal
// with active regime display, monthly totals, enrollment, and $0-fee cancellation.
func (m *Model) RenderPlansModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 96
	sv := m.client().QuerySubscriptions(m.Lang)
	entries := plansModalEntries(sv)
	m.PlansCursor = kit.ClampInt(m.PlansCursor, 0, max(len(entries)-1, 0))

	fm := kit.ComputeModalFrame(width, height, 90, 78)
	innerW := fm.InnerW

	title := m.tr("ui.plans_modal.title")
	if sv.CountryISO3 != "" {
		title = fmt.Sprintf("%s (%s)", title, sv.CountryISO3)
	}

	var hits []modalHitSpec
	var lines []string
	m.appendModalHeader(title, true, innerW, &lines, &hits)

	regimeLeft := fmt.Sprintf("%s: %s", m.tr("ui.plans_modal.regime_label"), sv.HealthcareRegimeText)
	totalRight := fmt.Sprintf("%s: %s · %s: %s",
		kit.PickLang(ru, "Monthly", "В месяц"), sv.TotalMonthlyText,
		kit.PickLang(ru, "Cash", "Деньги"), m.formatMoney(sv.CashLocal, sv.CashCurrency))
	regimeMaxW := max(innerW-ansi.StringWidth(totalRight)-2, 20)
	lines = append(lines,
		joinLeftRightOpt(m.Theme.Badge.Render(TruncateTail(regimeLeft, regimeMaxW, m.Theme.ASCII)), m.Theme.Muted.Render(totalRight), innerW, m.Theme.ASCII),
		m.Theme.RuleLine(innerW),
	)

	activeCount := len(sv.ActivePlans)
	buildBody := func(w int) ([]string, []PaneHit, []int) {
		var b []string
		var pHits []PaneHit
		rowLines := make([]int, len(entries))

		if activeCount > 0 {
			b = append(b, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.plans_modal.active_hdr"), w, m.Theme.ASCII)))
			for i := 0; i < activeCount; i++ {
				act := entries[i].active
				rowLines[i] = len(b)
				prefix := "  "
				if i == m.PlansCursor {
					prefix = "> "
				}
				badge := " " + m.tr("ui.badge.subscribed")
				if act.UpkeepLapsed {
					badge = " " + m.tr("ui.badge.lapsed")
				}
				right := act.UpkeepText + badge
				leftCap := max(w-ansi.StringWidth(right)-2, 16)
				left := TruncateTail(prefix+act.Name, leftCap, m.Theme.ASCII)
				line := ClampLine(joinLeftRightOpt(left, right, w, m.Theme.ASCII), w)
				st := m.Theme.Positive
				if i == m.PlansCursor {
					st = m.Theme.Selected
				} else if act.UpkeepLapsed {
					st = m.Theme.Warning
				}
				y1 := len(b)
				b = append(b, st.Render(line))
				if !compact && act.BonusesText != "" {
					for _, wl := range WrapPlain("    "+act.BonusesText, w) {
						b = append(b, m.Theme.Muted.Render(wl))
					}
				}
				y2 := len(b) - 1
				idxCopy := i
				for ly := y1; ly <= y2; ly++ {
					pHits = append(pHits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd {
							mod.PlansCursor = idxCopy
							_, cmd := mod.handlePlansModalKey("enter")
							return cmd
						},
					})
				}
			}
		}

		if len(entries) > activeCount {
			if len(b) > 0 {
				b = append(b, "")
			}
			b = append(b, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.plans_modal.avail_hdr"), w, m.Theme.ASCII)))
			for i := activeCount; i < len(entries); i++ {
				cat := entries[i].catalog
				rowLines[i] = len(b)
				prefix := "  "
				if i == m.PlansCursor {
					prefix = "> "
				}
				statusMark := ""
				switch {
				case cat.EligibilityBlocked:
					statusMark = " " + m.tr("ui.badge.locked")
				case sv.CashLocal < cat.UpkeepLocal:
					statusMark = kit.PickLang(ru, " [Need cash]", " [Нет средств]")
				}
				right := cat.UpkeepText + statusMark
				leftCap := max(w-ansi.StringWidth(right)-2, 16)
				left := TruncateTail(prefix+cat.Name, leftCap, m.Theme.ASCII)
				line := ClampLine(joinLeftRightOpt(left, right, w, m.Theme.ASCII), w)
				st := m.Theme.Value
				if i == m.PlansCursor {
					st = m.Theme.Selected
				} else if cat.EligibilityBlocked || sv.CashLocal < cat.UpkeepLocal {
					st = m.Theme.Locked
				}
				y1 := len(b)
				b = append(b, st.Render(line))
				if !compact {
					sub := cat.BonusesText
					if cat.EligibilityBlocked && cat.EligibilityReason != "" {
						sub = cat.EligibilityReason
					}
					if sub != "" {
						for _, wl := range WrapPlain("    "+sub, w) {
							b = append(b, m.Theme.Muted.Render(wl))
						}
					}
				}
				y2 := len(b) - 1
				idxCopy := i
				for ly := y1; ly <= y2; ly++ {
					pHits = append(pHits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd {
							mod.PlansCursor = idxCopy
							_, cmd := mod.handlePlansModalKey("enter")
							return cmd
						},
					})
				}
			}
		}

		if len(entries) == 0 {
			b = append(b, WrapStyledLines(kit.PickLang(ru,
				"No recurring coverage plans available in this region.",
				"В этом регионе нет доступных полисов и подписок."),

				w, m.Theme.Muted)...)
		}
		return b, pHits, rowLines
	}

	var detailCard []string
	if len(entries) > 0 && m.PlansCursor < len(entries) {
		sel := entries[m.PlansCursor]
		var cardTitle string
		var meta []string
		railSt := m.Theme.RailPositive
		titleSt := m.Theme.PanelTitle
		if sel.isActive {
			cardTitle = sel.active.Name
			meta = append(meta, fmt.Sprintf("%s · %s · %s",
				sel.active.CategoryText, sel.active.UpkeepText, m.tr("ui.plans_modal.cancel_btn")))
			if sel.active.BonusesText != "" {
				meta = append(meta, sel.active.BonusesText)
			}
			if sel.active.UpkeepLapsed {
				railSt = m.Theme.RailWarning
				titleSt = m.Theme.Warning
			}
		} else {
			cardTitle = sel.catalog.Name
			meta = append(meta, fmt.Sprintf("%s · %s · %s",
				sel.catalog.CategoryText, sel.catalog.UpkeepText, m.tr("ui.plans_modal.enroll_btn")))
			if sel.catalog.EligibilityBlocked && sel.catalog.EligibilityReason != "" {
				meta = append(meta, sel.catalog.EligibilityReason)
				railSt = m.Theme.RailWarning
				titleSt = m.Theme.Warning
			} else {
				if sel.catalog.BonusesText != "" {
					meta = append(meta, sel.catalog.BonusesText)
				}
				if sv.CashLocal < sel.catalog.UpkeepLocal {
					railSt = m.Theme.RailWarning
					titleSt = m.Theme.Warning
				}
			}
		}
		detailCard = RenderRailCard(cardTitle, meta, innerW, railSt, titleSt, m.Theme.ASCII)
		if compact && len(detailCard) > 3 {
			detailCard = detailCard[:3]
		}
	}

	chromeH := 5 + 2*fm.PadV + len(detailCard)
	if len(detailCard) > 0 {
		chromeH++
	}
	paneH := min(max(height-chromeH-4, 5), 14)
	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}
	selStart, selEnd := -1, -1
	if len(rowLines) > 0 && m.PlansCursor >= 0 && m.PlansCursor < len(rowLines) {
		selStart, selEnd = rowLines[m.PlansCursor], rowLines[m.PlansCursor]+1
	}
	pane := m.renderModalScrollBodyRange("plans_body", innerW, paneH, m.PlansCursor, selStart, selEnd, bodyLines, paneHits, &lines)
	if len(detailCard) > 0 {
		lines = append(lines, m.Theme.RuleLine(innerW))
		lines = append(lines, detailCard...)
	}
	lines = append(lines, m.Theme.RuleLine(innerW))
	if banner := m.renderNoticeBanner(m.PlansModalNotice, innerW); banner != "" {
		lines = append(lines, banner)
	}
	m.appendModalFooterActions(m.tr("ui.plans_modal.footer"), []modalActionBtn{
		{label: kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]"), style: m.Theme.Muted, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handlePlansModalKey("esc"); return cmd }},
	}, innerW, &lines, &hits)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}
