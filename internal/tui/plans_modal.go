package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/kernel"
	"worldline/internal/sim"
)

type planModalEntry struct {
	isActive bool
	active   sim.OwnedItemRow
	catalog  sim.CatalogItemRow
}

// OpenPlansModal opens the Surface 3 modal for recurring cancellable plans and insurance policies (RTM #64).
func (m *Model) OpenPlansModal() {
	m.pauseForModal()
	m.ShowPlansModal = true
	m.PlansModalNotice = ""
	if m.Engine != nil {
		entries := plansModalEntries(m.Engine.QuerySubscriptions(m.Lang))
		m.PlansCursor = clampInt(m.PlansCursor, 0, maxInt(len(entries)-1, 0))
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
	sv := m.Engine.QuerySubscriptions(m.Lang)
	entries := plansModalEntries(sv)
	ru := m.Lang == "ru"

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.ShowPlansModal = false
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
		m.PlansCursor = maxInt(m.PlansCursor-5, 0)
		m.PlansModalNotice = ""
		return m, nil
	case "pgdown":
		m.PlansCursor = minInt(m.PlansCursor+5, maxInt(len(entries)-1, 0))
		m.PlansModalNotice = ""
		return m, nil
	case "home":
		m.PlansCursor = 0
		m.PlansModalNotice = ""
		return m, nil
	case "end":
		m.PlansCursor = maxInt(len(entries)-1, 0)
		m.PlansModalNotice = ""
		return m, nil
	case "enter":
		if len(entries) == 0 {
			return m, nil
		}
		sel := entries[clampInt(m.PlansCursor, 0, len(entries)-1)]
		if sel.isActive {
			raw, _ := sim.MarshalPayload(sim.CancelSubscriptionPayload{ItemID: sel.active.EntityID})
			env := kernel.CommandEnvelope{Type: sim.CmdCancelSubscription, Payload: raw}
			m.ShowPlansModal = false
			m.PlansModalNotice = ""
			return m, m.queuePreview(env)
		}
		cat := sel.catalog
		if cat.EligibilityBlocked {
			if cat.EligibilityReason != "" {
				m.PlansModalNotice = cat.EligibilityReason
			} else {
				m.PlansModalNotice = pickLang(ru, "Eligibility requirements not met.", "Требования программы не выполнены.")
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
		m.ShowPlansModal = false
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
	sv := m.Engine.QuerySubscriptions(m.Lang)
	entries := plansModalEntries(sv)
	m.PlansCursor = clampInt(m.PlansCursor, 0, maxInt(len(entries)-1, 0))

	boxW := minInt(width-4, 90)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 78)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 38)

	minBtn := m.tr("ui.dock.minimize_btn")
	title := m.tr("ui.plans_modal.title")
	if sv.CountryISO3 != "" {
		title = fmt.Sprintf("%s (%s)", title, sv.CountryISO3)
	}

	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec

	lines := []string{
		joinLeftRightOpt(m.Theme.PanelTitle.Render(TruncateTail(title, maxInt(innerW-ansi.StringWidth(minBtn)-2, 16), m.Theme.ASCII)), m.Theme.Badge.Render(minBtn), innerW, m.Theme.ASCII),
	}
	minW := ansi.StringWidth(minBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
		cb: func(mod *Model) tea.Cmd {
			mod.MinimizeActiveModal()
			return nil
		},
	})

	regimeLeft := fmt.Sprintf("%s: %s", m.tr("ui.plans_modal.regime_label"), sv.HealthcareRegimeText)
	totalRight := fmt.Sprintf("%s: %s · %s: %s",
		pickLang(ru, "Monthly", "В месяц"), sv.TotalMonthlyText,
		pickLang(ru, "Cash", "Деньги"), m.formatMoney(sv.CashLocal, sv.CashCurrency))
	regimeMaxW := maxInt(innerW-ansi.StringWidth(totalRight)-2, 20)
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
				leftCap := maxInt(w-ansi.StringWidth(right)-2, 16)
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
					statusMark = pickLang(ru, " [Need cash]", " [Нет средств]")
				}
				right := cat.UpkeepText + statusMark
				leftCap := maxInt(w-ansi.StringWidth(right)-2, 16)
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
			b = append(b, WrapStyledLines(pickLang(ru,
				"No recurring coverage plans available in this region.",
				"В этом регионе нет доступных полисов и подписок."), w, m.Theme.Muted)...)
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

	chromeH := 5 + 2*padV + len(detailCard)
	if len(detailCard) > 0 {
		chromeH++
	}
	paneH := maxInt(height-chromeH-4, 5)
	if paneH > 14 {
		paneH = 14
	}

	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}
	reqOff := m.paneOffset("plans_body")
	if len(rowLines) > 0 && m.PlansCursor < len(rowLines) {
		rl := rowLines[m.PlansCursor]
		if rl < reqOff {
			reqOff = rl
		} else if rl+1 >= reqOff+paneH {
			reqOff = maxInt(rl+2-paneH, 0)
		}
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "plans_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("plans_body", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	if len(detailCard) > 0 {
		lines = append(lines, m.Theme.RuleLine(innerW))
		lines = append(lines, detailCard...)
	}
	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.PlansModalNotice != "" {
		lines = append(lines, WrapStyledLines(m.PlansModalNotice, innerW, m.Theme.Warning)...)
	} else {
		closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
		footRelY := len(lines)
		footTxt := TruncateTail(m.tr("ui.plans_modal.footer"), maxInt(innerW-ansi.StringWidth(closeBtn)-2, 16), m.Theme.ASCII)
		lines = append(lines, joinLeftRightOpt(m.Theme.Footer.Render(footTxt), m.Theme.Muted.Render(closeBtn), innerW, m.Theme.ASCII))
		cw := ansi.StringWidth(closeBtn)
		hits = append(hits, hitSpec{
			relX: maxInt(innerW-cw, 0), relY: footRelY, w: cw,
			cb: func(mod *Model) tea.Cmd {
				_, cmd := mod.handlePlansModalKey("esc")
				return cmd
			},
		})
	}

	modalStyle := m.Theme.ModalBox.Padding(padV, padX).Width(boxW)
	modal := modalStyle.Render(strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV

	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("plans_body", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}
