package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

// RenderHUD renders the clean 2-line human-readable header + 3-view navigation bar (3 lines total, Y=0..2),
// registering exact mouse click hit-boxes for Play/Pause, Speed pills, Progress Graph, Language, and Tabs.
func (m *Model) RenderHUD(hud sim.HUDView, width int) string {
	compact := width < CompactBreakpointW
	ru := m.Lang == "ru"

	// Line 1 (Y=0): WORLDLINE · Date · Age X (Stage) · City   [▶ Playing] [1x][2x][4x] [Graph] [EN]
	brand := m.Theme.Brand.Render("WORLDLINE")
	ageLabel := fmt.Sprintf("Age %d", hud.AgeYears)
	if ru {
		ageLabel = fmt.Sprintf("%d л.", hud.AgeYears)
	}
	stagePart := ""
	if !compact && hud.LifeStageText != "" {
		stagePart = " (" + hud.LifeStageText + ")"
	}
	left1 := fmt.Sprintf("%s %s · %s%s · %s",
		brand,
		m.Theme.Value.Render(hud.Date),
		m.Theme.Value.Render(ageLabel),
		m.Theme.Muted.Render(stagePart),
		m.Theme.Value.Render(hud.CityName),
	)

	playGlyph := m.Icons.Play
	playTxt := m.tr("ui.hud.playing")
	playStyle := m.Theme.Positive
	if !m.Playing {
		playGlyph = m.Icons.Pause
		playTxt = m.tr("ui.hud.paused")
		playStyle = m.Theme.Warning
	}
	playBtnRaw := fmt.Sprintf("[%s %s]", strings.TrimRight(playGlyph, " "), playTxt)
	if m.IconMode == IconNerd {
		playBtnRaw = fmt.Sprintf("[%s%s]", playGlyph, playTxt)
	}
	if compact {
		playBtnRaw = fmt.Sprintf("[%s]", strings.TrimRight(playGlyph, " "))
	}
	playBtn := playStyle.Render(playBtnRaw)

	// Speed pills [1x][2x][4x].
	speedParts := make([]string, len(speedLabels))
	speedRaws := make([]string, len(speedLabels))
	for i, lbl := range speedLabels {
		raw := "[" + lbl + "]"
		speedRaws[i] = raw
		if i == m.SpeedIdx {
			speedParts[i] = m.Theme.Selected.Render(raw)
		} else {
			speedParts[i] = m.Theme.Muted.Render(raw)
		}
	}
	speedGroup := strings.Join(speedParts, "")

	graphRaw := "[" + m.tr("ui.hud.graph_btn") + "]"
	if compact {
		graphRaw = "[J]"
	}
	graphBtn := m.Theme.Badge.Render(graphRaw)
	langRaw := "[" + strings.ToUpper(m.Lang) + "]"
	langBtn := m.Theme.Badge.Render(langRaw)

	right1 := playBtn + " " + speedGroup + " " + graphBtn + " " + langBtn
	line1 := joinLeftRight(left1, right1, width)

	// Register exact hit-boxes along Y=0 from right edge leftward!
	rightW := ansi.StringWidth(right1)
	rx := width - rightW
	if rx >= 0 {
		pw := ansi.StringWidth(playBtnRaw)
		m.addHit(rx, 0, rx+pw-1, 0, func(mod *Model) tea.Cmd { return mod.TogglePlay() })
		cx := rx + pw + 1
		for i, raw := range speedRaws {
			sw := ansi.StringWidth(raw)
			idx := i
			m.addHit(cx, 0, cx+sw-1, 0, func(mod *Model) tea.Cmd { return mod.SetSpeed(idx) })
			cx += sw
		}
		cx++ // space
		gw := ansi.StringWidth(graphRaw)
		m.addHit(cx, 0, cx+gw-1, 0, func(mod *Model) tea.Cmd {
			mod.OpenJournalGraph()
			return nil
		})
		cx += gw + 1
		lw := ansi.StringWidth(langRaw)
		m.addHit(cx, 0, cx+lw-1, 0, func(mod *Model) tea.Cmd {
			mod.ToggleLang()
			return nil
		})
	}

	// Line 2 (Y=1): Readable vitals with ZERO cryptic acronyms!
	hpLbl := m.tr("hud.hp")
	stLbl := m.tr("hud.stress")
	eduLbl := m.tr("ui.hud.education")
	repLbl := pickLang(ru, "Rep", "Реп.")
	cashLbl := m.tr("hud.cash")
	nwLbl := m.tr("ui.hud.net_worth")

	hpStyle := m.Theme.Positive
	if hud.Health < 40 {
		hpStyle = m.Theme.Negative
	} else if hud.Health < 65 {
		hpStyle = m.Theme.Warning
	}
	stStyle := m.Theme.Positive
	if hud.Stress >= 75 {
		stStyle = m.Theme.Negative
	} else if hud.Stress >= 50 {
		stStyle = m.Theme.Warning
	}
	repStyle := m.Theme.Value
	if hud.Reputation >= 30 {
		repStyle = m.Theme.Positive
	} else if hud.Reputation < -10 {
		repStyle = m.Theme.Negative
	}
	eduStyle := m.Theme.Value
	if hud.Education >= 70 {
		eduStyle = m.Theme.Positive
	} else if hud.Education < 30 {
		eduStyle = m.Theme.Warning
	}
	repPct := (hud.Reputation + 100.0) / 2.0

	type pillSpec struct {
		rendered string
		rawW     int
		onClick  func(*Model) tea.Cmd
	}
	var pills []pillSpec
	if len(m.MinimizedModals) > 0 {
		pausedRaw := fmt.Sprintf("[%s: %d]", m.tr("ui.dock.paused_badge"), len(m.MinimizedModals))
		pills = append(pills, pillSpec{
			rendered: m.Theme.Warning.Render(pausedRaw),
			rawW:     ansi.StringWidth(pausedRaw),
			onClick: func(mod *Model) tea.Cmd {
				mod.ReopenMinimizedModal(0)
				return nil
			},
		})
	}
	compactAuto := width < 96
	switch {
	case hud.AutopilotEnabled && hud.AutopilotPausedReasonKey != "":
		autoRaw := m.tr("ui.hud.auto_pause")
		if compactAuto {
			autoRaw = m.tr("ui.hud.auto_pause_compact")
		}
		pills = append(pills, pillSpec{
			rendered: m.Theme.Warning.Render(autoRaw),
			rawW:     ansi.StringWidth(autoRaw),
			onClick: func(mod *Model) tea.Cmd {
				if mod.Engine != nil && mod.Engine.State != nil && len(mod.Engine.State.PendingInterrupts) > 0 {
					mod.Playing = false
					mod.ShowInterrupt = true
					mod.InterruptCursor = 0
					return nil
				}
				return mod.ResumeAutopilotFromPause()
			},
		})
	case hud.AutopilotEnabled:
		autoRaw := m.tr("ui.hud.auto_pers")
		if compactAuto {
			autoRaw = m.tr("ui.hud.auto_compact")
		} else {
			switch modern.NormalizeAutopilotPreset(hud.AutopilotPreset) {
			case modern.AutopilotPresetPersonality:
			case modern.AutopilotPresetCautious:
				autoRaw = m.tr("ui.hud.auto_caut")
			case modern.AutopilotPresetAmbitious:
				autoRaw = m.tr("ui.hud.auto_amb")
			case modern.AutopilotPresetBalanced:
				autoRaw = m.tr("ui.hud.auto_bal")
			}
		}
		pills = append(pills, pillSpec{
			rendered: m.Theme.Positive.Render(autoRaw),
			rawW:     ansi.StringWidth(autoRaw),
			onClick:  func(mod *Model) tea.Cmd { return mod.ToggleAutopilot() },
		})
	default:
		autoRaw := m.tr("ui.hud.auto_off")
		if compactAuto {
			autoRaw = m.tr("ui.hud.auto_compact")
		}
		pills = append(pills, pillSpec{
			rendered: m.Theme.Muted.Render(autoRaw),
			rawW:     ansi.StringWidth(autoRaw),
			onClick:  func(mod *Model) tea.Cmd { return mod.ToggleAutopilot() },
		})
	}
	if m.IsSandboxMode() {
		sbRaw := pickLang(ru, "[Sandbox]", "[Песочница]")
		pills = append(pills, pillSpec{rendered: m.Theme.Muted.Render(sbRaw), rawW: ansi.StringWidth(sbRaw)})
	}
	if len(m.DecisionQueue) > 0 {
		qRaw := fmt.Sprintf("[%s: %d]", pickLang(ru, "Queue", "Очередь"), len(m.DecisionQueue))
		pills = append(pills, pillSpec{rendered: m.Theme.Badge.Render(qRaw), rawW: ansi.StringWidth(qRaw)})
	}
	if hud.PendingInterrupts > 0 {
		pillTxt := fmt.Sprintf("! %d", hud.PendingInterrupts)
		rend := m.Theme.Critical.Render(pillTxt)
		pills = append(pills, pillSpec{
			rendered: rend,
			rawW:     ansi.StringWidth(rend),
			onClick: func(mod *Model) tea.Cmd {
				mod.Playing = false
				mod.ShowInterrupt = true
				mod.InterruptCursor = 0
				return nil
			},
		})
	}
	if hud.ChronicBurnout {
		t := m.tr("ui.status.burnout")
		pills = append(pills, pillSpec{rendered: m.Theme.Warning.Render(t), rawW: ansi.StringWidth(t)})
	}
	if hud.Bankrupt {
		t := m.tr("ui.status.bankrupt")
		pills = append(pills, pillSpec{rendered: m.Theme.Warning.Render(t), rawW: ansi.StringWidth(t)})
	}
	switch hud.LegalStatus {
	case modern.LegalStatusIncarcerated:
		t := m.tr("ui.status.incarcerated")
		rend := m.Theme.Critical.Render(t)
		pills = append(pills, pillSpec{rendered: rend, rawW: ansi.StringWidth(rend)})
	case modern.LegalStatusIndicted:
		t := m.tr("ui.status.indicted")
		rend := m.Theme.Critical.Render(t)
		pills = append(pills, pillSpec{rendered: rend, rawW: ansi.StringWidth(rend)})
	case modern.LegalStatusUnderAudit:
		t := m.tr("ui.status.audit")
		pills = append(pills, pillSpec{rendered: m.Theme.Warning.Render(t), rawW: ansi.StringWidth(t)})
	}
	pillRendered := make([]string, len(pills))
	for i, p := range pills {
		pillRendered[i] = p.rendered
	}
	right2 := strings.Join(pillRendered, " ")
	avail2 := width
	if right2 != "" {
		avail2 = maxInt(width-ansi.StringWidth(right2)-1, 16)
	}

	buildWideLine2 := func(hpS, eduS, repS, cashS, nwS, sepStr string) string {
		parts := []string{
			fmt.Sprintf("%s%s %s %.0f", m.Icons.Health, m.Theme.Label.Render(hpS), hpStyle.Render(RenderGauge4(hud.Health, m.Theme.ASCII)), hud.Health),
			fmt.Sprintf("%s%s %s %.0f", m.Icons.Stress, m.Theme.Label.Render(stLbl), stStyle.Render(RenderGauge4(hud.Stress, m.Theme.ASCII)), hud.Stress),
			fmt.Sprintf("%s%s %s %.0f", m.Icons.Education, m.Theme.Label.Render(eduS), eduStyle.Render(RenderGauge4(hud.Education, m.Theme.ASCII)), hud.Education),
			fmt.Sprintf("%s%s %s %.0f", m.Icons.Reputation, m.Theme.Label.Render(repS), repStyle.Render(RenderGauge4(repPct, m.Theme.ASCII)), hud.Reputation),
			fmt.Sprintf("%s%s %s", m.Icons.Cash, m.Theme.Label.Render(cashS), m.Theme.Value.Render(m.formatMoney(hud.CashLocal, hud.CashCurrency))),
		}
		if hud.AgeYears >= 18 {
			parts = append(parts, fmt.Sprintf("%s %s", m.Theme.Label.Render(nwS), m.Theme.Positive.Render(m.formatMoney(hud.NetWorthUSD, kernel.ReserveCurrency))))
		}
		return strings.Join(parts, sepStr)
	}

	var left2 string
	if compact {
		eduShort := pickLang(ru, "Edu", "Обр.")
		parts2 := []string{
			fmt.Sprintf("%s %s", m.Theme.Label.Render(hpLbl), hpStyle.Render(fmt.Sprintf("%.0f", hud.Health))),
			fmt.Sprintf("%s %s", m.Theme.Label.Render(stLbl), stStyle.Render(fmt.Sprintf("%.0f", hud.Stress))),
			fmt.Sprintf("%s %s", m.Theme.Label.Render(eduShort), eduStyle.Render(fmt.Sprintf("%.0f", hud.Education))),
			fmt.Sprintf("%s %s", m.Theme.Label.Render(repLbl), repStyle.Render(fmt.Sprintf("%.0f", hud.Reputation))),
			fmt.Sprintf("%s %s", m.Theme.Label.Render(cashLbl), m.Theme.Value.Render(m.formatMoney(hud.CashLocal, hud.CashCurrency))),
		}
		if hud.AgeYears >= 18 {
			parts2 = append(parts2, fmt.Sprintf("%s %s", m.Theme.Label.Render(nwLbl), m.Theme.Positive.Render(m.formatMoney(hud.NetWorthUSD, kernel.ReserveCurrency))))
		}
		left2 = strings.Join(parts2, " ")
	} else {
		repFull := pickLang(ru, "Reputation", "Репутация")
		eduShort := pickLang(ru, "Edu", "Обр.")
		hpShort := pickLang(ru, hpLbl, "Здор.")
		cashShort := pickLang(ru, cashLbl, "Нал.")
		nwShort := pickLang(ru, "NW", "Кап.")
		if width >= 114 {
			if cand := buildWideLine2(hpLbl, eduLbl, repFull, cashLbl, nwLbl, "  "); ansi.StringWidth(cand) <= avail2 {
				left2 = cand
			} else if cand := buildWideLine2(hpLbl, eduLbl, repFull, cashLbl, nwLbl, " "); ansi.StringWidth(cand) <= avail2 {
				left2 = cand
			} else if cand := buildWideLine2(hpShort, eduLbl, repFull, cashShort, nwShort, " "); ansi.StringWidth(cand) <= avail2 {
				left2 = cand
			} else {
				left2 = buildWideLine2(hpShort, eduShort, repFull, cashShort, nwShort, " ")
			}
		} else {
			left2 = buildWideLine2(hpShort, eduShort, repLbl, cashShort, nwShort, " ")
		}
	}
	line2 := joinLeftRight(left2, right2, width)
	// Register exact hit-boxes for clickable HUD Line 2 pills ([Paused: N] and ! N).
	if len(pills) > 0 {
		r2w := ansi.StringWidth(right2)
		px := width - r2w
		for _, p := range pills {
			if p.onClick != nil && px >= 0 {
				m.addHit(px, 1, minInt(px+p.rawW-1, width-1), 1, p.onClick)
			}
			px += p.rawW + 1
		}
	}

	// Line 3 (Y=2): Simplified 3-view navigation bar with clickable hit-boxes!
	activeV := m.normalizedView()
	navDefs := []struct {
		v     topView
		label string
		lock  bool
	}{
		{viewLife, "[1] " + m.Icons.TabLife + m.tr("ui.nav.life"), false},
		{viewCareerMoney, "[2] " + m.Icons.TabMoney + m.tr("ui.nav.career_money"), hud.AgeYears < 18},
		{viewPeopleWorld, "[3] " + m.Icons.TabWorld + m.tr("ui.nav.people_world"), false},
	}
	var tabs []string
	sep := "   "
	if compact {
		sep = "  "
	}
	tx := 0
	for _, nd := range navDefs {
		lbl := nd.label
		if nd.lock {
			lbl += " " + m.Icons.Lock + "(18+)"
		}
		wTab := ansi.StringWidth(lbl)
		targetView := nd.v
		m.addHit(tx, 2, tx+wTab-1, 2, func(mod *Model) tea.Cmd {
			mod.switchTopView(targetView)
			return nil
		})
		switch {
		case nd.v == activeV:
			tabs = append(tabs, m.Theme.TabActive.Render(lbl))
		case nd.lock:
			tabs = append(tabs, m.Theme.Locked.Render(lbl))
		default:
			tabs = append(tabs, m.Theme.TabIdle.Render(lbl))
		}
		tx += wTab + len(sep)
	}
	tabStrip := strings.Join(tabs, sep)
	actionsRaw := m.tr("ui.hub.nav_btn")
	settingsRaw := m.tr("ui.settings.nav_btn")
	if compact {
		actionsRaw = m.tr("ui.hub.nav_btn_compact")
		settingsRaw = m.tr("ui.settings.nav_btn_compact")
	}
	right3 := m.Theme.Badge.Render(actionsRaw) + " " + m.Theme.Muted.Render(settingsRaw)
	line3 := joinLeftRight(tabStrip, right3, width)
	actW := ansi.StringWidth(actionsRaw)
	setW := ansi.StringWidth(settingsRaw)
	right3W := actW + 1 + setW
	if r3x := width - right3W; r3x >= 0 {
		m.addHit(r3x, 2, r3x+actW-1, 2, func(mod *Model) tea.Cmd {
			mod.Playing = false
			mod.OpenActionsHub()
			return nil
		})
		m.addHit(r3x+actW+1, 2, minInt(r3x+actW+setW, width-1), 2, func(mod *Model) tea.Cmd {
			mod.Playing = false
			mod.OpenSettingsModal()
			return nil
		})
	}

	return strings.Join([]string{
		ClampLine(line1, width),
		ClampLine(line2, width),
		ClampLine(line3, width),
	}, "\n")
}

func (m *Model) tr(key string) string {
	return m.Engine.RenderTextRef(m.Lang, kernel.NewTextRef(key, nil))
}

func (m *Model) trParams(key string, params map[string]kernel.ParamValue) string {
	return m.Engine.RenderTextRef(m.Lang, kernel.NewTextRef(key, params))
}

func joinLeftRight(left, right string, width int) string {
	lw := ansi.StringWidth(left)
	rw := ansi.StringWidth(right)
	if rw == 0 {
		return ClampLine(left, width)
	}
	if lw+rw+1 >= width {
		availLeft := width - rw - 1
		if availLeft < 4 {
			return ClampLine(left, width)
		}
		return ansi.Truncate(left, availLeft, "…") + " " + right
	}
	return left + strings.Repeat(" ", width-lw-rw) + right
}
