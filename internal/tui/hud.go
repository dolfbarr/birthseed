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
	if width >= 108 && hud.LifeStageText != "" {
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

	cadLbl := m.tr("ui.hud.cadence_1m")
	if hud.Cadence == kernel.CadenceQuarterly.String() {
		cadLbl = m.tr("ui.hud.cadence_3m")
	} else if hud.Cadence == kernel.CadenceYearly.String() {
		cadLbl = m.tr("ui.hud.cadence_12m")
	}
	cadRaw := "[C:" + cadLbl + "]"
	if compact {
		cadRaw = "[" + cadLbl + "]"
	}
	cadBtn := m.Theme.Badge.Render(cadRaw)

	graphRaw := "[" + m.tr("ui.hud.graph_btn") + "]"
	if compact {
		graphRaw = "[J]"
	} else if width < 114 {
		graphRaw = "[" + pickLang(ru, "Graph", "График") + "]"
	}
	graphBtn := m.Theme.Badge.Render(graphRaw)
	langRaw := "[" + strings.ToUpper(m.Lang) + "]"
	langBtn := m.Theme.Badge.Render(langRaw)

	right1 := playBtn + " " + speedGroup + " " + cadBtn + " " + graphBtn + " " + langBtn
	line1 := joinLeftRightOpt(left1, right1, width, m.Theme.ASCII)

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
		cw := ansi.StringWidth(cadRaw)
		m.addHit(cx, 0, cx+cw-1, 0, func(mod *Model) tea.Cmd {
			mod.cycleCadence()
			return nil
		})
		cx += cw + 1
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
		priority int // higher = compress last
		compact  string
		style    lipgloss.Style
		hasStyle bool
		onClick  func(*Model) tea.Cmd
	}
	var pills []pillSpec
	if len(m.MinimizedModals) > 0 {
		pausedRaw := fmt.Sprintf("[%s: %d]", m.tr("ui.dock.paused_badge"), len(m.MinimizedModals))
		pills = append(pills, pillSpec{
			rendered: m.Theme.Warning.Render(pausedRaw),
			rawW:     ansi.StringWidth(pausedRaw),
			priority: 3,
			compact:  fmt.Sprintf("[%d]", len(m.MinimizedModals)),
			style:    m.Theme.Warning,
			hasStyle: true,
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
			priority: 3,
			compact:  m.tr("ui.hud.auto_pause_compact"),
			style:    m.Theme.Warning,
			hasStyle: true,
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
			case modern.AutopilotPresetUnderworld:
				autoRaw = m.tr("ui.hud.auto_underworld")
			}
		}
		pills = append(pills, pillSpec{
			rendered: m.Theme.Positive.Render(autoRaw),
			rawW:     ansi.StringWidth(autoRaw),
			priority: 3,
			compact:  m.tr("ui.hud.auto_compact"),
			style:    m.Theme.Positive,
			hasStyle: true,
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
			priority: 2,
			compact:  m.tr("ui.hud.auto_compact"),
			style:    m.Theme.Muted,
			hasStyle: true,
			onClick:  func(mod *Model) tea.Cmd { return mod.ToggleAutopilot() },
		})
	}
	if m.IsSandboxMode() {
		sbRaw := pickLang(ru, "[Sandbox]", "[Песочница]")
		pills = append(pills, pillSpec{
			rendered: m.Theme.Muted.Render(sbRaw),
			rawW:     ansi.StringWidth(sbRaw),
			priority: 0,
			compact:  pickLang(ru, "[SB]", "[Пс.]"),
			style:    m.Theme.Muted,
			hasStyle: true,
		})
	}
	if len(m.DecisionQueue) > 0 {
		qRaw := fmt.Sprintf("[%s: %d]", pickLang(ru, "Queue", "Очередь"), len(m.DecisionQueue))
		pills = append(pills, pillSpec{
			rendered: m.Theme.Badge.Render(qRaw),
			rawW:     ansi.StringWidth(qRaw),
			priority: 1,
			compact:  fmt.Sprintf("[%s:%d]", pickLang(ru, "Q", "О"), len(m.DecisionQueue)),
			style:    m.Theme.Badge,
			hasStyle: true,
		})
	}
	if hud.PendingInterrupts > 0 {
		pillTxt := fmt.Sprintf("! %d", hud.PendingInterrupts)
		rend := m.Theme.Critical.Render(pillTxt)
		pills = append(pills, pillSpec{
			rendered: rend,
			rawW:     ansi.StringWidth(rend),
			priority: 4,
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
		pills = append(pills, pillSpec{
			rendered: m.Theme.Warning.Render(t),
			rawW:     ansi.StringWidth(t),
			priority: 1,
			compact:  pickLang(ru, "BURN", "ВЫГ."),
			style:    m.Theme.Warning,
			hasStyle: true,
		})
	}
	if hud.EmergencyHousing {
		t := m.tr("ui.status.emergency")
		pills = append(pills, pillSpec{
			rendered: m.Theme.Critical.Render(t),
			rawW:     ansi.StringWidth(t),
			priority: 3,
			compact:  pickLang(ru, "EMRG", "ЧП"),
			style:    m.Theme.Critical,
			hasStyle: true,
		})
	}
	if hud.WelfareActive {
		t := m.tr("ui.career.welfare")
		pills = append(pills, pillSpec{
			rendered: m.Theme.Positive.Render(t),
			rawW:     ansi.StringWidth(t),
			priority: 1,
			compact:  pickLang(ru, "WLFR", "ПОС."),
			style:    m.Theme.Positive,
			hasStyle: true,
		})
	}
	if hud.Bankrupt {
		t := m.tr("ui.status.bankrupt")
		pills = append(pills, pillSpec{
			rendered: m.Theme.Warning.Render(t),
			rawW:     ansi.StringWidth(t),
			priority: 1,
			compact:  pickLang(ru, "BNKR", "БАНКР"),
			style:    m.Theme.Warning,
			hasStyle: true,
		})
	}
	openCrime := func(mod *Model) tea.Cmd { mod.OpenCrimeModal(); return nil }
	switch hud.LegalStatus {
	case modern.LegalStatusIncarcerated:
		t := m.tr("ui.status.incarcerated")
		rend := m.Theme.Critical.Render(t)
		pills = append(pills, pillSpec{rendered: rend, rawW: ansi.StringWidth(rend), priority: 3, onClick: openCrime})
	case modern.LegalStatusArrested:
		t := m.tr("modern.legal.arrested")
		rend := m.Theme.Critical.Render(t)
		pills = append(pills, pillSpec{rendered: rend, rawW: ansi.StringWidth(rend), priority: 3, onClick: openCrime})
	case modern.LegalStatusFugitive:
		t := m.tr("modern.legal.fugitive")
		rend := m.Theme.Critical.Render(t)
		pills = append(pills, pillSpec{rendered: rend, rawW: ansi.StringWidth(rend), priority: 3, onClick: openCrime})
	case modern.LegalStatusParole:
		t := fmt.Sprintf("%s %d%s", m.tr("modern.legal.parole"), maxInt(hud.ParoleMonthsLeft, 0), pickLang(ru, "m", "м"))
		pills = append(pills, pillSpec{rendered: m.Theme.Warning.Render(t), rawW: ansi.StringWidth(t), priority: 2, onClick: openCrime})
	case modern.LegalStatusIndicted:
		t := m.tr("ui.status.indicted")
		rend := m.Theme.Critical.Render(t)
		pills = append(pills, pillSpec{rendered: rend, rawW: ansi.StringWidth(rend), priority: 3, onClick: openCrime})
	case modern.LegalStatusUnderAudit:
		t := m.tr("ui.status.audit")
		pills = append(pills, pillSpec{rendered: m.Theme.Warning.Render(t), rawW: ansi.StringWidth(t), priority: 2, onClick: openCrime})
	}
	if hud.IllicitHeat >= 35 {
		ht := fmt.Sprintf("%s %.0f%%", pickLang(ru, "Heat", "Розыск"), hud.IllicitHeat)
		pills = append(pills, pillSpec{rendered: m.Theme.Warning.Render(ht), rawW: ansi.StringWidth(ht), priority: 1, onClick: openCrime})
	}
	if hud.InWitnessProtection {
		wt := pickLang(ru, "WITSEC", "Защита")
		pills = append(pills, pillSpec{rendered: m.Theme.Positive.Render(wt), rawW: ansi.StringWidth(wt), priority: 2, onClick: openCrime})
	} else if hud.WiretapPct >= 50 {
		wt := fmt.Sprintf("%s %d%%", pickLang(ru, "Wire", "Прослушка"), hud.WiretapPct)
		pills = append(pills, pillSpec{rendered: m.Theme.Critical.Render(wt), rawW: ansi.StringWidth(wt), priority: 2, onClick: openCrime})
	}
	openCivic := func(mod *Model) tea.Cmd { mod.OpenCivicModal(); return nil }
	if hud.CivicRung > 0 && hud.CivicTitleText != "" {
		cPill := fmt.Sprintf("%s %.0f%%", hud.CivicTitleText, hud.CivicApproval)
		pills = append(pills, pillSpec{rendered: m.Theme.Positive.Render(cPill), rawW: ansi.StringWidth(cPill), priority: 1, compact: fmt.Sprintf("R%d", hud.CivicRung), style: m.Theme.Positive, hasStyle: true, onClick: openCivic})
	} else if hud.CivicCampaignActive {
		cPill := pickLang(ru, "Running", "Выборы")
		pills = append(pills, pillSpec{rendered: m.Theme.Badge.Render(cPill), rawW: ansi.StringWidth(cPill), priority: 1, onClick: openCivic})
	}
	if hud.ActiveDisasterKind != "" && hud.ActiveDisasterMonthsLeft > 0 {
		dt := m.trParams("ui.hud.disaster_pill", map[string]kernel.ParamValue{
			"Kind":   kernel.RefParam(kernel.NewTextRef("modern.hazard."+hud.ActiveDisasterKind, nil)),
			"Months": kernel.IntParam(int64(hud.ActiveDisasterMonthsLeft)),
		})
		pills = append(pills, pillSpec{
			rendered: m.Theme.Critical.Render(dt),
			rawW:     ansi.StringWidth(dt),
			priority: 2,
			compact:  pickLang(ru, "HAZ", "ЧС"),
			style:    m.Theme.Critical,
			hasStyle: true,
		})
	}
	if hud.ClimateTPSMonthsLeft > 0 {
		tp := m.trParams("ui.hud.tps_pill", map[string]kernel.ParamValue{
			"Months": kernel.IntParam(int64(hud.ClimateTPSMonthsLeft)),
		})
		pills = append(pills, pillSpec{
			rendered: m.Theme.Positive.Render(tp),
			rawW:     ansi.StringWidth(tp),
			priority: 1,
			compact:  fmt.Sprintf(pickLang(ru, "TPS%d", "ВЗ%d"), hud.ClimateTPSMonthsLeft),
			style:    m.Theme.Positive,
			hasStyle: true,
			onClick:  func(mod *Model) tea.Cmd { mod.OpenMobilityModal(""); return nil },
		})
	}
	renderRightPills := func() (string, int) {
		pillRendered := make([]string, len(pills))
		for i, p := range pills {
			pillRendered[i] = p.rendered
		}
		r := strings.Join(pillRendered, " ")
		av := width
		if r != "" {
			av = maxInt(width-ansi.StringWidth(r)-1, 16)
		}
		return r, av
	}
	right2, avail2 := renderRightPills()

	moneyStr := m.formatMoney(hud.CashLocal, hud.CashCurrency)
	nwStr := m.formatMoney(hud.NetWorthUSD, kernel.ReserveCurrency)

	buildWideLine2 := func(hpS, stS, eduS, repS, cashS, nwS, sepStr string, withAllGauges, withCoreGauges bool) string {
		var parts []string
		if withCoreGauges {
			parts = append(parts,
				fmt.Sprintf("%s%s %s %.0f", m.Icons.Health, m.Theme.Label.Render(hpS), hpStyle.Render(RenderGauge4(hud.Health, m.Theme.ASCII)), hud.Health),
				fmt.Sprintf("%s%s %s %.0f", m.Icons.Stress, m.Theme.Label.Render(stS), stStyle.Render(RenderGauge4(hud.Stress, m.Theme.ASCII)), hud.Stress),
			)
		} else {
			parts = append(parts,
				fmt.Sprintf("%s %s", m.Theme.Label.Render(hpS), hpStyle.Render(fmt.Sprintf("%.0f", hud.Health))),
				fmt.Sprintf("%s %s", m.Theme.Label.Render(stS), stStyle.Render(fmt.Sprintf("%.0f", hud.Stress))),
			)
		}
		if withAllGauges {
			parts = append(parts,
				fmt.Sprintf("%s%s %s %.0f", m.Icons.Education, m.Theme.Label.Render(eduS), eduStyle.Render(RenderGauge4(hud.Education, m.Theme.ASCII)), hud.Education),
				fmt.Sprintf("%s%s %s %.0f", m.Icons.Reputation, m.Theme.Label.Render(repS), repStyle.Render(RenderGauge4(repPct, m.Theme.ASCII)), hud.Reputation),
			)
		} else {
			parts = append(parts,
				fmt.Sprintf("%s %s", m.Theme.Label.Render(eduS), eduStyle.Render(fmt.Sprintf("%.0f", hud.Education))),
				fmt.Sprintf("%s %s", m.Theme.Label.Render(repS), repStyle.Render(fmt.Sprintf("%.0f", hud.Reputation))),
			)
		}
		parts = append(parts, fmt.Sprintf("%s%s %s", m.Icons.Cash, m.Theme.Label.Render(cashS), m.Theme.Value.Render(moneyStr)))
		if hud.AgeYears >= 18 {
			parts = append(parts, fmt.Sprintf("%s %s", m.Theme.Label.Render(nwS), m.Theme.Positive.Render(nwStr)))
		}
		return strings.Join(parts, sepStr)
	}

	buildCompactLine2 := func(hpS, stS string, includeRep bool, cashLblTxt, nwLblTxt string) string {
		eduShort := pickLang(ru, "Edu", "Обр.")
		parts2 := []string{
			fmt.Sprintf("%s %s", m.Theme.Label.Render(hpS), hpStyle.Render(fmt.Sprintf("%.0f", hud.Health))),
			fmt.Sprintf("%s %s", m.Theme.Label.Render(stS), stStyle.Render(fmt.Sprintf("%.0f", hud.Stress))),
			fmt.Sprintf("%s %s", m.Theme.Label.Render(eduShort), eduStyle.Render(fmt.Sprintf("%.0f", hud.Education))),
		}
		if includeRep {
			parts2 = append(parts2, fmt.Sprintf("%s %s", m.Theme.Label.Render(repLbl), repStyle.Render(fmt.Sprintf("%.0f", hud.Reputation))))
		}
		cashSeg := m.Theme.Value.Render(moneyStr)
		if cashLblTxt != "" {
			cashSeg = m.Theme.Label.Render(cashLblTxt) + " " + cashSeg
		}
		parts2 = append(parts2, cashSeg)
		if hud.AgeYears >= 18 {
			nwSeg := m.Theme.Positive.Render(nwStr)
			if nwLblTxt != "" {
				nwSeg = m.Theme.Label.Render(nwLblTxt) + " " + nwSeg
			}
			parts2 = append(parts2, nwSeg)
		}
		return strings.Join(parts2, " ")
	}

	// Compress low-priority secondary pills cleanly before sacrificing Cash/Net Worth headroom.
	var left2 string
	repFull := pickLang(ru, "Reputation", "Репутация")
	eduShort := pickLang(ru, "Edu", "Обр.")
	hpShort := pickLang(ru, hpLbl, "Здор.")
	stShort := pickLang(ru, stLbl, "Стр.")
	cashShort := pickLang(ru, cashLbl, "Нал.")
	nwShort := pickLang(ru, "NW", "Кап.")
	selectLeft2 := func() string {
		if compact {
			if cand := buildCompactLine2(hpLbl, stLbl, true, cashLbl, nwLbl); ansi.StringWidth(cand) <= avail2 {
				return cand
			}
			if cand := buildCompactLine2(hpLbl, stLbl, true, cashShort, nwShort); ansi.StringWidth(cand) <= avail2 {
				return cand
			}
			if cand := buildCompactLine2(hpShort, stShort, true, cashShort, nwShort); ansi.StringWidth(cand) <= avail2 {
				return cand
			}
			if cand := buildCompactLine2(hpShort, stShort, false, cashShort, nwShort); ansi.StringWidth(cand) <= avail2 {
				return cand
			}
			return buildCompactLine2(hpShort, stShort, false, "", nwShort)
		}
		candidates := []string{}
		if width >= 114 {
			candidates = append(candidates,
				buildWideLine2(hpLbl, stLbl, eduLbl, repFull, cashLbl, nwLbl, "  ", true, true),
				buildWideLine2(hpLbl, stLbl, eduLbl, repFull, cashLbl, nwLbl, " ", true, true),
				buildWideLine2(hpShort, stLbl, eduLbl, repFull, cashShort, nwShort, " ", true, true),
				buildWideLine2(hpShort, stLbl, eduShort, repFull, cashShort, nwShort, " ", true, true),
				buildWideLine2(hpShort, stShort, eduShort, repFull, cashShort, nwShort, " ", true, true),
				buildWideLine2(hpShort, stShort, eduShort, repFull, cashShort, nwShort, " ", false, true),
				buildWideLine2(hpShort, stShort, eduShort, repFull, cashShort, nwShort, " ", false, false),
			)
		}
		candidates = append(candidates,
			buildWideLine2(hpShort, stLbl, eduShort, repLbl, cashShort, nwShort, " ", true, true),
			buildWideLine2(hpShort, stShort, eduShort, repLbl, cashShort, nwShort, " ", false, true),
			buildWideLine2(hpShort, stShort, eduShort, repLbl, cashShort, nwShort, " ", false, false),
			buildCompactLine2(hpShort, stShort, true, cashShort, nwShort),
			buildCompactLine2(hpShort, stShort, false, cashShort, nwShort),
		)
		for _, cand := range candidates {
			if ansi.StringWidth(cand) <= avail2 {
				return cand
			}
		}
		return buildCompactLine2(hpShort, stShort, false, "", nwShort)
	}

	left2 = selectLeft2()
	if ansi.StringWidth(left2) > avail2 {
		for maxPri := 0; maxPri <= 2 && ansi.StringWidth(left2) > avail2; maxPri++ {
			changed := false
			for i := range pills {
				if pills[i].priority == maxPri && pills[i].compact != "" && pills[i].hasStyle {
					pills[i].rendered = pills[i].style.Render(pills[i].compact)
					pills[i].rawW = ansi.StringWidth(pills[i].compact)
					pills[i].compact = ""
					changed = true
				}
			}
			if changed {
				right2, avail2 = renderRightPills()
				left2 = selectLeft2()
			}
		}
	}
	line2 := joinLeftRightOpt(left2, right2, width, m.Theme.ASCII)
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
	return joinLeftRightOpt(left, right, width, false)
}

func joinLeftRightOpt(left, right string, width int, ascii bool) string {
	lw := ansi.StringWidth(left)
	rw := ansi.StringWidth(right)
	if rw == 0 {
		return TruncateTail(left, width, ascii)
	}
	if lw+rw+1 >= width {
		availLeft := width - rw - 1
		if availLeft < 4 {
			return TruncateTail(left, width, ascii)
		}
		return TruncateTail(left, availLeft, ascii) + " " + right
	}
	return left + strings.Repeat(" ", width-lw-rw) + right
}
