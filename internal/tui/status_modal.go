package tui

import (
	"encoding/json"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

const statusModalTabCount = 5

// OpenStatusModal opens the [W] Vital & Status Causality Inspector on the given tab (0..4).
func (m *Model) OpenStatusModal(tab int) {
	m.pauseForModal()
	m.openModal("status_inspector")
	m.StatusModalTab = clampInt(tab, 0, statusModalTabCount-1)
	m.StatusModalCursor = 0
	m.setPaneOffset("status_inspector_body", 0)
	m.clearHits()
}

func (m *Model) executeStatusRemediation(rem sim.VitalRemediationAction) tea.Cmd {
	ru := m.Lang == "ru"
	if !rem.Available {
		msg := rem.Reason
		if msg == "" {
			msg = pickLang(ru, "Action unavailable right now.", "Действие сейчас недоступно.")
		}
		m.SetToast(msg, ToastWarning)
		return nil
	}
	var payload json.RawMessage
	if strings.TrimSpace(rem.PayloadJSON) != "" {
		payload = json.RawMessage(rem.PayloadJSON)
	}
	m.popModal("status_inspector")
	return m.queuePreview(kernel.CommandEnvelope{
		Type:    rem.CommandType,
		Payload: payload,
	})
}

func (m *Model) handleStatusModalKey(key string) (tea.Model, tea.Cmd) {
	vs := m.client().QueryVitalStatus(m.Lang)
	switch key {
	case "ctrl+c":
		m.Quitting = true
		return m, tea.Quit
	case "esc", "w":
		return m, m.closeModal("status_inspector")
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "ctrl+l":
		m.ToggleLang()
		return m, nil
	case "v":
		m.CycleIconMode()
		return m, nil
	case "1", "2", "3", "4", "5":
		m.StatusModalTab = int(key[0] - '1')
		m.StatusModalCursor = 0
		m.setPaneOffset("status_inspector_body", 0)
		return m, nil
	case "left", "h":
		m.StatusModalTab = (m.StatusModalTab - 1 + statusModalTabCount) % statusModalTabCount
		m.StatusModalCursor = 0
		m.setPaneOffset("status_inspector_body", 0)
		return m, nil
	case "right", "l":
		m.StatusModalTab = (m.StatusModalTab + 1) % statusModalTabCount
		m.StatusModalCursor = 0
		m.setPaneOffset("status_inspector_body", 0)
		return m, nil
	case "a", "b", "c", "d", "e", "f":
		idx := int(key[0] - 'a')
		if idx >= 0 && idx < len(vs.Remediations) {
			m.StatusModalCursor = idx
			return m, m.executeStatusRemediation(vs.Remediations[idx])
		}
		return m, nil
	case "up", "k":
		if len(vs.Remediations) > 0 && (m.StatusModalTab == 0 || m.StatusModalTab == 4) && m.StatusModalCursor > 0 {
			m.StatusModalCursor--
		} else {
			m.scrollPane("status_inspector_body", -1, m.maxOffsetForPane("status_inspector_body"))
		}
		return m, nil
	case "down", "j":
		if len(vs.Remediations) > 0 && (m.StatusModalTab == 0 || m.StatusModalTab == 4) && m.StatusModalCursor+1 < len(vs.Remediations) {
			m.StatusModalCursor++
		} else {
			m.scrollPane("status_inspector_body", 1, m.maxOffsetForPane("status_inspector_body"))
		}
		return m, nil
	case "pgup":
		m.scrollPane("status_inspector_body", -6, m.maxOffsetForPane("status_inspector_body"))
		return m, nil
	case "pgdown":
		m.scrollPane("status_inspector_body", 6, m.maxOffsetForPane("status_inspector_body"))
		return m, nil
	case "home":
		m.setPaneOffset("status_inspector_body", 0)
		return m, nil
	case "end":
		m.setPaneOffset("status_inspector_body", m.maxOffsetForPane("status_inspector_body"))
		return m, nil
	case "enter":
		if len(vs.Remediations) > 0 {
			idx := clampInt(m.StatusModalCursor, 0, len(vs.Remediations)-1)
			return m, m.executeStatusRemediation(vs.Remediations[idx])
		}
		return m, nil
	}
	return m, nil
}

// RenderStatusModal renders the [W] Vital & Status Causality Inspector (V102 + Stitch f_w).
func (m *Model) RenderStatusModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	fm := kit.ComputeModalFrame(width, height, 114, 88)
	innerW := fm.InnerW

	vs := m.client().QueryVitalStatus(m.Lang)
	hud := m.cachedHUD()
	m.StatusModalTab = clampInt(m.StatusModalTab, 0, statusModalTabCount-1)
	if len(vs.Remediations) > 0 {
		m.StatusModalCursor = clampInt(m.StatusModalCursor, 0, len(vs.Remediations)-1)
	} else {
		m.StatusModalCursor = 0
	}

	minBtn := m.tr("ui.dock.minimize_btn")
	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	titleTxt := pickLang(ru, "Vital & Status Causality Inspector", "Инспектор состояния и причинности")
	focusPill := fmt.Sprintf("[%s: %s]", pickLang(ru, "Focus", "Фокус"), vs.FocusText)
	if innerW < 78 {
		focusPill = fmt.Sprintf("[%s]", vs.FocusText)
	}
	rightTop := m.Theme.Badge.Render(focusPill) + " " + m.Theme.Badge.Render(minBtn)
	titleMax := maxInt(innerW-ansi.StringWidth(focusPill)-ansi.StringWidth(minBtn)-3, 14)

	var hits []crimeHitSpec
	lines := []string{
		m.Theme.JoinLeftRight(m.Theme.PanelTitle.Render(TruncateTail(titleTxt, titleMax, m.Theme.ASCII)), rightTop, innerW),
		m.Theme.RuleLine(innerW),
	}
	minW := ansi.StringWidth(minBtn)
	hits = append(hits, crimeHitSpec{
		relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
		cb: func(mod *Model) tea.Cmd { mod.MinimizeActiveModal(); return nil },
	})

	// Stitch f_w 4-Column Summary Strip (4 cols >=88, 2x2 >=52, stacked <52).
	deltaFmt := func(d float64) string {
		if d >= 0.5 || d <= -0.5 {
			sym := "▲"
			if d < 0 {
				sym = "▼"
			}
			if m.Theme.ASCII {
				sym = "^"
				if d < 0 {
					sym = "v"
				}
			}
			return fmt.Sprintf(" %s%+.1f", sym, d)
		}
		return ""
	}
	hpLine2 := fmt.Sprintf("%.0f/100 (%+.1f/mo)%s", vs.HealthEffective, vs.HealthNetMonthly, deltaFmt(m.LastDelta.HealthDiff))
	if ru {
		hpLine2 = fmt.Sprintf("%.0f/100 (%+.1f/мес)%s", vs.HealthEffective, vs.HealthNetMonthly, deltaFmt(m.LastDelta.HealthDiff))
	}
	hpSub := fmt.Sprintf("%s %.1f (%s %d)", pickLang(ru, "Bio", "Био"), vs.EffectiveBioAge, pickLang(ru, "Age", "Возр."), vs.AgeYears)
	hpSt := m.Theme.Positive
	if vs.HealthEffective < 40 {
		hpSt = m.Theme.Negative
	} else if vs.HealthEffective < 65 {
		hpSt = m.Theme.Warning
	}

	stLine2 := fmt.Sprintf("%.0f -> %.0f%s", vs.StressEffective, vs.StressEquilibrium, deltaFmt(m.LastDelta.StressDiff))
	stSub := fmt.Sprintf("%s %.0f · %s -%.0f%%",
		pickLang(ru, "Next", "Порог"), vs.NextStressThreshold,
		pickLang(ru, "Buf", "Буф."), vs.PassiveAttenPct)
	stSt := m.Theme.Positive
	if vs.StressEffective >= 78 {
		stSt = m.Theme.Negative
	} else if vs.StressEffective >= 55 {
		stSt = m.Theme.Warning
	}

	bwTag := pickLang(ru, "OK", "Норма")
	bwSt := m.Theme.Positive
	if vs.ChronicBurnout {
		bwTag = pickLang(ru, "Burnout!", "Выгор.!")
		bwSt = m.Theme.Negative
	} else if vs.BandwidthHeadroom < 0 {
		bwTag = fmt.Sprintf("+%.1f/m", vs.OverloadStressMonthly)
		bwSt = m.Theme.Negative
	} else if vs.BandwidthCap > 0 && vs.BandwidthUsed*100 >= vs.BandwidthCap*85 {
		bwTag = pickLang(ru, "Near cap", "На пределе")
		bwSt = m.Theme.Warning
	}
	bwLine2 := fmt.Sprintf("%d/%d (%s %d)", vs.BandwidthUsed, vs.BandwidthCap, pickLang(ru, "Str", "Стр"), vs.StrainLevel)

	effLine2 := fmt.Sprintf("%.2fx (%.0f%%)", vs.EfficiencyMult, vs.EfficiencyMult*100)
	effSub := pickLang(ru, "Work & Focus", "Труд и фокус")
	if vs.Employed {
		effSub = fmt.Sprintf("%s %.0f%%", pickLang(ru, "Promo", "Повыш."), vs.PromotionOdds*100)
	}
	effSt := m.Theme.Positive
	if vs.EfficiencyMult < 0.70 {
		effSt = m.Theme.Negative
	} else if vs.EfficiencyMult < 0.92 {
		effSt = m.Theme.Warning
	}

	type summaryCard struct {
		tab int
		hdr string
		v1  string
		v2  string
		st  lipgloss.Style
	}
	cards := [4]summaryCard{
		{tab: 1, hdr: pickLang(ru, "Health & Bio", "Здоровье и Био"), v1: hpLine2, v2: hpSub, st: hpSt},
		{tab: 2, hdr: pickLang(ru, "Stress -> Eq.", "Стресс -> Равн."), v1: stLine2, v2: stSub, st: stSt},
		{tab: 3, hdr: pickLang(ru, "Bandwidth", "Нагрузка"), v1: bwLine2, v2: bwTag, st: bwSt},
		{tab: 4, hdr: pickLang(ru, "Efficiency", "Эффективность"), v1: effLine2, v2: effSub, st: effSt},
	}
	renderCardLines := func(c summaryCard, w int) []string {
		return []string{
			m.Theme.Label.Render(TruncateTail(c.hdr, w, m.Theme.ASCII)),
			c.st.Render(TruncateTail(c.v1, w, m.Theme.ASCII)),
			m.Theme.Muted.Render(TruncateTail(c.v2, w, m.Theme.ASCII)),
		}
	}
	div := " │ "
	if m.Theme.ASCII {
		div = " | "
	}
	stripY := len(lines)
	switch {
	case innerW >= 92:
		colW := (innerW - 9) / 4
		c0 := renderCardLines(cards[0], colW)
		c1 := renderCardLines(cards[1], colW)
		c2 := renderCardLines(cards[2], colW)
		c3 := renderCardLines(cards[3], innerW-9-3*colW)
		for row := 0; row < 3; row++ {
			line := FitWidth(c0[row], colW) + m.Theme.ScrollRail.Render(div) +
				FitWidth(c1[row], colW) + m.Theme.ScrollRail.Render(div) +
				FitWidth(c2[row], colW) + m.Theme.ScrollRail.Render(div) +
				FitWidth(c3[row], innerW-9-3*colW)
			lines = append(lines, ClampLine(line, innerW))
		}
		x := 0
		widths := [4]int{colW, colW, colW, innerW - 9 - 3*colW}
		for ci := 0; ci < 4; ci++ {
			tIdx := cards[ci].tab
			for ry := 0; ry < 3; ry++ {
				hits = append(hits, crimeHitSpec{
					relX: x, relY: stripY + ry, w: widths[ci],
					cb: func(mod *Model) tea.Cmd {
						mod.StatusModalTab = tIdx
						mod.setPaneOffset("status_inspector_body", 0)
						return nil
					},
				})
			}
			x += widths[ci] + 3
		}
	default:
		colW := (innerW - 3) / 2
		colWR := innerW - 3 - colW
		for pair := 0; pair < 2; pair++ {
			a := cards[pair*2]
			b := cards[pair*2+1]
			pY := len(lines)
			la := renderCardLines(a, colW)
			lb := renderCardLines(b, colWR)
			rowCount := 2
			if height >= 26 {
				rowCount = 3
			}
			for row := 0; row < rowCount; row++ {
				lines = append(lines, ClampLine(FitWidth(la[row], colW)+m.Theme.ScrollRail.Render(div)+FitWidth(lb[row], colWR), innerW))
			}
			ta, tb := a.tab, b.tab
			for ry := 0; ry < rowCount; ry++ {
				hits = append(hits,
					crimeHitSpec{relX: 0, relY: pY + ry, w: colW, cb: func(mod *Model) tea.Cmd {
						mod.StatusModalTab = ta
						mod.setPaneOffset("status_inspector_body", 0)
						return nil
					}},
					crimeHitSpec{relX: colW + 3, relY: pY + ry, w: colWR, cb: func(mod *Model) tea.Cmd {
						mod.StatusModalTab = tb
						mod.setPaneOffset("status_inspector_body", 0)
						return nil
					}},
				)
			}
		}
	}
	lines = append(lines, m.Theme.RuleLine(innerW))

	// Tab selector strip.
	tabLabels := []string{
		pickLang(ru, "[1] All Pillars", "[1] Все столпы"),
		pickLang(ru, "[2] Health & Bio", "[2] Здоровье"),
		pickLang(ru, "[3] Stress & Eq.", "[3] Стресс"),
		pickLang(ru, "[4] Bandwidth", "[4] Нагрузка"),
		pickLang(ru, "[5] Eff. & Care", "[5] Эфф. и уход"),
	}
	if innerW < 76 {
		tabLabels = []string{
			pickLang(ru, "[1] All", "[1] Все"),
			pickLang(ru, "[2] HP", "[2] Зд."),
			pickLang(ru, "[3] Stress", "[3] Стр."),
			pickLang(ru, "[4] BW", "[4] Наг."),
			pickLang(ru, "[5] Care", "[5] Уход"),
		}
	}
	tabY := len(lines)
	tx := 0
	var tabParts []string
	for i, tl := range tabLabels {
		st := m.Theme.TabIdle
		if i == m.StatusModalTab {
			st = m.Theme.TabActive
		}
		tabParts = append(tabParts, st.Render(tl))
		tw := ansi.StringWidth(tl)
		idxCopy := i
		if tx < innerW {
			hits = append(hits, crimeHitSpec{
				relX: tx, relY: tabY, w: tw,
				cb: func(mod *Model) tea.Cmd {
					mod.StatusModalTab = idxCopy
					mod.StatusModalCursor = 0
					mod.setPaneOffset("status_inspector_body", 0)
					return nil
				},
			})
		}
		tx += tw + 1
	}
	lines = append(lines, ClampLine(strings.Join(tabParts, " "), innerW), m.Theme.RuleLine(innerW))

	// Body viewport.
	overhead := len(lines) + 2 // rule + footer inside box
	paneH := maxInt(fm.MaxBodyH-overhead, 6)
	buildBody := func(w int) ([]string, []PaneHit) {
		var b []string
		var pHits []PaneHit
		switch m.StatusModalTab {
		case 0:
			b = append(b, m.renderAllPillarsOverview(w, &pHits, vs, hud)...)
		case 1:
			b = append(b, m.renderHealthPillar(w, vs)...)
		case 2:
			b = append(b, m.renderStressPillar(w, vs)...)
		case 3:
			b = append(b, m.renderBandwidthPillar(w, vs)...)
		case 4:
			b = append(b, m.renderEfficiencyPillar(w, &pHits, vs)...)
		}
		return b, pHits
	}
	bodyLines, pHits := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, pHits = buildBody(innerW - 1)
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "status_inspector_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     pHits,
		Offset:   m.paneOffset("status_inspector_body"),
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("status_inspector_body", actOff)
	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	lines = append(lines, m.Theme.RuleLine(innerW))

	footRelY := len(lines)
	footLeft := pickLang(ru, "[1-5 / <-/->: Tabs] [Up/Down: Scroll] [Tab: Dock]", "[1-5 / <-/->: Вкладки] [Вверх/Вниз] [Tab: В док]")
	cw := ansi.StringWidth(closeBtn)
	lines = append(lines, joinLeftRightOpt(
		m.Theme.Footer.Render(TruncateTail(footLeft, maxInt(innerW-cw-2, 10), m.Theme.ASCII)),
		m.Theme.Muted.Render(closeBtn),
		innerW,
		m.Theme.ASCII,
	))
	hits = append(hits, crimeHitSpec{
		relX: maxInt(innerW-cw, 0), relY: footRelY, w: cw,
		cb: func(mod *Model) tea.Cmd { return mod.closeModal("status_inspector") },
	})

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, false, m.Theme)
	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("status_inspector_body", startX, startY+paneRelY, minInt(startX+innerW-1, width-1), minInt(startY+paneRelY+paneH-1, height-1), maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return m.Theme.ClampFrame(placed, width, height)
}

