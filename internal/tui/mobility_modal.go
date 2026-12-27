package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func (m *Model) mobilityAvailableISOs() []string {
	if m.client() == nil {
		return nil
	}
	w := m.client().QueryWorld(m.Lang)
	seen := make(map[string]bool, len(w.Countries)+4)
	out := make([]string, 0, len(w.Countries)+2)
	add := func(iso string) {
		u := strings.ToUpper(strings.TrimSpace(iso))
		if u != "" && !seen[u] {
			seen[u] = true
			out = append(out, u)
		}
	}
	if m.MobilityTargetISO != "" {
		add(m.MobilityTargetISO)
	}
	if m.CityCursor >= 0 && m.CityCursor < len(w.Cities) {
		add(w.Cities[m.CityCursor].CountryISO3)
	}
	for _, ci := range w.Cities {
		add(ci.CountryISO3)
	}
	for _, co := range w.Countries {
		add(co.ISO3)
	}
	return out
}

// OpenMobilityModal opens the v0.14.0 Visas, Languages, Residency & Citizenship modal.
func (m *Model) OpenMobilityModal(targetISO string) {
	m.pauseForModal()
	m.openModal("mobility")
	m.MobilityNotice = ""
	m.MobilityCursor = 0
	iso := strings.ToUpper(strings.TrimSpace(targetISO))
	if iso == "" && m.client() != nil {
		w := m.client().QueryWorld(m.Lang)
		if m.CityCursor >= 0 && m.CityCursor < len(w.Cities) {
			iso = strings.ToUpper(strings.TrimSpace(w.Cities[m.CityCursor].CountryISO3))
		}
	}
	if iso != "" {
		m.MobilityTargetISO = iso
	} else if m.MobilityTargetISO == "" && m.client() != nil {
		ov := m.client().QueryMobilityOverview(m.Lang, "")
		m.MobilityTargetISO = ov.TargetISO3
	}
	m.setPaneOffset("mobility_modal_body", 0)
}

func (m *Model) cycleMobilityTargetCountry(delta int) {
	isos := m.mobilityAvailableISOs()
	if len(isos) <= 1 {
		return
	}
	idx := 0
	for i, iso := range isos {
		if strings.EqualFold(iso, m.MobilityTargetISO) {
			idx = i
			break
		}
	}
	next := (idx + delta + len(isos)) % len(isos)
	m.MobilityTargetISO = isos[next]
	m.MobilityCursor = 0
	m.MobilityNotice = ""
	m.setPaneOffset("mobility_modal_body", 0)
}

type mobilityActionEntry struct {
	env           kernel.CommandEnvelope
	blockedReason string
	closed        bool
	held          bool
}

func (m *Model) mobilityEntries(ov sim.MobilityOverviewDTO) []mobilityActionEntry {
	var out []mobilityActionEntry
	if m.MobilitySection == 0 {
		for _, pw := range ov.Pathways {
			var raw []byte
			if pw.CommandType == sim.CmdApplyNaturalization {
				raw, _ = sim.MarshalPayload(sim.ApplyNaturalizationPayload{TargetISO3: ov.TargetISO3})
			} else {
				raw, _ = sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: ov.TargetISO3, Kind: pw.Kind})
			}
			out = append(out, mobilityActionEntry{
				env:           kernel.CommandEnvelope{Type: pw.CommandType, Payload: raw},
				blockedReason: pw.BlockedReason,
				closed:        pw.IsClosed,
				held:          pw.AlreadyHeld,
			})
		}
		return out
	}
	if ov.ActiveCourseLangID != "" {
		rawStop, _ := sim.MarshalPayload(sim.TakeLanguageCoursePayload{LanguageID: ""})
		out = append(out, mobilityActionEntry{
			env: kernel.CommandEnvelope{Type: sim.CmdTakeLanguageCourse, Payload: rawStop},
		})
	}
	for _, lr := range ov.Languages {
		raw, _ := sim.MarshalPayload(sim.TakeLanguageCoursePayload{LanguageID: lr.LangID})
		out = append(out, mobilityActionEntry{
			env:  kernel.CommandEnvelope{Type: sim.CmdTakeLanguageCourse, Payload: raw},
			held: lr.IsActiveCourse || lr.IsNative || lr.Fluency >= 85.0,
		})
	}
	return out
}

