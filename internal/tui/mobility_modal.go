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
		m.MobilityCursor = kit.ClampInt(m.MobilityCursor, 0, rowCount-1)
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
		sel := entries[kit.ClampInt(m.MobilityCursor, 0, rowCount-1)]
		prev := m.client().Preview(m.Lang, sel.env)
		if !prev.Valid {
			switch {
			case prev.ErrorText != "":
				m.MobilityNotice = prev.ErrorText
			case sel.blockedReason != "":
				m.MobilityNotice = sel.blockedReason
			default:
				m.MobilityNotice = kit.PickLang(ru, "This pathway is currently unavailable.", "Этот вариант сейчас недоступен.")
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

	fm := kit.ComputeModalFrame(width, height, 98, 76)
	innerW := fm.InnerW

	var hits []modalHitSpec

	minBtn := m.tr("ui.dock.minimize_btn")
	prevBtn := "[<]"
	nextBtn := "[>]"
	rightHdr := prevBtn + " " + nextBtn + " " + minBtn
	title := m.tr("ui.mobility.title")
	if ov.TargetName != "" && ov.TargetISO3 != "" {
		title = fmt.Sprintf("%s — %s (%s)", title, ov.TargetName, ov.TargetISO3)
	}
	lines := []string{
		m.Theme.JoinLeftRight(
			m.Theme.PanelTitle.Render(TruncateTail(title, max(innerW-ansi.StringWidth(rightHdr)-2, 16), m.Theme.ASCII)),
			m.Theme.Muted.Render(prevBtn+" "+nextBtn)+" "+m.Theme.Badge.Render(minBtn),
			innerW,
		),
	}
	rw := ansi.StringWidth(rightHdr)
	rx := max(innerW-rw, 0)
	pwW := ansi.StringWidth(prevBtn)
	nxW := ansi.StringWidth(nextBtn)
	mnW := ansi.StringWidth(minBtn)
	hits = append(hits,
		modalHitSpec{relX: rx, relY: 0, w: pwW, cb: func(mod *Model) tea.Cmd { mod.cycleMobilityTargetCountry(-1); return nil }},
		modalHitSpec{relX: rx + pwW + 1, relY: 0, w: nxW, cb: func(mod *Model) tea.Cmd { mod.cycleMobilityTargetCountry(1); return nil }},
		modalHitSpec{relX: rx + pwW + 1 + nxW + 1, relY: 0, w: mnW, cb: func(mod *Model) tea.Cmd { mod.MinimizeActiveModal(); return nil }},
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
			moLbl := kit.PickLang(ru, "m", "м")
			taxExtra += fmt.Sprintf(" %.0f%%/%d%s", ov.ExpatFlatTaxRate*100, ov.ExpatTaxMonthsLeft, moLbl)
		}
		taxStr += " (" + taxExtra + ")"
	}
	dualStr := kit.PickLang(ru, "No", "Нет")
	if ov.DualAllowed {
		dualStr = kit.PickLang(ru, "Yes", "Да")
	}
	accessTag := kit.PickLang(ru, "Visa Req.", "Нужна виза")
	if ov.IsSameOrBloc {
		accessTag = kit.PickLang(ru, "Free Move", "Свободн. въезд")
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
			kit.PickLang(ru, "%s: %s · %s: %s · %s: %d/6m · %s: %dm (PR %dm · Cit %dm)",
				"%s: %s · %s: %s · %s: %d/6м · %s: %dм (ПМЖ %dм · Гражд. %dм)"),

			kit.PickLang(ru, "Passports", "Паспорта"), passStr,
			kit.PickLang(ru, "Tax", "Налог"), taxStr,
			kit.PickLang(ru, "12m Stay", "12м в стране"), ov.PresenceInTarget,
			kit.PickLang(ru, "Clocks", "Стаж"), ov.StayMonthsInTarget, ov.PRReqMonths, ov.NatReqMonths,
		)
	}
	lines = append(lines, WrapStyledLines(summary1, innerW, m.Theme.Muted)...)

	visaParts := make([]string, 0, len(ov.ActiveVisas))
	for _, av := range ov.ActiveVisas {
		lbl := fmt.Sprintf("%s:%s", av.CountryISO3, av.KindText)
		if av.PendingAdjudication {
			lbl += kit.PickLang(ru, " (Pending)", " (Рассм.)")
		} else if av.ExpiresInMonths > 0 {
			lbl += fmt.Sprintf(" (%s)", sim.FormatHumanDuration(av.ExpiresInMonths, m.Lang))
		}
		visaParts = append(visaParts, lbl)
	}
	visasLine := kit.PickLang(ru, "None", "Нет")
	if len(visaParts) > 0 {
		visasLine = strings.Join(visaParts, ", ")
	}
	summary2 := fmt.Sprintf("%s%s · %s: %s · %s: %s",
		accessTag,
		burnoutSeg,
		kit.PickLang(ru, "Dual Cit", "Дв. гражд."), dualStr,
		kit.PickLang(ru, "Permits", "Визы"), visasLine,
	)
	lines = append(lines, WrapStyledLines(summary2, innerW, m.Theme.Value)...)
	if ov.ClimateTPSActive && ov.ClimateTPSMonthsLeft > 0 {
		tpsLine := m.trParams("ui.mob.climate_tps_active", map[string]kernel.ParamValue{
			"Country": kernel.StrParam(ov.ClimateTPSOriginISO3),
			"Months":  kernel.IntParam(int64(ov.ClimateTPSMonthsLeft)),
		})
		lines = append(lines, WrapStyledLines(tpsLine, innerW, m.Theme.Positive)...)
	}

	setMobSec := func(sec int) func(*Model) tea.Cmd {
		return func(mod *Model) tea.Cmd {
			mod.MobilitySection = sec
			mod.MobilityCursor = 0
			mod.MobilityNotice = ""
			mod.setPaneOffset("mobility_modal_body", 0)
			return nil
		}
	}
	m.renderModalTabRow([]modalTabSpec{
		{label: kit.PickLang(ru, "[1] Visas & Citizenship", "[1] Визы и гражданство"), cb: setMobSec(0)},
		{label: kit.PickLang(ru, "[2] Languages & Courses", "[2] Языки и курсы"), cb: setMobSec(1)},
	}, m.MobilitySection, " ", innerW, &lines, &hits)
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
					costInfo = fmt.Sprintf(" (%s · %s %s)", pw.FeeText, kit.PickLang(ru, "Cap", "Кап."), pw.MinCapitalText)
				} else if pw.FeeText != "" && pw.FeeUSD > 0 {
					costInfo = " (" + pw.FeeText + ")"
				}
				badge := pw.OddsText
				var badgeSt lipgloss.Style
				switch {
				case pw.AlreadyHeld:
					badge = kit.PickLang(ru, "[Held]", "[Оформлено]")
					badgeSt = m.Theme.Positive
				case pw.IsClosed:
					badge = kit.PickLang(ru, "[Closed]", "[Закрыта]")
					badgeSt = m.Theme.Warning
				case pw.Eligible:
					if badge == "" {
						badge = kit.PickLang(ru, "[Ready]", "[Доступно]")
					} else {
						badge = "[" + badge + "]"
					}
					badgeSt = m.Theme.Positive
				default:
					if badge == "" {
						badge = kit.PickLang(ru, "[Locked]", "[Закрыто]")
					}
					badgeSt = m.Theme.Warning
				}
				badgeW := min(ansi.StringWidth(badge), max(w/3, 12))
				leftW := max(w-badgeW-2, 16)
				leftTxt := TruncateTail(prefix+pw.Name+costInfo, leftW, m.Theme.ASCII)
				line := ClampLine(joinLeftRightOpt(rowSt.Render(leftTxt), badgeSt.Render(TruncateTail(badge, badgeW, m.Theme.ASCII)), w, m.Theme.ASCII), w)
				idxCopy := i
				ph = append(ph, PaneHit{
					LineIdx: len(bl), X1: 0, X2: max(w-1, 0),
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
			lbl := TruncateTail(prefix+kit.PickLang(ru, "Stop Course: ", "Остановить курс: ")+ov.ActiveCourseLangName, max(w-10, 14), m.Theme.ASCII)
			line := ClampLine(joinLeftRightOpt(st.Render(lbl), m.Theme.Muted.Render(kit.PickLang(ru, "-6 BW", "-6 нагр.")), w, m.Theme.ASCII), w)
			idxCopy := rowIdx
			ph = append(ph, PaneHit{
				LineIdx: len(bl), X1: 0, X2: max(w-1, 0),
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
			leftTxt := fmt.Sprintf("%s%s (%s %.0f%% · %s %.1fx)%s", prefix, lr.Name, lr.CEFR, lr.Fluency, kit.PickLang(ru, "FSI", "Сложн."), lr.FSIDifficulty, hostMark)
			badge := fmt.Sprintf("+%.1f%s · %s", lr.MonthlyGain, kit.PickLang(ru, "/m", "/мес"), lr.TuitionText)
			var badgeSt lipgloss.Style
			switch {
			case lr.IsActiveCourse:
				badge = kit.PickLang(ru, "[Studying]", "[Изучаю]")
				badgeSt = m.Theme.Positive
			case lr.IsNative:
				badge = kit.PickLang(ru, "[Native]", "[Родной]")
				badgeSt = m.Theme.Badge
			case lr.Fluency >= 85.0:
				badge = kit.PickLang(ru, "[C1+ Max]", "[C1+ Макс.]")
				badgeSt = m.Theme.Muted
			default:
				badgeSt = m.Theme.Positive
			}
			badgeW := min(ansi.StringWidth(badge), max(w*2/5, 14))
			leftW := max(w-badgeW-2, 16)
			line := ClampLine(joinLeftRightOpt(st.Render(TruncateTail(leftTxt, leftW, m.Theme.ASCII)), badgeSt.Render(TruncateTail(badge, badgeW, m.Theme.ASCII)), w, m.Theme.ASCII), w)
			idxCopy := rowIdx
			ph = append(ph, PaneHit{
				LineIdx: len(bl), X1: 0, X2: max(w-1, 0),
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

	chromeH := len(lines) + 2 + 2*fm.PadV + 2
	paneH := min(max(height-chromeH-2, 5), 18)
	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}
	selStart, selEnd := -1, -1
	if m.MobilityCursor >= 0 && m.MobilityCursor < len(rowLines) {
		selStart, selEnd = rowLines[m.MobilityCursor], rowLines[m.MobilityCursor]
	}
	pane := m.renderModalScrollBodyRange("mobility_modal_body", innerW, paneH, m.MobilitySection*10000+m.MobilityCursor, selStart, selEnd, bodyLines, paneHits, &lines)
	lines = append(lines, m.Theme.RuleLine(innerW))
	if banner := m.renderNoticeBanner(m.MobilityNotice, innerW); banner != "" {
		lines = append(lines, banner)
	}
	m.appendModalFooterActions(
		kit.PickLang(ru, "Up/Down Row · Left/Right Tab · [/] Country · Tab Min", "Вверх/Вниз · Влево/Вправо · [/] Страна · Tab Свернуть"),
		[]modalActionBtn{
			{label: kit.PickLang(ru, "[Enter: Select]", "[Enter: Выбрать]"), style: m.Theme.Positive, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleMobilityModalKey("enter"); return cmd }},
			{label: kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]"), style: m.Theme.Muted, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleMobilityModalKey("esc"); return cmd }},
		},
		innerW, &lines, &hits,
	)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}