func (m *Model) renderVitalDriversSection(w int, title string, drivers []sim.VitalDriverView, limit int, suffix string) []string {
	ru := m.Lang == "ru"
	out := []string{m.Theme.SectionHeader.Render(TruncateTail(title, w, m.Theme.ASCII))}
	if len(drivers) == 0 {
		out = append(out, "  "+m.Theme.Muted.Render(pickLang(ru, "No active ongoing drivers.", "Активных факторов нет.")))
		return out
	}
	n := len(drivers)
	if limit > 0 && n > limit {
		n = limit
	}
	for i := 0; i < n; i++ {
		d := drivers[i]
		st := m.Theme.Value
		switch d.Severity {
		case "positive":
			st = m.Theme.Positive
		case "warning":
			st = m.Theme.Warning
		case "negative":
			st = m.Theme.Negative
		}
		var deltaTxt string
		switch d.Unit {
		case "bw":
			deltaTxt = fmt.Sprintf("%+.0f %s", d.Delta, pickLang(ru, "BW", "нагр"))
		case "mult":
			if d.DriverKey == "hp_wear_mult" || d.DriverKey == "eff_base" {
				deltaTxt = fmt.Sprintf("%.2fx", d.Delta)
			} else {
				deltaTxt = fmt.Sprintf("%+.0f%%", d.Delta*100)
			}
		default:
			deltaTxt = fmt.Sprintf("%+.2f%s", d.Delta, suffix)
		}
		out = append(out, st.Render(FitWidth(joinLeftRightOpt("  "+d.Label, deltaTxt, w, m.Theme.ASCII), w)))
	}
	return out
}