func (m *Model) mobilityRowCount() int {
	if m.client() == nil {
		return 0
	}
	ov := m.client().QueryMobilityOverview(m.Lang, m.MobilityTargetISO)
	if m.MobilitySection == 0 {
		return len(ov.Pathways)
	}
	n := len(ov.Languages)
	if ov.ActiveCourseLangID != "" {
		n++
	}
	return n
}

func (m *Model) handleMobilityModalKey(key string) (tea.Model, tea.Cmd) {
	ru := m.Lang == "ru"
	if m.client() == nil {
		if key == "esc" {
			return m, m.closeModal("mobility")
		}
		return m, nil
	}
	ov := m.client().QueryMobilityOverview(m.Lang, m.MobilityTargetISO)
	entries := m.mobilityEntries(ov)
	rowCount := len(entries)
	if rowCount > 0 {
		m.MobilityCursor = clampInt(m.MobilityCursor, 0, rowCount-1)
	} else {
		m.MobilityCursor = 0
	}

	switch key {
	case "esc":
		return m, m.closeModal("mobility")
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "up", "k":
		if rowCount > 0 {
			m.MobilityCursor = (m.MobilityCursor - 1 + rowCount) % rowCount
			m.MobilityNotice = ""
		}
		return m, nil
	case "down", "j":
		if rowCount > 0 {
			m.MobilityCursor = (m.MobilityCursor + 1) % rowCount
			m.MobilityNotice = ""
		}
		return m, nil
	case "1":
		m.MobilitySection = 0
		m.MobilityCursor = 0
		m.MobilityNotice = ""
		m.setPaneOffset("mobility_modal_body", 0)
		return m, nil
	case "2":
		m.MobilitySection = 1
		m.MobilityCursor = 0
		m.MobilityNotice = ""
		m.setPaneOffset("mobility_modal_body", 0)
		return m, nil
	case "left", "h", "right", "l":
		m.MobilitySection = (m.MobilitySection + 1) % 2
		m.MobilityCursor = 0
		m.MobilityNotice = ""
		m.setPaneOffset("mobility_modal_body", 0)
		return m, nil
	case "[":
		m.cycleMobilityTargetCountry(-1)
		return m, nil
	case "]":
		m.cycleMobilityTargetCountry(1)
		return m, nil
	case "enter":
		if rowCount == 0 {
			return m, nil
		}
		sel := entries[clampInt(m.MobilityCursor, 0, rowCount-1)]
		prev := m.client().Preview(m.Lang, sel.env)
		if !prev.Valid {
			switch {
			case prev.ErrorText != "":
				m.MobilityNotice = prev.ErrorText
			case sel.blockedReason != "":
				m.MobilityNotice = sel.blockedReason
			default:
				m.MobilityNotice = pickLang(ru, "This pathway is currently unavailable.", "Этот вариант сейчас недоступен.")
			}
			return m, nil
		}
		m.popModal("mobility")
		m.MobilityNotice = ""
		return m, m.queuePreview(sel.env)
	}
	return m, nil
}

