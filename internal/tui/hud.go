package tui

import (
	"fmt"
	"math"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// RenderHUD renders the clean 2-line human-readable header + 3-view navigation bar (3 lines total, Y=0..2),
// registering exact mouse click hit-boxes for Play/Pause, Speed pills, Progress Graph, Language, and Tabs.
func (m *Model) RenderHUD(hud sim.HUDView, width int) string {
	compact := width < CompactBreakpointW
	ru := m.Lang == "ru"

	// Line 1 (Y=0): BIRTHSEED · Date · Age X (Stage) · City   [▶ Playing] [1x][2x][4x] [Graph] [EN]
	brand := m.Theme.Brand.Render("BIRTHSEED")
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
		if m.IconMode == IconNerd {
			playBtnRaw = fmt.Sprintf("[%s]", playGlyph)
		} else {
			playBtnRaw = fmt.Sprintf("[%s]", strings.TrimRight(playGlyph, " "))
		}
	}
	playBtn := playStyle.Render(playBtnRaw)

	// Speed pills: compact single cycle pill at < 100w, full [1x][2x][4x][8x][16x] at >= 100w.
	var speedParts, speedRaws []string
	var speedIdxs []int
	if compact {
		curIdx := clampInt(m.SpeedIdx, 0, len(speedLabels)-1)
		raw := "[" + speedLabels[curIdx] + "]"
		speedRaws = []string{raw}
		speedParts = []string{m.Theme.Selected.Render(raw)}
		speedIdxs = []int{(curIdx + 1) % len(speedLabels)}
	} else {
		speedParts = make([]string, len(speedLabels))
		speedRaws = make([]string, len(speedLabels))
		speedIdxs = make([]int, len(speedLabels))
		for i, lbl := range speedLabels {
			raw := "[" + lbl + "]"
			speedRaws[i] = raw
			speedIdxs[i] = i
			if i == m.SpeedIdx {
				speedParts[i] = m.Theme.Selected.Render(raw)
			} else {
				speedParts[i] = m.Theme.Muted.Render(raw)
			}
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
			idx := speedIdxs[i]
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

	hpStyle, hpTag := m.Theme.Positive, ""
	if hud.Health < 40 {
		hpStyle, hpTag = m.Theme.Negative, "!"
	} else if hud.Health < 65 {
		hpStyle, hpTag = m.Theme.Warning, "~"
	}
	stStyle, stTag := m.Theme.Positive, ""
	if hud.Stress >= 75 {
		stStyle, stTag = m.Theme.Negative, "!"
	} else if hud.Stress >= 50 {
		stStyle, stTag = m.Theme.Warning, "~"
	}
	repStyle, repTag := m.Theme.Value, ""
	if hud.Reputation >= 30 {
		repStyle = m.Theme.Positive
	} else if hud.Reputation < -10 {
		repStyle, repTag = m.Theme.Negative, "!"
	}
	eduStyle, eduTag := m.Theme.Value, ""
	if hud.Education >= 70 {
		eduStyle = m.Theme.Positive
	} else if hud.Education < 30 {
		eduStyle, eduTag = m.Theme.Warning, "~"
	}
	repPct := (hud.Reputation + 100.0) / 2.0
	deltaArrow := func(diff float64) string {
		if !m.LastDelta.HasData || math.Abs(diff) < 0.5 {
			return ""
		}
		if diff > 0 {
			if m.Theme.ASCII {
				return "^"
			}
			return "▲"
		}
		if m.Theme.ASCII {
			return "v"
		}
		return "▼"
	}
	hpDelta := deltaArrow(m.LastDelta.HealthDiff)
	stDelta := deltaArrow(m.LastDelta.StressDiff)

	bwStyle, bwTag := m.Theme.Value, ""
	if hud.BandwidthCap > 0 {
		if hud.BandwidthUsed > hud.BandwidthCap {
			bwStyle, bwTag = m.Theme.Critical, "!"
		} else if hud.BandwidthUsed*100 >= hud.BandwidthCap*85 {
			bwStyle, bwTag = m.Theme.Warning, "~"
		}
	}

	type pillSpec struct {
		raw        string
		rendered   string
		rawW       int
		priority   int // higher = compress last
		compact    string
		style      lipgloss.Style
		tightStyle lipgloss.Style
		padded     bool
		hasStyle   bool
		onClick    func(*Model) tea.Cmd
	}
	var pills []pillSpec
	addPill := func(raw string, pillStyle, tightStyle lipgloss.Style, priority int, compact string, hasStyle bool, onClick func(*Model) tea.Cmd) {
		rendered := pillStyle.Render(raw)
		pills = append(pills, pillSpec{
			raw:        raw,
			rendered:   rendered,
			rawW:       ansi.StringWidth(rendered),
			priority:   priority,
			compact:    compact,
			style:      pillStyle,
			tightStyle: tightStyle,
			padded:     true,
			hasStyle:   hasStyle,
			onClick:    onClick,
		})
	}
	if len(m.MinimizedModals) > 0 {
		pausedRaw := fmt.Sprintf("[%s: %d]", m.tr("ui.dock.paused_badge"), len(m.MinimizedModals))
		addPill(pausedRaw, m.Theme.PillWarn, m.Theme.Warning, 3, fmt.Sprintf("[%d]", len(m.MinimizedModals)), true, func(mod *Model) tea.Cmd {
			mod.ReopenMinimizedModal(0)
			return nil
		})
	}
	compactAuto := width < 96
	switch {
	case hud.AutopilotEnabled && hud.AutopilotPausedReasonKey != "":
		autoRaw := m.tr("ui.hud.auto_pause")
		if compactAuto {
			autoRaw = m.tr("ui.hud.auto_pause_compact")
		}
		addPill(autoRaw, m.Theme.PillWarn, m.Theme.Warning, 3, m.tr("ui.hud.auto_pause_compact"), true, func(mod *Model) tea.Cmd {
			if len(mod.stateSummary().PendingInterrupts) > 0 {
				mod.Playing = false
				mod.openModal("interrupt")
				mod.InterruptCursor = 0
				mod.clearHits()
				return nil
			}
			return mod.ResumeAutopilotFromPause()
		})
	case hud.AutopilotEnabled:
		autoRaw := m.tr("ui.hud.auto_pers")
		if compactAuto {
			autoRaw = m.tr("ui.hud.auto_on_compact")
		} else {
			switch sim.NormalizeAutopilotPreset(hud.AutopilotPreset) {
			case sim.AutopilotPresetPersonality:
			case sim.AutopilotPresetCautious:
				autoRaw = m.tr("ui.hud.auto_caut")
			case sim.AutopilotPresetAmbitious:
				autoRaw = m.tr("ui.hud.auto_amb")
			case sim.AutopilotPresetBalanced:
				autoRaw = m.tr("ui.hud.auto_bal")
			case sim.AutopilotPresetUnderworld:
				autoRaw = m.tr("ui.hud.auto_underworld")
			}
		}
		addPill(autoRaw, m.Theme.PillOK, m.Theme.Positive, 3, m.tr("ui.hud.auto_on_compact"), true, func(mod *Model) tea.Cmd { return mod.ToggleAutopilot() })
	default:
		autoRaw := m.tr("ui.hud.auto_off")
		if compactAuto {
			autoRaw = m.tr("ui.hud.auto_off_compact")
		}
		addPill(autoRaw, m.Theme.PillMuted, m.Theme.Muted, 2, m.tr("ui.hud.auto_off_compact"), true, func(mod *Model) tea.Cmd { return mod.ToggleAutopilot() })
	}
	if hud.IronmanMode {
		imRaw := "[" + m.tr("ui.ironman.badge") + "]"
		imShort := "[" + m.tr("ui.ironman.badge_short") + "]"
		addPill(imRaw, m.Theme.PillWarn, m.Theme.Warning, 3, imShort, true, nil)
	}
	procs := m.queryActiveProcesses()
	if m.IsSandboxMode() {
		sbRaw := pickLang(ru, "[Sandbox]", "[Песочница]")
		if compact && len(procs) > 0 {
			sbRaw = m.tr("ui.tui.pill_sandbox_short")
		}
		addPill(sbRaw, m.Theme.PillMuted, m.Theme.Muted, 0, m.tr("ui.tui.pill_sandbox_short"), true, nil)
	}
	if len(procs) > 0 {
		cntParam := map[string]kernel.ParamValue{"Count": kernel.IntParam(int64(len(procs)))}
		pRaw := m.trParams("ui.tui.pill_in_progress_full", cntParam)
		pCompact := m.trParams("ui.tui.pill_in_progress_short", cntParam)
		if compact {
			pRaw = pCompact
		} else if len(pills) >= 2 && width <= 122 {
			pRaw = m.trParams("ui.tui.pill_in_progress_mid", cntParam)
		}
		addPill(pRaw, m.Theme.Badge, m.Theme.Badge, 0, pCompact, true, func(mod *Model) tea.Cmd {
			mod.OpenActiveProcessesModal()
			return nil
		})
	}
	if hud.PendingInterrupts > 0 {
		pillTxt := fmt.Sprintf("! %d", hud.PendingInterrupts)
		addPill(pillTxt, m.Theme.PillCrit, m.Theme.Critical, 4, "", false, func(mod *Model) tea.Cmd {
			mod.Playing = false
			mod.openModal("interrupt")
			mod.InterruptCursor = 0
			mod.clearHits()
			return nil
		})
	}
	if hud.ChronicBurnout {
		t := m.tr("ui.status.burnout")
		addPill(t, m.Theme.PillWarn, m.Theme.Warning, 1, pickLang(ru, "BURN", "ВЫГ."), true, func(mod *Model) tea.Cmd { mod.OpenStatusModal(3); return nil })
	}
	if hud.EmergencyHousing {
		t := m.tr("ui.status.emergency")
		addPill(t, m.Theme.PillCrit, m.Theme.Critical, 3, pickLang(ru, "EMRG", "ЧП"), true, func(mod *Model) tea.Cmd { mod.OpenStatusModal(2); return nil })
	}
	if hud.WelfareActive {
		t := m.tr("ui.career.welfare")
		addPill(t, m.Theme.PillOK, m.Theme.Positive, 1, pickLang(ru, "WLFR", "ПОС."), true, func(mod *Model) tea.Cmd { mod.OpenStatusModal(0); return nil })
	}
	if hud.Bankrupt {
		t := m.tr("ui.status.bankrupt")
		addPill(t, m.Theme.PillWarn, m.Theme.Warning, 1, pickLang(ru, "BNKR", "БАНКР"), true, func(mod *Model) tea.Cmd { mod.OpenStatusModal(0); return nil })
	}
	openCrime := func(mod *Model) tea.Cmd { mod.OpenCrimeModal(); return nil }
	switch hud.LegalStatus {
	case sim.LegalStatusIncarcerated:
		incLbl := m.tr("ui.status.incarcerated")
		if hud.IncarceratedUntilTick > hud.Tick {
			incLbl = fmt.Sprintf("%s %d%s", incLbl, int(hud.IncarceratedUntilTick-hud.Tick), m.tr("ui.tui.month_short"))
		}
		addPill(incLbl, m.Theme.PillCrit, m.Theme.Critical, 3, "", false, openCrime)
	case sim.LegalStatusArrested:
		addPill(m.tr("modern.legal.arrested"), m.Theme.PillCrit, m.Theme.Critical, 3, "", false, openCrime)
	case sim.LegalStatusFugitive:
		addPill(m.tr("modern.legal.fugitive"), m.Theme.PillCrit, m.Theme.Critical, 3, "", false, openCrime)
	case sim.LegalStatusParole:
		t := fmt.Sprintf("%s %d%s", m.tr("modern.legal.parole"), maxInt(hud.ParoleMonthsLeft, 0), pickLang(ru, "m", "м"))
		addPill(t, m.Theme.PillWarn, m.Theme.Warning, 2, "", false, openCrime)
	case sim.LegalStatusIndicted:
		addPill(m.tr("ui.status.indicted"), m.Theme.PillCrit, m.Theme.Critical, 3, "", false, openCrime)
	case sim.LegalStatusUnderAudit:
		addPill(m.tr("ui.status.audit"), m.Theme.PillWarn, m.Theme.Warning, 2, "", false, openCrime)
	}
	if chHUD := m.cachedCharacter(); chHUD.ConscriptionStatus == "active" {
		cLbl := m.tr("ui.tui.pill_conscription")
		if chHUD.ConscriptionMonthsLeft > 0 {
			cLbl = fmt.Sprintf("%s %d%s", cLbl, chHUD.ConscriptionMonthsLeft, m.tr("ui.tui.month_short"))
		}
		addPill(cLbl, m.Theme.PillWarn, m.Theme.Warning, 3, m.tr("ui.tui.pill_draft"), true, func(mod *Model) tea.Cmd {
			mod.ActiveTab = TabDesk
			return nil
		})
	}
	if hud.IllicitHeat >= 35 {
		ht := fmt.Sprintf("%s %.0f%%", pickLang(ru, "Heat", "Розыск"), hud.IllicitHeat)
		addPill(ht, m.Theme.PillWarn, m.Theme.Warning, 1, "", false, openCrime)
	}
	if hud.InWitnessProtection {
		wt := pickLang(ru, "WITSEC", "Защита")
		addPill(wt, m.Theme.PillOK, m.Theme.Positive, 2, "", false, openCrime)
	} else if hud.WiretapPct >= 50 {
		wt := fmt.Sprintf("%s %d%%", pickLang(ru, "Wire", "Прослушка"), hud.WiretapPct)
		addPill(wt, m.Theme.PillCrit, m.Theme.Critical, 2, "", false, openCrime)
	}
	openCivic := func(mod *Model) tea.Cmd { mod.OpenCivicModal(); return nil }
	if hud.CivicRung > 0 && hud.CivicTitleText != "" {
		cPill := fmt.Sprintf("%s %.0f%%", hud.CivicTitleText, hud.CivicApproval)
		addPill(cPill, m.Theme.PillOK, m.Theme.Positive, 1, m.trParams("ui.tui.rung_short", map[string]kernel.ParamValue{"Rung": kernel.IntParam(int64(hud.CivicRung))}), true, openCivic)
	} else if hud.CivicCampaignActive {
		cPill := pickLang(ru, "Running", "Выборы")
		addPill(cPill, m.Theme.PillMuted, m.Theme.Badge, 1, "", false, openCivic)
	}
	if hud.OwnSecretsCount > 0 || hud.LeverageCount > 0 || hud.ActiveCovertOps > 0 {
		openSecrets := func(mod *Model) tea.Cmd { mod.OpenSecretsModal(); return nil }
		sPill := fmt.Sprintf("%s %d/%d", pickLang(ru, "Intel", "Тайны"), hud.OwnSecretsCount, hud.LeverageCount)
		stPill := m.Theme.PillMuted
		stTight := m.Theme.Badge
		switch hud.ExposureRiskBand {
		case "imminent":
			stPill = m.Theme.PillCrit
			stTight = m.Theme.Critical
		case "heat":
			stPill = m.Theme.PillWarn
			stTight = m.Theme.Warning
		}
		addPill(sPill, stPill, stTight, 1, pickLang(ru, "INT", "ТН"), true, openSecrets)
	}
	if hud.ActiveDisasterKind != "" && hud.ActiveDisasterMonthsLeft > 0 {
		dt := m.trParams("ui.hud.disaster_pill", map[string]kernel.ParamValue{
			"Kind":   kernel.RefParam(kernel.NewTextRef("modern.hazard."+hud.ActiveDisasterKind, nil)),
			"Months": kernel.IntParam(int64(hud.ActiveDisasterMonthsLeft)),
		})
		addPill(dt, m.Theme.PillCrit, m.Theme.Critical, 2, pickLang(ru, "HAZ", "ЧС"), true, func(mod *Model) tea.Cmd { mod.OpenStatusModal(1); return nil })
	}
	if hud.ClimateTPSMonthsLeft > 0 {
		tp := m.trParams("ui.hud.tps_pill", map[string]kernel.ParamValue{
			"Months": kernel.IntParam(int64(hud.ClimateTPSMonthsLeft)),
		})
		addPill(tp, m.Theme.PillOK, m.Theme.Positive, 1, fmt.Sprintf(pickLang(ru, "TPS%d", "ВЗ%d"), hud.ClimateTPSMonthsLeft), true, func(mod *Model) tea.Cmd { mod.OpenMobilityModal(""); return nil })
	}
	if !hud.BirthRegistered {
		addPill(m.tr("ui.badge.unregistered_birth"), m.Theme.PillWarn, m.Theme.Warning, 1, m.tr("ui.tui.pill_doc"), true, func(mod *Model) tea.Cmd { mod.OpenStatusModal(1); return nil })
	}
	if hud.StatelessCohortID != "" {
		addPill(m.tr("ui.badge.stateless"), m.Theme.PillCrit, m.Theme.Critical, 1, m.tr("ui.tui.pill_stl"), true, func(mod *Model) tea.Cmd { mod.OpenMobilityModal(""); return nil })
	}
	if hud.ActiveWarKind != "" {
		addPill(m.tr("ui.badge.active_war"), m.Theme.PillCrit, m.Theme.Critical, 2, m.tr("ui.tui.pill_war"), true, func(mod *Model) tea.Cmd { mod.OpenStatusModal(1); return nil })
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

	type hudSeg struct {
		text string
		kind string
	}
	joinSegs := func(segs []hudSeg, sepStr string) string {
		parts := make([]string, len(segs))
		for i, sg := range segs {
			parts[i] = sg.text
		}
		return strings.Join(parts, sepStr)
	}

	buildWideLine2 := func(hpS, stS, eduS, repS, cashS, nwS, sepStr string, withAllGauges, withCoreGauges, withBW, withDelta bool) ([]hudSeg, string, string) {
		var segs []hudSeg
		hpSuffix := hpTag
		stSuffix := stTag
		if withDelta {
			hpSuffix += hpDelta
			stSuffix += stDelta
		}
		if withCoreGauges {
			segs = append(segs,
				hudSeg{text: fmt.Sprintf("%s%s %s %s", m.Icons.Health, m.Theme.Label.Render(hpS), hpStyle.Render(RenderGauge4(hud.Health, m.Theme.ASCII)), m.Theme.Value.Render(fmt.Sprintf("%.0f%s", hud.Health, hpSuffix))), kind: "health"},
				hudSeg{text: fmt.Sprintf("%s%s %s %s", m.Icons.Stress, m.Theme.Label.Render(stS), stStyle.Render(RenderGauge4(hud.Stress, m.Theme.ASCII)), m.Theme.Value.Render(fmt.Sprintf("%.0f%s", hud.Stress, stSuffix))), kind: "stress"},
			)
		} else {
			segs = append(segs,
				hudSeg{text: fmt.Sprintf("%s%s %s", m.Icons.Health, m.Theme.Label.Render(hpS), hpStyle.Render(fmt.Sprintf("%.0f%s", hud.Health, hpSuffix))), kind: "health"},
				hudSeg{text: fmt.Sprintf("%s%s %s", m.Icons.Stress, m.Theme.Label.Render(stS), stStyle.Render(fmt.Sprintf("%.0f%s", hud.Stress, stSuffix))), kind: "stress"},
			)
		}
		if withBW && hud.BandwidthCap > 0 {
			bwS := pickLang(ru, "Load", "Нагр")
			segs = append(segs, hudSeg{
				text: fmt.Sprintf("%s %s", m.Theme.Label.Render(bwS), bwStyle.Render(fmt.Sprintf("%d/%d%s", hud.BandwidthUsed, hud.BandwidthCap, bwTag))),
				kind: "bw",
			})
		}
		if withAllGauges {
			segs = append(segs,
				hudSeg{text: fmt.Sprintf("%s%s %s %s", m.Icons.Education, m.Theme.Label.Render(eduS), eduStyle.Render(RenderGauge4(hud.Education, m.Theme.ASCII)), m.Theme.Value.Render(fmt.Sprintf("%.0f%s", hud.Education, eduTag)))},
				hudSeg{text: fmt.Sprintf("%s%s %s %s", m.Icons.Reputation, m.Theme.Label.Render(repS), repStyle.Render(RenderGauge4(repPct, m.Theme.ASCII)), m.Theme.Value.Render(fmt.Sprintf("%.0f%s", hud.Reputation, repTag)))},
			)
		} else {
			segs = append(segs,
				hudSeg{text: fmt.Sprintf("%s%s %s", m.Icons.Education, m.Theme.Label.Render(eduS), eduStyle.Render(fmt.Sprintf("%.0f%s", hud.Education, eduTag)))},
				hudSeg{text: fmt.Sprintf("%s%s %s", m.Icons.Reputation, m.Theme.Label.Render(repS), repStyle.Render(fmt.Sprintf("%.0f%s", hud.Reputation, repTag)))},
			)
		}
		cashPrefix := m.Icons.Cash
		if cashS != "" {
			cashPrefix += m.Theme.Label.Render(cashS) + " "
		}
		segs = append(segs, hudSeg{text: cashPrefix + m.Theme.Value.Render(moneyStr)})
		if hud.AgeYears >= 18 {
			segs = append(segs, hudSeg{text: fmt.Sprintf("%s %s", m.Theme.Label.Render(nwS), m.Theme.Positive.Render(nwStr))})
		}
		return segs, sepStr, joinSegs(segs, sepStr)
	}

	buildCompactLine2 := func(hpS, stS, eduS, repS, cashLblTxt, nwLblTxt string, withBW bool) ([]hudSeg, string, string) {
		segs := []hudSeg{
			{text: fmt.Sprintf("%s %s", m.Theme.Label.Render(hpS), hpStyle.Render(fmt.Sprintf("%.0f%s", hud.Health, hpTag))), kind: "health"},
			{text: fmt.Sprintf("%s %s", m.Theme.Label.Render(stS), stStyle.Render(fmt.Sprintf("%.0f%s", hud.Stress, stTag))), kind: "stress"},
		}
		if withBW && hud.BandwidthCap > 0 {
			bwS := pickLang(ru, "Load", "Нг")
			segs = append(segs, hudSeg{
				text: fmt.Sprintf("%s %s", m.Theme.Label.Render(bwS), bwStyle.Render(fmt.Sprintf("%d/%d%s", hud.BandwidthUsed, hud.BandwidthCap, bwTag))),
				kind: "bw",
			})
		}
		segs = append(segs,
			hudSeg{text: fmt.Sprintf("%s %s", m.Theme.Label.Render(eduS), eduStyle.Render(fmt.Sprintf("%.0f%s", hud.Education, eduTag)))},
			hudSeg{text: fmt.Sprintf("%s %s", m.Theme.Label.Render(repS), repStyle.Render(fmt.Sprintf("%.0f%s", hud.Reputation, repTag)))},
		)
		cashSeg := m.Theme.Value.Render(moneyStr)
		if cashLblTxt != "" {
			cashSeg = m.Theme.Label.Render(cashLblTxt) + " " + cashSeg
		}
		segs = append(segs, hudSeg{text: cashSeg})
		if hud.AgeYears >= 18 {
			nwSeg := m.Theme.Positive.Render(nwStr)
			if nwLblTxt != "" {
				nwSeg = m.Theme.Label.Render(nwLblTxt) + " " + nwSeg
			}
			segs = append(segs, hudSeg{text: nwSeg})
		}
		return segs, " ", joinSegs(segs, " ")
	}

	// Compress low-priority secondary pills cleanly before sacrificing Cash/Net Worth headroom.
	repFull := pickLang(ru, "Reputation", "Репутация")
	repUltra := pickLang(ru, "Rep", "Реп")
	eduShort := pickLang(ru, "Edu", "Обр.")
	eduUltra := pickLang(ru, "Ed", "Об")
	hpShort := pickLang(ru, hpLbl, "Здор.")
	hpShort2 := pickLang(ru, "HP", "Зд.")
	hpUltra := pickLang(ru, "HP", "Зд")
	stShort := pickLang(ru, stLbl, "Стр.")
	stShort2 := pickLang(ru, "ST", "Ст.")
	stUltra := pickLang(ru, "ST", "Ст")
	cashShort := pickLang(ru, cashLbl, "Нал.")
	nwShort := pickLang(ru, "NW", "Кап.")
	selectLeft2 := func() ([]hudSeg, string, string) {
		type line2Cand struct {
			segs []hudSeg
			sep  string
			str  string
		}
		addCand := func(cands []line2Cand, segs []hudSeg, sep, str string) []line2Cand {
			return append(cands, line2Cand{segs: segs, sep: sep, str: str})
		}
		var cands []line2Cand
		if compact {
			for _, withBW := range []bool{true, false} {
				segs, sepS, str := buildCompactLine2(hpLbl, stLbl, eduShort, repLbl, cashLbl, nwLbl, withBW)
				cands = addCand(cands, segs, sepS, str)
				segs, sepS, str = buildCompactLine2(hpLbl, stLbl, eduShort, repLbl, cashShort, nwShort, withBW)
				cands = addCand(cands, segs, sepS, str)
				segs, sepS, str = buildCompactLine2(hpShort, stShort, eduShort, repLbl, cashShort, nwShort, withBW)
				cands = addCand(cands, segs, sepS, str)
			}
			segs, sepS, str := buildCompactLine2(hpShort, stShort, eduShort, repLbl, "", nwShort, false)
			cands = addCand(cands, segs, sepS, str)
			segs, sepS, str = buildCompactLine2(hpUltra, stUltra, eduUltra, repUltra, "", nwShort, false)
			cands = addCand(cands, segs, sepS, str)
			for _, c := range cands {
				if ansi.StringWidth(c.str) <= avail2 {
					return c.segs, c.sep, c.str
				}
			}
			last := cands[len(cands)-1]
			return last.segs, last.sep, last.str
		}
		if width >= 114 {
			deltaModes := []bool{false}
			if hpDelta != "" || stDelta != "" {
				deltaModes = []bool{true, false}
			}
			for _, withDelta := range deltaModes {
				for _, withBW := range []bool{true, false} {
					segs, sepS, str := buildWideLine2(hpLbl, stLbl, eduLbl, repFull, cashLbl, nwLbl, "  ", true, true, withBW, withDelta)
					cands = addCand(cands, segs, sepS, str)
					segs, sepS, str = buildWideLine2(hpLbl, stLbl, eduLbl, repFull, cashLbl, nwLbl, " ", true, true, withBW, withDelta)
					cands = addCand(cands, segs, sepS, str)
					segs, sepS, str = buildWideLine2(hpLbl, stLbl, eduLbl, repFull, cashShort, nwShort, " ", false, true, withBW, withDelta)
					cands = addCand(cands, segs, sepS, str)
					segs, sepS, str = buildWideLine2(hpShort, stShort, eduLbl, repFull, cashShort, nwShort, " ", false, true, withBW, withDelta)
					cands = addCand(cands, segs, sepS, str)
					segs, sepS, str = buildWideLine2(hpShort, stLbl, eduLbl, repFull, cashShort, nwShort, " ", true, true, withBW, withDelta)
					cands = addCand(cands, segs, sepS, str)
					segs, sepS, str = buildWideLine2(hpShort2, stShort2, eduLbl, repFull, cashShort, nwShort, " ", true, true, withBW, withDelta)
					cands = addCand(cands, segs, sepS, str)
					segs, sepS, str = buildWideLine2(hpShort2, stShort2, eduLbl, repFull, cashShort, nwShort, " ", false, true, withBW, withDelta)
					cands = addCand(cands, segs, sepS, str)
				}
			}
			segs, sepS, str := buildWideLine2(hpShort2, stShort2, eduLbl, repFull, "", nwShort, " ", true, true, false, false)
			cands = addCand(cands, segs, sepS, str)
			segs, sepS, str = buildWideLine2(hpShort2, stShort2, eduLbl, repFull, cashShort, nwShort, " ", false, true, false, false)
			cands = addCand(cands, segs, sepS, str)
			segs, sepS, str = buildWideLine2(hpShort2, stShort2, eduLbl, repFull, cashShort, nwShort, " ", false, false, false, false)
			cands = addCand(cands, segs, sepS, str)
			segs, sepS, str = buildWideLine2(hpShort, stShort, eduShort, repFull, cashShort, nwShort, " ", true, true, false, false)
			cands = addCand(cands, segs, sepS, str)
			segs, sepS, str = buildWideLine2(hpShort, stShort, eduShort, repFull, cashShort, nwShort, " ", false, true, false, false)
			cands = addCand(cands, segs, sepS, str)
			segs, sepS, str = buildWideLine2(hpShort, stShort, eduShort, repFull, cashShort, nwShort, " ", false, false, false, false)
			cands = addCand(cands, segs, sepS, str)
		}
		for _, withBW := range []bool{true, false} {
			segs, sepS, str := buildWideLine2(hpShort, stLbl, eduShort, repLbl, cashShort, nwShort, " ", true, true, withBW, false)
			cands = addCand(cands, segs, sepS, str)
			segs, sepS, str = buildWideLine2(hpShort, stShort, eduShort, repLbl, cashShort, nwShort, " ", false, true, withBW, false)
			cands = addCand(cands, segs, sepS, str)
			segs, sepS, str = buildWideLine2(hpShort, stShort, eduShort, repLbl, "", nwShort, " ", false, true, withBW, false)
			cands = addCand(cands, segs, sepS, str)
			segs, sepS, str = buildWideLine2(hpShort2, stShort2, eduShort, repLbl, "", nwShort, " ", false, true, withBW, false)
			cands = addCand(cands, segs, sepS, str)
		}
		segs, sepS, str := buildWideLine2(hpShort, stShort, eduShort, repLbl, cashShort, nwShort, " ", false, false, false, false)
		cands = addCand(cands, segs, sepS, str)
		segs, sepS, str = buildCompactLine2(hpShort, stShort, eduShort, repLbl, cashShort, nwShort, false)
		cands = addCand(cands, segs, sepS, str)
		segs, sepS, str = buildCompactLine2(hpUltra, stUltra, eduUltra, repUltra, "", nwShort, false)
		cands = addCand(cands, segs, sepS, str)
		for _, c := range cands {
			if ansi.StringWidth(c.str) <= avail2 {
				return c.segs, c.sep, c.str
			}
		}
		last := cands[len(cands)-1]
		return last.segs, last.sep, last.str
	}

	leftSegs, leftSep, left2 := selectLeft2()
	if ansi.StringWidth(left2) > avail2 {
		changed := false
		for i := range pills {
			if pills[i].padded {
				pills[i].rendered = pills[i].tightStyle.Render(pills[i].raw)
				pills[i].rawW = ansi.StringWidth(pills[i].rendered)
				pills[i].padded = false
				changed = true
			}
		}
		if changed {
			right2, avail2 = renderRightPills()
			leftSegs, leftSep, left2 = selectLeft2()
		}
	}
	if ansi.StringWidth(left2) > avail2 {
		for maxPri := 0; maxPri <= 2 && ansi.StringWidth(left2) > avail2; maxPri++ {
			changed := false
			for i := range pills {
				if pills[i].priority == maxPri && pills[i].compact != "" && pills[i].hasStyle {
					pills[i].rendered = pills[i].tightStyle.Render(pills[i].compact)
					pills[i].rawW = ansi.StringWidth(pills[i].rendered)
					pills[i].compact = ""
					pills[i].padded = false
					changed = true
				}
			}
			if changed {
				right2, avail2 = renderRightPills()
				leftSegs, leftSep, left2 = selectLeft2()
			}
		}
	}
	line2 := joinLeftRightOpt(left2, right2, width, m.Theme.ASCII)
	// Register clickable hit-boxes for Health, Stress, and Bandwidth on Y=1 to open [W] Vital Status Inspector.
	lx := 0
	sepCols := ansi.StringWidth(leftSep)
	for i, seg := range leftSegs {
		sw := ansi.StringWidth(seg.text)
		if (seg.kind == "health" || seg.kind == "stress" || seg.kind == "bw") && lx < avail2 && sw > 0 {
			x2 := minInt(lx+sw-1, maxInt(avail2-1, 0))
			if x2 >= lx {
				targetTab := 1
				switch seg.kind {
				case "stress":
					targetTab = 2
				case "bw":
					targetTab = 3
				}
				tabCopy := targetTab
				m.addHit(lx, 1, x2, 1, func(mod *Model) tea.Cmd {
					mod.OpenStatusModal(tabCopy)
					return nil
				})
			}
		}
		if i+1 < len(leftSegs) {
			lx += sw + sepCols
		}
	}
	// Register exact hit-boxes for clickable HUD Line 2 pills ([Paused: N], [Auto], [Queue: N], ! N).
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

	// Line 3 (Y=2): Simplified 3-view navigation bar with UIVisibilityDTO + green unlock dots (UP-15, UP-46)!
	vis := m.queryUIVisibility()
	lifeNew := hasAnyPanelKey(vis.NewUnlocks, sim.PanelLifeHealthAdult, sim.PanelLifeHousing, sim.PanelLifeHousingHomestead)
	moneyNew := hasAnyPanelKey(vis.NewUnlocks,
		sim.PanelLifeCareer, sim.PanelLifeEducationUniversity, sim.PanelMoney,
		sim.PanelMoneyCashflow, sim.PanelMoneyBalance, sim.PanelMoneyMarkets,
		sim.PanelMoneyBusinesses, sim.PanelMoneyFO, sim.PanelMoneyPlanners, sim.PanelPeopleItems)
	worldNew := hasAnyPanelKey(vis.NewUnlocks,
		sim.PanelWorldMobility, sim.PanelWorldGeo, sim.PanelWorldRemit,
		sim.PanelPeopleSocialDating, sim.PanelPeopleSocialJointBudget,
		sim.PanelPeopleKinshipParenting, sim.PanelPeopleKinshipElderCare,
		sim.PanelPeopleSecrets, sim.PanelPeopleCrime, sim.PanelPeopleCivic,
		sim.PanelPeopleLegacyEstate, sim.PanelPeopleLegacyRetirement)

	activeV := m.normalizedView()
	navDefs := []struct {
		v      topView
		label  string
		lock   bool
		hasNew bool
	}{
		{viewLife, "[1] " + m.Icons.TabLife + m.tr("ui.nav.life"), false, lifeNew},
		{viewCareerMoney, "[2] " + m.Icons.TabMoney + m.tr("ui.nav.career_money"), !vis.IsAdult, moneyNew},
		{viewPeopleWorld, "[3] " + m.Icons.TabWorld + m.tr("ui.nav.people_world"), false, worldNew},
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
		dotPlain := m.unlockDotPlain(nd.hasNew && !nd.lock)
		wTab := ansi.StringWidth(lbl) + ansi.StringWidth(dotPlain)
		targetView := nd.v
		m.addHit(tx, 2, tx+wTab-1, 2, func(mod *Model) tea.Cmd {
			mod.switchTopView(targetView)
			return nil
		})
		dotStyled := m.unlockDot(nd.hasNew && !nd.lock)
		switch {
		case nd.v == activeV:
			tabs = append(tabs, m.Theme.TabActive.Render(lbl)+dotStyled)
		case nd.lock:
			tabs = append(tabs, m.Theme.Locked.Render(lbl))
		default:
			tabs = append(tabs, m.Theme.TabIdle.Render(lbl)+dotStyled)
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
	line3 := m.Theme.JoinLeftRight(tabStrip, right3, width)
	actW := ansi.StringWidth(actionsRaw)
	setW := ansi.StringWidth(settingsRaw)
	right3W := actW + 1 + setW
	if r3x := width - right3W; r3x >= 0 {
		m.addHit(r3x, 2, r3x+actW-1, 2, func(mod *Model) tea.Cmd {
			mod.OpenActionsHub()
			return nil
		})
		m.addHit(r3x+actW+1, 2, minInt(r3x+actW+setW, width-1), 2, func(mod *Model) tea.Cmd {
			mod.OpenSettingsModal()
			return nil
		})
	}

	return strings.Join([]string{
		m.Theme.PaintChromeLine(ClampLine(line1, width), width),
		m.Theme.PaintChromeLine(ClampLine(line2, width), width),
		m.Theme.PaintChromeLine(ClampLine(line3, width), width),
	}, "\n")
}

func (m *Model) tr(key string) string {
	return m.client().RenderTextRef(m.Lang, kernel.NewTextRef(key, nil))
}

func (m *Model) trParams(key string, params map[string]kernel.ParamValue) string {
	return m.client().RenderTextRef(m.Lang, kernel.NewTextRef(key, params))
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