func (m *Model) renderVitalModifiersSection(w int, title string, mods []sim.VitalModRow) []string {
	if len(mods) == 0 {
		return nil
	}
	out := []string{"", m.Theme.SectionHeader.Render(TruncateTail(title, w, m.Theme.ASCII))}
	for _, mod := range mods {
		valTxt := fmt.Sprintf("%+.1f", mod.Value)
		if mod.Op == kernel.ModMul {
			valTxt = fmt.Sprintf("%+.0f%%", mod.Value*100)
		}
		lbl := mod.SourceText
		if mod.ExpiresText != "" {
			lbl += " (" + mod.ExpiresText + ")"
		}
		st := m.Theme.Positive
		if mod.Value < 0 {
			st = m.Theme.Negative
		}
		out = append(out, st.Render(FitWidth(joinLeftRightOpt("  "+lbl, valTxt, w, m.Theme.ASCII), w)))
	}
	return out
}

func (m *Model) renderVitalRemediationsSection(w int, pHits *[]PaneHit, rems []sim.VitalRemediationAction, interactiveCursor bool) []string {
	ru := m.Lang == "ru"
	out := []string{"", m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "1-Click Remediations (Enter / Click)", "Быстрые меры (Enter / Клик)"), w, m.Theme.ASCII))}
	if len(rems) == 0 {
		out = append(out, "  "+m.Theme.Muted.Render(pickLang(ru, "No corrective actions currently needed.", "Сейчас экстренные меры не требуются.")))
		return out
	}
	for i, rem := range rems {
		prefix := "  "
		st := m.Theme.Positive
		if interactiveCursor && i == m.StatusModalCursor {
			prefix = "> "
			st = m.Theme.Selected
		} else if !rem.Available {
			st = m.Theme.Locked
		}
		right := pickLang(ru, "[Preview]", "[Предпросм.]")
		if !rem.Available && rem.Reason != "" {
			right = TruncateTail("["+rem.Reason+"]", maxInt(w/3, 14), m.Theme.ASCII)
		}
		yIdx := len(out)
		hotLbl := fmt.Sprintf("%d", i+1)
		if i < 6 {
			hotLbl = string(rune('A' + i))
		}
		out = append(out, st.Render(FitWidth(joinLeftRightOpt(fmt.Sprintf("%s[%s] %s", prefix, hotLbl, rem.Label), right, w, m.Theme.ASCII), w)))
		if rem.Subtitle != "" {
			for _, wl := range WrapPlain("    "+rem.Subtitle, w) {
				out = append(out, m.Theme.Muted.Render(FitWidth(wl, w)))
			}
		}
		yEnd := len(out) - 1
		rCopy := rem
		idxCopy := i
		for ly := yIdx; ly <= yEnd; ly++ {
			*pHits = append(*pHits, PaneHit{
				LineIdx: ly, X1: 0, X2: w - 1,
				Target: func(mod *Model) tea.Cmd {
					mod.StatusModalCursor = idxCopy
					return mod.executeStatusRemediation(rCopy)
				},
			})
		}
	}
	return out
}