// RenderMobilityModal renders the interactive v0.14.0 Visas, Languages, Residency & Citizenship modal.
func (m *Model) RenderMobilityModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	ov := sim.MobilityOverviewDTO{}
	if m.client() != nil {
		ov = m.client().QueryMobilityOverview(m.Lang, m.MobilityTargetISO)
		if m.MobilityTargetISO == "" {
			m.MobilityTargetISO = ov.TargetISO3
		}
	}

	compact := height <= 25 || width < 96
	boxW := minInt(width-4, 98)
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
	prevBtn := "[<]"
	nextBtn := "[>]"
	rightHdr := prevBtn + " " + nextBtn + " " + minBtn
	title := m.tr("ui.mobility.title")
	if ov.TargetName != "" && ov.TargetISO3 != "" {
		title = fmt.Sprintf("%s — %s (%s)", title, ov.TargetName, ov.TargetISO3)
	}
	lines := []string{
		joinLeftRightOpt(
			m.Theme.PanelTitle.Render(TruncateTail(title, maxInt(innerW-ansi.StringWidth(rightHdr)-2, 16), m.Theme.ASCII)),
			m.Theme.Muted.Render(prevBtn+" "+nextBtn)+" "+m.Theme.Badge.Render(minBtn),
			innerW,
			m.Theme.ASCII,
		),
	}
	rw := ansi.StringWidth(rightHdr)
	rx := maxInt(innerW-rw, 0)
	pwW := ansi.StringWidth(prevBtn)
	nxW := ansi.StringWidth(nextBtn)
	mnW := ansi.StringWidth(minBtn)
	hits = append(hits,
		hitSpec{relX: rx, relY: 0, w: pwW, cb: func(mod *Model) tea.Cmd { mod.cycleMobilityTargetCountry(-1); return nil }},
		hitSpec{relX: rx + pwW + 1, relY: 0, w: nxW, cb: func(mod *Model) tea.Cmd { mod.cycleMobilityTargetCountry(1); return nil }},
		hitSpec{relX: rx + pwW + 1 + nxW + 1, relY: 0, w: mnW, cb: func(mod *Model) tea.Cmd { mod.MinimizeActiveModal(); return nil }},
	)

	passStr := "—"
	if len(ov.Passports) > 0 {
		passStr = strings.Join(ov.Passports, "/")
	}
	taxStr := ov.TaxResidencyISO3
	if taxStr == "" {
		taxStr = "—"
	}
	if ov.TaxRegimeText != "" {
		taxExtra := ov.TaxRegimeText
		if ov.ExpatTaxMonthsLeft > 0 {
			moLbl := pickLang(ru, "m", "м")
			taxExtra += fmt.Sprintf(" %.0f%%/%d%s", ov.ExpatFlatTaxRate*100, ov.ExpatTaxMonthsLeft, moLbl)
		}
		taxStr += " (" + taxExtra + ")"
	}
	dualStr := pickLang(ru, "No", "Нет")
	if ov.DualAllowed {
		dualStr = pickLang(ru, "Yes", "Да")
	}
	accessTag := pickLang(ru, "Visa Req.", "Нужна виза")
	if ov.IsSameOrBloc {
		accessTag = pickLang(ru, "Free Move", "Свободн. въезд")
	}
	burnoutSeg := ""
	if ov.NomadBurnoutActive {
		burnoutSeg = " · [" + m.tr("ui.world.nomad_burnout_tag") + "]"
	}
	var summary1 string
	if ov.IsCitizen {
		summary1 = m.trParams("ui.mob.citizen_status_line", map[string]kernel.ParamValue{
			"Passports": kernel.StrParam(passStr),
			"Tax":       kernel.StrParam(taxStr),
			"Stay":      kernel.IntParam(int64(ov.PresenceInTarget)),
		})
	} else {
		summary1 = fmt.Sprintf(
			pickLang(ru, "%s: %s · %s: %s · %s: %d/6m · %s: %dm (PR %dm · Cit %dm)",
				"%s: %s · %s: %s · %s: %d/6м · %s: %dм (ПМЖ %dм · Гражд. %dм)"),
			pickLang(ru, "Passports", "Паспорта"), passStr,
			pickLang(ru, "Tax", "Налог"), taxStr,
			pickLang(ru, "12m Stay", "12м в стране"), ov.PresenceInTarget,
			pickLang(ru, "Clocks", "Стаж"), ov.StayMonthsInTarget, ov.PRReqMonths, ov.NatReqMonths,
		)
	}
	lines = append(lines, WrapStyledLines(summary1, innerW, m.Theme.Muted)...)

	visaParts := make([]string, 0, len(ov.ActiveVisas))
	for _, av := range ov.ActiveVisas {
		lbl := fmt.Sprintf("%s:%s", av.CountryISO3, av.KindText)
		if av.PendingAdjudication {
			lbl += pickLang(ru, " (Pending)", " (Рассм.)")
		} else if av.ExpiresInMonths > 0 {
			lbl += fmt.Sprintf(" (%s)", sim.FormatHumanDuration(av.ExpiresInMonths, m.Lang))
		}
		visaParts = append(visaParts, lbl)
	}
	visasLine := pickLang(ru, "None", "Нет")
	if len(visaParts) > 0 {
		visasLine = strings.Join(visaParts, ", ")
	}
	summary2 := fmt.Sprintf("%s%s · %s: %s · %s: %s",
		accessTag,
		burnoutSeg,
		pickLang(ru, "Dual Cit", "Дв. гражд."), dualStr,
		pickLang(ru, "Permits", "Визы"), visasLine,
	)
	lines = append(lines, WrapStyledLines(summary2, innerW, m.Theme.Value)...)
	if ov.ClimateTPSActive && ov.ClimateTPSMonthsLeft > 0 {
		tpsLine := m.trParams("ui.mob.climate_tps_active", map[string]kernel.ParamValue{
			"Country": kernel.StrParam(ov.ClimateTPSOriginISO3),
			"Months":  kernel.IntParam(int64(ov.ClimateTPSMonthsLeft)),
		})
		lines = append(lines, WrapStyledLines(tpsLine, innerW, m.Theme.Positive)...)
	}

	tab0Lbl := pickLang(ru, "[1] Visas & Citizenship", "[1] Визы и гражданство")
	tab1Lbl := pickLang(ru, "[2] Languages & Courses", "[2] Языки и курсы")
	tab0St, tab1St := m.Theme.Muted, m.Theme.Muted
	if m.MobilitySection == 0 {
		tab0St = m.Theme.Badge
	} else {
		tab1St = m.Theme.Badge
	}
	tabLine := ClampLine(tab0St.Render(tab0Lbl)+"   "+tab1St.Render(tab1Lbl), innerW)
	tabRelY := len(lines)
	lines = append(lines, tabLine)
	t0W := ansi.StringWidth(tab0Lbl)
	t1W := ansi.StringWidth(tab1Lbl)
	hits = append(hits,
		hitSpec{relX: 0, relY: tabRelY, w: t0W, cb: func(mod *Model) tea.Cmd {
			mod.MobilitySection = 0
			mod.MobilityCursor = 0
			mod.MobilityNotice = ""
			mod.setPaneOffset("mobility_modal_body", 0)
			return nil
		}},
		hitSpec{relX: t0W + 3, relY: tabRelY, w: t1W, cb: func(mod *Model) tea.Cmd {
			mod.MobilitySection = 1
			mod.MobilityCursor = 0
			mod.MobilityNotice = ""
			mod.setPaneOffset("mobility_modal_body", 0)
			return nil
		}},
	)
	lines = append(lines, m.Theme.RuleLine(innerW))

	buildBody := func(w int) ([]string, []PaneHit, []int) {
		var bl []string
		var ph []PaneHit
		var rowLines []int
		if m.MobilitySection == 0 {
			for i, pw := range ov.Pathways {
				rowLines = append(rowLines, len(bl))
				active := m.MobilityCursor == i
				prefix := "  "
				rowSt := m.Theme.Value
				if pw.IsClosed || (!pw.Eligible && !pw.AlreadyHeld) {
					rowSt = m.Theme.Muted
				}
				if active {
					prefix = "> "
					rowSt = m.Theme.Selected
				}
				costInfo := ""
				if pw.MinCapitalText != "" {
					costInfo = fmt.Sprintf(" (%s · %s %s)", pw.FeeText, pickLang(ru, "Cap", "Кап."), pw.MinCapitalText)
				} else if pw.FeeText != "" && pw.FeeUSD > 0 {
					costInfo = " (" + pw.FeeText + ")"
				}
				badge := pw.OddsText
				var badgeSt lipgloss.Style
				switch {
				case pw.AlreadyHeld:
					badge = pickLang(ru, "[Held]", "[Оформлено]")
					badgeSt = m.Theme.Positive
				case pw.IsClosed:
					badge = pickLang(ru, "[Closed]", "[Закрыта]")
					badgeSt = m.Theme.Warning
				case pw.Eligible:
					if badge == "" {
						badge = pickLang(ru, "[Ready]", "[Доступно]")
					} else {
						badge = "[" + badge + "]"
					}
					badgeSt = m.Theme.Positive
				default:
					if badge == "" {
						badge = pickLang(ru, "[Locked]", "[Закрыто]")
					}
					badgeSt = m.Theme.Warning
				}
				badgeW := minInt(ansi.StringWidth(badge), maxInt(w/3, 12))
				leftW := maxInt(w-badgeW-2, 16)
				leftTxt := TruncateTail(prefix+pw.Name+costInfo, leftW, m.Theme.ASCII)
				line := ClampLine(joinLeftRightOpt(rowSt.Render(leftTxt), badgeSt.Render(TruncateTail(badge, badgeW, m.Theme.ASCII)), w, m.Theme.ASCII), w)
				idxCopy := i
				ph = append(ph, PaneHit{
					LineIdx: len(bl), X1: 0, X2: maxInt(w-1, 0),
					Target: func(mod *Model) tea.Cmd {
						mod.MobilityCursor = idxCopy
						_, cmd := mod.handleMobilityModalKey("enter")
						return cmd
					},
				})
				bl = append(bl, line)
				if active && !pw.Eligible && !pw.AlreadyHeld && pw.BlockedReason != "" {
					bl = append(bl, WrapStyledLines("    "+pw.BlockedReason, w, m.Theme.Muted)...)
				}
			}
			bl = append(bl, "")
			bl = append(bl, WrapStyledLines(m.tr("ui.tip.expat_tax"), w, m.Theme.Muted)...)
			return bl, ph, rowLines
		}

		// Section 1: Languages & Courses.
		rowIdx := 0
		if ov.ActiveCourseLangID != "" {
			rowLines = append(rowLines, len(bl))
			active := m.MobilityCursor == rowIdx
			prefix := "  "
			st := m.Theme.Warning
			if active {
				prefix = "> "
				st = m.Theme.Selected
			}
			lbl := TruncateTail(prefix+pickLang(ru, "Stop Course: ", "Остановить курс: ")+ov.ActiveCourseLangName, maxInt(w-10, 14), m.Theme.ASCII)
			line := ClampLine(joinLeftRightOpt(st.Render(lbl), m.Theme.Muted.Render(pickLang(ru, "-6 BW", "-6 нагр.")), w, m.Theme.ASCII), w)
			idxCopy := rowIdx
			ph = append(ph, PaneHit{
				LineIdx: len(bl), X1: 0, X2: maxInt(w-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.MobilityCursor = idxCopy
					_, cmd := mod.handleMobilityModalKey("enter")
					return cmd
				},
			})
			bl = append(bl, line)
			rowIdx++
		}
		for _, lr := range ov.Languages {
			rowLines = append(rowLines, len(bl))
			active := m.MobilityCursor == rowIdx
			prefix := "  "
			st := m.Theme.Value
			if active {
				prefix = "> "
				st = m.Theme.Selected
			}
			hostMark := ""
			if lr.IsHostPrimary {
				hostMark = " ★"
				if m.Theme.ASCII {
					hostMark = " *"
				}
			}
			leftTxt := fmt.Sprintf("%s%s (%s %.0f%% · %s %.1fx)%s", prefix, lr.Name, lr.CEFR, lr.Fluency, pickLang(ru, "FSI", "Сложн."), lr.FSIDifficulty, hostMark)
			badge := fmt.Sprintf("+%.1f%s · %s", lr.MonthlyGain, pickLang(ru, "/m", "/мес"), lr.TuitionText)
			var badgeSt lipgloss.Style
			switch {
			case lr.IsActiveCourse:
				badge = pickLang(ru, "[Studying]", "[Изучаю]")
				badgeSt = m.Theme.Positive
			case lr.IsNative:
				badge = pickLang(ru, "[Native]", "[Родной]")
				badgeSt = m.Theme.Badge
			case lr.Fluency >= 85.0:
				badge = pickLang(ru, "[C1+ Max]", "[C1+ Макс.]")
				badgeSt = m.Theme.Muted
			default:
				badgeSt = m.Theme.Positive
			}
			badgeW := minInt(ansi.StringWidth(badge), maxInt(w*2/5, 14))
			leftW := maxInt(w-badgeW-2, 16)
			line := ClampLine(joinLeftRightOpt(st.Render(TruncateTail(leftTxt, leftW, m.Theme.ASCII)), badgeSt.Render(TruncateTail(badge, badgeW, m.Theme.ASCII)), w, m.Theme.ASCII), w)
			idxCopy := rowIdx
			ph = append(ph, PaneHit{
				LineIdx: len(bl), X1: 0, X2: maxInt(w-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.MobilityCursor = idxCopy
					_, cmd := mod.handleMobilityModalKey("enter")
					return cmd
				},
			})
			bl = append(bl, line)
			rowIdx++
		}
		bl = append(bl, "")
		bl = append(bl, WrapStyledLines(m.tr("ui.tip.expat_tax"), w, m.Theme.Muted)...)
		return bl, ph, rowLines
	}

	chromeH := len(lines) + 2 + 2*padV + 2
	paneH := minInt(maxInt(height-chromeH-2, 5), 18)
	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}
	reqOff := m.paneOffset("mobility_modal_body")
	if m.MobilityCursor >= 0 && m.MobilityCursor < len(rowLines) {
		rl := rowLines[m.MobilityCursor]
		reqOff = m.ensureCursorVisible("mobility_modal_body", m.MobilitySection*10000+m.MobilityCursor, rl, rl, paneH)
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "mobility_modal_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("mobility_modal_body", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	lines = append(lines, m.Theme.RuleLine(innerW))
	if banner := m.renderNoticeBanner(m.MobilityNotice, innerW); banner != "" {
		lines = append(lines, banner)
	}
	applyBtn := pickLang(ru, "[Enter: Select]", "[Enter: Выбрать]")
	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	rightBtns := applyBtn + " " + closeBtn
	footRelY := len(lines)
	footHint := pickLang(ru, "Up/Down Row · Left/Right Tab · [/] Country · Tab Min", "Вверх/Вниз · Влево/Вправо · [/] Страна · Tab Свернуть")
	footTxt := TruncateTail(footHint, maxInt(innerW-ansi.StringWidth(rightBtns)-2, 12), m.Theme.ASCII)
	lines = append(lines, m.Theme.JoinLeftRight(m.Theme.Footer.Render(footTxt), m.Theme.Positive.Render(applyBtn)+" "+m.Theme.Muted.Render(closeBtn), innerW))
	btnW := ansi.StringWidth(rightBtns)
	aw := ansi.StringWidth(applyBtn)
	cw := ansi.StringWidth(closeBtn)
	rightX := maxInt(innerW-btnW, 0)
	hits = append(hits,
		hitSpec{
			relX: rightX, relY: footRelY, w: aw,
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleMobilityModalKey("enter"); return cmd },
		},
		hitSpec{
			relX: rightX + aw + 1, relY: footRelY, w: cw,
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleMobilityModalKey("esc"); return cmd },
		},
	)

	modal := m.Theme.RenderModalSurface(boxW, padV, padX, false, strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV

	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("mobility_modal_body", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}
