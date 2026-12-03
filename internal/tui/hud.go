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

	var parts2 []string
	if compact {
		eduShort := pickLang(ru, "Edu", "Обр.")
		parts2 = []string{
			fmt.Sprintf("%s %s", m.Theme.Label.Render(hpLbl), hpStyle.Render(fmt.Sprintf("%.0f", hud.Health))),
			fmt.Sprintf("%s %s", m.Theme.Label.Render(stLbl), stStyle.Render(fmt.Sprintf("%.0f", hud.Stress))),
			fmt.Sprintf("%s %s", m.Theme.Label.Render(eduShort), eduStyle.Render(fmt.Sprintf("%.0f", hud.Education))),
			fmt.Sprintf("%s %s", m.Theme.Label.Render(repLbl), repStyle.Render(fmt.Sprintf("%.0f", hud.Reputation))),
			fmt.Sprintf("%s %s", m.Theme.Label.Render(cashLbl), m.Theme.Value.Render(sim.FormatHumanMoney(hud.CashLocal, hud.CashSymbol))),
		}
		if hud.AgeYears >= 18 {
			parts2 = append(parts2, fmt.Sprintf("%s %s", m.Theme.Label.Render(nwLbl), m.Theme.Positive.Render(sim.FormatHumanMoney(hud.NetWorthUSD, "$"))))
		}
	} else {
		hpShown := hpLbl
		eduShown := eduLbl
		cashShown := cashLbl
		nwShown := nwLbl
		if width < 114 {
			eduShown = pickLang(ru, "Edu", "Обр.")
			if ru {
				hpShown = "Здор."
				cashShown = "Нал."
				nwShown = "Кап."
			}
		}
		parts2 = []string{
			fmt.Sprintf("%s%s %s %.0f", m.Icons.Health, m.Theme.Label.Render(hpShown), hpStyle.Render(RenderGauge4(hud.Health, m.Theme.ASCII)), hud.Health),
			fmt.Sprintf("%s%s %s %.0f", m.Icons.Stress, m.Theme.Label.Render(stLbl), stStyle.Render(RenderGauge4(hud.Stress, m.Theme.ASCII)), hud.Stress),
			fmt.Sprintf("%s%s %s %.0f", m.Icons.Education, m.Theme.Label.Render(eduShown), eduStyle.Render(RenderGauge4(hud.Education, m.Theme.ASCII)), hud.Education),
			fmt.Sprintf("%s %s %.0f", m.Theme.Label.Render(repLbl), repStyle.Render(RenderGauge4(repPct, m.Theme.ASCII)), hud.Reputation),
			fmt.Sprintf("%s%s %s", m.Icons.Cash, m.Theme.Label.Render(cashShown), m.Theme.Value.Render(sim.FormatHumanMoney(hud.CashLocal, hud.CashSymbol))),
		}
		if hud.AgeYears >= 18 {
			parts2 = append(parts2, fmt.Sprintf("%s %s", m.Theme.Label.Render(nwShown), m.Theme.Positive.Render(sim.FormatHumanMoney(hud.NetWorthUSD, "$"))))
		}
	}

	var pills []string
	if m.IsSandboxMode() {
		pills = append(pills, m.Theme.Muted.Render(pickLang(ru, "[Sandbox]", "[Песочница]")))
	}
	if len(m.DecisionQueue) > 0 {
		qTxt := fmt.Sprintf("%s: %d", pickLang(ru, "Queue", "Очередь"), len(m.DecisionQueue))
		pills = append(pills, m.Theme.Badge.Render("["+qTxt+"]"))
	}
	if hud.PendingInterrupts > 0 {
		pillTxt := fmt.Sprintf("! %d", hud.PendingInterrupts)
		pills = append(pills, m.Theme.Critical.Render(pillTxt))
	}
	if hud.ChronicBurnout {
		pills = append(pills, m.Theme.Warning.Render(m.tr("ui.status.burnout")))
	}
	if hud.Bankrupt {
		pills = append(pills, m.Theme.Warning.Render(m.tr("ui.status.bankrupt")))
	}
	switch hud.LegalStatus {
	case modern.LegalStatusIncarcerated:
		pills = append(pills, m.Theme.Critical.Render(m.tr("ui.status.incarcerated")))
	case modern.LegalStatusIndicted:
		pills = append(pills, m.Theme.Critical.Render(m.tr("ui.status.indicted")))
	case modern.LegalStatusUnderAudit:
		pills = append(pills, m.Theme.Warning.Render(m.tr("ui.status.audit")))
	}
	sep2 := "  "
	if compact || width < 114 {
		sep2 = " "
	}
	line2 := joinLeftRight(strings.Join(parts2, sep2), strings.Join(pills, " "), width)
	if hud.PendingInterrupts > 0 {
		m.addHit(width-12, 1, width-1, 1, func(mod *Model) tea.Cmd {
			mod.Playing = false
			mod.ShowInterrupt = true
			mod.InterruptCursor = 0
			return nil
		})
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
	line3 := ClampLine(tabStrip, width)

	return strings.Join([]string{
		ClampLine(line1, width),
		ClampLine(line2, width),
		line3,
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