func (m *Model) renderWorkPromoSection(w int, vs sim.VitalStatusBreakdownView) []string {
	ru := m.Lang == "ru"
	out := []string{m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "Work & Promotion Odds", "Работа и шанс повышения"), w, m.Theme.ASCII))}
	if !vs.Employed {
		out = append(out, "  "+m.Theme.Muted.Render(pickLang(ru, "Not currently employed in a salaried role.", "Сейчас нет постоянной работы по найму.")))
		return out
	}
	roleVal := vs.CareerRoleText
	if vs.NextCareerText != "" {
		roleVal += " -> " + vs.NextCareerText
	}
	out = append(out, RenderWrappedKV(pickLang(ru, "Role:", "Должность:"), roleVal, w, m.Theme.Label, m.Theme.Value)...)
	promoSt := m.Theme.Value
	if vs.PromotionEligible && vs.PromotionOdds >= 0.40 {
		promoSt = m.Theme.Positive
	} else if !vs.PromotionEligible || vs.EfficiencyMult < 0.85 {
		promoSt = m.Theme.Warning
	}
	promoTxt := fmt.Sprintf("%.0f%% (%s) · %s %.0f%% · %s %s",
		vs.PromotionOdds*100, vs.PromotionStatusText,
		pickLang(ru, "Perf", "Продуктивн."), vs.CareerPerformance,
		pickLang(ru, "Tenure", "Стаж"), sim.FormatHumanDuration(vs.CareerTenureMonths, m.Lang))
	out = append(out, WrapStyledLines("  "+promoTxt, w, promoSt)...)
	return out
}

func (m *Model) renderAllPillarsOverview(w int, pHits *[]PaneHit, vs sim.VitalStatusBreakdownView, _ sim.HUDView) []string {
	ru := m.Lang == "ru"
	var out []string
	out = append(out, m.renderWorkPromoSection(w, vs)...)
	out = append(out, "")
	perMo := pickLang(ru, "/mo", "/мес.")
	out = append(out, m.renderVitalDriversSection(w, pickLang(ru, "Top Health Drivers", "Главные факторы здоровья"), vs.HealthDrivers, 4, perMo)...)
	out = append(out, "")
	out = append(out, m.renderVitalDriversSection(w, pickLang(ru, "Top Stress Drivers", "Главные факторы стресса"), vs.StressDrivers, 4, "")...)
	out = append(out, "")
	out = append(out, m.renderVitalDriversSection(w, pickLang(ru, "Top Bandwidth Load", "Основные нагрузки BW"), vs.BWDrivers, 4, "")...)
	if len(vs.Conditions) > 0 || len(vs.RecentShocks) > 0 {
		out = append(out, "", m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "Active Conditions & Recent Shocks", "Состояния и недавние шоки"), w, m.Theme.ASCII)))
		for _, c := range vs.Conditions {
			st := m.Theme.Warning
			if c.Managed {
				st = m.Theme.Badge
			}
			out = append(out, WrapStyledLines("  • "+c.Label+" — "+c.Detail, w, st)...)
		}
		maxS := minInt(len(vs.RecentShocks), 3)
		for i := 0; i < maxS; i++ {
			sh := vs.RecentShocks[i]
			out = append(out, WrapStyledLines(fmt.Sprintf("  • %s: %s", sh.Date, sh.Text), w, m.Theme.Muted)...)
		}
	}
	out = append(out, m.renderVitalRemediationsSection(w, pHits, vs.Remediations, true)...)
	return out
}

func (m *Model) renderHealthPillar(w int, vs sim.VitalStatusBreakdownView) []string {
	ru := m.Lang == "ru"
	perMo := pickLang(ru, "/mo", "/мес.")
	out := []string{
		m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "Health & Effective Biological Age", "Здоровье и биологический возраст"), w, m.Theme.ASCII)),
	}
	out = append(out, RenderWrappedKV(pickLang(ru, "Health:", "Здоровье:"),
		fmt.Sprintf("%.1f (%s %.1f) · %+.2f%s", vs.HealthEffective, pickLang(ru, "base", "база"), vs.HealthBase, vs.HealthNetMonthly, perMo),
		w, m.Theme.Label, m.Theme.Value)...)
	bioExpr := fmt.Sprintf("%.1f = %d + %+.1f (bio) + %+.1f (habits) + %+.1f (chronics)",
		vs.EffectiveBioAge, vs.AgeYears, vs.BioAgeOffsetYears, vs.HabitBioAgeYears, vs.ChronicBioAgeYears)
	if ru {
		bioExpr = fmt.Sprintf("%.1f = %d + %+.1f (био) + %+.1f (прив.) + %+.1f (хрон.)",
			vs.EffectiveBioAge, vs.AgeYears, vs.BioAgeOffsetYears, vs.HabitBioAgeYears, vs.ChronicBioAgeYears)
	}
	out = append(out, RenderWrappedKV(pickLang(ru, "Bio-Age:", "Биовозраст:"), bioExpr, w, m.Theme.Label, m.Theme.Badge)...)
	out = append(out, RenderWrappedKV(pickLang(ru, "Healthcare:", "Медицина:"),
		fmt.Sprintf("%s · %s x%.2f", vs.HealthRegimeText, pickLang(ru, "Physique wear", "Износ тела"), vs.PhysiqueWearMult),
		w, m.Theme.Label, m.Theme.Value)...)
	if vs.HasHomeMedicalMonitor {
		out = append(out, WrapStyledLines("  "+pickLang(ru,
			"Home Medical Monitor active: acute illness mitigation & screening fidelity improved.",
			"Домашний меднабор активен: снижает тяжесть острых болезней и повышает точность скрининга."), w, m.Theme.Positive)...)
	}
	out = append(out, "")
	out = append(out, m.renderVitalDriversSection(w, pickLang(ru, "Ongoing Monthly Health Drivers", "Помесячные факторы здоровья"), vs.HealthDrivers, 0, perMo)...)
	out = append(out, m.renderVitalModifiersSection(w, pickLang(ru, "Active Health Modifiers", "Активные модификаторы здоровья"), vs.HealthModifiers)...)
	return out
}

func (m *Model) renderStressPillar(w int, vs sim.VitalStatusBreakdownView) []string {
	ru := m.Lang == "ru"
	out := []string{
		m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "Stress Equilibrium & Resilience", "Равновесие стресса и устойчивость"), w, m.Theme.ASCII)),
	}
	out = append(out, RenderWrappedKV(pickLang(ru, "Stress -> Equil.:", "Стресс -> Равн.:"),
		fmt.Sprintf("%.1f (%s %.1f) -> %.1f", vs.StressEffective, pickLang(ru, "base", "база"), vs.StressBase, vs.StressEquilibrium),
		w, m.Theme.Label, m.Theme.Value)...)
	zeroClean := func(v float64) float64 {
		if v > -0.05 && v < 0.05 {
			return 0
		}
		return v
	}
	perMoUnit := pickLang(ru, "/m", "/мес.")
	out = append(out, RenderWrappedKV(pickLang(ru, "Decomp:", "Состав:"),
		fmt.Sprintf("%s %.1f + %s %.1f · %s %.1f (-%.0f%%) · %s %.1f%s",
			pickLang(ru, "Ambient", "Фон"), vs.WorkLifeAmbient,
			pickLang(ru, "Floor", "Порог"), vs.NonSuppressibleFloor,
			pickLang(ru, "Social", "Соц."), zeroClean(vs.SocialBuffer), vs.PassiveAttenPct,
			pickLang(ru, "Items", "Вещи"), zeroClean(vs.ItemStressOffset), perMoUnit),
		w, m.Theme.Label, m.Theme.Muted)...)
	out = append(out, RenderWrappedKV(pickLang(ru, "Willpower:", "Сила воли:"),
		fmt.Sprintf("%s x%.2f · %s x%.2f · %s %.0f%%",
			pickLang(ru, "Gain", "Набор"), vs.StressGainMult,
			pickLang(ru, "Recovery", "Восст."), vs.StressRecoverMult,
			pickLang(ru, "Crisis Adapt", "Адапт."), vs.CrisisAdaptation*100),
		w, m.Theme.Label, m.Theme.Badge)...)
	if len(vs.CopingTraitsText) > 0 {
		out = append(out, RenderWrappedKV(pickLang(ru, "Coping:", "Копинг:"), strings.Join(vs.CopingTraitsText, ", "), w, m.Theme.Label, m.Theme.Value)...)
	}

	out = append(out, "", m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "Stress Break Thresholds (55 / 78 / 95)", "Пороги срыва стресса (55 / 78 / 95)"), w, m.Theme.ASCII)))
	tiers := vs.StressBreakTiers
	if len(tiers) == 0 {
		tiers = []sim.VitalStressBreakTier{
			{Tier: 1, Threshold: 55, Title: pickLang(ru, "Mild Break", "Лёгкий срыв")},
			{Tier: 2, Threshold: 78, Title: pickLang(ru, "Moderate Break", "Средний срыв")},
			{Tier: 3, Threshold: 95, Title: pickLang(ru, "Severe Break", "Тяжёлый срыв")},
		}
	}
	for _, tb := range tiers {
		st := m.Theme.Muted
		if tb.ActiveOrNear {
			st = m.Theme.Warning
		}
		if vs.StressEffective >= tb.Threshold {
			st = m.Theme.Negative
		}
		cdTxt := pickLang(ru, "Below threshold", "Ниже порога")
		switch {
		case tb.CooldownMonths > 0:
			cdTxt = fmt.Sprintf("%s %d%s", pickLang(ru, "Cooldown", "Кулдаун"), tb.CooldownMonths, pickLang(ru, "m", "м"))
		case vs.StressEffective >= tb.Threshold:
			cdTxt = pickLang(ru, "TRIGGERED", "СРАБОТАЛ")
		case tb.ActiveOrNear:
			cdTxt = pickLang(ru, "Armed (Near)", "Рядом (готов)")
		}
		out = append(out, st.Render(FitWidth(joinLeftRightOpt(fmt.Sprintf("  T%d (>= %.0f) · %s", tb.Tier, tb.Threshold, tb.Title), cdTxt, w, m.Theme.ASCII), w)))
	}

	if len(vs.ActiveTraumas) > 0 {
		out = append(out, "", m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "Decaying Psychological Traumas", "Затухающие травмы"), w, m.Theme.ASCII)))
		for _, tr := range vs.ActiveTraumas {
			out = append(out, m.Theme.Warning.Render(FitWidth(fmt.Sprintf("  • %s: +%.1f (%d%s · %s %d)", tr.Label, tr.RemainingLoad, tr.RemainingMonths, pickLang(ru, "m", "м"), pickLang(ru, "BW", "Нагр"), tr.BWPenalty), w)))
		}
	}
	if len(vs.ActiveAfterglows) > 0 {
		out = append(out, "", m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "Positive Afterglows", "Позитивное послевкусие"), w, m.Theme.ASCII)))
		for _, ag := range vs.ActiveAfterglows {
			out = append(out, m.Theme.Positive.Render(FitWidth(fmt.Sprintf("  • %s: %+.1f (%d%s)", ag.Label, ag.Delta, ag.RemainingMonths, pickLang(ru, "m", "м")), w)))
		}
	}
	out = append(out, "")
	out = append(out, m.renderVitalDriversSection(w, pickLang(ru, "Active Stressors & Relief", "Источники стресса и защита"), vs.StressDrivers, 0, "")...)
	if len(vs.FloorDrivers) > 0 {
		out = append(out, "")
		out = append(out, m.renderVitalDriversSection(w, pickLang(ru, "Non-Suppressible Floor Contributors", "Неподавляемый базовый порог"), vs.FloorDrivers, 0, "")...)
	}
	out = append(out, m.renderVitalModifiersSection(w, pickLang(ru, "Active Stress Modifiers", "Модификаторы стресса"), vs.StressModifiers)...)
	return out
}

func (m *Model) renderBandwidthPillar(w int, vs sim.VitalStatusBreakdownView) []string {
	ru := m.Lang == "ru"
	headroomTxt := fmt.Sprintf("%+d", vs.BandwidthHeadroom)
	if vs.BandwidthHeadroom < 0 {
		headroomTxt = fmt.Sprintf("%d %s", -vs.BandwidthHeadroom, pickLang(ru, "OVERLOAD", "ПЕРЕГРУЗ"))
	}
	out := []string{
		m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "Cognitive Bandwidth & Burnout Strain", "Когнитивный ресурс (BW) и выгорание"), w, m.Theme.ASCII)),
	}
	out = append(out, RenderWrappedKV(pickLang(ru, "Utilization:", "Использование:"),
		fmt.Sprintf("%d / %d (%s)", vs.BandwidthUsed, vs.BandwidthCap, headroomTxt),
		w, m.Theme.Label, m.Theme.Value)...)
	out = append(out, RenderWrappedKV(pickLang(ru, "Burnout Strain:", "Накопл. штамм:"),
		fmt.Sprintf("%s %d · %s %.1f/m",
			pickLang(ru, "Strain Level", "Уровень штамма"), vs.StrainLevel,
			pickLang(ru, "Overload Stress", "Стресс перегруза"), vs.OverloadStressMonthly),
		w, m.Theme.Label, m.Theme.Warning)...)
	if vs.ChronicBurnout {
		out = append(out, WrapStyledLines("  "+pickLang(ru,
			"CHRONIC BURNOUT ACTIVE: -1.2 HP/mo and severe cognitive efficiency drag until Strain clears.",
			"ХРОНИЧЕСКОЕ ВЫГОРАНИЕ: -1.2 Зд/мес. и падение эффективности до снятия нагрузки."), w, m.Theme.Negative)...)
	}
	if vs.ErgonomicReliefApplied {
		out = append(out, WrapStyledLines("  "+pickLang(ru,
			"Ergonomic workspace gear active: -10% overload strain penalty.",
			"Эргономика рабочего места: снижает штраф перегрузки на 10%."), w, m.Theme.Positive)...)
	}
	out = append(out, "")
	out = append(out, m.renderVitalDriversSection(w, pickLang(ru, "Itemized Bandwidth Consumers", "Потребители когнитивного ресурса"), vs.BWDrivers, 0, "")...)
	return out
}

func (m *Model) renderEfficiencyPillar(w int, pHits *[]PaneHit, vs sim.VitalStatusBreakdownView) []string {
	ru := m.Lang == "ru"
	out := []string{
		m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "Cognitive Efficiency & Career Impact", "Эффективность и влияние на карьеру"), w, m.Theme.ASCII)),
	}
	out = append(out, RenderWrappedKV(pickLang(ru, "Multiplier:", "Множитель:"),
		fmt.Sprintf("%.2fx (%.0f%%)", vs.EfficiencyMult, vs.EfficiencyMult*100),
		w, m.Theme.Label, m.Theme.Badge)...)
	out = append(out, m.renderVitalModifiersSection(w, pickLang(ru, "Active Efficiency Debuffs", "Активные штрафы эффективности"), vs.EfficiencyModifiers)...)
	out = append(out, "")
	out = append(out, m.renderWorkPromoSection(w, vs)...)
	if vs.SocialIsolationMonths > 0 || vs.IsolationWarningText != "" {
		isoMsg := fmt.Sprintf("%d %s", vs.SocialIsolationMonths, pickLang(ru, "months isolated", "мес. изоляции"))
		if vs.IsolationWarningText != "" {
			isoMsg += " — " + vs.IsolationWarningText
		}
		out = append(out, "")
		out = append(out, RenderWrappedKV(pickLang(ru, "Isolation:", "Изоляция:"), isoMsg, w, m.Theme.Label, m.Theme.Warning)...)
	}
	if len(vs.Conditions) > 0 {
		out = append(out, "", m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "Clinical & Somatic Conditions", "Состояния здоровья"), w, m.Theme.ASCII)))
		for _, c := range vs.Conditions {
			out = append(out, WrapStyledLines("  • "+c.Label+" — "+c.Detail, w, m.Theme.Warning)...)
		}
	}
	for _, h := range vs.MentalHealthHints {
		out = append(out, WrapStyledLines("  • "+h, w, m.Theme.Muted)...)
	}
	if len(vs.RecentShocks) > 0 {
		out = append(out, "", m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "Recent Health / Stress Chronicle Shocks", "Недавние потрясения здоровья/стресса"), w, m.Theme.ASCII)))
		for _, sh := range vs.RecentShocks {
			out = append(out, WrapStyledLines(fmt.Sprintf("  • %s — %s", sh.Date, sh.Text), w, m.Theme.Muted)...)
		}
	}
	if vs.ResilienceScore > 0 || len(vs.ReliefHabituation) > 0 {
		out = append(out, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.vitals.resilience_header"), w, m.Theme.ASCII)))
		out = append(out, RenderWrappedKV(m.tr("ui.vitals.resilience_label"),
			fmt.Sprintf("%.0f/100 · %s", vs.ResilienceScore, vs.CopingSummaryText),
			w, m.Theme.Label, m.Theme.Badge)...)
		for _, h := range vs.ReliefHabituation {
			out = append(out, m.Theme.Muted.Render(FitWidth(fmt.Sprintf("  • %s: %.0f%% (load %.1f)", h.Label, h.EffectPct, h.Load), w)))
		}
	}
	if m.client() != nil {
		bm := m.client().QueryCharacterBenchmarks(m.Lang)
		if len(bm.Rows) > 0 {
			out = append(out, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.bench.title"), w, m.Theme.ASCII)))
			cohLbl := m.tr("ui.bench.cohort_short")
			glbLbl := m.tr("ui.bench.global_short")
			for _, r := range bm.Rows {
				line := fmt.Sprintf("  • %s: %s (P%.0f %s · P%.0f %s · P%.0f %s)",
					r.Label, r.ValueText,
					r.CohortPct, cohLbl,
					r.CountryPct, bm.CountryISO3,
					r.GlobalPct, glbLbl)
				out = append(out, m.Theme.Value.Render(FitWidth(line, w)))
			}
		}
	}
	out = append(out, m.renderVitalRemediationsSection(w, pHits, vs.Remediations, true)...)
	return out
}
